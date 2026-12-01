package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

const testToken = "test-operator-token"

func testHash() string {
	sum := sha256.Sum256([]byte(testToken))
	return hex.EncodeToString(sum[:])
}

type fakeSecrets struct {
	values map[string]string
}

func (f *fakeSecrets) Load(name string, _ secrets.LoadOpts) (string, error) {
	if v, ok := f.values[name]; ok {
		return v, nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

func (f *fakeSecrets) Provenance(name string, _ secrets.LoadOpts) (string, error) {
	if _, ok := f.values[name]; ok {
		return "test", nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

type fakeLauncher struct {
	last    LaunchJob
	result  DispatchResult
	err     error
	calls   int
	seenEnv []string
}

func (f *fakeLauncher) Run(_ context.Context, job LaunchJob) (DispatchResult, error) {
	f.calls++
	f.last = job
	return f.result, f.err
}

func testServer(t *testing.T, pol Policy, d Deps) (string, func()) {
	t.Helper()
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	srv, err := Listen(sock, pol, d)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = srv.Serve(ctx); close(done) }()
	return sock, func() { cancel(); srv.Close(); <-done }
}

func testPolicy(uid uint32) Policy {
	return Policy{
		AllowedUIDs:    []uint32{uid},
		OperatorHashes: []string{testHash()},
		Scope:          []string{OpVersion, OpConnectorCheck, OpReadiness, OpGenerateDispatch},
	}
}

func TestVersionRoundTrip(t *testing.T) {
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{Version: "v9"})
	defer stop()
	var data map[string]string
	if err := (Client{SocketPath: sock}).Call(OpVersion, testToken, nil, &data); err != nil {
		t.Fatalf("Call: %v", err)
	}
	if data["version"] != "v9" {
		t.Fatalf("version = %v", data)
	}
}

func TestPeerPolicyDeniesForeignUID(t *testing.T) {
	// Nobody runs as uid 2^32-2 in tests; the kernel still attests us.
	sock, stop := testServer(t, testPolicy(4294967294), Deps{Version: "v9"})
	defer stop()
	err := (Client{SocketPath: sock}).Call(OpVersion, testToken, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "not authorized") {
		t.Fatalf("foreign UID: err = %v, want peer denial", err)
	}
}

// TestOperatorTokenRotation proves the rotation story: after the server
// moves to a new hash, the old token authenticates nothing while the
// new one works. No restart semantics here — the unit restarts to load
// the new operators file (documented, no hot reload).
func TestOperatorTokenRotation(t *testing.T) {
	newSum := sha256.Sum256([]byte("rotated-operator-token"))
	newHash := hex.EncodeToString(newSum[:])
	sock, stop := testServer(t, Policy{
		AllowedUIDs:    []uint32{uint32(os.Getuid())},
		OperatorHashes: []string{newHash},
		Scope:          []string{OpVersion},
	}, Deps{Version: "v9"})
	defer stop()
	c := Client{SocketPath: sock}
	if err := c.Call(OpVersion, testToken, nil, nil); err == nil {
		t.Fatal("pre-rotation token accepted after rotation")
	}
	if err := c.Call(OpVersion, "rotated-operator-token", nil, nil); err != nil {
		t.Fatalf("rotated token refused: %v", err)
	}
}

func TestTokenAuthAndScope(t *testing.T) {
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{Version: "v9"})
	defer stop()
	c := Client{SocketPath: sock}
	if err := c.Call(OpVersion, "wrong-token", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("bad token: err = %v", err)
	}
	if err := c.Call("broker.deploy", testToken, nil, nil); err == nil ||
		!strings.Contains(err.Error(), "not permitted") {
		t.Fatalf("out-of-scope op: err = %v", err)
	}
}

func TestConnectorCheckDelegated(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_gh", Provider: "github", ConnectionType: "oauth",
		ProviderAccountID: "acct-1",
		AccessPolicy:      fly.AccessPolicy{AllowedEndpoints: []string{"/repos"}},
	}}
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{Connectors: fake})
	defer stop()
	var checks []map[string]string
	err := (Client{SocketPath: sock}).Call(OpConnectorCheck, testToken, ConnectorCheckPayload{
		Provider: "github", Owner: "acme", Endpoints: []string{"/repos/a/b"},
	}, &checks)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	found := false
	for _, c := range checks {
		if c["dependency"] == "connector:github.exists" && c["status"] == "ready" {
			found = true
		}
	}
	if !found {
		t.Fatalf("checks = %+v", checks)
	}
}

func TestReadinessNeverCarriesValues(t *testing.T) {
	fs := &fakeSecrets{values: map[string]string{
		"OPENROUTER_API_KEY": "SECRET-openrouter-key",
	}}
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{Secrets: fs})
	defer stop()
	var entries []ReadinessEntry
	if err := (Client{SocketPath: sock}).Call(OpReadiness, testToken, nil, &entries); err != nil {
		t.Fatalf("Call: %v", err)
	}
	raw, _ := json.Marshal(entries)
	if strings.Contains(string(raw), "SECRET-") {
		t.Fatalf("secret value on the wire: %s", raw)
	}
	seen := false
	for _, e := range entries {
		if e.Name == "OPENROUTER_API_KEY" && e.Configured && e.Provenance == "test" {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestDispatchUsesLauncher(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "spec", "testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	fl := &fakeLauncher{result: DispatchResult{Spec: raw, Digest: "sha256:" + hex.EncodeToString(sum[:])}}
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), genDeps(t, fl))
	defer stop()
	var res DispatchResult
	err = (Client{SocketPath: sock}).Call(OpGenerateDispatch, testToken, GenerateDispatchPayload{
		AppID: "demo", Intent: "do things", Owner: "acme",
	}, &res)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if fl.calls != 1 || fl.last.AppID != "demo" || string(res.Spec) != string(raw) {
		t.Fatalf("launcher calls=%d job=%+v res=%+v", fl.calls, fl.last, res)
	}
	if res.Attempts != 1 || res.Repaired {
		t.Fatalf("attempts=%d repaired=%v, want 1/false", res.Attempts, res.Repaired)
	}
	if err := (Client{SocketPath: sock}).Call(OpGenerateDispatch, testToken,
		GenerateDispatchPayload{AppID: "demo"}, &res); err == nil {
		t.Error("empty intent accepted, want refusal")
	}
}

func TestOversizeRequestRefused(t *testing.T) {
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{Version: "v9"})
	defer stop()
	big := strings.Repeat("x", MaxRequestBytes+100)
	err := (Client{SocketPath: sock}).Call(OpVersion, testToken, map[string]string{"pad": big}, nil)
	if err == nil {
		t.Fatal("oversize request accepted, want refusal")
	}
}
