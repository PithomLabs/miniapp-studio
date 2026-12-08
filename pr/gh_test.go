package pr

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// fakeGH installs a failing-closed fake gh on PATH: canned
// outputs via env files, argv logged for pins, anything
// unexpected exits 3 (emission drift fails every test).
func fakeGH(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	script := `#!/usr/bin/env bash
echo "$@" >> "$FAKE_GH_ARGV_LOG"
if [ "$1" = "--version" ]; then echo "${FAKE_GH_VERSION:-gh version 2.0.0 (test)}"; exit 0; fi
case "$1 $2" in
  "pr create") echo "${FAKE_GH_CREATE_URL:-https://github.com/o/r/pull/7}" ;;
  "pr view") if [ -z "$FAKE_GH_VIEW_JSON" ]; then echo "fake-gh: view with no canned JSON" >&2; exit 3; fi; cat "$FAKE_GH_VIEW_JSON" ;;
  "pr list") if [ -n "$FAKE_GH_LIST_JSON" ]; then cat "$FAKE_GH_LIST_JSON"; else echo "[]"; fi ;;
  *) echo "fake-gh: unexpected: $*" >&2; exit 3 ;;
esac
`
	p := filepath.Join(bin, "gh")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("FAKE_GH_ARGV_LOG", filepath.Join(bin, "argv.log"))
	return bin
}

func ghArgv(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(os.Getenv("FAKE_GH_ARGV_LOG"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func writeJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "canned.json")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func viewState(number int, head, author, base, body, state string) map[string]any {
	return map[string]any{
		"number": number, "headRefOid": head,
		"author":      map[string]any{"login": author},
		"baseRefName": base, "body": body, "state": state,
	}
}

func TestOpenPR(t *testing.T) {
	ctx := context.Background()
	fakeGH(t)
	dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
	gitRun(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
	// Remote for the push: a local bare repo stands in for
	// origin (hermetic push, no network).
	bare := t.TempDir() + "/remote.git"
	gitRun(t, bareParent(t, bare), "init", "--bare", "-q", bare)
	gitRun(t, dir, "remote", "set-url", "origin", bare)
	gitRun(t, dir, "push", "-q", "origin", "main")
	a := NewGHAdapter(&FakeReader{})
	ev := testEvidence()
	ev.ValidatedSHA = sha
	td := mustDigest(t, dir)
	if err := a.PrepareBranch(ctx, dir, "feat-pr", sha, td.Digest); err != nil {
		t.Fatal(err)
	}
	ev.Seal()
	t.Setenv("FAKE_GH_VIEW_JSON", writeJSON(t, viewState(7, sha, "owner", "main", "x\n"+ev.Block(), "OPEN")))
	pr, err := a.OpenPR(ctx, dir, OpenRequest{
		Repo: "o/r", Branch: "feat-pr", Base: "main",
		Title: "feat", Evidence: ev,
	})
	if err != nil {
		t.Fatal(err)
	}
	if pr.Number != 7 {
		t.Fatalf("pr = %+v (want number 7 from canned URL)", pr)
	}
	// Argv pins: exact gh emissions (any new emission fails
	// here until pinned + reviewed).
	argv := ghArgv(t)
	want := []string{
		"--version",
		"pr list --head feat-pr --repo o/r --json number,headRefOid,url",
	}
	var creates int
	for _, line := range argv {
		if strings.HasPrefix(line, "pr create ") {
			creates++
			for _, wantFlag := range []string{"--repo o/r", "--title feat", "--base main", "--head feat-pr", "--body-file"} {
				if !strings.Contains(line, wantFlag) {
					t.Fatalf("create argv lacks %q: %s", wantFlag, line)
				}
			}
		}
	}
	if creates != 1 {
		t.Fatalf("creates = %d (want 1); argv=%v", creates, argv)
	}
	for i, w := range want {
		if argv[i] != w {
			t.Fatalf("argv[%d] = %q (want %q)\nall: %v", i, argv[i], w, argv)
		}
	}
	// The pushed branch exists on the remote at the SHA.
	got := gitRun(t, bare, "rev-parse", "refs/heads/feat-pr")
	if got != sha {
		t.Fatalf("remote tip = %s (want %s)", got, sha)
	}
}

func TestOpenPRAdoptsIdentical(t *testing.T) {
	ctx := context.Background()
	fakeGH(t)
	dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
	bare := t.TempDir() + "/remote.git"
	gitRun(t, bareParent(t, bare), "init", "--bare", "-q", bare)
	gitRun(t, dir, "remote", "add", "origin", bare)
	gitRun(t, dir, "push", "-q", "origin", "main")
	a := NewGHAdapter(&FakeReader{})
	ev := testEvidence()
	ev.ValidatedSHA = sha
	ev.Seal()
	if err := a.PrepareBranch(ctx, dir, "feat-x", sha, mustDigest(t, dir).Digest); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_GH_LIST_JSON", writeJSON(t, []any{
		map[string]any{"number": 9, "headRefOid": sha, "url": "https://github.com/o/r/pull/9"},
	}))
	t.Setenv("FAKE_GH_VIEW_JSON", writeJSON(t, viewState(9, sha, "owner", "main", "x\n"+ev.Block(), "OPEN")))
	pr, err := a.OpenPR(ctx, dir, OpenRequest{Repo: "o/r", Branch: "feat-x", Base: "main", Title: "t", Evidence: ev})
	if err != nil {
		t.Fatal(err)
	}
	if pr.Number != 9 {
		t.Fatalf("adopted pr = %+v (want existing 9)", pr)
	}
	for _, line := range ghArgv(t) {
		if strings.HasPrefix(line, "pr create ") {
			t.Fatal("adopt path created a duplicate PR")
		}
	}
}

