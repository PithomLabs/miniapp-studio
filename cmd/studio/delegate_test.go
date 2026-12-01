package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
	"github.com/PithomLabs/miniapp-studio/control"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

const delegateTestToken = "delegate-test-token"

func delegateTestHash() string {
	sum := sha256.Sum256([]byte(delegateTestToken))
	return hex.EncodeToString(sum[:])
}

type delegateSecrets struct {
	values map[string]string
}

func (d *delegateSecrets) Load(name string, _ secrets.LoadOpts) (string, error) {
	if v, ok := d.values[name]; ok {
		return v, nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

func (d *delegateSecrets) Provenance(name string, _ secrets.LoadOpts) (string, error) {
	if _, ok := d.values[name]; ok {
		return "test", nil
	}
	return "", fmt.Errorf("secrets: %s is not configured", name)
}

type delegateLauncher struct {
	result control.DispatchResult
}

func (d *delegateLauncher) Run(_ context.Context, job control.LaunchJob) (control.DispatchResult, error) {
	return d.result, nil
}

func TestPreflightDelegated(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_gh", Provider: "github", ConnectionType: "oauth",
		ProviderAccountID: "acct-1",
		AccessPolicy:      fly.AccessPolicy{AllowedEndpoints: []string{"/repos"}},
	}}
	srv, err := control.Listen(sock, control.Policy{
		AllowedUIDs:    []uint32{uint32(os.Geteuid())},
		OperatorHashes: []string{delegateTestHash()},
		Scope:          []string{control.OpVersion, control.OpConnectorCheck, control.OpReadiness, control.OpGenerateDispatch},
	}, control.Deps{
		Connectors: fake,
		Secrets:    &delegateSecrets{values: map[string]string{"OPENROUTER_API_KEY": "SECRET-sentinel-key"}},
	})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer srv.Close()
	go srv.Serve(ctx) //nolint:errcheck
	tokenFile := filepath.Join(dir, "operator-token.txt")
	if err := os.WriteFile(tokenFile, []byte(delegateTestToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUDIO_DEFAULT_MODEL", "openrouter/free")
	// No OPENROUTER_API_KEY locally on purpose: delegation must not need it.
	os.Unsetenv("OPENROUTER_API_KEY")

	var buf bytes.Buffer
	err = runAppTo([]string{"preflight", "--app-id", "del-app",
		"--dir", dir, "--owner", "acme", "--provider", "github",
		"--endpoints", "/repos/a/b", "--target", "local",
		"--delegate", "--control-socket", sock, "--operator-token-file", tokenFile,
		"--format", "json"}, &buf)
	// github/oauth auth stays unverified (no probe): exit error, but the
	// delegated rows must be present and secret-free.
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v, want %d\n%s", err, AppExitError, buf.String())
	}
	var doc PreflightDoc
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v\n%s", err, buf.String())
	}
	byDep := map[string]string{}
	for _, c := range doc.Checks {
		byDep[c.Dependency] = c.Status
	}
	if byDep["connector:github.exists"] != "ready" {
		t.Fatalf("delegated exists = %q\n%s", byDep["connector:github.exists"], buf.String())
	}
	if byDep["model.credentials"] != "ready" {
		t.Fatalf("delegated credentials = %q\n%s", byDep["model.credentials"], buf.String())
	}
	if strings.Contains(buf.String(), "SECRET-sentinel") {
		t.Fatalf("secret leaked into delegated output:\n%s", buf.String())
	}
}

