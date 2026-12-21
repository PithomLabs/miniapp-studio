package execb

// P7-REM-F03 battery: engine-enforced approval serialization
// (v3 §10.4 row lock + §20.2 delivery race + apply-time rule).
// Root invariant: no stale subject is accepted or applied,
// regardless of Miniapp locking discipline. The ENGINE holds
// the subject row lock (coordinates declared by the binder),
// and applying Tx verbs revalidate in-tx. DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// sigSubjectBinderNoLock resolves the probe subject with a
// PLAIN read (no FOR SHARE — the natural implementation the
// SDK invites) plus engine lock coordinates. Post-fix the
// engine lock serializes; pre-fix nothing does (stale accept).
func sigSubjectBinderNoLock(r sdk.ApprovalReader, in flowIn) (sdk.ApprovalSubject[string], error) {
	var id, view string
	var rev uint64
	if err := r.DB().QueryRow(context.Background(),
		`SELECT id, rev, view FROM sig_subject WHERE id = $1`, in.ID).Scan(&id, &rev, &view); err != nil {
		return sdk.ApprovalSubject[string]{}, err
	}
	return sdk.ApprovalSubject[string]{ID: id, Revision: rev, View: view,
		Lock: sdk.ApprovalSubjectRef{Table: "sig_subject", Key: map[string]any{"id": in.ID}}}, nil
}

var sigApprNlDecl = sdk.Approval[flowIn, string, string]("sig.apprnl",
	sdk.NoExpiry(), sdk.BindTo(sigSubjectBinderNoLock))

// newSigWorldWT binds a Wait + marked applying-Tx flow (the
// F-03 admissible shape): gate waits for signal, apply runs
// TxApprovalAs recording the decision into sig_apply_probe.
func newSigWorldWT(t *testing.T, op, signal string) *sigWorld {
	t.Helper()
	w := newFlowWorld(t)
	w.host.BindGrants(w.grants)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	w.host.BindRiverClient(client)
	app := sdk.New("sig-" + op)
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec, sdk.WithSignals(signal),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m := flowtranslate.Manifest{Flow: op, Handler: "sigHandlerWT",
		Sites: []flowtranslate.Site{
			{Name: "gate", Verb: "Wait", Signal: signal},
			{Name: "apply", Verb: "Tx", Approval: signal},
		},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if _, err := w.pool.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS sig_apply_probe
(flow_key TEXT PRIMARY KEY, decision TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	_, _ = w.pool.Exec(context.Background(), `TRUNCATE sig_apply_probe`)
	return newSigWorldBound(t, w, client, app, op, spec, ref, m, sigWTHandler(signal))
}

// sigWTHandler is the standard Wait→TxApproval handler (applies
// the consumed decision into sig_apply_probe).
func sigWTHandler(signal string) func(sdk.Run, flowIn) (flowOut, error) {
	return func(ctx sdk.Run, in flowIn) (flowOut, error) {
		sig, err := sdk.WaitAs[string](ctx, "gate", sdk.Signal[string]{Name: signal})
		if err != nil {
			return flowOut{}, err
		}
		out, err := sdk.TxApprovalAs[string](ctx, "apply", signal, func(wr sdk.Writer) (string, error) {
			if _, err := wr.DB().Exec(wr.Context(),
				`INSERT INTO sig_apply_probe(flow_key, decision) VALUES ($1, $2)
ON CONFLICT DO NOTHING`, "sig:"+in.ID, sig); err != nil {
				return "", err
			}
			return sig + in.ID, nil
		})
		if err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: out}, nil
	}
}

// TestApprovalLockRefValidation (hermetic): coordinate shapes
// admit/quote/canonicalize exactly (injection refused, JSON
// round-trip stable, non-scalars refused).
func TestApprovalLockRefValidation(t *testing.T) {
	good := sdk.ApprovalSubjectRef{Table: "app.sig_subject",
		Key: map[string]any{"id": "r1", "n": 7}}
	q, cols, vals, err := splitSubjectRef(good)
	if err != nil {
		t.Fatalf("good: %v", err)
	}
	if q != `"app"."sig_subject"` || len(cols) != 2 || cols[0] != "id" || cols[1] != "n" {
		t.Fatalf("quoted=%s cols=%v", q, cols)
	}
	if vals[0] != "r1" || vals[1] != int64(7) {
		t.Fatalf("vals=%v (%T,%T)", vals, vals[0], vals[1])
	}
	enc, err := encodeSubjectKey(good.Key)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := decodeSubjectKey(enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec["id"] != "r1" || dec["n"] != int64(7) {
		t.Fatalf("round-trip=%v", dec)
	}
	bads := []sdk.ApprovalSubjectRef{
		{},           // empty table
		{Table: "t"}, // empty key
		{Table: "t; DROP TABLE t;--", Key: map[string]any{"id": "x"}}, // injection
		{Table: "t", Key: map[string]any{"a\" OR \"1\"=\"1": "x"}},    // column injection
		{Table: "t", Key: map[string]any{"id": 1.5}},                  // non-integral
		{Table: "t", Key: map[string]any{"id": true}},                 // bool
		{Table: "t", Key: map[string]any{"id": nil}},                  // nil
		{Table: ".t", Key: map[string]any{"id": "x"}},                 // leading dot
	}
	for i, b := range bads {
		if _, _, _, err := splitSubjectRef(b); err == nil {
			t.Fatalf("bad[%d] ACCEPTED: %+v", i, b)
		}
	}
	// Value-bads refuse at the value layer too (encode path).
	for _, v := range []any{1.5, true, nil, []string{"x"}} {
		if _, err := canonicalKey(v); err == nil {
			t.Fatalf("value %v (%T) ACCEPTED", v, v)
		}
		if _, err := encodeSubjectKey(map[string]any{"id": v}); err == nil {
			t.Fatalf("encode value %v ACCEPTED", v)
		}
	}
}

// TestApprovalAdmissionRequiresApplyingTx: an approval flow
// with NO marked applying Tx is inadmissible (BindApproval
// refuses) — an unmarked flow could apply stale decisions
// through a plain Tx with no engine check.
func TestApprovalAdmissionRequiresApplyingTx(t *testing.T) {
	w := newSigWorld(t, "t.sigunmarked", "sig.appr")
	err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinderNoLock})
	if err == nil {
		t.Fatal("BindApproval ACCEPTED an approval flow with no applying Tx (must refuse)")
	}
	if !strings.Contains(err.Error(), "applying") {
		t.Fatalf("refusal = %v (must name the applying-Tx rule)", err)
	}
}

