package pr

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// gitAllowed are the only git argv[0] values the runner
// executes (exactly the ops the adapter needs: resolve,
// branch create, config read, pull-ref fetch, branch push).
// Anything else — notably the merge subcommand — is
// refused before any process spawns. (IsAncestor and
// ArchiveTree shell fixed argv directly — no caller input
// beyond SHAs/paths, which exec passes uninterpreted.)
var gitAllowed = map[string]bool{
	"rev-parse": true, "checkout": true, "config": true,
	"fetch": true, "push": true,
}

// runGit executes one allowlisted git op. argv[0] must be
// allowlisted and no element may be the merge subcommand
// (defense in depth past the structured ops, which never
// emit it).
func runGit(ctx context.Context, dir string, args ...string) ([]byte, error) {
	if len(args) == 0 || !gitAllowed[args[0]] {
		op := "(empty)"
		if len(args) > 0 {
			op = args[0]
		}
		return nil, &Refusal{Code: "tool", Reason: fmt.Sprintf("git op %q not allowlisted", op)}
	}
	for _, a := range args {
		if a == "merge" || strings.HasPrefix(a, "--merge") {
			return nil, &Refusal{Code: "tool", Reason: "git merge surface denied (human-only merge)"}
		}
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("pr: git %s: %w (%s)", args[0], err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// RevParse resolves a revision to its full SHA (refuses
// unknown revisions).
func RevParse(ctx context.Context, dir, rev string) (string, error) {
	out, err := runGit(ctx, dir, "rev-parse", "--verify", rev+"^{commit}")
	if err != nil {
		return "", &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf("revision %q unresolvable", rev)}
	}
	return strings.TrimSpace(string(out)), nil
}

// BranchTip returns a local branch tip (refuses missing branches).
func BranchTip(ctx context.Context, dir, branch string) (string, error) {
	out, err := runGit(ctx, dir, "rev-parse", "--verify", "refs/heads/"+branch)
	if err != nil {
		return "", &Refusal{Code: "tool", Reason: fmt.Sprintf("branch %q missing", branch)}
	}
	return strings.TrimSpace(string(out)), nil
}

// IsAncestor reports whether anc is an ancestor of desc.
// Unknown revisions error (callers fetch-then-retry or
// refuse); unrelated histories report false, nil.
func IsAncestor(ctx context.Context, dir, anc, desc string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "merge-base", "--is-ancestor", anc, desc)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			// Exit 1 = not an ancestor (or unknown rev —
			// callers disambiguate with RevParse).
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// CreateBranch creates branch at sha (adopt-if-same-tip,
// refuse-if-divergent — never moves a branch).
func CreateBranch(ctx context.Context, dir, branch, sha string) error {
	if tip, err := BranchTip(ctx, dir, branch); err == nil {
		if tip == sha {
			return nil
		}
		return &Refusal{Code: "conflict", Reason: fmt.Sprintf("branch %q tips %s (not %s); refusing to move it", branch, shortSHA(tip), shortSHA(sha))}
	}
	if _, err := runGit(ctx, dir, "checkout", "-q", "-b", branch, sha); err != nil {
		return err
	}
	return nil
}

// OriginRepo parses the origin URL to owner/name (https +
// ssh forms; local paths refuse — merge checks need a real
// repo identity). Reads raw config (remote get-url would
// apply insteadOf rewriting — a transport detail, not the
// repo identity).
func OriginRepo(ctx context.Context, dir string) (string, error) {
	out, err := runGit(ctx, dir, "config", "--get", "remote.origin.url")
	if err != nil {
		return "", &Refusal{Code: "repo-mismatch", Reason: "no origin remote"}
	}
	raw := strings.TrimSpace(string(out))
	raw = strings.TrimSuffix(raw, ".git")
	switch {
	case strings.HasPrefix(raw, "https://github.com/"), strings.HasPrefix(raw, "ssh://git@github.com/"):
		raw = raw[strings.Index(raw, "github.com/")+len("github.com/"):]
	case strings.HasPrefix(raw, "git@github.com:"):
		raw = strings.TrimPrefix(raw, "git@github.com:")
	default:
		return "", &Refusal{Code: "repo-mismatch", Reason: fmt.Sprintf("origin %q is not a github repo URL", raw)}
	}
	if strings.Count(raw, "/") != 1 || strings.HasPrefix(raw, "/") || strings.HasSuffix(raw, "/") {
		return "", &Refusal{Code: "repo-mismatch", Reason: fmt.Sprintf("origin %q unparseable as owner/name", raw)}
	}
	return raw, nil
}

// ArchiveTree extracts git-archive(sha) into dest (fresh
// dir): the tree whose digest must equal the snapshot.
func ArchiveTree(ctx context.Context, dir, sha, dest string) error {
	if _, err := RevParse(ctx, dir, sha); err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	arch := exec.CommandContext(ctx, "git", "-C", dir, "archive", "--format=tar", sha)
	unt := exec.CommandContext(ctx, "tar", "-x", "-C", dest)
	pipeR, pipeW := io.Pipe()
	arch.Stdout = pipeW
	unt.Stdin = pipeR
	var untErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		untErr = unt.Run()
	}()
	archErr := arch.Run()
	pipeW.Close()
	<-done
	pipeR.Close()
	if archErr != nil {
		return fmt.Errorf("pr: git archive: %w", archErr)
	}
	if untErr != nil {
		return fmt.Errorf("pr: tar extract: %w", untErr)
	}
	return nil
}

// FetchPullHead fetches the pull pseudo-ref (read-only
// object transfer for ancestry classification when the head
// is unknown locally). Runs under the caller's ctx.
func FetchPullHead(ctx context.Context, dir string, number int) error {
	_, err := runGit(ctx, dir, "fetch", "-q", "origin", fmt.Sprintf("pull/%d/head", number))
	return err
}

// PushBranch pushes the prepared branch (plain push, NEVER
// forced — a non-fast-forward refuses for human review).
func PushBranch(ctx context.Context, dir, branch string) error {
	if _, err := runGit(ctx, dir, "push", "-q", "-u", "origin", branch); err != nil {
		return &Refusal{Code: "tool", Reason: fmt.Sprintf("push %q failed (rejected or unreachable): %v", branch, err)}
	}
	return nil
}

func shortSHA(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
