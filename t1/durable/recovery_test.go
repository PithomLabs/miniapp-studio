package durable

// Recovery, fencing, and reconciliation proofs (RTD3). Deterministic
// fault injection, hermetic: process death is simulated by dropping
// the Runtime (the store is the durability — process state must not
// matter); lease expiry rides the shared fake clock.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// crashRig is a Runtime rebuilt over SURVIVING stores (kill -9
// simulation): same workflow store, same claims, same sinks, fresh
// process state. now/advance drive the one shared fake clock. effects
// is the worker's K6 store for side-effect keys (shared clock too).
type crashRig struct {
	store   *MemoryStore
	claims  *idempotency.Memory
	effects *idempotency.Memory
	aud     *audit.Memory
	rec     *receipts.Memory
	now     time.Time
	clock   func() time.Time
	advance func(time.Duration)
}

func newCrashRig() *crashRig {
	c := &crashRig{
		aud: &audit.Memory{},
		rec: receipts.NewMemory(),
		now: time.Now(),
	}
	c.clock = func() time.Time { return c.now }
	c.advance = func(d time.Duration) { c.now = c.now.Add(d) }
	c.claims = idempotency.NewMemoryWithClock(c.clock)
	c.effects = idempotency.NewMemoryWithClock(c.clock)
	c.store = NewMemoryStoreWithClock(c.clock)
	return c
}

