package runtime_test

// Forced-RLS catalog gate (G2-06 step 0): pins ENABLE/FORCE
// flags for every tenant-bearing kernel/runtime/t1 table
// plus role bypass/super flags, so enabling RLS
// chain-by-chain is deliberate and drift fails loudly.
// Expected flags flip per implementation step (kernel 1,
// fx 2, execa/execb 3, t1 4) — update this map ONLY in the
// step's own commit. Studio-schema tables are pinned by
// pgutil's golden schema test in the dev:test lane.
//
// Runs in the runtime PG18 lane (TEST_MINIAPP_DATABASE_URL;
// skips honestly without it, like every mtest leg).

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	grants "github.com/PithomLabs/miniapp-studio/grants"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/execb"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	tapprovals "github.com/PithomLabs/miniapp-studio/t1/approvals"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
	tevidence "github.com/PithomLabs/miniapp-studio/t1/evidence"
)

type rlsWant struct{ enable, force bool }

var rlsExpectedTables = map[string]rlsWant{
	// kernel (step 1 flips these).
	"kernel_audit_events":  {true, true},
	"kernel_idempotency":   {true, true},
	"kernel_effects":       {true, true},
	"kernel_attempts":      {true, true},
	"kernel_receipts":      {true, true},
	"kernel_cursors":       {true, true},
	"kernel_tick_controls": {true, true},
	// runtime/fx (step 2).
	"miniapp_effect_grants":        {true, true},
	"miniapp_effect_attempt_authz": {true, true},
	"miniapp_fx_dispatch":          {true, true},
	// runtime/execa (step 3).
	"miniapp_command_results":   {true, true},
	"miniapp_job_intake":        {true, true},
	"miniapp_start_attribution": {true, true},
	"miniapp_exec_refs":         {true, true},
	// runtime/execb (step 3).
	"miniapp_step_markers":        {true, true},
	"miniapp_delivery_identities": {true, true},
	"miniapp_approval_bindings":   {true, true},
	"miniapp_version_adoptions":   {true, true},
	"miniapp_wait_expiries":       {true, true},
	"miniapp_approval_accepts":    {true, true},
	// t1 (step 4).
	"durable_workflows":  {true, true},
	"durable_steps":      {true, true},
	"durable_signals":    {true, true},
	"approvals_requests": {true, true},
	"evidence_records":   {true, true},
}

func setupRLSCatalog(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	owner, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	if err := dbenv.EnsureLiveRole(ctx, owner); err != nil {
		t.Fatalf("live role: %v", err)
	}
	if err := mtest.EnsureAppTestRole(ctx, owner); err != nil {
		t.Fatalf("app test role: %v", err)
	}
	if err := grants.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("grants migrate: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kernel open: %v", err)
	}
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	ks.Close()
	if err := fx.MigrateTestDB(ctx, owner); err != nil {
		t.Fatalf("fx migrate: %v", err)
	}
	if err := execa.MigrateTestDB(ctx, owner); err != nil {
		t.Fatalf("execa migrate: %v", err)
	}
	if err := execb.MigrateTestDB(ctx, owner); err != nil {
		t.Fatalf("execb migrate: %v", err)
	}
	if _, err := tdurable.MigrateUp(ctx, owner); err != nil {
		t.Fatalf("durable migrate: %v", err)
	}
	if _, err := tapprovals.MigrateUp(ctx, owner); err != nil {
		t.Fatalf("approvals migrate: %v", err)
	}
	if _, err := tevidence.MigrateUp(ctx, owner); err != nil {
		t.Fatalf("evidence migrate: %v", err)
	}

	return owner
}

