package pgstore

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

// blockingBeginPG pauses only the first BeginAttemptAtomic call so a second
// worker can adopt and run; the first worker then resumes stale. No sleeps
// decide the interleaving.
type blockingBeginPG struct {
	st *Store

	mu      sync.Mutex
	started bool
	entered chan struct{}
	release chan struct{}
}

func newBlockingBeginPG(st *Store) *blockingBeginPG {
	return &blockingBeginPG{st: st, entered: make(chan struct{}), release: make(chan struct{})}
}

func (b *blockingBeginPG) DecideAtomic(ctx context.Context, d minirun.AtomicDecision) error {
	return b.st.DecideAtomic(ctx, d)
}

func (b *blockingBeginPG) BeginAttemptAtomic(ctx context.Context, op minirun.Key, generation int64) (journal.Attempt, error) {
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
	return b.st.BeginAttemptAtomic(ctx, op, generation)
}

func (b *blockingBeginPG) WithSendPermit(ctx context.Context, op minirun.Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	return b.st.WithSendPermit(ctx, op, generation, lease, fn)
}

// pausePermitStore holds the exclusive advisory send permit, then pauses
// before invoking the caller's callback (audit/attempt). This proves takeover
// cannot slip into the check-to-callback window.
type pausePermitStore struct {
	*Store
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

func (p *pausePermitStore) WithSendPermit(ctx context.Context, op minirun.Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	return p.Store.WithSendPermit(ctx, op, generation, lease, func(pctx context.Context) error {
		p.once.Do(func() {
			close(p.entered)
			<-p.release
		})
		return fn(pctx)
	})
}

func TestStalePendingOwnerCannotBeginPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	blocking := newBlockingBeginPG(st)
	s.Atomic = blocking
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "stale-begin"}

	var aCalls, bCalls atomic.Int64
	aDone := make(chan error, 1)
	go func() {
		aDone <- minirun.DoEffect(ctx, s, pendingAdoptSpec(op), func(minirun.AttemptCtx) (string, string, error) {
			aCalls.Add(1)
			return journal.StateConfirmed, "a", nil
		})
	}()
	<-blocking.entered

	expireK6(t, st, opKKey(op))
	bDone := make(chan error, 1)
	go func() {
		bDone <- minirun.DoEffect(ctx, s, pendingAdoptSpec(op), func(minirun.AttemptCtx) (string, string, error) {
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
	kout, err := s.Idempotency.Lookup(ctx, opKKey(op))
	if err != nil || kout.Generation != 2 {
		t.Fatalf("K6 = %+v err=%v, want generation 2", kout, err)
	}
}

func TestTakeoverCannotRaceBetweenPermitAndCallbackPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	susp := &pausePermitStore{
		Store: st, entered: make(chan struct{}), release: make(chan struct{}),
	}
	s.Atomic = susp
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "permit-callback-gap"}
	released := false
	defer func() {
		if !released {
			close(susp.release)
		}
	}()

	var aCalls atomic.Int64
	aDone := make(chan error, 1)
	spec := pendingAdoptSpec(op)
	spec.Lease = 300 * time.Millisecond
	go func() {
		aDone <- minirun.DoEffect(ctx, s, spec, func(minirun.AttemptCtx) (string, string, error) {
			aCalls.Add(1)
			return journal.StateConfirmed, "a", nil
		})
	}()
	<-susp.entered // exclusive advisory send permit held, before callback
	time.Sleep(400 * time.Millisecond)

	adoptCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	_, err := st.Idempotency().Adopt(adoptCtx, opKKey(op), time.Minute)
	cancel()
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Adopt during ownership-to-callback window err = %v, want blocked", err)
	}
	close(susp.release)
	released = true
	if err := <-aDone; err != nil {
		t.Fatalf("A DoEffect: %v", err)
	}
	if got := aCalls.Load(); got != 1 {
		t.Fatalf("A attempts = %d, want 1", got)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed || eff.Attempts != 1 {
		t.Fatalf("journal = %+v err=%v, want CONFIRMED attempts=1", eff, err)
	}
}

func TestStaleAttemptingOwnerCannotResumePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "stale-resume"}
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
	expireK6(t, st, kkey)
	adopted, err := s.Idempotency.Adopt(ctx, kkey, time.Minute)
	if err != nil || adopted.Generation != 2 {
		t.Fatalf("adopt = %+v err=%v, want generation 2", adopted, err)
	}

	var calls atomic.Int64
	err = minirun.AdoptAndDecideOwned(ctx, s, pendingAdoptSpec(op), s.Authz, 1,
		idempotency.Outcome{Generation: 1, LeaseUntil: time.Now().Add(time.Minute)},
		func(minirun.AttemptCtx) (string, string, error) {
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
	var adoptedAudits int
	if err := st.pool.QueryRow(ctx,
		`SELECT count(*) FROM kernel_audit_events WHERE tenant=$1 AND action='effect.adopted'`,
		op.Tenant).Scan(&adoptedAudits); err != nil {
		t.Fatal(err)
	}
	if adoptedAudits != 0 {
		t.Fatalf("stale owner emitted %d adoption audits, want 0", adoptedAudits)
	}
}

func TestPendingBeginCanceledPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx, cancel := context.WithCancel(context.Background())
	s := pgRunnerStores(st)
	blocking := newBlockingBeginPG(st)
	s.Atomic = blocking
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "cancel-begin"}

	var calls atomic.Int64
	done := make(chan error, 1)
	go func() {
		done <- minirun.DoEffect(ctx, s, pendingAdoptSpec(op), func(minirun.AttemptCtx) (string, string, error) {
			calls.Add(1)
			return journal.StateConfirmed, "a", nil
		})
	}()
	<-blocking.entered
	cancel()
	close(blocking.release)
	err := <-done
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled A err = %v, want context.Canceled", err)
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("canceled A attempt calls = %d, want 0", got)
	}
	eff, lerr := s.Journal.Lookup(context.Background(), op)
	if lerr != nil || eff.State != journal.StatePending || eff.Attempts != 0 {
		t.Fatalf("journal = %+v err=%v, want untouched PENDING", eff, lerr)
	}
}

func TestStaleOwnerCannotAcquireSendPermitAfterTakeoverPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "stale-permit"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	expireK6(t, st, kkey)
	adopted, err := s.Idempotency.Adopt(ctx, kkey, time.Minute)
	if err != nil || adopted.Generation != 2 {
		t.Fatalf("adopt = %+v err=%v, want generation 2", adopted, err)
	}
	called := false
	if err := st.WithSendPermit(ctx, op, 1, time.Minute, func(context.Context) error {
		called = true
		return nil
	}); err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("stale send permit err = %v, want ErrFenced", err)
	}
	if called {
		t.Fatal("stale generation reached the provider callback")
	}
}

func TestBeginAttemptAtomicRollbackPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "rollback-begin"}
	kkey := opKKey(op)
	if _, _, err := s.Idempotency.Claim(ctx, kkey, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Journal.Open(ctx, op); err != nil {
		t.Fatal(err)
	}
	before, err := s.Idempotency.Lookup(ctx, kkey)
	if err != nil {
		t.Fatal(err)
	}
	rollbackCtx, cancelRollback := context.WithCancel(context.Background())
	boom := errors.New("injected failure after K5 writes")
	beforeBeginAttemptCommit = func() error {
		cancelRollback()
		return boom
	}
	var zeroAtt journal.Attempt
	_, err = st.BeginAttemptAtomic(rollbackCtx, op, before.Generation)
	beforeBeginAttemptCommit = nil
	if !errors.Is(err, boom) {
		t.Fatalf("BeginAttemptAtomic err = %v, want injected failure", err)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StatePending || eff.Attempts != 0 {
		t.Fatalf("journal after rollback = %+v err=%v, want PENDING attempts=0", eff, err)
	}
	after, err := s.Idempotency.Lookup(ctx, kkey)
	if err != nil {
		t.Fatal(err)
	}
	if after.Generation != before.Generation || after.Completed != before.Completed ||
		after.Failed != before.Failed || !after.LeaseUntil.Equal(before.LeaseUntil) {
		t.Fatalf("K6 changed across rollback: before=%+v after=%+v", before, after)
	}

	commitCtx, cancelCommit := context.WithCancel(context.Background())
	beforeBeginAttemptCommit = func() error {
		cancelCommit()
		return nil
	}
	att, err := st.BeginAttemptAtomic(commitCtx, op, before.Generation)
	beforeBeginAttemptCommit = nil
	if err != nil || att == zeroAtt || att.Number != 1 || att.State != journal.StateAttempting {
		t.Fatalf("retry BeginAttemptAtomic = %+v err=%v", att, err)
	}
	eff, err = s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateAttempting || eff.Attempts != 1 {
		t.Fatalf("journal after retry = %+v err=%v, want ATTEMPTING attempts=1", eff, err)
	}
}

func TestWithSendPermitBlocksTakeoverAndRefreshesLeasePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "send-permit"}
	kkey := opKKey(op)
	held, _, err := s.Idempotency.Claim(ctx, kkey, 200*time.Millisecond)
	if err != nil || !held {
		t.Fatalf("claim held=%v err=%v", held, err)
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- st.WithSendPermit(ctx, op, 1, time.Minute, func(context.Context) error {
			close(entered)
			<-release
			return nil
		})
	}()
	<-entered

	// The callback outlives the old 200ms lease. The advisory send permit
	// must still block a takeover attempt while the callback is running.
	time.Sleep(400 * time.Millisecond)
	adoptCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	_, err = st.Idempotency().Adopt(adoptCtx, kkey, time.Minute)
	cancel()
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Adopt during send permit err = %v, want context deadline while blocked", err)
	}
	mid, err := s.Idempotency.Lookup(ctx, kkey)
	if err != nil || mid.Generation != 1 {
		t.Fatalf("K6 during send permit = %+v err=%v, want generation 1", mid, err)
	}

	close(release)
	if err := <-done; err != nil {
		t.Fatalf("WithSendPermit: %v", err)
	}
	var refreshed bool
	if err := st.pool.QueryRow(ctx, `
SELECT lease_until > now() + make_interval(secs => 30)
FROM kernel_idempotency WHERE tenant = $1 AND namespace = $2 AND key = $3`,
		op.Tenant, op.Namespace, op.Key).Scan(&refreshed); err != nil {
		t.Fatal(err)
	}
	if !refreshed {
		t.Fatal("send permit did not refresh lease_until before releasing the lock")
	}
	if _, err := s.Idempotency.Adopt(ctx, kkey, time.Minute); !errors.Is(err, idempotency.ErrLeaseHeld) {
		t.Fatalf("Adopt immediately after permit err = %v, want ErrLeaseHeld", err)
	}
	if err := st.WithSendPermit(ctx, op, 999, time.Minute, func(context.Context) error {
		t.Fatal("stale generation reached permit callback")
		return nil
	}); err == nil || !errors.Is(err, idempotency.ErrFenced) {
		t.Fatalf("stale WithSendPermit err = %v, want ErrFenced", err)
	}
}

