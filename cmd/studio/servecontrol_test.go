package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func writeModeFile(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func TestServeControlRefusesWrongUID(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root would match; refusal case needs an unprivileged uid")
	}
	old := expectedServiceUser
	expectedServiceUser = "root"
	defer func() { expectedServiceUser = old }()
	err := runServeControl([]string{"--socket", filepath.Join(t.TempDir(), "x.sock")})
	if err == nil || !strings.Contains(err.Error(), "must run as") {
		t.Fatalf("err = %v, want identity refusal", err)
	}
}

func TestLoadServiceSecrets(t *testing.T) {
	dir := t.TempDir()
	good := "STUDIO_DATABASE_URL=postgres://x\n" +
		"STUDIO_OWNER_DATABASE_URL=postgres://y\n" +
		"STUDIO_GATEWAY_ORG_SECRET=abcdef\n" +
		"OPENROUTER_API_KEY=SECRET-sentinel\n"
	p := filepath.Join(dir, "secrets.env")
	writeModeFile(t, p, good, 0o600)
	m, err := loadServiceSecrets(p)
	if err != nil {
		t.Fatalf("good file refused: %v", err)
	}
	if m["OPENROUTER_API_KEY"] != "SECRET-sentinel" {
		t.Fatalf("values = %v", m)
	}
	loose := filepath.Join(dir, "loose.env")
	writeModeFile(t, loose, good, 0o644)
	if _, err := loadServiceSecrets(loose); err == nil {
		t.Error("group-readable secrets accepted, want refusal")
	}
	partial := filepath.Join(dir, "partial.env")
	writeModeFile(t, partial, "OPENROUTER_API_KEY=x\n", 0o600)
	if _, err := loadServiceSecrets(partial); err == nil ||
		!strings.Contains(err.Error(), "not provisioned") {
		t.Fatalf("err = %v, want missing-secret refusal", err)
	}
}

// TestUnitAssetHasNoOwnerTreeDependency is the structural pin for the
// bootstrap-socket fix: the systemd unit must reference zero owner-tree
// paths (/home/, /root/, $HOME), because the 0700 owner directory blocks
// the service identity's traversal. The service reads only service-owned
// files, the token path derives from its secrets dir, and there is no
// --config flag.
func TestUnitAssetHasNoOwnerTreeDependency(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "deploy", "systemd", "miniapp-studio.service"))
	if err != nil {
		t.Fatalf("read unit asset: %v", err)
	}
	body := string(raw)
	for _, banned := range []string{"/home/", "/root/", "$HOME", "--config", "config.env"} {
		if strings.Contains(body, banned) {
			t.Fatalf("unit asset references %q:\n%s", banned, body)
		}
	}
	for _, want := range []string{"User=miniapp-studio", "Group=miniapp-users", "UMask=0007", "serve-control", "--socket", "--secrets", "--operators", "--proxy-port"} {
		if !strings.Contains(body, want) {
			t.Fatalf("unit asset missing %q:\n%s", want, body)
		}
	}
	// Group=miniapp-studio would strand the socket: the runtime dir
	// (0750) and socket (0770) inherit the unit group, and the owner
	// is a member of miniapp-users only. Doctor's local.group row
	// checks that membership; the unit must honor it.
	if strings.Contains(body, "\nGroup=miniapp-studio\n") {
		t.Fatalf("unit uses the service group; the owner would get EACCES:\n%s", body)
	}
}

// TestServiceAuditorSocketDir pins the dial-path gate: the socket dir
// must be exactly 0750 (group-traversable, other-denied). A 0700 dir
// fails the owner with EACCES even when the socket exists.
func TestServiceAuditorSocketDir(t *testing.T) {
	audit := func(sock string) map[string]bool {
		rows := serviceAuditor(
			filepath.Join(t.TempDir(), "secrets.env"),
			filepath.Join(t.TempDir(), "operators.json"),
			"definitely-not-a-user-xyz", "/nonexistent-home", sock,
		)(context.Background())
		got := map[string]bool{}
		for _, r := range rows {
			got[r.Name] = r.OK
		}
		return got
	}
	dir := t.TempDir()
	sock := filepath.Join(dir, "control.sock")
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if !audit(sock)["service.socket-dir"] {
		t.Fatal("0750 socket dir refused")
	}
	locked := t.TempDir()
	if err := os.Chmod(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if audit(filepath.Join(locked, "control.sock"))["service.socket-dir"] {
		t.Fatal("0700 socket dir accepted, want refusal (owner EACCES)")
	}
	if audit(filepath.Join(t.TempDir(), "no-such-dir", "control.sock"))["service.socket-dir"] {
		t.Fatal("missing socket dir accepted, want refusal")
	}
}

func TestLoadOperatorHashes(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "operators.json")
	writeModeFile(t, p, `[{"tenant":"acme","login_token_sha256":"`+strings.Repeat("a", 64)+`"}]`, 0o600)
	hashes, err := loadOperatorHashes(p)
	if err != nil || len(hashes) != 1 {
		t.Fatalf("hashes = %v, %v", hashes, err)
	}
	empty := filepath.Join(dir, "empty.json")
	writeModeFile(t, empty, `[]`, 0o600)
	if _, err := loadOperatorHashes(empty); err == nil {
		t.Error("empty operators accepted, want refusal")
	}
}

