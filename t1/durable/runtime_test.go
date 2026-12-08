package durable

// Runtime tests (RTD2). RED-first: lifecycle, checkpoints, waits, versions,
// cancel, adoption, fencing composition. Hermetic: mem store + Memory sinks +
// fake-clock claims (NewMemoryWithClock) for deterministic expiry.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

type rig struct {
	rt      *Runtime
	store   *MemoryStore
	claims  *idempotency.Memory
	rec     *receipts.Memory
	clock   func() time.Time
	advance func(time.Duration)
}

func testRigWith(t *testing.T, enqueue func(ctx context.Context, tenant, id string) error) *rig {
	t.Helper()
	now := time.Now()
	clock := func() time.Time { return now }
	claims := idempotency.NewMemoryWithClock(clock)
	store := NewMemoryStoreWithClock(clock)
	rec := receipts.NewMemory()
	rt, err := NewRuntime(Config{
		Store: store, Claims: claims,
		Audit: &audit.Memory{}, Receipts: rec,
		ClaimTTL: time.Minute, EnqueueResume: enqueue, Clock: clock,
	})
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	return &rig{rt: rt, store: store, claims: claims, rec: rec, clock: clock,
		advance: func(d time.Duration) { now = now.Add(d) }}
}

func testRig(t *testing.T) *rig {
	t.Helper()
	return testRigWith(t, func(ctx context.Context, tenant, id string) error {
		return errors.New("unexpected enqueue in hermetic test")
	})
}

func twoStepDef(t *testing.T) Definition {
	t.Helper()
	d, err := Define("k", "v1", 5,
		Step{Name: "s1", Run: func(c StepCtx) (StepOut, error) {
			return StepOut{Result: []byte("r1")}, nil
		}},
		Step{Name: "s2", Run: func(c StepCtx) (StepOut, error) {
			if len(c.Prior["s1"]) == 0 {
				return StepOut{}, errors.New("missing prior result")
			}
			return StepOut{Result: []byte("r2")}, nil
		}},
	)
	if err != nil {
		t.Fatalf("define: %v", err)
	}
	return d
}

