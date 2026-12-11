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
	"kernel_audit_events":  {false, false},
	"kernel_idempotency":   {false, false},
	"kernel_effects":       {false, false},
	"kernel_attempts":      {false, false},
	"kernel_receipts":      {false, false},
	"kernel_cursors":       {false, false},
	"kernel_tick_controls": {false, false},
	// runtime/fx (step 2).
	"miniapp_effect_grants":        {false, false},
	"miniapp_effect_attempt_authz": {false, false},
	"miniapp_fx_dispatch":          {false, false},
	// runtime/execa (step 3).
	"miniapp_command_results":   {false, false},
	"miniapp_job_intake":        {false, false},
	"miniapp_start_attribution": {false, false},
	"miniapp_exec_refs":         {false, false},
	// runtime/execb (step 3).
	"miniapp_step_markers":        {false, false},
	"miniapp_delivery_identities": {false, false},
	"miniapp_approval_bindings":   {false, false},
	"miniapp_version_adoptions":   {false, false},
	"miniapp_wait_expiries":       {false, false},
	"miniapp_approval_accepts":    {false, false},
	// t1 (step 4).
	"durable_workflows":  {false, false},
	"durable_steps":      {false, false},
	"durable_signals":    {false, false},
	"approvals_requests": {false, false},
	"evidence_records":   {false, false},
}

func TestRLSCatalogPins(t *testing.T) {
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
WHERE rolname IN ('studio_app','studio_app_test','studio_lookup')`)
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
}