// TestSignalRace202NoLock: the §20.2 race with a NON-LOCKING
// binder (mutation-first commit order, repeated). Post-fix the
// ENGINE lock serializes (delivery blocks on the uncommitted
// bump, then stale-rejects + reshows). Pre-fix nothing
// serializes (deterministic stale ACCEPT).
func TestSignalRace202NoLock(t *testing.T) {
	for i := 0; i < 3; i++ {
		raceMutationFirst(t, i)
	}
}

// TestSignalRace202DeliveryFirst: the delivery-first commit
// order (repeated) — a delivery that commits before the
// mutation legitimately accepts the old revision (precision:
// the engine lock must not break valid accepts).
func TestSignalRace202DeliveryFirst(t *testing.T) {
	for i := 0; i < 3; i++ {
		w := newSigWorldWT(t, "t.sigdfirst", "sig.apprnl")
		if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
			Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
			t.Fatal(err)
		}
		putSigSubject(t, w, "r1", 1, "rv1")
		parkSignalFlow(t, w, "ten1", "r1", "requester-u")
		if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-r1", "sig.apprnl", "", "approve"); err != nil {
			t.Fatalf("iter %d deliver: %v", i, err)
		}
		// Mutation AFTER the accept commits freely (the accept
		// linearized first — a later apply would void, but the
		// accept itself stands).
		putSigSubject(t, w, "r1", 2, "rv2")
		if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:r1'`); n != 1 {
			t.Fatalf("iter %d: signal rows = %d (want 1 — legit accept)", i, n)
		}
		var rev uint64
		_ = w.pool.QueryRow(context.Background(), `SELECT subject_revision FROM miniapp_approval_accepts
WHERE tenant_id = 'ten1' AND flow_key = 'sig:r1'`).Scan(&rev)
		if rev != 1 {
			t.Fatalf("iter %d: accepted rev = %d (want pinned 1)", i, rev)
		}
	}
}

