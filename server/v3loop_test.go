package server

// Shared Class A loop proofs (V2P3-01A): every checked-in
// Miniapp tree under miniapps/ runs the same full Studio
// loop — workspace, intent, plan, approval, registration,
// full-set validation — through these helpers. Per-tree
// tests assert their own contract contents on top; the
// loop mechanics live here exactly once.

// NOTE (W0 convergence): this file's vendor-drift gate moved to
// admit/vendor_drift_test.go (single canonical home since the AP1
// publication). Helpers below are the original bytes, restored
// verbatim from session history after an accidental deletion
// during the relocation (provenance: 2026-12-01 tool record).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// miniappTree copies a Miniapp tree to a scratch dir so the
// canonical tree is never mutated. P1 migration: prefer a pinned
// miniapps checkout (MINIAPPS_DIR, set to the pinned PithomLabs/miniapps
// ref); fall back to the legacy in-repo tree during the split-brain
// interim (golden moved, mom trees stay until G7); skip honestly when
// neither exists (matches the repo's unproven-here convention).
func miniappTree(t *testing.T, name string) string {
	t.Helper()
	if dir := os.Getenv("MINIAPPS_DIR"); dir != "" {
		candidate := filepath.Join(dir, name)
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			dst := t.TempDir()
			copyTree(t, candidate, dst)
			return dst
		}
	}
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	src := filepath.Join(filepath.Dir(filepath.Dir(thisFile)), "miniapps", name)
	if st, err := os.Stat(src); err != nil || !st.IsDir() {
		t.Skipf("miniapp tree %q absent (set MINIAPPS_DIR to a pinned checkout): unproven here", name)
	}
	dst := t.TempDir()
	copyTree(t, src, dst)
	return dst
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		sp, dp := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := os.MkdirAll(dp, 0o755); err != nil {
				t.Fatal(err)
			}
			copyTree(t, sp, dp)
			continue
		}
		raw, err := os.ReadFile(sp)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dp, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// v3FundWorld seeds tenant + budget + operator (no capability
// grant; trees without Uses need none).
func v3FundWorld(t *testing.T, s *Server, tenant, project string) {
	t.Helper()
	ctx := context.Background()
	seedBudgetAndProject(t, s, tenant, project)
	if err := orch.SetCeiling(ctx, s.pool, tenant, "plan", orch.UnitMinor, 100000); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
}

// v3Grant records an active operator capability grant.
func v3Grant(t *testing.T, s *Server, tenant, object string, operations ...string) {
	t.Helper()
	if _, err := s.pool.Exec(context.Background(), `INSERT INTO studio.capability_grants
		(tenant_id, id, subject_type, subject_id, object, operations, state)
		VALUES ($1, $2, 'operator', 'op-1', $3, $4, 'active')`,
		tenant, testUUID(t), object, operations); err != nil {
		t.Fatal(err)
	}
}

// loopSpec parameterizes one full-loop proof.
type loopSpec struct {
	Tree            string
	IntentTitle     string
	IntentNarrative string
	Classes         []string
	Capabilities    []string
	BudgetAsk       int64
}

// loopResult carries the loop's bound identities.
type loopResult struct {
	IntentID    string
	PlanID      string
	PlanVersion int64
	Digest      string
	RunID       string
}

// runV3FullLoop drives workspace→intent→plan→approve→
// register→validate(full set) and requires all seven
// full-set checks pass. The caller must fund the world
// (v3FundWorld + any v3Grant) and set a real backend;
// docker absence skips (reported, never green). Returns
// errors (never Fatal) so negative legs can assert
// refusal paths through the same real loop.
func runV3FullLoop(t *testing.T, s *Server, tenant, project string, spec loopSpec) (loopResult, error) {
	t.Helper()
	var zero loopResult
	ctx := context.Background()
	worktree := miniappTree(t, spec.Tree)
	if err := approve.RecordOwner(worktree); err != nil {
		return zero, err
	}
	if err := s.RegisterWorkspace(ctx, tenant, project, spec.Tree, worktree); err != nil {
		return zero, err
	}
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	in.Title = spec.IntentTitle
	in.Narrative = spec.IntentNarrative
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		return zero, fmt.Errorf("intent: %w", err)
	}
	approveSubject(t, s, tenant, project, "intent", ires.ID, ires.Digest)
	ask := spec.BudgetAsk
	psub := testPlanSub(project, ires.ID)
	psub.IdemKey = testUUID(t)
	psub.Classes = spec.Classes
	psub.Capabilities = spec.Capabilities
	psub.BudgetAsk = &ask
	pres, err := s.SubmitPlan(ctx, tenant, psub)
	if err != nil {
		return zero, fmt.Errorf("plan: %w", err)
	}
	approveSubject(t, s, tenant, project, "plan", pres.ID, pres.Digest)
	csub := testCodeSub(project, pres.ID, pres.Version)
	csub.IdemKey = testUUID(t)
	csub.Path = "."
	crec, err := s.RegisterCode(ctx, tenant, csub)
	if err != nil {
		return zero, fmt.Errorf("register: %w", err)
	}
	if crec.FileCount == 0 {
		return zero, fmt.Errorf("empty snapshot")
	}
	vsub := testValidateSub(project, crec.Digest)
	vsub.IdemKey = testUUID(t)
	vsub.ValidatorSet = "full"
	vout, err := s.ValidateRun(ctx, tenant, vsub)
	if err != nil {
		return zero, fmt.Errorf("validate: %w", err)
	}
	if vout.State != "passed" {
		det, _ := s.ValidateDetails(ctx, tenant, vout.RunID, "")
		return zero, fmt.Errorf("state = %q: %+v", vout.State, det.Checks)
	}
	names := map[string]string{}
	for _, c := range vout.Checks {
		names[c.Name] = c.Verdict
	}
	for _, want := range []string{"verify/v3-admission", "verify/derived-match",
		"contract-continuity", "plan-class-coherence", "sandbox.spec", "go-version", "go-vet", "go-test"} {
		if names[want] != "pass" {
			return zero, fmt.Errorf("checks = %v, want %s pass", names, want)
		}
	}
	det, err := s.ValidateDetails(ctx, tenant, vout.RunID, "")
	if err != nil {
		return zero, err
	}
	if len(det.Checks) != 8 {
		return zero, fmt.Errorf("details checks = %d, want 8", len(det.Checks))
	}
	return loopResult{IntentID: ires.ID, PlanID: pres.ID, PlanVersion: pres.Version, Digest: crec.Digest, RunID: vout.RunID}, nil
}
