package execb

// AP1-D-03 signal + approval delivery battery (v3 §10/§20.2):
// bind mirror-checks, the §10.8 validation matrix over the real
// mutation path, the §20.2 linearizability race, crash-Deliver
// atomicity, and the approval E2E. DB legs need
// TEST_MINIAPP_DATABASE_URL (newFlowWorld); the bind table is
// pure (no DB — Host built structurally, same package).
//
// Signal names are process-global (sdk registry): every name
// here is unique across the test binary (D-01 owns "approve").

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

// D-03 signal decls (each name bound in exactly one test unless
// noted; Repeat+NoExpiry unless the leg needs otherwise).
var (
	sigAcceptDecl = sdk.NewSignal[string]("sig.accept", sdk.Repeat(), sdk.NoExpiry())
	sigOnceDecl   = sdk.NewSignal[string]("sig.oneshot", sdk.Once(), sdk.NoExpiry())
	sigGuardDecl  = sdk.NewSignal[string]("sig.guard", sdk.Repeat(), sdk.NoExpiry(),
		sdk.RequirePermission("sig.use"))
	sigShortDecl = sdk.NewSignal[string]("sig.short", sdk.Repeat(), sdk.Expires(time.Nanosecond))
	sigLongDecl  = sdk.NewSignal[string]("sig.long", sdk.Repeat(), sdk.Expires(time.Hour))
	sigPolDecl   = sdk.NewSignal[string]("sig.pol", sdk.Repeat(), sdk.NoExpiry(),
		sdk.Authorize(sigAllowAll))
	sigDenyDecl = sdk.NewSignal[string]("sig.deny", sdk.Repeat(), sdk.NoExpiry(),
		sdk.Authorize(sigDenyAll))
	sigRaceDecl = sdk.NewSignal[string]("sig.race", sdk.Repeat(), sdk.NoExpiry())
	sigKillDecl = sdk.NewSignal[string]("sig.kill", sdk.Repeat(), sdk.NoExpiry())
	sigCmdDecl  = sdk.NewSignal[string]("sig.cmd", sdk.Repeat(), sdk.NoExpiry())
	sigTxcbDecl = sdk.NewSignal[string]("sig.txcb", sdk.Repeat(), sdk.NoExpiry())
	sigToDecl   = sdk.NewSignal[string]("sig.to", sdk.Repeat(), sdk.Expires(time.Hour))

	sigApprDecl = sdk.Approval[flowIn, string, string]("sig.appr",
		sdk.NoExpiry(), sdk.BindTo(sigSubjectBinder))
	sigEchoDecl = sdk.Approval[flowIn, string, sigDecision]("sig.echo",
		sdk.NoExpiry(), sdk.BindTo(sigSubjectBinder), sdk.Authorize(sigEchoAuth))
)

func sigAllowAll(r sdk.SignalPolicyReader, principal string, v string) error { return nil }

// sigDecision echoes the reviewed revision (blind-retry guard).
type sigDecision struct {
	Rev uint64 `json:"rev"`
	OK  bool   `json:"ok"`
}

// NOTE: test-only scoping (tenant + signal hardcoded — one parked
// echo-flow per test, tables truncated between). Production
// authorizers scope by value-carried keys; the mechanism proven
// here (authorizer reads the binding row, enforces the echo) is
// what matters.
func sigEchoAuth(r sdk.SignalPolicyReader, principal string, d sigDecision) error {
	var rev uint64
	if err := r.DB().QueryRow(context.Background(),
		`SELECT subject_revision FROM miniapp_approval_bindings
WHERE tenant_id = $1 AND signal = 'sig.echo'`, "ten1").Scan(&rev); err != nil {
		return err
	}
	if d.Rev != rev {
		return fmt.Errorf("decision echoes rev %d, binding shows %d", d.Rev, rev)
	}
	return nil
}

// sigSubjectBinder resolves the probe subject (locking read +
// engine lock coordinates). Post-F-03 the ENGINE holds the
// subject row FOR SHARE (the §20.2 linearization peer); the
// binder's own FOR SHARE stays as defense-in-depth (kept
// deliberately — the locking-BindTo leg must keep passing).
func sigSubjectBinder(r sdk.ApprovalReader, in flowIn) (sdk.ApprovalSubject[string], error) {
	var id, view string
	var rev uint64
	if err := r.DB().QueryRow(context.Background(),
		`SELECT id, rev, view FROM sig_subject WHERE id = $1 FOR SHARE`, in.ID).Scan(&id, &rev, &view); err != nil {
		return sdk.ApprovalSubject[string]{}, err
	}
	return sdk.ApprovalSubject[string]{ID: id, Revision: rev, View: view,
		Lock: sdk.ApprovalSubjectRef{Table: "sig_subject", Key: map[string]any{"id": in.ID}}}, nil
}

// sigWorld binds one flow + one signal over newFlowWorld (hand-built
// manifest — the engine battery; translator fidelity is proven
// separately (dtx/killflow precedent)).
type sigWorld struct {
	*flowWorld
	app    *sdk.App
	op     string
	client *river.Client[pgx.Tx]
}

func newSigWorld(t *testing.T, op, signal string) *sigWorld {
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
	m := flowtranslate.Manifest{Flow: op, Handler: "sigHandler",
		Sites:  []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: signal}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	handler := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		sig, err := sdk.WaitAs[string](ctx, "gate", sdk.Signal[string]{Name: signal})
		if err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: sig + in.ID}, nil
	}
	return newSigWorldBound(t, w, client, app, op, spec, ref, m, handler)
}

// newSigWorldBound finishes sig-world wiring with an explicit handler.
func newSigWorldBound(t *testing.T, w *flowWorld, client *river.Client[pgx.Tx], app *sdk.App, op string, spec sdk.Spec[flowIn], ref sdk.AsyncOperationRef[flowIn], m flowtranslate.Manifest, handler func(sdk.Run, flowIn) (flowOut, error)) *sigWorld {
	t.Helper()
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: handler}); err != nil {
		t.Fatalf("bind flow: %v", err)
	}
	def, err := w.host.DefinitionFor(op)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	return &sigWorld{flowWorld: w, app: app, op: op, client: client}
}

// newSigWorldH binds the one-wait flow with a custom handler
// (timeout-path legs need AsTimeout handling).
func newSigWorldH(t *testing.T, op, signal string, handler func(sdk.Run, flowIn) (flowOut, error)) *sigWorld {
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
	m := flowtranslate.Manifest{Flow: op, Handler: "sigHandler",
		Sites:  []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: signal}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	return newSigWorldBound(t, w, client, app, op, spec, ref, m, handler)
}