func raceMutationFirst(t *testing.T, iter int) {
	t.Helper()
	w := newSigWorldWT(t, "t.sigracenl", "sig.apprnl")
	// Gated non-locking binder: the park bind passes; the
	// delivery bind signals post-read, then holds the deliver
	// tx open until the test commits the bump (deterministic
	// mid-tx mutation pre-fix; post-fix the engine lock orders
	// it before the bind ever runs).
	entered := make(chan struct{})
	gate := make(chan struct{})
	var enterOnce, gateOnce sync.Once
	var calls atomic.Int32
	binder := func(r sdk.ApprovalReader, in flowIn) (sdk.ApprovalSubject[string], error) {
		var id, view string
		var rev uint64
		if err := r.DB().QueryRow(context.Background(),
			`SELECT id, rev, view FROM sig_subject WHERE id = $1`, in.ID).Scan(&id, &rev, &view); err != nil {
			return sdk.ApprovalSubject[string]{}, err
		}
		if calls.Add(1) > 1 {
			enterOnce.Do(func() { close(entered) })
			<-gate
		}
		return sdk.ApprovalSubject[string]{ID: id, Revision: rev, View: view,
			Lock: sdk.ApprovalSubjectRef{Table: "sig_subject", Key: map[string]any{"id": in.ID}}}, nil
	}
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: binder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "r1", 1, "rv1")
	parkSignalFlow(t, w, "ten1", "r1", "requester-u")
	ctx := context.Background()
	// txA: uncommitted subject bump (holds the row lock).
	txA, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, txA, "ten1")
	defer func() { _ = txA.Rollback(ctx) }()
	if _, err := txA.Exec(ctx, `UPDATE sig_subject SET rev = 2, view = 'rv2' WHERE id = 'r1'`); err != nil {
		t.Fatal(err)
	}
	// Deliver in background (manual tx: commit on
	// accept/reject/conflict like deliverInTx).
	type rout struct {
		err error
	}
	done := make(chan rout, 1)
	go func() {
		tx, err := w.pool.Begin(ctx)
		if err != nil {
			done <- rout{err}
			return
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten1', true)"); err != nil {
			done <- rout{err}
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		derr := w.host.DeliverHookFor(tx, w.client, "ten1", "manager-m").DeliverSignal(
			nil, "test", "v1:exec-r1", "sig.apprnl", "", "approve")
		var rej *DeliveryRejected
		var conf *DeliveryConflict
		if derr == nil || errors.As(derr, &rej) || errors.As(derr, &conf) {
			if err := tx.Commit(ctx); err != nil {
				derr = err
			}
		}
		done <- rout{derr}
	}()
	// Dual barrier (deterministic both sides): post-fix the
	// engine FOR SHARE blocks (pg_locks); pre-fix nothing
	// blocks and the binder signals post-read.
	deadline := time.Now().Add(30 * time.Second)
	barrier := ""
	for barrier == "" {
		var n int
		if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE NOT granted`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n >= 1 {
			barrier = "lock"
			break
		}
		select {
		case <-entered:
			barrier = "bind"
		default:
		}
		if barrier != "" {
			break
		}
		select {
		case r := <-done:
			t.Fatalf("deliver finished before barrier: %v", r.err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("deliver neither blocked nor bound")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Commit the bump, release the binder, await the verdict.
	t.Logf("iter %d race barrier: %s (lock = engine serialized; bind = nothing blocked)", iter, barrier)
	if err := txA.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	gateOnce.Do(func() { close(gate) })
	r := <-done
	var rej *DeliveryRejected
	if !errors.As(r.err, &rej) || !strings.Contains(r.err.Error(), "stale") {
		t.Fatalf("iter %d race (%s barrier): err = %v, want stale reject", iter, barrier, r.err)
	}
	var rev uint64
	var view string
	if err := w.pool.QueryRow(ctx, `SELECT subject_revision, view_json::text FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:r1'`).Scan(&rev, &view); err != nil {
		t.Fatal(err)
	}
	if rev != 2 {
		t.Fatalf("binding rev = %d, want re-shown 2", rev)
	}
	if view != `"rv2"` {
		t.Fatalf("binding view = %s, want re-shown \"rv2\"", view)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:r1'`); n != 0 {
		t.Fatalf("signal rows = %d (stale race must consume nothing)", n)
	}
}

