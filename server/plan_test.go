package server

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// seedPlanWorld creates budget + project + approved intent v1 +
// one active operator holding the given capability grants.
// Grant states/expiry are configurable per call via grants.
func seedPlanWorld(t *testing.T, s *Server, tenant, project, intent string, grants []planGrant) {
	t.Helper()
	seedBudgetAndProject(t, s, tenant, project)
	if err := orch.SetCeiling(context.Background(), s.pool, tenant, "plan", orch.UnitMinor, 10000); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.intents
		(tenant_id, id, project_id, title, state, version, digest, idempotency_key)
		VALUES ($1, $2, $3, 't', 'approved', 1, 'd', $4)`,
		tenant, intent, project, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
	for i, g := range grants {
		id := testUUID(t)
		state := g.state
		if state == "" {
			state = "active"
		}
		var exp any
		if g.expired {
			exp = "2000-01-01T00:00:00Z"
		}
		_, err := s.pool.Exec(ctx, `INSERT INTO studio.capability_grants
			(tenant_id, id, subject_type, subject_id, object, operations, state, expires_at)
			VALUES ($1, $2, 'operator', 'op-1', $3, $4, $5, $6)`,
			tenant, id, g.object, g.operations, state, exp)
		if err != nil {
			t.Fatalf("grant %d: %v", i, err)
		}
	}
}

type planGrant struct {
	object     string
	operations []string
	state      string // default active
	expired    bool
}

func testPlanSub(project, intent string) mcp.PlanSubmission {
	ask := int64(500)
	return mcp.PlanSubmission{
		ProjectID: project,
		Agent:     "test-agent", AuthorityKind: "owner-control", AuthorityID: "owner-test",
		IdemKey: "", IntentID: intent, IntentVersion: 1,
		Markdown: "# Plan\n", Classes: []string{"A"},
		Capabilities: []string{"blob.read"}, BudgetAsk: &ask,
	}
}

func TestSubmitPlan(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project, intent := "t-plan", "p-plan", "i-plan"
	seedPlanWorld(t, s, tenant, project, intent, []planGrant{
		{object: "blob", operations: []string{"read"}},
	})

	// v1: row + digest + facts-only summary + audit + state.
	sub := testPlanSub(project, intent)
	sub.IdemKey = testUUID(t)
	res, err := s.SubmitPlan(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if res.Version != 1 || res.State != "proposed" || res.Duplicate {
		t.Fatalf("result = %+v", res)
	}
	if len(res.Digest) != 64 {
		t.Fatalf("digest = %q", res.Digest)
	}
	for _, want := range []string{"v1", intent, "classes [A]", "capabilities [blob.read]", "500 minor units", res.Digest} {
		if !strings.Contains(res.Summary, want) {
			t.Fatalf("summary missing %q: %q", want, res.Summary)
		}
	}
	got, err := s.PlanSummary(ctx, tenant, res.ID, 0)
	if err != nil || got != res.Summary {
		t.Fatalf("cached summary = %q, %v", got, err)
	}
	st, err := s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Plan["id"] != res.ID {
		t.Fatalf("state plan = %v, want %s", st.Plan, res.ID)
	}

	// v2 with a new key: supersedes v1 (one active version).
	sub2 := testPlanSub(project, intent)
	sub2.IdemKey = testUUID(t)
	sub2.Markdown = "# Plan v2\n"
	res2, err := s.SubmitPlan(ctx, tenant, sub2)
	if err != nil {
		t.Fatalf("submit v2: %v", err)
	}
	if res2.Version != 2 || res2.Digest == res.Digest {
		t.Fatalf("v2 = %+v", res2)
	}
	var active, sup int
	err = s.pool.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE state <> 'superseded'),
		count(*) FILTER (WHERE state = 'superseded')
		FROM studio.plans WHERE tenant_id = $1 AND intent_id = $2`,
		tenant, intent).Scan(&active, &sup)
	if err != nil || active != 1 || sup != 1 {
		t.Fatalf("active=%d superseded=%d, want 1/1", active, sup)
	}

	// Redelivery converges on the original row.
	sub3 := testPlanSub(project, intent)
	sub3.IdemKey = sub.IdemKey
	sub3.Markdown = "# DIFFERENT\n"
	res3, err := s.SubmitPlan(ctx, tenant, sub3)
	if err != nil {
		t.Fatalf("redeliver: %v", err)
	}
	if !res3.Duplicate || res3.ID != res.ID || res3.Digest != res.Digest {
		t.Fatalf("redeliver = %+v, want duplicate of %+v", res3, res)
	}

	// Refusals.
	cases := []struct {
		name string
		mut  func(*mcp.PlanSubmission) string // returns tenant override ("" = same)
	}{
		{"unknown intent", func(p *mcp.PlanSubmission) string { p.IntentID = "nope"; return "" }},
		{"version mismatch", func(p *mcp.PlanSubmission) string { p.IntentVersion = 2; return "" }},
		{"class C", func(p *mcp.PlanSubmission) string { p.Classes = []string{"C"}; return "" }},
		{"malformed capability", func(p *mcp.PlanSubmission) string { p.Capabilities = []string{"nodots"}; return "" }},
		{"uncovered capability", func(p *mcp.PlanSubmission) string { p.Capabilities = []string{"crm.read"}; return "" }},
		{"empty key", func(p *mcp.PlanSubmission) string { p.IdemKey = ""; return "" }},
	}
	for _, tc := range cases {
		sub := testPlanSub(project, intent)
		sub.IdemKey = testUUID(t)
		ten := tenant
		if override := tc.mut(&sub); override != "" {
			ten = override
		}
		if tc.name == "empty key" {
			sub.IdemKey = ""
		}
		if _, err := s.SubmitPlan(ctx, ten, sub); err == nil {
			t.Fatalf("%s accepted", tc.name)
		}
	}
	// Unapproved intent refuses (fixture in submitted state).
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.intents
		(tenant_id, id, project_id, title, state, version, digest, idempotency_key)
		VALUES ($1, 'i-draft', $2, 't', 'submitted', 1, 'd', $3)`,
		tenant, project, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	draft := testPlanSub(project, "i-draft")
	draft.IdemKey = testUUID(t)
	if _, err := s.SubmitPlan(ctx, tenant, draft); err == nil {
		t.Fatal("unapproved intent accepted")
	}
	// Missing budget envelope refuses.
	nobudget := testPlanSub(project, intent)
	nobudget.IdemKey = testUUID(t)
	if _, err := s.SubmitPlan(ctx, "t-plan-nobudget", nobudget); err == nil {
		t.Fatal("missing budget accepted")
	}
}

func TestSubmitPlanGrantStates(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project, intent := "t-plan-g", "p-plan-g", "i-plan-g"
	seedPlanWorld(t, s, tenant, project, intent, []planGrant{
		{object: "blob", operations: []string{"read"}, state: "revoked"},
		{object: "crm", operations: []string{"read"}, expired: true},
		{object: "repo", operations: []string{"read"}, state: "pending"},
	})
	for _, cap := range []string{"blob.read", "crm.read", "repo.read"} {
		sub := testPlanSub(project, intent)
		sub.IdemKey = testUUID(t)
		sub.Capabilities = []string{cap}
		if _, err := s.SubmitPlan(ctx, tenant, sub); err == nil {
			t.Fatalf("capability %s covered by non-active grant", cap)
		}
	}
}

func TestSubmitPlanBudgetFit(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project, intent := "t-plan-fit", "p-plan-fit", "i-plan-fit"
	seedPlanWorld(t, s, tenant, project, intent, []planGrant{
		{object: "blob", operations: []string{"read"}},
	})
	// Over-ceiling ask refuses (ceiling 10000 minor).
	big := testPlanSub(project, intent)
	big.IdemKey = testUUID(t)
	huge := int64(20000)
	big.BudgetAsk = &huge
	if _, err := s.SubmitPlan(ctx, tenant, big); err == nil {
		t.Fatal("over-ceiling ask accepted")
	}
	// Nil ask spends nothing: passes with no minor rows.
	tenant2, project2, intent2 := "t-plan-free", "p-plan-free", "i-plan-free"
	seedBudgetAndProject(t, s, tenant2, project2)
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.intents
		(tenant_id, id, project_id, title, state, version, digest, idempotency_key)
		VALUES ($1, $2, $3, 't', 'approved', 1, 'd', $4)`,
		tenant2, intent2, project2, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	free := testPlanSub(project2, intent2)
	free.IdemKey = testUUID(t)
	free.Capabilities = nil
	free.BudgetAsk = nil
	if _, err := s.SubmitPlan(ctx, tenant2, free); err != nil {
		t.Fatalf("nil-ask capability-free plan refused: %v", err)
	}
}
