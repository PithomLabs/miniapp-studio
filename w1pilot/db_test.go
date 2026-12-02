package w1pilot

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func testService(t *testing.T, version string) *Service {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	if err := BootstrapSystemDB(ctx, owner, slog.Default(), dbenv.TestRoleName); err != nil {
		t.Fatalf("BootstrapSystemDB: %v", err)
	}
	app, err := store.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	svc, err := NewVersion(app, slog.Default(), version)
	if err != nil {
		t.Fatalf("NewVersion: %v", err)
	}
	t.Cleanup(func() { _ = svc.Shutdown(30 * time.Second) })
	return svc
}

func awaitDecided(t *testing.T, svc *Service, tenant, entity string, wait WaitKind, timeout time.Duration) WaitStatus {
	t.Helper()
	ctx := context.Background()
	deadline := time.Now().Add(timeout)
	for {
		st, err := svc.Status(ctx, tenant, entity, wait)
		if err != nil {
			t.Fatalf("Status: %v", err)
		}
		if st.Decided {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("wait %s/%s undecided after %v (state %s)", entity, wait, timeout, st.State)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestPilotThreeWaits is acceptance 1: one of each wait,
// signaled to completion with recorded outcomes.
func TestPilotThreeWaits(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	for _, wait := range []WaitKind{WaitApproval, WaitAcceptance, WaitPayment} {
		in := Input{Tenant: "tenant-w1-1", Entity: "lead-1", Wait: wait, TimeoutSecs: 120, IdemKey: "k-" + string(wait)}
		if _, err := svc.Start(ctx, in); err != nil {
			t.Fatalf("Start %s: %v", wait, err)
		}
		// Idempotent resubmit returns the same run.
		r1, err := svc.Start(ctx, in)
		if err != nil {
			t.Fatalf("resubmit %s: %v", wait, err)
		}
		r2, err := svc.Start(ctx, in)
		if err != nil || r1 != r2 {
			t.Fatalf("resubmit %s = %q vs %q, %v", wait, r1, r2, err)
		}
		if err := svc.Signal(ctx, "tenant-w1-1", "lead-1", wait, `{"ok":true}`); err != nil {
			t.Fatalf("Signal %s: %v", wait, err)
		}
		st := awaitDecided(t, svc, "tenant-w1-1", "lead-1", wait, 60*time.Second)
		if st.Outcome != "decided" || st.Payload != `{"ok":true}` {
			t.Fatalf("outcome %s = %+v", wait, st)
		}
	}
}

// TestPilotRestartRecovery is acceptance 2: shut the executor
// down mid-wait, rebuild it on the same database, and prove
// the signal still completes from durable progress.
func TestPilotRestartRecovery(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-2", Entity: "lead-2", Wait: WaitAcceptance, TimeoutSecs: 300, IdemKey: "k1"}
	run1, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(2 * time.Second) // let the wait go pending
	if err := svc.Shutdown(30 * time.Second); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	svc2 := testService(t, CompatVersion)
	if err := svc2.Signal(ctx, "tenant-w1-2", "lead-2", WaitAcceptance, `{"ok":true}`); err != nil {
		t.Fatalf("Signal after restart: %v", err)
	}
	st := awaitDecided(t, svc2, "tenant-w1-2", "lead-2", WaitAcceptance, 60*time.Second)
	if st.Outcome != "decided" {
		t.Fatalf("outcome = %+v", st)
	}
	run2, err := svc2.Start(ctx, in)
	if err != nil || run1 != run2 {
		t.Fatalf("run continuity = %q vs %q, %v", run1, run2, err)
	}
}

// TestPilotRedelivery is acceptance 3: concurrent duplicate
// signals produce exactly one recorded outcome.
func TestPilotRedelivery(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-3", Entity: "lead-3", Wait: WaitPayment, TimeoutSecs: 120, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in); err != nil {
		t.Fatalf("Start: %v", err)
	}
	done := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() { done <- svc.Signal(ctx, "tenant-w1-3", "lead-3", WaitPayment, `{"ok":true}`) }()
	}
	for i := 0; i < 4; i++ {
		if err := <-done; err != nil && !errors.Is(err, ErrWaitNotFound) {
			t.Fatalf("signal %d: %v", i, err)
		}
	}
	st := awaitDecided(t, svc, "tenant-w1-3", "lead-3", WaitPayment, 60*time.Second)
	if st.Outcome != "decided" {
		t.Fatalf("outcome = %+v", st)
	}
}

// TestPilotVersionDraining is acceptance 4: a v2 worker must
// neither steal nor complete a v1-pending run; the v1 worker
// drains it after the v2 worker has run.
func TestPilotVersionDraining(t *testing.T) {
	svc1 := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-4", Entity: "lead-4", Wait: WaitApproval, TimeoutSecs: 300, IdemKey: "k1"}
	if _, err := svc1.Start(ctx, in); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(2 * time.Second)
	svc2 := testService(t, "2.0.0")
	time.Sleep(3 * time.Second) // let v2 poll; it must not touch v1's run
	st, err := svc1.Status(ctx, "tenant-w1-4", "lead-4", WaitApproval)
	if err != nil || st.Decided {
		t.Fatalf("v1 run disturbed by v2 worker: %+v %v", st, err)
	}
	if err := svc1.Signal(ctx, "tenant-w1-4", "lead-4", WaitApproval, `{"ok":true}`); err != nil {
		t.Fatalf("Signal: %v", err)
	}
	st = awaitDecided(t, svc1, "tenant-w1-4", "lead-4", WaitApproval, 60*time.Second)
	if st.Outcome != "decided" {
		t.Fatalf("outcome = %+v", st)
	}
	_ = svc2
}

// TestPilotTenantIsolation is acceptance 5: tenant B can neither
// see, signal, nor cancel tenant A's waits, and identical
// entities resolve to independent runs per tenant.
func TestPilotTenantIsolation(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	inA := Input{Tenant: "tenant-w1-a", Entity: "lead-9", Wait: WaitPayment, TimeoutSecs: 120, IdemKey: "k1"}
	runA, err := svc.Start(ctx, inA)
	if err != nil {
		t.Fatalf("Start A: %v", err)
	}
	if _, err := svc.Status(ctx, "tenant-w1-b", "lead-9", WaitPayment); !errors.Is(err, ErrWaitNotFound) {
		t.Fatalf("cross-tenant Status = %v, want not found", err)
	}
	if err := svc.Signal(ctx, "tenant-w1-b", "lead-9", WaitPayment, `{"ok":true}`); !errors.Is(err, ErrWaitNotFound) {
		t.Fatalf("cross-tenant Signal = %v, want not found", err)
	}
	if _, err := svc.Cancel(ctx, "tenant-w1-b", "lead-9", WaitPayment); !errors.Is(err, ErrWaitNotFound) {
		t.Fatalf("cross-tenant Cancel = %v, want not found", err)
	}
	inB := Input{Tenant: "tenant-w1-b", Entity: "lead-9", Wait: WaitPayment, TimeoutSecs: 120, IdemKey: "k1"}
	runB, err := svc.Start(ctx, inB)
	if err != nil {
		t.Fatalf("Start B: %v", err)
	}
	if runA == runB {
		t.Fatal("cross-tenant run IDs collide")
	}
	if err := svc.Signal(ctx, "tenant-w1-b", "lead-9", WaitPayment, `{"ok":true}`); err != nil {
		t.Fatalf("Signal B: %v", err)
	}
	stB := awaitDecided(t, svc, "tenant-w1-b", "lead-9", WaitPayment, 60*time.Second)
	if stB.Outcome != "decided" {
		t.Fatalf("B outcome = %+v", stB)
	}
	stA, err := svc.Status(ctx, "tenant-w1-a", "lead-9", WaitPayment)
	if err != nil || stA.Decided {
		t.Fatalf("A disturbed by B signal: %+v %v", stA, err)
	}
}

// TestPilotTimeoutAndCancel covers bounded waits and operator
// cancellation: short timeouts record timeout outcomes, and
// cancel flips registered waits without touching decided ones.
func TestPilotTimeoutAndCancel(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-5", Entity: "lead-5", Wait: WaitAcceptance, TimeoutSecs: 2, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in); err != nil {
		t.Fatalf("Start: %v", err)
	}
	st := awaitDecided(t, svc, "tenant-w1-5", "lead-5", WaitAcceptance, 120*time.Second)
	if st.Outcome != "timeout" {
		t.Fatalf("outcome = %+v, want timeout", st)
	}
	in2 := Input{Tenant: "tenant-w1-5", Entity: "lead-6", Wait: WaitAcceptance, TimeoutSecs: 300, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in2); err != nil {
		t.Fatalf("Start 2: %v", err)
	}
	cst, err := svc.Cancel(ctx, "tenant-w1-5", "lead-6", WaitAcceptance)
	if err != nil || cst.State != "cancelled" {
		t.Fatalf("cancel = %+v %v", cst, err)
	}
	if err := svc.Signal(ctx, "tenant-w1-5", "lead-6", WaitAcceptance, `{"ok":true}`); !errors.Is(err, ErrWaitNotFound) {
		t.Fatalf("signal after cancel = %v", err)
	}
}