// TestApprovalApplyVoid: subject mutates AFTER acceptance but
// BEFORE the applying Tx → the Tx voids (terminal FAILED
// "approval-void", NOTHING applied — the decision authorizes
// only the accepted revision).
func TestApprovalApplyVoid(t *testing.T) {
	w := newSigWorldWT(t, "t.sigvoid", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "v1", 1, "vv1")
	parkSignalFlow(t, w, "ten1", "v1", "requester-u")
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-v1", "sig.apprnl", "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	// Post-acceptance mutation (committed before the apply turn).
	putSigSubject(t, w, "v1", 2, "vv2")
	if err := driveFlow(t, w.host, "ten1", "sig:v1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:v1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed (void approval)", st)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM sig_apply_probe WHERE flow_key = 'sig:v1'`); n != 0 {
		t.Fatalf("probe rows = %d (void Tx must apply NOTHING)", n)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.approval-void" && e.Outcome == "failed" &&
			strings.Contains(e.Details["detail"], "rev") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no approval-void audit naming revisions (events: %+v)", w.audit.Events())
	}
}

// TestApprovalApplyClean (precision): no post-acceptance drift
// → the applying Tx commits (decision applied exactly once).
func TestApprovalApplyClean(t *testing.T) {
	w := newSigWorldWT(t, "t.sigclean", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "c1", 1, "cv1")
	parkSignalFlow(t, w, "ten1", "c1", "requester-u")
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-c1", "sig.apprnl", "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:c1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:c1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed", st)
	}
	var decision string
	if err := w.pool.QueryRow(context.Background(), `SELECT decision FROM sig_apply_probe
WHERE flow_key = 'sig:c1'`).Scan(&decision); err != nil {
		t.Fatalf("probe missing: %v", err)
	}
	if decision != "approve" {
		t.Fatalf("decision = %q", decision)
	}
}

// TestApprovalCrashAtomic: rollback of an accept (or a
// reshow-reject) leaves zero delivery residue — signal,
// identity, resume, audit AND the accept record all vanish;
// the binding keeps its pre-tx state.
func TestApprovalCrashAtomic(t *testing.T) {
	w := newSigWorldWT(t, "t.sigatomic", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "a1", 1, "av1")
	parkSignalFlow(t, w, "ten1", "a1", "requester-u")
	ctx := context.Background()
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, tx, "ten1")
	if err := w.host.DeliverHookFor(tx, w.client, "ten1", "manager-m").DeliverSignal(
		nil, "test", "v1:exec-a1", "sig.apprnl", "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for name, q := range map[string]string{
		"signals":  `SELECT count(*) FROM durable_signals WHERE tenant_id = 'ten1'`,
		"identity": `SELECT count(*) FROM miniapp_delivery_identities WHERE tenant_id = 'ten1'`,
		"resume":   `SELECT count(*) FROM river_job WHERE kind = 'durable-resume'`,
		"audit":    `SELECT count(*) FROM kernel_audit_events WHERE tenant = 'ten1' AND action = 'flow.deliver'`,
		"accepts":  `SELECT count(*) FROM miniapp_approval_accepts WHERE tenant_id = 'ten1'`,
	} {
		if n := sigCount(t, w, q); n != 0 {
			t.Fatalf("%s rows = %d after rollback (want 0)", name, n)
		}
	}
	// Reshow-reject rollback: the binding keeps rev1.
	putSigSubject(t, w, "a1", 2, "av2")
	tx2, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, tx2, "ten1")
	derr := w.host.DeliverHookFor(tx2, w.client, "ten1", "manager-m").DeliverSignal(
		nil, "test", "v1:exec-a1", "sig.apprnl", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(derr, &rej) {
		t.Fatalf("reshow deliver err = %v (want reject)", derr)
	}
	if err := tx2.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var rev uint64
	if err := w.pool.QueryRow(ctx, `SELECT subject_revision FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:a1'`).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if rev != 1 {
		t.Fatalf("binding rev = %d after reshow-rollback (want 1)", rev)
	}
}

// TestApprovalInadmissiblePark: a binder naming no lockable
// row fails the wait-park TERMINALLY (approval-inadmissible —
// a deterministic Miniapp bug, never a redrive loop).
func TestApprovalInadmissiblePark(t *testing.T) {
	w := newSigWorldWT(t, "t.sigina", "sig.apprnl")
	rowless := func(r sdk.ApprovalReader, in flowIn) (sdk.ApprovalSubject[string], error) {
		return sdk.ApprovalSubject[string]{ID: in.ID, Revision: 1, View: "v"}, nil
	}
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: rowless}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "n1", 1, "nv1")
	ctx := context.Background()
	putFlowIntake(t, w.pool, "ten1", w.op, "sig:n1", "fp-n1", "requester-u", 1)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs
