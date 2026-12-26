package minirun

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
)

// blockingBeginDecider wraps a real decider and pauses only the first
// BeginAttemptAtomic call. The second (new owner) proceeds, giving a
// deterministic stale-owner interleaving with no sleeps.
type blockingBeginDecider struct {
	decider AtomicEffectDecider
	binder  AtomicEffectBinder
	sender  AtomicEffectSender

	mu      sync.Mutex
	started bool
	entered chan struct{}
	release chan struct{}
}

func newBlockingBeginDecider(base AtomicEffectDecider) *blockingBeginDecider {
	return &blockingBeginDecider{
		decider: base,
		binder:  base.(AtomicEffectBinder),
		sender:  base.(AtomicEffectSender),
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (b *blockingBeginDecider) DecideAtomic(ctx context.Context, d AtomicDecision) error {
	return b.decider.DecideAtomic(ctx, d)
}

func (b *blockingBeginDecider) BeginAttemptAtomic(ctx context.Context, op Key, generation int64) (journal.Attempt, error) {
	b.mu.Lock()
	first := !b.started
	if first {
		b.started = true
	}
	b.mu.Unlock()
	if first {
		close(b.entered)
		<-b.release
	}
	return b.binder.BeginAttemptAtomic(ctx, op, generation)
}

func (b *blockingBeginDecider) WithSendPermit(ctx context.Context, op Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	return b.sender.WithSendPermit(ctx, op, generation, lease, fn)
}

func TestStaleOwnerCannotBeginPending(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	blocking := newBlockingBeginDecider(s.Atomic)
	s.Atomic = blocking
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "g01", Key: "stale-begin"}

	var aCalls, bCalls atomic.Int64
	aDone := make(chan error, 1)
	go func() {
		aDone <- DoEffect(ctx, s, bugCSpec(op), func(AttemptCtx) (string, string, error) {
			aCalls.Add(1)
			return journal.StateConfirmed, "a", nil
		})
	}()
	<-blocking.entered

	// A is paused before its fenced begin. Let A's lease expire so B can
	// adopt the same operation and complete it.
	now = now.Add(2 * time.Hour)
	bDone := make(chan error, 1)
	go func() {
		bDone <- DoEffect(ctx, s, bugCSpec(op), func(AttemptCtx) (string, string, error) {
			bCalls.Add(1)
			return journal.StateConfirmed, "b", nil
		})
	}()
	select {
	case err := <-bDone:
		if err != nil {
			t.Fatalf("B DoEffect: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("B did not proceed to adopt the expired claim")
	}

	close(blocking.release)
	if err := <-aDone; err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("stale A err = %v, want ErrFenced", err)
	}
	if got := aCalls.Load(); got != 0 {
		t.Fatalf("stale A attempt calls = %d, want 0", got)
	}
	if got := bCalls.Load(); got != 1 {
		t.Fatalf("B attempt calls = %d, want 1", got)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed || eff.Attempts != 1 {
		t.Fatalf("journal = %+v err=%v, want CONFIRMED attempts=1", eff, err)
	}
	kout, err := s.Idempotency.Lookup(ctx, opClaimKey(op))
	if err != nil || kout.Generation != 2 {
		t.Fatalf("K6 = %+v err=%v, want generation 2", kout, err)
	}
}

func TestStaleOwnerCannotResumeAttempting(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "g01", Key: "stale-resume"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.BeginAttempt(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	adopted, err := s.Idempotency.Adopt(ctx, kkey, time.Minute)
	if err != nil || adopted.Generation != 2 {
		t.Fatalf("adopt = %+v err=%v, want generation 2", adopted, err)
	}

	var calls atomic.Int64
	err = AdoptAndDecideOwned(ctx, s, bugCSpec(op), s.Authz, 1,
		idempotency.Outcome{Generation: 1, LeaseUntil: now.Add(time.Minute)},
		func(AttemptCtx) (string, string, error) {
			calls.Add(1)
			return journal.StateConfirmed, "stale", nil
		})
	if err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("stale AdoptAndDecideOwned err = %v, want ErrFenced", err)
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("stale outcome calls = %d, want 0", got)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateAttempting || eff.Attempts != 1 {
		t.Fatalf("journal = %+v err=%v, want ATTEMPTING attempts=1", eff, err)
	}
	for _, ev := range s.Audit.(*audit.Memory).Events() {
		if ev.Action == "effect.adopted" {
			t.Fatalf("stale owner emitted adoption audit: %+v", ev)
		}
	}
}

func TestStaleOwnerCannotFinalizeAfterTakeover(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "g01", Key: "stale-finalize"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.BeginAttempt(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	if _, err := s.Idempotency.Adopt(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	err := s.Atomic.DecideAtomic(ctx, AtomicDecision{
		Op: op, Attempt: 1, Outcome: journal.StateConfirmed, Evidence: "stale",
		FenceGeneration: 1, Actor: "stale",
	})
	if err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("stale DecideAtomic err = %v, want ErrFenced", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateAttempting || eff.Attempts != 1 {
		t.Fatalf("journal = %+v err=%v, want ATTEMPTING attempts=1", eff, err)
	}
}

func TestPendingBeginCanceledDuringTransfer(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	blocking := newBlockingBeginDecider(s.Atomic)
	s.Atomic = blocking
	ctx, cancel := context.WithCancel(context.Background())
	op := Key{Tenant: "t", Namespace: "g01", Key: "cancel-begin"}

	var attemptCalls, providerCalls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerCalls.Add(1)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	done := make(chan error, 1)
	go func() {
		done <- DoEffect(ctx, s, bugCSpec(op), func(actx AttemptCtx) (string, string, error) {
			attemptCalls.Add(1)
			if _, err := actx.HTTP().Do(actx, HTTPRequest{Method: http.MethodPost, URL: srv.URL}); err != nil {
				return "", "", err
			}
			return journal.StateConfirmed, "a", nil
		})
	}()
	<-blocking.entered
	cancel()
	close(blocking.release)
	err := <-done
	if err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("canceled A err = %v, want ErrFenced stand-down", err)
	}
	if got := providerCalls.Load(); got != 0 {
		t.Fatalf("canceled A provider calls = %d, want 0", got)
	}
	eff, lerr := s.Journal.Lookup(context.Background(), op)
	if lerr != nil || eff.State == journal.StateConfirmed || eff.State == journal.StateFailed || eff.State == journal.StateUnknown {
		t.Fatalf("journal = %+v err=%v, want non-terminal recoverable state", eff, lerr)
	}
	// Recovery remains possible past lease expiry.
	now = now.Add(2 * time.Hour)
	if err := DoEffect(context.Background(), s, bugCSpec(op), bugCAttempt); err != nil {
		t.Fatalf("recovery after cancellation: %v", err)
	}
	if got := attemptCalls.Load(); got != 1 {
		t.Fatalf("attempt calls before recovery = %d, want 1", got)
	}
}

type permitCommitFailDecider struct {
	AtomicEffectDecider
	AtomicEffectBinder
	AtomicEffectSender
}

func (d *permitCommitFailDecider) WithSendPermit(ctx context.Context, op Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	if err := d.AtomicEffectSender.WithSendPermit(ctx, op, generation, lease, fn); err != nil {
		return err
	}
	return errors.New("injected permit commit failure after provider call")
}

func TestNativeHTTPPermitCommitFailureIsAmbiguous(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	base := s.Atomic
	s.Atomic = &permitCommitFailDecider{
		AtomicEffectDecider: base,
		AtomicEffectBinder:  base.(AtomicEffectBinder),
		AtomicEffectSender:  base.(AtomicEffectSender),
	}
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	op := Key{Tenant: "t", Namespace: "g01", Key: "native-permit-commit"}
	err := DoEffect(context.Background(), s, bugCSpec(op), func(actx AttemptCtx) (string, string, error) {
		if _, err := actx.HTTP().Do(actx, HTTPRequest{Method: http.MethodPost, URL: srv.URL}); err != nil {
			return "", "", err
		}
		return journal.StateConfirmed, "ok", nil
	})
	var unknown *EffectUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v (%T), want EffectUnknownError", err, err)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("provider hits = %d, want 1", got)
	}
	eff, lerr := s.Journal.Lookup(context.Background(), op)
	if lerr != nil || eff.State != journal.StateUnknown {
		t.Fatalf("journal = %+v err=%v, want UNKNOWN", eff, lerr)
	}
}

func TestDirectWithSendPermitCommitFailureIsAmbiguous(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	base := s.Atomic
	s.Atomic = &permitCommitFailDecider{
		AtomicEffectDecider: base,
		AtomicEffectBinder:  base.(AtomicEffectBinder),
		AtomicEffectSender:  base.(AtomicEffectSender),
	}
	op := Key{Tenant: "t", Namespace: "g01", Key: "direct-permit-commit"}
	err := DoEffect(context.Background(), s, bugCSpec(op), func(actx AttemptCtx) (string, string, error) {
		if err := actx.WithSendPermit(actx, func(context.Context) error { return nil }); err != nil {
			return "", "", err
		}
		return journal.StateConfirmed, "ok", nil
	})
	var unknown *EffectUnknownError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v (%T), want EffectUnknownError", err, err)
	}
	eff, lerr := s.Journal.Lookup(context.Background(), op)
	if lerr != nil || eff.State != journal.StateUnknown {
		t.Fatalf("journal = %+v err=%v, want UNKNOWN", eff, lerr)
	}
}

func TestMemorySendPermitRefreshesLeaseAndRefusesExpired(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "g01", Key: "send-permit"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	sender := s.Atomic.(AtomicEffectSender)
	if err := sender.WithSendPermit(ctx, op, 1, time.Minute, func(context.Context) error {
		now = now.Add(2 * time.Hour) // the callback outlives the old lease
		return nil
	}); err != nil {
		t.Fatalf("WithSendPermit: %v", err)
	}
	held, err := s.Idempotency.Lookup(ctx, kkey)
	if err != nil {
		t.Fatal(err)
	}
	if held.Generation != 1 || !held.LeaseUntil.After(now) {
		t.Fatalf("permit did not refresh lease: %+v now=%v", held, now)
	}
	if _, err := s.Idempotency.Adopt(ctx, kkey, time.Minute); !errors.Is(err, idempotency.ErrLeaseHeld) {
		t.Fatalf("post-permit Adopt err = %v, want ErrLeaseHeld", err)
	}

	now = now.Add(2 * time.Hour)
	err = sender.WithSendPermit(ctx, op, 1, time.Minute, func(context.Context) error {
		t.Fatal("expired lease reached permit callback")
		return nil
	})
	if err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("expired WithSendPermit err = %v, want ErrFenced", err)
	}
}
