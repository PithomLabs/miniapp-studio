package fx

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

type detachedReleaseAuthority struct {
	released      int
	releaseCtxErr error
}

func (a *detachedReleaseAuthority) CheckBudget(context.Context, string, string) error { return nil }
func (a *detachedReleaseAuthority) Reserve(context.Context, string, string, string, int64) (int64, error) {
	return 1, nil
}
func (a *detachedReleaseAuthority) Settle(context.Context, string, string, int64) error { return nil }
func (a *detachedReleaseAuthority) Release(ctx context.Context, _, _ string) error {
	a.released++
	a.releaseCtxErr = ctx.Err()
	return ctx.Err()
}

func seedAttempt(t *testing.T, w *drvWorld, key string) {
	t.Helper()
	jk := journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	if _, err := w.stores.Journal.Open(context.Background(), jk); err != nil {
		t.Fatal(err)
	}
	if _, err := w.stores.Journal.BeginAttempt(context.Background(), jk); err != nil {
		t.Fatal(err)
	}
}

func TestProviderTryNilPermitFailsClosedWithoutReservation(t *testing.T) {
	fa := &fakeAuthority{}
	d := &Driver{Budgets: fa}
	cap := &scriptCap{id: "fx.test"}
	call := Call[fxReq, fxResp]{
		Tenant: "ten1", Op: "fx.job", Key: "nil-permit", Actor: "u1",
		Cap: cap, Decl: fxDecl,
	}
	_, outcome, evidence := d.oneProviderTry(context.Background(), nil, nil, nil, call, minirun.Key{}, 1)
	if outcome != tryUnknown || !strings.Contains(evidence, noSendMarker) {
		t.Fatalf("outcome=%v evidence=%q, want fail-closed no-send", outcome, evidence)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
	if fa.reserved != 0 {
		t.Fatalf("budget reservations = %d, want 0", fa.reserved)
	}
}

func TestProviderTryPermitCommitFailureIsAmbiguous(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "g01-permit-commit")
	seedAttempt(t, w, key)
	cap := &scriptCap{id: "fx.test"}
	call := w.call(cap, key)
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	permit := func(ctx context.Context, fn func(context.Context) error) error {
		if err := fn(ctx); err != nil {
			return err
		}
		return errors.New("permit commit failed")
	}
	_, outcome, evidence := w.driver.oneProviderTry(ctx, nil, permit, w.conn, call, op, 1)
	if outcome != tryUnknown {
		t.Fatalf("outcome = %v, want tryUnknown", outcome)
	}
	if cap.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", cap.calls)
	}
	if strings.Contains(evidence, noSendMarker) {
		t.Fatalf("post-call permit failure marked no-send: %q", evidence)
	}
	if !strings.Contains(evidence, "after provider call") {
		t.Fatalf("evidence = %q, want ambiguous post-call marker", evidence)
	}
}

func TestProviderTryPermitRefusalReleasesReservation(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	key := testEffectID(t, "g01-permit-release")
	seedAttempt(t, w, key)
	cap := &scriptCap{id: "fx.test"}
	call := w.call(cap, key)
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	auth := &detachedReleaseAuthority{}
	w.driver.Budgets = auth
	permit := func(ctx context.Context, fn func(context.Context) error) error {
		cancel()
		return idempotency.ErrFenced
	}
	_, outcome, evidence := w.driver.oneProviderTry(ctx, nil, permit, w.conn, call, op, 1)
	if outcome != tryUnknown {
		t.Fatalf("outcome = %v, want tryUnknown", outcome)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
	if !strings.Contains(evidence, noSendMarker) {
		t.Fatalf("pre-send permit refusal missing no-send marker: %q", evidence)
	}
	if auth.released != 1 || auth.releaseCtxErr != nil {
		t.Fatalf("reservation release: count=%d ctxErr=%v, want one live detached release",
			auth.released, auth.releaseCtxErr)
	}
}

func TestSendPermitBlocksTakeoverAndRenewalStaysHealthyPostgres(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	w.driver.Lease = 300 * time.Millisecond
	key := testEffectID(t, "g01-send-permit")
	capA := &scriptCap{id: "fx.test"}
	capB := &scriptCap{id: "fx.test"}

	atCall := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	beforeProviderCall = func() {
		once.Do(func() {
			close(atCall)
			<-release
		})
	}
	defer func() { beforeProviderCall = nil }()

	aDone := make(chan error, 1)
	go func() {
		_, err := Execute(ctx, w.driver, w.conn, w.call(capA, key))
		aDone <- err
	}()
	<-atCall
	if capA.calls != 0 {
		t.Fatalf("A provider calls before invocation = %d, want 0", capA.calls)
	}

	// Hold beyond lease/3 and beyond the original 300ms lease.
	time.Sleep(500 * time.Millisecond)

	// A takeover (direct K6 Adopt) must block on the send permit's advisory lock.
	adoptCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	_, err := w.stores.Idempotency.Adopt(adoptCtx,
		idempotency.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}, time.Minute)
	cancel()
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Adopt during send permit err = %v, want blocked until permit release", err)
	}
	if capB.calls != 0 {
		t.Fatalf("B provider calls before permit release = %d, want 0", capB.calls)
	}

	close(release)
	if err := <-aDone; err != nil {
		t.Fatalf("A Execute: %v (renewal may have falsely failed)", err)
	}
	if capA.calls != 1 {
		t.Fatalf("A provider calls = %d, want 1", capA.calls)
	}

	// After A completes, a duplicate replays without another provider call.
	if _, err := Execute(ctx, w.driver, w.conn, w.call(capB, key)); err != nil {
		t.Fatalf("B replay: %v", err)
	}
	if capB.calls != 0 {
		t.Fatalf("B provider calls on replay = %d, want 0", capB.calls)
	}
}