func (c *crashRig) boot(t *testing.T) *Runtime {
	t.Helper()
	rt, err := NewRuntime(Config{
		Store: c.store, Claims: c.claims, Audit: c.aud,
		Receipts: c.rec, ClaimTTL: time.Minute, Clock: c.clock,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

func TestRecovery_RestartCompletesWithoutReplay(t *testing.T) {
	ctx := context.Background()
	c := newCrashRig()
	var s1runs, s2runs int
	failS2Once := true
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5,
			Step{Name: "s1", Run: func(StepCtx) (StepOut, error) {
				s1runs++
				return StepOut{Result: []byte("r1")}, nil
			}},
			Step{Name: "s2", Run: func(StepCtx) (StepOut, error) {
				s2runs++
				if failS2Once {
					failS2Once = false
					return StepOut{}, errors.New("die now")
				}
				return StepOut{Result: []byte("r2")}, nil
			}})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rt1 := c.boot(t)
	_ = rt1.Register(mkdef())
	_ = rt1.Create(ctx, "t", "k", "w1", []byte(`{}`))
	if err := rt1.Resume(ctx, "t", "w1"); err == nil {
		t.Fatal("first boot must surface the step error")
	}
	// kill -9: rt1 (process state) is dropped; stores survive (they are
	// the durability). Fresh boot re-registers the same definition.
	rt1 = nil
	c.advance(2 * time.Minute) // failed attempt's lease expires
	rt2 := c.boot(t)
	_ = rt2.Register(mkdef())
	if err := rt2.Resume(ctx, "t", "w1"); err != nil {
		t.Fatalf("post-restart resume: %v", err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "w1")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete after restart: %+v", w)
	}
	if s1runs != 1 || s2runs != 2 {
		t.Errorf("s1 once total, s2 twice total: %d/%d", s1runs, s2runs)
	}
}

func TestRecovery_RestartWhileWaiting(t *testing.T) {
	ctx := context.Background()
	c := newCrashRig()
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5, Step{Name: "wait",
			Run: func(StepCtx) (StepOut, error) {
				return StepOut{Park: &Park{SignalChannel: "go"}}, nil
			}})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rt1 := c.boot(t)
	_ = rt1.Register(mkdef())
	_ = rt1.Create(ctx, "t", "k", "w2", []byte(`{}`))
	if err := rt1.Resume(ctx, "t", "w2"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	rt1 = nil // kill -9 while parked
	c.advance(2 * time.Minute)
	rt2 := c.boot(t)
	_ = rt2.Register(mkdef())
	if err := rt2.Signal(ctx, "t", "w2", "go", []byte("p")); err != nil {
		t.Fatalf("signal post-restart: %v", err)
	}
	c.advance(2 * time.Minute)
	if err := rt2.Resume(ctx, "t", "w2"); err != nil {
		t.Fatalf("wake turn post-restart: %v", err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "w2")
	if w.Status != StatusCompleted {
		t.Errorf("must complete after restart+signal: %+v", w)
	}
}

func TestFencing_ConcurrentResumeRunsOnce(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	var mu sync.Mutex
	runs := 0
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		mu.Lock()
		runs++
		mu.Unlock()
		time.Sleep(50 * time.Millisecond) // widen the race window
		return StepOut{Result: []byte("r")}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w3", []byte(`{}`))
	const racers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	var busyCount atomic.Int64
	var okCount atomic.Int64
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := rig.rt.Resume(ctx, "t", "w3")
			var busy *BusyError
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.As(err, &busy):
				busyCount.Add(1)
			default:
				t.Errorf("racer error must be nil or Busy, got %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if runs != 1 {
		t.Errorf("step must run exactly once across %d racers, ran %d", racers, runs)
	}
	// Winner completes (nil); losers see the live lease (Busy). Once the
	// winner commits, late racers short-circuit nil on the terminal row —
	// so ok>=1, busy>=1, ok+busy==racers, runs==1 is the exact shape.
	if okCount.Load()+busyCount.Load() != racers {
		t.Errorf("ok+busy must cover all racers: %d+%d", okCount.Load(), busyCount.Load())
	}
	if busyCount.Load() < 1 {
		t.Errorf("at least one racer must lose the lease (else no contention proved)")
	}
}

func TestSweep_GraceBackstopHealsLostEnqueue(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w4", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w4"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	// Lost wakeup: signal lands but the resume enqueue never fires
	// (process died between the two). Inserted store-direct, no runtime.
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "w4", Channel: "go", Payload: []byte("p")})
	rig.advance(2 * time.Minute) // claim lease expires; signal is fresh
	due, err := rig.rt.DueWakeups(ctx, rig.clock(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 0 {
		t.Fatalf("fresh signal must not trip the grace backstop yet: %+v", due)
	}
	rig.advance(SignalGracePeriod + time.Minute) // now stale
	due, err = rig.rt.DueWakeups(ctx, rig.clock(), 10)
	if err != nil || len(due) != 1 || due[0].ID != "w4" {
		t.Fatalf("stale-signal backstop must surface w4: %+v %v", due, err)
	}
	if err := rig.rt.Resume(ctx, "t", "w4"); err != nil {
		t.Fatalf("backstop resume: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w4")
	if w.Status != StatusCompleted {
		t.Errorf("backstop must complete the workflow: %+v", w)
	}
}

func TestCancel_CheckpointRefusalStandsDown(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	var rt *Runtime
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		// Cancel lands after the step runs but before its checkpoint
		// commits: the checkpoint must refuse, never record.
		if err := rt.Cancel(ctx, "t", "w5", "op"); err != nil {
			return StepOut{}, err
		}
		return StepOut{Result: []byte("r")}, nil
	}})
	rt = rig.rt
	_ = rt.Register(d)
	_ = rt.Create(ctx, "t", "k", "w5", []byte(`{}`))
	if err := rt.Resume(ctx, "t", "w5"); err != nil {
		t.Fatalf("cancel-mid-step must stand down silently: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w5")
	if w.Status != StatusCanceled {
		t.Errorf("must stay canceled: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "w5")
	if len(steps) != 0 {
		t.Errorf("refused checkpoint must record nothing: %+v", steps)
	}
}

func TestReceipts_RecordedPerStep(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	_ = rig.rt.Register(twoStepDef(t))
	_ = rig.rt.Create(ctx, "t", "k", "w6", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w6"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	for _, step := range []string{"s1", "s2"} {
		got, err := rig.rec.List(ctx, "t", "durable/w6", "k/"+step)
		if err != nil {
			t.Fatalf("list %s: %v", step, err)
		}
		if len(got) != 1 {
			t.Fatalf("one receipt per step, got %+v", got)
		}
		r := got[0]
		if r.Outcome != "step-completed" || r.Actor != "durable-runtime" {
			t.Errorf("receipt shape: %+v", r)
		}
		if r.Evidence["workflow"] != "w6" || r.Evidence["step"] != step {
			t.Errorf("receipt evidence: %+v", r)
		}
		want := digest("receipt", "t", "durable/w6", "k/"+step, "step-completed")
		if r.Digest != want {
			t.Errorf("receipt digest must be deterministic: %q vs %q", r.Digest, want)
		}
	}
}

// failReceipts is a receipts.Store whose Append fails while broken is
// true (fault injection for the evidence plane); List delegates.
type failReceipts struct {
	inner  *receipts.Memory
	broken bool
}

func (f *failReceipts) Append(ctx context.Context, k receipts.Key, r receipts.Receipt) error {
	if f.broken {
		return errors.New("receipts unavailable")
	}
	return f.inner.Append(ctx, k, r)
}

func (f *failReceipts) List(ctx context.Context, tenant, namespace, op string) ([]receipts.Receipt, error) {
	return f.inner.List(ctx, tenant, namespace, op)
}

// blindReceipts delegates Append (real write-once detection) but reports
// an empty List: forces reconcile down the append path so a pre-seeded
// receipt surfaces the REAL ErrDuplicateReceipt (a raced healer won).
type blindReceipts struct {
	inner *receipts.Memory
}

func (b *blindReceipts) Append(ctx context.Context, k receipts.Key, r receipts.Receipt) error {
	return b.inner.Append(ctx, k, r)
}

func (b *blindReceipts) List(ctx context.Context, tenant, namespace, op string) ([]receipts.Receipt, error) {
	return nil, nil
}

// failAudit is an audit.Sink that always fails.
type failAudit struct{}

func (failAudit) Append(ctx context.Context, e audit.Event) error {
	return errors.New("audit unavailable")
}

func rigWith(t *testing.T, aud audit.Sink, rec receipts.Store) *rig {
	t.Helper()
	now := time.Now()
	clock := func() time.Time { return now }
	claims := idempotency.NewMemoryWithClock(clock)
	store := NewMemoryStoreWithClock(clock)
	rt, err := NewRuntime(Config{
		Store: store, Claims: claims, Audit: aud, Receipts: rec,
		ClaimTTL: time.Minute, Clock: clock,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &rig{rt: rt, store: store, claims: claims, clock: clock,
		advance: func(d time.Duration) { now = now.Add(d) }}
}

func TestEvidence_ReceiptFailureFailsTurn(t *testing.T) {
	ctx := context.Background()
	rec := &failReceipts{inner: receipts.NewMemory(), broken: true}
	rig := rigWith(t, &audit.Memory{}, rec)
	_ = rig.rt.Register(twoStepDef(t))
	_ = rig.rt.Create(ctx, "t", "k", "w7", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w7"); err == nil {
		t.Fatal("receipt outage must fail the turn (fail closed, R25)")
	}
	// The step checkpointed (durable state) but its receipt is missing.
	steps, _ := rig.store.ListSteps(ctx, "t", "w7")
	if len(steps) != 1 || steps[0].Name != "s1" {
		t.Fatalf("checkpoint must precede the receipt: %+v", steps)
	}
	if got, _ := rec.inner.List(ctx, "t", "durable/w7", "k/s1"); len(got) != 0 {
		t.Fatalf("no receipt must exist yet: %+v", got)
	}
	// Heal the plane: next turn reconciles the gap, then finishes.
	rec.broken = false
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "w7"); err != nil {
		t.Fatalf("healed turn: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w7")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete after heal: %+v", w)
	}
	got, _ := rec.inner.List(ctx, "t", "durable/w7", "k/s1")
	if len(got) != 1 {
		t.Fatalf("reconcile must backfill s1's receipt: %+v", got)
	}
	if !got[0].At.Equal(steps[0].UpdatedAt) {
		t.Errorf("backfilled receipt must carry the step's completion time: %+v vs %+v", got[0], steps[0])
	}
}

func TestEvidence_AuditBestEffort(t *testing.T) {
	// R25 pin: K4 audit is narrative, not safety evidence — an audit
	// outage must NOT halt execution (step gaps cross-detectable via
	// K8; lifecycle-only events are narrative-only by design).
	ctx := context.Background()
	rig := rigWith(t, failAudit{}, receipts.NewMemory())
	_ = rig.rt.Register(twoStepDef(t))
	if err := rig.rt.Create(ctx, "t", "k", "w8", []byte(`{}`)); err != nil {
		t.Fatalf("create must survive audit outage: %v", err)
	}
	if err := rig.rt.Resume(ctx, "t", "w8"); err != nil {
		t.Fatalf("resume must survive audit outage: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w8")
	if w.Status != StatusCompleted {
		t.Errorf("must complete despite audit outage: %+v", w)
	}
	// Cancel under outage: succeeds (authoritative status flip), with
	// its actor/reason attribution narrative-only by design (see
	// auditEvent: nothing consumes it; an outage drops it silently).
	_ = rig.rt.Create(ctx, "t", "k", "w8c", []byte(`{}`))
	if err := rig.rt.Cancel(ctx, "t", "w8c", "op"); err != nil {
		t.Fatalf("cancel must survive audit outage: %v", err)
	}
	w, _ = rig.store.GetWorkflow(ctx, "t", "w8c")
	if w.Status != StatusCanceled {
		t.Errorf("must cancel despite audit outage: %+v", w)
	}
}

func TestReconcile_BackfillsGap(t *testing.T) {
	// Crash between Checkpoint commit and receipt append, crafted
	// store-direct: the next turn must backfill before doing new work.
	ctx := context.Background()
	rig := testRig(t)
	_ = rig.rt.Register(twoStepDef(t))
	_ = rig.rt.Create(ctx, "t", "k", "w9", []byte(`{}`))
	before := rig.clock()
	err := rig.store.Checkpoint(ctx, "t", "w9", 0, 1, 0, StatusRunning, StepRecord{
		WorkflowID: "w9", Name: "s1", Status: "completed",
		Result: []byte("r1"), Attempts: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.rt.Resume(ctx, "t", "w9"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w9")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete: %+v", w)
	}
	got, _ := rig.rec.List(ctx, "t", "durable/w9", "k/s1")
	if len(got) != 1 {
		t.Fatalf("gap must be backfilled: %+v", got)
	}
	if got[0].At.Before(before) || got[0].At.After(rig.clock()) {
		t.Errorf("backfill time must be the step's completion, got %v", got[0].At)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "w9")
	if !got[0].At.Equal(steps[0].UpdatedAt) {
		t.Errorf("backfill At must equal step UpdatedAt: %+v vs %+v", got[0], steps[0])
	}
}

func TestReconcile_ToleratesDuplicate(t *testing.T) {
	// A racing healer fills the gap between our List and Append:
	// ErrDuplicateReceipt reads as healed, never as failure.
	ctx := context.Background()
	inner := receipts.NewMemory()
	// Pre-seed the receipt a racing healer would have written (exact
	// runtime key shape); the blind List hides it from reconcile.
	seed := receipts.Key{Tenant: "t", Namespace: "durable/w10", Op: "k/s1", Attempt: 1}
	if err := inner.Append(ctx, seed, receipts.Receipt{
		Outcome: "step-completed", At: time.Now().UTC(), Actor: "durable-runtime",
		Evidence: map[string]string{"workflow": "w10", "step": "s1"},
		Digest:   digest("receipt", "t", "durable/w10", "k/s1", "step-completed"),
	}); err != nil {
		t.Fatal(err)
	}
	rig := rigWith(t, &audit.Memory{}, &blindReceipts{inner: inner})
	_ = rig.rt.Register(twoStepDef(t))
	_ = rig.rt.Create(ctx, "t", "k", "w10", []byte(`{}`))
	// Craft the gap store-direct (Checkpoint without runtime receipt).
	if err := rig.store.Checkpoint(ctx, "t", "w10", 0, 1, 0, StatusRunning, StepRecord{
		WorkflowID: "w10", Name: "s1", Status: "completed",
		Result: []byte("r1"), Attempts: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := rig.rt.Resume(ctx, "t", "w10"); err != nil {
		t.Fatalf("duplicate-tolerant reconcile must not fail: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w10")
	if w.Status != StatusCompleted {
		t.Errorf("must complete: %+v", w)
	}
	got, _ := inner.List(ctx, "t", "durable/w10", "k/s1")
	if len(got) != 1 {
		t.Errorf("write-once must hold (no dup row): %+v", got)
	}
}

// stubProvider is a fake external system with an idempotent apply and
// a query oracle: the UNKNOWN reconciliation pattern queries instead
// of blindly re-firing.
type stubProvider struct {
	mu      sync.Mutex
	applied map[idempotency.Key]bool
	fires   int
}

func (p *stubProvider) Fire(k idempotency.Key) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.applied == nil {
		p.applied = map[idempotency.Key]bool{}
	}
	p.applied[k] = true
	p.fires++
}

func (p *stubProvider) Applied(k idempotency.Key) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.applied[k]
}

func (p *stubProvider) Fires() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fires
}

// effectStep returns a step implementing the UNKNOWN reconciliation
// pattern: claim the EffectKey; completed→skip; live lease→retry
// later; expired-uncompleted (UNKNOWN)→query the provider: applied→
// record + skip, absent→adopt + fire. crash controls fault injection:
// "after-fire" dies between Fire and Complete; "before-fire" dies
// between Claim and Fire; "" runs clean.
func effectStep(c *crashRig, p *stubProvider, crash *string) Step {
	return Step{Name: "charge", Run: func(s StepCtx) (StepOut, error) {
		ctx := s.Ctx
		key := s.EffectKey()
		held, out, err := c.effects.Claim(ctx, key, time.Hour)
		if err != nil {
			return StepOut{}, err
		}
		if !held {
			if out.Completed {
				return StepOut{Result: []byte("already")}, nil
			}
			if out.LeaseUntil.After(c.clock()) {
				return StepOut{}, errors.New("effect in flight")
			}
			// UNKNOWN: claimed, never completed, lease expired.
			if p.Applied(key) {
				if err := c.effects.Complete(ctx, key, []byte("reconciled")); err != nil {
					return StepOut{}, err
				}
				return StepOut{Result: []byte("reconciled")}, nil
			}
			if _, err := c.effects.Adopt(ctx, key, time.Hour); err != nil {
				return StepOut{}, err
			}
		} else if *crash == "before-fire" {
			*crash = ""
			return StepOut{}, errors.New("died before fire")
		}
		p.Fire(key)
		if *crash == "after-fire" {
			*crash = ""
			return StepOut{}, errors.New("died after fire")
		}
		if err := c.effects.Complete(ctx, key, []byte("fired")); err != nil {
			return StepOut{}, err
		}
		return StepOut{Result: []byte("fired")}, nil
	}}
}

func TestEffects_UnknownAfterFireSkipsRefire(t *testing.T) {
	ctx := context.Background()
	c := newCrashRig()
	p := &stubProvider{}
	crash := "after-fire"
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5, effectStep(c, p, &crash))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rt1 := c.boot(t)
	_ = rt1.Register(mkdef())
	_ = rt1.Create(ctx, "t", "k", "w11", []byte(`{}`))
	if err := rt1.Resume(ctx, "t", "w11"); err == nil {
		t.Fatal("first boot must surface the crash")
	}
	if p.Fires() != 1 {
		t.Fatalf("effect must fire once before the crash, fired %d", p.Fires())
	}
	rt1 = nil
	c.advance(61 * time.Minute) // past attempt lease AND effect lease
	rt2 := c.boot(t)
	_ = rt2.Register(mkdef())
	if err := rt2.Resume(ctx, "t", "w11"); err != nil {
		t.Fatalf("post-crash resume: %v", err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "w11")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete: %+v", w)
	}
	if p.Fires() != 1 {
		t.Errorf("UNKNOWN must reconcile via query, not re-fire: %d fires", p.Fires())
	}
	out, err := c.effects.Lookup(ctx, StepCtx{Tenant: "t", WorkflowID: "w11", Kind: "k", Step: "charge"}.EffectKey())
	if err != nil || !out.Completed {
		t.Errorf("effect claim must end completed: %+v %v", out, err)
	}
	steps, _ := c.store.ListSteps(ctx, "t", "w11")
	if len(steps) != 1 || string(steps[0].Result) != "reconciled" {
		t.Errorf("step result must record the reconciliation: %+v", steps)
	}
}

func TestEffects_UnknownBeforeFireAdoptsAndFires(t *testing.T) {
	ctx := context.Background()
	c := newCrashRig()
	p := &stubProvider{}
	crash := "before-fire"
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5, effectStep(c, p, &crash))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rt1 := c.boot(t)
	_ = rt1.Register(mkdef())
	_ = rt1.Create(ctx, "t", "k", "w12", []byte(`{}`))
	if err := rt1.Resume(ctx, "t", "w12"); err == nil {
		t.Fatal("first boot must surface the crash")
	}
	if p.Fires() != 0 {
		t.Fatalf("nothing must fire before the crash, fired %d", p.Fires())
	}
	rt1 = nil
	c.advance(61 * time.Minute)
	rt2 := c.boot(t)
	_ = rt2.Register(mkdef())
	if err := rt2.Resume(ctx, "t", "w12"); err != nil {
		t.Fatalf("post-crash resume: %v", err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "w12")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete: %+v", w)
	}
	if p.Fires() != 1 {
		t.Errorf("adopted UNKNOWN must fire exactly once: %d fires", p.Fires())
	}
	steps, _ := c.store.ListSteps(ctx, "t", "w12")
	if len(steps) != 1 || string(steps[0].Result) != "fired" {
		t.Errorf("step result: %+v", steps)
	}
}

func TestSignal_CrashBetweenConsumeAndCheckpoint(t *testing.T) {
	// RTD6: crash between ParkWait's consume-commit and the step's
	// Checkpoint-commit must NOT lose the signal. Crafted store-direct
	// (consume with no checkpoint = the crashed turn); the retry must
	// redeliver by pointer equality and complete with the payload.
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wdef", []byte(`{}`))
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "wdef", Channel: "go", Payload: []byte("p")})
	// Turn 1 (crashed): consume commits, checkpoint never does.
	if _, arrived, err := rig.store.ParkWait(ctx, "t", "wdef", 0, "go", nil); err != nil || !arrived {
		t.Fatalf("craft consume: %v %v", arrived, err)
	}
	// Turn 2 (retry): must redeliver, not park forever.
	if err := rig.rt.Resume(ctx, "t", "wdef"); err != nil {
		t.Fatalf("retry resume: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "wdef")
	if w.Status != StatusCompleted {
		t.Fatalf("retry must complete via redelivery: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "wdef")
	if len(steps) != 1 || string(steps[0].Result) != "p" {
		t.Fatalf("step result must be the redelivered payload: %+v", steps)
	}
}

func TestTimer_CrashBetweenArrivalAndCheckpoint(t *testing.T) {
	// F-minor-3: crash after a timer arrival commits but before its
	// Checkpoint must retry against the ORIGINAL deadline. Arrival is
	// non-destructive; only Checkpoint clears the recorded wait.
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		// Relative sleep: recomputed every turn, must still fire on
		// the first deadline even across the crash.
		return StepOut{Park: &Park{TimerAt: rig.clock().Add(time.Hour)}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wtimer", []byte(`{}`))
	want := rig.clock().Add(time.Hour)
	if err := rig.rt.Resume(ctx, "t", "wtimer"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	rig.advance(2 * time.Hour) // past the deadline and the claim lease
	// Crashed turn: arrival commits (fence 1: the park turn's install)...
	recomputed := rig.clock().Add(time.Hour)
	if _, arrived, err := rig.store.ParkWait(ctx, "t", "wtimer", 1, "", &recomputed); err != nil || !arrived {
		t.Fatalf("crafted arrival must arrive: %v %v", arrived, err)
	}
	// ...but no Checkpoint follows. The stored deadline must survive.
	w, _ := rig.store.GetWorkflow(ctx, "t", "wtimer")
	if w.WaitTimer == nil || !w.WaitTimer.Equal(want.Truncate(time.Microsecond)) {
		t.Fatalf("arrival must preserve the original deadline: %+v", w)
	}
	// Retry completes against the original deadline (never re-parks later).
	if err := rig.rt.Resume(ctx, "t", "wtimer"); err != nil {
		t.Fatalf("retry resume: %v", err)
	}
	w, _ = rig.store.GetWorkflow(ctx, "t", "wtimer")
	if w.Status != StatusCompleted {
		t.Fatalf("retry must complete, got %+v", w)
	}
	if w.WaitTimer != nil {
		t.Errorf("completion must clear the recorded wait: %+v", w)
	}
}

func TestSignal_NoStaleRedelivery(t *testing.T) {
	// RTD6: a signal consumed by an EARLIER wait on the same channel
	// must never redeliver to a LATER wait (pointer inequality).
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5,
		Step{Name: "w1", Run: func(StepCtx) (StepOut, error) {
			return StepOut{Park: &Park{SignalChannel: "go"}}, nil
		}},
		Step{Name: "w2", Run: func(StepCtx) (StepOut, error) {
			return StepOut{Park: &Park{SignalChannel: "go"}}, nil
		}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wstale", []byte(`{}`))
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "wstale", Channel: "go", Payload: []byte("first")})
	if err := rig.rt.Resume(ctx, "t", "wstale"); err != nil {
		t.Fatalf("wait1 turn: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "wstale")
	if w.Status != StatusWaiting || w.NextStep != 1 {
		t.Fatalf("must advance past wait1 and park wait2: %+v", w)
	}
	// No new signal: wait2 must stay parked (stale "first" excluded).
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "wstale"); err != nil {
		t.Fatalf("wait2 turn: %v", err)
	}
	w, _ = rig.store.GetWorkflow(ctx, "t", "wstale")
	if w.Status != StatusWaiting || w.NextStep != 1 {
		t.Fatalf("wait2 must stay parked without a fresh signal: %+v", w)
	}
	// Fresh signal completes wait2 with ITS payload, not "first".
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "wstale", Channel: "go", Payload: []byte("second")})
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "wstale"); err != nil {
		t.Fatalf("wait2 wake: %v", err)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "wstale")
	if len(steps) != 2 || string(steps[1].Result) != "second" {
		t.Fatalf("wait2 must complete with the fresh payload: %+v", steps)
	}
}

func TestSignal_DuplicateSignalsHarmless(t *testing.T) {
	// At-least-once senders may deliver twice (retry after a lost
	// ack): first-wins consume + terminal short-circuit make the
	// duplicate inert — no double completion, no second step.
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wdup", []byte(`{}`))
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "wdup", Channel: "go", Payload: []byte("p")})
	_ = rig.store.InsertSignal(ctx, "t", SignalRecord{WorkflowID: "wdup", Channel: "go", Payload: []byte("p")})
	if err := rig.rt.Resume(ctx, "t", "wdup"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "wdup")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "wdup")
	if len(steps) != 1 || string(steps[0].Result) != "p" {
		t.Fatalf("exactly one step with the first payload: %+v", steps)
	}
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "wdup"); err != nil {
		t.Fatalf("duplicate resume must be silent: %v", err)
	}
}

func TestResume_DuplicateResumeJobsHarmless(t *testing.T) {
	// Two River resume jobs for one workflow (at-least-once delivery):
	// exactly one execution, both turns silent.
	ctx := context.Background()
	rig := testRig(t)
	var runs int
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		runs++
		return StepOut{Result: []byte("r")}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wdup2", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "wdup2"); err != nil {
		t.Fatalf("first resume: %v", err)
	}
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "wdup2"); err != nil {
		t.Fatalf("duplicate resume must be silent: %v", err)
	}
	if runs != 1 {
		t.Errorf("step must run exactly once across duplicate resumes, ran %d", runs)
	}
	got, _ := rig.rec.List(ctx, "t", "durable/wdup2", "k/s")
	if len(got) != 1 {
		t.Errorf("exactly one receipt across duplicate resumes: %+v", got)
	}
}

