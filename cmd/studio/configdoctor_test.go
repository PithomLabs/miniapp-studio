package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/control"
)

// TestDoctorOwnerFor pins the two-pass identity rule: the privileged
// pass (root via sudo) evaluates local.* rows as the invoking owner,
// so one invocation can go fully green. Unprivileged runs and bare
// root keep current-user semantics.
func TestDoctorOwnerFor(t *testing.T) {
	for _, tc := range []struct {
		euid int
		sudo string
		want string
	}{
		{0, "chaschel", "chaschel"}, // privileged pass: the owner
		{0, "", ""},                 // bare root: current user
		{0, "root", ""},             // sudo to root: current user
		{1000, "chaschel", ""},      // unprivileged: SUDO_USER ignored
		{1000, "", ""},
	} {
		if got := doctorOwnerFor(uint32(tc.euid), tc.sudo); got != tc.want {
			t.Errorf("doctorOwnerFor(%d, %q) = %q, want %q", tc.euid, tc.sudo, got, tc.want)
		}
	}
}

// TestOwnerTokenFileFollowsOwner pins the token default: an explicit
// owner resolves under their passwd home; "" keeps $HOME behavior;
// an unknown owner fails closed (""), never root's file.
func TestOwnerTokenFileFollowsOwner(t *testing.T) {
	me, err := user.Current()
	if err != nil {
		t.Skipf("no current user: %v", err)
	}
	want := filepath.Join(me.HomeDir, ".config", "miniapp-studio", "operator-token.txt")
	if got := ownerTokenFile(me.Username); got != want {
		t.Fatalf("ownerTokenFile(%q) = %q, want %q", me.Username, got, want)
	}
	t.Setenv("HOME", filepath.Join(t.TempDir(), "fakehome"))
	if got := ownerTokenFile(""); !strings.HasPrefix(got, os.Getenv("HOME")) {
		t.Fatalf("ownerTokenFile(\"\") = %q, want $HOME-based", got)
	}
	if got := ownerTokenFile("definitely-not-a-user-xyz"); got != "" {
		t.Fatalf("unknown owner yielded %q, want fail-closed empty", got)
	}
}

func doctorFixture(t *testing.T) (socket, tokenFile string) {
	t.Helper()
	dir := t.TempDir()
	socket = filepath.Join(dir, "control.sock")
	sum := sha256.Sum256([]byte(delegateTestToken))
	srv, err := control.Listen(socket, control.Policy{
		AllowedUIDs:    []uint32{uint32(os.Geteuid())},
		OperatorHashes: []string{hex.EncodeToString(sum[:])},
		Scope:          []string{control.OpVersion, control.OpReadiness, control.OpConfigAudit},
	}, control.Deps{
		Version: "test",
		Secrets: &delegateSecrets{values: map[string]string{"OPENROUTER_API_KEY": "SECRET-sentinel"}},
		Auditor: func(context.Context) []control.AuditEntry {
			return []control.AuditEntry{{Name: "service.secrets-file", OK: true, Detail: "mode 0600"}}
		},
	})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); srv.Close() })
	go srv.Serve(ctx) //nolint:errcheck
	tokenFile = filepath.Join(dir, "operator-token.txt")
	if err := os.WriteFile(tokenFile, []byte(delegateTestToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return socket, tokenFile
}

func TestConfigDoctorMergesRows(t *testing.T) {
	socket, tokenFile := doctorFixture(t)
	rows := collectDoctorRows(socket, tokenFile, "/var/lib/studio-agent", uint32(os.Geteuid()), false)
	byName := map[string]doctorRow{}
	for _, r := range rows {
		byName[r.Name] = r
	}
	for _, want := range []string{"local.token-file", "service.reachable", "service.secrets-file"} {
		r, ok := byName[want]
		if !ok || !r.OK {
			t.Fatalf("row %s = %+v, want ok", want, r)
		}
	}
	if r := byName["sudo.no-sudoers"]; r.OK || r.Remedy == "" {
		t.Fatalf("sudo row = %+v, want failing-with-remedy when unprivileged", r)
	}
	// Secret safety across every rendered row.
	var buf bytes.Buffer
	if err := runConfigDoctor([]string{"--control-socket", socket, "--operator-token-file", tokenFile}, &buf); err == nil {
		t.Fatal("doctor passed with failing sudo rows, want gate failure")
	}
	if strings.Contains(buf.String(), "SECRET-sentinel") {
		t.Fatalf("secret leaked into doctor output:\n%s", buf.String())
	}
}

// TestConfigDoctorHasNoOwnerConfigRow pins the bootstrap-socket fix: the
// control plane reads zero owner-tree paths, so no owner-side config file
// gates readiness. A stray config.env is inert (the reference template
// documents variables); doctor must not have a local.config-env row.
func TestConfigDoctorHasNoOwnerConfigRow(t *testing.T) {
	socket, tokenFile := doctorFixture(t)
	rows := collectDoctorRows(socket, tokenFile, "/var/lib/studio-agent", uint32(os.Geteuid()), true)
	for _, r := range rows {
		if r.Name == "local.config-env" {
			t.Fatalf("owner-config row present: %+v, want none", r)
		}
	}
	var buf bytes.Buffer
	if err := runConfigDoctor([]string{"--skip-sudo-gated", "--control-socket", socket, "--operator-token-file", tokenFile}, &buf); err != nil {
		t.Fatalf("all-local doctor should pass, err = %v", err)
	}
}

// TestUserInGroup pins database-backed membership: the current user's
// primary group resolves true; a nonexistent group resolves false.
func TestUserInGroup(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Skipf("no current user: %v", err)
	}
	primary, err := user.LookupGroupId(u.Gid)
	if err != nil {
		t.Skipf("no primary group: %v", err)
	}
	if !userInGroup(u.Username, primary.Name) {
		t.Fatalf("%s not in primary group %s", u.Username, primary.Name)
	}
	if userInGroup(u.Username, "definitely-not-a-group-xyz") {
		t.Fatal("nonexistent group reported member")
	}
	if userInGroup("definitely-not-a-user-xyz", primary.Name) {
		t.Fatal("nonexistent user reported member")
	}
}

