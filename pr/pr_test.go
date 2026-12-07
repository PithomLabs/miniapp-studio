package pr

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// gitPath returns the git binary or skips (tooled hermetic:
// git is required like docker, never faked).
func gitPath(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("git")
	if err != nil {
		t.Skipf("git unavailable: %v", err)
	}
	return p
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	gitPath(t)
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_NOSYSTEM=1", "HOME="+t.TempDir(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// testRepo inits a repo with files committed on main,
// returning dir + HEAD sha.
func testRepo(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	gitRun(t, dir, "init", "-b", "main", "-q")
	commitFiles(t, dir, files, "init")
	sha := gitRun(t, dir, "rev-parse", "HEAD")
	return dir, sha
}

func commitFiles(t *testing.T, dir string, files map[string]string, msg string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "-c", "commit.gpgsign=false", "commit", "-qm", msg)
}

func testEvidence() BoundEvidence {
	return BoundEvidence{
		Snapshot:     "sha256:snap",
		ValidatedSHA: strings.Repeat("a", 40),
		PlanID:       "plan-1",
		PlanDigest:   "sha256:plan",
		ApprovalRef:  "appr-1",
		Checks: []CheckVerdict{
			{Name: "go-test", Version: "go1.24", Verdict: "pass"},
			{Name: "go-vet", Version: "go1.24", Verdict: "pass"},
		},
		RunID: "run-1",
	}
}

func TestEnvelopeSealRoundTrip(t *testing.T) {
	b := testEvidence()
	b.Seal()
	if b.Envelope == "" {
		t.Fatal("empty envelope")
	}
	if err := b.VerifySeal(); err != nil {
		t.Fatalf("fresh seal rejected: %v", err)
	}
	// Checks order-insensitive (sorted at seal).
	shuffled := testEvidence()
	shuffled.Checks[0], shuffled.Checks[1] = shuffled.Checks[1], shuffled.Checks[0]
	shuffled.Seal()
	if shuffled.Envelope != b.Envelope {
		t.Fatal("envelope depends on check order")
	}
	// RunID/GHVersion are provenance (outside the seal):
	// identical verdicts revalidated under a new run stay current.
	reval := testEvidence()
	reval.RunID = "run-2"
	reval.Seal()
	if reval.Envelope != b.Envelope {
		t.Fatal("run id leaks into the envelope (revalidation would false-stale)")
	}
	// Any bound-field tamper breaks the seal.
	for _, mutate := range []func(*BoundEvidence){
		func(e *BoundEvidence) { e.Checks[0].Verdict = "fail" },
		func(e *BoundEvidence) { e.PlanDigest = "sha256:evil" },
		func(e *BoundEvidence) { e.ValidatedSHA = strings.Repeat("b", 40) },
		func(e *BoundEvidence) { e.ApprovalRef = "appr-evil" },
		func(e *BoundEvidence) { e.Checks = append(e.Checks, CheckVerdict{Name: "x", Verdict: "pass"}) },
	} {
		tampered := testEvidence()
		tampered.Seal()
		mutate(&tampered)
		if err := tampered.VerifySeal(); err == nil {
			t.Fatalf("tamper accepted: %+v", tampered)
		} else if CodeOf(err) != "evidence-tampered" {
			t.Fatalf("tamper code = %q (want evidence-tampered)", CodeOf(err))
		}
	}
}

func TestEvidenceBlockRoundTrip(t *testing.T) {
	b := testEvidence()
	b.Seal()
	body := "## Title\n\nSome prose.\n\n" + b.Block() + "\n\nMore prose.\n"
	back, err := ParseEvidenceBlock(body)
	if err != nil {
		t.Fatal(err)
	}
	if back.Envelope != b.Envelope || back.Snapshot != b.Snapshot {
		t.Fatalf("round trip drifted: %+v", back)
	}
	if err := back.VerifySeal(); err != nil {
		t.Fatalf("parsed seal rejected: %v", err)
	}
	if _, err := ParseEvidenceBlock("no block here"); err == nil {
		t.Fatal("missing block parsed (want refusal)")
	}
}

func TestDigestTreeArchiveCorrespondence(t *testing.T) {
	// Foundation of PrepareBranch: a git-archived tree
	// digests EXACTLY like the worktree (shared traversal
	// excludes .git/dotfiles on both sides and INCLUDES
	// vendor/ on both sides — committed vendor bytes are
	// identity on each end).
	dir, _ := testRepo(t, map[string]string{
		"miniapp.json":       "{\"id\":\"c\"}\n",
		"main.go":            "package main\n",
		"vendor/v/v.go":      "package v\n",
		"vendor/modules.txt": "modules\n",
	})
	want, err := admit.DigestTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	sha := gitRun(t, dir, "rev-parse", "HEAD")
	out := t.TempDir()
	if err := ArchiveTree(context.Background(), dir, sha, out); err != nil {
		t.Fatal(err)
	}
	got, err := admit.DigestTree(out)
	if err != nil {
		t.Fatal(err)
	}
	if got.Digest != want.Digest {
		t.Fatalf("archive %s != worktree %s", got.Digest, want.Digest)
	}
}

func TestPrepareBranch(t *testing.T) {
	ctx := context.Background()
	a := NewGHAdapter(&FakeReader{})
	dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
	td, err := admit.DigestTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Happy: branch created at SHA, correspondence proven.
	if err := a.PrepareBranch(ctx, dir, "feat-x", sha, td.Digest); err != nil {
		t.Fatal(err)
	}
	if tip, err := BranchTip(ctx, dir, "feat-x"); err != nil || tip != sha {
		t.Fatalf("tip = %s %v (want %s)", tip, err, sha)
	}
	// Idempotent re-prepare of the same tip.
	if err := a.PrepareBranch(ctx, dir, "feat-x", sha, td.Digest); err != nil {
		t.Fatalf("re-prepare refused: %v", err)
	}
	// Unknown SHA refused (nothing created).
	if err := a.PrepareBranch(ctx, dir, "feat-y", strings.Repeat("0", 40), td.Digest); err == nil {
		t.Fatal("unknown SHA prepared (want refusal)")
	}
	// Correspondence mismatch refused: valid SHA, wrong tree.
	commitFiles(t, dir, map[string]string{"b.go": "package b\n"}, "second")
	sha2 := gitRun(t, dir, "rev-parse", "HEAD")
	if err := a.PrepareBranch(ctx, dir, "feat-z", sha2, td.Digest); err == nil {
		t.Fatal("tree/SHA mismatch prepared (want refusal)")
	} else if CodeOf(err) != "sha-substitution" {
		t.Fatalf("mismatch code = %q (want sha-substitution)", CodeOf(err))
	}
	// Existing branch on a different tip refused (never moved).
	if err := a.PrepareBranch(ctx, dir, "feat-x", sha2, td.Digest); err == nil {
		t.Fatal("divergent re-prepare moved the branch (want refusal)")
	}
}

func TestOriginRepoParsing(t *testing.T) {
	dir, _ := testRepo(t, map[string]string{"a": "b"})
	for i, url := range []string{
		"https://github.com/Acme/widgets.git",
		"https://github.com/Acme/widgets",
		"git@github.com:Acme/widgets.git",
		"ssh://git@github.com/Acme/widgets",
	} {
		if i == 0 {
			gitRun(t, dir, "remote", "add", "origin", url)
		} else {
			gitRun(t, dir, "remote", "set-url", "origin", url)
		}
		want := "Acme/widgets"
		got, err := OriginRepo(context.Background(), dir)
		if err != nil || got != want {
			t.Fatalf("origin %s -> %q %v (want %q)", url, got, err, want)
		}
	}
}
