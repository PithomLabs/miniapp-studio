package server

// Class A golden proof (plan2 V2P2-07, corpus gi-001): the
// document summarizer through the full Studio loop — intent,
// plan, approval, registration, validation — plus tenant
// isolation and determinism proofs. The golden tree lives at
// miniapps/golden-summarizer (checked in, reviewable,
// reusable in P3/P4 golden runs); tests copy it to scratch
// dirs so the canonical tree is never mutated.
//
// Honest scope: the Command path executes fully (admission,
// build, unit tests in the sandbox). The provider Job
// registers + admits + derives + unit-tests; its DURABLE
// EXECUTION awaits the Phase 3 runtime (labeled, not
// claimed).

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func TestGoldenFullLoop(t *testing.T) {
	s := workspaceTestServer(t)
	s.validateBackend = NewDockerSandbox()
	if err := s.validateBackend.Available(context.Background()); err != nil {
		t.Skipf("docker unavailable, full loop unproven here: %v", err)
	}
	tenant, project := "t-golden", "p-golden"
	v3FundWorld(t, s, tenant, project)
	v3Grant(t, s, tenant, "model", "summarize")
	res, err := runV3FullLoop(t, s, tenant, project, loopSpec{
		Tree:            "golden-summarizer",
		IntentTitle:     "Summarize the attached project proposal",
		IntentNarrative: "Summarize the attached project proposal into a one-page brief: title, three key points, and any open questions. Save it as a draft for my review; do not send it anywhere.",
		Classes:         []string{"A", "B"},
		Capabilities:    []string{"model.summarize"},
		BudgetAsk:       500,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("golden full loop green: intent %s plan %s snapshot %s run %s",
		res.IntentID, res.PlanID, res.Digest, res.RunID)
}

func TestGoldenTenantIsolation(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	appPool, err := store.NewPool(ctx, testdb.AppDSN(t, testdb.RunDSN(t)), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	reads := &Server{pool: appPool}
	v3FundWorld(t, s, "t-iso-a", "p-iso")
	v3Grant(t, s, "t-iso-a", "model", "summarize")
	worktree := miniappTree(t, "golden-summarizer")
	if err := approve.RecordOwner(worktree); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterWorkspace(ctx, "t-iso-a", "p-iso", "A", worktree); err != nil {
		t.Fatal(err)
	}
	in := testSubmit("p-iso")
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, "t-iso-a", in)
	if err != nil {
		t.Fatal(err)
	}
	// Tenant B sees nothing of tenant A (same ids, foreign tenant).
	if _, err := reads.ProjectState(ctx, "t-iso-b", "p-iso"); err == nil {
		t.Fatal("cross-tenant project state exposed")
	}
	if _, err := reads.PlanSummary(ctx, "t-iso-b", ires.ID, 0); err == nil {
		t.Fatal("cross-tenant summary exposed")
	}
	if _, err := reads.ApprovalStatus(ctx, "t-iso-b", ires.ID); err == nil {
		t.Fatal("cross-tenant approval exposed")
	}
	if _, err := reads.ValidateDetails(ctx, "t-iso-b", ires.ID, ""); err == nil {
		t.Fatal("cross-tenant run exposed")
	}
	// Same-tenant reads through the app role still work.
	if _, err := reads.ProjectState(ctx, "t-iso-a", "p-iso"); err != nil {
		t.Fatalf("same-tenant app-role read refused: %v", err)
	}
	// Tenant B cannot act on A's rows either.
	// Tenant B is fully funded + granted, yet A's intent is
	// invisible to it (refusal must be isolation, not budget).
	v3FundWorld(t, s, "t-iso-b", "p-iso-b")
	v3Grant(t, s, "t-iso-b", "model", "summarize")
	badPlan := testPlanSub("p-iso", ires.ID)
	badPlan.IdemKey = testUUID(t)
	if _, err := s.SubmitPlan(ctx, "t-iso-b", badPlan); err == nil {
		t.Fatal("cross-tenant plan submit accepted")
	}
}

func TestGoldenDeterminism(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-golden-det", "p-golden-det"
	v3FundWorld(t, s, tenant, project)
	v3Grant(t, s, tenant, "model", "summarize")
	mkTree := func() string {
		wt := miniappTree(t, "golden-summarizer")
		if err := approve.RecordOwner(wt); err != nil {
			t.Fatal(err)
		}
		return wt
	}
	wt1, wt2 := mkTree(), mkTree()
	if err := s.RegisterWorkspace(ctx, tenant, project, "D", wt1); err != nil {
		t.Fatal(err)
	}
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	approveSubject(t, s, tenant, project, "intent", ires.ID, ires.Digest)
	ask := int64(500)
	psub := testPlanSub(project, ires.ID)
	psub.IdemKey = testUUID(t)
	psub.Classes = []string{"A", "B"}
	psub.Capabilities = []string{"model.summarize"}
	psub.BudgetAsk = &ask
	pres, err := s.SubmitPlan(ctx, tenant, psub)
	if err != nil {
		t.Fatal(err)
	}
	approveSubject(t, s, tenant, project, "plan", pres.ID, pres.Digest)
	// Two independent copies of the same tree register the
	// identical digest (content addressing is deterministic).
	reg := func(tree, key string) string {
		csub := testCodeSub(project, pres.ID, pres.Version)
		csub.IdemKey = key
		csub.Path = "."
		// Register from each copy: rebind workspace each time
		// (owners move checkouts; binding follows).
		if err := s.RegisterWorkspace(ctx, tenant, project, "D", tree); err != nil {
			t.Fatal(err)
		}
		rec, err := s.RegisterCode(ctx, tenant, csub)
		if err != nil {
			t.Fatalf("register: %v", err)
		}
		return rec.Digest
	}
	d1 := reg(wt1, testUUID(t))
	d2 := reg(wt2, testUUID(t))
	if d1 != d2 {
		t.Fatalf("same tree, different digests: %s vs %s", d1, d2)
	}
	// Same tree validates identically across two runs.
	run := func() map[string]string {
		vsub := testValidateSub(project, d1)
		vsub.IdemKey = testUUID(t)
		out, err := s.ValidateRun(ctx, tenant, vsub)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		m := map[string]string{}
		for _, c := range out.Checks {
			m[c.Name] = c.Verdict
		}
		m[""] = out.State
		return m
	}
	r1, r2 := run(), run()
	if len(r1) != len(r2) {
		t.Fatalf("run sizes differ: %v vs %v", r1, r2)
	}
	for k, v := range r1 {
		if r2[k] != v {
			t.Fatalf("run verdicts differ: %v vs %v", r1, r2)
		}
	}
}

// NOTE (W0 convergence): the vendor-drift gate lives in
// admit/vendor_drift_test.go (single canonical home since
// the AP1 publication — server/ could not host it then).
// Do not re-add a second copy here.