(exec_ref, tenant_id, operation, logical_key) VALUES ($1, $2, $3, $4)`,
		"v1:exec-n1", "ten1", w.op, "sig:n1"); err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Create(ctx, "ten1", w.op, "sig:n1", []byte(`{"id":"n1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:n1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:n1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed (inadmissible)", st)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:n1'`); n != 0 {
		t.Fatalf("binding rows = %d (inadmissible park binds nothing)", n)
	}
}

// TestApprovalSubjectMissing: the subject row vanishes between
// park and delivery → reject (fail closed — never approve
// nothing), nothing consumed.
func TestApprovalSubjectMissing(t *testing.T) {
	w := newSigWorldWT(t, "t.sigmiss", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "m1", 1, "mv1")
	parkSignalFlow(t, w, "ten1", "m1", "requester-u")
	if _, err := w.pool.Exec(context.Background(), `DELETE FROM sig_subject WHERE id = 'm1'`); err != nil {
		t.Fatal(err)
	}
	err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-m1", "sig.apprnl", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "no longer exists") {
		t.Fatalf("missing: err = %v, want subject-missing reject", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:m1'`); n != 0 {
		t.Fatalf("signal rows = %d", n)
	}
}

// TestApprovalCoordsAdopt: a pre-enforcement binding (NULL
// coordinates) adopts from the current bind (same subject ID)
// and proceeds — one funky delivery converges the row.
func TestApprovalCoordsAdopt(t *testing.T) {
	w := newSigWorldWT(t, "t.sigadopt", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "d1", 1, "dv1")
	parkSignalFlow(t, w, "ten1", "d1", "requester-u")
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_approval_bindings
SET subject_table = NULL, subject_key = NULL
WHERE tenant_id = 'ten1' AND flow_key = 'sig:d1'`); err != nil {
		t.Fatal(err)
	}
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-d1", "sig.apprnl", "", "approve"); err != nil {
		t.Fatalf("adopt deliver: %v", err)
	}
	var tbl string
	if err := w.pool.QueryRow(ctx, `SELECT subject_table FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:d1'`).Scan(&tbl); err != nil {
		t.Fatal(err)
	}
	if tbl != "sig_subject" {
		t.Fatalf("adopted table = %q", tbl)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:d1'`); n != 1 {
		t.Fatalf("signal rows = %d (want 1)", n)
	}
}

// TestApprovalCoordsMalformed: corrupted pinned coordinates
// reject inadmissible (fail closed — never lock a row the
// engine cannot name exactly).
func TestApprovalCoordsMalformed(t *testing.T) {
	w := newSigWorldWT(t, "t.sigmal", "sig.apprnl")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.apprnl", NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "x1", 1, "xv1")
	parkSignalFlow(t, w, "ten1", "x1", "requester-u")
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_approval_bindings
SET subject_table = 'sig_subject; DROP TABLE sig_subject;--'
WHERE tenant_id = 'ten1' AND flow_key = 'sig:x1'`); err != nil {
		t.Fatal(err)
	}
	err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-x1", "sig.apprnl", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "inadmissible") {
		t.Fatalf("malformed: err = %v, want inadmissible reject", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM sig_subject`); n != 1 {
		t.Fatalf("subject rows = %d (injection must not execute)", n)
	}
}

// TestApprovalMarkPosition: a mark NOT after the approval's
// Wait (or no Wait at all) refuses at BindApproval.
func TestApprovalMarkPosition(t *testing.T) {
	w := newFlowWorld(t)
	w.host.BindGrants(w.grants)
	app := sdk.New("sig-markpos")
	op := "t.sigmarkpos"
	signal := "sig.apprnl"
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec, sdk.WithSignals(signal),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	// Tx mark BEFORE the Wait (positions 0 < 1).
	m := flowtranslate.Manifest{Flow: op, Handler: "h",
		Sites: []flowtranslate.Site{
			{Name: "early", Verb: "Tx", Approval: signal},
			{Name: "gate", Verb: "Wait", Signal: signal},
		},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	handler := func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil }
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: handler}); err != nil {
		t.Fatal(err)
	}
	err := BindApproval(w.host, op, ApprovalBinding[flowIn, string, string]{
		Name: signal, NoExpiry: true, Binder: sigSubjectBinderNoLock})
	if err == nil {
		t.Fatal("BindApproval ACCEPTED a pre-Wait mark (must refuse)")
	}
	if !strings.Contains(err.Error(), "applying") {
		t.Fatalf("refusal = %v (must name the applying-Tx rule)", err)
	}
}