func TestRuntime_RunsToCompletion(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	if err := rig.rt.Register(twoStepDef(t)); err != nil {
		t.Fatal(err)
	}
	if err := rig.rt.Create(ctx, "t", "k", "w1", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := rig.rt.Resume(ctx, "t", "w1"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w1")
	if w.Status != StatusCompleted || w.NextStep != 2 {
		t.Errorf("must complete both steps: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "w1")
	if len(steps) != 2 {
		t.Fatalf("two step rows: %+v", steps)
	}
	if err := rig.rt.Resume(ctx, "t", "w1"); err != nil {
		t.Errorf("terminal redelivery must be nil: %v", err)
	}
}

func TestRuntime_NoReplayAfterCheckpoint(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	var s1runs, s2runs int
	failOnce := true
	d, _ := Define("k", "v1", 5,
		Step{Name: "s1", Run: func(StepCtx) (StepOut, error) { s1runs++; return StepOut{}, nil }},
		Step{Name: "s2", Run: func(StepCtx) (StepOut, error) {
			s2runs++
			if failOnce {
				failOnce = false
				return StepOut{}, errors.New("boom")
			}
			return StepOut{}, nil
		}},
	)
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w2", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w2"); err == nil {
		t.Fatal("first resume must surface the step error")
	}
	rig.advance(2 * time.Minute) // expire the failed attempt's lease
	if err := rig.rt.Resume(ctx, "t", "w2"); err != nil {
		t.Fatalf("second resume: %v", err)
	}
	if s1runs != 1 || s2runs != 2 {
		t.Errorf("s1 must run once, s2 twice: %d/%d", s1runs, s2runs)
	}
}

func TestRuntime_LiveLeaseBusy(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		return StepOut{}, errors.New("x")
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w9", []byte(`{}`))
	_ = rig.rt.Resume(ctx, "t", "w9") // fails; lease still live
	err := rig.rt.Resume(ctx, "t", "w9")
	var busy *BusyError
	if !errors.As(err, &busy) || busy.RetryAfter <= 0 {
		t.Errorf("live lease must return BusyError with backoff, got %v", err)
	}
}

func TestRuntime_ParkAndSignal(t *testing.T) {
	ctx := context.Background()
	var enqueued []string
	rig := testRigWith(t, func(ctx context.Context, tenant, id string) error {
		enqueued = append(enqueued, tenant+"/"+id)
		return nil
	})
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(c StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w3", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w3"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w3")
	if w.Status != StatusWaiting {
		t.Fatalf("must park waiting: %+v", w)
	}
	if err := rig.rt.Signal(ctx, "t", "w3", "go", []byte("payload")); err != nil {
		t.Fatalf("signal: %v", err)
	}
	if len(enqueued) != 1 {
		t.Fatalf("signal must enqueue exactly one resume: %v", enqueued)
	}
	rig.advance(2 * time.Minute) // park turn's lease expires; wake adopts
	if err := rig.rt.Resume(ctx, "t", "w3"); err != nil {
		t.Fatalf("wake turn: %v", err)
	}
	w, _ = rig.store.GetWorkflow(ctx, "t", "w3")
	if w.Status != StatusCompleted {
		t.Errorf("must complete after signal: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "w3")
	if len(steps) != 1 || string(steps[0].Result) != "payload" {
		t.Errorf("consumed payload must land as the step result: %+v", steps)
	}
}

func TestRuntime_TimerParksAndWakes(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		// Relative sleep, recomputed every turn: must still fire on the
		// FIRST deadline (stored-timer-wins), never defer forever.
		return StepOut{Park: &Park{TimerAt: rig.clock().Add(time.Hour)}}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w8", []byte(`{}`))
	want := rig.clock().Add(time.Hour)
	if err := rig.rt.Resume(ctx, "t", "w8"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w8")
	if w.Status != StatusWaiting || w.WaitTimer == nil || !w.WaitTimer.Equal(want.Truncate(time.Microsecond)) {
		t.Fatalf("must park on the computed deadline (µs precision): %+v", w)
	}
	due, err := rig.rt.DueWakeups(ctx, rig.clock(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 0 {
		t.Fatalf("future timer must not be due: %+v", due)
	}
	rig.advance(2 * time.Hour) // past the first deadline and the claim lease
	due, err = rig.rt.DueWakeups(ctx, rig.clock(), 10)
	if err != nil || len(due) != 1 || due[0].ID != "w8" {
		t.Fatalf("sweep must surface the due timer: %+v %v", due, err)
	}
	if err := rig.rt.Resume(ctx, "t", "w8"); err != nil {
		t.Fatalf("wake turn: %v", err)
	}
	w, _ = rig.store.GetWorkflow(ctx, "t", "w8")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete after timer: %+v", w)
	}
	steps, _ := rig.store.ListSteps(ctx, "t", "w8")
	if len(steps) != 1 || len(steps[0].Result) != 0 {
		t.Errorf("timer arrival carries an empty payload: %+v", steps)
	}
	if w.WaitTimer != nil {
		t.Errorf("timer arrival must consume the stored deadline: %+v", w)
	}
}

func TestRuntime_AdoptVersionChecksCompatibility(t *testing.T) {
	// Adopting an unregistered version, a shorter definition, or one
	// that drops completed step names must fail closed (row stays
	// held) instead of re-holding, skipping, or orphaning results.
	ctx := context.Background()
	setup := func(t *testing.T, def Definition) (*Runtime, *MemoryStore) {
		t.Helper()
		store := NewMemoryStore()
		rt, err := NewRuntime(Config{
			Store: store, Claims: idempotency.NewMemory(),
			Audit: &audit.Memory{}, Receipts: receipts.NewMemory(),
			ClaimTTL:      time.Minute,
			EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
		})
		if err != nil {
			t.Fatal(err)
		}
		_ = rt.Register(def)
		// Row created under the old deploy (v1); the registered def is
		// the new one — store-direct to avoid Create's version stamp.
		_ = store.CreateWorkflow(ctx, Workflow{ID: "wadopt", Tenant: "t",
			Kind: "k", Version: "v1", Status: StatusPending, Input: []byte(`{}`)})
		// Two steps completed under v1, then held for skew.
		mkrec := func(name string) StepRecord {
			return StepRecord{WorkflowID: "wadopt", Name: name, Status: "completed", Attempts: 1}
		}
		_ = store.Checkpoint(ctx, "t", "wadopt", 0, 1, 0, StatusRunning, mkrec("s1"))
		_ = store.Checkpoint(ctx, "t", "wadopt", 0, 2, 1, StatusRunning, mkrec("s2"))
		_ = store.CompareAndSwapStatus(ctx, "t", "wadopt", FenceSupervisory, []Status{StatusRunning}, StatusHeld)
		return rt, store
	}
	mkdef := func(version string, steps ...string) Definition {
		var ss []Step
		for _, name := range steps {
			ss = append(ss, Step{Name: name, Run: func(StepCtx) (StepOut, error) {
				return StepOut{}, nil
			}})
		}
		d, err := Define("k", version, 5, ss...)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	cases := []struct {
		name    string
		def     Definition
		version string
	}{
		{"unregistered-version", mkdef("v9", "s1", "s2", "s3"), "v2"},
		{"shorter-def", mkdef("v2", "s1"), "v2"},
		{"renamed-completed-step", mkdef("v2", "s1x", "s2", "s3"), "v2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt, store := setup(t, tc.def)
			if err := rt.AdoptVersion(ctx, "t", "wadopt", tc.version, "op"); !errors.Is(err, ErrVersionIncompatible) {
				t.Fatalf("must fail ErrVersionIncompatible, got %v", err)
			}
			w, _ := store.GetWorkflow(ctx, "t", "wadopt")
			if w.Status != StatusHeld || w.Version != "v1" {
				t.Fatalf("refused adopt must leave the row held: %+v", w)
			}
		})
	}
	// Compatible adopt proceeds and resumes under the new version.
	rt, store := setup(t, mkdef("v2", "s1", "s2", "s3"))
	if err := rt.AdoptVersion(ctx, "t", "wadopt", "v2", "op"); err != nil {
		t.Fatalf("compatible adopt: %v", err)
	}
	if err := rt.Resume(ctx, "t", "wadopt"); err != nil {
		t.Fatalf("resume after adopt: %v", err)
	}
	w, _ := store.GetWorkflow(ctx, "t", "wadopt")
	if w.Status != StatusCompleted || w.Version != "v2" {
		t.Fatalf("must complete under v2: %+v", w)
	}
}

func TestRuntime_VersionMismatchHolds(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	mkrt := func() *Runtime {
		rt, err := NewRuntime(Config{Store: store, Claims: idempotency.NewMemory(),
			Audit: &audit.Memory{}, Receipts: receipts.NewMemory(), ClaimTTL: time.Minute,
			EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
		if err != nil {
			t.Fatal(err)
		}
		return rt
	}
	rt1 := mkrt()
	d1, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) { return StepOut{}, nil }})
	_ = rt1.Register(d1)
	_ = rt1.Create(ctx, "t", "k", "w4", []byte(`{}`))
	rt2 := mkrt()
	d2, _ := Define("k", "v2", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) { return StepOut{}, nil }})
	_ = rt2.Register(d2)
	if err := rt2.Resume(ctx, "t", "w4"); err != nil {
		t.Fatalf("mismatched resume must hold silently: %v", err)
	}
	w, _ := store.GetWorkflow(ctx, "t", "w4")
	if w.Status != StatusHeld {
		t.Fatalf("must hold, got %+v", w)
	}
	if err := rt2.AdoptVersion(ctx, "t", "w4", "v2", "op"); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	if err := rt2.Resume(ctx, "t", "w4"); err != nil {
		t.Fatalf("resume after adopt: %v", err)
	}
	w, _ = store.GetWorkflow(ctx, "t", "w4")
	if w.Status != StatusCompleted || w.Version != "v2" {
		t.Errorf("must complete under v2: %+v", w)
	}
}

func TestRuntime_CancelWins(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	ran := false
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		ran = true
		return StepOut{}, nil
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w5", []byte(`{}`))
	if err := rig.rt.Cancel(ctx, "t", "w5", "op"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := rig.rt.Resume(ctx, "t", "w5"); err != nil || ran {
		t.Errorf("canceled workflow must not run: err=%v ran=%v", err, ran)
	}
	if err := rig.rt.Cancel(ctx, "t", "w5", "op"); err != nil {
		t.Errorf("cancel must be idempotent: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w5")
	if w.Status != StatusCanceled {
		t.Errorf("status: %+v", w)
	}
}

func TestRuntime_ParkAfterCancelStandsDown(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	var rt *Runtime
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		// Cancel lands after the turn's status check but before the
		// park commits: the park must stand down, never resurrect.
		if err := rt.Cancel(ctx, "t", "w10", "op"); err != nil {
			return StepOut{}, err
		}
		return StepOut{Park: &Park{SignalChannel: "c"}}, nil
	}})
	rt = rig.rt
	_ = rt.Register(d)
	_ = rt.Create(ctx, "t", "k", "w10", []byte(`{}`))
	if err := rt.Resume(ctx, "t", "w10"); err != nil {
		t.Fatalf("park-after-cancel must stand down silently: %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w10")
	if w.Status != StatusCanceled {
		t.Errorf("canceled workflow must stay canceled, got %+v", w)
	}
}

func TestRuntime_TenantIsolation(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) { return StepOut{}, nil }})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "alice", "k", "w6", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "mallory", "w6"); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant resume must fail NotFound, got %v", err)
	}
	if err := rig.rt.Signal(ctx, "mallory", "w6", "c", []byte("x")); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant signal must fail NotFound, got %v", err)
	}
	if err := rig.rt.Cancel(ctx, "mallory", "w6", "mallory"); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant cancel must fail NotFound, got %v", err)
	}
}

