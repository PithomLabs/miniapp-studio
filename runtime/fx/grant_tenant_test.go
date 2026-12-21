package fx

// P7-REM-F01 battery: tenant-bound authorization. Root invariant:
// grant identity = (tenant, subject, object, operation); tenant
// resolves ONLY from trusted runtime context; missing/untrusted
// tenant fails closed. DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
)

// TestGrantTenantIsolation: same-named principals across tenants
// are independent (grant A authorizes nothing in B); missing
// ambient identity denies even when a grant exists.
func TestGrantTenantIsolation(t *testing.T) {
	_, g := fxWorld(t)
	perm := authz.Permission{Subject: "u1", Object: "op:iso", Operation: "iso.exec"}
	ctxA := tenantctx.Install(context.Background(), "tenA", "u1")
	ctxB := tenantctx.Install(context.Background(), "tenB", "u1")
	bare := context.Background()
	if err := g.Grant(bare, "tenA", "u1", "op:iso", "iso.exec"); err != nil {
		t.Fatal(err)
	}
	if ok, err := g.Allows(ctxA, perm); err != nil || !ok {
		t.Fatalf("same-tenant: ok=%v err=%v (must allow)", ok, err)
	}
	if ok, _ := g.Allows(ctxB, perm); ok {
		t.Fatal("cross-tenant ALLOWED (grant A leaked into B)")
	}
	if ok, _ := g.Allows(bare, perm); ok {
		t.Fatal("missing-context ALLOWED (must fail closed)")
	}
}

// TestGrantRevokeLocality: revoking in one tenant leaves the
// same-named grant in another tenant untouched.
func TestGrantRevokeLocality(t *testing.T) {
	_, g := fxWorld(t)
	perm := authz.Permission{Subject: "u1", Object: "op:loc", Operation: "loc.exec"}
	bare := context.Background()
	for _, ten := range []string{"tenA", "tenB"} {
		if err := g.Grant(bare, ten, "u1", "op:loc", "loc.exec"); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Revoke(bare, "tenA", "u1", "op:loc", "loc.exec"); err != nil {
		t.Fatal(err)
	}
	ctxA := tenantctx.Install(bare, "tenA", "u1")
	ctxB := tenantctx.Install(bare, "tenB", "u1")
	if ok, _ := g.Allows(ctxA, perm); ok {
		t.Fatal("revoked tenant ALLOWED")
	}
	if ok, err := g.Allows(ctxB, perm); err != nil || !ok {
		t.Fatalf("sibling tenant: ok=%v err=%v (revoke leaked)", ok, err)
	}
}

// TestGrantSystemPrincipalBinding: system principals
// (trigger:*) are tenant-local — the same trigger ID in another
// tenant is a different principal and authorizes nothing.
func TestGrantSystemPrincipalBinding(t *testing.T) {
	_, g := fxWorld(t)
	perm := authz.Permission{Subject: "trigger:wh1", Object: "op:sys", Operation: "start"}
	bare := context.Background()
	if err := g.Grant(bare, "tenA", "trigger:wh1", "op:sys", "start"); err != nil {
		t.Fatal(err)
	}
	ctxA := tenantctx.Install(bare, "tenA", "trigger:wh1")
	ctxB := tenantctx.Install(bare, "tenB", "trigger:wh1")
	if ok, err := g.Allows(ctxA, perm); err != nil || !ok {
		t.Fatalf("bound tenant: ok=%v err=%v (must allow)", ok, err)
	}
	if ok, _ := g.Allows(ctxB, perm); ok {
		t.Fatal("same trigger ID in sibling tenant ALLOWED")
	}
}

// TestGrantAttemptTenantBinding: the B1 attempt path binds the
// explicit tenant — cross-tenant attempts deny (no row), and an
// ambient tenant contradicting the explicit one denies
// (confused deputy), even with a valid grant in place.
func TestGrantAttemptTenantBinding(t *testing.T) {
	pool, g := fxWorld(t)
	perm := authz.Permission{Subject: "u1", Object: "op:att", Operation: "att.exec"}
	bare := context.Background()
	if err := g.Grant(bare, "tenA", "u1", "op:att", "att.exec"); err != nil {
		t.Fatal(err)
	}
	// Same-tenant attempt succeeds with version attribution.
	a, err := AuthorizeAttempt(bare, pool, g, perm, "tenA", "ns", "k1", 1, "sha256:reqA")
	if err != nil {
		t.Fatalf("same-tenant attempt: %v", err)
	}
	if a.Version != 1 || a.Principal != "u1" {
		t.Fatalf("authz = %+v", a)
	}
	// Cross-tenant attempt denies; no row written.
	if _, err := AuthorizeAttempt(bare, pool, g, perm, "tenB", "ns", "k1", 1, "sha256:reqA"); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("cross-tenant attempt err = %v (must deny)", err)
	}
	// Confused deputy: ambient tenB contradicts explicit tenA.
	ctxB := tenantctx.Install(bare, "tenB", "u1")
	if _, err := AuthorizeAttempt(ctxB, pool, g, perm, "tenA", "ns", "k2", 1, "sha256:reqA"); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("mismatched-context attempt err = %v (must deny)", err)
	}
	// Matching ambient context is accepted (worker path).
	ctxA := tenantctx.Install(bare, "tenA", "u1")
	if _, err := AuthorizeAttempt(ctxA, pool, g, perm, "tenA", "ns", "k3", 1, "sha256:reqA"); err != nil {
		t.Fatalf("matching-context attempt: %v", err)
	}
	var n int
	_ = pool.QueryRow(bare, `SELECT count(*) FROM miniapp_effect_attempt_authz
WHERE tenant = 'tenB'`).Scan(&n)
	if n != 0 {
		t.Fatalf("cross-tenant attempt wrote %d rows", n)
	}
}

