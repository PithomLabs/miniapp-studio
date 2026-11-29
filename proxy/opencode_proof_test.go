package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestOpenCodeUsesProxyWithoutRealKey is the Slice 3 inference-boundary
// proof: the REAL opencode binary, configured with a custom provider
// pointing at the proxy and carrying only the scoped proxy token,
// completes a run. The fake upstream asserts it received the REAL key
// and the rewritten model; the agent environment provably never held
// the real key. Loopback only — no live external calls.
func TestOpenCodeUsesProxyWithoutRealKey(t *testing.T) {
	bin, err := exec.LookPath("opencode")
	if err != nil {
		t.Skip("opencode binary not on PATH")
	}
	var sawAuth, sawModel string
	// Server-Sent Events: opencode streams completions, so a bare JSON
	// object is never accepted (it retries forever). The canned stream
	// below is the minimal valid completion.
	const sse = "data: {\"id\":\"proof\",\"object\":\"chat.completion.chunk\"," +
		"\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\"," +
		"\"content\":\"proxy proof ok\"},\"finish_reason\":null}]}\n\n" +
		"data: {\"id\":\"proof\",\"object\":\"chat.completion.chunk\"," +
		"\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]\n\n"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		var decoded struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(body, &decoded)
		sawModel = decoded.Model
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(sse))
	}))
	t.Cleanup(upstream.Close)

	const proxyToken = "PROXY-proof-token"
	const realKey = "REAL-proof-key-never-in-agent-env"
	// The runtime sends the bare model name ("ci-model"), not the
	// provider-qualified CLI id — the table keys what arrives on the wire.
	p, err := New(Config{
		Upstream:   upstream.URL,
		Models:     map[string]string{"ci-model": "openrouter/free"},
		ProxyToken: proxyToken,
		Key:        realKey,
		PerMinute:  600,
		Burst:      60,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(p.Close)
	addr, err := p.ListenTCP(0)
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}

	// Isolated HOME: opencode must read ONLY this config, never the
	// operator's real ~/.config/opencode.
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Singular "provider" with per-provider options is the shape this
	// opencode build honors (verified empirically: the plural "providers"
	// block is dropped by its config compatibility layer).
	cfg := `{"$schema":"https://opencode.ai/config.json","provider":{"testproxy":{` +
		`"npm":"@ai-sdk/openai-compatible",` +
		`"options":{"baseURL":"http://` + addr.String() + `/v1","apiKey":"` + proxyToken + `"},` +
		`"models":{"ci-model":{"name":"ci-model"}}}}}`
	if err := os.WriteFile(filepath.Join(cfgDir, "opencode.json"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	workdir := t.TempDir()
	cmd := exec.Command(bin, "run", "Reply with exactly: proxy proof ok",
		"--model", "testproxy/ci-model", "--format", "json")
	cmd.Dir = workdir
	// Agent environment: allowlisted base only, dummy model key. The
	// REAL key appears nowhere here — the assertion below proves it.
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"OPENROUTER_API_KEY=DUMMY-agent-key",
		"TMPDIR=" + os.TempDir(),
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("opencode run: %v\n%s", err, out)
	}
	if sawAuth != "Bearer "+realKey {
		t.Fatalf("upstream auth = %q, want real key injected by proxy", sawAuth)
	}
	if sawModel != "openrouter/free" {
		t.Fatalf("upstream model = %q, want rewritten openrouter/free", sawModel)
	}
	for _, e := range cmd.Env {
		if strings.Contains(e, realKey) {
			t.Fatalf("real key present in agent env: %.20s...", e)
		}
	}
	if !strings.Contains(string(out), "proxy proof ok") {
		t.Fatalf("run output missing completion:\n%.1500s", out)
	}
	_ = time.Now
}
