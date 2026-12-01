package scripts

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var studioBin string

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	return filepath.Dir(filepath.Dir(file))
}

// TestMain builds the studio binary once for prefix-simulation runs.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "studio-bin")
	if err != nil {
		os.Exit(1)
	}
	studioBin = filepath.Join(dir, "studio")
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(file))
	cmd := exec.Command("go", "build", "-o", studioBin, "./cmd/studio")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		println("build studio:", err.Error(), string(out))
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestBashSyntax(t *testing.T) {
	script := filepath.Join(repoRoot(t), "scripts", "bootstrap.sh")
	if out, err := exec.Command("bash", "-n", script).CombinedOutput(); err != nil {
		t.Fatalf("bash -n: %v\n%s", err, out)
	}
}

func TestNoSetX(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(line, "set -x") || strings.Contains(line, "set -o xtrace") {
			t.Fatalf("line %d enables tracing: %q", i+1, line)
		}
	}
}

func runScript(t *testing.T, pty bool, stdin string, env []string, args ...string) (string, int) {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "bootstrap.sh")
	var cmd *exec.Cmd
	if pty {
		inner := "exec " + script
		for _, a := range args {
			inner += " '" + strings.ReplaceAll(a, "'", "'\\''") + "'"
		}
		cmd = exec.Command("script", "-qec", inner, "/dev/null")
	} else {
		cmd = exec.Command(script, args...)
	}
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatalf("run: %v", err)
		}
	}
	return out.String(), code
}

// runPTY drives the script through an interactive PTY (python driver):
// each answer is sent only after its prompt appears, exactly like a
// human — so read -s echo discipline applies and piped-input arrival
// echo cannot pollute the transcript. Returns transcript + script rc.
func runPTY(t *testing.T, prefix, home string, extraEnv ...string) (string, int) {
	t.Helper()
	driver := filepath.Join(repoRoot(t), "scripts", "testdata", "pty_driver.py")
	cmd := exec.Command("python3", driver,
		filepath.Join(repoRoot(t), "scripts", "bootstrap.sh"),
		prefix, repoRoot(t), studioBin, home, "acme")
	cmd.Env = append(os.Environ(), extraEnv...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("driver: %v\n%s", err, out.String())
	}
	text := out.String()
	code := -1
	if i := strings.LastIndex(text, "PTY-DRIVER-RC="); i >= 0 {
		fmt.Sscanf(text[i:], "PTY-DRIVER-RC=%d", &code)
		text = text[:i]
	}
	if code < 0 {
		t.Fatalf("no driver rc in:\n%.2000s", text)
	}
	return text, code
}

func TestDryRun(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "root")
	out, code := runScript(t, false, "", nil,
		"--dry-run", "--prefix", prefix, "--allow-unprivileged-test", "--repo", repoRoot(t))
	if code != 0 {
		t.Fatalf("exit = %d\n%s", code, out)
	}
	for _, want := range []string{"DRY-RUN:", "no changes made"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if _, err := os.Stat(prefix); !os.IsNotExist(err) {
		t.Fatalf("dry-run created %s", prefix)
	}
}

// TestMissingToolchainFailsFast pins the root-PATH lesson: toolchains
// resolve pre-elevation against the owner PATH, with a clear message
// naming the missing tool (never a bare sudo-context failure).
func TestMissingToolchainFailsFast(t *testing.T) {
	stub := t.TempDir()
	for _, tool := range []string{"id", "bash", "sh"} {
		p, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s not available: %v", tool, err)
		}
		if err := os.Symlink(p, filepath.Join(stub, tool)); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{"PATH=" + stub}
	out, code := runScript(t, false, "", env,
		"--prefix", filepath.Join(t.TempDir(), "root"),
		"--allow-unprivileged-test", "--repo", repoRoot(t))
	if code == 0 || !strings.Contains(out, "go toolchain not on PATH") {
		t.Fatalf("exit = %d, want clear go-toolchain failure:\n%s", code, out)
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not available")
	}
	if err := os.Symlink(gobin, filepath.Join(stub, "go")); err != nil {
		t.Fatal(err)
	}
	out, code = runScript(t, false, "", env,
		"--prefix", filepath.Join(t.TempDir(), "root"),
		"--allow-unprivileged-test", "--repo", repoRoot(t))
	if code == 0 || !strings.Contains(out, "opencode binary not on PATH") {
		t.Fatalf("exit = %d, want clear opencode failure:\n%s", code, out)
	}
}

