package lifecycle

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestLifecycle_StarterOrdering(t *testing.T) {
	var order []string
	m := NewManager()
	m.OnStart("db", func(ctx context.Context) error { order = append(order, "db"); return nil })
	m.OnStart("http", func(ctx context.Context) error { order = append(order, "http"); return nil })
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[0] != "db" || order[1] != "http" {
		t.Fatalf("start order = %v", order)
	}
	if !m.Ready() {
		t.Fatal("must be Ready after successful Start")
	}
}

func TestLifecycle_StartFailureStopsChain(t *testing.T) {
	m := NewManager()
	m.OnStart("bad", func(ctx context.Context) error { return errTestBoom })
	ran := false
	m.OnStart("never", func(ctx context.Context) error { ran = true; return nil })
	if err := m.Start(context.Background()); err == nil {
		t.Fatal("failing starter must fail Start")
	}
	if ran {
		t.Fatal("chain must stop at first failure")
	}
	if m.Ready() {
		t.Fatal("must not be Ready after failed Start")
	}
}

func TestLifecycle_Drain(t *testing.T) {
	m := NewManager()
	var inFlight atomic.Int32
	var drained atomic.Bool
	m.OnStart("ok", func(ctx context.Context) error { return nil })
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.OnDrain("flush", func(ctx context.Context) error {
		inFlight.Add(1)
		defer inFlight.Add(-1)
		drained.Store(true)
		return nil
	})
	// Drain with generous bound completes; further claims refused.
	done := make(chan error, 1)
	go func() { done <- m.Drain(5 * time.Second) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("drain = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("drain hung")
	}
	if !drained.Load() {
		t.Fatal("drain hook never ran")
	}
	if m.Ready() {
		t.Fatal("must not be Ready after Drain")
	}
	if m.Claim() {
		t.Fatal("claims must be refused after Drain starts")
	}
}

func TestLifecycle_DrainBounded(t *testing.T) {
	m := NewManager()
	m.OnStart("ok", func(ctx context.Context) error { return nil })
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.OnDrain("flush", func(ctx context.Context) error {
		<-ctx.Done() // ignores shutdown until bound fires
		return nil
	})
	start := time.Now()
	_ = m.Drain(100 * time.Millisecond)
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("drain took %v with 100ms bound", elapsed)
	}
}

func TestLifecycle_ClaimBeforeStart(t *testing.T) {
	m := NewManager()
	if m.Claim() {
		t.Fatal("claims before Start must be refused")
	}
	if m.Ready() {
		t.Fatal("must not be Ready before Start")
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestBoom = testErr("boom")
