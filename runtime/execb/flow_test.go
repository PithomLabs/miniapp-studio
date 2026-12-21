package execb

// AP1-D-01 Flow host conformance: translator-fidelity binding,
// replay cursors, Wait/Sleep execution, divergence/corruption,
// version skew. DB legs need TEST_MINIAPP_DATABASE_URL.
//
// Fidelity discipline (zero drift by construction): the demo
// flows below are package-level sdk.Flow registrations IN THIS
// FILE; tests extract their manifests via flowtranslate.Translate
// over THIS file and bind the EXTRACTED manifests — the runtime
// never sees a hand-built manifest for these flows (translator
// output == bound input, mechanically).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
	t1river "github.com/PithomLabs/miniapp-studio/t1/river"
)

type flowIn struct {
	ID string `json:"id"`
}

type flowOut struct {
	ID string `json:"id"`
}

var flowApp = sdk.New("flowdemo")

var flowMailer = sdk.CapabilityRef{ID: "test.flowmailer"}

var flowApproveSig = sdk.Signal[string]{Name: "approve"}

// D-03 decl for the demo channel (Repeat + NoExpiry — raw T1
// injection in D-01 legs bypasses delivery validation; the decl
// exists so translator decl-resolution + BindFlow membership
// accept the extracted manifest).
var flowApproveDecl = sdk.NewSignal[string]("approve", sdk.Repeat(), sdk.NoExpiry())

var flowSpec = sdk.Spec[flowIn]{Permission: "t.demoflow",
	LogicalKey: func(in flowIn) string { return "flow:" + in.ID },
	Uses:       []sdk.CapabilityRef{flowMailer}, Version: 1}