// travelWaitDue rewrites a wait marker's due (deterministic time
// travel — no sleeps; the due-check reads the marker, the sweep
// reads the expiry row — both travel together).
func travelWaitDue(t *testing.T, w *sigWorld, tenant, key, signal string, due time.Time) {
	t.Helper()
	ctx := context.Background()
	raw, _ := json.Marshal(waitMarkerContent{Due: due.UTC().Format(time.RFC3339Nano)})
	stepID := waitSignalStepID(tenant, w.op, key, signal)
	tag, err := w.pool.Exec(ctx, `UPDATE miniapp_step_markers SET result = $1
WHERE step_id = $2`, raw, stepID)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("no wait marker for %s (park first)", signal)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_wait_expiries SET due = $1
WHERE tenant_id = $2 AND operation = $3 AND flow_key = $4 AND signal = $5`,
		due.UTC(), tenant, w.op, key, signal); err != nil {
		t.Fatal(err)
	}
}

func sigTimeoutHandler(signal string) func(sdk.Run, flowIn) (flowOut, error) {
	return func(ctx sdk.Run, in flowIn) (flowOut, error) {
		sig, err := sdk.WaitAs[string](ctx, "gate", sdk.Signal[string]{Name: signal})
		if err != nil {
			if _, ok := sdk.AsTimeout(err); ok {
				return flowOut{ID: "timed-out:" + in.ID}, nil
			}
			return flowOut{}, err
		}
		return flowOut{ID: sig + in.ID}, nil
	}
}

// parkSignalFlow starts intake + workflow row and drives to the
// parked wait (barrier: observed WAITING status).
func parkSignalFlow(t *testing.T, w *sigWorld, tenant, id, by string) {
	t.Helper()
	ctx := context.Background()
	key := "sig:" + id
	putFlowIntake(t, w.pool, tenant, w.op, key, "fp-"+id, by, 1)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs
(exec_ref, tenant_id, operation, logical_key) VALUES ($1, $2, $3, $4)`,
		"v1:exec-"+id, tenant, w.op, key); err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Create(ctx, tenant, w.op, key, []byte(`{"id":"`+id+`"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, tenant, key); err != nil {
		t.Fatalf("drive to park: %v", err)
	}
	// Park commits in the turn (no async leg): status is
	// observable immediately after a nil drive (no polling).
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = $1 AND id = $2`, tenant, key).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "waiting" {
		t.Fatalf("flow status = %s, want waiting", st)
	}
}

// armTestTx arms a test-begun tx with the tenant GUC (G2-06
// F-02): production deliver paths arm via setupTaskTx; test
// txs begun bare must do the same before DeliverHookFor, or
// InsertSignalTx's arm verification fails closed.
func armTestTx(t *testing.T, ctx context.Context, tx pgx.Tx, tenant string) {
	t.Helper()
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenant); err != nil {
		t.Fatalf("arm test tx: %v", err)
	}
}

// deliverInTx runs one DeliverSignal inside a tx. Delivery
// outcomes (reject/conflict) COMMIT — they are business outcomes
// whose side writes (reshow, audit) must persist; only real
// errors roll back. (Callers return rejections as VALUES, not
// failures — the control-type contract.)
func deliverInTx(t *testing.T, w *sigWorld, tenant, principal, ref, signal, eventID string, value any) error {
	t.Helper()
	ctx := context.Background()
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, tx, tenant)
	defer func() { _ = tx.Rollback(ctx) }()
	hook := w.host.DeliverHookFor(tx, w.client, tenant, principal)
	derr := hook.DeliverSignal(nil, "test", ref, signal, eventID, value)
	var rej *DeliveryRejected
	var conf *DeliveryConflict
	if derr == nil || errors.As(derr, &rej) || errors.As(derr, &conf) {
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return derr
}

