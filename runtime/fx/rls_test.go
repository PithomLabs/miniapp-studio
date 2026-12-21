package fx

// G2-06 step 2 RLS legs: fx tenant tables (grants,
// attempt_authz, dispatch) proven under the restricted app
// role — wrong-tenant reads see nothing, wrong-tenant
// authorization denies, dispatch CAS stays tenant-local.
// Owner pool (drvWorld) provisions; every assertion runs on
// the app-role pool derived by mtest.AppDSN.

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
)

func TestFxRLSAppRoleIsolation(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	if err := mtest.EnsureAppTestRole(ctx, w.pool); err != nil {
		t.Fatal(err)
	}
	if err := mtest.GrantAppTestDML(ctx, w.pool,
		"miniapp_effect_grants", "miniapp_effect_attempt_authz", "miniapp_fx_dispatch",
		"kernel_effects", "kernel_attempts", "kernel_idempotency", "kernel_audit_events",
		"kernel_receipts", "kernel_cursors", "kernel_tick_controls"); err != nil {
		t.Fatal(err)
	}
	appPool, err := pgxpool.New(ctx, mtest.AppDSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	appGrants, err := NewGrantStore(appPool)
	if err != nil {
		t.Fatal(err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"}

	// Plant tenA grant via owner store (drvWorld grants).
	w.grant(t)
	// App-role Allows: tenA context sees it, tenB does not.
	ctxA := tenantctx.Install(ctx, "ten1", "u1")
	if ok, err := appGrants.Allows(ctxA, perm); err != nil || !ok {
		t.Fatalf("app Allows ten1 = %v,%v, want true", ok, err)
	}
	ctxB := tenantctx.Install(ctx, "ten2", "u1")
	if ok, err := appGrants.Allows(ctxB, perm); err != nil || ok {
		t.Fatalf("app Allows ten2 = %v,%v, want false (cross-tenant)", ok, err)
	}
	// AuthorizeAttempt under app role: tenA authorized, tenB denied.
	if _, err := AuthorizeAttempt(ctx, appPool, appGrants, perm, "ten1", "fx.job", "opkey-rls", 1, "sha256:rls"); err != nil {
		t.Fatalf("app AuthorizeAttempt ten1: %v", err)
	}
	if _, err := AuthorizeAttempt(ctx, appPool, appGrants, perm, "ten2", "fx.job", "opkey-rls", 1, "sha256:rls"); err == nil {
		t.Fatal("app AuthorizeAttempt ten2 accepted (cross-tenant grant must deny)")
	}
	// Dispatch CAS under app role: claim tenA, invisible to tenB.
	key := testEffectID(t, "fx-rls-dispatch")
	won, err := CasDispatch(ctx, appPool, "ten1", "fx.job", key, DispatchNotDispatched, DispatchDispatching, "app", "claimed")
	if err != nil || !won {
		t.Fatalf("app CAS claim won=%v err=%v", won, err)
	}
	recB, err := LoadDispatch(ctx, appPool, "ten2", "fx.job", key)
	if err != nil {
		t.Fatal(err)
	}
	if recB.State != DispatchNotDispatched || recB.Owner != "" {
		t.Fatalf("ten2 LoadDispatch = %+v, want absent zero record", recB)
	}
	recA, err := LoadDispatch(ctx, appPool, "ten1", "fx.job", key)
	if err != nil {
		t.Fatal(err)
	}
	if recA.State != DispatchDispatching || recA.Owner != "app" {
		t.Fatalf("ten1 LoadDispatch = %+v, want dispatching/app", recA)
	}
	// Raw app-pool read with no GUC armed: zero rows (fail-closed).
	var n int
	if err := appPool.QueryRow(ctx, `SELECT count(*) FROM miniapp_fx_dispatch WHERE tenant_id = 'tenA'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("unarmed app conn saw %d dispatch rows, want 0", n)
	}
}
