package minirun

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
)

// BUG-C RED tests: PENDING journal (or missing row) + expired K6 must
// adopt-and-run (Attempts:0 proves nothing ever executed — adoption
// cannot double-fire). Live leases must keep reporting InProgress
// (genuine in-flight duplicate — never steal a live owner). Manual
// clock: zero sleeps, fully deterministic.

func bugCStores(now *time.Time) *Stores {
	s := MemoryStores()
	s.Idempotency = idempotency.NewMemoryWithClock(func() time.Time { return *now })
	s.Authz = authz.NewStaticPolicy([]authz.Grant{{Subject: "u", Object: "o", Operation: "op"}})
	return s
}

func bugCSpec(op Key) EffectSpec {
	return EffectSpec{
		Op: op, Perm: authz.Permission{Subject: "u", Object: "o", Operation: "op"},
		Actor: "a", Lease: time.Minute,
	}
}

func bugCAttempt(AttemptCtx) (string, string, error) { return journal.StateConfirmed, "ok", nil }

func TestPendingAdoptExpired(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "pending-1"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour) // K6 expired; winner dead
	if err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt); err != nil {
		t.Fatalf("PENDING+expired DoEffect err=%v, want nil (adopt-and-run)", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed {
		t.Fatalf("PENDING+expired state=%+v err=%v, want Confirmed", eff, err)
	}
}

func TestNoRowAdoptExpired(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "norow-1"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	// No Open: crash between K6-claim and journal Open.
	now = now.Add(2 * time.Hour)
	if err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt); err != nil {
		t.Fatalf("NOROW+expired DoEffect err=%v, want nil (adopt-and-run)", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed {
		t.Fatalf("NOROW+expired state=%+v err=%v, want Confirmed", eff, err)
	}
}

func TestPendingLiveLeaseInProgress(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "pending-live"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	// Lease live: genuine in-flight winner — never steal.
	err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt)
	var inProgress *EffectInProgressError
	if !errors.As(err, &inProgress) {
		t.Fatalf("PENDING+live err=%v (%T), want EffectInProgressError", err, err)
	}
}

func TestNoRowLiveLeaseInProgress(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "norow-live"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt)
	var inProgress *EffectInProgressError
	if !errors.As(err, &inProgress) {
		t.Fatalf("NOROW+live err=%v (%T), want EffectInProgressError", err, err)
	}
}

// TestPendingConcurrentAdopters pins single-winner adoption: N
// racers on one expired PENDING op produce exactly one Confirmed
// outcome, exactly one attempt execution, and N-1 InProgress.
// Counts only — deterministic under any schedule.
func TestPendingConcurrentAdopters(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "pending-race"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	const racers = 8
	var attempts atomic.Int64
	errs := make([]error, racers)
	var wg sync.WaitGroup
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			errs[n] = DoEffect(ctx, s, bugCSpec(op), func(AttemptCtx) (string, string, error) {
				attempts.Add(1)
				return journal.StateConfirmed, "ok", nil
			})
		}(i)
	}
	wg.Wait()
	// Every racer sees nil (won, or replayed the winner's terminal
	// outcome) or InProgress (lost to the live winner) — the split
	// is schedule-dependent; the invariants below are not.
	for _, err := range errs {
		if err == nil {
			continue
		}
		var ip *EffectInProgressError
		if !errors.As(err, &ip) {
			t.Fatalf("racer err=%v (%T), want nil or InProgress", err, err)
		}
	}
	if n := attempts.Load(); n != 1 {
		t.Fatalf("attempt executions=%d, want exactly 1", n)
	}
	kout, err := s.Idempotency.Lookup(ctx, kkey)
	if err != nil || kout.Generation != 2 {
		t.Fatalf("k6=%+v err=%v, want exactly one adoption (gen 2)", kout, err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed {
		t.Fatalf("state=%+v err=%v, want Confirmed", eff, err)
	}
}

// TestPendingZombieFenced pins that a stale generation cannot
// proceed after adoption: the pre-adopt fence rejects.
func TestPendingZombieFenced(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "pending-zombie"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	if err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt); err != nil {
		t.Fatalf("adopt err=%v, want nil", err)
	}
	if err := idempotency.NewFence(s.Idempotency, kkey, 1).Check(ctx); err == nil {
		t.Fatal("stale gen-1 fence Check passed, want rejection")
	}
}

// flipPolicy denies once flipped (mid-run revocation drill).
type flipPolicy struct {
	deny   atomic.Bool
	revoke error
}

func (p *flipPolicy) Allows(_ context.Context, _ authz.Permission) (bool, error) {
	if p.deny.Load() {
		return false, p.revoke
	}
	return true, nil
}

// flipJournal flips a hook when BeginAttempt commits.
type flipJournal struct {
	journal.Store
	onBegin func()
}

func (w flipJournal) BeginAttempt(ctx context.Context, k journal.Key) (journal.Attempt, error) {
	att, err := w.Store.BeginAttempt(ctx, k)
	if err == nil && w.onBegin != nil {
		w.onBegin()
	}
	return att, err
}

// TestPendingAdoptAuthzRecheck pins revocation between begin and
// decide: the adopted winner must deny and record nothing.
func TestPendingAdoptAuthzRecheck(t *testing.T) {
	now := time.Now().UTC()
	s := bugCStores(&now)
	revoked := errors.New("revoked mid-run")
	fp := &flipPolicy{revoke: revoked}
	s.Authz = fp
	inner := s.Journal
	s.Journal = flipJournal{Store: inner, onBegin: func() { fp.deny.Store(true) }}
	ctx := context.Background()
	op := Key{Tenant: "t", Namespace: "n", Key: "pending-revoke"}
	kkey := opClaimKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	err := DoEffect(ctx, s, bugCSpec(op), bugCAttempt)
	if !errors.Is(err, revoked) {
		t.Fatalf("err=%v, want revocation denial", err)
	}
	eff, lerr := inner.Lookup(ctx, op)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if eff.State == journal.StateConfirmed || eff.State == journal.StateFailed || eff.State == journal.StateUnknown {
		t.Fatalf("state=%s: revoked winner recorded a terminal outcome", eff.State)
	}
	kout, kerr := s.Idempotency.Lookup(ctx, kkey)
	if kerr != nil {
		t.Fatal(kerr)
	}
	if kout.Completed || kout.Failed {
		t.Fatalf("k6=%+v: revoked winner decided the claim", kout)
	}
}
