package fx

// Hard-budget gate tests (G1-04): exhaustion holds without sending,
// funding unpauses, nil checker disables, and the broker-backed
// checker composes end-to-end on live PG. DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

type fakeBudgets struct {
	err error
}

func (f *fakeBudgets) CheckBudget(_ context.Context, _, _ string) error { return f.err }

func TestBudgetExhaustedHoldsWithoutSending(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	w.driver.Budgets = &fakeBudgets{err: errors.New("cap reached")}
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-hold")))
	var held *HeldError
	if err == nil || !errors.As(err, &held) {
		t.Fatalf("err = %v, want held", err)
	}
	if !strings.Contains(held.Evidence, "cap reached") || !strings.Contains(held.Evidence, "provider_calls=0") {
		t.Fatalf("evidence lacks cause/marker: %q", held.Evidence)
	}
	if cap.calls != 0 {
		t.Fatalf("paused budget sent: calls = %d", cap.calls)
	}
}

func TestBudgetCheckerErrorHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	w.driver.Budgets = &fakeBudgets{err: errors.New("budget store down")}
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-infra")))
	if err == nil || !IsHeld(err) {
		t.Fatalf("err = %v, want held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("calls = %d", cap.calls)
	}
}

func TestBudgetNilCheckerSends(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	if w.driver.Budgets != nil {
		t.Fatal("world arms budgets unexpectedly")
	}
	cap := &scriptCap{id: "fx.test"}
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-nil")))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}
}

// TestBudgetBrokerComposed proves the reservation stack on live PG: a
// missing cap fails closed, a live cap admits and releases on an unmetered
// apply, exhaustion holds with zero sends, and funding unpauses.
func TestBudgetBrokerComposed(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if err := dbenv.EnsureLiveRole(ctx, w.pool); err != nil {
		t.Fatalf("live role: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	t.Cleanup(func() {
		_, _ = w.pool.Exec(context.Background(), `DELETE FROM studio.broker_budget_reservations`)
		_, _ = w.pool.Exec(context.Background(), `DELETE FROM studio.broker_budgets`)
	})
	w.driver.Budgets = BrokerBudgets(w.pool)
	cap := &scriptCap{id: "fx.test"}

	// Missing cap row: fail closed, never an implicit unlimited send.
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-no-row"))); err == nil || !IsHeld(err) {
		t.Fatalf("missing budget row err = %v, want held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("missing row sent: calls = %d", cap.calls)
	}
	// A live cap admits; the unmetered apply settles at zero and frees room.
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.test", 100); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-composed"))); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d", cap.calls)
	}
	var reserved int64
	if err := w.pool.QueryRow(ctx, `SELECT reserved_minor FROM studio.broker_budgets
WHERE tenant_id = 'ten1' AND scope = 'fx.test'`).Scan(&reserved); err != nil || reserved != 0 {
		t.Fatalf("reserved after apply = %d, %v (want 0)", reserved, err)
	}
	// Exhausted: holds, never sends.
	if err := broker.RecordSpend(ctx, w.pool, "ten1", "fx.test", 100); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-composed-2"))); err == nil || !IsHeld(err) {
		t.Fatalf("exhausted err = %v, want held", err)
	}
	if cap.calls != 1 {
		t.Fatalf("exhausted sent: calls = %d", cap.calls)
	}
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.test", 200); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-composed-3"))); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 2 {
		t.Fatalf("calls = %d, want 2", cap.calls)
	}
}

