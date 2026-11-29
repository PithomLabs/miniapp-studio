package proxy

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

// gatedHandler serves the Unix face: peer-credential check first, then
// the shared proxy pipeline (token + allowlists still apply).
func (p *Proxy) gatedHandler(check func(uid uint32) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, err := peerUID(r.Context())
		if err != nil || (check != nil && !check(uid)) {
			p.audit(Entry{Peer: peerLabel(r), Path: r.URL.Path, Decision: "deny:peer"})
			http.Error(w, "proxy: peer not authorized", http.StatusForbidden)
			return
		}
		p.serve(w, r)
	})
}

// openHandler serves the loopback TCP face for OpenCode baseURL use:
// token + allowlists enforce; loopback binding confines reachability.
func (p *Proxy) openHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.serve(w, r)
	})
}

func peerLabel(r *http.Request) string {
	if r.RemoteAddr == "" {
		return "unix"
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// serve runs the pipeline: token → method/path → rate → size → model →
// upstream with injected auth. Every refusal is audited; nothing secret
// is ever logged, including request bodies (prompts may carry sensitive
// business data, so bodies are metadata-only: byte counts, never bytes).
func (p *Proxy) serve(w http.ResponseWriter, r *http.Request) {
	peer := peerLabel(r)
	deny := func(decision string, code int, msg string) {
		p.audit(Entry{Peer: peer, Path: r.URL.Path, Decision: "deny:" + decision})
		http.Error(w, "proxy: "+msg, code)
	}
	if !validProxyToken(r.Header.Get("Authorization"), p.cfg.ProxyToken) {
		deny("token", http.StatusUnauthorized, "authentication failed")
		return
	}
	if r.Method != http.MethodPost {
		deny("method", http.StatusMethodNotAllowed, "POST only")
		return
	}
	if !p.paths[r.URL.Path] {
		deny("path", http.StatusForbidden, "endpoint not allowlisted")
		return
	}
	if !p.allow() {
		deny("rate", http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxRequestBytes+1))
	if err != nil {
		deny("read", http.StatusBadRequest, "unreadable body")
		return
	}
	if len(body) > MaxRequestBytes {
		deny("size", http.StatusRequestEntityTooLarge, "request exceeds size bound")
		return
	}
	var decoded struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil || decoded.Model == "" {
		deny("model", http.StatusBadRequest, "missing model")
		return
	}
	upstreamModel, ok := p.cfg.Models[decoded.Model]
	if !ok {
		p.audit(Entry{Peer: peer, Model: decoded.Model, Path: r.URL.Path,
			ReqBytes: len(body), Decision: "deny:model"})
		http.Error(w, "proxy: model not allowlisted", http.StatusForbidden)
		return
	}
	// Rewrite the model to the mapped upstream id, preserving the rest
	// of the payload byte-shape via a generic map round-trip.
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		deny("model", http.StatusBadRequest, "invalid JSON")
		return
	}
	payload["model"] = upstreamModel
	fwd, err := json.Marshal(payload)
	if err != nil {
		deny("model", http.StatusBadRequest, "unencodable payload")
		return
	}
	target := strings.TrimSuffix(p.cfg.Upstream, "/") + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target, bytes.NewReader(fwd))
	if err != nil {
		deny("upstream", http.StatusBadGateway, "cannot build upstream request")
		return
	}
	// Fail-closed header policy: only Content-Type crosses; the proxy
	// sets authentication itself. Client-supplied auth never forwards.
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.cfg.Key)
	req.Header.Set("User-Agent", "miniapp-studio-inference-proxy")
	resp, err := p.http.Do(req)
	if err != nil {
		p.audit(Entry{Peer: peer, Model: decoded.Model, Path: r.URL.Path,
			ReqBytes: len(body), Decision: "deny:upstream"})
		http.Error(w, "proxy: upstream unreachable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil || len(respBody) > MaxResponseBytes {
		p.audit(Entry{Peer: peer, Model: decoded.Model, Path: r.URL.Path,
			ReqBytes: len(body), Decision: "deny:response-size"})
		http.Error(w, "proxy: upstream response exceeds bound", http.StatusBadGateway)
		return
	}
	// Relay the upstream media type verbatim (completions may stream
	// as SSE or arrive as JSON); anything else refuses — the proxy
	// forwards two known shapes, never arbitrary content.
	ctype := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ctype, "application/json") && !strings.HasPrefix(ctype, "text/event-stream") {
		p.audit(Entry{Peer: peer, Model: decoded.Model, Path: r.URL.Path,
			ReqBytes: len(body), Decision: "deny:response-type"})
		http.Error(w, "proxy: unexpected upstream content type", http.StatusBadGateway)
		return
	}
	p.audit(Entry{Peer: peer, Model: decoded.Model, Path: r.URL.Path,
		ReqBytes: len(body), RespBytes: len(respBody), Decision: fmt.Sprintf("allow:%d", resp.StatusCode)})
	w.Header().Set("Content-Type", ctype)
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(respBody)
}

// validProxyToken compares the presented Bearer credential in constant
// time. Empty presentation or wrong scheme refuses.
func validProxyToken(header, want string) bool {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	got := strings.TrimPrefix(header, prefix)
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
