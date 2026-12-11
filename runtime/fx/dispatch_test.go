package fx

// Dispatch-certainty machine tests (G1-01). The transition battery is
// hermetic (pure core, runs everywhere); the record/race/redelivery
// legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/journal"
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
			EvReconciledApplied:    {DispatchDispatched, ActReplay},
			EvReconciledNotApplied: {DispatchNotDispatched, ActProceed},
			EvReconcileFailed:      {DispatchDispatching, ActHold},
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
	// Wrong-from CAS loses without moving (legal pair, lost race —
	// illegal pairs error instead; see TestDispatchIllegalCAS).
	won, err = CasDispatch(ctx, w.pool, ten, ns, key,
		DispatchNotDispatched, DispatchDispatching, "u2", "x")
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
			// Plant along the legal path (F2 forbids direct
			// NotDispatched→Unknown skips): claim first, then
			// the ambiguous mark for the unknown leg.
			won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
				DispatchNotDispatched, DispatchDispatching, "holder", "planted")
			if err != nil || !won {
				t.Fatalf("plant won=%v err=%v", won, err)
			}
			if tc.state == DispatchUnknown {
				won, err = CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
					DispatchDispatching, DispatchUnknown, "holder", "planted-ambiguous")
				if err != nil || !won {
					t.Fatalf("ambiguous plant won=%v err=%v", won, err)
				}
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
	// Plant Unknown along the legal path (claim, then the
	// ambiguous mark — F2 forbids the direct skip).
	won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchNotDispatched, DispatchDispatching, "op", "planted-claim")
	if err != nil || !won {
		t.Fatalf("plant won=%v err=%v", won, err)
	}
	won, err = CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, DispatchUnknown, "op", "planted-unknown")
	if err != nil || !won {
		t.Fatalf("ambiguous plant won=%v err=%v", won, err)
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

// TestDispatchIllegalCAS pins F2: machine-illegal (from,to) pairs
// fail with an error (programming error, never contention), while
// the full legal edge set stays open. Hermetic: the check precedes
// any SQL, so a nil pool proves no database contact on refusal.
func TestDispatchIllegalCAS(t *testing.T) {
	ctx := context.Background()
	illegal := [][2]DispatchState{
		{DispatchNotDispatched, DispatchNotDispatched},
		{DispatchNotDispatched, DispatchDispatched},
		{DispatchNotDispatched, DispatchUnknown},
		{DispatchDispatched, DispatchNotDispatched},
		{DispatchDispatched, DispatchDispatching},
		{DispatchDispatched, DispatchUnknown},
		{DispatchUnknown, DispatchDispatching},
	}
	for _, p := range illegal {
		won, err := CasDispatch(ctx, nil, "t", "n", "k", p[0], p[1], "o", "e")
		if err == nil {
			t.Errorf("CAS %s→%s: nil error (must refuse)", p[0], p[1])
		}
		if won {
			t.Errorf("CAS %s→%s: won (must not)", p[0], p[1])
		}
	}
	legal := [][2]DispatchState{
		{DispatchNotDispatched, DispatchDispatching},
		{DispatchDispatching, DispatchDispatched},
		{DispatchDispatching, DispatchUnknown},
		{DispatchDispatching, DispatchNotDispatched},
		// R-05: the deliberate hold self-edge (EvReconcileFailed
		// only — see legalDispatchCAS). The transition battery
		// pins EvDispatch on Dispatching as ActIllegal, so the
		// edge is a hold-recorder, never a re-claim.
		{DispatchDispatching, DispatchDispatching},
		{DispatchDispatched, DispatchDispatched},
		{DispatchUnknown, DispatchDispatched},
		{DispatchUnknown, DispatchNotDispatched},
		{DispatchUnknown, DispatchUnknown},
	}
	for _, p := range legal {
		if !legalDispatchCAS(p[0], p[1]) {
			t.Errorf("allowlist rejects legal %s→%s", p[0], p[1])
		}
	}
	for _, p := range illegal {
		if legalDispatchCAS(p[0], p[1]) {
			t.Errorf("allowlist permits illegal %s→%s", p[0], p[1])
		}
	}
	// Corrupt states still fail closed before the allowlist.
	if _, err := CasDispatch(ctx, nil, "t", "n", "k", "bogus", DispatchUnknown, "o", "e"); err == nil {
		t.Error("corrupt from-state accepted")
	}
}

// failJournal is a journal.Store whose Lookup always errors (all
// other methods are unreachable in these tests).
type failJournal struct{ err error }

func (f failJournal) Open(_ context.Context, _ journal.Key) (journal.Effect, error) {
	return journal.Effect{}, f.err
}
func (f failJournal) BeginAttempt(_ context.Context, _ journal.Key) (journal.Attempt, error) {
	return journal.Attempt{}, f.err
}
func (f failJournal) Decide(_ context.Context, _ journal.Key, _ int, _, _ string) error {
	return f.err
}
func (f failJournal) Retry(_ context.Context, _ journal.Key, _ string) (journal.Attempt, error) {
	return journal.Attempt{}, f.err
}
func (f failJournal) Resolve(_ context.Context, _ journal.Key, _, _ string) error {
	return f.err
}
func (f failJournal) Lookup(_ context.Context, _ journal.Key) (journal.Effect, error) {
	return journal.Effect{}, f.err
}
func (f failJournal) Attempts(_ context.Context, _ journal.Key) ([]journal.Attempt, error) {
	return nil, f.err
}

// TestReconcileVerdict pins the F1 journal→event mapping
// hermetically over the Memory journal.
func TestReconcileVerdict(t *testing.T) {
	ctx := context.Background()
	k := journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: "verdict-1"}
	plant := func(state string) journal.Store {
		m := journal.NewMemory()
		if state == "absent" {
			return m
		}
		if _, err := m.Open(ctx, k); err != nil {
			t.Fatalf("open: %v", err)
		}
		if state == journal.StatePending {
			return m
		}
		a, err := m.BeginAttempt(ctx, k)
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		if state == journal.StateAttempting {
			return m
		}
		if err := m.Decide(ctx, k, a.Number, state, "planted"); err != nil {
			t.Fatalf("decide: %v", err)
		}
		return m
	}
	cases := map[string]DispatchEvent{
		"absent":                EvReconciledNotApplied,
		journal.StatePending:    EvReconciledNotApplied,
		journal.StateConfirmed:  EvReconciledApplied,
		journal.StateFailed:     EvReconciledApplied,
		journal.StateAttempting: EvReconcileFailed,
		journal.StateUnknown:    EvReconcileFailed,
	}
	for state, want := range cases {
		ev, evidence := reconcileVerdict(ctx, plant(state), k.Tenant, k.Namespace, k.Key)
		if ev != want {
			t.Errorf("journal %s: event = %s, want %s", state, ev, want)
		}
		if evidence == "" {
			t.Errorf("journal %s: empty evidence", state)
		}
	}
	// Unreadable journal: Failed with empty evidence (the caller
	// reports the cause and holds).
	ev, evidence := reconcileVerdict(ctx, failJournal{errTestBoom}, k.Tenant, k.Namespace, k.Key)
	if ev != EvReconcileFailed || evidence != "" {
		t.Errorf("unreadable: (%s, %q), want (reconcile_failed, empty)", ev, evidence)
	}
}