// TestApprovalMarkMirror: runtime signal ≠ translator pin is
// divergence (fail closed — translator/runtime skew never
// silently applies).
func TestApprovalMarkMirror(t *testing.T) {
	w := newFlowWorld(t)
	w.host.BindGrants(w.grants)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	w.host.BindRiverClient(client)
	app := sdk.New("sig-mirror")
	op := "t.sigmirror"
	signal := "sig.apprnl"
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec, sdk.WithSignals(signal),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m := flowtranslate.Manifest{Flow: op, Handler: "h",
		Sites: []flowtranslate.Site{
			{Name: "gate", Verb: "Wait", Signal: signal},
			{Name: "apply", Verb: "Tx", Approval: signal},
		},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	// Handler lies about the signal at runtime (skew simulation).
	handler := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		sig, err := sdk.WaitAs[string](ctx, "gate", sdk.Signal[string]{Name: signal})
		if err != nil {
			return flowOut{}, err
		}
		_, err = sdk.TxApprovalAs[string](ctx, "apply", "sig.WRONG", func(wr sdk.Writer) (string, error) {
			return sig, nil
		})
		if err != nil {
			return flowOut{}, err
		}
		return flowOut{}, nil
	}
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: handler}); err != nil {
		t.Fatal(err)
	}
	def, err := w.host.DefinitionFor(op)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	sw := &sigWorld{flowWorld: w, app: app, op: op, client: client}
	if err := BindApproval(w.host, op, ApprovalBinding[flowIn, string, string]{
		Name: signal, NoExpiry: true, Binder: sigSubjectBinderNoLock}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, sw, "w1", 1, "wv1")
	parkSignalFlow(t, sw, "ten1", "w1", "requester-u")
	if err := deliverInTx(t, sw, "ten1", "manager-m", "v1:exec-w1", signal, "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:w1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:w1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed (divergence)", st)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.divergence" && e.Outcome == "failed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no divergence audit (events: %+v)", w.audit.Events())
	}
}

// sigApprGrantDecl declares the permission-bearing approval used by the
// apply-time grant recheck test.
var sigApprGrantDecl = sdk.Approval[flowIn, string, string]("sig.apprgrant",
	sdk.RequirePermission("sig.decide"), sdk.NoExpiry(), sdk.BindTo(sigSubjectBinderNoLock))

// TestApprovalGrantRecheckedAtApply: Owner decision 2026-12-21. The grant
// that authorized the approval is re-read in the applying transaction; a
// revocation after acceptance voids the approval and applies nothing. The
// positive control proves the recheck does not over-deny a live grant.
func TestApprovalGrantRecheckedAtApply(t *testing.T) {
	for _, tc := range []struct {
		name       string
		revoke     bool
		wantStatus string
		wantProbe  int
	}{
		{"grant held", false, "completed", 1},
		{"grant revoked", true, "failed", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newSigWorldWT(t, "t.siggrant", "sig.apprgrant")
			if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
				Name: "sig.apprgrant", Permission: "sig.decide", NoExpiry: true,
				Binder: sigSubjectBinderNoLock}); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			for _, subj := range []string{"manager-m", "requester-u"} {
				if err := w.grants.Grant(ctx, "ten1", subj, "op:"+w.op, "sig.decide"); err != nil {
					t.Fatal(err)
				}
			}
			putSigSubject(t, w, "g1", 1, "gv1")
			parkSignalFlow(t, w, "ten1", "g1", "requester-u")
			if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-g1", "sig.apprgrant", "", "approve"); err != nil {
				t.Fatalf("deliver: %v", err)
			}
			if tc.revoke {
				if err := w.grants.Revoke(ctx, "ten1", "requester-u", "op:"+w.op, "sig.decide"); err != nil {
					t.Fatal(err)
				}
			}
			if err := driveFlow(t, w.host, "ten1", "sig:g1"); err != nil {
				t.Fatalf("drive: %v", err)
			}
			var st string
			if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:g1'`).Scan(&st); err != nil {
				t.Fatal(err)
			}
			if st != tc.wantStatus {
				t.Fatalf("status = %s, want %s", st, tc.wantStatus)
			}
			if n := sigCount(t, w, `SELECT count(*) FROM sig_apply_probe WHERE flow_key = 'sig:g1'`); n != tc.wantProbe {
				t.Fatalf("probe rows = %d, want %d", n, tc.wantProbe)
			}
		})
	}
}
