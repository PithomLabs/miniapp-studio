package w1pilot

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

// TestPilotProcessKill is acceptance 2 at process level: an executor
// running a pending wait is SIGKILLed and a replacement executor in
// a live process resumes from persisted state. Unlike
// TestPilotRestartRecovery (graceful in-process Shutdown), the
// killed executor gets no cleanup: recovery must come from durable
// state alone.
//
// Shape: the test binary re-executes itself as the victim
// (W1DRILL_CHILD=1). The parent provisions (no executor of its
// own, so nothing masks the kill), waits for the registered row,
// SIGKILLs the child, then constructs the replacement Service and
// proves resume/continuity/single-outcome. Skips honestly without
// Neon like every DB test.
func TestPilotProcessKill(t *testing.T) {
	if os.Getenv("W1DRILL_CHILD") == "1" {
		drillChildMain(t)
		return
	}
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

	const tenant, entity = "tenant-w1-kill", "lead-kill"
	child := exec.Command(os.Args[0], "-test.run", "TestPilotProcessKill", "-test.v")
	child.Env = append(os.Environ(),
		"W1DRILL_CHILD=1",
		"W1DRILL_DSN="+dsn,
		"W1DRILL_TENANT="+tenant,
		"W1DRILL_ENTITY="+entity,
	)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		t.Fatalf("spawn victim: %v", err)
	}
	// Wait for the DURABLE registered row (submit+insert committed),
	// not for child output: kill lands on a deterministic state.
	// A single reaper goroutine owns Wait (double-Wait is an
	// error); a child death fails fast instead of burning the
	// deadline.
	reaped := make(chan *os.ProcessState, 1)
	go func() {
		st, _ := child.Process.Wait()
		reaped <- st
	}()
	deadline := time.Now().Add(120 * time.Second)
	for {
		var state string
		qerr := owner.QueryRow(ctx, `SELECT state FROM studio.pilot_waits WHERE tenant_id = $1 AND entity = $2`,
			tenant, entity).Scan(&state)
		if qerr == nil && state == "registered" {
			break
		}
		select {
		case <-reaped:
			t.Fatalf("victim died before registering (see child output above)")
		default:
		}
		if time.Now().After(deadline) {
			_ = child.Process.Kill()
			t.Fatalf("victim never registered (last query err: %v)", qerr)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatalf("SIGKILL victim: %v", err)
	}
	st := <-reaped
	if ws, ok := st.Sys().(syscall.WaitStatus); !ok || ws.Signal() != syscall.SIGKILL {
		t.Fatalf("victim exit = %v, want SIGKILL", st)
	}
	// Replacement executor: fresh process-family member on the same
	// run database. Nothing here ran an executor before.
	replacement, err := NewVersion(app, slog.Default(), CompatVersion)
	if err != nil {
		t.Fatalf("replacement: %v", err)
	}
	t.Cleanup(func() { _ = replacement.Shutdown(30 * time.Second) })
	if err := replacement.Signal(ctx, tenant, entity, WaitApproval, `{"ok":true,"round":"kill"}`); err != nil {
		t.Fatalf("Signal after kill: %v", err)
	}
	got := awaitDecided(t, replacement, tenant, entity, WaitApproval, 120*time.Second)
	if got.Outcome != "decided" || got.Payload != `{"ok":true,"round":"kill"}` {
		t.Fatalf("resumed outcome = %+v", got)
	}
	in := Input{Tenant: tenant, Entity: entity, Wait: WaitApproval, TimeoutSecs: 300, IdemKey: "k1"}
	run2, err := replacement.Start(ctx, in)
	if err != nil || run2 != RunIDFor(in) {
		t.Fatalf("run continuity = %q, %v", run2, err)
	}
	var markers int
	if err := owner.QueryRow(ctx, `SELECT COUNT(*) FROM studio.pilot_markers WHERE tenant_id = $1`, tenant).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("markers = %d (err=%v), want exactly one outcome (no repeat)", markers, err)
	}
}

// drillChildMain runs inside the re-executed victim: start one wait
// on the parent-provisioned run database, then park until killed.
// It deliberately performs no migration/grant work (parent owns
// setup) and prints nothing the parent depends on.
func drillChildMain(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	dsn := os.Getenv("W1DRILL_DSN")
	tenant := os.Getenv("W1DRILL_TENANT")
	entity := os.Getenv("W1DRILL_ENTITY")
	if dsn == "" || tenant == "" || entity == "" {
		t.Fatalf("victim missing drill env")
	}
	pool, err := store.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("victim pool: %v", err)
	}
	defer pool.Close()
	svc, err := NewVersion(pool, slog.Default(), CompatVersion)
	if err != nil {
		t.Fatalf("victim service: %v", err)
	}
	in := Input{Tenant: tenant, Entity: entity, Wait: WaitApproval, TimeoutSecs: 300, IdemKey: "k1"}
	if _, err := svc.Start(ctx, in); err != nil {
		t.Fatalf("victim start: %v", err)
	}
	select {} // parked in Recv until SIGKILL; no cleanup runs
}
