package pr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func boundFor(t *testing.T, sha string) BoundEvidence {
	t.Helper()
	ev := testEvidence()
	ev.ValidatedSHA = sha
	ev.Seal()
	return ev
}

func currentFor(ev BoundEvidence) CurrentEvidence {
	return CurrentEvidence{
		Snapshot: ev.Snapshot, RunID: ev.RunID,
		PlanID: ev.PlanID, PlanDigest: ev.PlanDigest,
		Checks: append([]CheckVerdict(nil), ev.Checks...),
	}
}

func TestVerifyMergeReadyHappy(t *testing.T) {
	fakeGH(t)
	dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
	gitRun(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
	ev := boundFor(t, sha)
	a := NewGHAdapter(&FakeReader{Current: currentFor(ev)})
	t.Setenv("FAKE_GH_VIEW_JSON", writeJSON(t, viewState(7, sha, "owner", "main", "notes\n"+ev.Block(), "OPEN")))
	rep, err := a.VerifyMergeReady(context.Background(), dir, MergeCheck{
		Repo: "o/r", Base: "main", Number: 7,
		AllowedActors: []string{"owner"}, Tenant: "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Passed) < 6 {
		t.Fatalf("passed = %v (want all gates logged)", rep.Passed)
	}
}

func TestVerifyMergeReadyRefusals(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (string, string, *GHAdapter, BoundEvidence) {
		dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
		gitRun(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
		ev := boundFor(t, sha)
		return dir, sha, NewGHAdapter(&FakeReader{Current: currentFor(ev)}), ev
	}
	mk := func(t *testing.T, a *GHAdapter, dir string, head, author, base, body, state string) MergeCheck {
		t.Helper()
		t.Setenv("FAKE_GH_VIEW_JSON", writeJSON(t, viewState(7, head, author, base, body, state)))
		return MergeCheck{Repo: "o/r", Base: "main", Number: 7, AllowedActors: []string{"owner"}, Tenant: "t"}
	}
	t.Run("repo-mismatch", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		chk := mk(t, a, dir, sha, "owner", "main", ev.Block(), "OPEN")
		chk.Repo = "evil/fork"
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "repo-mismatch")
	})
	t.Run("actor-violation", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		chk := mk(t, a, dir, sha, "intruder", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "actor-violation")
	})
	t.Run("base-retarget", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		chk := mk(t, a, dir, sha, "owner", "evil-base", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "base-mismatch")
	})
	t.Run("already-merged", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		chk := mk(t, a, dir, sha, "owner", "main", ev.Block(), "MERGED")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "pr-state")
	})
	t.Run("body-tampered", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		ev.Checks[0].Verdict = "fail" // seal now stale
		chk := mk(t, a, dir, sha, "owner", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "evidence-tampered")
	})
	t.Run("evidence-stale-checks", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		cur := currentFor(ev)
		cur.Checks[0].Verdict = "fail" // revalidation failed
		a.Reader = &FakeReader{Current: cur}
		chk := mk(t, a, dir, sha, "owner", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "evidence-stale")
	})
	t.Run("evidence-stale-plan", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		cur := currentFor(ev)
		cur.PlanDigest = "sha256:plan-v2" // plan advanced
		a.Reader = &FakeReader{Current: cur}
		chk := mk(t, a, dir, sha, "owner", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "evidence-stale")
	})
	t.Run("sha-substitution", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		// Unrelated head: a TRUE orphan root (no shared
		// history — substitution, not staleness).
		gitRun(t, dir, "checkout", "-q", "--orphan", "stray")
		commitFiles(t, dir, map[string]string{"z.go": "package z\n"}, "stray")
		stray := gitRun(t, dir, "rev-parse", "HEAD")
		gitRun(t, dir, "checkout", "-q", "main")
		_ = sha
		chk := mk(t, a, dir, stray, "owner", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "sha-substitution")
	})
	t.Run("sha-stale-descendant", func(t *testing.T) {
		fakeGH(t)
		dir, sha, a, ev := setup(t)
		// Head moved PAST the validated SHA without
		// revalidation: descendant, not substitution.
		commitFiles(t, dir, map[string]string{"b.go": "package b\n"}, "forward")
		fwd := gitRun(t, dir, "rev-parse", "HEAD")
		_ = sha
		chk := mk(t, a, dir, fwd, "owner", "main", ev.Block(), "OPEN")
		_, err := a.VerifyMergeReady(ctx, dir, chk)
		assertCode(t, err, "sha-stale")
	})
	t.Run("sha-unresolvable", func(t *testing.T) {
		fakeGH(t)
		dir, _, a, ev := setup(t)
		// Unknown locally; the fetch fallback is rewired
		// to an empty LOCAL bare repo (the repo check
		// still sees o/r) so it fails fast with no
		// network. Bounded ctx backstops any dial
		// attempt (never hang hermetically).
		bare := t.TempDir() + "/remote.git"
		if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
			t.Fatal(err)
		}
		gitRun(t, filepath.Dir(bare), "init", "--bare", "-q", bare)
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "url."+bare+".insteadOf")
		t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/o/r.git")
		chk := mk(t, a, dir, strings.Repeat("1", 40), "owner", "main", ev.Block(), "OPEN")
		fctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		_, err := a.VerifyMergeReady(fctx, dir, chk)
		assertCode(t, err, "sha-substitution")
	})
}

func assertCode(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("accepted (want %s refusal)", want)
	}
	if CodeOf(err) != want {
		t.Fatalf("code = %q, err = %v (want %q)", CodeOf(err), err, want)
	}
}