func sigCount(t *testing.T, w *sigWorld, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestSignalBindMirror is the pure bind table (no DB): every
// mirror dimension rejects on mismatch, accepts on match.
func TestSignalBindMirror(t *testing.T) {
	declOnce := sdk.NewSignal[string]("sig.m.once", sdk.Once(), sdk.NoExpiry())
	declRep := sdk.NewSignal[string]("sig.m.rep", sdk.Repeat(), sdk.NoExpiry())
	declPerm := sdk.NewSignal[string]("sig.m.perm", sdk.Repeat(), sdk.NoExpiry(),
		sdk.RequirePermission("p.use"))
	declExp := sdk.NewSignal[string]("sig.m.exp", sdk.Repeat(), sdk.Expires(time.Minute))
	declAuth := sdk.NewSignal[string]("sig.m.auth", sdk.Repeat(), sdk.NoExpiry(),
		sdk.Authorize(sigAllowAll))
	declAppr := sdk.Approval[flowIn, string, string]("sig.m.appr",
		sdk.NoExpiry(), sdk.BindTo(sigSubjectBinder))
	_ = declOnce
	_ = declRep
	_ = declPerm
	_ = declExp
	_ = declAuth
	_ = declAppr

	mkHost := func(subs ...string) *Host {
		allowed := map[string]bool{}
		for _, s := range subs {
			allowed[s] = true
		}
		// F-03: the mock flow carries a marked applying Tx
		// (forced-mark admission needs manifest order).
		m := flowtranslate.Manifest{Flow: "o", Handler: "h",
			Sites: []flowtranslate.Site{
				{Name: "gate", Verb: "Wait", Signal: "sig.m.appr"},
				{Name: "apply", Verb: "Tx", Approval: "sig.m.appr"},
			},
			Subset: flowtranslate.SubsetVersion}
		return &Host{flowVersions: map[string]map[int]boundFlow{"o": {1: {signals: allowed, manifest: m}}}}
	}
	all := []string{"sig.m.once", "sig.m.rep", "sig.m.perm", "sig.m.exp", "sig.m.auth", "sig.m.appr"}

	if err := BindSignal(mkHost(all...), "o", SignalBinding[string]{
		Name: "sig.m.once", Mode: sdk.DeliveryOnce, NoExpiry: true}); err != nil {
		t.Fatalf("positive once: %v", err)
	}
	if err := BindSignal(mkHost(all...), "o", SignalBinding[string]{
		Name: "sig.m.rep", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatalf("positive repeat: %v", err)
	}
	if err := BindSignal(mkHost(all...), "o", SignalBinding[string]{
		Name: "sig.m.auth", Mode: sdk.DeliveryRepeat, NoExpiry: true, Authorize: sigAllowAll}); err != nil {
		t.Fatalf("positive auth: %v", err)
	}
	if err := BindApproval(mkHost(all...), "o", ApprovalBinding[flowIn, string, string]{
		Name: "sig.m.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatalf("positive approval: %v", err)
	}
	bads := []struct {
		name string
		fn   func(*Host) error
		want string
	}{
		{"mode", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.once", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "mode mismatch"},
		{"perm", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.perm", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "permission mismatch"},
		{"expiry", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.exp", Mode: sdk.DeliveryRepeat, Expiry: time.Hour})
		}, "expiry mismatch"},
		{"auth-presence", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.auth", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "authorizer presence"},
		{"auth-identity", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.auth", Mode: sdk.DeliveryRepeat, NoExpiry: true, Authorize: sigDenyAll})
		}, "authorizer mismatch"},
		{"approval-as-signal", func(h *Host) error {
			return BindSignal(h, "o", SignalBinding[string]{Name: "sig.m.appr", Mode: sdk.DeliveryOnce, NoExpiry: true})
		}, "BindApproval"},
		{"signal-as-approval", func(h *Host) error {
			return BindApproval(h, "o", ApprovalBinding[flowIn, string, string]{Name: "sig.m.rep", NoExpiry: true, Binder: sigSubjectBinder})
		}, "BindSignal"},
		{"binder-nil", func(h *Host) error {
			return BindApproval(h, "o", ApprovalBinding[flowIn, string, string]{Name: "sig.m.appr", NoExpiry: true})
		}, "without Binder"},
		{"unsubscribed", func(h *Host) error {
			return BindSignal(mkHost(), "o", SignalBinding[string]{Name: "sig.m.rep", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "not subscribed"},
		{"unknown-flow", func(h *Host) error {
			return BindSignal(h, "nope", SignalBinding[string]{Name: "sig.m.rep", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "unbound flow"},
		{"unknown-decl", func(h *Host) error {
			return BindSignal(mkHost("sig.m.ghost"), "o", SignalBinding[string]{Name: "sig.m.ghost", Mode: sdk.DeliveryRepeat, NoExpiry: true})
		}, "not declared"},
	}
	for _, c := range bads {
		if err := c.fn(mkHost(all...)); err == nil {
			t.Errorf("%s: ACCEPTED — must diagnose", c.name)
		} else if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v lacks %q", c.name, err, c.want)
		}
	}
}

func sigDenyAll(r sdk.SignalPolicyReader, principal string, v string) error {
	return fmt.Errorf("denied")
}

// TestSignalDeliverAccept proves the accept path end to end:
// park → deliver → signal row + identity row + resume job +
// audit → drive consumes → flow completes with the payload.
func TestSignalDeliverAccept(t *testing.T) {
	w := newSigWorld(t, "t.sigaccept", "sig.accept")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.accept", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "a1", "u1")
	if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-a1", "sig.accept", "e1", "hello"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:a1' AND channel = 'sig.accept'`); n != 1 {
		t.Fatalf("signal rows = %d, want 1", n)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM miniapp_delivery_identities
WHERE tenant_id = 'ten1' AND flow_key = 'sig:a1'`); n != 1 {
		t.Fatalf("identity rows = %d, want 1", n)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM river_job WHERE kind = 'durable-resume'`); n != 1 {
		t.Fatalf("resume jobs = %d, want 1", n)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM kernel_audit_events
WHERE tenant = 'ten1' AND action = 'flow.deliver' AND outcome = 'accepted'`); n != 1 {
		t.Fatalf("accept audits = %d, want 1", n)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:a1"); err != nil {
		t.Fatalf("drive consume: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:a1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed", st)
	}
	var out []byte
	if err := w.pool.QueryRow(context.Background(), `SELECT result FROM durable_steps
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:a1' AND name = 'return'`).Scan(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "helloa1") {
		t.Fatalf("output = %s, want payload+id", out)
	}
}

// TestSignalDeliverConverge: same identity + same value twice →
// both nil, single signal row (no double insert, no second resume).
func TestSignalDeliverConverge(t *testing.T) {
	w := newSigWorld(t, "t.sigconv", "sig.accept")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.accept", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "c1", "u1")
	for i := 0; i < 2; i++ {
		if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-c1", "sig.accept", "e9", "same"); err != nil {
			t.Fatalf("deliver %d: %v", i, err)
		}
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:c1'`); n != 1 {
		t.Fatalf("signal rows = %d, want 1", n)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM miniapp_delivery_identities
WHERE tenant_id = 'ten1' AND flow_key = 'sig:c1'`); n != 1 {
		t.Fatalf("identity rows = %d, want 1", n)
	}
}

// TestSignalDeliverConflict: same identity + different value →
// DeliveryConflict (repeat); one-shot second distinct delivery →
// consumed-conflict; one-shot same-value re-delivery converges.
func TestSignalDeliverConflict(t *testing.T) {
	w := newSigWorld(t, "t.sigconf", "sig.accept")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.accept", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "k1", "u1")
	if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-k1", "sig.accept", "e1", "v1"); err != nil {
		t.Fatal(err)
	}
	err := deliverInTx(t, w, "ten1", "u1", "v1:exec-k1", "sig.accept", "e1", "v2")
	var conf *DeliveryConflict
	if !errors.As(err, &conf) {
		t.Fatalf("conflict leg: err = %v, want DeliveryConflict", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:k1'`); n != 1 {
		t.Fatalf("signal rows = %d, want 1 (conflict inserts nothing)", n)
	}

	w2 := newSigWorld(t, "t.sigonce", "sig.oneshot")
	if err := BindSignal(w2.host, w2.op, SignalBinding[string]{
		Name: "sig.oneshot", Mode: sdk.DeliveryOnce, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w2, "ten1", "o1", "u1")
	if err := deliverInTx(t, w2, "ten1", "u1", "v1:exec-o1", "sig.oneshot", "", "first"); err != nil {
		t.Fatal(err)
	}
	if err := deliverInTx(t, w2, "ten1", "u1", "v1:exec-o1", "sig.oneshot", "", "first"); err != nil {
		t.Fatalf("one-shot same-value redelivery: %v (must converge)", err)
	}
	err = deliverInTx(t, w2, "ten1", "u1", "v1:exec-o1", "sig.oneshot", "", "second")
	if !errors.As(err, &conf) {
		t.Fatalf("one-shot distinct: err = %v, want DeliveryConflict", err)
	}
	if !strings.Contains(err.Error(), "consumed") {
		t.Fatalf("one-shot distinct: err = %v, want consumed wording", err)
	}
}

// TestSignalDeliverRejects: the deterministic refusal table.
func TestSignalDeliverRejects(t *testing.T) {
	w := newSigWorld(t, "t.sigrej", "sig.accept")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.accept", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "r1", "u1")
	cases := []struct {
		name          string
		tenant, ref   string
		signal, event string
		value         any
		want          string
	}{
		{"unknown-ref", "ten1", "v1:exec-nope", "sig.accept", "e1", "x", "unknown execution"},
		{"cross-tenant", "ten2", "v1:exec-r1", "sig.accept", "e1", "x", "another tenant"},
		{"unbound-signal", "ten1", "v1:exec-r1", "sig.nope", "e1", "x", "not bound"},
		{"bad-value", "ten1", "v1:exec-r1", "sig.accept", "e1", func() {}, "unserializable"},
	}
	for _, c := range cases {
		err := deliverInTx(t, w, c.tenant, "u1", c.ref, c.signal, c.event, c.value)
		var rej *DeliveryRejected
		if !errors.As(err, &rej) {
			t.Errorf("%s: err = %v, want DeliveryRejected", c.name, err)
		} else if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
	// Unknown workflow: ref resolves (intake+ref rows) but the
	// durable row was never created.
	ctx := context.Background()
	putFlowIntake(t, w.pool, "ten1", w.op, "sig:ghost", "fp-g", "u1", 1)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs
(exec_ref, tenant_id, operation, logical_key) VALUES ('v1:exec-ghost', 'ten1', $1, 'sig:ghost')`, w.op); err != nil {
		t.Fatal(err)
	}
	err := deliverInTx(t, w, "ten1", "u1", "v1:exec-ghost", "sig.accept", "e1", "x")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "unknown workflow") {
		t.Fatalf("ghost: err = %v, want unknown-workflow reject", err)
	}
	// Terminal workflow: complete r1 via raw inject, then deliver.
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "sig:r1", Channel: "sig.accept", Payload: []byte(`"z"`)}); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:r1"); err != nil {
		t.Fatal(err)
	}
	err = deliverInTx(t, w, "ten1", "u1", "v1:exec-r1", "sig.accept", "e2", "late")
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("terminal: err = %v, want terminal reject", err)
	}
}

// TestSignalPermission: grant → accept; revoke → reject; unbound
// grants handle → loud misconfiguration error (never silent).
func TestSignalPermission(t *testing.T) {
	w := newSigWorld(t, "t.sigg", "sig.guard")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.guard", Mode: sdk.DeliveryRepeat, NoExpiry: true, Permission: "sig.use"}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "g1", "u1")
	err := deliverInTx(t, w, "ten1", "mallory", "v1:exec-g1", "sig.guard", "e1", "x")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "permission") {
		t.Fatalf("ungranted: err = %v, want permission reject", err)
	}
	ctx := context.Background()
	if err := w.grants.Grant(ctx, "ten1", "mallory", "op:t.sigg", "sig.use"); err != nil {
		t.Fatal(err)
	}
	if err := deliverInTx(t, w, "ten1", "mallory", "v1:exec-g1", "sig.guard", "e1", "x"); err != nil {
		t.Fatalf("granted: %v", err)
	}
	if err := w.grants.Revoke(ctx, "ten1", "mallory", "op:t.sigg", "sig.use"); err != nil {
		t.Fatal(err)
	}
	err = deliverInTx(t, w, "ten1", "mallory", "v1:exec-g1", "sig.guard", "e2", "x")
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "permission") {
		t.Fatalf("revoked: err = %v, want permission reject", err)
	}
	// Unbound grants: fresh host without BindGrants, same rows.
	h2 := secondHost(t, w.flowWorld)
	h2.BindGrants(nil)
	app2 := sdk.New("sig-nogrants")
	spec := sdk.Spec[flowIn]{Permission: "t.sigg",
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app2, "t.sigg", spec, sdk.WithSignals("sig.guard"),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m := flowtranslate.Manifest{Flow: "t.sigg", Handler: "sigHandler",
		Sites:  []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: "sig.guard"}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if err := BindFlow(h2, app2, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m,
		Handler: func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil }}); err != nil {
		t.Fatal(err)
	}
	if err := BindSignal(h2, "t.sigg", SignalBinding[string]{
		Name: "sig.guard", Mode: sdk.DeliveryRepeat, NoExpiry: true, Permission: "sig.use"}); err != nil {
		t.Fatal(err)
	}
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, tx, "ten1")
	defer func() { _ = tx.Rollback(ctx) }()
	derr := h2.DeliverHookFor(tx, w.client, "ten1", "mallory").DeliverSignal(
		nil, "test", "v1:exec-g1", "sig.guard", "e9", "x")
	if derr == nil || strings.Contains(derr.Error(), "rejected") {
		t.Fatalf("unbound grants: err = %v, want loud misconfiguration", derr)
	}
	if !strings.Contains(derr.Error(), "BindGrants") {
		t.Fatalf("unbound grants: err = %v, want BindGrants wording", derr)
	}
}

// TestSignalExpiry: 1ns expiry is observably past at deliver
// time (no sleep — the deadline armed at park, deliver runs
// after); 1h expiry accepts. The marker carries the due.
func TestSignalExpiry(t *testing.T) {
	w := newSigWorld(t, "t.sigshort", "sig.short")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.short", Mode: sdk.DeliveryRepeat, Expiry: time.Nanosecond}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "s1", "u1")
	var raw []byte
	stepID := waitSignalStepID("ten1", w.op, "sig:s1", "sig.short")
	if err := w.pool.QueryRow(context.Background(), `SELECT result FROM miniapp_step_markers
WHERE step_id = $1`, stepID).Scan(&raw); err != nil {
		t.Fatalf("wait marker missing: %v", err)
	}
	var m waitMarkerContent
	if err := json.Unmarshal(raw, &m); err != nil || m.Due == "" {
		t.Fatalf("marker = %s (want due)", raw)
	}
	err := deliverInTx(t, w, "ten1", "u1", "v1:exec-s1", "sig.short", "e1", "x")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("short: err = %v, want expiry reject", err)
	}

	w2 := newSigWorld(t, "t.siglong", "sig.long")
	if err := BindSignal(w2.host, w2.op, SignalBinding[string]{
		Name: "sig.long", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w2, "ten1", "l1", "u1")
	if err := deliverInTx(t, w2, "ten1", "u1", "v1:exec-l1", "sig.long", "e1", "x"); err != nil {
		t.Fatalf("long: %v", err)
	}
}

// sigSubjectDDL is the approval-subject probe table (id/rev/view).
const sigSubjectDDL = `CREATE TABLE IF NOT EXISTS sig_subject
(id TEXT PRIMARY KEY, rev BIGINT NOT NULL, view TEXT NOT NULL)`

func putSigSubject(t *testing.T, w *sigWorld, id string, rev uint64, view string) {
	t.Helper()
	if _, err := w.pool.Exec(context.Background(), sigSubjectDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(context.Background(), `INSERT INTO sig_subject(id, rev, view)
VALUES ($1, $2, $3) ON CONFLICT (id) DO UPDATE SET rev = $2, view = $3`, id, rev, view); err != nil {
		t.Fatal(err)
	}
}

// TestApprovalAccept: park binds shown state (id/rev/digest/view
// + requester = flow principal); an unchanged-subject delivery
// from another principal accepts; the flow completes.
func TestApprovalAccept(t *testing.T) {
	w := newSigWorldWT(t, "t.sigappr", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "p1", 1, "v1-view")
	parkSignalFlow(t, w, "ten1", "p1", "requester-u")
	var sid, digest, view, by string
	var rev uint64
	ctx := context.Background()
	if err := w.pool.QueryRow(ctx, `SELECT subject_id, subject_revision, digest, view_json, requested_by
FROM miniapp_approval_bindings WHERE tenant_id = 'ten1' AND flow_key = 'sig:p1'`).Scan(
		&sid, &rev, &digest, &view, &by); err != nil {
		t.Fatalf("binding missing: %v", err)
	}
	if sid != "p1" || rev != 1 || view != `"v1-view"` || by != "requester-u" {
		t.Fatalf("binding = %s/%d/%s/%s", sid, rev, view, by)
	}
	if digest != approvalDigest("p1", 1, []byte(`"v1-view"`)) {
		t.Fatal("binding digest mismatch")
	}
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-p1", "sig.appr", "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:p1"); err != nil {
		t.Fatalf("drive consume: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:p1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed", st)
	}
}

// TestApprovalStaleReshow: subject rev bumps after park → deliver
// rejects stale (nothing consumed) AND re-shows current (binding
// advances to rev2); a fresh decision then accepts. Without the
// reshow the NoExpiry wait would strand (D3).
func TestApprovalStaleReshow(t *testing.T) {
	w := newSigWorldWT(t, "t.sigstale", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "q1", 1, "qv1")
	parkSignalFlow(t, w, "ten1", "q1", "requester-u")
	putSigSubject(t, w, "q1", 2, "qv2")
	err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-q1", "sig.appr", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale: err = %v, want stale reject", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:q1'`); n != 0 {
		t.Fatalf("signal rows = %d (stale decision must consume nothing)", n)
	}
	var rev uint64
	if err := w.pool.QueryRow(context.Background(), `SELECT subject_revision
FROM miniapp_approval_bindings WHERE tenant_id = 'ten1' AND flow_key = 'sig:q1'`).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if rev != 2 {
		t.Fatalf("binding rev = %d, want re-shown 2", rev)
	}
	// Fresh decision against current state accepts.
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-q1", "sig.appr", "", "approve-v2"); err != nil {
		t.Fatalf("fresh: %v", err)
	}
}

// TestApprovalRevEcho: the authorizer-enforced echo pattern. After
// a reshow, a blind retry (old echo) is refused by POLICY; a
// reviewed decision (current echo) accepts.
func TestApprovalRevEcho(t *testing.T) {
	w := newSigWorldWT(t, "t.sigecho", "sig.echo")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, sigDecision, string]{
		Name: "sig.echo", NoExpiry: true, Binder: sigSubjectBinder, Authorize: sigEchoAuth}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "e1", 1, "ev1")
	parkSignalFlow(t, w, "ten1", "e1", "requester-u")
	putSigSubject(t, w, "e1", 2, "ev2")
	err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-e1", "sig.echo", "",
		sigDecision{Rev: 1, OK: true})
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale: err = %v", err)
	}
	// Blind retry: same rev-1 bytes. The authorizer compares the
	// echo against the (re-shown, rev-2) binding → policy refuse.
	err = deliverInTx(t, w, "ten1", "manager-m", "v1:exec-e1", "sig.echo", "",
		sigDecision{Rev: 1, OK: true})
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "policy") {
		t.Fatalf("blind retry: err = %v, want policy refuse", err)
	}
	// Reviewed: current echo accepts.
	if err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-e1", "sig.echo", "",
		sigDecision{Rev: 2, OK: true}); err != nil {
		t.Fatalf("reviewed: %v", err)
	}
}

// TestApprovalSelfRefusal: the requester (flow principal) cannot
// approve their own request.
func TestApprovalSelfRefusal(t *testing.T) {
	w := newSigWorldWT(t, "t.sigself", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "s1", 1, "sv1")
	parkSignalFlow(t, w, "ten1", "s1", "requester-u")
	err := deliverInTx(t, w, "ten1", "requester-u", "v1:exec-s1", "sig.appr", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "self-approval") {
		t.Fatalf("self: err = %v, want self-approval refuse", err)
	}
}

// TestApprovalNotShown: the workflow exists but never parked (no
// Wait entry, no binding) → delivery rejects fail-closed.
func TestApprovalNotShown(t *testing.T) {
	w := newSigWorldWT(t, "t.signoshow", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "n1", 1, "nv1")
	ctx := context.Background()
	putFlowIntake(t, w.pool, "ten1", w.op, "sig:n1", "fp-n1", "requester-u", 1)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs
(exec_ref, tenant_id, operation, logical_key) VALUES ('v1:exec-n1', 'ten1', $1, 'sig:n1')`, w.op); err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Create(ctx, "ten1", w.op, "sig:n1", []byte(`{"id":"n1"}`)); err != nil {
		t.Fatal(err)
	}
	// No drive: unparked, unbound.
	err := deliverInTx(t, w, "ten1", "manager-m", "v1:exec-n1", "sig.appr", "", "approve")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "not shown") {
		t.Fatalf("not-shown: err = %v", err)
	}
}

// TestSignalPolicy: authorizer deny rejects; a pinned-vs-bound
// policy change rejects (never silently evaluates old pendings
// under new semantics — D-03 fail-closed; D-04 routes).
func TestSignalPolicy(t *testing.T) {
	w := newSigWorld(t, "t.sigpol", "sig.pol")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.pol", Mode: sdk.DeliveryRepeat, NoExpiry: true, Authorize: sigAllowAll}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Deny leg: a decl+bind pair around the denying authorizer
	// (mirror passes — same func; the AUTHORIZER refuses).
	wd := newSigWorld(t, "t.sigdeny", "sig.deny")
	if err := BindSignal(wd.host, wd.op, SignalBinding[string]{
		Name: "sig.deny", Mode: sdk.DeliveryRepeat, NoExpiry: true, Authorize: sigDenyAll}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, wd, "ten1", "y1", "u1")
	derr := deliverInTx(t, wd, "ten1", "u1", "v1:exec-y1", "sig.deny", "e1", "x")
	var drej *DeliveryRejected
	if !errors.As(derr, &drej) || !strings.Contains(derr.Error(), "policy") {
		t.Fatalf("deny: err = %v, want policy reject", derr)
	}
	// Allow-through + pin enforcement:
	parkSignalFlow(t, w, "ten1", "d1", "u1")
	if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-d1", "sig.pol", "e1", "x"); err != nil {
		t.Fatalf("allow: %v", err)
	}
	// Policy-changed: simulate a deploy swap by rewriting the
	// pinned name (the pin-vs-bound compare is what's proven).
	stepID := waitSignalStepID("ten1", w.op, "sig:d1", "sig.pol")
	pinned, _ := json.Marshal(waitMarkerContent{Auth: "other.Package.otherAuth"})
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_step_markers SET result = $1 WHERE step_id = $2`,
		pinned, stepID); err != nil {
		t.Fatal(err)
	}
	err := deliverInTx(t, w, "ten1", "u1", "v1:exec-d1", "sig.pol", "e2", "x")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "policy changed") {
		t.Fatalf("changed: err = %v, want policy-changed reject", err)
	}
}