// TestGrantEmptyTenantRejected: the API and the schema both
// refuse empty-tenant grants (fail closed against direct SQL
// writers, not just the store).
func TestGrantEmptyTenantRejected(t *testing.T) {
	pool, g := fxWorld(t)
	bare := context.Background()
	if err := g.Grant(bare, "", "u1", "op:e", "e.exec"); err == nil {
		t.Fatal("empty-tenant Grant ACCEPTED")
	}
	if _, err := pool.Exec(bare, `INSERT INTO miniapp_effect_grants
(tenant, subject, object, operation) VALUES ('', 'u1', 'op:e', 'e.exec')`); err == nil {
		t.Fatal("empty-tenant direct INSERT ACCEPTED (CHECK missing)")
	}
}

// TestGrantConcurrentRevokeIsolation: a revoke/grant storm in one
// tenant never disturbs authorization in a sibling tenant, and
// the stormed tenant converges on last-writer state.
func TestGrantConcurrentRevokeIsolation(t *testing.T) {
	_, g := fxWorld(t)
	perm := authz.Permission{Subject: "u1", Object: "op:storm", Operation: "storm.exec"}
	bare := context.Background()
	ctxA := tenantctx.Install(bare, "tenA", "u1")
	ctxB := tenantctx.Install(bare, "tenB", "u1")
	if err := g.Grant(bare, "tenA", "u1", "op:storm", "storm.exec"); err != nil {
		t.Fatal(err)
	}
	if err := g.Grant(bare, "tenB", "u1", "op:storm", "storm.exec"); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	lastOp := "grant"
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				if (i+j)%2 == 0 {
					_ = g.Revoke(bare, "tenA", "u1", "op:storm", "storm.exec")
					mu.Lock()
					lastOp = "revoke"
					mu.Unlock()
				} else {
					_ = g.Grant(bare, "tenA", "u1", "op:storm", "storm.exec")
					mu.Lock()
					lastOp = "grant"
					mu.Unlock()
				}
				// Sibling tenant must allow throughout the storm.
				if ok, err := g.Allows(ctxB, perm); err != nil || !ok {
					t.Errorf("sibling disturbed: ok=%v err=%v", ok, err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	mu.Lock()
	want := lastOp == "grant"
	mu.Unlock()
	if ok, err := g.Allows(ctxA, perm); err != nil || ok != want {
		t.Fatalf("stormed tenant: ok=%v want=%v err=%v", ok, want, err)
	}
}

// TestGrantTenancyMigrationQuarantine: a genuinely pre-tenancy
// grants table (no tenant column, legacy rows) run through the
// REAL 000003 SQL quarantines every legacy row and authorizes
// nothing afterwards. The table is restored to post-tenancy
// shape so later tests are unaffected.
func TestGrantTenancyMigrationQuarantine(t *testing.T) {
	pool, g := fxWorld(t)
	bare := context.Background()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `TRUNCATE miniapp_effect_grants_quarantine`)
		_, _ = pool.Exec(context.Background(), `TRUNCATE miniapp_effect_grants`)
	})
	if _, err := pool.Exec(bare, `TRUNCATE miniapp_effect_grants_quarantine`); err != nil {
		t.Fatal(err)
	}
	// Downgrade to the pre-tenancy shape: old 3-col PK, no tenant.
	// G2-06: the 000006 tenant_isolation policy depends on the
	// tenant column — drop it (and disable RLS) first; restored
	// by re-applying schema000006 at the end of this test.
	for _, ddl := range []string{
		`DROP POLICY IF EXISTS tenant_isolation ON miniapp_effect_grants`,
		`ALTER TABLE miniapp_effect_grants DISABLE ROW LEVEL SECURITY`,
		`ALTER TABLE miniapp_effect_grants DROP CONSTRAINT miniapp_effect_grants_pkey`,
		`ALTER TABLE miniapp_effect_grants DROP CONSTRAINT miniapp_effect_grants_tenant_check`,
		`ALTER TABLE miniapp_effect_grants DROP COLUMN tenant`,
		`ALTER TABLE miniapp_effect_grants ADD CONSTRAINT miniapp_effect_grants_pkey
PRIMARY KEY (subject, object, operation)`,
		`INSERT INTO miniapp_effect_grants (subject, object, operation, version)
VALUES ('u1', 'op:leg', 'leg.exec', 3)`,
	} {
		if _, err := pool.Exec(bare, ddl); err != nil {
			t.Fatalf("downgrade %q: %v", ddl, err)
		}
	}
	// Apply the real migration SQL (single source with the
	// release migrator: same embedded bytes).
	if _, err := pool.Exec(bare, schema000003); err != nil {
		t.Fatalf("000003: %v", err)
	}
	var q, live int
	_ = pool.QueryRow(bare, `SELECT count(*) FROM miniapp_effect_grants_quarantine`).Scan(&q)
	_ = pool.QueryRow(bare, `SELECT count(*) FROM miniapp_effect_grants`).Scan(&live)
	if q != 1 || live != 0 {
		t.Fatalf("quarantine=%d live=%d (want 1, 0)", q, live)
	}
	// The legacy grant authorizes nothing in any tenant.
	legacy := authz.Permission{Subject: "u1", Object: "op:leg", Operation: "leg.exec"}
	for _, ten := range []string{"tenA", "tenB"} {
		ctx := tenantctx.Install(bare, ten, "u1")
		if ok, _ := g.Allows(ctx, legacy); ok {
			t.Fatalf("legacy grant ALLOWED in %s after quarantine", ten)
		}
	}
	// Re-apply is a no-op for live grants (test setup re-runs DDL):
	// grant, re-apply, still allowed, quarantine unchanged.
	if err := g.Grant(bare, "tenA", "u1", "op:leg", "leg.exec"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bare, schema000003); err != nil {
		t.Fatalf("000003 re-apply: %v", err)
	}
	ctxA := tenantctx.Install(bare, "tenA", "u1")
	if ok, err := g.Allows(ctxA, legacy); err != nil || !ok {
		t.Fatalf("re-apply moved live grant: ok=%v err=%v", ok, err)
	}
	_ = pool.QueryRow(bare, `SELECT count(*) FROM miniapp_effect_grants_quarantine`).Scan(&q)
	if q != 1 {
		t.Fatalf("re-apply quarantined live rows (q=%d)", q)
	}
	// Restore G2-06 RLS (dropped above for the downgrade).
	if _, err := pool.Exec(bare, schema000006); err != nil {
		t.Fatalf("000006 restore: %v", err)
	}
}
