// Package proxy is the trusted inference boundary: the only process
// that holds the model API key. Builder agents (and OpenCode) reach
// model providers exclusively through it, presenting a scoped proxy
// token that authorizes inference within an allowlist — never the key.
//
// Faces: a Unix socket (peer-credential checked) for service-side use
// and a loopback-only TCP listener for OpenCode baseURL overrides
// (OpenCode speaks HTTP, not Unix sockets). Both faces enforce the
// proxy token plus the model/endpoint/size/rate allowlists; only TCP
// reachability differs, and only loopback binds, ever.
package proxy

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Bounds: requests are prompts (bounded well above real usage);
// responses stream back under a separate cap.
const (
	MaxRequestBytes  = 512 << 10
	MaxResponseBytes = 8 << 20
)

// Entry is one audited proxy decision. Metadata only: models, paths,
// byte counts, decisions — never bodies, prompts, keys, or tokens.
type Entry struct {
	At        string `json:"at"`
	Peer      string `json:"peer"`
	Model     string `json:"model"`
	Path      string `json:"path"`
	ReqBytes  int    `json:"req_bytes"`
	RespBytes int    `json:"resp_bytes"`
	Decision  string `json:"decision"`
}

// Config wires the proxy. Upstream is the provider origin (e.g.
// https://openrouter.ai/api/v1); Models maps the exact model id
// arriving on the wire to the upstream model id sent onward (explicit
// table, never algorithmic rewriting — runtimes may send bare names,
// not provider-qualified CLI ids); ProxyToken gates both faces; Key is
// the real provider key held only in this process's memory.
type Config struct {
	Upstream   string
	Models     map[string]string
	Paths      []string
	ProxyToken string
	Key        string
	PerMinute  int
	Burst      int
	Audit      func(Entry)
	HTTP       *http.Client
}

// Proxy serves authenticated, allowlisted inference.
type Proxy struct {
	cfg     Config
	paths   map[string]bool
	mu      sync.Mutex
	tokens  float64
	last    time.Time
	http    *http.Client
	servers []*http.Server
	// Cumulative upstream byte counters (atomics): the generation
	// orchestrator snapshots these around each turn to enforce
	// per-generation byte budgets. Attribution is by sampling
	// delta, so budgets are approximate under parallel dispatch
	// (turn count, artifact bounds, and deadlines stay exact).
	reqBytes  atomic.Int64
	respBytes atomic.Int64
}

// ByteTotals returns cumulative proxied request/response bytes since
// boot. Snapshot before/after a turn; the delta bounds that turn.
func (p *Proxy) ByteTotals() (req, resp int64) {
	return p.reqBytes.Load(), p.respBytes.Load()
}

// New validates configuration and returns the proxy. Empty token, key,
// upstream, or model table refuses: fail closed, never open.
func New(cfg Config) (*Proxy, error) {
	if cfg.ProxyToken == "" {
		return nil, fmt.Errorf("proxy: proxy token is required")
	}
	if cfg.Key == "" {
		return nil, fmt.Errorf("proxy: upstream key is required")
	}
	u, err := url.Parse(cfg.Upstream)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, fmt.Errorf("proxy: invalid upstream %q", cfg.Upstream)
	}
	// Plain http upstreams are test-only: loopback or fail.
	if u.Scheme == "http" && !isLoopbackHost(u.Hostname()) {
		return nil, fmt.Errorf("proxy: non-loopback http upstream refused")
	}
	if len(cfg.Models) == 0 {
		return nil, fmt.Errorf("proxy: model table is required")
	}
	paths := map[string]bool{}
	for _, p := range cfg.Paths {
		paths[p] = true
	}
	if len(paths) == 0 {
		paths["/v1/chat/completions"] = true
	}
	if cfg.PerMinute <= 0 {
		cfg.PerMinute = 60
	}
	if cfg.Burst <= 0 {
		cfg.Burst = 5
	}
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 120 * time.Second}
	}
	return &Proxy{cfg: cfg, paths: paths, tokens: float64(cfg.Burst),
		last: time.Now(), http: httpClient}, nil
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// ListenUnix serves on a Unix socket with peer-credential policy
// enforced by the caller-provided check (typically UID allowlist).
// check receives the peer UID and refuses unknown peers.
func (p *Proxy) ListenUnix(socketPath string, check func(uid uint32) bool) (net.Addr, error) {
	if st, err := os.Lstat(socketPath); err == nil {
		if st.Mode().Type() != 0 {
			return nil, fmt.Errorf("proxy: refusing to replace non-socket %q", socketPath)
		}
		os.Remove(socketPath)
	}
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("proxy: listen unix: %w", err)
	}
	if err := os.Chmod(socketPath, 0o770); err != nil {
		ln.Close()
		return nil, fmt.Errorf("proxy: chmod socket: %w", err)
	}
	srv := &http.Server{ConnContext: withConn(), Handler: p.gatedHandler(check)}
	p.servers = append(p.servers, srv)
	go srv.Serve(ln) //nolint:errcheck // Serve returns on Close; errors surface there.
	return ln.Addr(), nil
}

// ListenTCP serves on 127.0.0.1 only (never 0.0.0.0, never a hostname
// that could resolve elsewhere). Port 0 selects an ephemeral port; the
// bound address is returned for agent configuration.
func (p *Proxy) ListenTCP(port int) (net.Addr, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("proxy: listen tcp: %w", err)
	}
	srv := &http.Server{Handler: p.openHandler()}
	p.servers = append(p.servers, srv)
	go srv.Serve(ln) //nolint:errcheck // see ListenUnix.
	return ln.Addr(), nil
}

// Close stops all listeners.
func (p *Proxy) Close() {
	for _, srv := range p.servers {
		_ = srv.Close()
	}
}

func (p *Proxy) audit(e Entry) {
	// Totals accumulate regardless of the audit sink: budgets must
	// hold even when nobody watches the log.
	p.reqBytes.Add(int64(e.ReqBytes))
	p.respBytes.Add(int64(e.RespBytes))
	if p.cfg.Audit == nil {
		return
	}
	e.At = time.Now().UTC().Format(time.RFC3339)
	p.cfg.Audit(e)
}

// allow implements a token bucket: Burst capacity refilling PerMinute.
func (p *Proxy) allow() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	p.tokens += now.Sub(p.last).Minutes() * float64(p.cfg.PerMinute)
	if p.tokens > float64(p.cfg.Burst) {
		p.tokens = float64(p.cfg.Burst)
	}
	p.last = now
	if p.tokens < 1 {
		return false
	}
	p.tokens--
	return true
}