func TestPreflightDelegatedBadToken(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	srv, err := control.Listen(sock, control.Policy{
		AllowedUIDs:    []uint32{uint32(os.Geteuid())},
		OperatorHashes: []string{delegateTestHash()},
		Scope:          []string{control.OpVersion, control.OpConnectorCheck, control.OpReadiness},
	}, control.Deps{})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer srv.Close()
	go srv.Serve(ctx) //nolint:errcheck
	tokenFile := filepath.Join(dir, "operator-token.txt")
	if err := os.WriteFile(tokenFile, []byte("wrong-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUDIO_DEFAULT_MODEL", "openrouter/free")
	var buf bytes.Buffer
	err = runAppTo([]string{"preflight", "--app-id", "del-app",
		"--dir", dir, "--provider", "github", "--target", "local",
		"--delegate", "--control-socket", sock, "--operator-token-file", tokenFile,
		"--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v, want %d", err, AppExitError)
	}
	if !strings.Contains(buf.String(), "unverified") {
		t.Fatalf("bad token did not yield unverified rows:\n%s", buf.String())
	}
}

func TestGenerateDelegated(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	specDoc := loadTestSpec(t)
	sum := sha256.Sum256(specDoc)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	srv, err := control.Listen(sock, control.Policy{
		AllowedUIDs:    []uint32{uint32(os.Geteuid())},
		OperatorHashes: []string{delegateTestHash()},
		Scope:          []string{control.OpGenerateDispatch},
	}, control.Deps{
		Launcher:      &delegateLauncher{result: control.DispatchResult{Spec: specDoc, Digest: digest}},
		ProvenanceDir: t.TempDir(),
		ByteSampler:   func() (int64, int64) { return 0, 0 },
		MaxGenBytes:   control.DefaultMaxGenBytes,
	})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer srv.Close()
	go srv.Serve(ctx) //nolint:errcheck
	tokenFile := filepath.Join(dir, "operator-token.txt")
	if err := os.WriteFile(tokenFile, []byte(delegateTestToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Scaffold the workspace first (real init verb, no secrets needed).
	var initBuf bytes.Buffer
	if err := runAppTo([]string{"init", "--app-id", "del-gen", "--dir", dir}, &initBuf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("init: %v", err)
	}
	os.Unsetenv("OPENROUTER_API_KEY")
	var buf bytes.Buffer
	err = runAppTo([]string{"generate", "--app-id", "del-gen", "--dir", dir,
		"--owner", "acme", "--intent", "do things", "--model", "openrouter/free",
		"--delegate", "--control-socket", sock, "--operator-token-file", tokenFile,
		"--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, want 0\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), `"state":"generated"`) {
		t.Fatalf("envelope missing generated state:\n%s", buf.String())
	}
	written, err := os.ReadFile(filepath.Join(dir, "del-gen", "miniappspec.json"))
	if err != nil {
		t.Fatalf("spec not written: %v", err)
	}
	if !strings.Contains(string(written), `"id": "del-gen"`) {
		t.Fatalf("spec = %.200s", written)
	}
}

// loadTestSpec returns a minimal valid spec stamped for del-gen/acme.
func loadTestSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "generate", "minimal-spec.json"))
	if err != nil {
		// Fall back to an inline minimal spec (kept tiny on purpose).
		return []byte(`{"app":{"id":"del-gen","slug":"del-gen","name":"D","appVersion":"1.0.0","owner":"acme"},` +
			`"data":{"entities":[]},` +
			`"ui":{"pages":[{"id":"h","title":"H","path":"/","components":[]}]},` +
			`"workflows":[{"id":"w","trigger":{"type":"manual"},"steps":[{"id":"s","type":"finish","message":"done"}]}],` +
			`"capabilities":{"operations":[]},` +
			`"policies":{"confirmation":{"externalWrites":"disabled"}},` +
			`"fixtures":[{"name":"f1"}],` +
			`"metadata":{"schemaVersion":"miniappspec/v1"}}`)
	}
	return raw
}

func TestAgentLaunchCommand(t *testing.T) {
	home := t.TempDir()
	binDir := t.TempDir()
	envFile := filepath.Join(binDir, "env.txt")
	script := "#!/bin/sh\nenv > " + envFile + "\n" +
		"echo '{\"app\":{\"id\":\"x\"}}' > miniappspec.json\n"
	scriptPath := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	oldBin := agentOpencodeBinary
	agentOpencodeBinary = scriptPath
	defer func() { agentOpencodeBinary = oldBin }()
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", "/usr/bin:/bin")
	defer os.Setenv("PATH", oldPath)
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-key")
	oldUmask := syscall.Umask(0o007) // production unit value
	defer syscall.Umask(oldUmask)
	spool := t.TempDir()
	if err := os.Chmod(spool, os.ModeSetgid|0o730); err != nil {
		t.Fatal(err)
	}

	job, _ := json.Marshal(agentlaunch.Job{
		JobID: "job-1", AppID: "demo", Intent: "do it", Model: "studio/ci",
		AgentHome: home, ProxyURL: "http://127.0.0.1:9", ProxyToken: "PROXY-sentinel",
		TimeoutSecs: 60,
	})
	if err := agentlaunch.WriteJobFile(spool, "job-1", job); err != nil {
		t.Fatal(err)
	}
	if err := runAgentLaunchTo([]string{"--job-id", "job-1", "--spool-dir", spool}); err != nil {
		t.Fatalf("runAgentLaunchTo: %v", err)
	}
	raw, found, err := agentlaunch.ReadResultFile(spool, "job-1")
	if err != nil || !found {
		t.Fatalf("result file: found=%v err=%v", found, err)
	}
	var res agentlaunch.Result
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(res.Spec) != "{\"app\":{\"id\":\"x\"}}\n" {
		t.Fatalf("spec = %q", res.Spec)
	}
	dump, _ := os.ReadFile(envFile)
	if strings.Contains(string(dump), "SECRET-sentinel") {
		t.Fatalf("parent secret reached agent env:\n%s", dump)
	}
	if strings.Contains(string(dump), "PROXY-sentinel") {
		t.Fatalf("proxy token in agent env (belongs in config file):\n%s", dump)
	}
	// ...but the generated config does carry it (scoped, by design).
	cfg, _ := os.ReadFile(filepath.Join(home, ".config", "opencode", "opencode.json"))
	if !strings.Contains(string(cfg), "PROXY-sentinel") {
		t.Fatalf("config missing proxy token:\n%s", cfg)
	}
}

func TestConfigTokenCommands(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "operator-token.txt")
	var out bytes.Buffer
	if err := runTokenIssue([]string{"--out", dest}, &out); err != nil {
		t.Fatalf("token-issue: %v", err)
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimSpace(string(raw))
	if len(token) != 64 {
		t.Fatalf("token length = %d, want 64 hex chars", len(token))
	}
	if strings.Contains(out.String(), token) {
		t.Fatal("token value printed to stdout")
	}
	if !strings.Contains(out.String(), "fingerprint:") {
		t.Fatalf("no fingerprint printed:\n%s", out.String())
	}
	fi, _ := os.Stat(dest)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", fi.Mode().Perm())
	}
	var out2 bytes.Buffer
	if err := runTokenIssue([]string{"--out", dest}, &out2); err == nil {
		t.Fatal("second issue overwrote, want no-clobber refusal")
	}
	var out3 bytes.Buffer
	if err := runTokenRotate([]string{"--out", dest}, &out3); err != nil {
		t.Fatalf("token-rotate: %v", err)
	}
	rotated, _ := os.ReadFile(dest)
	if strings.TrimSpace(string(rotated)) == token {
		t.Fatal("rotate did not change the token")
	}
	if strings.Contains(out3.String(), strings.TrimSpace(string(rotated))) {
		t.Fatal("rotated token value printed to stdout")
	}
}

