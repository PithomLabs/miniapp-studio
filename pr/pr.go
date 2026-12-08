// Package pr is the GitHub PR adapter (W8): a typed
// gh-subprocess surface that prepares branches from
// validated snapshots, opens PRs with bound validation
// evidence, and enforces merge checks. It reuses the
// owner's gh auth (no new dependencies) and it NEVER
// merges, approves, or self-approves: no such method
// exists, the runners deny the subcommands, argv pins lock
// every emission, and a repo-grep test fails the build if
// the strings ever appear. Human-only merge is unchanged.
package pr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// CheckVerdict is one bound check outcome (name/version/
// verdict — evidence bodies stay in the store, not the PR).
type CheckVerdict struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Verdict string `json:"verdict"`
}

// BoundEvidence is the validation bundle a PR carries. The
// envelope seals the verdict fields; RunID/GHVersion are
// provenance (a revalidation with identical verdicts stays
// current under a new run id).
type BoundEvidence struct {
	Snapshot     string         `json:"snapshot"`
	ValidatedSHA string         `json:"validated_sha"`
	PlanID       string         `json:"plan_id"`
	PlanDigest   string         `json:"plan_digest"`
	ApprovalRef  string         `json:"approval_ref"`
	Checks       []CheckVerdict `json:"checks"`
	RunID        string         `json:"run_id"`
	GHVersion    string         `json:"gh_version"`
	Envelope     string         `json:"envelope"`
}

// envelopeInput is the canonical sealed payload (struct
// field order fixes the bytes — never a map).
type envelopeInput struct {
	Snapshot     string         `json:"snapshot"`
	ValidatedSHA string         `json:"validated_sha"`
	PlanID       string         `json:"plan_id"`
	PlanDigest   string         `json:"plan_digest"`
	ApprovalRef  string         `json:"approval_ref"`
	Checks       []CheckVerdict `json:"checks"`
}

// Seal sorts checks by name and computes the envelope (idempotent).
func (b *BoundEvidence) Seal() {
	sort.Slice(b.Checks, func(i, j int) bool { return b.Checks[i].Name < b.Checks[j].Name })
	raw, _ := json.Marshal(envelopeInput{
		Snapshot: b.Snapshot, ValidatedSHA: b.ValidatedSHA,
		PlanID: b.PlanID, PlanDigest: b.PlanDigest,
		ApprovalRef: b.ApprovalRef, Checks: b.Checks,
	})
	sum := sha256.Sum256(raw)
	b.Envelope = "sha256:" + hex.EncodeToString(sum[:])
}

// VerifySeal recomputes the envelope and refuses tampering.
func (b BoundEvidence) VerifySeal() error {
	c := b
	c.Envelope = ""
	c.Seal()
	if c.Envelope != b.Envelope {
		return &Refusal{Code: "evidence-tampered", Reason: "envelope does not recompute (bound evidence altered)"}
	}
	return nil
}

const evidenceFence = "```evidence-json"

// Block renders the evidence as a fenced markdown section
// for the PR body.
func (b BoundEvidence) Block() string {
	raw, _ := json.MarshalIndent(b, "", "  ")
	return "## Studio validation evidence\n" + evidenceFence + "\n" + string(raw) + "\n```\n"
}

// ParseEvidenceBlock extracts + decodes the first fenced
// evidence block (seal NOT verified — callers VerifySeal).
func ParseEvidenceBlock(body string) (BoundEvidence, error) {
	var zero BoundEvidence
	start := strings.Index(body, evidenceFence)
	if start < 0 {
		return zero, &Refusal{Code: "evidence-tampered", Reason: "PR body carries no evidence block"}
	}
	rest := body[start+len(evidenceFence):]
	end := strings.Index(rest, "```")
	if end < 0 {
		return zero, &Refusal{Code: "evidence-tampered", Reason: "evidence block unterminated"}
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(rest[:end])), &zero); err != nil {
		return zero, &Refusal{Code: "evidence-tampered", Reason: fmt.Sprintf("evidence block undecodable: %v", err)}
	}
	return zero, nil
}

// Refusal is a typed PR-adapter refusal (codes are the
// contract — tests pin every one).
type Refusal struct {
	Code   string
	Reason string
}

func (e *Refusal) Error() string {
	return fmt.Sprintf("pr: %s: %s", e.Code, e.Reason)
}

// CodeOf extracts the refusal code (or "unknown").
func CodeOf(err error) string {
	if r, ok := err.(*Refusal); ok {
		return r.Code
	}
	return "unknown"
}

// CurrentEvidence is the authoritative re-read evidence
// (merge checks compare the bound envelope against it).
type CurrentEvidence struct {
	Snapshot   string
	RunID      string
	PlanID     string
	PlanDigest string
	Checks     []CheckVerdict
}

// EvidenceReader re-reads authoritative validation evidence.
type EvidenceReader interface {
	CurrentEvidence(ctx context.Context, tenant, snapshot, planID string) (CurrentEvidence, error)
}

// FakeReader is the hermetic reader (tests + rehearsals
// without a store).
type FakeReader struct {
	Current CurrentEvidence
	Err     error
}

// CurrentEvidence returns the canned evidence.
func (f *FakeReader) CurrentEvidence(ctx context.Context, tenant, snapshot, planID string) (CurrentEvidence, error) {
	if f.Err != nil {
		return CurrentEvidence{}, f.Err
	}
	return f.Current, nil
}

// OpenRequest asks for a PR over a prepared branch.
type OpenRequest struct {
	Repo     string
	Branch   string
	Base     string
	Title    string
	Evidence BoundEvidence
}

// PR is an opened (or adopted) pull request.
type PR struct {
	Number  int
	URL     string
	HeadSHA string
}

// PRState is the observed PR state.
type PRState struct {
	Number  int
	HeadSHA string
	Author  string
	Base    string
	Body    string
	State   string
}

// MergeCheck asks whether a PR may be merged by its owner.
type MergeCheck struct {
	Repo          string
	Base          string
	Number        int
	AllowedActors []string
	Tenant        string
}

// MergeReport records a passed merge check (evidence log).
type MergeReport struct {
	PR      PRState
	Bound   BoundEvidence
	Current CurrentEvidence
	Passed  []string
}

// Adapter is the PR surface (gh-subprocess implementation;
// fakes per-method in tests where noted).
type Adapter interface {
	// PrepareBranch creates branch at validatedSHA (local
	// only) and PROVES tree(SHA) == snapshot via the shared
	// digest primitive (archive + DigestTree). Adopt-if-same-
	// tip; refuse unknown SHAs, mismatched trees, and
	// divergent branches. Never pushes (OpenPR does).
	PrepareBranch(ctx context.Context, repoDir, branch, validatedSHA, snapshot string) error
	// OpenPR pushes the branch and opens (or adopts an
	// identically-bound) PR. Conflicting existing PRs
	// refuse — never auto-updated.
	OpenPR(ctx context.Context, repoDir string, req OpenRequest) (PR, error)
	// ViewPR reads PR state.
	ViewPR(ctx context.Context, repoDir, repo string, number int) (PRState, error)
	// VerifyMergeReady enforces repo + state + evidence +
	// currency + SHA + actor + base. It NEVER merges.
	VerifyMergeReady(ctx context.Context, repoDir string, chk MergeCheck) (*MergeReport, error)
}
