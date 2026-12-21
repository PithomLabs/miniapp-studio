package execb

// P7-REM-F04 battery: B/C wire-schema identity + compatibility
// (v3 §14.2/§14.3/§20.7). Root invariant: same-Version
// incompatible wire-schema changes are detected and HELD
// before handler execution; genuinely additive changes still
// flow. Mechanism: bind-time reflect shapes (wireschema),
// persisted at Start (intake) / record (markers), compared
// deployed-vs-recorded at worker resolve / replay. Deploy skew
// is simulated by REBINDING new types (same process, new code
// — the rolling-deploy shape). DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// schemaWorld is a lean B-host world (pool + execa + execb +
// worker) for deploy-skew simulation (rebind = new deploy).
type schemaWorld struct {
	pool   *pgxpool.Pool
	exec   *execa.Executor
	host   *Host
	worker *Worker
	grants *fx.GrantStore
	client *river.Client[pgx.Tx]
}

func newSchemaWorld(t *testing.T, app *sdk.App, auth authz.Policy) *schemaWorld {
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
	if err := execa.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := fx.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution",
		"river_job", "kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts",
		"kernel_receipts", "miniapp_effect_attempt_authz", "miniapp_effect_grants", "miniapp_step_markers"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	exec, err := execa.New(execa.Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: auth, River: client})
	if err != nil {
		t.Fatal(err)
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
	worker, err := NewWorker(host, pool)
	if err != nil {
		t.Fatal(err)
	}
	return &schemaWorld{pool: pool, exec: exec, host: host, worker: worker, grants: grants, client: client}
}

// scStaticAuth allows u1 to kick op (command perm) + Start it.
func scStaticAuth(op, perm string) authz.Policy {
	return authz.NewStaticPolicy([]authz.Grant{
		{Subject: "u1", Object: "op:" + op + ".kick", Operation: perm + ".kick"},
		{Subject: "u1", Object: "op:" + op, Operation: "start"},
	})
}

// Matrix input shapes: one old + one new per case (same op,
// same version — the skew the platform must catch).
type scOld struct {
	A string `json:"a"`
	B int    `json:"b"`
}

type scRenamed struct {
	A string `json:"a"`
	Z int    `json:"b2"`
}

type scRemoved struct {
	A string `json:"a"`
}

type scTypeChg struct {
	A string `json:"a"`
	B string `json:"b"`
}

type scRetagged struct {
	A string `json:"a"`
	B int    `json:"bee"`
}

type scAddedReq struct {
	A string `json:"a"`
	B int    `json:"b"`
	C string `json:"c"`
}

type scAddedOpt struct {
	A string  `json:"a"`
	B int     `json:"b"`
	C *string `json:"c"`
}

type scNestedOld struct {
	A string `json:"a"`
	N scOld  `json:"n"`
}

type scNestedNew struct {
	A string     `json:"a"`
	N scAddedReq `json:"n"`
}

// scProbe records handler observations (ran + seen values).
type scProbe struct {
	ran  atomic.Bool
	seen atomic.Value // string summary
}

func (p *scProbe) mark(v string) {
	p.ran.Store(true)
	p.seen.Store(v)
}

// schemaRefs pre-registers op + kicker on app (before world
// construction — execa.New snapshots the registry).
type schemaRefs[I any] struct {
	jref  sdk.AsyncOperationRef[I]
	jspec sdk.Spec[I]
	cref  sdk.SyncOperationRef[I]
	cspec sdk.Spec[I]
}

func registerSchemaJob[I any](app *sdk.App, op, perm string) schemaRefs[I] {
	jspec := sdk.Spec[I]{Permission: perm, LogicalKey: func(v I) string { return "k1" }, Version: 1}
	jref := sdk.Job[I](app, op, jspec, func(ctx sdk.Task, in I) error { return nil })
	cspec := sdk.Spec[I]{Permission: perm + ".kick", LogicalKey: func(v I) string { return "kick" }}
	cref := sdk.Command[I, string](app, op+".kick", cspec,
		func(wr sdk.Writer, in I) (string, error) { return "", nil })
	return schemaRefs[I]{jref: jref, jspec: jspec, cref: cref, cspec: cspec}
}