// TestDialDispatchControlPinsLongTimeout pins Defect B client-side:
// dispatch calls use the shared DispatchTimeout (minutes), while
// ordinary delegated verbs keep the short default (zero = ioTimeout).
func TestDialDispatchControlPinsLongTimeout(t *testing.T) {
	d := dialDispatchControl("")
	if d.Timeout != control.DispatchTimeout {
		t.Fatalf("dispatch timeout = %v, want %v", d.Timeout, control.DispatchTimeout)
	}
	if d.SocketPath != DefaultControlSocket {
		t.Fatalf("socket = %q", d.SocketPath)
	}
	if c := dialControl(""); c.Timeout != 0 {
		t.Fatalf("ordinary client timeout = %v, want 0 (ioTimeout default)", c.Timeout)
	}
}

// TestDispatchMappingPinsStages pins the CLI envelope mapping: each
// subsystem stage yields its own code + next action, while codeless
// and transport failures keep the historical internal/inspect_status.
func TestDispatchMappingPinsStages(t *testing.T) {
	for _, tc := range []struct {
		code string
		app  string
		next string
	}{
		{control.StageLaunch, AppErrAgentLaunch, NextInspectLaunch},
		{control.StageRuntime, AppErrAgentRuntime, NextInspectRuntime},
		{control.StageExecute, AppErrAgentExecute, NextInspectExecution},
		{control.StageCollect, AppErrArtifactColl, NextInspectArtifact},
		{"", AppErrInternal, NextInspectStatus},
		{"bogus", AppErrInternal, NextInspectStatus},
	} {
		err := &control.CallError{Code: tc.code, Msg: "boom"}
		if got := dispatchAppErr(err); got != tc.app {
			t.Errorf("code %q: app err = %q, want %q", tc.code, got, tc.app)
		}
		if got := dispatchNext(err); got != tc.next {
			t.Errorf("code %q: next = %q, want %q", tc.code, got, tc.next)
		}
	}
	if got := dispatchAppErr(nil); got != AppErrInternal {
		t.Fatalf("nil err mapped to %q", got)
	}
}