// TestSignalRace202 proves the §20.2 linearization point on the
// real mutation path: a delivery racing a subject mutation
// linearizes exactly (accept-pre-change XOR reject-stale — never
// a phantom accept of a view that never existed, never a lost
// decision). Barrier: the blocked lock in pg_locks (observed
// state — no sleeps).
func TestSignalRace202(t *testing.T) {
	w := newSigWorldWT(t, "t.sigrace", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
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
	// Deliver in background: its BindTo FOR SHARE blocks on txA.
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
			nil, "test", "v1:exec-r1", "sig.appr", "", "approve")
		var rej *DeliveryRejected
		var conf *DeliveryConflict
		if derr == nil || errors.As(derr, &rej) || errors.As(derr, &conf) {
			if err := tx.Commit(ctx); err != nil {
				derr = err
			}
		}
		done <- rout{derr}
	}()
	// Barrier: the deliver tx is observably lock-blocked.
	deadline := time.Now().Add(30 * time.Second)
	for {
		var n int
		if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE NOT granted`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n >= 1 {
			break
		}
		select {
		case r := <-done:
			t.Fatalf("deliver finished before blocking: %v", r.err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("deliver never blocked on the subject row")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Commit the bump: the deliver now sees rev2 vs pinned rev1 →
	// stale reject (+ reshow to rev2). The accept linearizes AFTER
	// the mutation — exactly one order, no phantom.
	if err := txA.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	r := <-done
	var rej *DeliveryRejected
	if !errors.As(r.err, &rej) || !strings.Contains(r.err.Error(), "stale") {
		t.Fatalf("race: err = %v, want stale reject", r.err)
	}
	var rev uint64
	if err := w.pool.QueryRow(ctx, `SELECT subject_revision FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:r1'`).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if rev != 2 {
		t.Fatalf("binding rev = %d, want re-shown 2", rev)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:r1'`); n != 0 {
		t.Fatalf("signal rows = %d (stale race must consume nothing)", n)
	}
}

