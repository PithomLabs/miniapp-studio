package execb

// G2-06 step 3 RLS legs (execb): step markers + intake proven
// under the restricted app role — readMarker tenant threading
// (ten1 found, ten2 absent), cross-tenant marker INSERT
// refused by WITH CHECK, intake invisible cross-tenant.
// Owner pool (b1World) provisions; assertions run on the
// app-role pool (mtest.AppDSN derivation).

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
)

func TestExecbRLSAppRoleIsolation(t *testing.T) {
	w := newB1World(t)
	ctx := context.Background()
	if err := mtest.EnsureAppTestRole(ctx, w.pool); err != nil {
		t.Fatal(err)
	}
	if err := mtest.GrantAppTestDML(ctx, w.pool,
		"miniapp_step_markers", "miniapp_job_intake", "miniapp_start_attribution",
		"miniapp_exec_refs", "miniapp_command_results",
		"kernel_idempotency", "kernel_effects", "kernel_attempts"); err != nil {
		t.Fatal(err)
	}
	appPool, err := pgxpool.New(ctx, mtest.AppDSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)

	// Plant a ten1 marker + intake row (owner).
	_, stepID := StepKey("ten1", "t.rls", "job-rls", "site1", nil)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_step_markers
(step_id, tenant, operation, result, schema_id) VALUES ($1,'ten1','t.rls','"planted"','')`, stepID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ('ten1','t.rls','job-rls','fp','u1',1)`); err != nil {
		t.Fatal(err)
	}

	// readMarker: own tenant found, other tenant absent.
	raw, found, err := readMarker(ctx, appPool, "ten1", stepID)
	if err != nil || !found || string(raw) != "\"planted\"" {
		t.Fatalf("own-tenant readMarker = %q,%v,%v, want planted,true", raw, found, err)
	}
	if _, found, err := readMarker(ctx, appPool, "ten2", stepID); err != nil || found {
		t.Fatalf("cross-tenant readMarker found=%v err=%v, want absent", found, err)
	}
	// Shape read asymmetry follows the same boundary.
	if _, err := readMarkerShape(ctx, appPool, "ten2", stepID); err != nil {
		t.Fatalf("cross-tenant readMarkerShape err: %v (nil shape expected, no error)", err)
	}

	// Cross-tenant INSERT under GUC=ten2 for ten1 row: WITH CHECK refuses.
	tx, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten2', true)"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO miniapp_step_markers
(step_id, tenant, operation, result, schema_id) VALUES ('other-step','ten1','t.rls','"planted"','')`); err == nil {
		t.Fatal("cross-tenant marker INSERT accepted (WITH CHECK must refuse)")
	}
	_ = tx.Rollback(ctx)
	// Intake invisible cross-tenant under GUC=ten2 (fresh tx —
	// the WITH CHECK violation above aborted the previous one).
	tx2, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx2.Rollback(ctx)
	if _, err := tx2.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten2', true)"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx2.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake WHERE tenant_id = 'ten1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("cross-tenant intake read saw %d rows, want 0", n)
	}
}
