package server

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

// approveSubject drives a full ceremony-less approval: request +
// test-minted proof completion (plumbing; presence is proven
// by the ceremony tests, the gesture stays owner-deferred).
func approveSubject(t *testing.T, s *Server, tenant, project, subjectType, subjectID, digest string) {
	t.Helper()
	ctx := context.Background()
	sub := testApprovalSub(project, digest)
	sub.SubjectType = subjectType
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("request %s: %v", subjectType, err)
	}
	var expTime time.Time
	if err := s.pool.QueryRow(ctx, `SELECT expires_at FROM studio.approval_requests
		WHERE tenant_id = $1 AND id = $2`, tenant, rec.ID).Scan(&expTime); err != nil {
		t.Fatal(err)
	}
	expStr := expTime.UTC().Format(time.RFC3339)
	b := approve.V2Binding{ProjectID: project, SubjectType: subjectType,
		SubjectID: subjectID, SubjectDigest: digest, Scopes: []string{"implement"},
		ExpiresAt: expStr}
	exp, _ := time.Parse(time.RFC3339, expStr)
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "approved", b,
		approve.MintProof(rec.ID, b.Fingerprint(), exp), "owner-1"); err != nil {
		t.Fatalf("complete %s: %v", subjectType, err)
	}
}

func TestProjectStateLifecycle(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-state", "p-state"
	seedBudgetAndProject(t, s, tenant, project)

	// Stage 0: no intent.
	st, err := s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Workspace != "/tmp/ws" || st.Intent != nil {
		t.Fatalf("stage0 = %+v", st)
	}
	if st.Profile != "local" {
		t.Fatalf("stage0 profile = %q", st.Profile)
	}
	if st.Framework["contract"] != "mcp-framework/1" || st.Framework["api"] != "v3" {
		t.Fatalf("stage0 framework = %v", st.Framework)
	}
	if len(st.GrantedCaps) != 0 {
		t.Fatalf("stage0 granted = %v", st.GrantedCaps)
	}
	if !equalStrings(st.AllowedNext, []string{"intent.submit"}) {
		t.Fatalf("stage0 next = %v", st.AllowedNext)
	}
	if st.Budget["envelope"] != true {
		t.Fatalf("stage0 budget = %v", st.Budget)
	}

	// Stage 1: intent submitted (unapproved).
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	st, err = s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Intent["digest"] != ires.Digest || st.Intent["state"] != "submitted" {
		t.Fatalf("stage1 intent = %v", st.Intent)
	}
	if !equalStrings(st.AllowedNext, []string{"approval.request"}) {
		t.Fatalf("stage1 next = %v", st.AllowedNext)
	}

	// Stage 2: intent approved → plan.submit.
	approveSubject(t, s, tenant, project, "intent", ires.ID, ires.Digest)
	st, err = s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Intent["state"] != "approved" {
		t.Fatalf("stage2 intent = %v", st.Intent)
	}
	if !equalStrings(st.AllowedNext, []string{"plan.submit"}) {
		t.Fatalf("stage2 next = %v", st.AllowedNext)
	}

	// Stage 3: plan proposed → approval.request; open request listed.
	if err := orch.SetCeiling(ctx, s.pool, tenant, "plan", orch.UnitMinor, 10000); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.capability_grants
		(tenant_id, id, subject_type, subject_id, object, operations, state)
		VALUES ($1, $2, 'operator', 'op-1', 'blob', ARRAY['read'], 'active')`,
		tenant, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	psub := testPlanSub(project, ires.ID)
	psub.IdemKey = testUUID(t)
	pres, err := s.SubmitPlan(ctx, tenant, psub)
	if err != nil {
		t.Fatal(err)
	}
	st, err = s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Plan["digest"] != pres.Digest {
		t.Fatalf("stage3 plan = %v", st.Plan)
	}
	if len(st.GrantedCaps) != 1 {
		t.Fatalf("stage3 granted = %v, want [blob]", st.GrantedCaps)
	}
	if !equalStrings(st.AllowedNext, []string{"approval.request"}) {
		t.Fatalf("stage3 next = %v", st.AllowedNext)
	}
	// Open the plan approval: state lists it, next becomes status.
	arec, err := s.RequestApproval(ctx, tenant, func() mcp.ApprovalSubmission {
		a := testApprovalSub(project, pres.Digest)
		a.SubjectType = "plan"
		a.IdemKey = testUUID(t)
		return a
	}())
	if err != nil {
		t.Fatal(err)
	}
	st, err = s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Approvals) != 1 {
		t.Fatalf("stage3 approvals = %v", st.Approvals)
	}
	if !equalStrings(st.AllowedNext, []string{"approval.status"}) {
		t.Fatalf("stage3b next = %v", st.AllowedNext)
	}

	// Stage 4: plan approved → code.register.
	approveSubject(t, s, tenant, project, "plan", pres.ID, pres.Digest)
	st, err = s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Plan["state"] != "approved" {
		t.Fatalf("stage4 plan = %v", st.Plan)
	}
	if !equalStrings(st.AllowedNext, []string{"code.register"}) {
		t.Fatalf("stage4 next = %v", st.AllowedNext)
	}
	if len(st.Approvals) != 0 {
		t.Fatalf("stage4 approvals = %v (decided rows must clear)", st.Approvals)
	}
	_ = arec
}

func TestProjectStateResume(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-resume", "p-resume"
	seedBudgetAndProject(t, s, tenant, project)
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	approveSubject(t, s, tenant, project, "intent", ires.ID, ires.Digest)

	before, err := s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	// New session: fresh pool, fresh Server, same durable rows.
	dsn := testdb.RunDSN(t)
	pool2, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool2.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatal(err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, pool2); err != nil {
		t.Fatal(err)
	}
	s2 := &Server{pool: pool2}
	after, err := s2.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	rawBefore, _ := json.Marshal(before)
	rawAfter, _ := json.Marshal(after)
	if string(rawBefore) != string(rawAfter) {
		t.Fatalf("resume mismatch:\n%s\n%s", rawBefore, rawAfter)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestProjectStateCrossTenantExplicit pins defense-in-depth:
// reads carry explicit tenant predicates, so they stay correct
// even under RLS-bypassing roles (superuser/owner pools used
// in tests). Same project id in two tenants must resolve to
// each tenant's own rows. Regression test for the W1
// order-dependent cross-read (unfiltered query + tie-break).
func TestProjectStateCrossTenantExplicit(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	seedBudgetAndProject(t, s, "t-xa", "p-shared")
	seedBudgetAndProject(t, s, "t-xb", "p-shared")
	if _, err := s.pool.Exec(ctx, `UPDATE studio.projects SET workspace = '/tmp/wsb'
		WHERE tenant_id = 't-xb' AND id = 'p-shared'`); err != nil {
		t.Fatal(err)
	}
	a, err := s.ProjectState(ctx, "t-xa", "p-shared")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.ProjectState(ctx, "t-xb", "p-shared")
	if err != nil {
		t.Fatal(err)
	}
	if a.Workspace != "/tmp/ws" {
		t.Fatalf("tenant A workspace = %q, want own row", a.Workspace)
	}
	if b.Workspace != "/tmp/wsb" {
		t.Fatalf("tenant B workspace = %q, want own row (cross-tenant read)", b.Workspace)
	}
}
