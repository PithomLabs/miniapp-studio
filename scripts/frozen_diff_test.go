package scripts

// PH4-13 frozen-diff guard fixtures: an intentional change under kernel/,
// t1/ or the v3 contract turns the gate red inside a disposable temp repo.
// The real frozen trees are never touched.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// frozenFixture creates a temp repo with one seed commit and returns its
// root, the base commit, and a runner for the guard.
func frozenFixture(t *testing.T) (string, string, func() (string, int)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git required for frozen-diff fixtures")
	}
	root := t.TempDir()
	gitIn(t, root, "init", "-q")
	if err := os.WriteFile(filepath.Join(root, "seed.txt"), []byte("seed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "seed")
	base := gitIn(t, root, "rev-parse", "HEAD")
	script, err := filepath.Abs(filepath.Join("release", "frozen-diff.sh"))
	if err != nil {
		t.Fatal(err)
	}
	allow := filepath.Join(root, "allow.txt")
	if err := os.WriteFile(allow, []byte("# no approvals\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func() (string, int) {
		cmd := exec.Command("bash", script)
		cmd.Dir = root
		cmd.Env = append(os.Environ(),
			"FROZEN_ROOT="+root, "FROZEN_BASE="+base, "FROZEN_ALLOW="+allow)
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				t.Fatalf("run guard: %v", err)
			}
		}
		return string(out), code
	}
	return root, base, run
}

func commitFile(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "change "+rel)
}

func TestFrozenDiffDetectsFrozenChanges(t *testing.T) {
	for _, rel := range []string{
		"kernel/fake.go",
		"t1/fake.go",
		"plans/api/interface_consolidated_v3.md",
	} {
		t.Run(rel, func(t *testing.T) {
			root, _, run := frozenFixture(t)
			commitFile(t, root, rel, "package fake\n")
			out, code := run()
			if code == 0 {
				t.Fatalf("frozen change passed:\n%s", out)
			}
			if !strings.Contains(out, "FAIL frozen-diff: "+rel) {
				t.Fatalf("report does not name %s:\n%s", rel, out)
			}
		})
	}
}

func TestFrozenDiffCleanAndNonFrozen(t *testing.T) {
	root, _, run := frozenFixture(t)
	if out, code := run(); code != 0 || !strings.Contains(out, "PASS frozen-diff") {
		t.Fatalf("clean repo: code=%d\n%s", code, out)
	}
	commitFile(t, root, "mcp/harmless.go", "package mcp\n")
	if out, code := run(); code != 0 {
		t.Fatalf("non-frozen change failed: code=%d\n%s", code, out)
	}
}

func TestFrozenDiffSeesDirtyAndUntracked(t *testing.T) {
	t.Run("unstaged edit", func(t *testing.T) {
		root, _, run := frozenFixture(t)
		commitFile(t, root, "t1/tracked.go", "package t1\n")
		// Commit is already caught; now make a second dirty edit on top.
		if err := os.WriteFile(filepath.Join(root, "t1", "tracked.go"), []byte("package t1 // dirty\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, code := run(); code == 0 {
			t.Fatalf("dirty frozen edit passed:\n%s", out)
		}
	})
	t.Run("untracked file", func(t *testing.T) {
		root, _, run := frozenFixture(t)
		if err := os.MkdirAll(filepath.Join(root, "kernel"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "kernel", "new.go"), []byte("package kernel\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := run()
		if code == 0 || !strings.Contains(out, "kernel/new.go") {
			t.Fatalf("untracked frozen file: code=%d\n%s", code, out)
		}
	})
}

func TestFrozenDiffApprovalAllowlist(t *testing.T) {
	root, _, run := frozenFixture(t)
	commitFile(t, root, "kernel/approved.go", "package kernel\n")
	if out, code := run(); code == 0 {
		t.Fatalf("unapproved change passed:\n%s", out)
	}
	if err := os.WriteFile(filepath.Join(root, "allow.txt"),
		[]byte("kernel/approved.go # Owner decision TEST-1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := run()
	if code != 0 || !strings.Contains(out, "OK frozen-diff: kernel/approved.go") {
		t.Fatalf("approved change: code=%d\n%s", code, out)
	}
}

func TestFrozenDiffMissingBaseFailsClosed(t *testing.T) {
	root, _, _ := frozenFixture(t)
	script, _ := filepath.Abs(filepath.Join("release", "frozen-diff.sh"))
	cmd := exec.Command("bash", script)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "FROZEN_ROOT="+root, "FROZEN_BASE=0000000000000000000000000000000000000000")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("unresolvable base passed:\n%s", out)
	}
	if !strings.Contains(string(out), "FAIL frozen-diff") {
		t.Fatalf("no fail-closed message:\n%s", out)
	}
}