// TestBudgetReservationExactlyOnce drives the authority directly: reserve is
// idempotent, the cap cannot be oversubscribed, release returns room, and
// settle converts a hold to spend exactly once.
func TestBudgetReservationExactlyOnce(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if err := dbenv.EnsureLiveRole(ctx, w.pool); err != nil {
		t.Fatalf("live role: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	t.Cleanup(func() {
		_, _ = w.pool.Exec(context.Background(), `DELETE FROM studio.broker_budget_reservations`)
		_, _ = w.pool.Exec(context.Background(), `DELETE FROM studio.broker_budgets`)
	})
	// Missing row fails closed.
	if _, err := broker.Reserve(ctx, w.pool, "ten1", "fx.res", "r0", broker.ReserveAll); !errors.Is(err, broker.ErrBudgetUnconfigured) {
		t.Fatalf("missing row err = %v, want ErrBudgetUnconfigured", err)
	}
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.res", 100); err != nil {
		t.Fatal(err)
	}
	r1, err := broker.Reserve(ctx, w.pool, "ten1", "fx.res", "r1", broker.ReserveAll)
	if err != nil || r1.AmountMinor != 100 {
		t.Fatalf("reserve r1 = %+v, %v", r1, err)
	}
	// Idempotent: same id returns the original hold, no double count.
	if again, err := broker.Reserve(ctx, w.pool, "ten1", "fx.res", "r1", broker.ReserveAll); err != nil || again.AmountMinor != 100 {
		t.Fatalf("reserve r1 again = %+v, %v", again, err)
	}
	var reserved int64
	if err := w.pool.QueryRow(ctx, `SELECT reserved_minor FROM studio.broker_budgets
WHERE tenant_id = 'ten1' AND scope = 'fx.res'`).Scan(&reserved); err != nil || reserved != 100 {
		t.Fatalf("reserved = %d, %v (want 100, never 200)", reserved, err)
	}
	// No room for a second hold.
	if _, err := broker.Reserve(ctx, w.pool, "ten1", "fx.res", "r2", broker.ReserveAll); err == nil {
		t.Fatal("oversubscribed the cap")
	}
	// Release returns the room; a released hold cannot be settled.
	if err := broker.Release(ctx, w.pool, "ten1", "r1"); err != nil {
		t.Fatal(err)
	}
	if err := broker.Release(ctx, w.pool, "ten1", "r1"); err != nil {
		t.Fatalf("re-release = %v, want idempotent", err)
	}
	if err := broker.Settle(ctx, w.pool, "ten1", "r1", 10); err == nil {
		t.Fatal("settled a released reservation")
	}
	r2, err := broker.Reserve(ctx, w.pool, "ten1", "fx.res", "r2", broker.ReserveAll)
	if err != nil || r2.AmountMinor != 100 {
		t.Fatalf("reserve r2 = %+v, %v", r2, err)
	}
	if err := broker.Settle(ctx, w.pool, "ten1", "r2", 40); err != nil {
		t.Fatal(err)
	}
	if err := broker.Settle(ctx, w.pool, "ten1", "r2", 40); err != nil {
		t.Fatalf("re-settle = %v, want idempotent", err)
	}
	var spent int64
	if err := w.pool.QueryRow(ctx, `SELECT spent_minor, reserved_minor FROM studio.broker_budgets
WHERE tenant_id = 'ten1' AND scope = 'fx.res'`).Scan(&spent, &reserved); err != nil {
		t.Fatal(err)
	}
	if spent != 40 || reserved != 0 {
		t.Fatalf("spent=%d reserved=%d, want 40/0 (exactly once)", spent, reserved)
	}
	// A reservation id is bound to its scope: reuse under another scope refuses.
	if _, err := broker.Reserve(ctx, w.pool, "ten1", "fx.other", "r2", 10); err == nil {
		t.Fatal("reservation id reused across scopes")
	}
	// Concurrent duplicates converge: exactly one Reserve wins.
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.res2", 50); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	for _, scope := range []string{"fx.res", "fx.res2"} {
		go func(scope string) {
			<-start
			_, err := broker.Reserve(ctx, w.pool, "ten1", scope, "rc", 10)
			errs <- err
		}(scope)
	}
	close(start)
	won, lost := 0, 0
	for i := 0; i < 2; i++ {
		err := <-errs
		if err == nil {
			won++
			continue
		}
		lost++
		// The loser must converge through the savepoint path and report the
		// identity conflict; an aborted-transaction error (25P02) means the
		// convergence read never ran.
		if strings.Contains(err.Error(), "25P02") || strings.Contains(err.Error(), "aborted") ||
			(!strings.Contains(err.Error(), "concurrently") && !strings.Contains(err.Error(), "bound to scope")) {
			t.Fatalf("loser error = %v, want a deliberate identity refusal (not an aborted tx)", err)
		}
	}
	if won != 1 || lost != 1 {
		t.Fatalf("concurrent reserve won=%d lost=%d, want 1/1", won, lost)
	}
}

// fakeAuthority is an in-memory BudgetChecker + BudgetAuthority.
var _ BudgetAuthority = (*fakeAuthority)(nil)

type fakeAuthority struct {
	reserved, settled, released int
	ids                         []string
}

func (f *fakeAuthority) CheckBudget(context.Context, string, string) error { return nil }
func (f *fakeAuthority) Reserve(_ context.Context, _, _, reservationID string, _ int64) (int64, error) {
	f.reserved++
	f.ids = append(f.ids, reservationID)
	return 7, nil
}
func (f *fakeAuthority) Settle(context.Context, string, string, int64) error {
	f.settled++
	return nil
}
func (f *fakeAuthority) Release(context.Context, string, string) error {
	f.released++
	return nil
}

