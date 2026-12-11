package runtime_test

// G2-06 F-01 fresh-database lifecycle: durable migrations
// must succeed on a database with NO pre-provisioned
// studio_app role; canonical provisioning afterwards
// completes login + grants (existing tables via direct
// grants, future tables via default privileges); app-role
// CRUD under enforced RLS then works. This is the exact
// sequence prompt14 found broken (bare GRANT TO studio_app
// failed migration on fresh DBs).

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

func TestFreshDBDurableLifecycle(t *testing.T) {
	ctx := context.Background()
	ownerDSN := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)

	// 1. No application role: drop studio_app cluster-wide
	// (disposable lane only; serial -p 1 execution, other
	// legs re-provision via EnsureLiveRole in their setups).
	if _, err := owner.Exec(ctx, `DROP OWNED BY studio_app CASCADE`); err != nil {
		// Role may not exist at all on a virgin cluster — only
		// tolerate that, via the EXISTS check below.
		var exists bool
		_ = owner.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='studio_app')`).Scan(&exists)
		if exists {
			t.Fatalf("drop owned by studio_app: %v", err)
		}
	}
	if _, err := owner.Exec(ctx, `DROP ROLE IF EXISTS studio_app`); err != nil {
		t.Fatalf("drop pre-existing studio_app: %v", err)
	}
	// 2. Fresh database; durable migrations must succeed
	// with NO studio_app present (guarded grants).
	const freshDB = "rls_fresh_test"
	if _, err := owner.Exec(ctx, `DROP DATABASE IF EXISTS `+freshDB+` WITH (FORCE)`); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `CREATE DATABASE `+freshDB); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = owner.Exec(context.Background(), `DROP DATABASE IF EXISTS `+freshDB+` WITH (FORCE)`)
	})
	freshURL, err := url.Parse(ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	freshURL.Path = "/" + freshDB
	freshDSN := freshURL.String()
	scratch, err := pgxpool.New(ctx, freshDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(scratch.Close)
	if _, err := tdurable.MigrateUp(ctx, scratch); err != nil {
		t.Fatalf("durable migrate on fresh DB without studio_app: %v (F-01 regression)", err)
	}
	// Migration must NOT have created the role (canonical
	// order: provisioning owns role creation, migrations
	// only guard grants).
	var roleExists bool
	if err := scratch.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = 'studio_app')`).Scan(&roleExists); err != nil {
		t.Fatal(err)
	}
	if roleExists {
		t.Fatal("migration created studio_app (provisioning owns role creation)")
	}

	// 3. Canonical provisioning: live role + grant step
	// (direct grants on existing tables + default
	// privileges for future tables — the documented
	// provisioning grant step).
	if err := dbenv.EnsureLiveRole(ctx, scratch); err != nil {
		t.Fatalf("EnsureLiveRole: %v", err)
	}
	grantStep := []string{
		`GRANT SELECT,INSERT,UPDATE,DELETE ON durable_workflows, durable_steps, durable_signals TO studio_app`,
		`GRANT USAGE ON SCHEMA miniapp_sweep TO studio_app`,
		`GRANT EXECUTE ON FUNCTION miniapp_sweep.due_wakeups(timestamptz, interval, int) TO studio_app`,
		`GRANT EXECUTE ON FUNCTION miniapp_sweep.stuck_workflows(timestamptz, int) TO studio_app`,
		`GRANT EXECUTE ON FUNCTION miniapp_sweep.due_expiries(timestamptz, int) TO studio_app`,
		`ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT,INSERT,UPDATE,DELETE ON TABLES TO studio_app`,
		`GRANT USAGE,SELECT,UPDATE ON ALL SEQUENCES IN SCHEMA public TO studio_app`,
	}
	for _, q := range grantStep {
		if _, err := scratch.Exec(ctx, q); err != nil {
			t.Fatalf("provisioning grant %q: %v", q, err)
		}
	}
	// 4. Login + privilege configuration verified.
	var canLogin, bypass, super bool
	if err := scratch.QueryRow(ctx, `SELECT rolcanlogin, rolbypassrls, rolsuper FROM pg_roles WHERE rolname='studio_app'`).
		Scan(&canLogin, &bypass, &super); err != nil {
		t.Fatal(err)
	}
	if !canLogin || bypass || super {
		t.Fatalf("studio_app login=%v bypass=%v super=%v, want LOGIN+NOBYPASSRLS+NOSUPERUSER", canLogin, bypass, super)
	}
	for _, tbl := range []string{"durable_workflows", "durable_steps", "durable_signals"} {
		var has bool
		if err := scratch.QueryRow(ctx, `SELECT has_table_privilege('studio_app', $1, 'SELECT')`, tbl).Scan(&has); err != nil {
			t.Fatal(err)
		}
		if !has {
			t.Errorf("studio_app lacks SELECT on existing table %s after provisioning", tbl)
		}
	}
	// 5. Future tables created by the migrator inherit
	// grants via default privileges.
	if _, err := scratch.Exec(ctx, `CREATE TABLE future_probe (id int)`); err != nil {
		t.Fatal(err)
	}
	var futureHas bool
	if err := scratch.QueryRow(ctx, `SELECT has_table_privilege('studio_app', 'future_probe', 'SELECT')`).Scan(&futureHas); err != nil {
		t.Fatal(err)
	}
	if !futureHas {
		t.Error("future table created post-provisioning lacks studio_app grant (default privileges broken)")
	}

	// 6. App-role CRUD under enforced RLS (studio_app_test,
	// the lane's known-credential app role): create as
	// ten1 via test harness grants, invisible to ten2.
	if err := mtest.EnsureAppTestRole(ctx, scratch); err != nil {
		t.Fatal(err)
	}
	if err := mtest.GrantAppTestDML(ctx, scratch, "durable_workflows", "durable_steps", "durable_signals"); err != nil {
		t.Fatal(err)
	}
	appDSN := freshURL.String()
	au, _ := url.Parse(appDSN)
	au.User = url.UserPassword(dbenv.TestRoleName, dbenv.TestRolePassword)
	appPool, err := pgxpool.New(ctx, au.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	ownerStore, err := tdurable.NewPGStore(scratch)
	if err != nil {
		t.Fatal(err)
	}
	appStore, err := tdurable.NewPGStore(appPool)
	if err != nil {
		t.Fatal(err)
	}
	wf := tdurable.Workflow{Tenant: "ten1", ID: "fresh1", Kind: "k", Version: "v1", Status: tdurable.StatusPending}
	if err := ownerStore.CreateWorkflow(ctx, wf); err != nil {
		t.Fatalf("owner create (setup): %v", err)
	}
	if _, err := appStore.GetWorkflow(ctx, "ten2", "fresh1"); err == nil {
		t.Fatal("cross-tenant GetWorkflow succeeded on fresh DB (RLS leak)")
	}
	got, err := appStore.GetWorkflow(ctx, "ten1", "fresh1")
	if err != nil || got.ID != "fresh1" {
		t.Fatalf("own-tenant GetWorkflow = %+v,%v", got, err)
	}
	fmt.Println("fresh lifecycle ok")
}
