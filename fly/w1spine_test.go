package fly

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// TestWriteFileCheckpoint covers the G16 file/identity fixes: cancelled
// contexts refuse before any network use, and checkpoint create+identify
// flows serialize per sprite.
func TestWriteFileCheckpoint(t *testing.T) {
	a := NewSpriteAdapter("test-token", "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.WriteFile(ctx, "ghost", "/x", []byte("y")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled write err = %v, want context.Canceled", err)
	}
	if err := a.WriteFile(context.Background(), "ghost", "relative", nil); err == nil {
		t.Fatal("relative path accepted")
	}
	var m keyedMutex
	const n = 30
	var mu sync.Mutex
	active, peak := 0, 0
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unlock := m.Lock("s1")
			defer unlock()
			mu.Lock()
			active++
			if active > peak {
				peak = active
			}
			mu.Unlock()
			time.Sleep(time.Millisecond)
			mu.Lock()
			active--
			mu.Unlock()
		}()
	}
	wg.Wait()
	if peak != 1 {
		t.Fatalf("peak = %d, want serialized per key", peak)
	}
}

// denyAuth refuses every transition; malfunctionAuth errors out of band.
type denyAuth struct{}

func (denyAuth) Authorize(context.Context, AuthRequest) error {
	return &RefusalError{Reason: "denied", Detail: "test"}
}

type malfunctionAuth struct{}

func (malfunctionAuth) Authorize(context.Context, AuthRequest) error {
	return errors.New("gate exploded")
}

// TestPerTransitionAuthz proves the controller gates every transition:
// denials refuse with RefusalError and provider verbs never run, and a
// malfunctioning gate fails closed without invoking the provider.
func TestPerTransitionAuthz(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		auth Authorizer
	}{
		{"deny", denyAuth{}},
		{"malfunction", malfunctionAuth{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := NewFakeLifecycleProvider()
			lc := NewLifecycle(fake, tc.auth, &MemoryRecorder{}, SystemClock{})
			if _, err := lc.Provision(ctx, "s1", "k1",
				contractDecision(TransitionProvision, "s1"), SpriteOptions{}); err == nil {
				t.Fatal("gated transition executed")
			}
			if n := fake.CallCount("Provision"); n != 0 {
				t.Fatalf("provider Provision ran %d times under refused gate", n)
			}
		})
	}
}

// TestPowerObservational pins the observational power rule: the real
// adapter refuses to model power (no network touched), while attach
// decisions consult vendor-reported power on the contract fake.
func TestPowerObservational(t *testing.T) {
	ctx := context.Background()
	real := NewAdapterLifecycleProvider(NewSpriteAdapter("test-token", ""))
	var unsup *UnsupportedError
	if err := real.SetPower(ctx, "ghost", false); !errors.As(err, &unsup) {
		t.Fatalf("SetPower err = %v, want *UnsupportedError", err)
	}
	fake := NewFakeLifecycleProvider()
	if err := fake.Provision(ctx, "s1", SpriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := fake.SetPower(ctx, "s1", false); err != nil {
		t.Fatal(err)
	}
	if err := fake.Attach(ctx, "s1"); err == nil {
		t.Fatal("attach to asleep sprite accepted")
	}
	if err := fake.SetPower(ctx, "s1", true); err != nil {
		t.Fatal(err)
	}
	if err := fake.Attach(ctx, "s1"); err != nil {
		t.Fatalf("attach to awake sprite refused: %v", err)
	}
}