// TestSignalConcurrentIdentical: 8 concurrent identical deliveries
// all succeed, exactly one signal row exists (advisory per-identity
// serialization — no double accept).
func TestSignalConcurrentIdentical(t *testing.T) {
	w := newSigWorld(t, "t.sigconc", "sig.race")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.race", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "m1", "u1")
	ctx := context.Background()
	gate := make(chan struct{})
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-gate
			tx, err := w.pool.Begin(ctx)
			if err != nil {
				errs[n] = err
				return
			}
			if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten1', true)"); err != nil {
				errs[n] = err
				return
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if derr := w.host.DeliverHookFor(tx, w.client, "ten1", "u1").DeliverSignal(
				nil, "test", "v1:exec-m1", "sig.race", "e-same", "v"); derr != nil {
				errs[n] = derr
				return
			}
			errs[n] = tx.Commit(ctx)
		}(i)
	}
	close(gate)
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Fatalf("deliver %d: %v", i, e)
		}
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:m1'`); n != 1 {
		t.Fatalf("signal rows = %d, want exactly 1", n)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM miniapp_delivery_identities
WHERE tenant_id = 'ten1' AND flow_key = 'sig:m1'`); n != 1 {
		t.Fatalf("identity rows = %d, want exactly 1", n)
	}
}

// TestSignalCrashAtomic: rollback-visibility — a delivery tx that
// never commits leaves no signal, identity, resume, or audit row
// (single-tx atomicity: the resume exists iff the signal does).
// The kill-fidelity twin (SIGKILL mid-tx) is TestSignalKillMidTx.
func TestSignalCrashAtomic(t *testing.T) {
	w := newSigWorld(t, "t.sigatomic", "sig.accept")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.accept", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "x1", "u1")
	ctx := context.Background()
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	armTestTx(t, ctx, tx, "ten1")
	if err := w.host.DeliverHookFor(tx, w.client, "ten1", "u1").DeliverSignal(
		nil, "test", "v1:exec-x1", "sig.accept", "e1", "x"); err != nil {
		t.Fatal(err)
	}
	// Crash before commit ≡ rollback (no commit barrier crossed).
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for name, q := range map[string]string{
		"signals":  `SELECT count(*) FROM durable_signals WHERE tenant_id = 'ten1'`,
		"identity": `SELECT count(*) FROM miniapp_delivery_identities WHERE tenant_id = 'ten1'`,
		"resume":   `SELECT count(*) FROM river_job WHERE kind = 'durable-resume'`,
		"audit":    `SELECT count(*) FROM kernel_audit_events WHERE tenant = 'ten1' AND action = 'flow.deliver'`,
	} {
		if n := sigCount(t, w, q); n != 0 {
			t.Fatalf("%s rows = %d after rollback (want 0)", name, n)
		}
	}
	// And the committed path writes all four atomically.
	if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-x1", "sig.accept", "e1", "x"); err != nil {
		t.Fatal(err)
	}
	for name, q := range map[string]string{
		"signals":  `SELECT count(*) FROM durable_signals WHERE tenant_id = 'ten1'`,
		"identity": `SELECT count(*) FROM miniapp_delivery_identities WHERE tenant_id = 'ten1'`,
		"resume":   `SELECT count(*) FROM river_job WHERE kind = 'durable-resume'`,
		"audit":    `SELECT count(*) FROM kernel_audit_events WHERE tenant = 'ten1' AND action = 'flow.deliver'`,
	} {
		if n := sigCount(t, w, q); n != 1 {
			t.Fatalf("%s rows = %d after commit (want 1)", name, n)
		}
	}
}

// TestDeliverFromCommand proves the Class A seam: a Command
// handler's sdk.Deliver runs validation + insert + resume inside
// the COMMAND tx (one commit — the approval decision and its
// wake are atomic).
func TestDeliverFromCommand(t *testing.T) {
	w := newSigWorld(t, "t.sigcmd", "sig.cmd")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.cmd", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "cmd1", "u1")
	ctx := context.Background()
	app := sdk.New("sig-cmdapp")
	spec := sdk.Spec[flowIn]{Permission: "t.sigcmd.decide",
		LogicalKey: func(in flowIn) string { return "decide:" + in.ID }}
	ref := sdk.Command[flowIn, string](app, "t.sigcmd.decide", spec,
		func(wr sdk.Writer, in flowIn) (string, error) {
			if err := sdk.Deliver(wr, "v1:exec-cmd1", "decide", sdk.Signal[string]{Name: "sig.cmd"}, "go"); err != nil {
				return "", err
			}
			return "delivered", nil
		})
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		Auth: w.grants, App: app, River: w.client,
		Deliver: func(tx pgx.Tx, tenant, principal string) sdk.DeliverHook {
			return w.host.DeliverHookFor(tx, w.client, tenant, principal)
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.sigcmd.decide", "t.sigcmd.decide"); err != nil {
		t.Fatal(err)
	}
	out, err := execa.InvokeCommand(ctx, ex, execa.CommandOp[flowIn, string]{
		Ref: ref, Spec: spec,
		Handler: func(wr sdk.Writer, in flowIn) (string, error) {
			if err := sdk.Deliver(wr, "v1:exec-cmd1", "decide", sdk.Signal[string]{Name: "sig.cmd"}, "go"); err != nil {
				return "", err
			}
			return "delivered", nil
		}}, "ten1", "u1", flowIn{ID: "cmd1"})
	if err != nil {
		t.Fatalf("command: %v", err)
	}
	if out != "delivered" {
		t.Fatalf("out = %q", out)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:cmd1'`); n != 1 {
		t.Fatalf("signal rows = %d, want 1", n)
	}
	// The command result AND the delivery committed together.
	if n := sigCount(t, w, `SELECT count(*) FROM miniapp_command_results
WHERE tenant_id = 'ten1' AND operation = 't.sigcmd.decide'`); n != 1 {
		t.Fatalf("command rows = %d, want 1", n)
	}
}

