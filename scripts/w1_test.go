package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// W1 hold-script tests. Mirrors the w0 conventions: static checks plus
// stub-CLI runs (no network, no creds, no live sprites).

func w1Dir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "scripts", "w1")
}

func w1Scripts(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(w1Dir(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sh") {
			out = append(out, filepath.Join(w1Dir(t), e.Name()))
		}
	}
	if len(out) != 4 {
		t.Fatalf("w1 scripts = %d, want 4 (attach/status/renew/detach)", len(out))
	}
	return out
}

func w1Run(t *testing.T, script string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/bin/bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatalf("run %s: %v", script, err)
		}
	}
	return string(out), code
}

func TestW1BashSyntax(t *testing.T) {
	for _, s := range w1Scripts(t) {
		if out, err := exec.Command("/bin/bash", "-n", s).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", s, err, out)
		}
	}
}

func TestW1NoSetX(t *testing.T) {
	for _, s := range w1Scripts(t) {
		raw, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "set -x") {
			t.Errorf("%s enables tracing", s)
		}
	}
}

func TestW1Executable(t *testing.T) {
	for _, s := range w1Scripts(t) {
		fi, err := os.Stat(s)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s not executable", s)
		}
	}
}

func TestW1PreflightUsage(t *testing.T) {
	for _, s := range w1Scripts(t) {
		_, code := w1Run(t, s, []string{"W1_SPRITE=", "PATH=" + os.Getenv("PATH")})
		if code != 2 {
			t.Errorf("%s without W1_SPRITE exited %d, want 2", s, code)
		}
	}
}

// TestW1StubE2E runs status + renew against a stub sprite CLI: no network,
// deterministic hold answers, evidence written to a temp dir.
func TestW1StubE2E(t *testing.T) {
	bin := t.TempDir()
	evDir := t.TempDir()
	// Stateful stub: POST records a fixed new expiry, DELETE clears it
	// (unless STUB_STUCK_HOLD=1), GET reflects the file. Mirrors the
	// proven live shapes (single object / {"tasks": [...]}).
	writeStub(t, bin, "sprite", "#!/usr/bin/env bash\n"+
		"if [ \"$1\" = \"list\" ]; then echo stub-sprite; exit 0; fi\n"+
		"if [ \"$1\" = \"exec\" ]; then\n"+
		"  st=\"${STUB_STATE:-/tmp/w1-stub-no-state}\"\n"+
		"  emit_get() {\n"+
		"    if [ -s \"$st\" ]; then\n"+
		"      echo \"{\\\"expires_at\\\":\\\"$(cat \"$st\")\\\",\\\"name\\\":\\\"studio-mgmt\\\",\\\"started_at\\\":\\\"2026-12-02T10:30:00Z\\\"}\"\n"+
		"      echo 200\n"+
		"    else\n"+
		"      echo 404\n"+
		"    fi\n"+
		"  }\n"+
		"  case \"$*\" in\n"+
		"    *-X\\ POST*) if [ -s \"$st\" ]; then echo 409; exit 0; fi; echo '2026-12-02T12:00:00Z' >\"$st\"; echo 201; exit 0;;\n"+
		"    *-X\\ DELETE*) if [ \"${STUB_STUCK_HOLD:-0}\" != \"1\" ]; then rm -f \"$st\"; fi; echo 204; exit 0;;\n"+
		"    *) emit_get; exit 0;;\n"+
		"  esac\n"+
		"fi\n"+
		"echo \"stub sprite: unexpected $*\" >&2; exit 9\n")
	baseEnv := []string{
		"PATH=" + bin + ":" + os.Getenv("PATH"),
		"W1_SPRITE=stub-sprite",
		"W0_EVIDENCE_DIR=" + evDir,
	}
	mkstate := func(t *testing.T, content string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "holdstate")
		if content != "" {
			if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	status := filepath.Join(w1Dir(t), "hold-status.sh")
	env := append(append([]string{}, baseEnv...), "STUB_STATE="+mkstate(t, "2026-12-02T11:00:00Z"))
	out, code := w1Run(t, status, env)
	if code != 0 {
		t.Fatalf("hold-status stub run exited %d: %.500s", code, out)
	}
	_, env1 := readEvidence(t, evDir, "hold-status")
	res, _ := env1["result"].(map[string]any)
	if res["present"] != true || res["expires_at"] != "2026-12-02T11:00:00Z" {
		t.Fatalf("status evidence = %v", res)
	}
	renew := filepath.Join(w1Dir(t), "hold-renew.sh")
	env = append(append([]string{}, baseEnv...), "STUB_STATE="+mkstate(t, "2026-12-02T11:00:00Z"))
	out, code = w1Run(t, renew, env)
	if code != 0 {
		t.Fatalf("hold-renew stub run exited %d: %.500s", code, out)
	}
	_, env2 := readEvidence(t, evDir, "hold-renew")
	res2, _ := env2["result"].(map[string]any)
	if res2["present"] != true || res2["advanced"] != true {
		t.Fatalf("renew evidence = %v", res2)
	}
	// Stuck hold: DELETE ignored, POST 409s on the survivor. The tie
	// would pass on expiry alone; the status gates must refuse it.
	stuck := append(append([]string{}, baseEnv...),
		"STUB_STATE="+mkstate(t, "2026-12-02T11:00:00Z"), "STUB_STUCK_HOLD=1")
	out, code = w1Run(t, renew, stuck)
	if code != 1 {
		t.Fatalf("stuck renew exited %d, want 1", code)
	}
	attach := filepath.Join(w1Dir(t), "hold-attach.sh")
	env = append(append([]string{}, baseEnv...), "STUB_STATE="+mkstate(t, ""))
	out, code = w1Run(t, attach, env)
	if code != 0 {
		t.Fatalf("hold-attach stub run exited %d: %.500s", code, out)
	}
	detach := filepath.Join(w1Dir(t), "hold-detach.sh")
	env = append(append([]string{}, baseEnv...), "STUB_STATE="+mkstate(t, "2026-12-02T11:00:00Z"))
	out, code = w1Run(t, detach, env)
	if code != 0 {
		t.Fatalf("hold-detach stub run exited %d: %.500s", code, out)
	}
	// A stuck hold (DELETE ignored) must report failure, not success.
	env = append(append([]string{}, baseEnv...),
		"STUB_STATE="+mkstate(t, "2026-12-02T11:00:00Z"), "STUB_STUCK_HOLD=1")
	out, code = w1Run(t, detach, env)
	if code != 1 || !strings.Contains(out, "still visible") {
		t.Fatalf("hold-detach stuck run exited %d: %.500s", code, out)
	}
}