// TestGenerateDelegatedInvalidArtifact pins the Test B split: the
// launcher runs successfully (execution success — the server returns
// the bytes), but the dispatched bytes fail spec validation, so the
// envelope reports validation — never an execution failure. One
// subsystem's failure must not mark the other.
func TestGenerateDelegatedInvalidArtifact(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	garbage := []byte(`{"top": "not-a-spec"}`)
	sum := sha256.Sum256(garbage)
	srv, err := control.Listen(sock, control.Policy{
		AllowedUIDs:    []uint32{uint32(os.Geteuid())},
		OperatorHashes: []string{delegateTestHash()},
		Scope:          []string{control.OpGenerateDispatch},
	}, control.Deps{
		Launcher: &delegateLauncher{result: control.DispatchResult{
			Spec: garbage, Digest: "sha256:" + hex.EncodeToString(sum[:])}},
		ProvenanceDir: t.TempDir(),
		ByteSampler:   func() (int64, int64) { return 0, 0 },
		MaxGenBytes:   control.DefaultMaxGenBytes,
	})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer srv.Close()
	go srv.Serve(ctx) //nolint:errcheck
	tokenFile := filepath.Join(dir, "operator-token.txt")
	if err := os.WriteFile(tokenFile, []byte(delegateTestToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var initBuf bytes.Buffer
	if err := runAppTo([]string{"init", "--app-id", "del-bad", "--dir", dir}, &initBuf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("init: %v", err)
	}
	os.Unsetenv("OPENROUTER_API_KEY")
	var buf bytes.Buffer
	err = runAppTo([]string{"generate", "--app-id", "del-bad", "--dir", dir,
		"--owner", "acme", "--intent", "do things", "--model", "openrouter/free",
		"--delegate", "--control-socket", sock, "--operator-token-file", tokenFile,
		"--format", "json"}, &buf)
	if exitCodeOf(err) == AppExitOK {
		t.Fatalf("garbage spec accepted:\n%s", buf.String())
	}
	// Execution succeeded (dispatch returned bytes); validation refused them.
	if !strings.Contains(buf.String(), `"code":"validation"`) {
		t.Fatalf("envelope is not validation:\n%s", buf.String())
	}
	for _, wrong := range []string{`"code":"agent_execution"`, `"code":"agent_launch"`, `"code":"internal"`} {
		if strings.Contains(buf.String(), wrong) {
			t.Fatalf("validation failure misreported as %s:\n%s", wrong, buf.String())
		}
	}
	if _, serr := os.Stat(filepath.Join(dir, "del-bad", "miniappspec.json")); !os.IsNotExist(serr) {
		t.Fatal("invalid spec was written to the workspace")
	}
}