// TestDeliverFromFlowTx proves the flow-Tx seam (P-3): a Tx
// callback inside a flow delivers to another parked execution —
// the SAME tx carries validation + insert + resume + the step
// marker.
func TestDeliverFromFlowTx(t *testing.T) {
	w := newSigWorld(t, "t.sigtx", "sig.txcb")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.txcb", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "tgt1", "u1")
	ctx := context.Background()
	// Deliverer flow: one Tx site that delivers to tgt1.
	app2 := sdk.New("sig-txapp")
	spec2 := sdk.Spec[flowIn]{Permission: "t.sigtx.send",
		LogicalKey: func(in flowIn) string { return "send:" + in.ID }, Version: 1}
	ref2 := sdk.Flow[flowIn, flowOut](app2, "t.sigtx.send", spec2,
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m2 := flowtranslate.Manifest{Flow: "t.sigtx.send", Handler: "sendHandler",
		Sites:  []flowtranslate.Site{{Name: "fire", Verb: "Tx"}},
		Subset: flowtranslate.SubsetVersion}
	m2.Fingerprint = flowtranslate.FingerprintOf(m2.Flow, m2.Handler, m2.Sites)
	if err := BindFlow(w.host, app2, FlowBinding[flowIn, flowOut]{Ref: ref2,
		Spec: spec2, Manifest: m2,
		Handler: func(ctx sdk.Run, in flowIn) (flowOut, error) {
			_, err := sdk.TxAs(ctx, "fire", func(wr sdk.Writer) (int, error) {
				if err := sdk.Deliver(wr, "v1:exec-tgt1", "fire",
					sdk.Signal[string]{Name: "sig.txcb"}, "ping"); err != nil {
					return 0, err
				}
				return 1, nil
			})
			if err != nil {
				return flowOut{}, err
			}
			return flowOut{ID: in.ID}, nil
		}}); err != nil {
		t.Fatal(err)
	}
	def2, err := w.host.DefinitionFor("t.sigtx.send")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def2); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w.pool, "ten1", "t.sigtx.send", "send:s1", "fp-s1", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.sigtx.send", "send:s1", []byte(`{"id":"s1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "send:s1"); err != nil {
		t.Fatalf("drive sender: %v", err)
	}
	if n := sigCount(t, w, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:tgt1'`); n != 1 {
		t.Fatalf("signal rows = %d, want 1", n)
	}
	// The sender completed (its Tx marker committed with the delivery).
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'send:s1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("sender status = %s, want completed", st)
	}
}