type boomErr string

func (e boomErr) Error() string { return string(e) }

const errTestBoom = boomErr("test: journal down")

// plantJournal drives the pg journal to a state for the DB legs.
func plantJournal(t *testing.T, w *drvWorld, key, state string) {
	t.Helper()
	ctx := context.Background()
	k := journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	if state == "absent" {
		return
	}
	if _, err := w.stores.Journal.Open(ctx, k); err != nil {
		t.Fatalf("open: %v", err)
	}
	if state == journal.StatePending {
		return
	}
	a, err := w.stores.Journal.BeginAttempt(ctx, k)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if state == journal.StateAttempting {
		return
	}
	if err := w.stores.Journal.Decide(ctx, k, a.Number, state, "planted"); err != nil {
		t.Fatalf("decide: %v", err)
	}
}

func plantDispatch(t *testing.T, w *drvWorld, key string, to DispatchState) {
	t.Helper()
	ctx := context.Background()
	won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchNotDispatched, DispatchDispatching, "test", "planted-claim")
	if err != nil || !won {
		t.Fatalf("claim won=%v err=%v", won, err)
	}
	if to == DispatchDispatching {
		return
	}
	won, err = CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, to, "test", "planted-"+string(to))
	if err != nil || !won {
		t.Fatalf("plant %s won=%v err=%v", to, won, err)
	}
}