func TestFence_RenewThenOwnershipChangeRejectsStale(t *testing.T) {
	// F1 core: turn A renews successfully, then loses ownership (lease
	// expiry + adopt + install by B) before its durable write. A's write
	// must fail closed (BusyError), never corrupt; B's state stands.
	ctx := context.Background()
	c := newCrashRig()
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5, Step{Name: "wait", Run: func(sctx StepCtx) (StepOut, error) {
			// Only A's first attempt blocks; B (attempt 2+) runs through.
			if sctx.Attempt == 1 {
				once.Do(func() { close(started) })
				<-release
			}
			return StepOut{Park: &Park{SignalChannel: "go"}}, nil
		}})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rtA := c.boot(t)
	_ = rtA.Register(mkdef())
	_ = rtA.Create(ctx, "t", "k", "wfence", []byte(`{}`))
	errA := make(chan error, 1)
	go func() { errA <- rtA.Resume(ctx, "t", "wfence") }()
	<-started // A claimed (gen 1), installed fence 1, blocks in step
	c.advance(2 * time.Minute)
	rtB := c.boot(t)
	_ = rtB.Register(mkdef())
	// B adopts (gen 2), installs over fence 1, parks, ends turn.
	if err := rtB.Resume(ctx, "t", "wfence"); err != nil {
		t.Fatalf("B turn: %v", err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "wfence")
	if w.Fence != 2 || w.Status != StatusWaiting {
		t.Fatalf("B must install fence 2 and park: %+v", w)
	}
	close(release) // A wakes and attempts its park write with gen 1
	if err := <-errA; err == nil {
		t.Fatal("stale turn must not succeed silently")
	} else {
		var busy *BusyError
		if !errors.As(err, &busy) {
			t.Fatalf("stale turn must fail BusyError, got %v", err)
		}
	}
	// B's parked state stands untouched; zero step records either way.
	w, _ = c.store.GetWorkflow(ctx, "t", "wfence")
	if w.Status != StatusWaiting || w.WaitChan != "go" || w.Fence != 2 {
		t.Fatalf("B state must stand: %+v", w)
	}
	steps, _ := c.store.ListSteps(ctx, "t", "wfence")
	if len(steps) != 0 {
		t.Fatalf("stale turn must record nothing: %+v", steps)
	}
}

