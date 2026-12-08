package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// G3B skipcheck tests: canned test2json streams through the
// real checker (hermetic, no go toolchain run, no network).
// Each case pins one verdict dimension; the live gate run
// (evidence, not suite) proves end-to-end wiring.

func skipcheckRun(t *testing.T, allowlist, stream string) (string, int) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 required for skipcheck tests")
	}
	dir := t.TempDir()
	al := filepath.Join(dir, "allow.txt")
	if err := os.WriteFile(al, []byte(allowlist), 0o644); err != nil {
		t.Fatal(err)
	}
	st := filepath.Join(dir, "stream.jsonl")
	if err := os.WriteFile(st, []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(py, filepath.Join(root, "scripts", "ci", "skipcheck.py"), "--allowlist", al, st)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return string(out), code
}

const skipStream = `{"Action":"run","Package":"p","Test":"A"}
{"Action":"output","Package":"p","Test":"A","Output":"=== RUN   A\n"}
{"Action":"pass","Package":"p","Test":"A","Elapsed":0.01}
{"Action":"run","Package":"p","Test":"B"}
{"Action":"output","Package":"p","Test":"B","Output":"    b_test.go:9: no database binding (need local Docker gate or Neon binding)\n"}
{"Action":"skip","Package":"p","Test":"B"}
{"Action":"output","Package":"p","Output":"ok  \tp\t0.02s\n"}
{"Action":"pass","Package":"p","Elapsed":0.02}
`