// TestSignalKillMidTx is the kill-fidelity twin of
// TestSignalCrashAtomic: SIGKILL between the delivery writes and
// the commit leaves zero residue (PG aborts the dead tx —
// signal, identity, resume, audit, advisory lock all gone).
func TestSignalKillMidTx(t *testing.T) {
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_MINIAPP_DATABASE_URL unset (Docker PG leg NOT RUN here)")
	}
	w := newSigWorld(t, "t.sigkill", "sig.kill")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.kill", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "z1", "u1")
	r1, w1, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r1.Close()
	defer w1.Close()
	cmd := exec.Command(os.Args[0], "-test.run", "TestSignalKillChildMain")
	cmd.Env = append(os.Environ(), sigKillChildEnv+"=1", "TEST_MINIAPP_DATABASE_URL="+dsn)
	cmd.Stdin = r1
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier: READY on stdout (deliver writes done, pre-commit).
	// Loop-read: the harness may prefix banners.
	ready := make(chan error, 1)
	go func() {
		var buf [4096]byte
		for {
			n, rerr := out.Read(buf[:])
			if n > 0 && strings.Contains(string(buf[:n]), "READY") {
				ready <- nil
				return
			}
			if rerr != nil {
				ready <- rerr
				return
			}
		}
	}()
	select {
	case rerr := <-ready:
		if rerr != nil {
			t.Fatalf("child ready: %v", rerr)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("child never became ready")
	}
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	w1.Close()
	for name, q := range map[string]string{
		"signals":  `SELECT count(*) FROM durable_signals WHERE tenant_id = 'ten1'`,
		"identity": `SELECT count(*) FROM miniapp_delivery_identities WHERE tenant_id = 'ten1'`,
		"resume":   `SELECT count(*) FROM river_job WHERE kind = 'durable-resume'`,
		"audit":    `SELECT count(*) FROM kernel_audit_events WHERE tenant = 'ten1' AND action = 'flow.deliver'`,
		"locks":    `SELECT count(*) FROM pg_locks WHERE NOT granted`,
	} {
		if n := sigCount(t, w, q); n != 0 {
			t.Fatalf("%s residue = %d after SIGKILL (want 0)", name, n)
		}
	}
	// The parked wait survives (kill hit the deliverer, not the flow).
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:z1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "waiting" {
		t.Fatalf("flow status = %s, want waiting", st)
	}
}