func TestFence_AdoptInstallPause(t *testing.T) {
	// Ownership-transfer point: K6 adoption does NOT transfer
	// durable-write ownership — successful fence installation does.
	// Pause B between adopt and install: B must execute nothing, K6
	// shows gen 2 while durable still shows fence 1.
	ctx := context.Background()
	c := newCrashRig()
	var runs int32
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		atomic.AddInt32(&runs, 1)
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}})
	rtA := c.boot(t)
	_ = rtA.Register(d)
	_ = rtA.Create(ctx, "t", "k", "wpause", []byte(`{}`))
	if err := rtA.Resume(ctx, "t", "wpause"); err != nil {
		t.Fatalf("A parks: %v", err)
	}
	c.advance(2 * time.Minute) // A's lease lapses; its fence (1) stays
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	beforeInstallFence = func() {
		once.Do(func() { close(entered) })
		<-release
	}
	defer func() { beforeInstallFence = nil }()
	rtB := c.boot(t)
	_ = rtB.Register(d)
	errB := make(chan error, 1)
	go func() { errB <- rtB.Resume(ctx, "t", "wpause") }()
	<-entered // B adopted gen 2, blocked before installing
	out, err := c.claims.Lookup(ctx, idempotency.Key{Tenant: "t", Namespace: "durable/k", Key: "wpause"})
	if err != nil || out.Generation != 2 {
		t.Fatalf("K6 must show the adopted gen 2 mid-pause: %+v %v", out, err)
	}
	w, _ := c.store.GetWorkflow(ctx, "t", "wpause")
	if w.Fence != 1 {
		t.Fatalf("durable fence must still be 1 mid-pause: %+v", w)
	}
	if w.Attempts != 1 {
		t.Fatalf("no attempt may burn before install: %+v", w)
	}
	if atomic.LoadInt32(&runs) != 1 {
		t.Fatalf("B must not execute user code before install (runs=%d)", runs)
	}
	if steps, _ := c.store.ListSteps(ctx, "t", "wpause"); len(steps) != 0 {
		t.Fatalf("no step records before install: %+v", steps)
	}
	close(release)
	if err := <-errB; err != nil {
		t.Fatalf("B turn after release: %v", err)
	}
	w, _ = c.store.GetWorkflow(ctx, "t", "wpause")
	if w.Fence != 2 {
		t.Fatalf("release must install fence 2: %+v", w)
	}
	if atomic.LoadInt32(&runs) != 2 {
		t.Errorf("B must run exactly once after install (runs=%d)", runs)
	}
}

