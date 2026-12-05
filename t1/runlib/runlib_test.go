package runlib

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunlib_FirstWins(t *testing.T) {
	// Deterministic: fast completes while slow blocks; First
	// returns fast's result and cancels slow's ctx.
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- First(context.Background(),
			func(ctx context.Context) error {
				select {
				case <-release:
					return errTestBoom
				case <-ctx.Done():
					return ctx.Err()
				}
			},
			func(ctx context.Context) error { return nil })
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("First = %v, want nil (fast wins)", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("First hung")
	}
	close(release)
}

func TestRunlib_FirstCancelsSiblings(t *testing.T) {
	sawCancel := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		done <- First(context.Background(),
			func(ctx context.Context) error { <-ctx.Done(); sawCancel <- struct{}{}; return ctx.Err() },
			func(ctx context.Context) error { return errTestBoom })
	}()
	select {
	case err := <-done:
		if !errors.Is(err, errTestBoom) {
			t.Fatalf("First = %v, want boom (first-completed wins)", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("First hung")
	}
	select {
	case <-sawCancel:
	case <-time.After(5 * time.Second):
		t.Fatal("sibling ctx never canceled (goroutine leak)")
	}
}

func TestRunlib_AllOrderedAndBounded(t *testing.T) {
	mkop := func(err error) Op {
		return func(ctx context.Context) error { return err }
	}
	errs := All(context.Background(), 10, mkop(nil), mkop(errTestBoom), mkop(nil))
	if len(errs) != 3 || errs[0] != nil || !errors.Is(errs[1], errTestBoom) || errs[2] != nil {
		t.Fatalf("All = %v, want results in input order", errs)
	}
}

func TestRunlib_AllRespectsBound(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	mkop := func() Op {
		return func(ctx context.Context) error {
			started <- struct{}{}
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	done := make(chan []error, 1)
	go func() { done <- All(context.Background(), 2, mkop(), mkop(), mkop(), mkop()) }()
	// Exactly 2 start; the rest wait for the bound.
	<-started
	<-started
	select {
	case <-started:
		t.Fatal("bound violated: 3rd op started with limit 2")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	select {
	case errs := <-done:
		for _, err := range errs {
			if err != nil {
				t.Fatalf("err = %v", err)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("All hung")
	}
}

func TestRunlib_Backoff(t *testing.T) {
	cases := []struct {
		attempt int
		base    time.Duration
		max     time.Duration
		want    time.Duration
	}{
		{0, 100 * time.Millisecond, time.Second, 100 * time.Millisecond},
		{1, 100 * time.Millisecond, time.Second, 200 * time.Millisecond},
		{3, 100 * time.Millisecond, time.Second, 800 * time.Millisecond},
		{10, 100 * time.Millisecond, time.Second, time.Second}, // capped
		{-1, 100 * time.Millisecond, time.Second, 100 * time.Millisecond},
	}
	for _, c := range cases {
		if got := Backoff(c.attempt, c.base, c.max); got != c.want {
			t.Fatalf("Backoff(%d) = %v, want %v", c.attempt, got, c.want)
		}
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestBoom = testErr("boom")