func TestRuntime_AttemptsExhausted(t *testing.T) {
	ctx := context.Background()
	rig := testRig(t)
	d, _ := Define("k", "v1", 1, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		return StepOut{}, errors.New("always")
	}})
	_ = rig.rt.Register(d)
	_ = rig.rt.Create(ctx, "t", "k", "w7", []byte(`{}`))
	if err := rig.rt.Resume(ctx, "t", "w7"); err == nil {
		t.Fatal("attempt 1 must surface the error")
	}
	rig.advance(2 * time.Minute)
	if err := rig.rt.Resume(ctx, "t", "w7"); err != nil {
		t.Errorf("exhaustion must settle terminally, got %v", err)
	}
	w, _ := rig.store.GetWorkflow(ctx, "t", "w7")
	if w.Status != StatusFailed {
		t.Errorf("must be failed: %+v", w)
	}
}

func TestRuntime_DefineValidates(t *testing.T) {
	run := func(StepCtx) (StepOut, error) { return StepOut{}, nil }
	if _, err := Define("", "v1", 1, Step{Name: "s", Run: run}); err == nil {
		t.Error("empty kind must fail")
	}
	if _, err := Define("k", "", 1, Step{Name: "s", Run: run}); err == nil {
		t.Error("empty version must fail")
	}
	if _, err := Define("k", "v1", 1); err == nil {
		t.Error("zero steps must fail")
	}
	dup := []Step{{Name: "s", Run: run}, {Name: "s", Run: run}}
	if _, err := Define("k", "v1", 1, dup...); err == nil {
		t.Error("duplicate step names must fail")
	}
	if _, err := Define("k", "v1", 1, Step{Name: "s"}); err == nil {
		t.Error("nil Run must fail fast (a nil step would panic at Resume)")
	}
	if _, err := Define("k", "v1", -1, Step{Name: "s", Run: run}); err == nil {
		t.Error("negative MaxAttempts must fail")
	}
	d, err := Define("k", "v1", 0, Step{Name: "s", Run: run})
	if err != nil || d.MaxAttempts != DefaultMaxAttempts {
		t.Errorf("zero MaxAttempts must default to %d: %+v %v", DefaultMaxAttempts, d, err)
	}
}
