package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// M3 ci-parity lane fixtures: the DB-lane-absent assertion must
// catch the task reference under whitespace/quoting variation
// AND direct runner invocation, while comments stay silent.
// Fixtures derive from the real ci.yml (all other assertions
// keep passing), plus one injected run line each. Hermetic:
// the checker only greps local files.

func parityRun(t *testing.T, ciYaml string) (string, int) {
	t.Helper()
	py := "bash"
	if _, err := exec.LookPath(py); err != nil {
		t.Skip("bash required for parity tests")
	}
	dir := t.TempDir()
	ci := filepath.Join(dir, "ci.yml")
	if err := os.WriteFile(ci, []byte(ciYaml), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(py, filepath.Join(root, "scripts", "release", "ci-parity.sh"))
	cmd.Env = append(os.Environ(), "CI_YML="+ci)
	cmd.Dir = root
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

func realCI(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestParityLaneClean(t *testing.T) {
	out, code := parityRun(t, realCI(t))
	if code != 0 {
		t.Fatalf("clean tree parity failed (want pass):\n%s", out)
	}
	if !strings.Contains(out, "PASS ci-lane: DB lane not invoked in CI") {
		t.Fatalf("report lacks the lane PASS:\n%s", out)
	}
}

func TestParityLaneEvasions(t *testing.T) {
	base := realCI(t)
	cases := []struct {
		name string
		line string
	}{
		{"double-space task", "      - run: task  release:gates:db\n"},
		{"quoted task", "      - run: task \"release:gates:db\"\n"},
		{"single-quoted task", "      - run: task 'release:gates:db'\n"},
		{"direct runner", "      - run: go run ./cmd/studio dev test --db-only\n"},
		{"direct runner with flags", "      - run: go run ./cmd/studio dev test --db-only --pkgs ./store/\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, code := parityRun(t, base+tc.line)
			if code == 0 {
				t.Fatalf("evasion passed (want fail):\n%s", out)
			}
			if !strings.Contains(out, "FAIL ci-lane:") {
				t.Fatalf("report lacks the lane FAIL:\n%s", out)
			}
		})
	}
}

func TestParityLaneCommentsSilent(t *testing.T) {
	base := realCI(t)
	// Full-line and trailing comments may discuss the lane.
	withComments := base + "# task release:gates:db must never appear below\n" +
		"      - run: task release:gates:hermetic # not release:gates:db\n"
	out, code := parityRun(t, withComments)
	if code != 0 {
		t.Fatalf("comment-only mentions failed (want pass):\n%s", out)
	}
	if !strings.Contains(out, "PASS ci-lane: DB lane not invoked in CI") {
		t.Fatalf("report lacks the lane PASS:\n%s", out)
	}
}