// TestBudgetRetryableAttemptReservesAgain: a retryable no-send try releases its
// hold, and the NEXT try reserves under a fresh per-try identity (a released
// hold is never re-used).
func TestBudgetRetryableAttemptReservesAgain(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	fa := &fakeAuthority{}
	w.driver.Budgets = fa
	tries := 0
	cap := &scriptCap{id: "fx.test",
		callFn: func(fxReq) (fxResp, error) {
			tries++
			if tries == 1 {
				return fxResp{}, &RetryableError{Err: errors.New("provider 503")}
			}
			return fxResp{Msg: "ok:hello"}, nil
		},
		classify: func(err error) sdk.Outcome {
			if err != nil {
				return sdk.OutcomeNotApplied
			}
			return sdk.OutcomeApplied
		},
	}
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-retry")))
	if err != nil {
		var held *HeldError
		_ = errors.As(err, &held)
		ev := ""
		if held != nil {
			ev = held.Evidence
		}
		t.Fatalf("retry after a no-send failure was poisoned: %v (evidence=%q reserved=%d settled=%d released=%d tries=%d)", err, ev, fa.reserved, fa.settled, fa.released, tries)
	}
	if out.Msg != "ok:hello" || cap.calls != 2 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}
	if fa.reserved != 2 || fa.released != 1 || fa.settled != 1 {
		t.Fatalf("reserved=%d released=%d settled=%d, want 2/1/1", fa.reserved, fa.released, fa.settled)
	}
	// Each provider try reserves under its OWN identity (a released hold is
	// never reused), so removing the /try-N suffix fails here.
	if len(fa.ids) != 2 || fa.ids[0] == fa.ids[1] ||
		!strings.HasSuffix(fa.ids[0], "try-1") || !strings.HasSuffix(fa.ids[1], "try-2") {
		t.Fatalf("reservation ids = %v, want distinct try-1/try-2", fa.ids)
	}
}

// recordingAuthority records the reservation lifecycle without a database.
type recordingAuthority struct {
	reserved []string
	settled  []string
	released []string
	err      error
}

func (r *recordingAuthority) CheckBudget(context.Context, string, string) error { return r.err }

func (r *recordingAuthority) Reserve(_ context.Context, _, _, id string, _ int64) (int64, error) {
	r.reserved = append(r.reserved, id)
	return 1, r.err
}

func (r *recordingAuthority) Settle(_ context.Context, _, id string, _ int64) error {
	r.settled = append(r.settled, id)
	return nil
}

func (r *recordingAuthority) Release(_ context.Context, _, id string) error {
	r.released = append(r.released, id)
	return nil
}

// TestReconcileUsesRetainedHold pins the resolution of the adversarial
// finding: the reconcile read is covered by the retained hold of the attempt
// it resolves. Reserving a second hold would deadlock against the retained
// one and double-count the same attempt, so exactly one reserve (the initial
// send) and no settle must occur. A cap refusal still stops the reconcile
// before the provider call.
func TestReconcileUsesRetainedHold(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	auth := &recordingAuthority{}
	w.driver.Budgets = auth
	cap := &scriptCap{id: "fx.test",
		callFn:   func(req fxReq) (fxResp, error) { return fxResp{}, errors.New("timeout after send") },
		classify: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{Msg: "reconciled"}, sdk.OutcomeApplied, nil
		},
	}
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-reconcile")))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "reconciled" {
		t.Fatalf("out = %+v", out)
	}
	if len(auth.reserved) != 1 {
		t.Fatalf("reserves = %d (%v), want 1 (the initial send; the reconcile reuses its hold)", len(auth.reserved), auth.reserved)
	}
	if len(auth.settled) != 0 {
		t.Fatalf("settles = %d, want 0 (an UNKNOWN hold is never settled by a reconcile)", len(auth.settled))
	}

	// A cap refusal stops the reconcile before the provider call.
	w2 := newDrvWorld(t)
	w2.grant(t)
	w2.driver.Budgets = &fakeBudgets{err: errors.New("cap reached")}
	cap2 := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) { return fxResp{}, errors.New("timeout after send") },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{}, sdk.OutcomeApplied, nil
		},
	}
	if _, err := Execute(ctx, w2.driver, w2.conn, w2.call(cap2, testEffectID(t, "budget-reconcile-refused"))); !IsHeld(err) {
		t.Fatalf("err = %v, want held", err)
	}
	if cap2.recon != 0 {
		t.Fatalf("reconcile provider calls = %d, want 0 under a budget refusal", cap2.recon)
	}
}

// TestBudgetAuthoritiesAreExclusive pins AR-09: arming both the legacy
// per-attempt closure and the reservation authority must refuse the send, not
// charge it twice.
func TestBudgetAuthoritiesAreExclusive(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	w.driver.Budgets = &recordingAuthority{}
	charged := 0
	w.driver.Budget = func(context.Context, string) error { charged++; return nil }
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "budget-exclusive")))
	var held *HeldError
	if !errors.As(err, &held) {
		t.Fatalf("err = %v, want held", err)
	}
	if !strings.Contains(held.Evidence, "mutually exclusive") {
		t.Fatalf("evidence = %q", held.Evidence)
	}
	if cap.calls != 0 || charged != 0 {
		t.Fatalf("provider calls = %d, legacy charges = %d; want 0/0", cap.calls, charged)
	}
}
