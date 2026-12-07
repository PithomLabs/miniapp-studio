package pr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// ghAllowed pins the exact subcommand pairs the runner
// executes (read ops + pr create only). Everything else is
// refused before any process spawns — the surface that
// merges, approves, or shells generic API calls cannot be
// reached through this runner.
var ghAllowed = map[string]bool{
	"pr create": true, "pr view": true, "pr list": true,
	"repo view": true, "--version": true,
}

// GHAdapter implements Adapter over the owner's gh.
type GHAdapter struct {
	Reader EvidenceReader
}

// NewGHAdapter binds the adapter to an evidence reader.
func NewGHAdapter(r EvidenceReader) *GHAdapter {
	return &GHAdapter{Reader: r}
}

// gh executes one allowlisted gh op (argv pinned by the
// structured constructors; raw argv never escapes them).
func (a *GHAdapter) gh(ctx context.Context, dir string, args ...string) ([]byte, error) {
	op := ""
	if len(args) > 0 {
		op = args[0]
		if len(args) > 1 && op != "--version" {
			op += " " + args[1]
		}
	}
	if !ghAllowed[op] {
		return nil, &Refusal{Code: "tool", Reason: fmt.Sprintf("gh op %q not allowlisted", op)}
	}
	for _, x := range args {
		if x == "merge" || strings.HasPrefix(x, "--merge") || x == "--approve" {
			return nil, &Refusal{Code: "tool", Reason: "gh merge/approve surface denied (human-only merge)"}
		}
	}
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		if _, look := exec.LookPath("gh"); look != nil {
			return nil, &Refusal{Code: "tool", Reason: "gh binary missing (owner installs gh; Studio adds no dependency)"}
		}
		return out, fmt.Errorf("pr: gh %s: %w (%s)", op, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// git shells one git op through the shared runner (method
// form for the denial tests; ops use the package funcs).
func (a *GHAdapter) git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return runGit(ctx, dir, args...)
}

// ghVersion records the gh provenance line (missing binary
// refuses — the adapter never runs blind).
func (a *GHAdapter) ghVersion(ctx context.Context) (string, error) {
	out, err := a.gh(ctx, "", "--version")
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(string(out))
	if i := strings.Index(line, "\n"); i >= 0 {
		line = line[:i]
	}
	return line, nil
}

// PrepareBranch creates branch at validatedSHA and proves
// tree(SHA) == snapshot (archive + shared DigestTree).
func (a *GHAdapter) PrepareBranch(ctx context.Context, repoDir, branch, validatedSHA, snapshot string) error {
	if branch == "" || validatedSHA == "" || snapshot == "" {
		return &Refusal{Code: "tool", Reason: "branch, validated SHA, and snapshot all required"}
	}
	sha, err := RevParse(ctx, repoDir, validatedSHA)
	if err != nil {
		return err
	}
	if err := CreateBranch(ctx, repoDir, branch, sha); err != nil {
		return err
	}
	// Correspondence: the archived tree at SHA must digest
	// to the validated snapshot (substitution fails here,
	// before any branch is pushed or PR opened).
	tmp, err := os.MkdirTemp("", "pr-prepare-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	extract := filepath.Join(tmp, "tree")
	if err := ArchiveTree(ctx, repoDir, sha, extract); err != nil {
		return err
	}
	td, err := admit.DigestTree(extract)
	if err != nil {
		return err
	}
	if td.Digest != snapshot {
		return &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf(
			"tree(%s) digests %s, not the validated snapshot %s (wrong SHA or export-filtered archive)",
			shortSHA(sha), shortSHA(td.Digest), shortSHA(snapshot))}
	}
	return nil
}

// OpenPR pushes the branch and opens (or adopts) the PR with
// the sealed evidence block.
func (a *GHAdapter) OpenPR(ctx context.Context, repoDir string, req OpenRequest) (PR, error) {
	var zero PR
	if req.Repo == "" || req.Branch == "" || req.Base == "" || req.Title == "" {
		return zero, &Refusal{Code: "tool", Reason: "repo, branch, base, and title required"}
	}
	tip, err := BranchTip(ctx, repoDir, req.Branch)
	if err != nil {
		return zero, err
	}
	if tip != req.Evidence.ValidatedSHA {
		// Resolve short SHAs before refusing (operator may
		// pass an abbreviated validated SHA).
		full, rerr := RevParse(ctx, repoDir, req.Evidence.ValidatedSHA)
		if rerr != nil || full != tip {
			return zero, &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf(
				"branch %q tips %s, not the validated %s (prepare first)",
				req.Branch, shortSHA(tip), shortSHA(req.Evidence.ValidatedSHA))}
		}
	}
	ghv, err := a.ghVersion(ctx)
	if err != nil {
		return zero, err
	}
	ev := req.Evidence
	ev.GHVersion = ghv
	ev.Seal()
	// Adopt-or-create: an existing PR for the branch with
	// IDENTICAL evidence is adopted; divergent evidence is
	// a conflict (never auto-updated — a human closes it).
	existing, err := a.listByHead(ctx, repoDir, req.Repo, req.Branch)
	if err != nil {
		return zero, err
	}
	if len(existing) > 0 {
		st, err := a.ViewPR(ctx, repoDir, req.Repo, existing[0].Number)
		if err != nil {
			return zero, err
		}
		bound, err := ParseEvidenceBlock(st.Body)
		if err != nil {
			return zero, err
		}
		if err := bound.VerifySeal(); err != nil {
			return zero, err
		}
		if bound.Envelope != ev.Envelope {
			return zero, &Refusal{Code: "conflict", Reason: fmt.Sprintf(
				"PR #%d for %q binds different evidence (close it before re-opening)", st.Number, req.Branch)}
		}
		return PR{Number: st.Number, URL: existing[0].URL, HeadSHA: st.HeadSHA}, nil
	}
	if err := PushBranch(ctx, repoDir, req.Branch); err != nil {
		return zero, err
	}
	bodyFile, err := os.CreateTemp("", "pr-body-*.md")
	if err != nil {
		return zero, err
	}
	defer os.Remove(bodyFile.Name())
	body := req.Title + "\n\n" + ev.Block()
	if _, err := bodyFile.WriteString(body); err != nil {
		bodyFile.Close()
		return zero, err
	}
	bodyFile.Close()
	out, err := a.gh(ctx, repoDir, "pr", "create",
		"--repo", req.Repo, "--title", req.Title,
		"--body-file", bodyFile.Name(),
		"--base", req.Base, "--head", req.Branch)
	if err != nil {
		return zero, err
	}
	number, url := parsePRURL(strings.TrimSpace(string(out)))
	if number == 0 {
		return zero, &Refusal{Code: "tool", Reason: fmt.Sprintf("gh pr create printed unparseable output %q", strings.TrimSpace(string(out)))}
	}
	// View-back: confirm the number maps to our PR at our SHA.
	st, err := a.ViewPR(ctx, repoDir, req.Repo, number)
	if err != nil {
		return zero, err
	}
	if st.HeadSHA != ev.ValidatedSHA {
		return zero, &Refusal{Code: "conflict", Reason: fmt.Sprintf(
			"created PR #%d heads %s (not the validated %s)", number, shortSHA(st.HeadSHA), shortSHA(ev.ValidatedSHA))}
	}
	return PR{Number: number, URL: url, HeadSHA: st.HeadSHA}, nil
}

