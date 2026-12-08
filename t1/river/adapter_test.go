package river

// Adapter tests (RT2). RED-first: construction validation, config building,
// enqueue rejection paths. Success paths need live River (RT5).

import (
	"context"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/t1/durable"
	"github.com/jackc/pgx/v5/pgxpool"
	riverqueue "github.com/riverqueue/river"
)

type goodArgs struct {
	TenantArgs
	Name string
}

func (goodArgs) Kind() string { return "test-good" }

type bareArgs struct {
	Name string
}

func (bareArgs) Kind() string { return "test-bare" }

func lazyPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://u:p@unroutable.invalid:5432/x?sslmode=verify-full")
	if err != nil {
		t.Fatalf("lazy pool build: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func validAdapterConfig() Config {
	return Config{
		Queues:   map[string]riverqueue.QueueConfig{"default": {MaxWorkers: 1}},
		Workers:  riverqueue.NewWorkers(),
		Auth:     fakeAuth{},
		Claims:   idempotency.NewMemory(),
		LeaseTTL: time.Minute,
	}
}

func TestNewRunner_Validates(t *testing.T) {
	pool := lazyPool(t)
	if _, err := NewRunner(nil, validAdapterConfig()); err == nil {
		t.Error("nil pool must fail")
	}
	bad := validAdapterConfig()
	bad.Workers = nil
	if _, err := NewRunner(pool, bad); err == nil {
		t.Error("nil workers must fail")
	}
	bad = validAdapterConfig()
	bad.Queues = nil
	if _, err := NewRunner(pool, bad); err == nil {
		t.Error("empty queues must fail")
	}
	bad = validAdapterConfig()
	bad.Auth = nil
	if _, err := NewRunner(pool, bad); err == nil {
		t.Error("nil auth must fail")
	}
	r, err := NewRunner(pool, validAdapterConfig())
	if err != nil {
		t.Fatalf("valid config must construct: %v", err)
	}
	if r.Client() == nil {
		t.Error("constructed runner must expose a client")
	}
}

func TestBuildRiverConfig_WiresMiddleware(t *testing.T) {
	mw, err := NewFencingMiddleware(FencingConfig{
		Auth: fakeAuth{}, Claims: idempotency.NewMemory(), LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	acfg := validAdapterConfig()
	acfg.Periodic = []*riverqueue.PeriodicJob{riverqueue.NewPeriodicJob(
		riverqueue.PeriodicInterval(time.Hour),
		func() (riverqueue.JobArgs, *riverqueue.InsertOpts) { return &goodArgs{}, nil },
		&riverqueue.PeriodicJobOpts{RunOnStart: false},
	)}
	cfg := buildRiverConfig(acfg, mw)
	if len(cfg.Middleware) != 1 {
		t.Fatalf("exactly the fencing middleware must be wired: %+v", cfg.Middleware)
	}
	if _, ok := cfg.Middleware[0].(*FencingMiddleware); !ok {
		t.Errorf("wired middleware must be *FencingMiddleware: %T", cfg.Middleware[0])
	}
	if _, ok := cfg.Queues["default"]; !ok {
		t.Error("queues must pass through")
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Errorf("periodic jobs must pass through: %+v", cfg.PeriodicJobs)
	}
}

func TestBuildRiverConfig_MaxAttempts(t *testing.T) {
	// F2: the attempt budget is configured, not a comment. Default must
	// exceed the durable budget with headroom for River-only burns.
	mw, err := NewFencingMiddleware(FencingConfig{
		Auth: fakeAuth{}, Claims: idempotency.NewMemory(), LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	def := buildRiverConfig(validAdapterConfig(), mw)
	if def.MaxAttempts != DefaultClientMaxAttempts {
		t.Errorf("zero MaxAttempts must take the default, got %d", def.MaxAttempts)
	}
	if DefaultClientMaxAttempts <= durable.DefaultMaxAttempts {
		t.Errorf("client default %d must exceed durable %d with headroom",
			DefaultClientMaxAttempts, durable.DefaultMaxAttempts)
	}
	custom := validAdapterConfig()
	custom.MaxAttempts = 100
	if got := buildRiverConfig(custom, mw).MaxAttempts; got != 100 {
		t.Errorf("explicit MaxAttempts must pass through, got %d", got)
	}
}

func TestEnqueue_RejectsBeforeTouchingClient(t *testing.T) {
	ctx := context.Background()
	auth := fakeAuth{deny: map[string]bool{"evil": true}}
	// Nil client throughout: any dereference panics, proving order.
	if _, err := Enqueue(ctx, nil, auth, "", &goodArgs{}, nil); err == nil {
		t.Error("empty tenant must fail")
	}
	if _, err := Enqueue(ctx, nil, auth, "evil", &goodArgs{}, nil); err == nil {
		t.Error("denied tenant must fail")
	}
	if _, err := Enqueue(ctx, nil, auth, "t", &bareArgs{}, nil); err == nil {
		t.Error("args without TenantArgs must fail")
	}
	if _, err := Enqueue(ctx, nil, auth, "t", goodArgs{}, nil); err == nil {
		t.Error("non-pointer args must fail (setter unreachable)")
	}
}

func TestEnqueueTx_RejectsBeforeTouchingClient(t *testing.T) {
	ctx := context.Background()
	auth := fakeAuth{}
	if _, err := EnqueueTx(ctx, nil, nil, auth, "", &goodArgs{}, nil); err == nil {
		t.Error("empty tenant must fail")
	}
	if _, err := EnqueueTx(ctx, nil, nil, auth, "t", &bareArgs{}, nil); err == nil {
		t.Error("args without TenantArgs must fail")
	}
}