// TestApprovalE2E is the full approval loop over REAL ingress:
// Command Starts the flow (startInTx writes intake + exec-ref +
// attribution) → worker-equivalent drive parks (binding written)
// → UI reads the binding → manager delivers the decision with
// the REAL ref → drive consumes → flow completes.
func TestApprovalE2E(t *testing.T) {
	w := newSigWorldWT(t, "t.sige2e", "sig.appr")
	if err := BindApproval(w.host, w.op, ApprovalBinding[flowIn, string, string]{
		Name: "sig.appr", NoExpiry: true, Binder: sigSubjectBinder}); err != nil {
		t.Fatal(err)
	}
	putSigSubject(t, w, "e2e1", 1, "e2e-view")
	ctx := context.Background()
	// Real Start through a Command (execa executor + BindFlow).
	app := sdk.New("sig-e2eapp")
	fspec := sdk.Spec[flowIn]{Permission: "t.sige2e",
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	fref := sdk.Flow[flowIn, flowOut](app, "t.sige2e", fspec, sdk.WithSignals("sig.appr"),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	cspec := sdk.Spec[flowIn]{Permission: "t.sige2e.kick",
		LogicalKey: func(in flowIn) string { return "kick:" + in.ID }}
	cref := sdk.Command[flowIn, string](app, "t.sige2e.kick", cspec,
		func(wr sdk.Writer, in flowIn) (string, error) { return "", nil })
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		Auth: w.grants, App: app, River: w.client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindFlow(ex, fref, fspec); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "requester-u", "op:t.sige2e.kick", "t.sige2e.kick"); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "requester-u", "op:t.sige2e", "start"); err != nil {
		t.Fatal(err)
	}
	execRef, err := execa.InvokeCommand(ctx, ex, execa.CommandOp[flowIn, string]{
		Ref: cref, Spec: cspec,
		Handler: func(wr sdk.Writer, in flowIn) (string, error) {
			return sdk.Start(wr, sdk.Site("kick"), fref, in)
		}}, "ten1", "requester-u", flowIn{ID: "e2e1"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if len(execRef) != 3+64 || execRef[:3] != "v1:" {
		t.Fatalf("exec ref = %q", execRef)
	}
	var op, key string
	if err := w.pool.QueryRow(ctx, `SELECT operation, logical_key FROM miniapp_exec_refs
WHERE exec_ref = $1 AND tenant_id = 'ten1'`, execRef).Scan(&op, &key); err != nil {
		t.Fatalf("exec-ref row missing: %v", err)
	}
	if op != "t.sige2e" || key != "sig:e2e1" {
		t.Fatalf("exec-ref resolves to %s/%s", op, key)
	}
	// Worker-equivalent drive to park (worker path proven D-01).
	if err := w.rt.Create(ctx, "ten1", "t.sige2e", "sig:e2e1", []byte(`{"id":"e2e1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:e2e1"); err != nil {
		t.Fatalf("drive to park: %v", err)
	}
	// UI reads the shown binding.
	var rev uint64
	var view string
	if err := w.pool.QueryRow(ctx, `SELECT subject_revision, view_json FROM miniapp_approval_bindings
WHERE tenant_id = 'ten1' AND flow_key = 'sig:e2e1'`).Scan(&rev, &view); err != nil {
		t.Fatalf("UI read: %v", err)
	}
	if rev != 1 || view != `"e2e-view"` {
		t.Fatalf("shown = %d/%s", rev, view)
	}
	// Manager delivers with the real ref.
	if err := deliverInTx(t, w, "ten1", "manager-m", execRef, "sig.appr", "", "approve"); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:e2e1"); err != nil {
		t.Fatalf("drive consume: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:e2e1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed", st)
	}
}

// TestWaitTimeoutPath: park → due passes (time travel) → drive
// records the timeout (framed) → handler replays TimeoutError →
// timeout path completes. The framed record is asserted byte-
// level (unframeable by business payloads).
func TestWaitTimeoutPath(t *testing.T) {
	w := newSigWorldH(t, "t.sigto", "sig.to", sigTimeoutHandler("sig.to"))
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.to", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "t1", "u1")
	travelWaitDue(t, w, "ten1", "sig:t1", "sig.to", time.Now().Add(-time.Minute))
	if err := driveFlow(t, w.host, "ten1", "sig:t1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:t1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed (timeout path)", st)
	}
	var raw []byte
	if err := w.pool.QueryRow(context.Background(), `SELECT result FROM durable_steps
WHERE tenant_id = 'ten1' AND workflow_id = 'sig:t1' AND name = 'gate'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if !isTimeoutRecord(raw) {
		t.Fatalf("gate record = %q, want timeout frame", raw)
	}
	out, found, err := w.host.OutputFor(context.Background(), "ten1", w.op, "sig:t1")
	if err != nil || !found {
		t.Fatalf("output: found=%v err=%v", found, err)
	}
	if !strings.Contains(string(out), "timed-out:t1") {
		t.Fatalf("output = %s", out)
	}
}

// TestWaitTimeoutConsumeWins: an on-time delivery consumed after
// the due passed still wins (expiry gates DELIVERY time, not
// consume time — the peek-then-park path).
func TestWaitTimeoutConsumeWins(t *testing.T) {
	w := newSigWorldH(t, "t.sigtoc", "sig.to", sigTimeoutHandler("sig.to"))
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.to", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "t2", "u1")
	if err := deliverInTx(t, w, "ten1", "u1", "v1:exec-t2", "sig.to", "e1", "early"); err != nil {
		t.Fatal(err)
	}
	travelWaitDue(t, w, "ten1", "sig:t2", "sig.to", time.Now().Add(-time.Minute))
	if err := driveFlow(t, w.host, "ten1", "sig:t2"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	out, found, err := w.host.OutputFor(context.Background(), "ten1", w.op, "sig:t2")
	if err != nil || !found {
		t.Fatalf("output: found=%v err=%v", found, err)
	}
	if !strings.Contains(string(out), "earlyt2") {
		t.Fatalf("output = %s (consume must win)", out)
	}
}

// TestWaitTimeoutLateReject: post-expiry deliveries reject AND
// the wait still resolves via its timeout path (no orphaned
// pendings, no silent accepts).
func TestWaitTimeoutLateReject(t *testing.T) {
	w := newSigWorldH(t, "t.sigtol", "sig.to", sigTimeoutHandler("sig.to"))
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.to", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "t3", "u1")
	travelWaitDue(t, w, "ten1", "sig:t3", "sig.to", time.Now().Add(-time.Minute))
	err := deliverInTx(t, w, "ten1", "u1", "v1:exec-t3", "sig.to", "e9", "late")
	var rej *DeliveryRejected
	if !errors.As(err, &rej) || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("late: err = %v, want expiry reject", err)
	}
	if err := driveFlow(t, w.host, "ten1", "sig:t3"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:t3'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s, want completed (timeout path)", st)
	}
}

// TestWaitTimeoutUnhandled: a handler WITHOUT a timeout path
// returns the replayed TimeoutError → terminal FAILED (loud —
// replay is deterministic, so retrying would burn forever).
func TestWaitTimeoutUnhandled(t *testing.T) {
	w := newSigWorld(t, "t.sigunhandled", "sig.short")
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.short", Mode: sdk.DeliveryRepeat, Expiry: time.Nanosecond}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "u1x", "u1")
	// Second drive: due (1ns) observably past → timeout records →
	// replay surfaces → handler returns it → terminal.
	if err := driveFlow(t, w.host, "ten1", "sig:u1x"); err != nil {
		t.Fatalf("drive: %v (terminal records end nil)", err)
	}
	var st string
	if err := w.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'sig:u1x'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed (unhandled timeout)", st)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.unhandled-timeout" && e.Outcome == "failed" {
			found = true
		}
	}
	if !found {
		t.Fatal("no unhandled-timeout audit")
	}
}

const sigKillChildEnv = "AP1D_SIGK_CHILD"

func TestSignalKillChildMain(t *testing.T) {
	if os.Getenv(sigKillChildEnv) != "1" {
		return
	}
	os.Exit(sigKillChildMain())
}

// sigKillChildMain: rebuild the delivery path (no truncate, no
// migrate — the parent owns the world), run DeliverSignal in an
// open tx, print READY, block on stdin (killed there).
func sigKillChildMain() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fail := func(format string, args ...any) int {
		fmt.Fprintf(os.Stderr, "sigkill-child: "+format+"\n", args...)
		return 1
	}
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	if dsn == "" {
		return fail("no DSN")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fail("pool: %v", err)
	}
	defer pool.Close()
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		return fail("kpgstore: %v", err)
	}
	defer ks.Close()
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		return fail("grants: %v", err)
	}
	stores := &minirun.Stores{Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(), Authz: grants, Atomic: ks}
	driver, err := fx.NewDriver(stores, pool, grants, policy.Default(), retry.Policy{
		MaxAttempts: 4, InitialBackoff: 10 * time.Millisecond, Multiplier: 1, MaxBackoff: 50 * time.Millisecond,
	})
	if err != nil {
		return fail("driver: %v", err)
	}
	host, err := NewHost(driver, pool, ks.Idempotency(), policy.Default())
	if err != nil {
		return fail("host: %v", err)
	}
	host.BindGrants(grants)
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return fail("river: %v", err)
	}
	app := sdk.New("sig-killchild")
	spec := sdk.Spec[flowIn]{Permission: "t.sigkill",
		LogicalKey: func(in flowIn) string { return "sig:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, "t.sigkill", spec, sdk.WithSignals("sig.kill"),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m := flowtranslate.Manifest{Flow: "t.sigkill", Handler: "sigHandler",
		Sites:  []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: "sig.kill"}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if err := BindFlow(host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m,
		Handler: func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil }}); err != nil {
		return fail("bind flow: %v", err)
	}
	if err := BindSignal(host, "t.sigkill", SignalBinding[string]{
		Name: "sig.kill", Mode: sdk.DeliveryRepeat, NoExpiry: true}); err != nil {
		return fail("bind signal: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail("begin: %v", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten1', true)"); err != nil {
		return fail("arm tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := host.DeliverHookFor(tx, client, "ten1", "u1").DeliverSignal(
		nil, "test", "v1:exec-z1", "sig.kill", "e1", "x"); err != nil {
		return fail("deliver: %v", err)
	}
	fmt.Println("READY")
	var b [1]byte
	_, _ = io.ReadFull(os.Stdin, b[:]) // killed here (open pipe blocks)
	return fail("survived stdin (parent should have killed us)")
}
