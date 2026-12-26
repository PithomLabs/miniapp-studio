package pgstore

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
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

// BUG-C PG RED tests: same invariant as the memory legs, pinned
// against the real adapter with SQL-expired leases (deterministic —
// no sleeps, no wall-clock races). Skips honestly without a DSN.

func pendingAdoptSpec(op minirun.Key) minirun.EffectSpec {
	return minirun.EffectSpec{
		Op: op, Perm: authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"},
		Actor: "op", Lease: time.Minute,
	}
}

func pendingAdoptAttempt(minirun.AttemptCtx) (string, string, error) {
	return journal.StateConfirmed, "ok", nil
}

func expireK6(t *testing.T, st *Store, k idempotency.Key) {
	t.Helper()
	tag, err := st.pool.Exec(context.Background(),
		`UPDATE kernel_idempotency SET lease_until = now() - make_interval(secs => 60)
		  WHERE tenant = $1 AND namespace = $2 AND key = $3`,
		k.Tenant, k.Namespace, k.Key)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("expire: tag=%v err=%v", tag, err)
	}
}

func opKKey(op minirun.Key) idempotency.Key {
	return idempotency.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}
}

func TestPendingAdoptPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-1"}
	if _, _, err := s.Idempotency.Claim(ctx, opKKey(op), time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, opKKey(op))
	if err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt); err != nil {
		t.Fatalf("PENDING+expired DoEffect err=%v, want nil", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed {
		t.Fatalf("PENDING+expired state=%+v err=%v, want Confirmed", eff, err)
	}
}

func TestNoRowAdoptPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "norow-1"}
	if _, _, err := s.Idempotency.Claim(ctx, opKKey(op), time.Minute); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, opKKey(op))
	if err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt); err != nil {
		t.Fatalf("NOROW+expired DoEffect err=%v, want nil", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed {
		t.Fatalf("NOROW+expired state=%+v err=%v, want Confirmed", eff, err)
	}
}

func TestPendingLiveLeasePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-live"}
	if _, _, err := s.Idempotency.Claim(ctx, opKKey(op), time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt)
	var inProgress *minirun.EffectInProgressError
	if !errors.As(err, &inProgress) {
		t.Fatalf("PENDING+live err=%v (%T), want EffectInProgressError", err, err)
	}
}

// TestPendingConcurrentAdoptersPostgres pins single-winner adoption
// on the real adapter: exactly one attempt execution, exactly one K6
// adoption (gen 2), terminal Confirmed; losers see nil (replay) or
// InProgress. Counts only — deterministic under any schedule.
func TestPendingConcurrentAdoptersPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-race"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, kkey)
	const racers = 4
	var attempts atomic.Int64
	errs := make([]error, racers)
	var wg sync.WaitGroup
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			errs[n] = minirun.DoEffect(ctx, s, pendingAdoptSpec(op), func(minirun.AttemptCtx) (string, string, error) {
				attempts.Add(1)
				return journal.StateConfirmed, "ok", nil
			})
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err == nil {
			continue
		}
		var inProgress *minirun.EffectInProgressError
		if !errors.As(err, &inProgress) {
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

// TestPendingZombieFencedPostgres pins that a stale generation
// cannot proceed after adoption on the real adapter.
func TestPendingZombieFencedPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-zombie"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, kkey)
	if err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt); err != nil {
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

// flipAtomic flips a hook when the fenced BeginAttemptAtomic commits.
type flipAtomic struct {
	*Store
	onBegin func()
}

func (w *flipAtomic) BeginAttemptAtomic(ctx context.Context, op minirun.Key, generation int64) (journal.Attempt, error) {
	att, err := w.Store.BeginAttemptAtomic(ctx, op, generation)
	if err == nil && w.onBegin != nil {
		w.onBegin()
	}
	return att, err
}

// TestPendingAdoptAuthzRecheckPostgres pins revocation between begin
// and decide on the real adapter: deny and record nothing.
func TestPendingAdoptAuthzRecheckPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	revoked := errors.New("revoked mid-run")
	fp := &flipPolicy{revoke: revoked}
	s.Authz = fp
	inner := s.Journal
	s.Atomic = &flipAtomic{Store: st, onBegin: func() { fp.deny.Store(true) }}
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-revoke"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, kkey)
	err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt)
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

// TestPendingNonzeroAttemptsFailClosedPostgres pins mandate condition
// 1: PENDING with Attempts>0 (unreachable via API — constructed by
// direct SQL) fails closed as InProgress and writes nothing (no
// adopt, no second Begin).
func TestPendingNonzeroAttemptsFailClosedPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "bugc-pg", Key: "pending-nonzero"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.BeginAttempt(ctx, op); err != nil {
		t.Fatal(err)
	}
	// Corrupt the state back to PENDING with an orphan attempt row
	// (simulates the impossible shape — unreachable via API).
	if _, err := st.pool.Exec(ctx,
		`UPDATE kernel_effects SET state = 'PENDING' WHERE tenant = $1 AND namespace = $2 AND op = $3`,
		op.Tenant, op.Namespace, op.Key); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, kkey)
	err := minirun.DoEffect(ctx, s, pendingAdoptSpec(op), pendingAdoptAttempt)
	var inProgress *minirun.EffectInProgressError
	if !errors.As(err, &inProgress) {
		t.Fatalf("err=%v (%T), want fail-closed InProgress", err, err)
	}
	kout, kerr := s.Idempotency.Lookup(ctx, kkey)
	if kerr != nil {
		t.Fatal(kerr)
	}
	if kout.Generation != 1 {
		t.Fatalf("k6 gen=%d, want 1 (no adopt on fail-closed)", kout.Generation)
	}
	eff, lerr := s.Journal.Lookup(ctx, op)
	if lerr != nil || eff.State != journal.StatePending {
		t.Fatalf("state=%+v err=%v, want untouched PENDING", eff, lerr)
	}
}