func TestFence_InstallLossBurnsNothing(t *testing.T) {
	// A turn whose install loses (newer fence present) backs off with
	// BusyError — never silent success — and mutates nothing: zero
	// attempts burned, no steps, no status change.
	ctx := context.Background()
	rig := testRig(t)
	_ = rig.rt.Register(twoStepDef(t))
	_ = rig.rt.Create(ctx, "t", "k", "wstale", []byte(`{}`))
	if err := rig.store.InstallFence(ctx, "t", "wstale", 99); err != nil {
		t.Fatal(err)
	}
	err := rig.rt.Resume(ctx, "t", "wstale")
	var busy *BusyError
	if !errors.As(err, &busy) {
		t.Fatalf("install loss must fail BusyError, got %v", err)
	}
	if busy.RetryAfter <= 0 {
		t.Errorf("backoff must be positive, got %v", busy.RetryAfter)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "wstale")
	if w.Attempts != 0 || w.Status != StatusPending || w.Fence != 99 {
		t.Fatalf("lost install must mutate nothing: %+v", w)
	}
	if steps, _ := rig.store.ListSteps(ctx, "t", "wstale"); len(steps) != 0 {
		t.Fatalf("lost install must record nothing: %+v", steps)
	}
}

// renewStub overrides Renew on a real Memory claims store: fault
// injection for the renewal path (liveness), nothing else.
type renewStub struct {
	*idempotency.Memory
	err     error
	calls   int
	lastGen int64
}