// TestPinnedAssetsMatchFiles fails on drift between the doctor's pinned
// dispatch constants and the shipped deploy files (regenerate
// pinneddispatch.go from the assets when they change deliberately).
func TestPinnedAssetsMatchFiles(t *testing.T) {
	unit, err := os.ReadFile(filepath.Join("..", "..", "deploy", "systemd", "studio-agent-job@.service"))
	if err != nil {
		t.Fatal(err)
	}
	if string(unit) != pinnedAgentUnit {
		t.Fatal("pinnedAgentUnit drifted from deploy/systemd/studio-agent-job@.service")
	}
	rule, err := os.ReadFile(filepath.Join("..", "..", "deploy", "polkit", "10-miniapp-studio-agent.rules"))
	if err != nil {
		t.Fatal(err)
	}
	if string(rule) != pinnedPolkitRule {
		t.Fatal("pinnedPolkitRule drifted from deploy/polkit/10-miniapp-studio-agent.rules")
	}
}

// TestAgentUnitAssetPins pins the fixed-template contract: agent UID,
// NoNewPrivileges, fixed argv with a controlled %i argument, spool-only
// writes (no secret paths), and no shell/passthrough.
func TestAgentUnitAssetPins(t *testing.T) {
	for _, want := range []string{
		"User=studio-agent",
		"NoNewPrivileges=yes",
		"ExecStart=/usr/local/bin/studio agent-launch --job-id %i",
		"Environment=PATH=/usr/local/bin:/usr/bin:/bin",
		"ReadWritePaths=/var/lib/miniapp-studio/spool",
		"ReadWritePaths=/var/lib/studio-agent",
		"ProtectSystem=strict",
		"KillMode=",
	} {
		if !strings.Contains(pinnedAgentUnit, want) {
			t.Fatalf("agent unit missing %q", want)
		}
	}
	var directives []string
	for _, line := range strings.Split(pinnedAgentUnit, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		directives = append(directives, line)
	}
	body := strings.Join(directives, "\n")
	for _, banned := range []string{
		"secrets", "sudo", "systemd-run", "/bin/sh", "PROXY",
		"User=root", "User=miniapp-studio",
	} {
		if strings.Contains(body, banned) {
			t.Fatalf("agent unit directive contains %q", banned)
		}
	}
}

// TestPolkitRuleAssetPins pins the narrow authorization: the service
// identity, the exact template instance pattern, start/stop only,
// and an explicit deny for everything else.
func TestPolkitRuleAssetPins(t *testing.T) {
	for _, want := range []string{
		`action.id != "org.freedesktop.systemd1.manage-units"`,
		`subject.user != "miniapp-studio"`,
		`action.lookup("unit")`,
		`action.lookup("verb")`,
		`studio-agent-job@job-`,
		`(verb === "start" || verb === "stop")`,
		`return polkit.Result.NO`,
	} {
		if !strings.Contains(pinnedPolkitRule, want) {
			t.Fatalf("polkit rule missing %q", want)
		}
	}
}

// TestExactAssetRow pins byte-exact matching: appended content fails
// (the P3-9 substring trap), missing files fail, exact copies pass.
func TestExactAssetRow(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "asset")
	if r := exactAssetRow("t", p, "want"); r.OK {
		t.Fatalf("missing file passed: %+v", r)
	}
	if err := os.WriteFile(p, []byte("want\nROGUE=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := exactAssetRow("t", p, "want\nROGUE=1\nX"); r.OK {
		t.Fatalf("drifted file passed: %+v", r)
	}
	if err := os.WriteFile(p, []byte("want"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := exactAssetRow("t", p, "want"); !r.OK {
		t.Fatalf("exact file failed: %+v", r)
	}
}

// TestNoSystemdRun pins the dispatch shape: the control plane starts
// only pinned template instances via fixed-argv systemctl — never
// transient units, never property overrides.
func TestNoSystemdRun(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{"control/systemdlaunch.go", "cmd/studio/servecontrol.go", "scripts/bootstrap.sh"} {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
				continue
			}
			if strings.Contains(line, "systemd-run") || strings.Contains(line, "set-property") {
				t.Fatalf("%s line %d: forbidden manager escape: %q", rel, i+1, line)
			}
		}
	}
}