// TestBootstrapMigratesAppDataSource pins the version-drain root
// fix: after BootstrapSystemDB, the app-datasource completion
// machinery exists, so cross-engine steps never attempt DDL as an
// unprivileged role (live 42501).
func TestBootstrapMigratesAppDataSource(t *testing.T) {
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	if err := BootstrapSystemDB(ctx, owner, slog.Default(), dbenv.TestRoleName); err != nil {
		t.Fatalf("BootstrapSystemDB: %v", err)
	}
	for _, table := range []string{"dbos_transaction_completion_migrations", "transaction_completion"} {
		var exists bool
		q := `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'dbos' AND table_name = $1)`
		if err := owner.QueryRow(ctx, q, table).Scan(&exists); err != nil || !exists {
			t.Fatalf("table dbos.%s exists=%v err=%v", table, exists, err)
		}
	}
	// Idempotent: second bootstrap is a clean no-op.
	if err := BootstrapSystemDB(ctx, owner, slog.Default(), dbenv.TestRoleName); err != nil {
		t.Fatalf("second bootstrap: %v", err)
	}
}

// TestDecideStepCoherence drives the shared decide-step statement
// directly: a registered wait flips and gains exactly one marker,
// while every terminal state gains no marker (prompt40 adversarial:
// the pre-CTE shape could strand a decided-marker beside a
// cancelled wait when Cancel won the flip).
func TestDecideStepCoherence(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	tenant := "tenant-w1-coh"
	mkrow := func(entity, state string) {
		t.Helper()
		if err := store.InTenantTx(ctx, svc.pool, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO studio.pilot_waits(tenant_id, entity, wait_kind, run_id, state)
				VALUES ($1, $2, 'approval', $3, $4)`, tenant, entity, "run-"+entity, state)
			return err
		}); err != nil {
			t.Fatalf("seed %s: %v", entity, err)
		}
	}
	mkrow("reg", "registered")
	for _, terminal := range []string{"decided", "timeout", "cancelled", "error"} {
		mkrow("t-"+terminal, terminal)
	}
	run := func(entity, run string) {
		t.Helper()
		if err := store.InTenantTx(ctx, svc.pool, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, decideStepSQL, "decided", tenant, entity, "approval", run, tenant, "approval", "decided", "{}")
			return err
		}); err != nil {
			t.Fatalf("step %s: %v", entity, err)
		}
	}
	run("reg", "run-reg")
	for _, terminal := range []string{"decided", "timeout", "cancelled", "error"} {
		run("t-"+terminal, "run-t-"+terminal)
	}
	var markers int
	if err := store.InTenantTx(ctx, svc.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COUNT(*) FROM studio.pilot_markers WHERE tenant_id = $1`, tenant).Scan(&markers)
	}); err != nil {
		t.Fatal(err)
	}
	if markers != 1 {
		t.Fatalf("markers = %d, want exactly 1 (registered flip only)", markers)
	}
	var state string
	if err := store.InTenantTx(ctx, svc.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state FROM studio.pilot_waits WHERE tenant_id = $1 AND entity = 'reg'`, tenant).Scan(&state)
	}); err != nil || state != "decided" {
		t.Fatalf("reg state = %q, %v", state, err)
	}
}

// TestPilotConcurrentDoubleCancel pins the fixed cancel contract:
// concurrent cancels never error and converge on terminal state
// (previously the flip loser returned ErrWaitState).
func TestPilotConcurrentDoubleCancel(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-dc", Entity: "lead-dc", Wait: WaitApproval, TimeoutSecs: 300, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in); err != nil {
		t.Fatalf("Start: %v", err)
	}
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			st, err := svc.Cancel(ctx, "tenant-w1-dc", "lead-dc", WaitApproval)
			if err == nil && !st.Decided {
				err = errors.New("cancel returned undecided terminal")
			}
			done <- err
		}()
	}
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatalf("cancel %d: %v", i, err)
		}
	}
	st, err := svc.Status(ctx, "tenant-w1-dc", "lead-dc", WaitApproval)
	if err != nil || st.State != "cancelled" {
		t.Fatalf("final = %+v %v, want cancelled", st, err)
	}
}

// TestPilotSignalAfterTimeout pins the terminal gate: signals to a
// timed-out wait are refused, never resurrected.
func TestPilotSignalAfterTimeout(t *testing.T) {
	svc := testService(t, CompatVersion)
	ctx := context.Background()
	in := Input{Tenant: "tenant-w1-sat", Entity: "lead-sat", Wait: WaitPayment, TimeoutSecs: 2, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in); err != nil {
		t.Fatalf("Start: %v", err)
	}
	st := awaitDecided(t, svc, "tenant-w1-sat", "lead-sat", WaitPayment, 120*time.Second)
	if st.Outcome != "timeout" {
		t.Fatalf("outcome = %+v, want timeout", st)
	}
	if err := svc.Signal(ctx, "tenant-w1-sat", "lead-sat", WaitPayment, `{"ok":true}`); !errors.Is(err, ErrWaitNotFound) {
		t.Fatalf("signal after timeout = %v, want not found", err)
	}
}