func (s *renewStub) Renew(_ context.Context, _ idempotency.Key, gen int64, _ time.Duration) error {
	s.calls++
	s.lastGen = gen
	return s.err
}

func rigWithClaims(t *testing.T, claims idempotency.Store) *rig {
	t.Helper()
	now := time.Now()
	clock := func() time.Time { return now }
	store := NewMemoryStoreWithClock(clock)
	rt, err := NewRuntime(Config{
		Store: store, Claims: claims,
		Audit: &audit.Memory{}, Receipts: receipts.NewMemory(),
		ClaimTTL: time.Minute, Clock: clock,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &rig{rt: rt, store: store, clock: clock,
		advance: func(d time.Duration) { now = now.Add(d) }}
}

func TestFence_RenewMismatchFastFails(t *testing.T) {
	// Renewal is liveness with fast-fail: a fenced-out holder backs
	// off BEFORE executing the step — zero business execution.
	ctx := context.Background()
	now := time.Now()
	clock := func() time.Time { return now }
	stub := &renewStub{Memory: idempotency.NewMemoryWithClock(clock), err: idempotency.ErrFenced}
	rig := rigWithClaims(t, stub)
	var runs int
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		runs++
		return StepOut{Result: []byte("r")}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wren", []byte(`{}`))
	err := rig.rt.Resume(ctx, "t", "wren")
	var busy *BusyError
	if !errors.As(err, &busy) {
		t.Fatalf("renew mismatch must fail BusyError, got %v", err)
	}
	if runs != 0 {
		t.Fatalf("fenced turn must not execute user code (runs=%d)", runs)
	}
	if stub.calls != 1 || stub.lastGen != 1 {
		t.Fatalf("renew must fire once with the claimed gen: calls=%d gen=%d", stub.calls, stub.lastGen)
	}
}

func TestFence_RenewDecidedEndsTurn(t *testing.T) {
	// Claim decided beneath us (terminal markers landed): the turn is
	// over, silently — nothing left to drive.
	ctx := context.Background()
	now := time.Now()
	clock := func() time.Time { return now }
	stub := &renewStub{Memory: idempotency.NewMemoryWithClock(clock), err: idempotency.ErrAlreadyDecided}
	rig := rigWithClaims(t, stub)
	var runs int
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		runs++
		return StepOut{Result: []byte("r")}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "wrend", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "wrend"); err != nil {
		t.Fatalf("decided claim must end the turn silently, got %v", err)
	}
	if runs != 0 {
		t.Fatalf("decided turn must not execute user code (runs=%d)", runs)
	}
}

func TestFence_RenewExtendsLease(t *testing.T) {
	// Renewal must actually extend (not merely be called): advance to
	// just inside the original lease, run the next step, and prove the
	// lease moved. Without the Renew call the lease would sit at t0+60s.
	ctx := context.Background()
	c := newCrashRig()
	t0 := c.now
	mkdef := func() Definition {
		d, err := Define("k", "v1", 5,
			Step{Name: "s1", Run: func(StepCtx) (StepOut, error) {
				c.advance(50 * time.Second)
				return StepOut{Result: []byte("r1")}, nil
			}},
			Step{Name: "s2", Run: func(StepCtx) (StepOut, error) {
				return StepOut{Result: []byte("r2")}, nil
			}})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	rt := c.boot(t)
	_ = rt.Register(mkdef())
	_ = rt.Create(ctx, "t", "k", "wrenew", []byte(`{}`))
	if err := rt.Resume(ctx, "t", "wrenew"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	out, err := c.claims.Lookup(ctx, idempotency.Key{Tenant: "t", Namespace: "durable/k", Key: "wrenew"})
	if err != nil {
		t.Fatal(err)
	}
	// Renewed at loop-top of s2 (t0+50s) for 60s → t0+110s.
	want := t0.Add(110 * time.Second)
	if !out.LeaseUntil.Equal(want) {
		t.Fatalf("lease must extend to %v, got %v", want, out.LeaseUntil)
	}
}

func TestEffects_EffectKeyStable(t *testing.T) {
	a := StepCtx{Tenant: "t", WorkflowID: "w", Kind: "k", Step: "s", Attempt: 1}
	b := StepCtx{Tenant: "t", WorkflowID: "w", Kind: "k", Step: "s", Attempt: 7}
	if a.EffectKey() != b.EffectKey() {
		t.Errorf("effect key must be attempt-independent: %+v vs %+v", a.EffectKey(), b.EffectKey())
	}
	c := StepCtx{Tenant: "t", WorkflowID: "w", Kind: "k", Step: "other", Attempt: 1}
	if a.EffectKey() == c.EffectKey() {
		t.Error("effect key must separate steps")
	}
	d := StepCtx{Tenant: "mallory", WorkflowID: "w", Kind: "k", Step: "s", Attempt: 1}
	if a.EffectKey() == d.EffectKey() {
		t.Error("effect key must separate tenants")
	}
}

func TestEffects_EffectKeyUnambiguous(t *testing.T) {
	// F-minor-1: separator collision ("a/b"+"c" vs "a"+"b/c") must not
	// alias. Length-prefix framing keeps every (workflow, step) pair
	// distinct regardless of separator characters in either part.
	x := StepCtx{Tenant: "t", WorkflowID: "a/b", Kind: "k", Step: "c", Attempt: 1}
	y := StepCtx{Tenant: "t", WorkflowID: "a", Kind: "k", Step: "b/c", Attempt: 1}
	if x.EffectKey() == y.EffectKey() {
		t.Errorf("separator collision aliases distinct steps: %+v", x.EffectKey())
	}
	// Injectivity over hostile parts, and Validate-passing at max size.
	seen := map[idempotency.Key]bool{}
	parts := []string{"", "x", "/", "//", "a/b", "%d:%s", strings.Repeat("z", MaxIDLen)}
	for _, wf := range parts {
		for _, st := range parts {
			k := StepCtx{Tenant: "t", WorkflowID: wf, Kind: "k", Step: st, Attempt: 1}.EffectKey()
			if seen[k] {
				t.Fatalf("effect key collision for %q/%q", wf, st)
			}
			seen[k] = true
		}
	}
	big := StepCtx{Tenant: "t", WorkflowID: strings.Repeat("w", MaxIDLen), Kind: "k", Step: strings.Repeat("s", MaxStepNameLen), Attempt: 1}.EffectKey()
	if err := big.Validate(); err != nil {
		t.Errorf("max-size key must validate: %v", err)
	}
	// Compatibility direction: new keys never equal the legacy
	// "wf/step" join for the same input, so a forgotten legacy claim
	// row could only cause a safe re-fire, never a false skip. (No
	// legacy rows exist: durable never ran outside deleted ephemeral
	// branches — verified at fix time; this pins the safe direction.)
	legacy := "w/s"
	fresh := StepCtx{Tenant: "t", WorkflowID: "w", Kind: "k", Step: "s", Attempt: 1}.EffectKey().Key
	if fresh == legacy {
		t.Errorf("new encoding must differ from legacy join, got %q", fresh)
	}
}