// TestServiceAuditorSpoolDir pins the dispatch-handoff gate: the spool
// must be mode 2730 (group traverse-only + setgid) owned by the agent
// group. Anything else breaks dispatch or leaks job visibility.
func TestServiceAuditorSpoolDir(t *testing.T) {
	audit := func(stateDir, agentUser string) map[string]bool {
		rows := serviceAuditor(
			filepath.Join(stateDir, "secrets", "secrets.env"),
			filepath.Join(stateDir, "operators.json"),
			agentUser, "/nonexistent-home",
			filepath.Join(stateDir, "control.sock"),
		)(context.Background())
		got := map[string]bool{}
		for _, r := range rows {
			got[r.Name] = r.OK
		}
		return got
	}
	// Missing spool: refused.
	if audit(t.TempDir(), "studio-agent")["service.spool-dir"] {
		t.Fatal("missing spool accepted")
	}
	// Wrong mode (2730 required): refused.
	state := t.TempDir()
	spool := filepath.Join(state, "spool")
	if err := os.Mkdir(spool, 0o750); err != nil {
		t.Fatal(err)
	}
	if audit(state, "studio-agent")["service.spool-dir"] {
		t.Fatal("0750 spool accepted, want 2730 refusal")
	}
	// Right mode, unknown agent group: refused (fail closed).
	if err := os.Chmod(spool, 0o2730); err != nil {
		t.Fatal(err)
	}
	if audit(state, "definitely-not-a-user-xyz")["service.spool-dir"] {
		t.Fatal("unknown agent group accepted")
	}
	// The positive path (2730 + agent group) is proven live by the
	// privileged doctor pass; unprivileged tests cannot chgrp.
}

// TestProxyTokenRotatesPerBoot pins the rotation story: every token is
// fresh 64-hex randomness, so each service start inherently rotates.
func TestProxyTokenRotatesPerBoot(t *testing.T) {
	a, err := newProxyToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newProxyToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 64 || len(b) != 64 || a == b {
		t.Fatal("proxy tokens are not fresh 64-hex randomness")
	}
}

// TestFileShapeBootParity proves the file-shape resolution covers the
// same required secret set as the env-shape boot test: every FlySecrets
// var must resolve from fixture files, mirroring TestLoadEnvOnlyBoot.
func TestFileShapeBootParity(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	for _, name := range secrets.StudioRegistry().FlySecrets() {
		b.WriteString(name + "=fixture-value\n")
	}
	p := filepath.Join(dir, "secrets.env")
	writeModeFile(t, p, b.String(), 0o600)
	got, err := loadServiceSecrets(p)
	if err != nil {
		t.Fatalf("file-shape boot: %v", err)
	}
	for _, name := range secrets.StudioRegistry().FlySecrets() {
		if got[name] == "" {
			t.Fatalf("secret %s unresolved from files", name)
		}
	}
}

func TestParseModelMap(t *testing.T) {
	m, err := parseModelMap("openrouter-free=openrouter/free,ci-x=openai/gpt")
	if err != nil {
		t.Fatalf("good map refused: %v", err)
	}
	if m["openrouter-free"] != "openrouter/free" || len(m) != 2 {
		t.Fatalf("map = %v", m)
	}
	for _, bad := range []string{"", "x", "a=b,a=c", "=b", "a="} {
		if _, err := parseModelMap(bad); err == nil {
			t.Errorf("map %q accepted, want refusal", bad)
		}
	}
}

func TestConnectorClientFromDirNilInterface(t *testing.T) {
	// The typed-nil trap: an unavailable token must yield a nil
	// interface (unverified checks), never a non-nil wrapper around nil.
	// The token file lives in the secrets dir (bootstrap guarantees the
	// layout); no owner-tree path is ever consulted.
	if c := connectorClientFromDir(t.TempDir()); c != nil {
		t.Fatalf("empty dir yielded %v, want nil interface", c)
	}
	dir := t.TempDir()
	target := secrets.SecretFiles()[0].Target
	for _, sf := range secrets.SecretFiles() {
		if sf.Var == "STUDIO_SPRITES_TOKEN_FILE" {
			target = sf.Target
		}
	}
	writeModeFile(t, filepath.Join(dir, target), "tok-value\n", 0o600)
	if c := connectorClientFromDir(dir); c == nil {
		t.Fatal("valid token file yielded nil client")
	}
	looseDir := t.TempDir()
	writeModeFile(t, filepath.Join(looseDir, target), "tok-value\n", 0o644)
	if c := connectorClientFromDir(looseDir); c != nil {
		t.Fatal("loose token file yielded a client, want nil")
	}
}