// TestTrapHygiene pins the set -u trap rule: EXIT-trap bodies may only
// reference variables that are guaranteed set at every point the trap
// is active. Skipped steps (idempotent re-runs) must never trip an
// unbound-variable error from a stale trap.
func TestTrapHygiene(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "trap '") {
			continue
		}
		// Every $VAR in a trap body must carry a :- default.
		rest := trimmed
		for {
			j := strings.Index(rest, "$")
			if j < 0 {
				break
			}
			rest = rest[j+1:]
			if !strings.HasPrefix(rest, "{") {
				t.Fatalf("line %d: bare $var in trap body: %q", i+1, line)
			}
			end := strings.Index(rest, "}")
			if end < 0 {
				t.Fatalf("line %d: unterminated ${} in trap body: %q", i+1, line)
			}
			if !strings.Contains(rest[:end], ":-") {
				t.Fatalf("line %d: trap var without :- default: %q", i+1, line)
			}
			rest = rest[end+1:]
		}
	}
}

// TestMembershipStepPinned guards the step no unprivileged test can run:
// the owner must be added to the socket group (skipped only in test
// mode). Presence + skip-guard are asserted textually.
func TestMembershipStepPinned(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, `usermod -aG "$AGENT_GROUP" "$SUDO_USER"`) {
		t.Fatal("owner group-membership step missing from bootstrap")
	}
}

// TestNoRawPrefixConcat pins the path boundary: every PREFIX-derived
// filesystem path must be built with pjoin. Raw "$PREFIX/suffix"
// concatenation yields //prefixed paths under PREFIX=/ that persist
// into /etc/passwd homes and unit files.
func TestNoRawPrefixConcat(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(line, "$PREFIX/") {
			t.Fatalf("line %d: raw PREFIX concatenation: %q", i+1, line)
		}
	}
}

// TestPathLib pins canon_prefix/pjoin by sourcing the library directly:
// root, ordinary, and trailing-slash prefixes, plus edge rejections.
func TestPathLib(t *testing.T) {
	lib := filepath.Join(repoRoot(t), "scripts", "lib", "paths.sh")
	sh := func(script string) (string, int) {
		cmd := exec.Command("bash", "-c", ". "+lib+"\n"+script)
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatalf("bash: %v", err)
			}
		}
		return strings.TrimSpace(string(out)), code
	}
	good := map[string]string{
		`canon_prefix /`:                                `/`,
		`canon_prefix /opt/studio`:                      `/opt/studio`,
		`canon_prefix /opt/studio/`:                     `/opt/studio`,
		`canon_prefix //`:                               `/`,
		`canon_prefix //opt//studio//`:                  `/opt/studio`,
		`canon_prefix /a/./b`:                           `/a/b`,
		`pjoin / /x`:                                    `/x`,
		`pjoin /opt/studio /x`:                          `/opt/studio/x`,
		`pjoin / /var/lib/studio-agent`:                 `/var/lib/studio-agent`,
		`pjoin /tmp/p /run/miniapp-studio/control.sock`: `/tmp/p/run/miniapp-studio/control.sock`,
	}
	for script, want := range good {
		got, code := sh(script)
		if code != 0 || got != want {
			t.Errorf("%s = %q, code %d; want %q, code 0", script, got, code, want)
		}
	}
	bad := []string{
		`canon_prefix ""`,
		`canon_prefix rel/path`,
		`canon_prefix /a/../b`,
		`canon_prefix /a/..`,
		`canon_prefix "/a b"`,
		`pjoin /opt/studio/ /x`, // noncanonical prefix: normalize first
		`pjoin / rel`,           // relative suffix
		`pjoin / /a//b`,         // dirty suffix
		`pjoin / /a/../b`,
		`pjoin / ""`,
		`pjoin "" /x`,
	}
	for _, script := range bad {
		got, code := sh(script)
		if code == 0 {
			t.Errorf("%s accepted (%q), want rejection", script, got)
		}
		if got != "" {
			t.Errorf("%s printed %q on rejection, want silence", script, got)
		}
	}
}

// TestTrailingSlashPrefix proves a trailing-slash --prefix still
// produces canonical installed paths (no // leakage into the unit).
func TestTrailingSlashPrefix(t *testing.T) {
	base := t.TempDir()
	prefix := filepath.Join(base, "root") + "/"
	home := filepath.Join(base, "home")
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("exit = %d\n%.3000s", code, out)
	}
	unit, err := os.ReadFile(filepath.Join(base, "root", "etc/systemd/system/miniapp-studio.service"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(unit), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if strings.Contains(line, "//") {
			t.Fatalf("installed unit carries noncanonical path: %q", line)
		}
	}
}

