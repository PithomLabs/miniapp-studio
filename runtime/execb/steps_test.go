package execb

// SG-1 step-protocol conformance (ADR-0018): fencing prologue,
// marker truth, renewal discipline, K6 fit. DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
)

func stepWorld(t *testing.T) (*pgxpool.Pool, idempotency.Store) {
	t.Helper()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kpgstore: %v", err)
	}
	t.Cleanup(func() { ks.Close() })
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"miniapp_step_markers", "kernel_idempotency"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	return pool, ks.Idempotency()
}

func TestStepIDFit(t *testing.T) {
	// Adversarial lengths: StepID hex is ALWAYS 64 (fits MaxKeyLen
	// with room for tenant+namespace); K6 validation passes.
	big := strings.Repeat("x", 10000)
	key, stepID := StepKey(big, big, big, big, nil)
	if len(stepID) != 64 {
		t.Fatalf("stepID len = %d", len(stepID))
	}
	_ = key
	short, _ := StepKey("t", "op", "k", "s", nil)
	if err := short.Validate(); err != nil {
		t.Fatalf("key invalid: %v", err)
	}
	if _, step2 := StepKey("t", "op", "k", "s", nil); step2 == "" {
		t.Fatal("empty stepID")
	}
	// Distinct inputs → distinct IDs (spot-check the framing).
	a, _ := StepKey("t", "op", "k1", "s", nil)
	b, _ := StepKey("t", "op", "k2", "s", nil)
	if a.Key == b.Key {
		t.Fatal("key aliasing across logical keys")
	}
}

