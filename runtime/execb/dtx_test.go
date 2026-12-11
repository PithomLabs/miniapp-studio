package execb

// AP1-D-02 Tx split-commit window proofs (ADR-0020 §Windows).
// Mechanism recap: business tx commits (app writes + SG-1 step
// marker), THEN the runtime Checkpoints (pointer/status/wait).
// Crash between them: resume reads the marker FIRST (present →
// skip re-execution, return recorded), then Checkpoints with
// the STILL-expected pointer (fence ownership makes read-then-
// checkpoint safe — no TOCTOU). This file proves each window:
//
//   T1 (windows 2+3): row-lock-parked kill between marker-commit
//   and Checkpoint → resume converges, exactly-once business.
//   T2 (window 4): pg_terminate ambiguity → fresh-connection
//   resume converges (never assumes rollback).
//   T3 (window 5): fence-loss interleave → ErrStaleTurn/Busy,
//   no silent success, no partial write.
//   T4 (window 6): consumed-but-uncheckpointed → RTD6 recovery
//   through the facade (same payload, no loss/dup).
//   Window 1 (business-tx crash → rollback → re-execute) is
//   proven by TestFKillTxPreCommit (K2 cross-ref, not redone).
//
// Labeling (ADR-0020 hard rule): split-commit (intent) is NEVER
// called atomic/single-transaction/one-tx in code or evidence —
// audited by grep at evidence time, not by test (too many legit
// "atomic" contexts for a mechanical check).

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

// fenceParkCh gates the T3 handler's slow step (nil = no park).
var fenceParkCh atomic.Value // chan struct{}