func TestRLSCatalogPins(t *testing.T) {
	ctx := context.Background()
	owner := setupRLSCatalog(t)
	for table, want := range rlsExpectedTables {
		var enable, force bool
		err := owner.QueryRow(ctx, `
SELECT c.relrowsecurity, c.relforcerowsecurity FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE c.relname = $1 AND n.nspname IN ('studio','public')`, table).Scan(&enable, &force)
		if err != nil {
			t.Errorf("%s: catalog query: %v", table, err)
			continue
		}
		if enable != want.enable || force != want.force {
			t.Errorf("%s: RLS enable=%v force=%v, want enable=%v force=%v (G2-06 step flip must update this pin deliberately)",
				table, enable, force, want.enable, want.force)
		}
	}
	rows, err := owner.Query(ctx, `
SELECT rolname, rolbypassrls, rolsuper FROM pg_roles
WHERE rolname IN ('studio_app','studio_app_test','studio_lookup','miniapp_sweep_owner')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var name string
		var bypass, super bool
		if err := rows.Scan(&name, &bypass, &super); err != nil {
			t.Fatal(err)
		}
		seen[name] = true
		if bypass || super {
			t.Errorf("role %s: bypassrls=%v super=%v, want both false", name, bypass, super)
		}
	}
	if !seen[dbenv.TestRoleName] {
		t.Errorf("test role %s not provisioned (harness foundation missing)", dbenv.TestRoleName)
	}
	if !seen["miniapp_sweep_owner"] {
		t.Error("sweep owner role missing (durable 000004 must create it NOLOGIN)")
	}

	// Step 5 hardening pins: sweep owner cannot login, app
	// roles are NOT members of it (no SET ROLE escalation),
	// definer functions are sweep-owned, and app EXECUTE
	// grants exist (studio_app from migration; test role via
	// the migration's guarded grant).
	var sweepCanLogin bool
	if err := owner.QueryRow(ctx, `SELECT rolcanlogin FROM pg_roles WHERE rolname = 'miniapp_sweep_owner'`).Scan(&sweepCanLogin); err != nil {
		t.Fatal(err)
	}
	if sweepCanLogin {
		t.Error("miniapp_sweep_owner can login, want NOLOGIN")
	}
	for _, appRole := range []string{"studio_app", dbenv.TestRoleName} {
		var member bool
		if err := owner.QueryRow(ctx, `
SELECT EXISTS(SELECT 1 FROM pg_auth_members m
JOIN pg_roles r ON r.oid = m.roleid
JOIN pg_roles g ON g.oid = m.member
WHERE r.rolname = 'miniapp_sweep_owner' AND g.rolname = $1)`, appRole).Scan(&member); err != nil {
			t.Fatal(err)
		}
		if member {
			t.Errorf("%s is a member of miniapp_sweep_owner (app role must hold EXECUTE only, never membership)", appRole)
		}
	}
	fnRows, err := owner.Query(ctx, `
SELECT p.proname, pg_get_userbyid(p.proowner) AS owner, p.prosecdef, '' 
FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE n.nspname = 'miniapp_sweep' AND p.proname IN ('due_wakeups','stuck_workflows','due_expiries')`)
	if err != nil {
		t.Fatal(err)
	}
	defer fnRows.Close()
	foundFn := map[string]bool{}
	var _dummy string
	for fnRows.Next() {
		var name, fnOwner string
		var secdef bool
		if err := fnRows.Scan(&name, &fnOwner, &secdef, &_dummy); err != nil {
			t.Fatal(err)
		}
		foundFn[name] = true
		if fnOwner != "miniapp_sweep_owner" || !secdef {
			t.Errorf("function %s: owner=%s secdef=%v, want miniapp_sweep_owner+SECURITY DEFINER", name, fnOwner, secdef)
		}
		if !seen["studio_app"] {
			continue // EXECUTE-to-studio_app asserted below via catalog query when present
		}
	}
	for _, fn := range []string{"due_wakeups", "stuck_workflows", "due_expiries"} {
		if !foundFn[fn] {
			t.Errorf("sweep function %s missing in miniapp_sweep schema", fn)
		}
	}
	if seen["studio_app"] {
		var execCount int
		if err := owner.QueryRow(ctx, `
SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE n.nspname = 'miniapp_sweep'
  AND p.proacl::text LIKE '%studio_app=%'`).Scan(&execCount); err != nil {
			t.Fatal(err)
		}
		if execCount != 3 {
			t.Errorf("sweep functions granted to studio_app: %d, want 3", execCount)
		}
	}
}

// TestT1RLSAppRoleIsolation proves step-4 t1 isolation under
// the restricted app role: durable workflow invisibility
// cross-tenant, approvals tenant threading (Get/Decide
// cross-tenant ErrNotFound), evidence append/query scoping,
// and sweep candidate visibility through the definer
// functions (EXECUTE-only for the app role).
func TestT1RLSAppRoleIsolation(t *testing.T) {
	ctx := context.Background()
	owner := setupRLSCatalog(t)
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	if err := mtest.EnsureAppTestRole(ctx, owner); err != nil {
		t.Fatal(err)
	}
	if err := mtest.GrantAppTestDML(ctx, owner,
		"durable_workflows", "durable_steps", "durable_signals",
		"approvals_requests", "evidence_records"); err != nil {
		t.Fatal(err)
	}
	appPool, err := pgxpool.New(ctx, mtest.AppDSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	_ = dsn

	ownerDurable, err := tdurable.NewPGStore(owner)
	if err != nil {
		t.Fatal(err)
	}
	appDurable, err := tdurable.NewPGStore(appPool)
	if err != nil {
		t.Fatal(err)
	}
	wf := tdurable.Workflow{Tenant: "ten1", ID: "wf1", Kind: "k", Version: "v1", Status: tdurable.StatusPending}
	if err := ownerDurable.CreateWorkflow(ctx, wf); err != nil {
		t.Fatal(err)
	}
	// Park as waiting with a future timer; the sweep below
	// queries from after the deadline so the row is due.
	dueAt := time.Now().Add(time.Hour)
	if _, _, err := ownerDurable.ParkWait(ctx, "ten1", "wf1", 0, "", &dueAt); err != nil {
		t.Fatalf("park: %v", err)
	}
	if _, err := appDurable.GetWorkflow(ctx, "ten2", "wf1"); err == nil {
		t.Fatal("cross-tenant GetWorkflow succeeded (RLS leak)")
	}
	got, err := appDurable.GetWorkflow(ctx, "ten1", "wf1")
	if err != nil || got.ID != "wf1" {
		t.Fatalf("own-tenant GetWorkflow = %+v,%v", got, err)
	}

	ownerAppr, err := tapprovals.NewPGStore(owner)
	if err != nil {
		t.Fatal(err)
	}
	appAppr, err := tapprovals.NewPGStore(appPool)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := ownerAppr.Submit(ctx, tapprovals.NewRequest{Tenant: "ten1", SubjectKind: "k", SubjectID: "s", AskedBy: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := appAppr.Get(ctx, "ten2", sub.ID); err == nil {
		t.Fatal("cross-tenant approvals Get succeeded")
	}
	if _, err := appAppr.Decide(ctx, "ten2", sub.ID, "mallory", true, ""); err == nil {
		t.Fatal("cross-tenant approvals Decide succeeded")
	}
	dec, err := appAppr.Decide(ctx, "ten1", sub.ID, "mom", true, "ok")
	if err != nil || dec.State != tapprovals.StateApproved {
		t.Fatalf("own-tenant decide = %+v,%v", dec, err)
	}

	ownerEv, err := tevidence.NewPGStore(owner)
	if err != nil {
		t.Fatal(err)
	}
	appEv, err := tevidence.NewPGStore(appPool)
	if err != nil {
		t.Fatal(err)
	}
	rec := tevidence.Record{Tenant: "ten1", Key: "k1", Layer: tevidence.LayerAudit, Decision: "d", Reason: "r"}
	if err := ownerEv.Append(ctx, rec); err != nil {
		t.Fatal(err)
	}
	rows2, err := appEv.Query(ctx, tevidence.Filter{Tenant: "ten2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows2) != 0 {
		t.Fatalf("cross-tenant evidence query = %v, want empty", rows2)
	}
	rows1, err := appEv.Query(ctx, tevidence.Filter{Tenant: "ten1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows1) != 1 {
		t.Fatalf("own-tenant evidence query = %v, want 1 row", rows1)
	}

	// Sweep definer: app role sees ten1's waiting workflow via
	// EXECUTE only (no direct cross-tenant table read above
	// already proved invisibility; candidate list includes it
	// because the sweep owner policy is role-scoped).
	due, err := appDurable.DueWakeups(ctx, dueAt.Add(time.Hour), time.Minute, 10)
	if err != nil {
		t.Fatalf("DueWakeups via definer: %v", err)
	}
	found := false
	for _, w := range due {
		if w.ID == "wf1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("DueWakeups did not surface ten1 pending workflow via definer: %v", due)
	}
}
