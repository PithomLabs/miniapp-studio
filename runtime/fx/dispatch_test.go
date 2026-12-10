package fx

// Dispatch-certainty machine tests (G1-01). The transition battery is
// hermetic (pure core, runs everywhere); the record/race/redelivery
// legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestDispatchTransitionBattery(t *testing.T) {
	type want struct {
		to  DispatchState
		act DispatchAction
	}
	cases := map[DispatchState]map[DispatchEvent]want{
		DispatchNotDispatched: {
			EvDispatch:             {DispatchDispatching, ActProceed},
			EvHandedOff:            {DispatchNotDispatched, ActIllegal},
			EvAmbiguous:            {DispatchNotDispatched, ActIllegal},
			EvReconciledApplied:    {DispatchNotDispatched, ActIllegal},
			EvReconciledNotApplied: {DispatchNotDispatched, ActIllegal},
			EvReconcileFailed:      {DispatchNotDispatched, ActIllegal},
			EvPickedUp:             {DispatchNotDispatched, ActIllegal},
		},
		DispatchDispatching: {
			EvDispatch:             {DispatchDispatching, ActIllegal},
			EvHandedOff:            {DispatchDispatched, ActProceed},
			EvAmbiguous:            {DispatchUnknown, ActHold},
			EvReconciledApplied:    {DispatchDispatching, ActIllegal},
			EvReconciledNotApplied: {DispatchDispatching, ActIllegal},
			EvReconcileFailed:      {DispatchDispatching, ActIllegal},
			EvPickedUp:             {DispatchDispatching, ActIllegal},
		},
		DispatchDispatched: {
			EvDispatch:             {DispatchDispatched, ActIllegal},
			EvHandedOff:            {DispatchDispatched, ActIllegal},
			EvAmbiguous:            {DispatchDispatched, ActIllegal},
			EvReconciledApplied:    {DispatchDispatched, ActIllegal},
			EvReconciledNotApplied: {DispatchDispatched, ActIllegal},
			EvReconcileFailed:      {DispatchDispatched, ActIllegal},
			EvPickedUp:             {DispatchDispatched, ActReplay},
		},
		DispatchUnknown: {
			EvDispatch:             {DispatchUnknown, ActIllegal},
			EvHandedOff:            {DispatchUnknown, ActIllegal},
			EvAmbiguous:            {DispatchUnknown, ActIllegal},
			EvReconciledApplied:    {DispatchDispatched, ActReplay},
			EvReconciledNotApplied: {DispatchNotDispatched, ActProceed},
			EvReconcileFailed:      {DispatchUnknown, ActHold},
			EvPickedUp:             {DispatchUnknown, ActIllegal},
		},
	}
	states := []DispatchState{DispatchNotDispatched, DispatchDispatching, DispatchDispatched, DispatchUnknown}
	events := []DispatchEvent{EvDispatch, EvHandedOff, EvAmbiguous, EvReconciledApplied, EvReconciledNotApplied, EvReconcileFailed, EvPickedUp}
	n := 0
	for _, s := range states {
		for _, e := range events {
			n++
			to, act := dispatchTransition(s, e)
			w, ok := cases[s][e]
			if !ok {
				t.Fatalf("table missing (%s, %s) — battery must pin every pair", s, e)
			}
			if to != w.to || act != w.act {
				t.Errorf("(%s, %s) = (%s, %s), want (%s, %s)", s, e, to, act, w.to, w.act)
			}
		}
	}
	if n != 28 {
		t.Fatalf("battery covered %d pairs, want 28", n)
	}
	// Corrupt inputs never proceed.
	if _, act := dispatchTransition("bogus", EvDispatch); act != ActIllegal {
		t.Errorf("corrupt state action = %s, want illegal", act)
	}
	if _, act := dispatchTransition(DispatchNotDispatched, "bogus"); act != ActIllegal {
		t.Errorf("corrupt event action = %s, want illegal", act)
	}
}

func TestDispatchRoles(t *testing.T) {
	if got := RoleForDispatch(DispatchDispatching); got != RoleDispatcher {
		t.Errorf("dispatching role = %s", got)
	}
	if got := RoleForDispatch(DispatchDispatched); got != RoleWorker {
		t.Errorf("dispatched role = %s", got)
	}
	for _, s := range []DispatchState{DispatchNotDispatched, DispatchUnknown, "bogus"} {
		if got := RoleForDispatch(s); got != RoleOperator {
			t.Errorf("state %s role = %s, want operator", s, got)
		}
	}
}

