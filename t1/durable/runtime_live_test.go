package durable

// Live runtime proofs (RTD5, owner-terminal). Gate: testdb.RunDSN (fresh
// Neon run DB per process). Wiring: durable tables (MigrateUp) + kernel
// tables (pgstore Migrate) over ONE run database; kernel pg stores back
// claims/audit/receipts (compile-time proof they satisfy the contracts).
// Budgets: real-lease sleeps are seconds (short TTLs); whole file < 3min.
// NEVER label these PASS without executing them against Neon.

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

// liveOpCtx bounds every live DB operation (Prompt33 Fix 4):
// a blocked Neon read fails its own operation in 60s with stage
// context instead of hanging the package into its 8m budget.
// Values/assertions unchanged — diagnostics only.
func liveOpCtx(t *testing.T, bound time.Duration) (context.Context, context.CancelFunc) {
	t.Helper()
	return context.WithTimeout(context.Background(), bound)
}

// liveTimed runs one DB operation under a bounded context and logs
// its stage duration (pool/tx/query stages are timed by callers
// where the store split matters; see TimerSweepWakes).
func liveTimed(t *testing.T, stage string, fn func(ctx context.Context) error) error {
	t.Helper()
	ctx, cancel := liveOpCtx(t, 60*time.Second)
	defer cancel()
	start := time.Now()
	err := fn(ctx)
	t.Logf("stage %s: %s err=%v", stage, time.Since(start), err)
	return err
}

// liveEnsureMigrated applies the durable + kernel sets once per process
// (migrations are idempotent; repeating them per test costs ~15
// queries × RTT each over Neon latency).
var (
	liveMigrated   sync.Once
	liveMigrateErr error
)

func liveEnsureMigrated(t *testing.T) string {
	t.Helper()
	dsn := testdb.RunDSN(t)
	liveMigrated.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			liveMigrateErr = err
			return
		}
		defer pool.Close()
		if _, err := MigrateUp(ctx, pool); err != nil {
			liveMigrateErr = err
			return
		}
		ks, err := kpgstore.Open(ctx, dsn)
		if err != nil {
			liveMigrateErr = err
			return
		}
		defer ks.Close()
		liveMigrateErr = ks.Migrate(ctx)
	})
	if liveMigrateErr != nil {
		t.Fatalf("live migrate: %v", liveMigrateErr)
	}
	return dsn
}

// liveBoot boots a Runtime over pg stores (migrations shared per
// process). Short claim TTL keeps redelivery sleeps in seconds.
// Returns the kernel handle too: tests assert K8 receipts (the
// exactly-once oracle — one receipt per execution attempt).
func liveBoot(t *testing.T, enqueue func(ctx context.Context, tenant, id string) error) (*Runtime, *PGStore, *kpgstore.Store) {
	t.Helper()
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	dsn := liveEnsureMigrated(t)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kernel open: %v", err)
	}
	t.Cleanup(ks.Close)
	pgs, err := NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if enqueue == nil {
		enqueue = func(ctx context.Context, tenant, id string) error { return nil }
	}
	rt, err := NewRuntime(Config{
		Store: pgs, Claims: ks.Idempotency(), Audit: ks.Sink(),
		Receipts: ks.Receipts(), ClaimTTL: 5 * time.Second, EnqueueResume: enqueue,
	})
	if err != nil {
		t.Fatal(err)
	}
	return rt, pgs, ks
}

func liveDef(t *testing.T, steps ...Step) Definition {
	t.Helper()
	d, err := Define("k", "v1", 5, steps...)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLiveRuntime_Completes(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt, _, ks := liveBoot(t, nil)
	_ = rt.Register(liveDef(t, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Result: []byte("done")}, nil
	}}))
	if err := rt.Create(ctx, "live", "k", "live-complete", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := rt.Resume(ctx, "live", "live-complete"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	w, err := rt.store.GetWorkflow(ctx, "live", "live-complete")
	if err != nil {
		t.Fatal(err)
	}
	if w.Status != StatusCompleted {
		t.Fatalf("must complete on pg: %+v", w)
	}
	got, err := ks.Receipts().List(ctx, "live", "durable/live-complete", "k/s")
	if err != nil || len(got) != 1 || got[0].Outcome != "step-completed" {
		t.Errorf("one pg step receipt expected: %+v %v", got, err)
	}
}

func TestLiveRuntime_RestartRecovery(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt1, _, _ := liveBoot(t, nil)
	var s1runs, s2runs int32
	failOnce := true
	mkdef := func() Definition {
		return liveDef(t,
			Step{Name: "s1", Run: func(StepCtx) (StepOut, error) {
				atomic.AddInt32(&s1runs, 1)
				return StepOut{Result: []byte("r1")}, nil
			}},
			Step{Name: "s2", Run: func(StepCtx) (StepOut, error) {
				atomic.AddInt32(&s2runs, 1)
				if failOnce {
					failOnce = false
					return StepOut{}, errors.New("die now")
				}
				return StepOut{Result: []byte("r2")}, nil
			}})
	}
	_ = rt1.Register(mkdef())
	_ = rt1.Create(ctx, "live", "k", "live-restart", []byte(`{}`))
	if err := rt1.Resume(ctx, "live", "live-restart"); err == nil {
		t.Fatal("first boot must surface the step error")
	}
	rt1 = nil // kill -9: pg stores survive
	time.Sleep(6 * time.Second)
	rt2, _, _ := liveBoot(t, nil)
	_ = rt2.Register(mkdef())
	if err := rt2.Resume(ctx, "live", "live-restart"); err != nil {
		t.Fatalf("post-restart resume: %v", err)
	}
	w, _ := rt2.store.GetWorkflow(ctx, "live", "live-restart")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete after restart: %+v", w)
	}
	if s1runs != 1 || s2runs != 2 {
		t.Errorf("s1 once total, s2 twice total: %d/%d", s1runs, s2runs)
	}
}

