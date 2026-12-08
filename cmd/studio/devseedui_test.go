package main

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/store"
)

func TestSeedPlanIDsAndDigests(t *testing.T) {
	p := seedPlan("20261207", "dev")
	if p.Tenant != "dev" {
		t.Fatalf("tenant = %q", p.Tenant)
	}
	for name, id := range map[string]string{
		"projectA": p.ProjectA, "projectB": p.ProjectB, "intent": p.Intent,
		"plan": p.Plan, "approval": p.Approval,
		"runRun": p.RunRunning, "runPass": p.RunPassed, "runFail": p.RunFailed,
		"app": p.App, "deployment": p.Deployment, "run": p.Run,
	} {
		if !strings.HasPrefix(id, "ui-seed-20261207-") {
			t.Fatalf("%s id = %q, want ui-seed-<date>-* prefix", name, id)
		}
	}
	if len(p.IntentDigest) != 64 {
		t.Fatalf("intent digest len = %d, want 64 hex", len(p.IntentDigest))
	}
	if len(p.Snapshot) != 71 || !strings.HasPrefix(p.Snapshot, "sha256:") {
		t.Fatalf("snapshot digest = %q, want sha256:<64hex>", p.Snapshot)
	}
	if !strings.HasPrefix(p.ApprovalDigest, "sha256:") || p.ApprovalDigest == "sha256:" {
		t.Fatalf("approval digest = %q", p.ApprovalDigest)
	}
	if !strings.HasPrefix(p.IntentTitle, "[seed]") || !strings.HasPrefix(p.PlanSummary, "[seed]") {
		t.Fatalf("seed rows must be labeled test data: %q / %q", p.IntentTitle, p.PlanSummary)
	}
	// The apps slug must be date-scoped: a fixed slug collides on
	// UNIQUE(tenant_id, slug) across dates while the app id differs,
	// and the deployment insert then violates its app FK (the whole
	// seed rolls back). Date-scoping keeps every date self-contained.
	if p.AppSlug != "ui-seed-excluded-20261207" {
		t.Fatalf("app slug = %q, want date-scoped ui-seed-excluded-<date>", p.AppSlug)
	}
	if q := seedPlan("20261208", "dev"); q.AppSlug == p.AppSlug {
		t.Fatalf("slug not date-scoped: %q == %q", p.AppSlug, q.AppSlug)
	}
	// Distinct IDs across the set (no accidental reuse).
	seen := map[string]bool{}
	for _, id := range []string{p.ProjectA, p.ProjectB, p.Intent, p.Plan, p.Approval, p.RunRunning, p.RunPassed, p.RunFailed, p.App, p.Deployment, p.Run} {
		if seen[id] {
			t.Fatalf("duplicate seed id %q", id)
		}
		seen[id] = true
	}
}

// TestSeedUICrossDateConverges proves the seed stays idempotent
// across dates: a second date's rows (including the apps-lineage
// negative controls) insert cleanly, and re-runs converge to zero.
// Live leg: skips without TEST_DATABASE_URL (local gate provides it).
func TestSeedUICrossDateConverges(t *testing.T) {
	dsn := provisionDB(t)
	ctx := context.Background()
	pool, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	const tenant = "seedx"
	t.Cleanup(func() {
		for _, q := range []string{
			`DELETE FROM studio.validation_checks WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.validation_runs WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.approval_requests WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.source_snapshots WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.plans WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.intents WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.projects WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.runs WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.deployments WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.apps WHERE tenant_id = 'seedx'`,
			`DELETE FROM studio.orch_budgets WHERE tenant_id = 'seedx'`,
		} {
			_, _ = pool.Exec(ctx, q)
		}
	})
	if n, err := seedUI(ctx, pool, tenant, "20261207"); err != nil || n == 0 {
		t.Fatalf("date 1: n=%d err=%v", n, err)
	}
	if n, err := seedUI(ctx, pool, tenant, "20261208"); err != nil || n == 0 {
		t.Fatalf("date 2: n=%d err=%v (cross-date seed must insert, not fail)", n, err)
	}
	if n, err := seedUI(ctx, pool, tenant, "20261208"); err != nil || n != 0 {
		t.Fatalf("re-run: n=%d err=%v (must converge to zero)", n, err)
	}
	counts := map[string]int{}
	for table, q := range map[string]string{
		"apps":        `SELECT count(*) FROM studio.apps WHERE tenant_id = 'seedx'`,
		"deployments": `SELECT count(*) FROM studio.deployments WHERE tenant_id = 'seedx'`,
		"runs":        `SELECT count(*) FROM studio.runs WHERE tenant_id = 'seedx'`,
	} {
		var n int
		if err := pool.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		counts[table] = n
	}
	if counts["apps"] != 2 || counts["deployments"] != 2 || counts["runs"] != 2 {
		t.Fatalf("apps-lineage counts = %v, want 2 per table (one set per date)", counts)
	}
}
