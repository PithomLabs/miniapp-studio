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

// TestBudgetBrokerComposed proves the full stack on live PG: broker
// rows drive the fx gate (exhausted holds with zero sends; funding
// unpauses). The world gains the framework baseline + live role +
// broker chain for this leg (idempotent; the shared testdb tolerates
// repeat application).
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
	// Sole writer of broker_budgets in this suite: clean up after
	// ourselves (the shared world cannot truncate a table that only
	// this leg creates).
	t.Cleanup(func() {
		_, _ = w.pool.Exec(context.Background(), `DELETE FROM studio.broker_budgets`)
	})
	w.driver.Budgets = BrokerBudgets(w.pool)
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "budget-composed")
	// No row: unbounded, sends.
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d", cap.calls)
	}
	// Adopt an exhausted cap under the capability scope: the NEXT
	// identity holds (the confirmed one replays — first-wins).
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.test", 100); err != nil {
		t.Fatal(err)
	}
	if err := broker.RecordSpend(ctx, w.pool, "ten1", "fx.test", 100); err != nil {
		t.Fatal(err)
	}
	key2 := testEffectID(t, "budget-composed-2")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key2)); err == nil || !IsHeld(err) {
		t.Fatalf("err = %v, want held", err)
	}
	if cap.calls != 1 {
		t.Fatalf("exhausted sent: calls = %d", cap.calls)
	}
	// Fund: unpauses.
	if err := broker.SetBudget(ctx, w.pool, "ten1", "fx.test", 200); err != nil {
		t.Fatal(err)
	}
	key3 := testEffectID(t, "budget-composed-3")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key3)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 2 {
		t.Fatalf("calls = %d, want 2", cap.calls)
	}
}
