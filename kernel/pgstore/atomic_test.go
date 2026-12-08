package pgstore

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

// hookDecision builds a bundle input (same-package twin of the
// conformance builder — the seam tests live here).
func hookDecision(op minirun.Key, attempt int, outcome, evidence string, gen int64) minirun.AtomicDecision {
	return minirun.AtomicDecision{
		Op: op, Attempt: attempt, Outcome: outcome, Evidence: evidence,
		FenceGeneration: gen, Actor: "op",
		AuditDetails: map[string]string{"op": op.Key, "outcome": outcome, "http_calls": "0"},
		Audit: minirun.AuditRef{
			Object:      idempotency.ProviderKey(op.Tenant, op.Namespace, op.Key),
			Correlation: idempotency.Join(op.Tenant, op.Namespace, op.Key, "attempt-1"),
			Provenance:  "kernel/minirun",
		},
	}
}

func hookStage(t *testing.T, ctx context.Context, st *Store, op minirun.Key, lease time.Duration) int64 {
	t.Helper()
	kk := idempotency.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}
	jk := journal.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}
	held, out, err := st.Idempotency().Claim(ctx, kk, lease)
	if err != nil || !held {
		t.Fatalf("claim: %v %v", held, err)
	}
	if _, err := st.Journal().Open(ctx, jk); err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := st.Journal().BeginAttempt(ctx, jk); err != nil {
		t.Fatalf("begin: %v", err)
	}
	return out.Generation
}

