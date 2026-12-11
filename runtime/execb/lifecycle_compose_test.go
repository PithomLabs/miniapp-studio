package execb

// G2-09d lifecycle composition proof (§25.6.6 order): Manager
// starters run before Ready; Drain stops intake, stops the
// runner boundedly, THEN closes pools. Fake Runner stands in
// for t1river.Runner (its own live drain proof lives in
// t1/river); pool is real (disposable PG18 lane via mtest).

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

type fakeRunner struct {
	mu     sync.Mutex
	events *[]string
}

func (f *fakeRunner) record(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	*f.events = append(*f.events, s)
}

func (f *fakeRunner) Start(ctx context.Context) error {
	f.record("runner-start")
	<-ctx.Done()
	return nil
}

func (f *fakeRunner) Stop(ctx context.Context) error {
	f.record("runner-stop")
	return nil
}

func (f *fakeRunner) Client() *riverqueue.Client[pgx.Tx] { return nil }

func TestLifecycleCompositionOrder(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var events []string
	record := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, s)
	}
	runner := &fakeRunner{events: &events}
	intakeCtx, cancelIntake := context.WithCancel(ctx)

	mgr := lifecycle.NewManager()
	mgr.OnStart("runner", func(ctx context.Context) error {
		record("start-hook")
		go func() { _ = runner.Start(intakeCtx) }()
		record("runner-start-launched")
		return nil
	})
	mgr.OnDrain("stop-intake", func(ctx context.Context) error {
		record("stop-intake")
		cancelIntake()
		return nil
	})
	mgr.OnDrain("runner-stop", func(ctx context.Context) error {
		return runner.Stop(ctx)
	})
	mgr.OnDrain("pool-close", func(ctx context.Context) error {
		record("pool-close")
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
	// Give the runner goroutine a moment to record its start.
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(events)
		mu.Unlock()
		if n >= 3 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := mgr.Drain(10 * time.Second); err != nil {
		t.Fatalf("drain: %v", err)
	}
	if mgr.Ready() || mgr.Claim() {
		t.Fatal("still ready/claiming after Drain")
	}
	mu.Lock()
	got := append([]string(nil), events...)
	mu.Unlock()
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