func TestLiveRuntime_SignalWake(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	var mu sync.Mutex
	var enqueued []string
	rt, _, _ := liveBoot(t, func(ctx context.Context, tenant, id string) error {
		mu.Lock()
		enqueued = append(enqueued, tenant+"/"+id)
		mu.Unlock()
		return nil
	})
	_ = rt.Register(liveDef(t, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{SignalChannel: "go"}}, nil
	}}))
	_ = rt.Create(ctx, "live", "k", "live-signal", []byte(`{}`))
	if err := rt.Resume(ctx, "live", "live-signal"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	if err := rt.Signal(ctx, "live", "live-signal", "go", []byte("p")); err != nil {
		t.Fatalf("signal: %v", err)
	}
	mu.Lock()
	n := len(enqueued)
	mu.Unlock()
	if n != 1 {
		t.Fatalf("signal must enqueue one resume, got %d", n)
	}
	time.Sleep(6 * time.Second) // park turn's pg lease expires
	if err := rt.Resume(ctx, "live", "live-signal"); err != nil {
		t.Fatalf("wake turn: %v", err)
	}
	w, _ := rt.store.GetWorkflow(ctx, "live", "live-signal")
	if w.Status != StatusCompleted {
		t.Errorf("must complete after signal: %+v", w)
	}
}

func TestLiveRuntime_TimerSweepWakes(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt, pgs, _ := liveBoot(t, nil)
	_ = rt.Register(liveDef(t, Step{Name: "wait", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Park: &Park{TimerAt: time.Now().Add(2 * time.Second)}}, nil
	}}))
	_ = rt.Create(ctx, "live", "k", "live-timer", []byte(`{}`))
	if err := rt.Resume(ctx, "live", "live-timer"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	time.Sleep(7 * time.Second) // past the deadline AND the pg lease
	var due []Workflow
	if err := liveTimed(t, "due-wakeups", func(c context.Context) error {
		var derr error
		due, derr = rt.DueWakeups(c, time.Now(), 10)
		return derr
	}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range due {
		if w.ID == "live-timer" {
			found = true
		}
	}
	if !found {
		t.Fatalf("sweep must surface the due timer: %+v", due)
	}
	if err := liveTimed(t, "resume-wake", func(c context.Context) error {
		return rt.Resume(c, "live", "live-timer")
	}); err != nil {
		t.Fatalf("wake turn: %v", err)
	}
	// Stage separation for the readback that stalled in the G6
	// hosted run: pool acquire and ping timed separately from
	// the GetWorkflow query itself (test-only probe pool use via
	// the store's own pool; assertions unchanged).
	{
		pctx, pcancel := liveOpCtx(t, 60*time.Second)
		defer pcancel()
		acqStart := time.Now()
		conn, aerr := pgs.pool.Acquire(pctx)
		if aerr != nil {
			t.Fatalf("pool acquire probe: %v", aerr)
		}
		pingStart := time.Now()
		perr := conn.Ping(pctx)
		t.Logf("stage pool-acquire: %s ping: %s err=%v", pingStart.Sub(acqStart), time.Since(pingStart), perr)
		conn.Release()
	}
	var w Workflow
	if err := liveTimed(t, "get-workflow-readback", func(c context.Context) error {
		var gerr error
		w, gerr = rt.store.GetWorkflow(c, "live", "live-timer")
		return gerr
	}); err != nil {
		t.Fatal(err)
	}
	if w.Status != StatusCompleted {
		t.Errorf("must complete after timer: %+v", w)
	}
}

func TestLiveRuntime_CancelAndFence(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt, _, ks := liveBoot(t, nil)
	_ = rt.Register(liveDef(t, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Result: []byte("r")}, nil
	}}))
	_ = rt.Create(ctx, "live", "k", "live-cancel", []byte(`{}`))
	if err := rt.Cancel(ctx, "live", "live-cancel", "op"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := rt.Resume(ctx, "live", "live-cancel"); err != nil {
		t.Errorf("canceled resume must be silent: %v", err)
	}
	// Fencing: 8 racers, one pg claim winner, exactly-once execution.
	// Oracle is K8: each execution appends under its own attempt, so two
	// overlapping winners would leave two receipts (a step-row count
	// cannot see that — Checkpoint upserts).
	_ = rt.Register(mustDefine(t, "kfence"))
	_ = rt.Create(ctx, "live", "kfence", "live-fence", []byte(`{}`))
	start := make(chan struct{})
	var wg sync.WaitGroup
	var busy, ok atomic.Int64
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := rt.Resume(ctx, "live", "live-fence")
			var berr *BusyError
			switch {
			case err == nil:
				ok.Add(1)
			case errors.As(err, &berr):
				busy.Add(1)
			default:
				t.Errorf("racer: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if ok.Load()+busy.Load() != 8 || busy.Load() < 1 {
		t.Errorf("ok+busy must cover racers with contention: ok=%d busy=%d", ok.Load(), busy.Load())
	}
	steps, _ := rt.store.ListSteps(ctx, "live", "live-fence")
	if len(steps) != 1 {
		t.Errorf("exactly one step record across racers: %+v", steps)
	}
	got, err := ks.Receipts().List(ctx, "live", "durable/live-fence", "kfence/s")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("exactly one pg receipt across racers (else overlapped): %+v", got)
	}
}