// TestDTxFenceLoss is window 5: turn A parks mid-Tx (pre-commit)
// past its TURN lease; turn B adopts the turn + installs a newer
// fence, then holds on A's live STEP lease (renewal keeps it held
// while A lives — no overlap possible). A released commits
// business+marker, then fails STALE at Checkpoint (fence moved —
// BusyError, back off, never silent success). B retries,
// marker-SKIPS (adopts A's write — zero callback executions),
// Checkpoints under its own fence, and completes. Exactly one
// business row (adopted, never duplicated); A's stale error is
// loud; B never re-executes the adopted write (callback count).
// The composition proved: markers make business writes idempotent
// across turns, fences serialize pointer moves, leases pace
// handoffs. Uses 100ms turn leases (fast) + the real 5s step
// lease (untouched constant); every wait exits on observed state.
func TestDTxFenceLoss(t *testing.T) {
	w := newFlowWorld(t)
	ctx := context.Background()
	rt, err := tdurable.NewRuntime(tdurable.Config{Store: w.store, Claims: w.ks.Idempotency(),
		Audit: w.audit, Receipts: w.ks.Receipts(), ClaimTTL: 100 * time.Millisecond,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	w.host.BindFlowRuntime(rt, w.store, w.audit)
	app := sdk.New("fence")
	spec := sdk.Spec[flowIn]{Permission: "t.fence",
		LogicalKey: func(in flowIn) string { return "fence:" + in.ID },
		Uses:       []sdk.CapabilityRef{flowMailer}, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, "t.fence", spec,
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	sites := []flowtranslate.Site{
		{Name: "profile", Verb: "Load"},
		{Name: "commit", Verb: "Tx"},
	}
	m := flowtranslate.Manifest{Flow: "t.fence", Handler: "fenceHandler",
		Sites: sites, Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	var callbacks atomic.Int32
	handler := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.LoadAs(ctx, "profile", func(r sdk.LoadReader) (string, error) {
			return "p", nil
		}); err != nil {
			return flowOut{}, err
		}
		if _, err := sdk.TxAs(ctx, "commit", func(w sdk.Writer) (int, error) {
			callbacks.Add(1)
			if ch, ok := fenceParkCh.Load().(chan struct{}); ok && ch != nil {
				<-ch // parked pre-commit until the test releases
			}
			if _, err := w.DB().Exec(ctx.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('fence','k1',1)`); err != nil {
				return 0, err
			}
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: handler}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	def, err := w.host.DefinitionFor("t.fence")
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Register(def); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w.pool, "ten1", "t.fence", "fence:f1", "fp1", "u1", 1)
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.fence", "t.fence"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Create(ctx, "ten1", "t.fence", "fence:f1", []byte(`{"id":"f1"}`)); err != nil {
		t.Fatal(err)
	}
	// Turn A parks inside the Tx callback (pre-commit).
	park := make(chan struct{})
	fenceParkCh.Store(park)
	t.Cleanup(func() { fenceParkCh.Store((chan struct{})(nil)) })
	doneA := make(chan error, 1)
	go func() { doneA <- w.host.DriveFlow(context.Background(), "ten1", "fence:f1") }()
	deadline := time.Now().Add(30 * time.Second)
	for {
		_, stepID := StepKey("ten1", "t.fence", "fence:f1", "profile", nil)
		_, found, _ := readMarker(ctx, w.pool, "ten1", stepID)
		if found && callbacks.Load() == 1 {
			break // profile recorded + commit callback entered (parked)
		}
		select {
		case err := <-doneA:
			t.Fatalf("turn A returned early: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("turn A never parked")
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Let A's TURN lease lapse (100ms; its STEP lease stays live
	// via renewal — B must adopt the turn but hold on the step).
	time.Sleep(300 * time.Millisecond)
	// Turn B (single drive): adopts + installs, then HELD on A's step.
	if err := w.host.DriveFlow(ctx, "ten1", "fence:f1"); err == nil {
		t.Fatal("turn B proceeded past A's live step lease (overlap!)")
	} else {
		var busy *tdurable.BusyError
		if !errors.As(err, &busy) {
			t.Fatalf("turn B err = %T (%v), want BusyError", err, err)
		}
	}
	var fence int64
	_ = w.pool.QueryRow(ctx, `SELECT fence_generation FROM durable_workflows
WHERE tenant_id='ten1' AND id='fence:f1'`).Scan(&fence)
	if fence == 0 {
		t.Fatal("no fence installed (B never adopted)")
	}
	// Release A: commits business+marker, then fails STALE at
	// Checkpoint (fence moved) — loud Busy, never silent success.
	close(park)
	select {
	case err := <-doneA:
		var busy *tdurable.BusyError
		if !errors.As(err, &busy) {
			t.Fatalf("turn A err = %T (%v), want BusyError (stale fence)", err, err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("turn A never returned")
	}
	// B retries → marker-SKIPS (adopts A's write) → Checkpoints →
	// completes. Bounded repoll on real state.
	deadline = time.Now().Add(30 * time.Second)
	for {
		wf, err := w.store.GetWorkflow(ctx, "ten1", "fence:f1")
		if err != nil {
			t.Fatal(err)
		}
		if wf.Status == tdurable.StatusCompleted {
			break
		}
		if err := w.host.DriveFlow(ctx, "ten1", "fence:f1"); err != nil {
			var busy *tdurable.BusyError
			if !errors.As(err, &busy) {
				t.Fatalf("turn B retry: %v", err)
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("never completed (status=%s)", wf.Status)
		}
		time.Sleep(200 * time.Millisecond)
	}
	// Exactly one business row (A's, adopted); B's callback NEVER
	// ran (skip, not re-execution).
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='fence'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d, want exactly 1", n)
	}
	if got := callbacks.Load(); got != 1 {
		t.Fatalf("Tx callback runs = %d, want 1 (B skipped via marker)", got)
	}
}

// dtxLockParent holds LOCK TABLE durable_steps IN EXCLUSIVE MODE:
// ParkWait (signals + workflow rows) and business txs (probe +
// marker tables) proceed; ONLY Checkpoint's steps upsert blocks.
// That parks turns deterministically post-commit / post-consume
// (the OD-2 seam), with zero timing races: the parent takes the
// lock BEFORE releasing the child past its park point (strictly
// ordered), and verifies the block via marker + stale pointer +
// backend wait state (all real state).
type dtxLockParent struct {
	pool *pgxpool.Pool
	tx   pgx.Tx
}

func dtxLock(t *testing.T, pool *pgxpool.Pool) *dtxLockParent {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `LOCK TABLE durable_steps IN EXCLUSIVE MODE`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	return &dtxLockParent{pool: pool, tx: tx}
}

func (l *dtxLockParent) release(ctx context.Context) {
	_ = l.tx.Rollback(ctx) // held, never written: rollback == release
}

// childBlocked reports whether a killflow-child backend is waiting
// on a lock (the Checkpoint upsert) — double-confirmed by the
// caller (two consecutive observations: mid-flight passes through
// too fast to catch twice).
func childBlocked(pool *pgxpool.Pool) bool {
	var n int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity
WHERE application_name = 'killflow-child' AND wait_event_type = 'Lock'`).Scan(&n)
	return n > 0
}

// childIdleInTx reports a killflow-child backend parked mid-tx
// (the stdin-blocked Tx callback holds its business tx open).
func childIdleInTx(pool *pgxpool.Pool) bool {
	var n int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity
WHERE application_name = 'killflow-child' AND state = 'idle in transaction'`).Scan(&n)
	return n > 0
}

// childBackendPid returns one killflow-child backend pid (for
// pg_terminate_backend ambiguity legs).
func childBackendPid(pool *pgxpool.Pool) int {
	var pid int
	_ = pool.QueryRow(context.Background(), `SELECT pid FROM pg_stat_activity
WHERE application_name = 'killflow-child' AND wait_event_type = 'Lock' LIMIT 1`).Scan(&pid)
	return pid
}

func TestDTxBetweenTxKill(t *testing.T) {
	// T1 (windows 2+3): row-lock-parked kill between marker-commit
	// and Checkpoint → resume skips re-execution (marker-first)
	// and Checkpoints with the still-expected pointer. Exactly-one
	// business effect + eventual advance + completion.
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	ctx := context.Background()
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	var out1 strings.Builder
	c1 := p.runChild(r1, &out1, "reserve")
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier 1: child parked pre-commit (pointer 1 + idle-in-tx
	// twice — transient txs never survive the re-check).
	p.waitState("reserve-parked", func() (bool, string) {
		off, _ := p.pointer()
		if off != 1 || !childIdleInTx(p.pool) {
			return false, fmt.Sprintf("off=%d", off)
		}
		time.Sleep(200 * time.Millisecond)
		off2, _ := p.pointer()
		return off2 == 1 && childIdleInTx(p.pool), "recheck"
	})
	// Lock BEFORE unblocking (strictly ordered — no race): the
	// child holds no steps locks (its tx touches probe+markers).
	lock := dtxLock(t, p.pool)
	w1.Close() // EOF → child commits the marker, then blocks at Checkpoint
	// Barrier 2: marker committed + pointer stale + backend blocked
	// (double-confirmed — mid-flight passes through too fast).
	p.waitState("seam-parked", func() (bool, string) {
		var marked int
		_, stepID := StepKey("killflow", "t.killflow", "killflow:run-1", "reserve", nil)
		_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers WHERE step_id = $1`, stepID).Scan(&marked)
		off, _ := p.pointer()
		if marked != 1 || off != 1 || !childBlocked(p.pool) {
			return false, fmt.Sprintf("marked=%d off=%d", marked, off)
		}
		time.Sleep(100 * time.Millisecond)
		return childBlocked(p.pool), "recheck"
	})
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	lock.release(ctx)
	r2, w2, _ := os.Pipe()
	w2.Close()
	var out2 strings.Builder
	c2 := p.runChild(r2, &out2, "reserve")
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	p.assertTerminal(true)
	var n int
	_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='killflow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d, want exactly 1 (marker-skip, no re-execution)", n)
	}
}

func TestDTxTerminateAmbiguity(t *testing.T) {
	// T2 (window 4): pg_terminate_backend mid-Checkpoint (ambiguous
	// outcome — committed or rolled back, the caller cannot know)
	// → fresh-process resume decides by FRESH READ (marker, then
	// pointer on new connections) — never assumes rollback.
	// Converges with exactly one business effect.
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	ctx := context.Background()
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	var out1 strings.Builder
	c1 := p.runChild(r1, &out1, "reserve")
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	p.waitState("reserve-parked", func() (bool, string) {
		off, _ := p.pointer()
		if off != 1 || !childIdleInTx(p.pool) {
			return false, fmt.Sprintf("off=%d", off)
		}
		time.Sleep(200 * time.Millisecond)
		off2, _ := p.pointer()
		return off2 == 1 && childIdleInTx(p.pool), "recheck"
	})
	lock := dtxLock(t, p.pool)
	w1.Close()
	p.waitState("seam-parked", func() (bool, string) {
		var marked int
		_, stepID := StepKey("killflow", "t.killflow", "killflow:run-1", "reserve", nil)
		_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers WHERE step_id = $1`, stepID).Scan(&marked)
		off, _ := p.pointer()
		return marked == 1 && off == 1 && childBlocked(p.pool),
			fmt.Sprintf("marked=%d off=%d", marked, off)
	})
	// Terminate the blocked backend (ambiguous outcome for the caller).
	pid := childBackendPid(p.pool)
	if pid == 0 {
		t.Fatal("no blocked backend found")
	}
	var terminated bool
	_ = p.pool.QueryRow(ctx, `SELECT pg_terminate_backend($1)`, pid).Scan(&terminated)
	if !terminated {
		t.Fatalf("terminate %d refused", pid)
	}
	// Fresh process (fresh pool — the resume reads are on NEW
	// connections by construction) converges.
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	lock.release(ctx)
	r2, w2, _ := os.Pipe()
	w2.Close()
	var out2 strings.Builder
	c2 := p.runChild(r2, &out2, "reserve")
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	p.assertTerminal(true)
	var n int
	_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='killflow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d, want exactly 1", n)
	}
}

func TestDTxWaitRetirementSplit(t *testing.T) {
	// T4 (window 6): crash between signal-consume-commit and the
	// wait-completing Checkpoint → resume recovers via RTD6
	// (LastConsumedSignal + pointer equality) with the SAME
	// payload — no loss, no duplicate wake. The lock parks the
	// Checkpoint AFTER the consume commits (ParkWait touches no
	// steps rows, so it proceeds under the lock).
	p := newKillFlowParent(t)
	ctx := context.Background()
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	var out1 strings.Builder
	c1 := p.runChild(r1, &out1, "")
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier 1: parked at approval (turn idle, nothing consumed yet).
	p.waitState("parked-at-approval", func() (bool, string) {
		off, st := p.pointer()
		return off == 3 && st == "waiting", fmt.Sprintf("off=%d st=%s", off, st)
	})
	// Lock BEFORE delivering (strictly ordered — the consume
	// proceeds (no steps rows), the Checkpoint blocks).
	lock := dtxLock(t, p.pool)
	dstore, err := tdurable.NewPGStore(p.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := dstore.InsertSignal(ctx, "killflow", tdurable.SignalRecord{
		WorkflowID: "killflow:run-1", Channel: "approve", Payload: []byte(`"t4"`)},
	); err != nil {
		t.Fatal(err)
	}
	// Barrier 2: consumed + pointer stale + backend blocked.
	p.waitState("consume-blocked", func() (bool, string) {
		var consumed int
		_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM durable_signals
WHERE tenant_id='killflow' AND workflow_id='killflow:run-1' AND consumed`).Scan(&consumed)
		off, _ := p.pointer()
		if consumed != 1 || off != 3 || !childBlocked(p.pool) {
			return false, fmt.Sprintf("consumed=%d off=%d", consumed, off)
		}
		time.Sleep(100 * time.Millisecond)
		return childBlocked(p.pool), "recheck"
	})
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	w1.Close()
	lock.release(ctx)
	r2, w2, _ := os.Pipe()
	w2.Close()
	var out2 strings.Builder
	c2 := p.runChild(r2, &out2, "")
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	p.assertTerminal(true)
	// The recovered payload is the delivered one (same bytes —
	// RTD6, not a re-wait or a duplicate).
	steps, err := dstore.ListSteps(ctx, "killflow", "killflow:run-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range steps {
		if r.Name == "approval" && string(r.Result) != `"t4"` {
			t.Fatalf("approval result = %s, want the delivered payload", r.Result)
		}
	}
	var consumed int
	_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM durable_signals
WHERE tenant_id='killflow' AND workflow_id='killflow:run-1' AND consumed`).Scan(&consumed)
	if consumed != 1 {
		t.Fatalf("consumed = %d, want exactly 1", consumed)
	}
	var n int
	_ = p.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='killflow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d, want 1", n)
	}
}
