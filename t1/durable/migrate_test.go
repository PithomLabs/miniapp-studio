package durable

// Hermetic migration-shape tests (RTD2). Fresh-apply + idempotent
// re-run need a database: they live in pgstore_live_test.go (Neon,
// owner-terminal). These pin the embedded set without touching one.

import (
	"strings"
	"testing"
)

func TestMigrate_VersionsListed(t *testing.T) {
	names, err := MigrationVersions()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"000001_durable_core.up.sql", "000002_consume_step.up.sql", "000003_fence_gen.up.sql", "000004_rls.up.sql"}
	if len(names) != len(want) {
		t.Fatalf("embedded set must be exactly %v: %v", want, names)
	}
	for i, w := range want {
		if names[i] != w {
			t.Fatalf("embedded set must be exactly %v: %v", want, names)
		}
	}
}

func TestMigrate_SQLShape(t *testing.T) {
	raw, err := migrationFS.ReadFile("migrations/000001_durable_core.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(raw)
	for _, table := range []string{"durable_workflows", "durable_steps", "durable_signals"} {
		if !strings.Contains(sql, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Errorf("up must create %s idempotently", table)
		}
	}
	// Tenant predicate support: every table carries tenant_id, and the
	// sweep/consume paths have their indexes.
	for _, want := range []string{
		"tenant_id  TEXT NOT NULL",
		"durable_workflows_sweep_idx",
		"durable_signals_consume_idx",
		"durable_signals_stale_idx",
		"PRIMARY KEY (tenant_id, id)",
		"PRIMARY KEY (tenant_id, workflow_id, name)",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("up must contain %q", want)
		}
	}
	// G2-06 step 4 reversal: 000001 itself still carries no RLS
	// (historical shape); the durable set as applied carries
	// ENABLE+FORCE+tenant_isolation via 000004 (asserted below).
	// Literal tenant predicates remain defense-in-depth.
	v2, err := migrationFS.ReadFile("migrations/000002_consume_step.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(v2), "consumed_at_step") {
		t.Error("v2 must add the consume-step column")
	}
	v3, err := migrationFS.ReadFile("migrations/000003_fence_gen.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(v3), "fence_generation") {
		t.Error("v3 must add the fence generation column")
	}
	v4, err := migrationFS.ReadFile("migrations/000004_rls.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	v4sql := string(v4)
	// G2-06: forced RLS on all three durable tables + sweep
	// definers under the dedicated owner role.
	for _, want := range []string{
		"ALTER TABLE durable_workflows ENABLE ROW LEVEL SECURITY",
		"ALTER TABLE durable_workflows FORCE ROW LEVEL SECURITY",
		"CREATE POLICY tenant_isolation ON durable_workflows",
		"CREATE POLICY tenant_isolation ON durable_steps",
		"CREATE POLICY tenant_isolation ON durable_signals",
		"miniapp_sweep_owner",
		"SECURITY DEFINER",
		"CREATE OR REPLACE FUNCTION miniapp_sweep.due_wakeups",
		"CREATE OR REPLACE FUNCTION miniapp_sweep.stuck_workflows",
		"CREATE OR REPLACE FUNCTION miniapp_sweep.due_expiries",
	} {
		if !strings.Contains(v4sql, want) {
			t.Errorf("v4 must contain %q", want)
		}
	}
}

func TestMigrate_DownVersionsListed(t *testing.T) {
	// F-minor-5: every up must have a paired down, listed newest-first
	// (the order MigrateDown rolls back).
	want := []string{"000004_rls.down.sql", "000003_fence_gen.down.sql", "000002_consume_step.down.sql", "000001_durable_core.down.sql"}
	names, err := MigrationDownVersions()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != len(want) {
		t.Fatalf("down set must be exactly %v: %v", want, names)
	}
	for i, w := range want {
		if names[i] != w {
			t.Fatalf("down set must be exactly %v: %v", want, names)
		}
	}
	ups, err := MigrationVersions()
	if err != nil {
		t.Fatal(err)
	}
	if len(ups) != len(want) {
		t.Fatalf("every up needs a paired down: ups=%v downs=%v", ups, names)
	}
}