func mustDefine(t *testing.T, kind string) Definition {
	t.Helper()
	d, err := Define(kind, "v1", 5, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		time.Sleep(200 * time.Millisecond) // widen the pg race window
		return StepOut{Result: []byte("r")}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLiveRuntime_TenantIsolation(t *testing.T) {
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt, _, _ := liveBoot(t, nil)
	_ = rt.Register(liveDef(t, Step{Name: "s", Run: func(StepCtx) (StepOut, error) {
		return StepOut{Result: []byte("r")}, nil
	}}))
	_ = rt.Create(ctx, "live-a", "k", "live-iso", []byte(`{}`))
	if err := rt.Resume(ctx, "live-b", "live-iso"); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant resume must fail NotFound, got %v", err)
	}
	if err := rt.Signal(ctx, "live-b", "live-iso", "c", []byte("x")); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant signal must fail NotFound, got %v", err)
	}
	if err := rt.Cancel(ctx, "live-b", "live-iso", "mallory"); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-tenant cancel must fail NotFound, got %v", err)
	}
}

func TestLiveRuntime_UnknownReconciles(t *testing.T) {
	// After-fire crash over pg: effect fired, claim never completed;
	// post-lease the retry must query (not re-fire) and complete.
	ctx, cancel := liveOpCtx(t, 120*time.Second)
	defer cancel()
	rt, _, ks := liveBoot(t, nil)
	effects := ks.Idempotency()
	type provider struct {
		mu      sync.Mutex
		applied map[idempotency.Key]bool
		fires   int
	}
	p := &provider{applied: map[idempotency.Key]bool{}}
	crash := true
	d, err := Define("k", "v1", 5, Step{Name: "charge", Run: func(s StepCtx) (StepOut, error) {
		key := s.EffectKey()
		held, out, err := effects.Claim(ctx, key, 3*time.Second)
		if err != nil {
			return StepOut{}, err
		}
		if !held {
			if out.Completed {
				return StepOut{Result: []byte("already")}, nil
			}
			if time.Until(out.LeaseUntil) > 0 {
				return StepOut{}, errors.New("effect in flight")
			}
			p.mu.Lock()
			applied := p.applied[key]
			p.mu.Unlock()
			if applied {
				if err := effects.Complete(ctx, key, []byte("reconciled")); err != nil {
					return StepOut{}, err
				}
				return StepOut{Result: []byte("reconciled")}, nil
			}
			if _, err := effects.Adopt(ctx, key, 3*time.Second); err != nil {
				return StepOut{}, err
			}
		}
		p.mu.Lock()
		p.applied[key] = true
		p.fires++
		p.mu.Unlock()
		if crash {
			crash = false
			return StepOut{}, errors.New("died after fire")
		}
		if err := effects.Complete(ctx, key, []byte("fired")); err != nil {
			return StepOut{}, err
		}
		return StepOut{Result: []byte("fired")}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	_ = rt.Register(d)
	_ = rt.Create(ctx, "live", "k", "live-unknown", []byte(`{}`))
	if err := rt.Resume(ctx, "live", "live-unknown"); err == nil {
		t.Fatal("first boot must surface the crash")
	}
	time.Sleep(7 * time.Second) // past attempt AND effect pg leases
	if err := rt.Resume(ctx, "live", "live-unknown"); err != nil {
		t.Fatalf("post-crash resume: %v", err)
	}
	w, _ := rt.store.GetWorkflow(ctx, "live", "live-unknown")
	if w.Status != StatusCompleted {
		t.Fatalf("must complete: %+v", w)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fires != 1 {
		t.Errorf("UNKNOWN must reconcile via query: %d fires", p.fires)
	}
}