func TestSkipcheckClean(t *testing.T) {
	out, code := skipcheckRun(t, "p B\n", skipStream)
	if code != 0 {
		t.Fatalf("exit=%d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "ok-skip p B") || !strings.Contains(out, "skipcheck: clean") {
		t.Fatalf("report lacks the allowed skip section:\n%s", out)
	}
}

func TestSkipcheckUnclassified(t *testing.T) {
	out, code := skipcheckRun(t, "# empty\n", skipStream)
	if code == 0 {
		t.Fatalf("unlisted skip passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "UNCLASSIFIED SKIPS") {
		t.Fatalf("report lacks unclassified section:\n%s", out)
	}
}

func TestSkipcheckStale(t *testing.T) {
	out, code := skipcheckRun(t, "p B\np A\n", skipStream)
	if code == 0 {
		t.Fatalf("stale entry passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "STALE") || !strings.Contains(out, "p A") {
		t.Fatalf("report lacks the stale entry:\n%s", out)
	}
}

func TestSkipcheckFailure(t *testing.T) {
	stream := `{"Action":"run","Package":"p","Test":"A"}
{"Action":"output","Package":"p","Test":"A","Output":"--- FAIL: A\n"}
{"Action":"fail","Package":"p","Test":"A","Elapsed":0.01}
{"Action":"fail","Package":"p","Elapsed":0.01}
`
	out, code := skipcheckRun(t, "# empty\n", stream)
	if code == 0 {
		t.Fatalf("test failure passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "FAIL p A") {
		t.Fatalf("report lacks the failure:\n%s", out)
	}
	if strings.Contains(out, "PKG-FAIL") {
		t.Fatalf("mirror package-fail not suppressed:\n%s", out)
	}
}

func TestSkipcheckBuildFail(t *testing.T) {
	stream := `{"Action":"output","Package":"p","Output":"# p\n# [p]\nvet: p/x.go:1: oops\n"}
{"Action":"fail","Package":"p","Elapsed":0}
`
	out, code := skipcheckRun(t, "# empty\n", stream)
	if code == 0 {
		t.Fatalf("package failure passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "PKG-FAIL p") {
		t.Fatalf("report lacks the package failure:\n%s", out)
	}
}

func TestSkipcheckEmptyStream(t *testing.T) {
	// Fail-closed: a truncated/empty stream can never read
	// clean (every allowlist entry goes stale).
	out, code := skipcheckRun(t, "p B\n", "")
	if code == 0 {
		t.Fatalf("empty stream passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "STALE") {
		t.Fatalf("report lacks stale entries:\n%s", out)
	}
}

func TestSkipcheckReasonDrift(t *testing.T) {
	// M2: identity match alone is not enough — an allowlisted
	// skip whose reason lacks the section token must fail.
	allow := "# CLASS (1) [expect: no database binding]\np B\n"
	stream := `{"Action":"run","Package":"p","Test":"B"}
{"Action":"output","Package":"p","Test":"B","Output":"    b_test.go:9: docker daemon exploded\n"}
{"Action":"skip","Package":"p","Test":"B"}
{"Action":"pass","Package":"p","Elapsed":0.01}
`
	out, code := skipcheckRun(t, allow, stream)
	if code == 0 {
		t.Fatalf("reason drift passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "REASON DRIFT") || !strings.Contains(out, "p B") {
		t.Fatalf("report lacks the drift entry:\n%s", out)
	}
}

func TestSkipcheckReasonMatch(t *testing.T) {
	// M2: matching reason passes; output stays readable.
	allow := "# CLASS (1) [expect: no database binding]\np B\n"
	stream := `{"Action":"run","Package":"p","Test":"B"}
{"Action":"output","Package":"p","Test":"B","Output":"    b_test.go:9: no database binding (need local Docker gate or Neon binding)\n"}
{"Action":"skip","Package":"p","Test":"B"}
{"Action":"pass","Package":"p","Elapsed":0.01}
`
	out, code := skipcheckRun(t, allow, stream)
	if code != 0 {
		t.Fatalf("exit=%d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "ok-skip p B :: no database binding") {
		t.Fatalf("report lacks the readable allowed skip:\n%s", out)
	}
}

func TestSkipcheckSectionCount(t *testing.T) {
	// Section entry counts are enforced (misfiled entries fail).
	out, code := skipcheckRun(t, "# CLASS (2) [expect: x]\np B\n", skipStream)
	if code == 0 {
		t.Fatalf("wrong section count passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "section drift") {
		t.Fatalf("report lacks section drift:\n%s", out)
	}
}

func TestSkipcheckWholePackage(t *testing.T) {
	// L2: bare-package allowlist branch in both directions.
	stream := `{"Action":"output","Package":"p","Output":"?   \tp\t[no test files]\n"}
{"Action":"skip","Package":"p"}
`
	if out, code := skipcheckRun(t, "p\n", stream); code != 0 {
		t.Fatalf("allowlisted whole-package skip failed (want pass):\n%s", out)
	}
	out, code := skipcheckRun(t, "# empty\n", stream)
	if code == 0 {
		t.Fatalf("unclassified whole-package skip passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "UNCLASSIFIED WHOLE-PACKAGE") {
		t.Fatalf("report lacks unclassified-package section:\n%s", out)
	}
	ran := "{\"Action\":\"pass\",\"Package\":\"p\",\"Elapsed\":0.01}\n"
	out, code = skipcheckRun(t, "p\n", ran)
	if code == 0 {
		t.Fatalf("whole-package entry that ran passed (want stale fail):\n%s", out)
	}
	if !strings.Contains(out, "STALE") {
		t.Fatalf("report lacks stale package entry:\n%s", out)
	}
}

func TestSkipcheckMalformedLines(t *testing.T) {
	// L2: garbage lines are tolerated ONLY when terminal events
	// still prove the verdict; a stream whose failures vanish
	// with the garbage is NOT clean — here every allowlisted
	// skip survives, so the gate passes (documents the
	// pipefail companion: producer death fails the lane).
	stream := "NOT-JSON {{{ garbage\n" + skipStream
	out, code := skipcheckRun(t, "p B\n", stream)
	if code != 0 {
		t.Fatalf("exit=%d, want 0 (garbage tolerated, verdict intact):\n%s", code, out)
	}
	if !strings.Contains(out, "skipcheck: clean") {
		t.Fatalf("report lacks clean verdict:\n%s", out)
	}
}

func TestHermeticGateScript(t *testing.T) {
	// Static checks on the runner (live execution is gate
	// evidence, not suite — too slow/flaky for unit runs).
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "scripts", "ci", "hermetic-gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, want := range []string{"-count=1", "-p 1", "skipcheck.py", "--allowlist", "python3", "set -u", "pipefail"} {
		if !strings.Contains(body, want) {
			t.Fatalf("hermetic-gate.sh lacks %q", want)
		}
	}
	if out, err := exec.Command("bash", "-n", filepath.Join(root, "scripts", "ci", "hermetic-gate.sh")).CombinedOutput(); err != nil {
		t.Fatalf("bash -n: %v\n%s", err, out)
	}
	// The shipped allowlist parses non-empty (guards against
	// committing an empty/placeholder list).
	raw, err = os.ReadFile(filepath.Join(root, "scripts", "ci", "skip-allowlist.txt"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			n++
		}
	}
	if n < 400 {
		t.Fatalf("allowlist entries = %d (want the curated ~439)", n)
	}
}