func TestClaimExecuteCompleteConverge(t *testing.T) {
	pool, k6 := stepWorld(t)
	ctx := context.Background()
	key, stepID := StepKey("ten1", "op.b", "job-1", "load-site", nil)
	// Fresh: execute.
	c1, err := ClaimStep(ctx, k6, pool, key, stepID, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if c1.Outcome != StepExecute || c1.Generation == 0 {
		t.Fatalf("fresh claim = %+v", c1)
	}
	// Live lease held by us: second claimant holds (same process,
	// distinct logical worker — the fencing is real, not notional).
	c2, err := ClaimStep(ctx, k6, pool, key, stepID, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if c2.Outcome != StepHeld {
		t.Fatalf("live-lease claim = %+v (want Held)", c2)
	}
	// Complete then converge: redelivery reads the marker... — no
	// marker yet (we never wrote one): decided + absent marker is
	// IMPOSSIBLE by construction (Complete runs strictly after the
	// marker commit), so the driver path (verbs) always writes the
	// marker first. Here we prove Complete converges instead.
	if err := CompleteStep(ctx, k6, key); err != nil {
		t.Fatal(err)
	}
	if err := CompleteStep(ctx, k6, key); err != nil {
		t.Fatalf("double Complete = %v (want converge)", err)
	}
}

func TestClaimAdoptPastExpiry(t *testing.T) {
	pool, k6 := stepWorld(t)
	ctx := context.Background()
	key, stepID := StepKey("ten1", "op.b", "job-2", "s", nil)
	c1, err := ClaimStep(ctx, k6, pool, key, stepID, 200*time.Millisecond)
	if err != nil || c1.Outcome != StepExecute {
		t.Fatalf("claim = %+v, %v", c1, err)
	}
	// Deterministic barrier: poll the REAL lease until lapsed
	// (bounded 30s) — no blind sleeps.
	deadline := time.Now().Add(30 * time.Second)
	for {
		out, err := k6.Lookup(ctx, key)
		if err != nil {
			t.Fatalf("lookup: %v", err)
		}
		if time.Now().After(out.LeaseUntil) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("lease never lapsed")
		}
		time.Sleep(20 * time.Millisecond)
	}
	c2, err := ClaimStep(ctx, k6, pool, key, stepID, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if c2.Outcome != StepExecute {
		t.Fatalf("adopted claim = %+v (want Execute)", c2)
	}
	if c2.Generation == c1.Generation {
		t.Fatal("adoption did not bump generation")
	}
}

func TestRenewalHoldsAndLossCancels(t *testing.T) {
	pool, k6 := stepWorld(t)
	ctx := context.Background()
	key, stepID := StepKey("ten1", "op.b", "job-3", "s", nil)
	c, err := ClaimStep(ctx, k6, pool, key, stepID, 300*time.Millisecond)
	if err != nil || c.Outcome != StepExecute {
		t.Fatalf("claim = %+v, %v", c, err)
	}
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop, lost := renewWhile(ctx, k6, key, c.Generation, 300*time.Millisecond, workCtx, cancel)
	// Stay held across 3+ lease periods (renewal working).
	time.Sleep(1100 * time.Millisecond)
	select {
	case err := <-lost:
		stop()
		t.Fatalf("renewal lost while healthy: %v", err)
	default:
	}
	out, err := k6.Lookup(ctx, key)
	if err != nil || out.Generation != c.Generation {
		stop()
		t.Fatalf("generation moved under renewal: %+v %v", out, err)
	}
	if time.Now().After(out.LeaseUntil) {
		stop()
		t.Fatal("lease lapsed under renewal")
	}
	stop()
	if err := <-lost; err != nil {
		t.Fatalf("clean stop reported %v", err)
	}
	// Wait out the stopped renewal's lease (deterministic barrier
	// on real lease state) before reclaiming for the loss leg.
	lapseDeadline := time.Now().Add(30 * time.Second)
	for {
		out, err := k6.Lookup(ctx, key)
		if err != nil {
			t.Fatalf("lookup: %v", err)
		}
		if time.Now().After(out.LeaseUntil) {
			break
		}
		if time.Now().After(lapseDeadline) {
			t.Fatal("stopped lease never lapsed")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Forced loss: decide the key out from under the renewer (another
	// handle) → renewal observes it, cancels workCtx, reports.
	c2, err := ClaimStep(ctx, k6, pool, key, stepID, 300*time.Millisecond)
	if err != nil || c2.Outcome != StepExecute {
		t.Fatalf("reclaim = %+v, %v", c2, err)
	}
	workCtx2, cancel2 := context.WithCancel(ctx)
	defer cancel2()
	stop2, lost2 := renewWhile(ctx, k6, key, c2.Generation, 300*time.Millisecond, workCtx2, cancel2)
	defer stop2()
	if err := k6.Complete(ctx, key, []byte("{}")); err != nil {
		t.Fatalf("force-decide: %v", err)
	}
	select {
	case err := <-lost2:
		if err == nil {
			t.Fatal("loss unreported")
		}
		if !errors.Is(err, idempotency.ErrAlreadyDecided) {
			t.Fatalf("loss err = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("renewal never observed the loss")
	}
	select {
	case <-workCtx2.Done():
	default:
		t.Fatal("workCtx not canceled on fence loss")
	}
}

// TestRecordMarkerConverges (M-02): a concurrent winner's
// 23505 converges on the recorded bytes (first-wins, no
// error); genuine failures propagate (fail closed).
func TestRecordMarkerConverges(t *testing.T) {
	pool, _ := stepWorld(t)
	ctx := context.Background()
	key, stepID := StepKey("ten1", "op.b", "job-1", "m02-site", nil)
	_ = key
	tx1, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, mine, err := recordMarker(ctx, pool, tx1, stepID, "ten1", "op.b",
		[]byte(`"winner"`), markerSchema, ""); err != nil || !mine {
		t.Fatalf("first record: mine=%v err=%v", mine, err)
	}
	if err := tx1.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx2.Rollback(ctx) }()
	rec, mine, err := recordMarker(ctx, pool, tx2, stepID, "ten1", "op.b",
		[]byte(`"loser"`), markerSchema, "")
	if err != nil || mine {
		t.Fatalf("second record: mine=%v err=%v (want converge)", mine, err)
	}
	if string(rec) != `"winner"` {
		t.Fatalf("converged = %s (want winner bytes)", rec)
	}
	// Genuine failure (dead tx) propagates, never converges.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx3.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := recordMarker(ctx, pool, tx3, stepID, "ten1", "op.b",
		[]byte(`"x"`), markerSchema, ""); err == nil {
		t.Fatal("dead-tx record SUCCEEDED (must fail closed)")
	}
}

// TestClaimStepRereadHeals (M-02): K6-decided at first read
// with a marker committed between re-reads converges
// (self-heal, no alarm); decided-with-truly-no-marker still
// alarms loudly (genuine impossibility).
func TestClaimStepRereadHeals(t *testing.T) {
	pool, k6 := stepWorld(t)
	ctx := context.Background()
	key, stepID := StepKey("ten1", "op.b", "job-1", "m02-claim", nil)
	c1, err := ClaimStep(ctx, k6, pool, key, stepID, 5*time.Second)
	if err != nil || c1.Outcome != StepExecute {
		t.Fatalf("fresh = %+v err=%v", c1, err)
	}
	// Decide WITHOUT a marker (simulates the winner's K6
	// Complete landing before its marker is visible to us).
	if err := CompleteStep(ctx, k6, key); err != nil {
		t.Fatalf("complete: %v", err)
	}
	// The winner's marker commits "between" our reads.
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_step_markers
(step_id, tenant, operation, result, schema_id) VALUES ($1, 'ten1', 'op.b', '"done"', $2)`,
		stepID, markerSchema); err != nil {
		t.Fatal(err)
	}
	c2, err := ClaimStep(ctx, k6, pool, key, stepID, 5*time.Second)
	if err != nil {
		t.Fatalf("reread claim err = %v (must self-heal)", err)
	}
	if c2.Outcome != StepRecorded || string(c2.Recorded) != `"done"` {
		t.Fatalf("reread claim = %+v (want Recorded)", c2)
	}
	// Genuine alarm: decided, marker truly absent.
	key3, stepID3 := StepKey("ten1", "op.b", "job-1", "m02-alarm", nil)
	c3, err := ClaimStep(ctx, k6, pool, key3, stepID3, 5*time.Second)
	if err != nil || c3.Outcome != StepExecute {
		t.Fatalf("fresh3 = %+v err=%v", c3, err)
	}
	if err := CompleteStep(ctx, k6, key3); err != nil {
		t.Fatalf("complete3: %v", err)
	}
	if _, err := ClaimStep(ctx, k6, pool, key3, stepID3, 5*time.Second); err == nil {
		t.Fatal("decided-without-marker SILENT (must alarm)")
	} else if !strings.Contains(err.Error(), "without a marker") {
		t.Fatalf("alarm = %v", err)
	}
}