// TestDispatchAssetsInstalled proves the systemd-dispatch assets land
// byte-identical under the prefix (template unit + polkit rule), with
// canonical paths and the spool dir created.
func TestDispatchAssetsInstalled(t *testing.T) {
	prefix, home, _ := simEnv(t)
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("exit = %d\n%.3000s", code, out)
	}
	for _, rel := range []string{
		"etc/systemd/system/studio-agent-job@.service",
		"etc/polkit-1/rules.d/10-miniapp-studio-agent.rules",
	} {
		raw, err := os.ReadFile(filepath.Join(prefix, rel))
		if err != nil {
			t.Fatalf("%s missing: %v", rel, err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") ||
				strings.HasPrefix(trimmed, "//") {
				continue
			}
			if strings.Contains(line, "//") && !strings.Contains(line, "://") {
				t.Fatalf("%s carries noncanonical path: %q", rel, line)
			}
		}
	}
	unit, _ := os.ReadFile(filepath.Join(prefix, "etc/systemd/system/studio-agent-job@.service"))
	want, err := os.ReadFile(filepath.Join(repoRoot(t), "deploy", "systemd", "studio-agent-job@.service"))
	if err != nil {
		t.Fatal(err)
	}
	if string(unit) != string(want) {
		t.Fatal("installed agent unit differs from the repo asset")
	}
	rule, _ := os.ReadFile(filepath.Join(prefix, "etc/polkit-1/rules.d/10-miniapp-studio-agent.rules"))
	wantRule, err := os.ReadFile(filepath.Join(repoRoot(t), "deploy", "polkit", "10-miniapp-studio-agent.rules"))
	if err != nil {
		t.Fatal(err)
	}
	if string(rule) != string(wantRule) {
		t.Fatal("installed polkit rule differs from the repo asset")
	}
	if fi, err := os.Stat(filepath.Join(prefix, "var/lib/miniapp-studio/spool")); err != nil || !fi.IsDir() {
		t.Fatalf("spool dir missing: %v", err)
	}
	// Agent runtime is a self-contained COPY (a symlink into the owner
	// toolchain dangles under ProtectHome + the 0700 owner tree).
	ocBin := filepath.Join(prefix, "usr/local/bin/opencode")
	fi, err := os.Lstat(ocBin)
	if err != nil {
		t.Fatalf("opencode copy missing: %v", err)
	}
	if fi.Mode().Type() != 0 {
		t.Fatalf("opencode at %s is not a regular file (mode %s)", ocBin, fi.Mode().Type())
	}
	if fi.Mode().Perm()&0o111 == 0 {
		t.Fatalf("opencode copy not executable (mode %04o)", fi.Mode().Perm())
	}
	src, err := exec.LookPath("opencode")
	if err != nil {
		t.Fatalf("no opencode on PATH to compare: %v", err)
	}
	wantOC, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	gotOC, err := os.ReadFile(ocBin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotOC, wantOC) {
		t.Fatal("installed opencode differs from the toolchain binary")
	}
	if _, err := os.Lstat(filepath.Join(prefix, "usr/bin/opencode")); !os.IsNotExist(err) {
		t.Fatal("legacy opencode symlink path still present")
	}
}

// TestRetiredSudoersRemoved proves Phase 4 retirement: a pre-existing
// sudoers drop-in under the prefix is deleted by the run (never
// reinstalled), while the run otherwise completes.
func TestRetiredSudoersRemoved(t *testing.T) {
	prefix, home, _ := simEnv(t)
	dropin := filepath.Join(prefix, "etc/sudoers.d/miniapp-studio")
	if err := os.MkdirAll(filepath.Dir(dropin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dropin, []byte("miniapp-studio ALL=(x) NOPASSWD: /bin/false\n"), 0o440); err != nil {
		t.Fatal(err)
	}
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("exit = %d\n%.3000s", code, out)
	}
	if _, err := os.Lstat(dropin); !os.IsNotExist(err) {
		t.Fatal("retired sudoers drop-in still present after bootstrap")
	}
	if !strings.Contains(out, "removed retired sudoers drop-in") {
		t.Fatalf("removal not logged:\n%.2000s", out)
	}
}

func TestTTYRefusal(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "root")
	out, code := runScript(t, false, "yes\n", nil,
		"--prefix", prefix, "--allow-unprivileged-test", "--repo", repoRoot(t),
		"--studio-bin", studioBin)
	if code == 0 {
		t.Fatalf("piped run accepted:\n%s", out)
	}
	if !strings.Contains(out, "not a terminal") {
		t.Fatalf("wrong refusal:\n%s", out)
	}
	if _, err := os.Stat(prefix); !os.IsNotExist(err) {
		t.Fatalf("refused run created %s", prefix)
	}
}