// TestSkipSudoGated pins the two-pass contract: the owner pass omits
// root-only rows explicitly (covered by the privileged pass instead),
// while a bare run keeps them as failing rows.
func TestSkipSudoGated(t *testing.T) {
	socket, tokenFile := doctorFixture(t)
	rows := collectDoctorRows(socket, tokenFile, "/var/lib/studio-agent", uint32(os.Geteuid()), true)
	for _, r := range rows {
		if r.Name == "sudo.no-sudoers" || r.Name == "sudo.agent-home" {
			t.Fatalf("skipped mode still emits %s", r.Name)
		}
	}
	rows = collectDoctorRows(socket, tokenFile, "/var/lib/studio-agent", uint32(os.Geteuid()), false)
	found := false
	for _, r := range rows {
		if r.Name == "sudo.no-sudoers" && !r.OK {
			found = true
		}
	}
	if !found {
		t.Fatal("bare mode omits the failing sudo row")
	}
}

func TestMainDispatchesServeControl(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root would pass the identity gate; refusal case needs an unprivileged uid")
	}
	old := expectedServiceUser
	expectedServiceUser = "root"
	defer func() { expectedServiceUser = old }()
	err := run([]string{"serve-control", "--socket", filepath.Join(t.TempDir(), "x.sock")})
	if err == nil || !strings.Contains(err.Error(), "must run as") {
		t.Fatalf("err = %v, want identity-gate refusal (proving dispatch reached serve-control)", err)
	}
	if err := run([]string{"definitely-not-a-command"}); err == nil ||
		!strings.Contains(err.Error(), "serve-control") {
		t.Fatalf("usage = %v, want serve-control listed", err)
	}
}

func TestConfigStatusSummary(t *testing.T) {
	socket, tokenFile := doctorFixture(t)
	var buf bytes.Buffer
	if err := runConfigStatus([]string{"--control-socket", socket,
		"--operator-token-file", tokenFile}, &buf); err != nil {
		t.Fatalf("status: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"service: test reachable", "secrets:", "token: present, fingerprint"} {
		if !strings.Contains(out, want) {
			t.Fatalf("status missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "SECRET-sentinel") || strings.Contains(out, delegateTestToken) {
		t.Fatalf("secret material in status output:\n%s", out)
	}
	// Unreachable service degrades honestly, exit stays 0.
	var buf2 bytes.Buffer
	if err := runConfigStatus([]string{"--control-socket", filepath.Join(t.TempDir(), "nope.sock"),
		"--operator-token-file", tokenFile}, &buf2); err != nil {
		t.Fatalf("status on dead socket: %v", err)
	}
	if !strings.Contains(buf2.String(), "unreachable") {
		t.Fatalf("status hides dead service:\n%s", buf2.String())
	}
}

// TestNoSudoersRow pins the Phase 4 retirement: the privileged rows
// assert ABSENCE of the retired drop-in (presence fails), and no
// sudo.sudoers row exists in either mode.
func TestNoSudoersRow(t *testing.T) {
	dir := t.TempDir()
	old := retiredSudoersPath
	defer func() { retiredSudoersPath = old }()
	dropin := filepath.Join(dir, "miniapp-studio")
	retiredSudoersPath = dropin
	// Absent: passes.
	rows := sudoGatedRows(0, t.TempDir())
	byName := map[string]doctorRow{}
	for _, r := range rows {
		byName[r.Name] = r
		if r.Name == "sudo.sudoers" {
			t.Fatalf("retired sudo.sudoers row present: %+v", r)
		}
	}
	if r := byName["sudo.no-sudoers"]; !r.OK {
		t.Fatalf("absent drop-in failed: %+v", r)
	}
	// Present: fails with the bootstrap remedy.
	if err := os.WriteFile(dropin, []byte("miniapp-studio ALL=(x) NOPASSWD: /bin/false\n"), 0o440); err != nil {
		t.Fatal(err)
	}
	rows = sudoGatedRows(0, t.TempDir())
	for _, r := range rows {
		if r.Name == "sudo.no-sudoers" {
			if r.OK || r.Remedy == "" {
				t.Fatalf("present drop-in passed: %+v", r)
			}
			return
		}
	}
	t.Fatal("no sudo.no-sudoers row in privileged mode")
}