// startSchemaJob Starts op with in through a real Command
// (full Start path — intake + shapes + enqueue).
func startSchemaJob[I any](t *testing.T, w *schemaWorld, r schemaRefs[I], op string, in I) {
	t.Helper()
	ctx := tenantctx.Install(context.Background(), "ten1", "u1")
	if err := execa.BindJob(w.exec, r.jref, r.jspec); err != nil {
		t.Fatal(err)
	}
	_, err := execa.InvokeCommand(ctx, w.exec, execa.CommandOp[I, string]{
		Ref: r.cref, Spec: r.cspec,
		Handler: func(wr sdk.Writer, in I) (string, error) {
			return sdk.Start(wr, sdk.Site("s"), r.jref, in)
		}}, "ten1", "u1", in)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
}

// driveSchemaWorker runs the B1 worker over the enqueued job
// (args read back from the REAL river row — the exact bytes
// Start persisted).
func driveSchemaWorker(t *testing.T, w *schemaWorld, tenant, op string) error {
	t.Helper()
	ctx := context.Background()
	var raw json.RawMessage
	if err := w.pool.QueryRow(ctx, `SELECT args FROM river_job
WHERE kind = 'miniapp.job' ORDER BY id DESC LIMIT 1`).Scan(&raw); err != nil {
		t.Fatalf("no enqueued job: %v", err)
	}
	var args execa.JobArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatalf("args: %v", err)
	}
	if args.Operation != op || args.Tenant != tenant {
		t.Fatalf("args = %+v", args)
	}
	return w.worker.Work(ctx, &river.Job[execa.JobArgs]{Args: args})
}

func assertSchemaHold(t *testing.T, err error, probe *scProbe) {
	t.Helper()
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != VersionHoldSnooze {
		t.Fatalf("err = %v (want %v schema-skew snooze)", err, VersionHoldSnooze)
	}
	if probe.ran.Load() {
		t.Fatalf("handler RAN under skew (saw %v — must hold before execution)", probe.seen.Load())
	}
}

// bindSchemaJob binds NewI on app2 (same op/version — the
// "new deploy") with a capturing handler.
func bindSchemaJob[I any](t *testing.T, w *schemaWorld, op, perm string, probe *scProbe, show func(I) string) {
	t.Helper()
	app2 := sdk.New("schema2")
	spec := sdk.Spec[I]{Permission: perm, LogicalKey: func(v I) string { return "k1" }, Version: 1}
	ref := sdk.Job[I](app2, op, spec, func(ctx sdk.Task, in I) error { return nil })
	if err := BindJob(w.host, app2, JobBinding[I]{Ref: ref, Spec: spec,
		Handler: func(ctx sdk.Task, in I) error {
			probe.mark(show(in))
			return nil
		}}); err != nil {
		t.Fatal(err)
	}
}

// inputCases drives the input-shape matrix: Start with scOld
// (deploy 1), rebind NewI (deploy 2, same version), drive.
// wantHold decides the verdict.
func inputCases(t *testing.T, op string, cases []struct {
	name     string
	bindNew  func(t *testing.T, w *schemaWorld, probe *scProbe)
	wantHold bool
}) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app := sdk.New("schema")
			refs := registerSchemaJob[scOld](app, op, "t.schema")
			w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
			probe := &scProbe{}
			startSchemaJob(t, w, refs, op, scOld{A: "a", B: 7})
			c.bindNew(t, w, probe)
			err := driveSchemaWorker(t, w, "ten1", op)
			if c.wantHold {
				assertSchemaHold(t, err, probe)
			} else {
				if err != nil {
					t.Fatalf("flow case err = %v", err)
				}
				if !probe.ran.Load() {
					t.Fatal("flow case: handler never ran")
				}
			}
		})
	}
}

