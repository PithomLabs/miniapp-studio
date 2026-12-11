package pgstore

// G2-06 step 1 RLS legs: forced row-level security proven
// under the restricted APP role (never superuser/owner —
// those bypass or are subject to FORCE but cannot prove the
// production privilege shape). Setup uses the owner pool
// (testStore) for migration/role provisioning only; every
// assertion below runs on an app-role pool derived from the
// same scratch-verified DSN by credential rewrite only
// (destination unchanged — the endpoint guard already
// proved this target is a disposable scratch database).

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// testAppRolePassword mirrors dbenv.TestRolePassword (kernel
// tests cannot import dbenv — module boundary). Test-only
// credential for the disposable lane, same convention as
// testdb's fixed test role.
const testAppRolePassword = "c0ffee5eed00d5eed00d5eed00d5eed00d5eed00d5eed00d5eed00d5eed00d5eed"

const testAppRole = "studio_app_test"

func ensureKernelAppRole(t *testing.T, ctx context.Context, owner *pgxpool.Pool) {
	t.Helper()
	var exists bool
	if err := owner.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = $1)`, testAppRole).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		if _, err := owner.Exec(ctx, `CREATE ROLE `+testAppRole+` LOGIN PASSWORD '`+testAppRolePassword+`' NOSUPERUSER NOBYPASSRLS`); err != nil {
			t.Fatalf("create app role: %v", err)
		}
	}
	for _, tbl := range []string{"kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts", "kernel_receipts", "kernel_cursors", "kernel_tick_controls"} {
		if _, err := owner.Exec(ctx, `GRANT SELECT,INSERT,UPDATE,DELETE ON `+tbl+` TO `+testAppRole); err != nil {
			t.Fatalf("grant %s: %v", tbl, err)
		}
	}
	if _, err := owner.Exec(ctx, `GRANT USAGE,SELECT,UPDATE ON ALL SEQUENCES IN SCHEMA public TO `+testAppRole); err != nil {
		t.Fatalf("grant sequences: %v", err)
	}
}

func appKeyDSN(t *testing.T, ownerDSN string) string {
	t.Helper()
	u, err := url.Parse(ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(testAppRole, testAppRolePassword)
	return u.String()
}

func TestKernelRLSAppRoleIsolation(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	ensureKernelAppRole(t, ctx, st.pool)

	appPool, err := pgxpool.New(ctx, appKeyDSN(t, testDSN(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	app, err := OpenWithPool(ctx, appPool)
	if err != nil {
		t.Fatalf("open with app pool: %v", err)
	}

	keyA := idempotency.Key{Tenant: "tenA", Namespace: "ns", Key: "k1"}
	// Happy path under app role: claim + lookup + complete.
	won, _, err := app.Idempotency().Claim(ctx, keyA, time.Minute)
	if err != nil || !won {
		t.Fatalf("app claim won=%v err=%v", won, err)
	}
	if _, err := app.Idempotency().Lookup(ctx, keyA); err != nil {
		t.Fatalf("app lookup own tenant: %v", err)
	}
	if err := app.Idempotency().Complete(ctx, keyA, []byte("res")); err != nil {
		t.Fatalf("app complete: %v", err)
	}
	// Journal + receipts happy paths under app role.
	jk := journal.Key{Tenant: "tenA", Namespace: "ns", Key: "op1"}
	if _, err := app.Journal().Open(ctx, jk); err != nil {
		t.Fatalf("app journal open: %v", err)
	}
	att, err := app.Journal().BeginAttempt(ctx, jk)
	if err != nil {
		t.Fatalf("app begin attempt: %v", err)
	}
	if err := app.Journal().Decide(ctx, jk, att.Number, journal.StateConfirmed, "ok"); err != nil {
		t.Fatalf("app decide: %v", err)
	}
	rk := receipts.Key{Tenant: "tenA", Namespace: "ns", Op: "op1", Attempt: att.Number}
	if err := app.Receipts().Append(ctx, rk, receipts.Receipt{Outcome: "ok", Evidence: map[string]string{}, At: time.Now(), Actor: "t", Digest: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}); err != nil {
		t.Fatalf("app receipt append: %v", err)
	}

	// Wrong-tenant READ via store API: no claim visible.
	keyB := idempotency.Key{Tenant: "tenB", Namespace: "ns", Key: "k1"}
	if _, err := app.Idempotency().Lookup(ctx, keyB); err != idempotency.ErrNoClaim {
		t.Fatalf("cross-tenant lookup err = %v, want ErrNoClaim", err)
	}
	// Wrong-tenant raw read under GUC=tenB: zero rows for tenA data.
	txB, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txB.Rollback(ctx)
	if _, err := txB.Exec(ctx, "SELECT set_config('app.tenant_id', 'tenB', true)"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := txB.QueryRow(ctx, `SELECT count(*) FROM kernel_idempotency WHERE tenant = 'tenA'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("wrong-tenant GUC read %d tenA rows, want 0 (RLS)", n)
	}
	// Wrong-tenant WRITE under GUC=tenA: WITH CHECK refuses tenB insert;
	// UPDATE of tenB row affects zero rows.
	if _, err := txB.Exec(ctx, "SELECT set_config('app.tenant_id', 'tenA', true)"); err != nil {
		t.Fatal(err)
	}
	tag, err := txB.Exec(ctx, `UPDATE kernel_effects SET state = 'FAILED' WHERE tenant = 'tenB' AND namespace = 'ns' AND op = 'op1'`)
	if err != nil {
		t.Fatalf("cross-tenant update errored (want zero rows): %v", err)
	}
	if tag.RowsAffected() != 0 {
		t.Fatalf("cross-tenant update affected %d rows, want 0", tag.RowsAffected())
	}
	if _, err := txB.Exec(ctx, `INSERT INTO kernel_idempotency (tenant, namespace, key, lease_until) VALUES ('tenB','ns','k2', now() + interval '1 minute')`); err == nil {
		t.Fatal("cross-tenant INSERT under GUC=tenA accepted (WITH CHECK must refuse)")
	}
	_ = txB.Rollback(ctx)

	// Missing GUC entirely (bare app-pool conn): zero rows —
	// fail-closed default (current_setting '' matches nothing).
	var bare int
	if err := appPool.QueryRow(ctx, `SELECT count(*) FROM kernel_effects`).Scan(&bare); err != nil {
		t.Fatal(err)
	}
	if bare != 0 {
		t.Fatalf("unarmed app conn saw %d effect rows, want 0 (missing GUC must fail closed)", bare)
	}
}
