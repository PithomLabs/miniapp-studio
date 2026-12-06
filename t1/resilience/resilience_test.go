package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestResilience_BreakerOpensAndHalfCloses(t *testing.T) {
	b := NewBreaker(BreakerConfig{Failures: 2, Cooldown: 50 * time.Millisecond})
	if !b.Allow() {
		t.Fatal("closed breaker must allow")
	}
	b.Fail()
	b.Fail() // threshold reached
	if b.Allow() {
		t.Fatal("open breaker must refuse")
	}
	if err := b.Do(context.Background(), func(context.Context) error { return nil }); !errors.Is(err, ErrBreakerOpen) {
		t.Fatalf("Do on open = %v, want ErrBreakerOpen", err)
	}
	time.Sleep(80 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("breaker must half-open after cooldown")
	}
	b.Success()
	if !b.Allow() {
		t.Fatal("breaker must close after half-open success")
	}
}

func TestResilience_BulkheadBoundsConcurrency(t *testing.T) {
	bh := NewBulkhead(2)
	release1, ok := bh.Acquire(context.Background())
	if !ok {
		t.Fatal("first acquire must succeed")
	}
	defer release1()
	release2, ok := bh.Acquire(context.Background())
	if !ok {
		t.Fatal("second acquire must succeed")
	}
	defer release2()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, ok := bh.Acquire(ctx); ok {
		t.Fatal("third acquire past capacity must fail")
	}
}

func TestResilience_Deadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	err := Run(ctx, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	if err := Run(context.Background(), func(context.Context) error { return nil }); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
}

func TestResilience_NoRetryAuthority(t *testing.T) {
	// Fence test: this package must not retry. A failing op passed
	// through every helper runs EXACTLY once.
	calls := 0
	op := func(context.Context) error { calls++; return errTestBoom }
	b := NewBreaker(BreakerConfig{Failures: 10, Cooldown: time.Second})
	_ = b.Do(context.Background(), op)
	if err := Run(context.Background(), op); !errors.Is(err, errTestBoom) {
		t.Fatalf("err = %v", err)
	}
	if calls != 2 {
		t.Fatalf("op ran %d times, want exactly 2 (one per helper, zero retries)", calls)
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestBoom = testErr("boom")
