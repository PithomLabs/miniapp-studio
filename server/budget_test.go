package server

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

func TestBudgetStatus(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-budget", "p-budget"
	seedBudgetAndProject(t, s, tenant, project)
	if err := orch.SetCeiling(ctx, s.pool, tenant, "plan", orch.UnitMinor, 10000); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.TryConsume(ctx, s.pool, tenant, "plan", orch.UnitMinor, 1500); err != nil {
		t.Fatal(err)
	}
	// Active plan with an ask feeds the estimate.
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.capability_grants
		(tenant_id, id, subject_type, subject_id, object, operations, state)
		VALUES ($1, 'g1', 'operator', 'op-1', 'blob', ARRAY['read'], 'active')`, tenant); err != nil {
		t.Fatal(err)
	}
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE studio.intents SET state = 'approved' WHERE tenant_id = $1 AND id = $2`,
		tenant, ires.ID); err != nil {
		t.Fatal(err)
	}
	psub := testPlanSub(project, ires.ID)
	psub.IdemKey = testUUID(t)
	if _, err := s.SubmitPlan(ctx, tenant, psub); err != nil {
		t.Fatal(err)
	}
	data, err := s.BudgetStatus(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if !data.Envelope {
		t.Fatal("envelope false with rows present")
	}
	found := false
	for _, m := range data.Measured {
		row := m.(map[string]any)
		if row["scope"] == "plan" && row["unit"] == "minor" {
			found = true
			if row["ceiling"] != int64(10000) || row["consumed"] != int64(1500) {
				t.Fatalf("measured row = %v", row)
			}
		}
	}
	if !found {
		t.Fatalf("measured = %v", data.Measured)
	}
	if data.Estimate["agent_spend_minor"] != int64(500) {
		t.Fatalf("estimate = %v, want 500 from the active ask", data.Estimate)
	}
	if data.Estimate["measured"] != false {
		t.Fatalf("estimate marked measured: %v", data.Estimate)
	}
	if _, err := s.BudgetStatus(ctx, tenant, "nope"); err == nil {
		t.Fatal("unknown project accepted")
	}
}
