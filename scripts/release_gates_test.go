package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runGateScenario sources the gates lib in an isolated subshell,
// runs the given gate script, and returns (exit code, transcript).
func runGateScenario(t *testing.T, script string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "out.log")
	trdir := filepath.Join(dir, "tr")
	if err := os.MkdirAll(trdir, 0o755); err != nil {
		t.Fatal(err)
	}
	lib, err := filepath.Abs(filepath.Join("release", "gates_lib.sh"))
	if err != nil {
		t.Fatal(err)
	}
	// Physical isolation AND fake gates: the lib path is real, every
	// gate command is a stub (true/false/exit-125/missing binary).
	full := "set -u\nGATES_OUT=" + out + "\nGATES_TRDIR=" + trdir + "\n. " + lib + "\n" + script + "\ngates_exit\n"
	cmd := exec.Command("bash", "-c", full)
	combined, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("run: %v", err)
		}
	}
	raw, rerr := os.ReadFile(out)
	if rerr != nil {
		t.Fatalf("evidence log missing: %v\n%s", rerr, combined)
	}
	return code, string(raw)
}

func TestGatesLib_AllGreenExitsZero(t *testing.T) {
	code, out := runGateScenario(t, "gate_run ok-a true\ngate_run ok-b true\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\n%s", code, out)
	}
	if !strings.Contains(out, "PASS ok-a") || !strings.Contains(out, "PASS ok-b") {
		t.Fatalf("missing PASS lines\n%s", out)
	}
}

func TestGatesLib_FailureExitsNonzero(t *testing.T) {
	code, out := runGateScenario(t, "gate_run ok-a true\ngate_run bad-b false\n")
	if code == 0 {
		t.Fatalf("exit = 0 on a red gate\n%s", out)
	}
	if !strings.Contains(out, "FAIL bad-b (exit 1;") {
		t.Fatalf("missing FAIL line with exit code\n%s", out)
	}
	if !strings.Contains(out, "PASS ok-a") {
		t.Fatalf("green gate unreported\n%s", out)
	}
}

func TestGatesLib_MultipleFailuresAllReported(t *testing.T) {
	code, out := runGateScenario(t, "gate_run bad-a false\ngate_run bad-b sh -c 'exit 3'\ngate_run ok-c true\n")
	if code == 0 {
		t.Fatalf("exit = 0 on red gates\n%s", out)
	}
	for _, want := range []string{"FAIL bad-a (exit 1;", "FAIL bad-b (exit 3;", "PASS ok-c"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q\n%s", want, out)
		}
	}
}

func TestGatesLib_SkipIsNotGreen(t *testing.T) {
	code, out := runGateScenario(t, "gate_run ok-a true\ngate_run skip-b sh -c 'exit 125'\n")
	if code == 0 {
		t.Fatalf("exit = 0 with a skipped gate (a skip is not evidence)\n%s", out)
	}
	if !strings.Contains(out, "FAIL skip-b (exit 125") {
		t.Fatalf("missing FAIL line for 125\n%s", out)
	}
}

func TestGatesLib_MissingCommandFails(t *testing.T) {
	code, out := runGateScenario(t, "gate_run ok-a true\ngate_run gone-b nonexistent-binary-xyz-123\n")
	if code == 0 {
		t.Fatalf("exit = 0 with missing command\n%s", out)
	}
	if !strings.Contains(out, "FAIL gone-b (exit 127;") {
		t.Fatalf("missing FAIL line for 127\n%s", out)
	}
}
