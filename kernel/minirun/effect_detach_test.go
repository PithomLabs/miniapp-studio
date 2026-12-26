package minirun

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
)

// cancelDecideStub is an AtomicEffectDecider that rendezvous with the
// test at decide-entry, then honors the ctx it was GIVEN (like pgx
// aborting a DecideAtomic tx on a dead caller ctx): a canceled ctx
// errors without recording; a live ctx records. BUG-A pin: a caller
// deadline firing DURING the decide must not lose a known outcome.
type cancelDecideStub struct {
	base     AtomicEffectBinder
	sender   AtomicEffectSender
	entered  chan struct{} // closed at decide entry
	release  chan struct{} // test closes after canceling the caller ctx
	recorded atomic.Bool   // set iff the given ctx was live
}

func (s *cancelDecideStub) BeginAttemptAtomic(ctx context.Context, op Key, generation int64) (journal.Attempt, error) {
	if s.base == nil {
		return journal.Attempt{}, fmt.Errorf("cancelDecideStub: no base binder")
	}
	return s.base.BeginAttemptAtomic(ctx, op, generation)
}

func (s *cancelDecideStub) WithSendPermit(ctx context.Context, op Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	if s.sender == nil {
		return fmt.Errorf("cancelDecideStub: no base sender")
	}
	return s.sender.WithSendPermit(ctx, op, generation, lease, fn)
}

func (s *cancelDecideStub) DecideAtomic(ctx context.Context, _ AtomicDecision) error {
	close(s.entered)
	<-s.release
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.recorded.Store(true)
	return nil
}

// TestRecordDecisionDetachedFromCallerCancel proves (channel-
// synchronized, no sleeps) that DoEffect records a known outcome
// even when the caller deadline fires mid-decide. Pre-fix this fails:
// recordDecision passed the caller ctx straight through, so the
// cancel aborted the write (hosted ATTEMPTING/v2 wedge). Post-fix
// the detached bounded record ctx keeps the write alive.
func TestRecordDecisionDetachedFromCallerCancel(t *testing.T) {
	s := MemoryStores()
	perm := authz.Permission{Subject: "u", Object: "o", Operation: "op"}
	s.Authz = authz.NewStaticPolicy([]authz.Grant{{Subject: "u", Object: "o", Operation: "op"}})
	stub := &cancelDecideStub{base: s.Atomic.(AtomicEffectBinder),
		sender:  s.Atomic.(AtomicEffectSender),
		entered: make(chan struct{}), release: make(chan struct{})}
	s.Atomic = stub
	spec := EffectSpec{
		Op:   Key{Tenant: "t", Namespace: "n", Key: "detach-1"},
		Perm: perm, Actor: "a", Lease: time.Minute,
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- DoEffect(ctx, s, spec, func(AttemptCtx) (string, string, error) {
			return journal.StateConfirmed, "ok", nil
		})
	}()
	<-stub.entered
	cancel() // caller deadline fires DURING the decide
	close(stub.release)
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("DoEffect err=%v, want nil (known outcome must record)", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("DoEffect wedged past the decide rendezvous")
	}
	if !stub.recorded.Load() {
		t.Fatal("decide not recorded despite live detached ctx")
	}
}