func TestOpenPRConflictsOnDivergentEvidence(t *testing.T) {
	ctx := context.Background()
	fakeGH(t)
	dir, sha := testRepo(t, map[string]string{"a.go": "package a\n"})
	a := NewGHAdapter(&FakeReader{})
	ev := testEvidence()
	ev.ValidatedSHA = sha
	ev.Seal()
	if err := a.PrepareBranch(ctx, dir, "feat-x", sha, mustDigest(t, dir).Digest); err != nil {
		t.Fatal(err)
	}
	other := testEvidence()
	other.ValidatedSHA = sha
	other.PlanDigest = "sha256:other-plan"
	other.Seal()
	t.Setenv("FAKE_GH_LIST_JSON", writeJSON(t, []any{
		map[string]any{"number": 9, "headRefOid": sha, "url": "https://github.com/o/r/pull/9"},
	}))
	t.Setenv("FAKE_GH_VIEW_JSON", writeJSON(t, viewState(9, sha, "owner", "main", other.Block(), "OPEN")))
	_, err := a.OpenPR(ctx, dir, OpenRequest{Repo: "o/r", Branch: "feat-x", Base: "main", Title: "t", Evidence: ev})
	if err == nil {
		t.Fatal("divergent existing PR adopted (want conflict refusal)")
	}
	if CodeOf(err) != "conflict" {
		t.Fatalf("code = %q (want conflict)", CodeOf(err))
	}
}

func TestRunnerDeniesMergeSurface(t *testing.T) {
	fakeGH(t)
	a := NewGHAdapter(&FakeReader{})
	ctx := context.Background()
	// Structured ops never emit these; the runner denies them
	// even if constructed by hand (defense in depth).
	for _, argv := range [][]string{
		{"pr", "merge", "7"},
		{"pr", "review", "--approve"},
		{"api", "repos/o/r/pulls/7/merge"},
		{"pr", "create", "--merge"},
	} {
		if _, err := a.gh(ctx, t.TempDir(), argv...); err == nil {
			t.Fatalf("gh %v allowed (want denial)", argv)
		}
	}
	if _, err := a.git(ctx, t.TempDir(), "merge", "x"); err == nil {
		t.Fatal("git merge allowed (want denial)")
	}
}

func TestGHMissingRefuses(t *testing.T) {
	// PATH with no gh at all (ghVersion shells out).
	t.Setenv("PATH", t.TempDir())
	a := NewGHAdapter(&FakeReader{})
	if _, err := a.ghVersion(context.Background()); err == nil {
		t.Fatal("missing gh accepted (want refusal)")
	} else if CodeOf(err) != "tool" {
		t.Fatalf("code = %q (want tool)", CodeOf(err))
	}
}

func bareParent(t *testing.T, bare string) string {
	t.Helper()
	d := filepath.Dir(bare)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

func mustDigest(t *testing.T, dir string) admit.TreeDigest {
	t.Helper()
	td, err := admit.DigestTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	return td
}
