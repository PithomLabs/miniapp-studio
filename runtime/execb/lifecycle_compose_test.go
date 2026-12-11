package execb

// G2-09d lifecycle composition proof (§25.6.6 order): Manager
// starters run before Ready; Drain stops intake, stops the
// runner boundedly, THEN closes pools. Fake Runner stands in
// for t1river.Runner (its own live drain proof lives in
// t1/river); pool is real (disposable PG18 lane via mtest).
//
// Synchronization (Prompt18 F-01): ONE recorder guards the
// event slice for every goroutine, and a channel barrier
// (release/started) makes the runner-start ordering
// deterministic instead of scheduler-dependent. No sleeps,
// no polling.

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	riverqueue "github.com/riverqueue/river"

	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/t1/lifecycle"
)

// eventRecorder is the single synchronization point for the
// event slice: test hooks and the fake runner share it.
type eventRecorder struct {
	mu     sync.Mutex
	events []string
}

func (r *eventRecorder) record(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, s)
}

func (r *eventRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.events...)
}

// fakeRunner blocks in Start until release is closed by the
// start hook (after it records runner-start-launched), then
// records runner-start and closes started before blocking on
// ctx. The close(started) happens-after the record in the
// same goroutine, so a test receiving from started observes
// runner-start in the snapshot — deterministic ordering, no
// scheduling assumption.
type fakeRunner struct {
	rec     *eventRecorder
	release chan struct{}
	started chan struct{}
}

func (f *fakeRunner) Start(ctx context.Context) error {
	<-f.release
	f.rec.record("runner-start")
	close(f.started)
	<-ctx.Done()
	return nil
}

func (f *fakeRunner) Stop(ctx context.Context) error {
	f.rec.record("runner-stop")
	return nil
}

func (f *fakeRunner) Client() *riverqueue.Client[pgx.Tx] { return nil }

func TestLifecycleCompositionOrder(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	rec := &eventRecorder{}
	runner := &fakeRunner{
		rec:     rec,
		release: make(chan struct{}),
		started: make(chan struct{}),
	}
	intakeCtx, cancelIntake := context.WithCancel(ctx)

	mgr := lifecycle.NewManager()
	mgr.OnStart("runner", func(ctx context.Context) error {
		rec.record("start-hook")
		go func() { _ = runner.Start(intakeCtx) }()
		rec.record("runner-start-launched")
		close(runner.release)
		return nil
	})
	mgr.OnDrain("stop-intake", func(ctx context.Context) error {
		rec.record("stop-intake")
		cancelIntake()
		return nil
	})
	mgr.OnDrain("runner-stop", func(ctx context.Context) error {
		return runner.Stop(ctx)
	})
	mgr.OnDrain("pool-close", func(ctx context.Context) error {
		rec.record("pool-close")
		pool.Close()
		return nil
	})

	if mgr.Ready() || mgr.Claim() {
		t.Fatal("ready/claim before Start (must be false)")
	}
	if err := mgr.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	if !mgr.Ready() || !mgr.Claim() {
		t.Fatal("not ready/claiming after Start")
	}
	// Deterministic barrier: runner-start is recorded before
	// started closes (same goroutine), so the prefix order is
	// already fixed here. The timeout is a fail-fast guard
	// against a hung barrier, never a poll/retry.
	select {
	case <-runner.started:
	case <-time.After(5 * time.Second):
		t.Fatal("runner never started (barrier hung)")
	}
	if got := rec.snapshot(); len(got) != 3 || got[0] != "start-hook" || got[1] != "runner-start-launched" || got[2] != "runner-start" {
		t.Fatalf("pre-drain events = %v, want [start-hook runner-start-launched runner-start]", got)
	}
	if err := mgr.Drain(10 * time.Second); err != nil {
		t.Fatalf("drain: %v", err)
	}
	if mgr.Ready() || mgr.Claim() {
		t.Fatal("still ready/claiming after Drain")
	}
	got := rec.snapshot()
	want := []string{"start-hook", "runner-start-launched", "runner-start", "stop-intake", "runner-stop", "pool-close"}
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("events = %v, want %v (order: intake stop BEFORE runner stop BEFORE pool close)", got, want)
		}
	}
	// Pool really closed.
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := pool.Ping(pctx); err == nil {
		t.Fatal("pool ping succeeded after pool-close hook (pool not closed)")
	}
}