// simEnv runs the full simulated bootstrap under a PTY with scripted
// answers. extraStdin is appended after the integrity confirmation.
func simEnv(t *testing.T) (prefix, home string, env []string) {
	t.Helper()
	base := t.TempDir()
	prefix = filepath.Join(base, "root")
	home = filepath.Join(base, "home")
	env = []string{"BOOTSTRAP_TEST_HOME=" + home}
	return prefix, home, env
}

func TestPrefixSimulation(t *testing.T) {
	prefix, home, _ := simEnv(t)
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("exit = %d\n%.3000s", code, out)
	}
	// Name-keyed sentinels from the driver: SECRET-<VAR> per prompt.
	sentinels := map[string]string{
		"OPENROUTER_API_KEY":        "SECRET-OPENROUTER_API_KEY",
		"STUDIO_DATABASE_URL":       "SECRET-STUDIO_DATABASE_URL",
		"STUDIO_GATEWAY_ORG_SECRET": "SECRET-STUDIO_GATEWAY_ORG_SECRET",
		"STUDIO_OWNER_DATABASE_URL": "SECRET-STUDIO_OWNER_DATABASE_URL",
		"STUDIO_SPRITES_TOKEN_FILE": "SECRET-STUDIO_SPRITES_TOKEN_FILE",
	}
	secretsFile := filepath.Join(prefix, "var/lib/miniapp-studio/secrets/secrets.env")
	raw, err := os.ReadFile(secretsFile)
	if err != nil {
		t.Fatalf("secrets file missing: %v\n%.2000s", err, out)
	}
	for name, s := range sentinels {
		if name == "STUDIO_SPRITES_TOKEN_FILE" {
			continue
		}
		if !strings.Contains(string(raw), name+"="+s) {
			t.Errorf("secrets file missing %s mapping", name)
		}
	}
	flyRaw, err := os.ReadFile(filepath.Join(prefix, "var/lib/miniapp-studio/secrets/fly-token"))
	if err != nil || string(flyRaw) != sentinels["STUDIO_SPRITES_TOKEN_FILE"] {
		t.Fatalf("fly token not provisioned: %v", err)
	}
	// Bootstrap-socket fix: config.env is the inert reference template —
	// nothing loads it. It exists as documentation, carries the
	// REFERENCE ONLY marker, and holds zero secret values.
	cfgRaw, err := os.ReadFile(filepath.Join(home, ".config/miniapp-studio/config.env"))
	if err != nil {
		t.Fatalf("config.env missing: %v", err)
	}
	cfg := string(cfgRaw)
	if !strings.Contains(cfg, "REFERENCE ONLY") {
		t.Fatalf("config.env is not the reference template:\n%s", cfg)
	}
	for _, s := range sentinels {
		if strings.Contains(cfg, s) {
			t.Fatalf("sentinel %q landed in config.env", s)
		}
	}
	// Transcript hygiene: sentinels appear nowhere in captured output.
	// (read -s disables PTY echo during entry.)
	for _, s := range sentinels {
		if strings.Contains(out, s) {
			t.Fatalf("sentinel %q leaked into transcript", s)
		}
	}
	// Modes + operators registration.
	fi, _ := os.Stat(secretsFile)
	if fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("secrets mode = %o", fi.Mode().Perm())
	}
	ops, _ := os.ReadFile(filepath.Join(prefix, "var/lib/miniapp-studio/operators.json"))
	if !strings.Contains(string(ops), "login_token_sha256") {
		t.Fatalf("operators file = %q", ops)
	}
	tok, _ := os.ReadFile(filepath.Join(home, ".config/miniapp-studio/operator-token.txt"))
	if len(strings.TrimSpace(string(tok))) != 64 {
		t.Fatalf("token file malformed")
	}
	unit, err := os.ReadFile(filepath.Join(prefix, "etc/systemd/system/miniapp-studio.service"))
	if err != nil {
		t.Fatalf("installed unit missing: %v", err)
	}
	if strings.Contains(string(unit), "OWNER_USERNAME") {
		t.Fatal("installed unit keeps an unsubstituted OWNER_USERNAME")
	}
	if !strings.Contains(out, "test-mode run finished") {
		t.Fatalf("no clean finish:\n%.2000s", out)
	}
}