func TestSendPermitHeldBeyondLeaseThirdPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	ctx := context.Background()
	s := pgRunnerStores(st)
	op := minirun.Key{Tenant: "t", Namespace: "g01-pg", Key: "permit-long"}
	spec := pendingAdoptSpec(op)
	spec.Lease = 500 * time.Millisecond

	inPermit := make(chan struct{})
	release := make(chan struct{})
	aDone := make(chan error, 1)
	var aCalls atomic.Int64
	go func() {
		aDone <- minirun.DoEffect(ctx, s, spec, func(actx minirun.AttemptCtx) (string, string, error) {
			aCalls.Add(1)
			if err := actx.WithSendPermit(actx, func(pctx context.Context) error {
				close(inPermit)
				<-release
				return pctx.Err()
			}); err != nil {
				return "", "", err
			}
			return journal.StateConfirmed, "ok", nil
		})
	}()
	<-inPermit

	// Hold well past lease/3 and past the old 500ms lease. Healthy renewal
	// must keep the lease live while the send permit is held.
	time.Sleep(800 * time.Millisecond)
	var renewalHealthy bool
	if err := st.pool.QueryRow(ctx, `
SELECT lease_until > clock_timestamp()
FROM kernel_idempotency WHERE tenant = $1 AND namespace = $2 AND key = $3`,
		op.Tenant, op.Namespace, op.Key).Scan(&renewalHealthy); err != nil {
		t.Fatal(err)
	}
	if !renewalHealthy {
		t.Fatal("lease renewal did not keep the K6 lease alive while the send permit was held")
	}
	adoptCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	_, err := st.Idempotency().Adopt(adoptCtx, opKKey(op), time.Minute)
	cancel()
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Adopt during long send permit err = %v, want blocked", err)
	}
	select {
	case err := <-aDone:
		t.Fatalf("A ended early while permit held: %v", err)
	default:
	}

	close(release)
	if err := <-aDone; err != nil {
		t.Fatalf("A DoEffect: %v", err)
	}
	if got := aCalls.Load(); got != 1 {
		t.Fatalf("A attempts = %d, want 1", got)
	}
	eff, err := s.Journal.Lookup(ctx, op)
	if err != nil || eff.State != journal.StateConfirmed || eff.Attempts != 1 {
		t.Fatalf("journal = %+v err=%v, want CONFIRMED attempts=1", eff, err)
	}
	kout, err := s.Idempotency.Lookup(ctx, opKKey(op))
	if err != nil || kout.Generation != 1 {
		t.Fatalf("K6 = %+v err=%v, want generation 1", kout, err)
	}
	var leaseFresh bool
	if err := st.pool.QueryRow(ctx, `
SELECT lease_until > clock_timestamp()
FROM kernel_idempotency WHERE tenant = $1 AND namespace = $2 AND key = $3`,
		op.Tenant, op.Namespace, op.Key).Scan(&leaseFresh); err != nil {
		t.Fatal(err)
	}
	if !leaseFresh {
		t.Fatal("long send permit committed an already-expired lease (must use current DB time)")
	}
	if _, err := st.Idempotency().Adopt(ctx, opKKey(op), time.Minute); !errors.Is(err, idempotency.ErrLeaseHeld) {
		t.Fatalf("Adopt immediately after A completion err = %v, want ErrLeaseHeld", err)
	}

	var bCalls atomic.Int64
	if err := minirun.DoEffect(ctx, s, spec, func(minirun.AttemptCtx) (string, string, error) {
		bCalls.Add(1)
		return journal.StateConfirmed, "b", nil
	}); err != nil {
		t.Fatalf("B replay: %v", err)
	}
	if got := bCalls.Load(); got != 0 {
		t.Fatalf("B attempts = %d, want 0 (confirmed replay)", got)
	}
}