type listedPR struct {
	Number  int    `json:"number"`
	HeadSHA string `json:"headRefOid"`
	URL     string `json:"url"`
}

func (a *GHAdapter) listByHead(ctx context.Context, repoDir, repo, head string) ([]listedPR, error) {
	out, err := a.gh(ctx, repoDir, "pr", "list", "--head", head, "--repo", repo, "--json", "number,headRefOid,url")
	if err != nil {
		return nil, err
	}
	var list []listedPR
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, &Refusal{Code: "tool", Reason: fmt.Sprintf("gh pr list undecodable: %v", err)}
	}
	return list, nil
}

// ViewPR reads PR state.
func (a *GHAdapter) ViewPR(ctx context.Context, repoDir, repo string, number int) (PRState, error) {
	var zero PRState
	out, err := a.gh(ctx, repoDir, "pr", "view", strconv.Itoa(number),
		"--repo", repo, "--json", "number,headRefOid,author,baseRefName,body,state")
	if err != nil {
		return zero, err
	}
	var v struct {
		Number int    `json:"number"`
		Head   string `json:"headRefOid"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		Base  string `json:"baseRefName"`
		Body  string `json:"body"`
		State string `json:"state"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return zero, &Refusal{Code: "tool", Reason: fmt.Sprintf("gh pr view undecodable: %v", err)}
	}
	return PRState{Number: v.Number, HeadSHA: v.Head, Author: v.Author.Login, Base: v.Base, Body: v.Body, State: v.State}, nil
}

// parsePRURL extracts (number, url) from gh pr create output.
func parsePRURL(out string) (int, string) {
	url := strings.TrimSpace(out)
	i := strings.LastIndex(url, "/pull/")
	if i < 0 {
		return 0, ""
	}
	n, err := strconv.Atoi(strings.TrimSpace(url[i+len("/pull/"):]))
	if err != nil {
		return 0, ""
	}
	return n, url
}