func demoFlowHandler(ctx sdk.Run, in flowIn) (flowOut, error) {
	p, err := sdk.LoadAs(ctx, "profile", func(r sdk.LoadReader) (string, error) {
		return "p-" + in.ID, nil
	})
	if err != nil {
		return flowOut{}, err
	}
	if _, err := sdk.Effect(ctx, "notify", flowMailer, in); err != nil {
		return flowOut{}, err
	}
	sig, err := sdk.Wait(ctx, "approval", flowApproveSig)
	if err != nil {
		return flowOut{}, err
	}
	_ = sig
	if err := sdk.Sleep(ctx, "settle", 50*time.Millisecond); err != nil {
		return flowOut{}, err
	}
	total, err := sdk.TxAs(ctx, "commit", func(w sdk.Writer) (int, error) {
		if _, err := w.DB().Exec(ctx.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('flow','k1',1)`); err != nil {
			return 0, err
		}
		return 1, nil
	})
	if err != nil {
		return flowOut{}, err
	}
	_ = total
	_ = p
	return flowOut{ID: in.ID}, nil
}

var demoFlowRef = sdk.Flow[flowIn, flowOut](flowApp, "t.demoflow", flowSpec, sdk.WithSignals("approve"), demoFlowHandler)

// flowTestCap is the flow-shaped mailer (Req=flowIn).
type flowTestCap struct{}

func (flowTestCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "test.flowmailer"} }
func (flowTestCap) Call(ctx any, conn sdk.Connection, req flowIn, id sdk.EffectID) (batchSent, error) {
	body, _ := json.Marshal(map[string]string{"id": req.ID, "effect": string(id)})
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "POST", Path: "send", Body: body})
	if err != nil {
		return batchSent{}, err
	}
	if resp.StatusCode >= 300 {
		return batchSent{}, &fx.RetryableError{Err: errors.New("provider busy")}
	}
	return batchSent{Sent: true}, nil
}
func (flowTestCap) Reconcile(ctx any, conn sdk.Connection, req flowIn, id sdk.EffectID) (batchSent, sdk.Outcome, error) {
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "status", Query: map[string]string{"effect": string(id)}})
	if err != nil {
		return batchSent{}, sdk.OutcomeUnknown, err
	}
	if strings.Contains(string(resp.Body), `"sent":true`) {
		return batchSent{Sent: true}, sdk.OutcomeApplied, nil
	}
	return batchSent{}, sdk.OutcomeUnknown, nil
}
func (flowTestCap) Classify(err error) sdk.Outcome {
	var re *fx.RetryableError
	if errors.As(err, &re) {
		return sdk.OutcomeNotApplied
	}
	return sdk.OutcomeUnknown
}

// flowWorld wires the full D host (durable Runtime + facade).
type flowWorld struct {
	pool    *pgxpool.Pool
	ks      *kpgstore.Store
	host    *Host
	rt      *tdurable.Runtime
	store   *tdurable.PGStore
	grants  *fx.GrantStore
	audit   *audit.Memory
	hits    *atomic.Int32
	enqueue *atomic.Int32
}

func newFlowWorld(t *testing.T) *flowWorld {
	t.Helper()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	mtest.MigrateRiver(t, pool)
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kpgstore: %v", err)
	}
	t.Cleanup(func() { ks.Close() })
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	if _, err := tdurable.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("durable migrate: %v", err)
	}
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := fx.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Self-sufficient: targeted runs must not depend on execa's
	// package tests having migrated first (idempotent anyway).
	if err := execa.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Probe tables (self-sufficient CREATE — no order dependence
	// on the B/C kill tests that share them).
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS taskverb_calls
(id SERIAL PRIMARY KEY, site TEXT NOT NULL, at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS taskverb_probe
(tenant TEXT NOT NULL, k TEXT NOT NULL, v INT NOT NULL, PRIMARY KEY (tenant, k))`); err != nil {
		t.Fatal(err)
	}
	// D-03 approval-subject probe (created here so TRUNCATE below
	// never hits a missing table regardless of test order).
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS sig_subject
(id TEXT PRIMARY KEY, rev BIGINT NOT NULL, view TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution",
		"river_job", "kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts",
		"kernel_receipts", "miniapp_effect_attempt_authz", "miniapp_effect_grants", "miniapp_step_markers",
		"durable_workflows", "durable_steps", "durable_signals", "taskverb_calls", "taskverb_probe",
		"miniapp_exec_refs", "miniapp_delivery_identities", "miniapp_approval_bindings",
		"miniapp_approval_accepts",
		"miniapp_version_adoptions", "miniapp_wait_expiries", "sig_subject"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	stores := &minirun.Stores{Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(), Authz: grants, Atomic: ks}
	driver, err := fx.NewDriver(stores, pool, grants, policy.Default(), retry.Policy{
		MaxAttempts: 4, InitialBackoff: time.Millisecond, Multiplier: 1, MaxBackoff: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	driver.Sleep = func(ctx context.Context, d time.Duration) error { return nil }
	host, err := NewHost(driver, pool, ks.Idempotency(), policy.Default())
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	conn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := BindCapability(host, flowTestCap{}, sdk.CapabilityDeclaration{
		Name: "test.flowmailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "mailer", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		t.Fatal(err)
	}
	dstore, err := tdurable.NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	var enq atomic.Int32
	mem := &audit.Memory{}
	rt, err := tdurable.NewRuntime(tdurable.Config{Store: dstore, Claims: ks.Idempotency(),
		Audit: mem, Receipts: ks.Receipts(), ClaimTTL: time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error {
			enq.Add(1)
			return nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	host.BindFlowRuntime(rt, dstore, mem)
	if err := grants.Grant(ctx, "ten1", "u1", "op:t.demoflow", "t.demoflow"); err != nil {
		t.Fatal(err)
	}
	return &flowWorld{pool: pool, ks: ks, host: host, rt: rt, store: dstore,
		grants: grants, audit: mem, hits: &hits, enqueue: &enq}
}

// secondHost builds a second host over the SAME pool/stores (no
// truncate, no migrate) — mirrors a second deploy sharing the DB
// (version-skew tests).
func secondHost(t *testing.T, w *flowWorld) *Host {
	t.Helper()
	ctx := context.Background()
	host, err := NewHost(w.host.fx, w.pool, w.host.k6, policy.Default())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	conn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := BindCapability(host, flowTestCap{}, sdk.CapabilityDeclaration{
		Name: "test.flowmailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "mailer", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		t.Fatal(err)
	}
	_ = ctx
	return host
}

// extractDemoManifest extracts the demo flow's manifest from THIS
// file (translator output == bound input; zero drift). Uses
// TranslateSource: Translate skips _test.go files by design
// (test files are not runtime registrations — admit parity),
// but this file IS the fidelity fixture here.
func extractDemoManifest(t *testing.T, flow string) flowtranslate.Manifest {
	t.Helper()
	raw, err := os.ReadFile("flow_test.go")
	if err != nil {
		t.Fatal(err)
	}
	ms, err := flowtranslate.TranslateSource("flow_test.go", string(raw))
	if err != nil {
		t.Fatalf("translate: %v", err)
	}
	for _, m := range ms {
		if m.Flow == flow {
			return m
		}
	}
	t.Fatalf("flow %q not extracted (found %d)", flow, len(ms))
	return flowtranslate.Manifest{}
}

func bindDemoFlow(t *testing.T, w *flowWorld) {
	t.Helper()
	m := extractDemoManifest(t, "t.demoflow")
	want := []flowtranslate.Site{
		{Name: "profile", Verb: "Load"},
		{Name: "notify", Verb: "Effect", Cap: "test.flowmailer"},
		{Name: "approval", Verb: "Wait", Signal: "approve"},
		{Name: "settle", Verb: "Sleep"},
		{Name: "commit", Verb: "Tx"},
	}
	if len(m.Sites) != len(want) {
		t.Fatalf("sites = %+v", m.Sites)
	}
	for i := range want {
		if m.Sites[i] != want[i] {
			t.Fatalf("site %d = %+v, want %+v", i, m.Sites[i], want[i])
		}
	}
	if err := BindFlow(w.host, flowApp, FlowBinding[flowIn, flowOut]{Ref: demoFlowRef,
		Spec: flowSpec, Manifest: m, Handler: demoFlowHandler}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	def, err := w.host.DefinitionFor("t.demoflow")
	if err != nil {
		t.Fatalf("definition: %v", err)
	}
	if len(def.Steps) != 6 { // 5 verbs + return
		t.Fatalf("steps = %d, want 6", len(def.Steps))
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatalf("register: %v", err)
	}
}

// seedFlow creates one manual execution (intake + workflow row)
// for direct-drive tests. Start-driven tests (E2E) skip this —
// Start creates its own execution (exactly one intake row keeps
// key lookups deterministic).
func seedFlow(t *testing.T, w *flowWorld, tenant, key, input string) {
	t.Helper()
	putFlowIntake(t, w.pool, tenant, "t.demoflow", key, "fp1", "u1", 1)
	if err := w.rt.Create(context.Background(), tenant, "t.demoflow", key, []byte(input)); err != nil {
		t.Fatalf("create: %v", err)
	}
}

func putFlowIntake(t *testing.T, pool *pgxpool.Pool, tenant, op, key, fp, by string, version int) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ($1,$2,$3,$4,$5,$6)`, tenant, op, key, fp, by, version); err != nil {
		t.Fatal(err)
	}
}

// driveFlow drives one turn, retrying BusyError past the test
// lease (leases pace redrives — the helper exits on real state:
// nil, a non-Busy error, or the deadline).
func driveFlow(t *testing.T, h *Host, tenant, id string) error {
	t.Helper()
	ctx := context.Background()
	deadline := time.Now().Add(30 * time.Second)
	for {
		err := h.DriveFlow(ctx, tenant, id)
		if err == nil {
			return nil
		}
		var busy *tdurable.BusyError
		if !errors.As(err, &busy) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("drive never unbusied: %w", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func flowStatus(t *testing.T, w *flowWorld, tenant, id string) tdurable.Workflow {
	t.Helper()
	wf, err := w.store.GetWorkflow(context.Background(), tenant, id)
	if err != nil {
		t.Fatal(err)
	}
	return wf
}

func TestFlowBindRefusals(t *testing.T) {
	w := newFlowWorld(t)
	m := extractDemoManifest(t, "t.demoflow")
	good := FlowBinding[flowIn, flowOut]{Ref: demoFlowRef, Spec: flowSpec, Manifest: m, Handler: demoFlowHandler}
	if err := BindFlow(nil, flowApp, good); err == nil {
		t.Error("nil host accepted")
	}
	bad := good
	bad.Handler = nil
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("nil handler accepted")
	}
	// Ghost (another app).
	ghost := sdk.Flow[flowIn, flowOut](sdk.New("other"), "g.op",
		sdk.Spec[flowIn]{Permission: "g", LogicalKey: func(in flowIn) string { return in.ID }, Version: 1},
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	bad = good
	bad.Ref = ghost
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("ghost accepted")
	}
	// Permission mismatch / keyless / versionless.
	bad = good
	bad.Spec.Permission = "wrong"
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("perm mismatch accepted")
	}
	bad = good
	bad.Spec.LogicalKey = nil
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("keyless accepted")
	}
	bad = good
	bad.Spec.Version = 0
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("versionless accepted")
	}
	// Manifest tamper (sites edited, fingerprint stale).
	bad = good
	bad.Manifest.Sites = append([]flowtranslate.Site{}, m.Sites...)
	bad.Manifest.Sites[0].Name = "tampered"
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("tampered manifest accepted")
	}
	// Manifest flow-name / subset mismatch.
	bad = good
	bad.Manifest.Flow = "other.flow"
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("wrong-flow manifest accepted")
	}
	bad = good
	bad.Manifest.Subset = "flowtranslate/v0"
	if err := BindFlow(w.host, flowApp, bad); err == nil {
		t.Error("wrong-subset manifest accepted")
	}
	// DefinitionFor without runtime / unknown op.
	w2 := newFlowWorld(t)
	if err := BindFlow(w2.host, flowApp, good); err != nil {
		t.Fatal(err)
	}
	w2.host.flowrt = nil
	if _, err := w2.host.DefinitionFor("t.demoflow"); err == nil {
		t.Error("unbound runtime accepted")
	}
	if _, err := w.host.DefinitionFor("ghost.op"); err == nil {
		t.Error("unknown op definition accepted")
	}
}

func TestFlowHappyPath(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	// Drive 1: Load + Effect execute, then park at approval.
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	wf := flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusWaiting || wf.NextStep != 2 {
		t.Fatalf("after drive1: status=%s next=%d (want waiting@2)", wf.Status, wf.NextStep)
	}
	if got := w.hits.Load(); got != 1 {
		t.Fatalf("hits = %d, want 1", got)
	}
	// Deliver the approval → drive 2 parks at settle (50ms timer).
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "flow:e2e", Channel: "approve", Payload: []byte(`"yes"`)},
	); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive2: %v", err)
	}
	wf = flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusWaiting || wf.NextStep != 3 {
		t.Fatalf("after drive2: status=%s next=%d (want waiting@3)", wf.Status, wf.NextStep)
	}
	// Past the timer → drive 3 runs Tx + return → completed.
	time.Sleep(150 * time.Millisecond)
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive3: %v", err)
	}
	wf = flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusCompleted {
		t.Fatalf("final status = %s", wf.Status)
	}
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='flow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d, want 1", n)
	}
	// Return step recorded the workflow output.
	steps, err := w.store.ListSteps(ctx, "ten1", "flow:e2e")
	if err != nil {
		t.Fatal(err)
	}
	var ret []byte
	for _, r := range steps {
		if r.Name == "return" {
			ret = r.Result
		}
	}
	if string(ret) != `{"id":"e2e"}` {
		t.Fatalf("return = %s", ret)
	}
	// Redrive after completion: no-op (no re-execution).
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("redrive: %v", err)
	}
	if got := w.hits.Load(); got != 1 {
		t.Fatalf("hits after redrive = %d", got)
	}
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='flow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows after redrive = %d", n)
	}
}

func TestFlowDeliverBeforeWait(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	// Signal lands BEFORE the first drive (buffered, not lost).
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "flow:e2e", Channel: "approve", Payload: []byte(`"early"`)},
	); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	// Load + Effect + Wait-consumed in ONE turn (no wait-park),
	// then parked at settle.
	wf := flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusWaiting || wf.NextStep != 3 {
		t.Fatalf("after drive1: status=%s next=%d (want waiting@3)", wf.Status, wf.NextStep)
	}
	// The consumed payload is the early one (buffered event kept).
	steps, err := w.store.ListSteps(ctx, "ten1", "flow:e2e")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range steps {
		if r.Name == "approval" && string(r.Result) != `"early"` {
			t.Fatalf("approval result = %s", r.Result)
		}
	}
}

func TestFlowDuplicateWakeups(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	// Two deliveries on the channel; one wait consumes exactly one.
	for _, p := range []string{`"first"`, `"second"`} {
		if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
			WorkflowID: "flow:e2e", Channel: "approve", Payload: []byte(p)},
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive2: %v", err)
	}
	var consumed int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM durable_signals
WHERE tenant_id='ten1' AND workflow_id='flow:e2e' AND consumed`).Scan(&consumed)
	if consumed != 1 {
		t.Fatalf("consumed = %d, want exactly 1", consumed)
	}
	// The recorded wait result is the FIRST delivery (repeatable
	// remainder does not rewrite history).
	steps, err := w.store.ListSteps(ctx, "ten1", "flow:e2e")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range steps {
		if r.Name == "approval" && string(r.Result) != `"first"` {
			t.Fatalf("approval result = %s", r.Result)
		}
	}
}

func TestFlowDivergenceSkewedHandler(t *testing.T) {
	w := newFlowWorld(t)
	// BindFlow with the EXTRACTED manifest but a DIFFERENT handler
	// (translator bypass, documented: the runtime must catch what
	// static checks miss — a site the manifest never names).
	m := extractDemoManifest(t, "t.demoflow")
	rogue := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.Effect(ctx, "rogue-site", flowMailer, in); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	app := sdk.New("rogue")
	ref := sdk.Flow[flowIn, flowOut](app, "t.rogue",
		sdk.Spec[flowIn]{Permission: "t.rogue",
			LogicalKey: func(in flowIn) string { return "rogue:" + in.ID }, Version: 1},
		sdk.WithSignals("approve"), rogue)
	m.Flow = "t.rogue"
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: sdk.Spec[flowIn]{Permission: "t.rogue",
			LogicalKey: func(in flowIn) string { return "rogue:" + in.ID },
			Uses:       []sdk.CapabilityRef{flowMailer}, Version: 1},
		Manifest: m, Handler: rogue}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	def, err := w.host.DefinitionFor("t.rogue")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.rogue", "t.rogue"); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w.pool, "ten1", "t.rogue", "rogue:r1", "fp1", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.rogue", "rogue:r1", []byte(`{"id":"r1"}`)); err != nil {
		t.Fatal(err)
	}
	// Drive: the rogue site diverges at position 0 — fail closed
	// BEFORE any provider call, workflow FAILED, no redrive loop.
	if err := driveFlow(t, w.host, "ten1", "rogue:r1"); err != nil {
		t.Fatalf("drive returned error (must record + settle): %v", err)
	}
	wf := flowStatus(t, w, "ten1", "rogue:r1")
	if wf.Status != tdurable.StatusFailed {
		t.Fatalf("status = %s, want failed", wf.Status)
	}
	if got := w.hits.Load(); got != 0 {
		t.Fatalf("provider hits = %d (divergence must precede mutation)", got)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.divergence" && e.Object == "rogue:r1" {
			found = true
		}
	}
	if !found {
		t.Fatal("divergence not audited")
	}
	// Attempts did not burn (single turn, no redrive loop).
	if wf.Attempts != 1 {
		t.Fatalf("attempts = %d, want 1", wf.Attempts)
	}
}

func TestFlowVersionSkewHolds(t *testing.T) {
	// D-04 rewrite: version routing lives in the FACADE (intake
	// pin → bound version; T1 sees only FacadeProtocolVersion).
	// A v1-pinned execution on a v2-only deploy is NOT served
	// (BusyError hold — never routed to latest) and its state
	// is untouched; attested AdoptVersion migrates it.
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	before := flowStatus(t, w, "ten1", "flow:e2e")
	// Second deploy (v2 registry + v2 bind, same shared store).
	h2 := secondHost(t, w)
	app2 := sdk.New("flowdemo-v2")
	spec2 := sdk.Spec[flowIn]{Permission: "t.demoflow",
		LogicalKey: func(in flowIn) string { return "flow:" + in.ID },
		Uses:       []sdk.CapabilityRef{flowMailer}, Version: 2}
	ref2 := sdk.Flow[flowIn, flowOut](app2, "t.demoflow", spec2, sdk.WithSignals("approve"), demoFlowHandler)
	m := extractDemoManifest(t, "t.demoflow")
	if err := BindFlow(h2, app2, FlowBinding[flowIn, flowOut]{Ref: ref2,
		Spec: spec2, Manifest: m, Handler: demoFlowHandler}); err != nil {
		t.Fatalf("bind v2: %v", err)
	}
	rt2, err := tdurable.NewRuntime(tdurable.Config{Store: w.store, Claims: w.ks.Idempotency(),
		Audit: w.audit, Receipts: w.ks.Receipts(), ClaimTTL: time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	h2.BindFlowRuntime(rt2, w.store, w.audit)
	def2, err := h2.DefinitionFor("t.demoflow")
	if err != nil {
		t.Fatal(err)
	}
	if err := rt2.Register(def2); err != nil {
		t.Fatal(err)
	}
	// Single turn (NOT driveFlow — that retries Busy): the
	// v1-pinned execution holds on the v2-only deploy.
	if err := h2.DriveFlow(ctx, "ten1", "flow:e2e"); err == nil {
		t.Fatal("drive under v2-only succeeded (must hold — never route to latest)")
	} else {
		var busy *tdurable.BusyError
		if !errors.As(err, &busy) {
			t.Fatalf("drive under v2-only: err = %v, want BusyError hold", err)
		}
	}
	after := flowStatus(t, w, "ten1", "flow:e2e")
	if after.Status != before.Status || after.NextStep != before.NextStep {
		t.Fatalf("state moved under hold (%s/%d → %s/%d)",
			before.Status, before.NextStep, after.Status, after.NextStep)
	}
	// Attested migration is REFUSED under the decided F-2 policy: the source
	// version is not bound on this host, so step order cannot be proven. An
	// actor/reason attestation and the recorded manifest fingerprint do not
	// reconstruct the original step order, so replay compatibility is unproven.
	hitsBefore := w.hits.Load()
	if err := h2.AdoptVersion(ctx, "ten1", "t.demoflow", "flow:e2e", 1, 2, "op-u", "v2 rollout"); err == nil ||
		!strings.Contains(err.Error(), "cannot prove step order") {
		t.Fatalf("adopt without the source version = %v (must refuse)", err)
	}
	var pin int
	if err := w.pool.QueryRow(ctx, `SELECT callee_version FROM miniapp_job_intake
WHERE tenant_id = 'ten1' AND operation = 't.demoflow' AND logical_key = 'flow:e2e'`).Scan(&pin); err != nil {
		t.Fatal(err)
	}
	if pin != 1 {
		t.Fatalf("pin = %d after a refused adoption, want 1 (unchanged)", pin)
	}
	var adoptions int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_version_adoptions
WHERE tenant_id = 'ten1' AND logical_key = 'flow:e2e'`).Scan(&adoptions); err != nil {
		t.Fatal(err)
	}
	if adoptions != 0 {
		t.Fatalf("adoption records = %d after refusal, want 0", adoptions)
	}
	after2 := flowStatus(t, w, "ten1", "flow:e2e")
	if after2.Status != after.Status || after2.NextStep != after.NextStep {
		t.Fatalf("refused adoption mutated state (%s/%d → %s/%d)",
			after.Status, after.NextStep, after2.Status, after2.NextStep)
	}
	if w.hits.Load() != hitsBefore {
		t.Fatalf("refused adoption re-executed steps (hits %d → %d)", hitsBefore, w.hits.Load())
	}
}

func TestFlowAdoptMidFlight(t *testing.T) {
	// OQ-2 proof: adoption landing between two steps of a
	// RUNNING (parked, not held) execution is safe. Per-step
	// pin re-resolution bounds staleness to within one step,
	// and a within-step completion is equivalent to adoption
	// landing between steps: completed work stays completed
	// (no re-execution under the target), remaining steps run
	// the target version. Structural alignment is
	// engine-enforced (frontier + prefix); semantic alignment
	// is operator-attested (actor + reason mandatory).
	w := newFlowWorld(t)
	m := extractDemoManifest(t, "t.demoflow")
	// v1 + v2 bound on ONE host BEFORE define (multi-version
	// deploy; same sites — the rolling-deploy shape).
	if err := BindFlow(w.host, flowApp, FlowBinding[flowIn, flowOut]{Ref: demoFlowRef,
		Spec: flowSpec, Manifest: m, Handler: demoFlowHandler}); err != nil {
		t.Fatalf("bind v1: %v", err)
	}
	app2 := sdk.New("flowdemo-v2")
	spec2 := sdk.Spec[flowIn]{Permission: "t.demoflow",
		LogicalKey: func(in flowIn) string { return "flow:" + in.ID },
		Uses:       []sdk.CapabilityRef{flowMailer}, Version: 2}
	ref2 := sdk.Flow[flowIn, flowOut](app2, "t.demoflow", spec2, sdk.WithSignals("approve"), demoFlowHandler)
	if err := BindFlow(w.host, app2, FlowBinding[flowIn, flowOut]{Ref: ref2,
		Spec: spec2, Manifest: m, Handler: demoFlowHandler}); err != nil {
		t.Fatalf("bind v2: %v", err)
	}
	def, err := w.host.DefinitionFor("t.demoflow")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	seedFlow(t, w, "ten1", "flow:mid", `{"id":"mid"}`)
	ctx := context.Background()
	// Turn 1 under v1: profile + notify run, parks at approval.
	if err := w.host.DriveFlow(ctx, "ten1", "flow:mid"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	if wf := flowStatus(t, w, "ten1", "flow:mid"); wf.NextStep != 2 {
		t.Fatalf("pointer = %d, want 2 (profile+notify done)", wf.NextStep)
	}
	if got := w.hits.Load(); got != 1 {
		t.Fatalf("hits = %d, want 1 (notify ran once under v1)", got)
	}
	// Adopt MID-FLIGHT (parked mid-execution, not held).
	if err := w.host.AdoptVersion(ctx, "ten1", "t.demoflow", "flow:mid", 1, 2, "op-u", "oq2 proof"); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "flow:mid", Channel: "approve", Payload: []byte(`"yes"`)},
	); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "flow:mid"); err != nil {
		t.Fatalf("drive after adopt: %v", err)
	}
	wf := flowStatus(t, w, "ten1", "flow:mid")
	if wf.Status == tdurable.StatusHeld || wf.Status == tdurable.StatusFailed {
		t.Fatalf("status after adopt = %s", wf.Status)
	}
	// No re-execution: notify ran once (under v1), never again
	// under v2 — completed work stays completed.
	if got := w.hits.Load(); got != 1 {
		t.Fatalf("hits after adopt = %d, want 1 (v1 work re-ran)", got)
	}
	var pin int
	if err := w.pool.QueryRow(ctx, `SELECT callee_version FROM miniapp_job_intake
WHERE tenant_id = 'ten1' AND operation = 't.demoflow' AND logical_key = 'flow:mid'`).Scan(&pin); err != nil {
		t.Fatal(err)
	}
	if pin != 2 {
		t.Fatalf("pin = %d, want 2", pin)
	}
}

func TestFlowSleepDurationDivergence(t *testing.T) {
	w := newFlowWorld(t)
	// Backdoor handler (translator bypass, documented): sleep
	// duration from a package var — flip between turns.
	var dur = 50 * time.Millisecond
	backdoor := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if err := sdk.Sleep(ctx, "nap", dur); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	app := sdk.New("nap")
	ref := sdk.Flow[flowIn, flowOut](app, "t.nap",
		sdk.Spec[flowIn]{Permission: "t.nap",
			LogicalKey: func(in flowIn) string { return "nap:" + in.ID }, Version: 1},
		backdoor)
	m := flowtranslate.Manifest{Flow: "t.nap", Handler: "backdoor",
		Sites:  []flowtranslate.Site{{Name: "nap", Verb: "Sleep"}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: sdk.Spec[flowIn]{Permission: "t.nap",
			LogicalKey: func(in flowIn) string { return "nap:" + in.ID }, Version: 1},
		Manifest: m, Handler: backdoor}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	def, err := w.host.DefinitionFor("t.nap")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	putFlowIntake(t, w.pool, "ten1", "t.nap", "nap:n1", "fp1", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.nap", "nap:n1", []byte(`{"id":"n1"}`)); err != nil {
		t.Fatal(err)
	}
	// Drive 1 parks (marker writes 50ms).
	if err := driveFlow(t, w.host, "ten1", "nap:n1"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	// Flip the duration → drive 2 diverges (recorded vs evaluated).
	dur = 2 * time.Hour
	if err := driveFlow(t, w.host, "ten1", "nap:n1"); err != nil {
		t.Fatalf("drive returned error (must record + settle): %v", err)
	}
	wf := flowStatus(t, w, "ten1", "nap:n1")
	if wf.Status != tdurable.StatusFailed {
		t.Fatalf("status = %s, want failed", wf.Status)
	}
}

func TestFlowCorruptionDecidedWithoutRecord(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	// Surgery: delete the Load marker (pointer advanced past it).
	if _, err := w.pool.Exec(ctx, `DELETE FROM miniapp_step_markers`); err != nil {
		t.Fatal(err)
	}
	// Deliver to move past the wait — the corruption trips first
	// (pre-check runs before any verb on the next turn).
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "flow:e2e", Channel: "approve", Payload: []byte(`"yes"`)},
	); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive returned error (must record + settle): %v", err)
	}
	wf := flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusFailed {
		t.Fatalf("status = %s, want failed (loud corruption, never papered)", wf.Status)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.divergence" && strings.Contains(e.Details["detail"], "CORRUPTION") {
			found = true
		}
	}
	if !found {
		t.Fatal("corruption not audited as divergence")
	}
}

func TestFlowReturnBound(t *testing.T) {
	w := newFlowWorld(t)
	// Backdoor handler (translator bypass): giant output.
	big := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		return flowOut{ID: strings.Repeat("x", 1<<20)}, nil
	}
	app := sdk.New("big")
	ref := sdk.Flow[flowIn, flowOut](app, "t.big",
		sdk.Spec[flowIn]{Permission: "t.big",
			LogicalKey: func(in flowIn) string { return "big:" + in.ID }, Version: 1},
		big)
	m := flowtranslate.Manifest{Flow: "t.big", Handler: "big",
		Sites:  []flowtranslate.Site{},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: sdk.Spec[flowIn]{Permission: "t.big",
			LogicalKey: func(in flowIn) string { return "big:" + in.ID }, Version: 1},
		Manifest: m, Handler: big}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	def, err := w.host.DefinitionFor("t.big")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	putFlowIntake(t, w.pool, "ten1", "t.big", "big:b1", "fp1", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.big", "big:b1", []byte(`{"id":"b1"}`)); err != nil {
		t.Fatal(err)
	}
	// The return step rejects the oversized output (turn error —
	// loud, bounded redrive; never silently truncated).
	err = w.host.DriveFlow(ctx, "ten1", "big:b1")
	if err == nil || !strings.Contains(err.Error(), "exceeds bound") {
		t.Fatalf("err = %v, want bound rejection", err)
	}
}

func mkFlowJob(tenant, op, key, fp, input string) *river.Job[execa.FlowArgs] {
	return &river.Job[execa.FlowArgs]{Args: execa.FlowArgs{
		TenantArgs: t1river.TenantArgs{TenantID: tenant},
		Tenant:     tenant, Operation: op, Key: key, Fingerprint: fp, Input: []byte(input),
	}}
}

func TestFlowWorkerDispositions(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	ctx := context.Background()
	worker, err := NewFlowWorker(w.host, w.pool)
	if err != nil {
		t.Fatal(err)
	}
	// No intake → cancel.
	if err := worker.Work(ctx, mkFlowJob("t", "t.demoflow", "k", "f", `{}`)); err == nil ||
		!strings.Contains(err.Error(), "no intake") {
		t.Fatalf("no-intake err = %v", err)
	}
	// Fingerprint mismatch → cancel.
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:d1", "real", "u1", 1)
	if err := worker.Work(ctx, mkFlowJob("ten1", "t.demoflow", "flow:d1", "WRONG", `{"id":"d1"}`)); err == nil ||
		!strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("mismatch err = %v", err)
	}
	// Unbound op → cancel.
	putFlowIntake(t, w.pool, "ten1", "t.ghost", "flow:g1", "f", "u1", 1)
	if err := worker.Work(ctx, mkFlowJob("ten1", "t.ghost", "flow:g1", "f", `{"id":"g1"}`)); err == nil ||
		!strings.Contains(err.Error(), "no flow bound") {
		t.Fatalf("unbound err = %v", err)
	}
	// Version skew → 5min hold (same VersionHoldSnooze as B/C).
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:d2", "f2", "u1", 99)
	err = worker.Work(ctx, mkFlowJob("ten1", "t.demoflow", "flow:d2", "f2", `{"id":"d2"}`))
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != VersionHoldSnooze {
		t.Fatalf("skew err = %v", err)
	}
	// Undecodable input → cancel.
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:d3", "f3", "u1", 1)
	if err := worker.Work(ctx, mkFlowJob("ten1", "t.demoflow", "flow:d3", "f3", `{{{`)); err == nil ||
		!strings.Contains(err.Error(), "undecodable") {
		t.Fatalf("undecodable err = %v", err)
	}
	// Overlong key/input → cancel (deterministic, never poison).
	longKey := "flow:" + strings.Repeat("k", 200)
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", longKey, "f4", "u1", 1)
	if err := worker.Work(ctx, mkFlowJob("ten1", "t.demoflow", longKey, "f4", `{"id":"x"}`)); err == nil ||
		!strings.Contains(err.Error(), "exceeds durable") {
		t.Fatalf("long-key err = %v", err)
	}
	// Create-converge: second delivery proceeds (no dup workflow).
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:d5", "f5", "u1", 1)
	job := mkFlowJob("ten1", "t.demoflow", "flow:d5", "f5", `{"id":"d5"}`)
	if err := worker.Work(ctx, job); err != nil {
		t.Fatalf("first work: %v", err)
	}
	// Second delivery converges (no dup workflow) — past the
	// first turn's live claim (leases pace; bounded repoll).
	deadline := time.Now().Add(10 * time.Second)
	for {
		err := worker.Work(ctx, job)
		var busy *tdurable.BusyError
		if err == nil || !errors.As(err, &busy) {
			if err != nil {
				t.Fatalf("second work: %v", err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("second work never unbusied: %v", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM durable_workflows WHERE tenant_id='ten1' AND id='flow:d5'`).Scan(&n)
	if n != 1 {
		t.Fatalf("workflows = %d, want 1", n)
	}
	// Worker requires bound runtime.
	if _, err := NewFlowWorker(nil, w.pool); err == nil {
		t.Error("nil host accepted")
	}
	w2 := newFlowWorld(t)
	w2.host.flowrt = nil
	if _, err := NewFlowWorker(w2.host, w2.pool); err == nil {
		t.Error("unbound runtime accepted")
	}
}

func TestFlowKindRouting(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	ctx := context.Background()
	worker, err := NewFlowWorker(w.host, w.pool)
	if err != nil {
		t.Fatal(err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, worker)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 1}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	exec, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: flowApp,
		Auth: w.grants, River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindFlow(exec, demoFlowRef, flowSpec); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "trigger:fsched", "op:t.demoflow", "start"); err != nil {
		t.Fatal(err)
	}
	ref, err := exec.StartDetached(ctx, "ten1", "t.demoflow",
		flowIn{ID: "kr"}, execa.TriggerSource{Kind: "schedule", TriggerID: "fsched", Occurrence: "o1"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !strings.HasPrefix(ref, "v1:") {
		t.Fatalf("ref = %q", ref)
	}
	var kind, tenantID string
	_ = w.pool.QueryRow(ctx, `SELECT kind, args->>'tenant_id' FROM river_job ORDER BY id DESC LIMIT 1`).Scan(&kind, &tenantID)
	if kind != "miniapp.flow" {
		t.Fatalf("kind = %q", kind)
	}
	if tenantID != "ten1" {
		t.Fatalf("tenant_id = %q (fencing stamp missing)", tenantID)
	}
}

func TestFlowHeldMapsBusy(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	ctx := context.Background()
	// Revoke effect authority → the Effect step holds (denied) →
	// the wrapper maps Held to Busy (timed recheck, no burn).
	if err := w.grants.Revoke(ctx, "ten1", "u1", "op:t.demoflow", "t.demoflow"); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:held", "fp1", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.demoflow", "flow:held", []byte(`{"id":"held"}`)); err != nil {
		t.Fatal(err)
	}
	// Direct DriveFlow (no Busy-retry): assert the mapping type.
	err := w.host.DriveFlow(ctx, "ten1", "flow:held")
	var busy *tdurable.BusyError
	if !errors.As(err, &busy) {
		t.Fatalf("err = %T (%v), want BusyError", err, err)
	}
	// Restore → the SAME drive proceeds (nothing burned, nothing lost).
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.demoflow", "t.demoflow"); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "flow:held"); err != nil {
		t.Fatalf("restored: %v", err)
	}
	wf := flowStatus(t, w, "ten1", "flow:held")
	if wf.Status != tdurable.StatusWaiting || wf.NextStep != 2 {
		t.Fatalf("after restore: status=%s next=%d (want waiting@2)", wf.Status, wf.NextStep)
	}
}

// allowTenants is the test TenantAuth (allowlisted tenants only —
// production verifies against authoritative records).
type allowTenants struct {
	tenants map[string]bool
}

func (a allowTenants) VerifyTenant(ctx context.Context, tenantID string) error {
	if a.tenants[tenantID] {
		return nil
	}
	return t1river.ErrTenantUnknown
}

func TestFlowFencedEndToEnd(t *testing.T) {
	w := newFlowWorld(t)
	ctx := context.Background()
	// Client-first circularity (client ↔ EnqueueResume) breaks via
	// a captured variable (assigned before Start; production
	// wires the same shape at boot).
	var client *river.Client[pgx.Tx]
	rt2, err := tdurable.NewRuntime(tdurable.Config{Store: w.store, Claims: w.ks.Idempotency(),
		Audit: w.audit, Receipts: w.ks.Receipts(), ClaimTTL: time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error {
			if client == nil {
				return fmt.Errorf("client not ready")
			}
			return w.host.EnqueueResumeFor(client)(ctx, tenant, id)
		}})
	if err != nil {
		t.Fatal(err)
	}
	w.host.BindFlowRuntime(rt2, w.store, w.audit)
	bindDemoFlow(t, w)
	// Every turn-driving process registers its own definitions
	// (mirrors deploy reality — each boot registers what it drives).
	def, err := w.host.DefinitionFor("t.demoflow")
	if err != nil {
		t.Fatal(err)
	}
	if err := rt2.Register(def); err != nil {
		t.Fatal(err)
	}
	fw, err := NewFlowWorker(w.host, w.pool)
	if err != nil {
		t.Fatal(err)
	}
	fencing, err := t1river.NewFencingMiddleware(t1river.FencingConfig{
		Auth:     allowTenants{tenants: map[string]bool{"ten1": true}},
		Claims:   w.ks.Idempotency(),
		LeaseTTL: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, fw)
	river.AddWorker(workers, &t1river.ResumeWorker{Runtime: w.host.DurableRuntimeForRiver()})
	// D-04 topology: the fenced D client consumes ONLY D queues
	// (flows + resumes — never default, so D jobs can never run
	// unfenced; B/C stay on default with a separate client).
	client, err = river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			execa.QueueFlows: {MaxWorkers: 2},
			QueueResumes:     {MaxWorkers: 2},
		},
		Workers:    workers,
		Middleware: []rivertype.Middleware{fencing},
	})
	if err != nil {
		t.Fatal(err)
	}
	exec, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: flowApp,
		Auth: w.grants, River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindFlow(exec, demoFlowRef, flowSpec); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "trigger:fsched", "op:t.demoflow", "start"); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "trigger:fsched", "op:t.demoflow", "t.demoflow"); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Stop(context.Background()) })
	// Start detached → worker creates + parks at approval.
	ref, err := exec.StartDetached(ctx, "ten1", "t.demoflow",
		flowIn{ID: "fenced"}, execa.TriggerSource{Kind: "schedule", TriggerID: "fsched", Occurrence: "e2e-1"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !strings.HasPrefix(ref, "v1:") {
		t.Fatalf("ref = %q", ref)
	}
	var key string
	_ = w.pool.QueryRow(ctx, `SELECT logical_key FROM miniapp_job_intake
WHERE tenant_id='ten1' AND operation='t.demoflow'`).Scan(&key)
	waitStatus := func(want tdurable.Status, wantNext int) {
		t.Helper()
		deadline := time.Now().Add(30 * time.Second)
		for {
			wf, err := w.store.GetWorkflow(ctx, "ten1", key)
			if err == nil && wf.Status == want && (wantNext < 0 || wf.NextStep == wantNext) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("never reached %s@%d (wf=%+v err=%v)", want, wantNext, wf, err)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	waitStatus(tdurable.StatusWaiting, 2) // parked at approval
	// Signal via the RUNTIME (exercises EnqueueResume → durable-
	// resume job → fenced T1 worker → turn, all automatic).
	if err := rt2.Signal(ctx, "ten1", key, "approve", []byte(`"yes"`)); err != nil {
		t.Fatalf("signal: %v", err)
	}
	waitStatus(tdurable.StatusWaiting, 3) // auto-resumed past approval, parked at settle
	// Past the 50ms timer → the sweep supplies the driver (D-04:
	// DueWakeups → stamped resume → fenced turn, all automatic).
	// Deterministic: run one sweep tick directly (no periodic
	// wait — River scheduling is config, asserted below).
	time.Sleep(300 * time.Millisecond)
	sweepClient, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sw, err := NewSweepWorker(w.host, sweepClient)
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.Work(ctx, nil); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	waitStatus(tdurable.StatusCompleted, -1)
	// Fencing held: every job row carried tenant_id (middleware
	// would have canceled unstamped rows — assert none canceled).
	var canceled int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE state='cancelled'`).Scan(&canceled)
	if canceled != 0 {
		t.Fatalf("canceled jobs = %d", canceled)
	}
	// Topology held: D jobs rode D queues (never default).
	var dflt int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind IN ('miniapp.flow', 'durable-resume') AND queue = 'default'`).Scan(&dflt)
	if dflt != 0 {
		t.Fatalf("D jobs on default = %d", dflt)
	}
	// The periodic sweep entry exists (scheduling is config).
	if SweepPeriodicJob(river.PeriodicInterval(SweepInterval)) == nil {
		t.Fatal("no periodic sweep job")
	}
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='flow'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows = %d", n)
	}
}

func TestFlowTxMarkerSkips(t *testing.T) {
	// OD-2 mechanism (state-constructed): a Tx marker WITHOUT a
	// pointer advance (the post-crash shape: business committed,
	// Checkpoint never ran) makes the step SKIP re-execution and
	// complete from the record. The constructed state (marker
	// without business row) is impossible via the runtime (same-tx
	// atomicity) — this proves the MECHANISM (skip-on-marker);
	// D-02 proves the real window with row-lock-parked kills.
	w := newFlowWorld(t)
	bindDemoFlow(t, w)
	seedFlow(t, w, "ten1", "flow:e2e", `{"id":"e2e"}`)
	ctx := context.Background()
	// Construct: reserve marker with recorded result 1, pointer 0.
	// (The demo Tx writes taskverb_probe + returns 1; here only the
	// marker exists — the step must trust it and skip.)
	_, stepID := StepKey("ten1", "t.demoflow", "flow:e2e", "commit", nil)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_step_markers
(step_id, tenant, operation, result, schema_id) VALUES ($1,'ten1','t.demoflow','1','json/v1')`, stepID); err != nil {
		t.Fatal(err)
	}
	if err := w.store.InsertSignal(ctx, "ten1", tdurable.SignalRecord{
		WorkflowID: "flow:e2e", Channel: "approve", Payload: []byte(`"yes"`)},
	); err != nil {
		t.Fatal(err)
	}
	// Drive to settle park (reserve skipped along the way).
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive1: %v", err)
	}
	wf := flowStatus(t, w, "ten1", "flow:e2e")
	if wf.NextStep != 3 {
		t.Fatalf("after drive1: next=%d (want 3: profile+notify ran, approval consumed)", wf.NextStep)
	}
	time.Sleep(150 * time.Millisecond)
	if err := driveFlow(t, w.host, "ten1", "flow:e2e"); err != nil {
		t.Fatalf("drive2: %v", err)
	}
	wf = flowStatus(t, w, "ten1", "flow:e2e")
	if wf.Status != tdurable.StatusCompleted {
		t.Fatalf("final status = %s", wf.Status)
	}
	// The Tx NEVER re-executed (no business row — the constructed
	// marker stood in for the committed write).
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='flow'`).Scan(&n)
	if n != 0 {
		t.Fatalf("business rows = %d, want 0 (skipped via marker)", n)
	}
}

// TestFlowAdoptRequiresSourceVersion is the PH2-08 guard: adoption cannot
// prove step order when the source version is not bound, so it refuses and
// the workflow stays HELD rather than replaying against a possibly reordered
// target. t1/durable is untouched.
func TestFlowAdoptRequiresSourceVersion(t *testing.T) {
	w := newFlowWorld(t)
	m := extractDemoManifest(t, "t.demoflow")
	app2 := sdk.New("flowdemo-v2")
	spec2 := sdk.Spec[flowIn]{Permission: "t.demoflow",
		LogicalKey: func(in flowIn) string { return "flow:" + in.ID },
		Uses:       []sdk.CapabilityRef{flowMailer}, Version: 2}
	ref2 := sdk.Flow[flowIn, flowOut](app2, "t.demoflow", spec2, sdk.WithSignals("approve"), demoFlowHandler)
	if err := BindFlow(w.host, app2, FlowBinding[flowIn, flowOut]{Ref: ref2,
		Spec: spec2, Manifest: m, Handler: demoFlowHandler}); err != nil {
		t.Fatalf("bind v2: %v", err)
	}
	def, err := w.host.DefinitionFor("t.demoflow")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	seedFlow(t, w, "ten1", "flow:src", `{"id":"src"}`)
	err = w.host.AdoptVersion(context.Background(), "ten1", "t.demoflow", "flow:src", 1, 2, "operator", "test")
	if err == nil || !strings.Contains(err.Error(), "cannot prove step order") {
		t.Fatalf("adoption without the source version = %v (must refuse)", err)
	}
}

// TestFlowBindRejectsDuplicateStepNames is the PH2-07 guard: durable records
// are keyed by step name, so a duplicate inside one version is rejected at
// bind, before registration or execution. t1/durable is untouched.
func TestFlowBindRejectsDuplicateStepNames(t *testing.T) {
	w := newFlowWorld(t)
	m := extractDemoManifest(t, "t.demoflow")
	m.Sites = append(m.Sites, m.Sites[0])
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	err := BindFlow(w.host, flowApp, FlowBinding[flowIn, flowOut]{
		Ref: demoFlowRef, Spec: flowSpec, Manifest: m, Handler: demoFlowHandler})
	if err == nil || !strings.Contains(err.Error(), "duplicate durable step name") {
		t.Fatalf("duplicate step names accepted: %v", err)
	}
	if _, ok := w.host.flowVersion("t.demoflow", flowSpec.Version); ok {
		t.Fatal("a rejected bind registered a flow version")
	}
}