func hookReceiptCount(t *testing.T, ctx context.Context, st *Store, op minirun.Key) int {
	t.Helper()
	var n int
	if err := st.pool.QueryRow(ctx,
		`SELECT count(*) FROM kernel_receipts WHERE tenant = $1 AND namespace = $2 AND op = $3`,
		op.Tenant, op.Namespace, op.Key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func hookDecidedCount(t *testing.T, ctx context.Context, st *Store, opKey string) int {
	t.Helper()
	var n int
	if err := st.pool.QueryRow(ctx,
		`SELECT count(*) FROM kernel_audit_events WHERE action = 'effect.decided' AND details->>'op' = $1`,
		opKey).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestPauseBetweenVerifyAndDecide is order A (old-commits-first):
// the old worker pauses INSIDE the bundle tx holding the K6 lock,
// its lease lapses mid-pause, the adopter blocks on the lock, the
// old worker commits, and the adopter unblocks, adopts, then stands
// down on the recorded decision (ErrBadTransition at bundle level,
// the old outcome at composition level). Single decision asserted;
// the adopter's chain writes nothing.
func TestPauseBetweenVerifyAndDecide(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	ns := "hook-pause"

	// Bundle level: adopter blocks, then stands down.
	op := minirun.Key{Tenant: "t", Namespace: ns, Key: "pb-1"}
	gen := hookStage(t, ctx, st, op, 75*time.Millisecond)
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	beforeDecide = func() error {
		// One-shot signal (the adopter's later decide passes
		// through the closed release without blocking).
		once.Do(func() { close(entered) })
		<-release
		return nil
	}
	defer func() { beforeDecide = nil }()
	oldErr := make(chan error, 1)
	go func() {
		oldErr <- st.DecideAtomic(ctx, hookDecision(op, 1, journal.StateConfirmed, "old", gen))
	}()
	<-entered // old worker holds the K6 lock inside its tx
	time.Sleep(150 * time.Millisecond)
	adoptedCh := make(chan idempotency.Outcome, 1)
	adoptErr := make(chan error, 1)
	go func() {
		out, err := st.Idempotency().Adopt(ctx,
			idempotency.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}, time.Minute)
		if err != nil {
			adoptErr <- err
			return
		}
		adoptedCh <- out
	}()
	time.Sleep(50 * time.Millisecond)
	select {
	case err := <-adoptErr:
		t.Fatalf("adopter returned while old holds lock: %v", err)
	case <-adoptedCh:
		t.Fatal("adopter returned while old holds lock")
	default:
		// blocked on the K6 row lock (or not yet scheduled —
		// either way it cannot have committed first)
	}
	close(release)
	if err := <-oldErr; err != nil {
		t.Fatalf("old decide: %v", err)
	}
	var adopted idempotency.Outcome
	select {
	case err := <-adoptErr:
		t.Fatalf("adopter adopt: %v", err)
	case adopted = <-adoptedCh:
	case <-time.After(10 * time.Second):
		t.Fatal("adopter stuck after old committed")
	}
	var badTx *journal.ErrBadTransition
	if err := st.DecideAtomic(ctx, hookDecision(op, 1, journal.StateFailed, "adopter", adopted.Generation)); !errors.As(err, &badTx) {
		t.Fatalf("adopter decide err=%v (%T)", err, err)
	}
	if n := hookReceiptCount(t, ctx, st, op); n != 1 {
		t.Fatalf("receipts=%d, want 1", n)
	}
	if n := hookDecidedCount(t, ctx, st, op.Key); n != 1 {
		t.Fatalf("decided audits=%d, want 1", n)
	}
	rs, err := st.Receipts().List(ctx, op.Tenant, op.Namespace, op.Key)
	if err != nil || rs[0].Evidence["evidence"] != "old" {
		t.Fatalf("receipt=%+v err=%v (old wins)", rs, err)
	}

	// Composition level: AdoptAndDecide observes the recorded
	// decision and returns the old outcome (no re-fire).
	beforeDecide = nil
	op2 := minirun.Key{Tenant: "t", Namespace: ns, Key: "pb-2"}
	gen2 := hookStage(t, ctx, st, op2, 75*time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	if err := st.DecideAtomic(ctx, hookDecision(op2, 1, journal.StateConfirmed, "old", gen2)); err != nil {
		t.Fatalf("old decide: %v", err)
	}
	s := pgRunnerStores(st)
	ran := false
	err = minirun.AdoptAndDecide(ctx, s,
		minirun.EffectSpec{Op: op2, Actor: "op", Lease: time.Minute,
			Perm: authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"}},
		s.Authz, 1,
		func(minirun.AttemptCtx) (string, string, error) {
			ran = true
			return journal.StateFailed, "adopter", nil
		})
	if err != nil {
		t.Fatalf("AdoptAndDecide: %v (want old outcome nil)", err)
	}
	if !ran {
		t.Fatal("outcome func never ran")
	}
	if n := hookReceiptCount(t, ctx, st, op2); n != 1 {
		t.Fatalf("receipts=%d, want 1", n)
	}
}

// TestBundleHookErrorRollsBack injects a failure between K6
// verification and the K5 decision: the tx rolls back to zero
// writes (K5 unmoved, no receipt, no audit) and a clean redrive
// commits (defined recovery).
func TestBundleHookErrorRollsBack(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	ns := "hook-crash"
	op := minirun.Key{Tenant: "t", Namespace: ns, Key: "hc-1"}
	gen := hookStage(t, ctx, st, op, time.Minute)
	boom := errors.New("boom (injected between verify and decide)")
	beforeDecide = func() error { return boom }
	err := st.DecideAtomic(ctx, hookDecision(op, 1, journal.StateConfirmed, "x", gen))
	if !errors.Is(err, boom) {
		t.Fatalf("err=%v, want boom", err)
	}
	beforeDecide = nil
	eff, err := st.Journal().Lookup(ctx, journal.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key})
	if err != nil || eff.State != journal.StateAttempting {
		t.Fatalf("state=%+v err=%v (want ATTEMPTING)", eff, err)
	}
	if n := hookReceiptCount(t, ctx, st, op); n != 0 {
		t.Fatalf("receipts=%d, want 0", n)
	}
	if n := hookDecidedCount(t, ctx, st, op.Key); n != 0 {
		t.Fatalf("decided audits=%d, want 0", n)
	}
	if err := st.DecideAtomic(ctx, hookDecision(op, 1, journal.StateConfirmed, "clean", gen)); err != nil {
		t.Fatalf("clean redrive: %v", err)
	}
	eff, _ = st.Journal().Lookup(ctx, journal.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key})
	if eff.State != journal.StateConfirmed {
		t.Fatalf("state=%s, want CONFIRMED", eff.State)
	}
}