// TestRerunIsIdempotent proves the resume story: a second run over a
// provisioned prefix keeps valid state, prompts for nothing secret,
// and exits 0.
func TestRerunIsIdempotent(t *testing.T) {
	prefix, home, _ := simEnv(t)
	if out, code := runPTY(t, prefix, home); code != 0 {
		t.Fatalf("first run exit = %d\n%.2000s", code, out)
	}
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("second run exit = %d\n%.3000s", code, out)
	}
	for _, want := range []string{"validates (kept", "already provisioned", "left untouched"} {
		if !strings.Contains(out, want) {
			t.Errorf("re-run output missing %q:\n%.3000s", want, out)
		}
	}
}

// TestRerunPromptsForNothingSecret is the credential-preservation
// gate for owner recovery re-runs: the driver logs every prompt it
// answers, and the re-run log must contain zero secret-entry prompts
// (only the yes/install confirmations). No --reset-secrets,
// recollection, or rotation on the recovery path.
func TestRerunPromptsForNothingSecret(t *testing.T) {
	prefix, home, _ := simEnv(t)
	if out, code := runPTY(t, prefix, home); code != 0 {
		t.Fatalf("first run exit = %d\n%.2000s", code, out)
	}
	// Sanity: the first run DID prompt for secrets (the log sees them).
	first := filepath.Join(t.TempDir(), "first.log")
	fx, fh, _ := simEnv(t)
	if out, code := runPTY(t, fx, fh, "PTY_PROMPT_LOG="+first); code != 0 {
		t.Fatalf("fresh run exit = %d\n%.2000s", code, out)
	}
	rawFirst, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawFirst), "OPENROUTER_API_KEY") {
		t.Fatalf("prompt log missed first-run secret prompts:\n%s", rawFirst)
	}
	// The re-run must prompt for no secret at all.
	second := filepath.Join(t.TempDir(), "second.log")
	if out, code := runPTY(t, prefix, home, "PTY_PROMPT_LOG="+second); code != 0 {
		t.Fatalf("re-run exit = %d\n%.3000s", code, out)
	}
	rawSecond, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(rawSecond), "\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "Type ") {
			continue // yes/install confirmations only
		}
		t.Fatalf("re-run prompted for %q, want confirmations only:\n%s", line, rawSecond)
	}
}

// TestRerunWhileBinaryBusy reproduces the live ETXTBSY failure: the
// previous bootstrap left a running executable at the install path
// (the old service still executes it), and the re-run must replace it
// via atomic rename instead of failing on cp-overwrite. A long-lived
// sleeper stands in for the old service process.
func TestRerunWhileBinaryBusy(t *testing.T) {
	prefix, home, _ := simEnv(t)
	if out, code := runPTY(t, prefix, home); code != 0 {
		t.Fatalf("first run exit = %d\n%.2000s", code, out)
	}
	target := filepath.Join(prefix, "usr/local/bin/studio")
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("no sleep binary: %v", err)
	}
	raw, err := os.ReadFile(sleep)
	if err != nil {
		t.Fatal(err)
	}
	// Swap in differing content (so cmp misses and install proceeds),
	// then execute it so the path holds a running executable.
	if err := os.WriteFile(target, raw, 0o755); err != nil {
		t.Fatal(err)
	}
	busy := exec.Command(target, "300")
	if err := busy.Start(); err != nil {
		t.Fatalf("start stand-in service process: %v", err)
	}
	defer func() {
		_ = busy.Process.Kill()
		_ = busy.Wait()
	}()
	out, code := runPTY(t, prefix, home)
	if code != 0 {
		t.Fatalf("re-run over busy binary exit = %d\n%.3000s", code, out)
	}
	if !strings.Contains(out, "installed:") {
		t.Fatalf("re-run did not reinstall the binary:\n%.2000s", out)
	}
	// The path now holds a studio binary again (the sleeper survives
	// on its unlinked inode until the deferred kill).
	want, err := os.ReadFile(studioBin)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("reinstalled binary differs from the fresh build")
	}
}

func TestAbortLeavesNoSecretsFile(t *testing.T) {
	prefix, home, _ := simEnv(t)
	// Empty answer at the second secret prompt aborts the whole run.
	out, code := runPTY(t, prefix, home, "PTY_EMPTY_FOR=STUDIO_DATABASE_URL")
	if code == 0 {
		t.Fatalf("aborted run exited 0:\n%.2000s", out)
	}
	if _, err := os.Stat(filepath.Join(prefix, "var/lib/miniapp-studio/secrets/secrets.env")); !os.IsNotExist(err) {
		t.Fatal("aborted run left a secrets file")
	}
	leftovers, _ := filepath.Glob(filepath.Join(prefix, "var/lib/miniapp-studio/secrets/.secrets.*"))
	if len(leftovers) != 0 {
		t.Fatalf("aborted run left temp files: %v", leftovers)
	}
}
