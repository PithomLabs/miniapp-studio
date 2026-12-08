package pr

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// VerifyMergeReady enforces every merge gate in order: repo
// identity, PR open, evidence present + sealed, evidence
// current (plan + checks vs authoritative), head ==
// validated SHA (substitution vs stale-descendant
// classified), actor policy, base branch. It NEVER merges —
// a passing report authorizes the HUMAN to merge, nothing more.
func (a *GHAdapter) VerifyMergeReady(ctx context.Context, repoDir string, chk MergeCheck) (*MergeReport, error) {
	var passed []string
	pass := func(name string) { passed = append(passed, name) }

	origin, err := OriginRepo(ctx, repoDir)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(origin, chk.Repo) {
		return nil, &Refusal{Code: "repo-mismatch", Reason: fmt.Sprintf("origin is %q, check expects %q", origin, chk.Repo)}
	}
	pass("repo")

	st, err := a.ViewPR(ctx, repoDir, chk.Repo, chk.Number)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(st.State, "OPEN") {
		return nil, &Refusal{Code: "pr-state", Reason: fmt.Sprintf("PR #%d is %s (only OPEN PRs verify — a merged PR means someone bypassed this check)", st.Number, st.State)}
	}
	pass("pr-open")

	bound, err := ParseEvidenceBlock(st.Body)
	if err != nil {
		return nil, err
	}
	if err := bound.VerifySeal(); err != nil {
		return nil, err
	}
	pass("evidence-sealed")

	current, err := a.Reader.CurrentEvidence(ctx, chk.Tenant, bound.Snapshot, bound.PlanID)
	if err != nil {
		return nil, err
	}
	if err := checkCurrency(bound, current); err != nil {
		return nil, err
	}
	pass("evidence-current")

	if err := a.checkHead(ctx, repoDir, st, bound, chk.Number); err != nil {
		return nil, err
	}
	pass("head-validated")

	allowed := false
	for _, actor := range chk.AllowedActors {
		if actor != "" && strings.EqualFold(actor, st.Author) {
			allowed = true
		}
	}
	if !allowed {
		return nil, &Refusal{Code: "actor-violation", Reason: fmt.Sprintf("PR author %q not in the merge-actor policy", st.Author)}
	}
	pass("actor-policy")

	if chk.Base != "" && st.Base != chk.Base {
		return nil, &Refusal{Code: "base-mismatch", Reason: fmt.Sprintf("PR bases %q (expected %q — retargeted?)", st.Base, chk.Base)}
	}
	pass("base")

	return &MergeReport{PR: st, Bound: bound, Current: current, Passed: passed}, nil
}

// checkCurrency recomputes the envelope over CURRENT fields
// and names drift field-by-field (plan advance, verdict
// change, or run-only churn — the last stays current by
// design since run id is provenance, not seal).
func checkCurrency(bound BoundEvidence, cur CurrentEvidence) error {
	if cur.Snapshot != bound.Snapshot || cur.PlanID != bound.PlanID {
		return &Refusal{Code: "evidence-stale", Reason: "reader answered for a different snapshot/plan (wiring bug or confusion)"}
	}
	var drift []string
	if cur.PlanDigest != bound.PlanDigest {
		drift = append(drift, fmt.Sprintf("plan digest %s -> %s (plan advanced; revalidate)",
			shortSHA(bound.PlanDigest), shortSHA(cur.PlanDigest)))
	}
	bc, cc := canonChecks(bound.Checks), canonChecks(cur.Checks)
	if bc != cc {
		drift = append(drift, "check verdicts differ (revalidation changed outcomes; rebind)")
	}
	if len(drift) != 0 {
		return &Refusal{Code: "evidence-stale", Reason: strings.Join(drift, "; ")}
	}
	// Envelope equality as the final tripwire (catches any
	// field the comparisons above forgot).
	probe := bound
	probe.Checks = cur.Checks
	probe.PlanDigest = cur.PlanDigest
	probe.Envelope = ""
	probe.Seal()
	if probe.Envelope != bound.Envelope {
		return &Refusal{Code: "evidence-stale", Reason: "envelope differs over current fields (unstated drift)"}
	}
	return nil
}

func canonChecks(cs []CheckVerdict) string {
	names := make([]string, 0, len(cs))
	byName := map[string]CheckVerdict{}
	for _, c := range cs {
		names = append(names, c.Name)
		byName[c.Name] = c
	}
	sort.Strings(names)
	var b strings.Builder
	for i, n := range names {
		if i > 0 {
			b.WriteString(";")
		}
		c := byName[n]
		b.WriteString(n + "=" + c.Version + "=" + c.Verdict)
	}
	return b.String()
}

// checkHead asserts head == validated SHA, classifying
// mismatches: a descendant head is STALE (moved past the
// validated commit — revalidate), anything else is
// SUBSTITUTION. Unresolvable heads trigger one pull-ref
// fetch, then refuse as substitution (never hang: the
// caller's ctx bounds the fetch).
func (a *GHAdapter) checkHead(ctx context.Context, repoDir string, st PRState, bound BoundEvidence, number int) error {
	if st.HeadSHA == bound.ValidatedSHA {
		return nil
	}
	// Short-SHA tolerance: resolve before classifying.
	head := st.HeadSHA
	if _, err := RevParse(ctx, repoDir, head); err != nil {
		if ferr := FetchPullHead(ctx, repoDir, number); ferr == nil {
			if _, rerr := RevParse(ctx, repoDir, head); rerr == nil {
				return a.classifyHead(ctx, repoDir, head, bound)
			}
		}
		return &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf(
			"head %s unresolvable locally or via the pull ref (not the validated %s)",
			shortSHA(head), shortSHA(bound.ValidatedSHA))}
	}
	return a.classifyHead(ctx, repoDir, head, bound)
}

func (a *GHAdapter) classifyHead(ctx context.Context, repoDir, head string, bound BoundEvidence) error {
	full, err := RevParse(ctx, repoDir, bound.ValidatedSHA)
	if err != nil {
		return &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf("validated SHA %s unknown locally", shortSHA(bound.ValidatedSHA))}
	}
	ok, err := IsAncestor(ctx, repoDir, full, head)
	if err != nil {
		return err
	}
	if ok {
		return &Refusal{Code: "sha-stale", Reason: fmt.Sprintf(
			"head %s moved past the validated %s (revalidate the new tip)", shortSHA(head), shortSHA(full))}
	}
	return &Refusal{Code: "sha-substitution", Reason: fmt.Sprintf(
		"head %s is not the validated %s (substituted, not descended)", shortSHA(head), shortSHA(full))}
}