func TestDispatchRecordLifecycle(t *testing.T) {
	w := newDrvWorld(t) // skips hermetically (needs TEST_MINIAPP_DATABASE_URL)
	ctx := context.Background()
	ten, ns, key := "ten1", "fx.job", "dispatch-lifecycle-1"
	rec, err := LoadDispatch(ctx, w.pool, ten, ns, key)
	if err != nil {
		t.Fatal(err)
	}
	if rec.State != DispatchNotDispatched {
		t.Fatalf("absent state = %s", rec.State)
	}
	if err := EnsureDispatchRow(ctx, w.pool, ten, ns, key); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDispatchRow(ctx, w.pool, ten, ns, key); err != nil {
		t.Fatal(err)
	}
	won, err := CasDispatch(ctx, w.pool, ten, ns, key,
		DispatchNotDispatched, DispatchDispatching, "u1", "claim")
	if err != nil || !won {
		t.Fatalf("claim won=%v err=%v", won, err)
	}
	rec, err = LoadDispatch(ctx, w.pool, ten, ns, key)
	if err != nil {
		t.Fatal(err)
	}
	if rec.State != DispatchDispatching || rec.Owner != "u1" || rec.Evidence != "claim" {
		t.Fatalf("rec = %+v", rec)
	}
	// Wrong-from CAS loses without moving.
	won, err = CasDispatch(ctx, w.pool, ten, ns, key,
		DispatchNotDispatched, DispatchDispatched, "u2", "x")
	if err != nil || won {
		t.Fatalf("stale claim won=%v err=%v", won, err)
	}
	won, err = CasDispatch(ctx, w.pool, ten, ns, key,
		DispatchDispatching, DispatchDispatched, "u1", "handoff")
	if err != nil || !won {
		t.Fatalf("handoff won=%v err=%v", won, err)
	}
	// Corrupt rows fail closed at load.
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_fx_dispatch SET state='bogus'
WHERE tenant_id=$1 AND namespace=$2 AND key=$3`, ten, ns, key); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDispatch(ctx, w.pool, ten, ns, key); err == nil {
		t.Fatal("corrupt state loaded without error")
	}
}

func TestDispatchConcurrentClaim(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	ten, ns, key := "ten1", "fx.job", "dispatch-race-1"
	const racers = 8
	var wins atomic.Int32
	done := make(chan bool, racers)
	for i := 0; i < racers; i++ {
		go func() {
			won, err := CasDispatch(ctx, w.pool, ten, ns, key,
				DispatchNotDispatched, DispatchDispatching, "racer", "race")
			if err == nil && won {
				wins.Add(1)
			}
			done <- true
		}()
	}
	for i := 0; i < racers; i++ {
		<-done
	}
	if got := wins.Load(); got != 1 {
		t.Fatalf("concurrent claims won = %d, want exactly 1", got)
	}
}

func TestDispatchExecuteMarksAndReplays(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "dispatch-s1")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	rec, err := LoadDispatch(ctx, w.pool, "ten1", "fx.job", key)
	if err != nil {
		t.Fatal(err)
	}
	if rec.State != DispatchDispatched {
		t.Fatalf("post-execute state = %s", rec.State)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d", cap.calls)
	}
	// Redelivery replays through the Dispatched record: same result,
	// no second provider send, no evidence reset.
	evBefore := rec.Evidence
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 1 {
		t.Fatalf("redelivery re-sent: calls = %d", cap.calls)
	}
	rec, err = LoadDispatch(ctx, w.pool, "ten1", "fx.job", key)
	if err != nil {
		t.Fatal(err)
	}
	if rec.State != DispatchDispatched || rec.Evidence != evBefore {
		t.Fatalf("redelivery moved dispatch: %+v", rec)
	}
}

func TestDispatchUncertainHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	for _, tc := range []struct {
		name  string
		state DispatchState
	}{
		{"dispatching", DispatchDispatching},
		{"unknown", DispatchUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := testEffectID(t, "dispatch-"+tc.name)
			won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
				DispatchNotDispatched, tc.state, "holder", "planted")
			if err != nil || !won {
				t.Fatalf("plant won=%v err=%v", won, err)
			}
			_, err = Execute(ctx, w.driver, w.conn, w.call(cap, key))
			if err == nil || !IsHeld(err) {
				t.Fatalf("err = %v, want held", err)
			}
			if cap.calls != 0 {
				t.Fatalf("held dispatch sent: calls = %d", cap.calls)
			}
		})
	}
}

func TestDispatchUnknownExitRedispatches(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "dispatch-exit")
	won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchNotDispatched, DispatchUnknown, "op", "planted-unknown")
	if err != nil || !won {
		t.Fatalf("plant won=%v err=%v", won, err)
	}
	// Reconcile verdict NotApplied (with safety) exits Unknown →
	// NotDispatched; the next Execute dispatches fresh.
	to, act := dispatchTransition(DispatchUnknown, EvReconciledNotApplied)
	if to != DispatchNotDispatched || act != ActProceed {
		t.Fatalf("exit = (%s, %s)", to, act)
	}
	won, err = CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchUnknown, to, "reconciler", "reconciled-not-applied")
	if err != nil || !won {
		t.Fatalf("exit CAS won=%v err=%v", won, err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d", cap.calls)
	}
}
