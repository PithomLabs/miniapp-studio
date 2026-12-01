package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const (
	testProxyToken = "PROXY-sentinel-token"
	testRealKey    = "REAL-sentinel-key"
)

func testUpstream(t *testing.T) (*httptest.Server, *[]http.Request) {
	t.Helper()
	var seen []http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, *r.Clone(r.Context()))
		seen[len(seen)-1].Header.Set("X-Body", string(body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","choices":[{"message":{"content":"hi"}}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func testProxy(t *testing.T, upstream string, audit *[]Entry) *Proxy {
	t.Helper()
	var auditFn func(Entry)
	if audit != nil {
		auditFn = func(e Entry) { *audit = append(*audit, e) }
	}
	p, err := New(Config{
		Upstream:   upstream,
		Models:     map[string]string{"studio/ci": "openrouter/free"},
		ProxyToken: testProxyToken,
		Key:        testRealKey,
		PerMinute:  600,
		Burst:      60,
		Audit:      auditFn,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(p.Close)
	return p
}

func post(t *testing.T, url, token, model, extra string) (int, []byte) {
	t.Helper()
	body := `{"model":"` + model + `","messages":[{"role":"user","content":"hi"}]` + extra + `}`
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

// TestProxyForwardPathNoDoubling is the Step 1 regression: the upstream
// origin already carries its API prefix (/api), and the incoming wire
// path (/v1/chat/completions) is appended once. A doubled prefix
// (/api/v1/v1/...) 404s at OpenRouter — and the fake upstream accepts
// any path, so only an explicit assertion catches it.
func TestProxyForwardPathNoDoubling(t *testing.T) {
	up, seen := testUpstream(t)
	// Mirror production shape: origin with API prefix, wire path with /v1.
	p := testProxy(t, up.URL+"/api", nil)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	code, raw := post(t, "http://"+addr.String()+"/v1/chat/completions", testProxyToken, "studio/ci", "")
	if code != 200 {
		t.Fatalf("code = %d (%s)", code, raw)
	}
	if len(*seen) != 1 {
		t.Fatalf("upstream calls = %d", len(*seen))
	}
	if got := (*seen)[0].URL.Path; got != "/api/v1/chat/completions" {
		t.Fatalf("upstream path = %q, want /api/v1/chat/completions (no doubling)", got)
	}
}

// TestByteTotalsAccumulate pins budget observability: every audited
// entry adds its byte counts to the cumulative totals, with or
// without an audit sink attached.
func TestByteTotalsAccumulate(t *testing.T) {
	up, _ := testUpstream(t)
	p := testProxy(t, up.URL, nil)
	if q, s := p.ByteTotals(); q != 0 || s != 0 {
		t.Fatalf("initial totals = %d/%d", q, s)
	}
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := post(t, "http://"+addr.String()+"/v1/chat/completions", testProxyToken, "studio/ci", ""); code != 200 {
		t.Fatalf("code = %d", code)
	}
	q, s := p.ByteTotals()
	if q <= 0 || s <= 0 {
		t.Fatalf("totals after one call = %d/%d, want positive", q, s)
	}
	before := q + s
	if code, _ := post(t, "http://"+addr.String()+"/v1/chat/completions", testProxyToken, "studio/ci", ""); code != 200 {
		t.Fatalf("code = %d", code)
	}
	q2, s2 := p.ByteTotals()
	if q2+s2 <= before {
		t.Fatal("totals did not increase on second call")
	}
}

func TestProxyInjectsAuthAndRewritesModel(t *testing.T) {
	up, seen := testUpstream(t)
	p := testProxy(t, up.URL, nil)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	code, raw := post(t, "http://"+addr.String()+"/v1/chat/completions", testProxyToken, "studio/ci", "")
	if code != 200 {
		t.Fatalf("code = %d (%s)", code, raw)
	}
	if len(*seen) != 1 {
		t.Fatalf("upstream calls = %d", len(*seen))
	}
	got := (*seen)[0]
	if got.Header.Get("Authorization") != "Bearer "+testRealKey {
		t.Fatalf("upstream auth = %q, want real key injected", got.Header.Get("Authorization"))
	}
	if !strings.Contains(got.Header.Get("X-Body"), `"model":"openrouter/free"`) {
		t.Fatalf("upstream body = %s, want rewritten model", got.Header.Get("X-Body"))
	}
	if strings.Contains(got.Header.Get("X-Body"), "studio/ci") {
		t.Fatalf("facing id leaked upstream: %s", got.Header.Get("X-Body"))
	}
}

func TestProxyDenials(t *testing.T) {
	up, _ := testUpstream(t)
	var audit []Entry
	p := testProxy(t, up.URL, &audit)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	base := "http://" + addr.String()
	cases := []struct {
		name         string
		method       string
		path         string
		token        string
		model        string
		wantCode     int
		wantDecision string
	}{
		{"bad-token", "POST", "/v1/chat/completions", "nope", "studio/ci", 401, "deny:token"},
		{"no-token", "POST", "/v1/chat/completions", "", "studio/ci", 401, "deny:token"},
		{"bad-path", "POST", "/v1/embeddings", testProxyToken, "studio/ci", 403, "deny:path"},
		{"bad-model", "POST", "/v1/chat/completions", testProxyToken, "studio/evil", 403, "deny:model"},
		{"get", "GET", "/v1/chat/completions", testProxyToken, "studio/ci", 405, "deny:method"},
	}
	for _, tc := range cases {
		var code int
		if tc.method == "GET" {
			req, _ := http.NewRequest("GET", base+tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+tc.token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			code = resp.StatusCode
			resp.Body.Close()
		} else {
			code, _ = post(t, base+tc.path, tc.token, tc.model, "")
		}
		if code != tc.wantCode {
			t.Errorf("%s: code = %d, want %d", tc.name, code, tc.wantCode)
		}
	}
	for _, tc := range cases {
		found := false
		for _, e := range audit {
			if e.Decision == tc.wantDecision {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: decision %q not audited (%+v)", tc.name, tc.wantDecision, audit)
		}
	}
	// Oversize body refuses.
	big := `,"pad":"` + strings.Repeat("x", MaxRequestBytes) + `"`
	if code, _ := post(t, base+"/v1/chat/completions", testProxyToken, "studio/ci", big); code != 413 {
		t.Errorf("oversize: code = %d, want 413", code)
	}
}

func TestProxyRateLimit(t *testing.T) {
	up, _ := testUpstream(t)
	p, err := New(Config{
		Upstream: up.URL, Models: map[string]string{"studio/ci": "openrouter/free"},
		ProxyToken: testProxyToken, Key: testRealKey, PerMinute: 1, Burst: 1,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(p.Close)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	url := "http://" + addr.String() + "/v1/chat/completions"
	if code, _ := post(t, url, testProxyToken, "studio/ci", ""); code != 200 {
		t.Fatalf("first: code = %d", code)
	}
	if code, _ := post(t, url, testProxyToken, "studio/ci", ""); code != 429 {
		t.Fatalf("second: code = %d, want 429", code)
	}
}

func TestProxyAuditNeverCarriesSecrets(t *testing.T) {
	up, _ := testUpstream(t)
	var audit []Entry
	p := testProxy(t, up.URL, &audit)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	url := "http://" + addr.String() + "/v1/chat/completions"
	_, _ = post(t, url, testProxyToken, "studio/ci", `,"secret_note":"PROMPT-sentinel"`)
	_, _ = post(t, url, "wrong", "studio/ci", "")
	raw, _ := json.Marshal(audit)
	for _, needle := range []string{"REAL-sentinel", "PROXY-sentinel", "PROMPT-sentinel"} {
		if bytes.Contains(raw, []byte(needle)) {
			t.Fatalf("audit leaks %q: %s", needle, raw)
		}
	}
	if len(audit) != 2 {
		t.Fatalf("audit entries = %d, want 2", len(audit))
	}
}

func TestProxyTCPBindsLoopbackOnly(t *testing.T) {
	up, _ := testUpstream(t)
	p := testProxy(t, up.URL, nil)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	if !strings.HasPrefix(addr.String(), "127.0.0.1:") {
		t.Fatalf("bind = %s, want 127.0.0.1 only", addr.String())
	}
}

func TestProxyUnixPeerPolicy(t *testing.T) {
	up, _ := testUpstream(t)
	p := testProxy(t, up.URL, nil)
	sock := t.TempDir() + "/proxy.sock"
	denyAll := func(uid uint32) bool { return false }
	if _, err := p.ListenUnix(sock, denyAll); err != nil {
		t.Fatalf("ListenUnix: %v", err)
	}
	dial := func() *http.Client {
		return &http.Client{Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", sock)
			},
		}}
	}
	req, _ := http.NewRequest(http.MethodPost, "http://unix/v1/chat/completions",
		strings.NewReader(`{"model":"studio/ci","messages":[]}`))
	req.Header.Set("Authorization", "Bearer "+testProxyToken)
	resp, err := dial().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("denied peer: code = %d, want 403", resp.StatusCode)
	}

	p2 := testProxy(t, up.URL, nil)
	sock2 := t.TempDir() + "/proxy.sock"
	allowSelf := func(uid uint32) bool { return uid == uint32(os.Geteuid()) }
	if _, err := p2.ListenUnix(sock2, allowSelf); err != nil {
		t.Fatalf("ListenUnix: %v", err)
	}
	dial2 := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", sock2)
		},
	}}
	req2, _ := http.NewRequest(http.MethodPost, "http://unix/v1/chat/completions",
		strings.NewReader(`{"model":"studio/ci","messages":[]}`))
	req2.Header.Set("Authorization", "Bearer "+testProxyToken)
	resp2, err := dial2.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 200 {
		t.Fatalf("allowed peer: code = %d, want 200", resp2.StatusCode)
	}
}
