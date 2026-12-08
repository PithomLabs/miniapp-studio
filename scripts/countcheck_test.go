package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// M4 countcheck drills: canned test2json streams through the
// nested-lane counter. Pins are exact in all three dimensions;
// any drift, failure, or truncation fails.

func countcheckRun(t *testing.T, args, stream string) (string, int) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 required for countcheck tests")
	}
	dir := t.TempDir()
	st := filepath.Join(dir, "stream.jsonl")
	if err := os.WriteFile(st, []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	argv := append([]string{filepath.Join(root, "scripts", "ci", "countcheck.py")},
		strings.Fields(args)...)
	argv = append(argv, st)
	cmd := exec.Command(py, argv...)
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

const countStream = `{"Action":"run","Package":"p","Test":"A"}
{"Action":"pass","Package":"p","Test":"A"}
{"Action":"run","Package":"p","Test":"B"}
{"Action":"output","Package":"p","Test":"B","Output":"    b_test.go:9: no DSN\n"}
{"Action":"skip","Package":"p","Test":"B"}
{"Action":"pass","Package":"p","Elapsed":0.01}
`

func TestCountcheckExact(t *testing.T) {
	out, code := countcheckRun(t, "--label x --expect-pass 1 --expect-skip 1 --expect-pkskip 0", countStream)
	if code != 0 {
		t.Fatalf("exit=%d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "pass=1 skip=1") || !strings.Contains(out, "clean") {
		t.Fatalf("report lacks counts/verdict:\n%s", out)
	}
}

func TestCountcheckDrift(t *testing.T) {
	// Skip drift either direction fails (a test that starts
	// skipping, or stops skipping, curates the pin).
	for _, args := range []string{
		"--label x --expect-pass 1 --expect-skip 0 --expect-pkskip 0",
		"--label x --expect-pass 1 --expect-skip 2 --expect-pkskip 0",
		"--label x --expect-pass 2 --expect-skip 1 --expect-pkskip 0",
	} {
		out, code := countcheckRun(t, args, countStream)
		if code == 0 {
			t.Fatalf("drift passed for %q (want fail):\n%s", args, out)
		}
		if !strings.Contains(out, "COUNT DRIFT") {
			t.Fatalf("report lacks drift section for %q:\n%s", args, out)
		}
	}
}

func TestCountcheckFailure(t *testing.T) {
	stream := `{"Action":"run","Package":"p","Test":"A"}
{"Action":"fail","Package":"p","Test":"A"}
{"Action":"fail","Package":"p"}
`
	out, code := countcheckRun(t, "--label x --expect-pass 0 --expect-skip 0 --expect-pkskip 0", stream)
	if code == 0 {
		t.Fatalf("failure passed (want fail):\n%s", out)
	}
	if !strings.Contains(out, "FAIL p A") {
		t.Fatalf("report lacks the failure:\n%s", out)
	}
}

func TestCountcheckTruncated(t *testing.T) {
	// A stream cut before completion cannot match exact pins:
	// missing terminal events change the counts.
	stream := `{"Action":"run","Package":"p","Test":"A"}
{"Action":"pass","Package":"p","Test":"A"}
`
	out, code := countcheckRun(t, "--label x --expect-pass 2 --expect-skip 0 --expect-pkskip 0", stream)
	if code == 0 {
		t.Fatalf("truncated stream passed (want fail):\n%s", out)
	}
}