func TestSchemaInputMatrix(t *testing.T) {
	op := "t.schema"
	inputCases(t, op, []struct {
		name     string
		bindNew  func(t *testing.T, w *schemaWorld, probe *scProbe)
		wantHold bool
	}{
		{"renamed", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scRenamed) string {
				return v.A + "/" + string(rune(v.Z))
			})
		}, true},
		{"removed-flows", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scRemoved) string { return v.A })
		}, false},
		{"type-changed", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scTypeChg) string { return v.A + v.B })
		}, true},
		{"retagged", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scRetagged) string { return v.A })
		}, true},
		{"added-required", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scAddedReq) string { return v.C })
		}, true},
		{"added-optional-flows", func(t *testing.T, w *schemaWorld, p *scProbe) {
			bindSchemaJob(t, w, op, "t.schema", p, func(v scAddedOpt) string {
				if v.C == nil {
					return "nil-ok"
				}
				return *v.C
			})
		}, false},
	})
}

func TestSchemaInputNested(t *testing.T) {
	op := "t.scheman"
	app := sdk.New("schema")
	refs := registerSchemaJob[scNestedOld](app, op, "t.schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	probe := &scProbe{}
	startSchemaJob(t, w, refs, op, scNestedOld{A: "a", N: scOld{A: "x", B: 1}})
	bindSchemaJob(t, w, op, "t.schema", probe, func(v scNestedNew) string { return v.N.A })
	assertSchemaHold(t, driveSchemaWorker(t, w, "ten1", op), probe)
}

// Result-shape legs: a B-job Tx records OUT v1, then the
// handler is rebound with OUT v2 and the same step replays.
// Incompatible OUT ⇒ replay HOLDS (never reinterprets the
// recorded bytes); additive OUT ⇒ recorded bytes return.
type scOutV1 struct {
	X string `json:"x"`
}

type scOutV2Break struct {
	X string `json:"x"`
	Y string `json:"y"` // added required: old bytes lack it
}

type scOutV2Add struct {
	X string  `json:"x"`
	Y *string `json:"y"` // added optional: nil-safe
}

func bindSchemaTxJob[O any](t *testing.T, w *schemaWorld, app *sdk.App, op string, ran *atomic.Bool) {
	t.Helper()
	spec := sdk.Spec[scOld]{Permission: "t.schema", LogicalKey: func(v scOld) string { return "k1" }, Version: 1}
	ref := sdk.Job[scOld](app, op, spec, func(ctx sdk.Task, in scOld) error { return nil })
	if err := BindJob(w.host, app, JobBinding[scOld]{Ref: ref, Spec: spec,
		Handler: func(ctx sdk.Task, in scOld) error {
			out, err := sdk.Tx(ctx, "t1", func(wr sdk.Writer) (O, error) {
				ran.Store(true)
				var zero O
				return zero, nil
			})
			_ = out
			return err
		}}); err != nil {
		t.Fatal(err)
	}
}

func invokeSchemaTx(t *testing.T, w *schemaWorld, op string, in scOld) error {
	t.Helper()
	ctx := tenantctx.Install(context.Background(), "ten1", "u1")
	perm := authz.Permission{Subject: "u1", Object: "op:" + op, Operation: "t.schema"}
	return w.host.Invoke(ctx, op, "ten1", "u1", perm, in)
}

func TestSchemaResultHold(t *testing.T) {
	op := "t.schemares"
	app := sdk.New("schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	var ran1, ran2 atomic.Bool
	bindSchemaTxJob[scOutV1](t, w, app, op, &ran1)
	if err := invokeSchemaTx(t, w, op, scOld{A: "a", B: 1}); err != nil {
		t.Fatalf("invoke#1: %v", err)
	}
	if !ran1.Load() {
		t.Fatal("invoke#1 never ran")
	}
	app2 := sdk.New("schema2")
	bindSchemaTxJob[scOutV2Break](t, w, app2, op, &ran2)
	err := invokeSchemaTx(t, w, op, scOld{A: "a", B: 1})
	var held *fx.HeldError
	if !errors.As(err, &held) || !strings.Contains(held.Reason, "schema") {
		t.Fatalf("replay err = %v (want schema-skew Held)", err)
	}
	if ran2.Load() {
		t.Fatal("rebound fn RAN on skewed replay (must hold first)")
	}
}

func TestSchemaResultAdditiveFlows(t *testing.T) {
	op := "t.schemaresadd"
	app := sdk.New("schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	var ran1, ran2 atomic.Bool
	bindSchemaTxJob[scOutV1](t, w, app, op, &ran1)
	if err := invokeSchemaTx(t, w, op, scOld{A: "a", B: 1}); err != nil {
		t.Fatalf("invoke#1: %v", err)
	}
	app2 := sdk.New("schema2")
	bindSchemaTxJob[scOutV2Add](t, w, app2, op, &ran2)
	if err := invokeSchemaTx(t, w, op, scOld{A: "a", B: 1}); err != nil {
		t.Fatalf("replay err = %v (additive must flow)", err)
	}
	if ran2.Load() {
		t.Fatal("rebound fn RAN (must replay recorded)")
	}
}

// TestSchemaGrandfatherNull: intake rows without a recorded
// shape (pre-enforcement legacy, direct inserts) flow
// unimpeded — the check only constrains versioned work.
// NOTE: mechanism-absent RED (the shape column does not exist
// pre-fix); behavioral for jobs is carried above.
func TestSchemaGrandfatherNull(t *testing.T) {
	op := "t.schemagf"
	app := sdk.New("schema")
	refs := registerSchemaJob[scOld](app, op, "t.schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	probe := &scProbe{}
	startSchemaJob(t, w, refs, op, scOld{A: "a", B: 7})
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_job_intake SET input_shape = NULL
WHERE tenant_id = 'ten1' AND operation = $1`, op); err != nil {
		t.Fatalf("null-out: %v", err)
	}
	bindSchemaJob(t, w, op, "t.schema", probe, func(v scAddedReq) string { return v.C })
	if err := driveSchemaWorker(t, w, "ten1", op); err != nil {
		t.Fatalf("grandfathered err = %v (want flow)", err)
	}
	if !probe.ran.Load() {
		t.Fatal("grandfathered handler never ran")
	}
}

// TestSchemaTimeFieldFlows: opaque-identical shapes (time.Time
// inputs, same type across the deploy) flow — timestamps must
// not break deploys.
func TestSchemaTimeFieldFlows(t *testing.T) {
	type scTime struct {
		At time.Time `json:"at"`
	}
	op := "t.schematime"
	app := sdk.New("schema")
	refs := registerSchemaJob[scTime](app, op, "t.schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	probe := &scProbe{}
	startSchemaJob(t, w, refs, op, scTime{At: time.Unix(1000, 0).UTC()})
	bindSchemaJob(t, w, op, "t.schema", probe, func(v scTime) string { return v.At.String() })
	if err := driveSchemaWorker(t, w, "ten1", op); err != nil {
		t.Fatalf("time input err = %v", err)
	}
	if !probe.ran.Load() {
		t.Fatal("time handler never ran")
	}
}

// scEVCap is a scriptable provider over concrete Req/Resp
// (calls counts real invocations).
type scEVCap[Req, Resp any] struct {
	id     string
	calls  *atomic.Int32
	callFn func(req Req) (Resp, error)
}

func (c *scEVCap[Req, Resp]) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *scEVCap[Req, Resp]) Call(_ any, _ sdk.Connection, req Req, _ sdk.EffectID) (Resp, error) {
	c.calls.Add(1)
	return c.callFn(req)
}
func (c *scEVCap[Req, Resp]) Reconcile(_ any, _ sdk.Connection, _ Req, _ sdk.EffectID) (Resp, sdk.Outcome, error) {
	return *new(Resp), sdk.OutcomeUnknown, nil
}
func (c *scEVCap[Req, Resp]) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

// TestSchemaEffectErasedHold: the PRODUCTION effect path
// (type-erased h.effect) replays compare via the bound
// registry — a same-ID Resp change holds on redelivery with
// zero provider re-calls.
func TestSchemaEffectErasedHold(t *testing.T) {
	op := "t.schemaef"
	app := sdk.New("schema")
	w := newSchemaWorld(t, app, scStaticAuth(op, "t.schema"))
	ctx := tenantctx.Install(context.Background(), "ten1", "u1")
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:"+op, "t.schema"); err != nil {
		t.Fatal(err)
	}
	var calls1, calls2 atomic.Int32
	capV1 := &scEVCap[scOld, scOutV1]{id: "sc.eff", calls: &calls1}
	capV1.callFn = func(req scOld) (scOutV1, error) { return scOutV1{X: "x1"}, nil }
	decl := sdk.CapabilityDeclaration{Name: "sc.eff", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "sc", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}}
	realConn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, "http://127.0.0.1:1", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := BindCapability(w.host, capV1, decl, realConn); err != nil {
		t.Fatal(err)
	}
	spec := sdk.Spec[scOld]{Permission: "t.schema", LogicalKey: func(v scOld) string { return "k1" }, Version: 1}
	ref := sdk.Job[scOld](app, op, spec, func(ctx sdk.Task, in scOld) error { return nil })
	effectHandler := func(ctx sdk.Task, in scOld) error {
		_, err := sdk.Effect(ctx, "send", sdk.CapabilityRef{ID: "sc.eff"}, in)
		return err
	}
	if err := BindJob(w.host, app, JobBinding[scOld]{Ref: ref,
		Spec: sdk.Spec[scOld]{Permission: "t.schema", LogicalKey: spec.LogicalKey,
			Uses: []sdk.CapabilityRef{{ID: "sc.eff"}}, Version: 1},
		Handler: effectHandler}); err != nil {
		t.Fatal(err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:" + op, Operation: "t.schema"}
	if err := w.host.Invoke(ctx, op, "ten1", "u1", perm, scOld{A: "a", B: 1}); err != nil {
		t.Fatalf("invoke#1: %v", err)
	}
	if calls1.Load() != 1 {
		t.Fatalf("calls#1 = %d", calls1.Load())
	}
	// Same deployment generation, conflicting duplicate: rejected with no
	// mutation of the descriptive view.
	conflict := decl
	conflict.Idempotency.Scope = "different"
	if err := BindCapability(w.host, &scEVCap[scOld, scOutV1]{id: "sc.eff", calls: &calls1}, conflict, realConn); err == nil {
		t.Fatal("same-generation conflicting declaration accepted")
	}
	if got := w.host.declOf["sc.eff"]; got.Idempotency.Scope != "sc" {
		t.Fatalf("rejected bind mutated the declaration: %+v", got)
	}
	// Deploy 2: the trusted deployment lifecycle establishes the boundary,
	// then the same capability ID is bound with a breaking Resp. The
	// schema change reaches the hold path; the provider is never re-called.
	w.host.beginDeployment()
	capV2 := &scEVCap[scOld, scOutV2Break]{id: "sc.eff", calls: &calls2}
	capV2.callFn = func(req scOld) (scOutV2Break, error) { return scOutV2Break{}, nil }
	if err := BindCapability(w.host, capV2, decl, realConn); err != nil {
		t.Fatal(err)
	}
	err = w.host.Invoke(ctx, op, "ten1", "u1", perm, scOld{A: "a", B: 1})
	var held *fx.HeldError
	if !errors.As(err, &held) || !strings.Contains(held.Reason, "schema") {
		t.Fatalf("redelivery err = %v (want schema-skew Held)", err)
	}
	if calls2.Load() != 0 {
		t.Fatalf("redelivery re-called (%d) under skew", calls2.Load())
	}
}

// TestSchemaBatchInputHold: the batch worker enforces the same
// input rule (renamed batch input ⇒ deploy-skew hold, zero
// items run). Real Start (deploy 1), execb rebind (deploy 2).
func TestSchemaBatchInputHold(t *testing.T) {
	type batchNew struct {
		Period string `json:"period"`
	}
	bw := newBatchWorld(t, map[string][]batchRec{"2026-01": {{Name: "a"}}}, 10)
	op := "t.reconcile"
	ctx := tenantctx.Install(context.Background(), "ten1", "u1")
	// Starter deploy (deploy 1): own app (batch + kicker
	// pre-registered) + executor; real InvokeCommand Start.
	app1 := sdk.New("schemab1")
	jspec := sdk.Spec[batchIn]{Permission: op, LogicalKey: func(in batchIn) string { return "rec:" + in.Month }, Version: 1}
	jref := sdk.Batch[batchIn](app1, op, jspec, bw.source,
		func(ctx sdk.Item, r sdk.Record[batchRec]) error { return nil })
	cspec := sdk.Spec[batchIn]{Permission: op + ".kick", LogicalKey: func(in batchIn) string { return "kick:" + in.Month }}
	cref := sdk.Command[batchIn, string](app1, op+".kick", cspec,
		func(wr sdk.Writer, in batchIn) (string, error) { return "", nil })
	client, err := river.NewClient(riverpgxv5.New(bw.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	exec1, err := execa.New(execa.Config{Pool: bw.pool, Pol: policy.Default(), App: app1,
		Auth: scStaticAuth(op, op), River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindBatch(exec1, jref, jspec); err != nil {
		t.Fatal(err)
	}
	if _, err := execa.InvokeCommand(ctx, exec1, execa.CommandOp[batchIn, string]{
		Ref: cref, Spec: cspec,
		Handler: func(wr sdk.Writer, in batchIn) (string, error) {
			return sdk.Start(wr, sdk.Site("s"), jref, in)
		}}, "ten1", "u1", batchIn{Month: "2026-01"}); err != nil {
		t.Fatalf("start: %v", err)
	}
	// Worker deploy (deploy 2): rebind with the RENAMED input
	// (same op/version/records — only the input shape moved).
	app2 := sdk.New("schemab2")
	spec2 := sdk.Spec[batchNew]{Permission: op, LogicalKey: func(in batchNew) string { return "rec:" + in.Period }, Version: 1}
	ref2 := sdk.Batch[batchNew](app2, op, spec2, bw.source,
		func(ctx sdk.Item, r sdk.Record[batchRec]) error { return nil })
	if err := BindBatch(bw.host, app2, BatchBinding[batchNew, batchQ, batchRec]{Ref: ref2, Spec: spec2,
		Source: bw.source, QueryOf: func(in batchNew) batchQ { return batchQ{Month: in.Period} },
		Handler: bw.itemHandler}); err != nil {
		t.Fatal(err)
	}
	var raw json.RawMessage
	if err := bw.pool.QueryRow(ctx, `SELECT args FROM river_job
WHERE kind = 'miniapp.batch' ORDER BY id DESC LIMIT 1`).Scan(&raw); err != nil {
		t.Fatalf("no enqueued batch: %v", err)
	}
	var args execa.BatchArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatal(err)
	}
	err = bw.bworker.Work(ctx, &river.Job[execa.BatchArgs]{Args: args})
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != VersionHoldSnooze {
		t.Fatalf("err = %v (want %v schema-skew snooze)", err, VersionHoldSnooze)
	}
	ran := 0
	bw.runs.Range(func(_, _ any) bool { ran++; return true })
	if ran != 0 {
		t.Fatalf("items ran = %d (must hold before execution)", ran)
	}
}