// TestReconcileDispatchDB proves the F1 exits end to end: held
// records converge via the journal cross-check, and a reconciled
// identity redispatches fresh exactly once.
func TestReconcileDispatchDB(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()

	// Dispatching + absent journal → NotDispatched/Proceed, and
	// redelivery dispatches fresh exactly once.
	key := testEffectID(t, "reconcile-absent")
	plantDispatch(t, w, key, DispatchDispatching)
	to, act, err := ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchNotDispatched || act != ActProceed {
		t.Fatalf("absent: (%s, %s, %v)", to, act, err)
	}
	cap1 := &scriptCap{id: "fx.test"}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap1, key)); err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	if cap1.calls != 1 {
		t.Fatalf("redelivery calls = %d, want 1", cap1.calls)
	}

	// Dispatching + CONFIRMED → Dispatched/Replay (the crash
	// window between DoEffect and the finish-mark converges
	// without re-dispatch).
	key = testEffectID(t, "reconcile-confirmed")
	plantJournal(t, w, key, journal.StateConfirmed)
	plantDispatch(t, w, key, DispatchDispatching)
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatched || act != ActReplay {
		t.Fatalf("confirmed: (%s, %s, %v)", to, act, err)
	}

	// Unknown + terminal FAILED → Dispatched/Replay (replay
	// surfaces the outcome; never re-dispatch).
	key = testEffectID(t, "reconcile-failed")
	plantJournal(t, w, key, journal.StateFailed)
	plantDispatch(t, w, key, DispatchUnknown)
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatched || act != ActReplay {
		t.Fatalf("failed: (%s, %s, %v)", to, act, err)
	}

	// Unknown + UNKNOWN journal → hold in place, no error (hold
	// is the verdict, redelivery retries the reconciler).
	key = testEffectID(t, "reconcile-unknown")
	plantJournal(t, w, key, journal.StateUnknown)
	plantDispatch(t, w, key, DispatchUnknown)
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchUnknown || act != ActHold {
		t.Fatalf("unknown: (%s, %s, %v)", to, act, err)
	}

	// R-05: Dispatching + ATTEMPTING journal → clean hold via
	// the deliberate Dispatching→Dispatching CAS: no error, and
	// the hold decision is PERSISTED (reconciler owner + verdict
	// evidence) — not an illegal-transition error with nothing
	// recorded. Never a blind redispatch (ActHold, state held).
	key = testEffectID(t, "reconcile-dispatching-attempting")
	plantJournal(t, w, key, journal.StateAttempting)
	plantDispatch(t, w, key, DispatchDispatching)
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatching || act != ActHold {
		t.Fatalf("dispatching+attempting: (%s, %s, %v), want clean hold", to, act, err)
	}
	rec, lerr := LoadDispatch(ctx, w.pool, "ten1", "fx.job", key)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if rec.State != DispatchDispatching || rec.Owner != "reconciler" ||
		!strings.Contains(rec.Evidence, "ATTEMPTING") {
		t.Fatalf("hold not persisted: %+v", rec)
	}

	// R-05 analog: Dispatching + UNKNOWN journal → same clean,
	// persisted hold.
	key = testEffectID(t, "reconcile-dispatching-unknown")
	plantJournal(t, w, key, journal.StateUnknown)
	plantDispatch(t, w, key, DispatchDispatching)
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatching || act != ActHold {
		t.Fatalf("dispatching+unknown: (%s, %s, %v), want clean hold", to, act, err)
	}
	rec, lerr = LoadDispatch(ctx, w.pool, "ten1", "fx.job", key)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if rec.State != DispatchDispatching || rec.Owner != "reconciler" ||
		!strings.Contains(rec.Evidence, "UNKNOWN") {
		t.Fatalf("hold not persisted: %+v", rec)
	}

	// R-05 safeguard: the hold self-edge cannot overwrite a
	// finished record. Holder moves Dispatching→Dispatched
	// first; the reconciler's hold CAS (from=Dispatching) must
	// lose cleanly (won=false, no error) and leave the winner's
	// state/owner/evidence untouched.
	key = testEffectID(t, "reconcile-hold-loses-race")
	plantDispatch(t, w, key, DispatchDispatching)
	if _, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, DispatchDispatched, "holder", "finished-first"); err != nil {
		t.Fatal(err)
	}
	won, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, DispatchDispatching, "reconciler",
		dispatchEvidence("reconciled %s: %s", EvReconcileFailed, "journal ATTEMPTING: outcome unknowable; hold"))
	if err != nil || won {
		t.Fatalf("stale hold CAS: won=%v err=%v, want clean loss", won, err)
	}
	rec, lerr = LoadDispatch(ctx, w.pool, "ten1", "fx.job", key)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if rec.State != DispatchDispatched || rec.Owner != "holder" ||
		!strings.Contains(rec.Evidence, "finished-first") {
		t.Fatalf("stale hold overwrote the winner: %+v", rec)
	}

	// Settled states are no-ops WITHOUT journal contact (the
	// failing store proves Lookup is never called).
	key = testEffectID(t, "reconcile-settled")
	to, act, err = ReconcileDispatch(ctx, w.pool, failJournal{errTestBoom}, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchNotDispatched || act != ActProceed {
		t.Fatalf("not-dispatched: (%s, %s, %v)", to, act, err)
	}
	plantDispatch(t, w, key, DispatchDispatching)
	if _, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, DispatchDispatched, "test", "planted"); err != nil {
		t.Fatal(err)
	}
	to, act, err = ReconcileDispatch(ctx, w.pool, failJournal{errTestBoom}, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatched || act != ActReplay {
		t.Fatalf("dispatched: (%s, %s, %v)", to, act, err)
	}

	// Lost race: the holder finished first — the reconciler
	// reports the winner's truth, never a stale verdict.
	key = testEffectID(t, "reconcile-race")
	plantDispatch(t, w, key, DispatchDispatching)
	if _, err := CasDispatch(ctx, w.pool, "ten1", "fx.job", key,
		DispatchDispatching, DispatchDispatched, "holder", "finished-first"); err != nil {
		t.Fatal(err)
	}
	to, act, err = ReconcileDispatch(ctx, w.pool, w.stores.Journal, "ten1", "fx.job", key, "reconciler")
	if err != nil || to != DispatchDispatched || act != ActReplay {
		t.Fatalf("race: (%s, %s, %v)", to, act, err)
	}

	// Unreadable journal on a held record: hold AND report.
	key = testEffectID(t, "reconcile-down")
	plantDispatch(t, w, key, DispatchDispatching)
	to, act, err = ReconcileDispatch(ctx, w.pool, failJournal{errTestBoom}, "ten1", "fx.job", key, "reconciler")
	if err == nil || to != DispatchDispatching || act != ActHold {
		t.Fatalf("down: (%s, %s, %v), want hold + cause", to, act, err)
	}
}
