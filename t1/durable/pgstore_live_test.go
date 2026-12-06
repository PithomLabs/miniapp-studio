package durable

// Live PG proofs (RTD2 writes, RTD5 executes). Every test gates on
// testdb.RunDSN (skips without TEST_DATABASE_URL + NEON_* policy).
// NEVER label these PASS without executing them against Neon.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/testdb"
)

func livePGStore(t *testing.T) *PGStore {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, liveEnsureMigrated(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	s, err := NewPGStore(pool)
	if err != nil {
		t.Fatalf("pgstore: %v", err)
	}
	return s
}

func TestMigrate_FreshApplyAndRerun(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.RunDSN(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	first, err := MigrateUp(ctx, pool)
	if err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	second, err := MigrateUp(ctx, pool)
	if err != nil {
		t.Fatalf("re-run must be idempotent: %v", err)
	}
	if len(second) != 0 {
		t.Fatalf("re-run must apply nothing, applied %v (first: %v)", second, first)
	}
	for _, table := range []string{"durable_workflows", "durable_steps", "durable_signals", "durable_schema_migrations"} {
		var one int
		if err := pool.QueryRow(ctx,
			`SELECT 1 FROM information_schema.tables WHERE table_name = $1`, table).Scan(&one); err != nil {
			t.Errorf("table %s missing after migrate: %v", table, err)
		}
	}
}

func TestStoreConformancePG(t *testing.T) {
	s := livePGStore(t)
	conformanceStore(t, func(t *testing.T) Store {
		t.Helper()
		return s
	})
}

func TestMigrate_UpDownUpCycle(t *testing.T) {
	// F-minor-5: down files are real and reversible — full cycle on a
	// live run DB. Ends migrated (tests share one run DB per process
	// and run sequentially, so leaving it down would break followers).
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.RunDSN(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	tableExists := func(table string) bool {
		var one int
		return pool.QueryRow(ctx,
			`SELECT 1 FROM information_schema.tables WHERE table_name = $1`, table).Scan(&one) == nil
	}
	if _, err := MigrateUp(ctx, pool); err != nil {
		t.Fatalf("up: %v", err)
	}
	down, err := MigrateDown(ctx, pool)
	if err != nil {
		t.Fatalf("down: %v", err)
	}
	if len(down) != 3 || down[0] != "000003_fence_gen.up.sql" || down[2] != "000001_durable_core.up.sql" {
		t.Fatalf("must roll back newest-first, got %v", down)
	}
	for _, table := range []string{"durable_workflows", "durable_steps", "durable_signals"} {
		if tableExists(table) {
			t.Errorf("table %s must be gone after down", table)
		}
	}
	// Down on a clean DB is a no-op (tracking table present but empty;
	// a never-migrated DB without the table takes the same path).
	again, err := MigrateDown(ctx, pool)
	if err != nil {
		t.Fatalf("down on clean DB: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("down on clean DB must roll back nothing, got %v", again)
	}
	up, err := MigrateUp(ctx, pool)
	if err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if len(up) != 3 {
		t.Fatalf("re-up must reapply all three, got %v", up)
	}
	for _, table := range []string{"durable_workflows", "durable_steps", "durable_signals"} {
		if !tableExists(table) {
			t.Errorf("table %s missing after re-up", table)
		}
	}
}

func TestInsertSignalTxRollbackCommit(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, liveEnsureMigrated(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	s, err := NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	wid := "sigtx-" + time.Now().UTC().Format("150405.000000000")
	if err := s.CreateWorkflow(ctx, Workflow{Tenant: "c", ID: wid,
		Kind: "k", Version: "v1", Status: StatusWaiting}); err != nil {
		t.Fatal(err)
	}
	rec := SignalRecord{WorkflowID: wid, Channel: "ch", Payload: []byte("p")}
	countSignals := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM durable_signals WHERE tenant_id = 'c' AND workflow_id = $1`, wid).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Rollback erases.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := InsertSignalTx(ctx, tx, "c", rec); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countSignals(); n != 0 {
		t.Fatalf("rolled-back signal visible: %d rows", n)
	}
	// Commit persists.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := InsertSignalTx(ctx, tx2, "c", rec); err != nil {
		_ = tx2.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countSignals(); n != 1 {
		t.Fatalf("committed signals = %d, want 1", n)
	}
	// Unknown workflow fails (fail-closed parity with pool path).
	if err := InsertSignalTx(ctx, nil, "c", rec); err == nil {
		t.Fatal("nil tx accepted")
	}
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx3.Rollback(ctx) }()
	bad := rec
	bad.WorkflowID = "no-such-workflow"
	if err := InsertSignalTx(ctx, tx3, "c", bad); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown workflow = %v, want ErrNotFound", err)
	}
}
