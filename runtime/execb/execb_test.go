package execb

// AP1-B1 slice end-to-end: Command→Start→River→worker→provider,
// worker disposition mapping, binding refusals, lease/snooze
// coupling guard. DB legs need TEST_MINIAPP_DATABASE_URL. The E2E
// leg runs a REAL River client with workers against a REAL HTTP
// provider double (httptest) — the full B1 stack, no mocks at the
// transport or queue layers.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/ids"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type orderIn struct {
	ID string `json:"id"`
}
type followupIn struct {
	OrderID string `json:"order_id"`
}
type sendResp struct {
	Sent bool `json:"sent"`
}

// httpCap is a REAL HTTP adapter against a test provider: proves
// the transport in-stack (relative path, bounded bodies, timeout).
type httpCap struct {
	id    string
	calls int
	mu    sync.Mutex
	eids  []sdk.EffectID
}

func (c *httpCap) observed() []sdk.EffectID {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]sdk.EffectID(nil), c.eids...)
}

func (c *httpCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *httpCap) Call(ctx any, conn sdk.Connection, req followupIn, id sdk.EffectID) (sendResp, error) {
	c.calls++
	c.mu.Lock()
	c.eids = append(c.eids, id)
	c.mu.Unlock()
	body, _ := json.Marshal(map[string]string{"order": req.OrderID, "effect": string(id)})
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "POST", Path: "send", Body: body})
	if err != nil {
		return sendResp{}, err
	}
	if resp.StatusCode >= 300 {
		return sendResp{}, &fx.RetryableError{Err: errors.New("provider busy")}
	}
	return sendResp{Sent: true}, nil
}
func (c *httpCap) Reconcile(ctx any, conn sdk.Connection, req followupIn, id sdk.EffectID) (sendResp, sdk.Outcome, error) {
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "status", Query: map[string]string{"effect": string(id)}})
	if err != nil {
		return sendResp{}, sdk.OutcomeUnknown, err
	}
	if strings.Contains(string(resp.Body), `"sent":true`) {
		return sendResp{Sent: true}, sdk.OutcomeApplied, nil
	}
	return sendResp{}, sdk.OutcomeUnknown, nil
}
func (c *httpCap) Classify(err error) sdk.Outcome {
	var re *fx.RetryableError
	if errors.As(err, &re) {
		return sdk.OutcomeNotApplied
	}
	return sdk.OutcomeUnknown
}

type b1World struct {
	pool   *pgxpool.Pool
	k6     idempotency.Store
	exec   *execa.Executor
	driver *fx.Driver
	host   *Host
	worker *Worker
	app    *sdk.App
	cmdRef sdk.SyncOperationRef[orderIn]
	jobRef sdk.AsyncOperationRef[followupIn]
	cap    *httpCap
	srv    *httptest.Server
	hits   *atomic.Int32
}

func newB1World(t *testing.T) *b1World {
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
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatalf("river: %v", err)
	}
	app := sdk.New("b1")
	cmdRef := sdk.Command[orderIn, string](app, "t.order",
		sdk.Spec[orderIn]{Permission: "t.order", LogicalKey: func(in orderIn) string { return "ord:" + in.ID }},
		func(ctx sdk.Writer, in orderIn) (string, error) { return "", nil })
	jobRef := sdk.Job[followupIn](app, "t.followup",
		sdk.Spec[followupIn]{Permission: "t.followup", LogicalKey: func(in followupIn) string { return "fol:" + in.OrderID }, Version: 1},
		func(ctx sdk.Task, in followupIn) error { return nil })
	exec, err := execa.New(execa.Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "u1", Object: "op:t.order", Operation: "t.order"},
			{Subject: "u1", Object: "op:t.followup", Operation: "start"},
		}),
		River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindJob(exec, jobRef, sdk.Spec[followupIn]{Permission: "t.followup",
		LogicalKey: func(in followupIn) string { return "fol:" + in.OrderID }, Version: 1}); err != nil {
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
	hc := http.DefaultClient
	hc.Timeout = 5 * time.Second
	conn, err := fx.NewConn(hc, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	cap := &httpCap{id: "test.mailer"}
	if err := BindCapability(host, cap, sdk.CapabilityDeclaration{
		Name: "test.mailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "mailer", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		t.Fatal(err)
	}
	if err := BindJob(host, app, JobBinding[followupIn]{Ref: jobRef,
		Spec: sdk.Spec[followupIn]{Permission: "t.followup",
			LogicalKey: func(in followupIn) string { return "fol:" + in.OrderID },
			Uses:       []sdk.CapabilityRef{{ID: "test.mailer"}}, Version: 1},
		Handler: func(ctx sdk.Task, in followupIn) error {
			_, err := sdk.Effect(ctx, "send", sdk.CapabilityRef{ID: "test.mailer"}, in)
			return err
		}}); err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorker(host, pool)
	if err != nil {
		t.Fatal(err)
	}
	return &b1World{pool: pool, k6: ks.Idempotency(), exec: exec, driver: driver, host: host, worker: worker,
		app: app, cmdRef: cmdRef, jobRef: jobRef, cap: cap, srv: srv, hits: &hits}
}

// TestB1EndToEnd is THE slice proof: Command (with Start) → River →
// worker → real HTTP provider, exactly-once end to end, then
// duplicate-command convergence (no second job, no second call).
func TestB1EndToEnd(t *testing.T) {
	w := newB1World(t)
	ctx := context.Background()
	if err := grantFx(t, w); err != nil {
		t.Fatal(err)
	}
	cmdOp := execa.CommandOp[orderIn, string]{Ref: w.cmdRef,
		Spec: sdk.Spec[orderIn]{Permission: "t.order", LogicalKey: func(in orderIn) string { return "ord:" + in.ID }},
		Handler: func(wr sdk.Writer, in orderIn) (string, error) {
			return sdk.Start(wr, "start-fol", w.jobRef, followupIn{OrderID: in.ID})
		}}
	if _, err := execa.InvokeCommand(ctx, w.exec, cmdOp, "ten1", "u1", orderIn{ID: "o1"}); err != nil {
		t.Fatal(err)
	}
	// Run the River worker for real (started client drains the queue).
	workers := river.NewWorkers()
	river.AddWorker(workers, w.worker)
	rclient, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 2}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rclient.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rclient.Stop(context.Background()) })
	waitJobDone(t, w.pool, `completed`)
	if w.hits.Load() != 1 {
		t.Fatalf("provider hits = %d, want exactly 1", w.hits.Load())
	}
	if w.cap.calls != 1 {
		t.Fatalf("adapter calls = %d, want 1", w.cap.calls)
	}
	// Duplicate command converges: same ref, no new job, no new call.
	ref2, err := execa.InvokeCommand(ctx, w.exec, cmdOp, "ten1", "u1", orderIn{ID: "o1"})
	if err != nil {
		t.Fatal(err)
	}
	_ = ref2
	var jobs int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job`).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("river jobs = %d, want 1", jobs)
	}
	if w.hits.Load() != 1 {
		t.Fatalf("provider hits after dup = %d", w.hits.Load())
	}
}

// grantFx grants u1 the effect-execution authority in the fx grant
// store (separate from the StaticPolicy command grants — the two
// policies compose: command ingress + effect execution).
func grantFx(t *testing.T, w *b1World) error {
	t.Helper()
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		return err
	}
	return grants.Grant(context.Background(), "ten1", "u1", "op:t.followup", "t.followup")
}

func waitJobDone(t *testing.T, pool *pgxpool.Pool, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		var state string
		err := pool.QueryRow(ctx, `SELECT state FROM river_job ORDER BY id DESC LIMIT 1`).Scan(&state)
		if err == nil && state == want {
			return
		}
		if err == nil && (state == "discarded" || state == "cancelled") {
			t.Fatalf("job %s (want %s)", state, want)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("job never %s (last=%q err=%v)", want, state, err)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestWorkerDispositions(t *testing.T) {
	w := newB1World(t)
	ctx := context.Background()
	mkJob := func(tenant, op, key, fp string, input string) *river.Job[execa.JobArgs] {
		return &river.Job[execa.JobArgs]{Args: execa.JobArgs{
			Tenant: tenant, Operation: op, Key: key, Fingerprint: fp, Input: []byte(input),
		}}
	}
	// No intake → terminal cancel (Start-only ingress).
	if err := w.worker.Work(ctx, mkJob("t", "t.followup", "k", "f", `{}`)); err == nil {
		t.Fatal("no-intake accepted")
	} else {
		var ce *rivertype.JobCancelError
		if !errors.As(err, &ce) || !strings.Contains(err.Error(), "no intake") {
			t.Fatalf("no-intake err = %T (%v), want JobCancel", err, err)
		}
	}
	// Fingerprint mismatch → terminal cancel.
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by) VALUES ('t','t.followup','k','real','u1')`); err != nil {
		t.Fatal(err)
	}
	if err := w.worker.Work(ctx, mkJob("t", "t.followup", "k", "WRONG", `{}`)); err == nil ||
		!strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("mismatch err = %v", err)
	}
	// Unbound op → terminal cancel.
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by) VALUES ('t','t.ghost','k','f','u1')`); err != nil {
		t.Fatal(err)
	}
	if err := w.worker.Work(ctx, mkJob("t", "t.ghost", "k", "f", `{"id":"x"}`)); err == nil ||
		!strings.Contains(err.Error(), "no handler") {
		t.Fatalf("unbound err = %v", err)
	}
}

func TestWorkerHeldSnoozes(t *testing.T) {
	w := newB1World(t) // NOTE: no fx grant → effect authz denies
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ('ten1','t.followup','fol:f1','fp','u1',1)`); err != nil {
		t.Fatal(err)
	}
	job := &river.Job[execa.JobArgs]{Args: execa.JobArgs{
		Tenant: "ten1", Operation: "t.followup", Key: "fol:f1",
		Fingerprint: "fp", Input: []byte(`{"order_id":"f1"}`),
	}}
	err := w.worker.Work(ctx, job)
	if err == nil {
		t.Fatal("denied work accepted")
	}
	// Held must surface as a River snooze (not an error retry, not
	// a cancel): assert the concrete snooze type + duration.
	var se *river.JobSnoozeError
	if !errors.As(err, &se) {
		t.Fatalf("held err type = %T (%v), want JobSnoozeError", err, err)
	}
	if se.Duration != JobSnooze {
		t.Fatalf("snooze = %v, want %v", se.Duration, JobSnooze)
	}
	if w.cap.calls != 0 {
		t.Fatalf("denied work called provider %d times", w.cap.calls)
	}
}

// TestSnoozeExceedsLease pins the timing coupling: held-work
// rechecks must land strictly past K6 lease lapse (else they just
// re-hold noisily). Wide margin enforced (6x); shrinking the
// margin fails loudly here, forcing a conscious decision.
func TestSnoozeExceedsLease(t *testing.T) {
	if JobSnooze < 6*fx.DefaultLeaseTTL {
		t.Fatalf("snooze %v < 6x lease %v", JobSnooze, fx.DefaultLeaseTTL)
	}
}

// TestVersionSkewHolds pins v3 §20.7: in-flight work executes
// under its Start-time callee version; skew HOLDS (distinct
// 5-minute snooze, handler never runs — never silently
// reinterpreted). Aligning the deploy lets the held job
// proceed; additive input stays accepted; and the observed
// EffectID equals the site-bound deterministic ID (redrives
// reuse it by construction).
func TestVersionSkewHolds(t *testing.T) {
	w := newB1World(t)
	ctx := context.Background()
	if err := grantFx(t, w); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ('ten1','t.followup','fol:f9','fp9','u1',1)`); err != nil {
		t.Fatal(err)
	}
	mkJob := func(input string) *river.Job[execa.JobArgs] {
		return &river.Job[execa.JobArgs]{Args: execa.JobArgs{
			Tenant: "ten1", Operation: "t.followup", Key: "fol:f9",
			Fingerprint: "fp9", Input: []byte(input),
		}}
	}
	// Skew-world app: the v2 binary registers v2 (a real deploy
	// is self-consistent — registry and bind always agree; skew
	// is between the pinned intake and the bound worker, never
	// within one binary). F10 forbids divergent-literal binds,
	// so the v2 leg binds against its own v2 registry.
	app2 := sdk.New("b1v2")
	jobRef2 := sdk.Job[followupIn](app2, "t.followup",
		sdk.Spec[followupIn]{Permission: "t.followup", LogicalKey: func(in followupIn) string { return "fol:" + in.OrderID }, Version: 2},
		func(ctx sdk.Task, in followupIn) error { return nil })
	runs := 0
	rebind := func(app *sdk.App, ref sdk.AsyncOperationRef[followupIn], version int) {
		t.Helper()
		if err := BindJob(w.host, app, JobBinding[followupIn]{Ref: ref,
			Spec: sdk.Spec[followupIn]{Permission: "t.followup",
				LogicalKey: func(in followupIn) string { return "fol:" + in.OrderID },
				Uses:       []sdk.CapabilityRef{{ID: "test.mailer"}}, Version: version},
			Handler: func(ctx sdk.Task, in followupIn) error {
				runs++
				_, err := sdk.Effect(ctx, "send", sdk.CapabilityRef{ID: "test.mailer"}, in)
				return err
			}}); err != nil {
			t.Fatal(err)
		}
	}
	// Skew: worker bound at v2, work pinned at v1 → hold.
	rebind(app2, jobRef2, 2)
	err := w.worker.Work(ctx, mkJob(`{"order_id":"f9"}`))
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != VersionHoldSnooze {
		t.Fatalf("skew err = %v, want %v snooze", err, VersionHoldSnooze)
	}
	if runs != 0 || w.cap.calls != 0 {
		t.Fatalf("skewed work ran: runs=%d calls=%d", runs, w.cap.calls)
	}
	// Aligned: rebind v1 → executes and acks.
	rebind(w.app, w.jobRef, 1)
	if err := w.worker.Work(ctx, mkJob(`{"order_id":"f9"}`)); err != nil {
		t.Fatalf("aligned work: %v", err)
	}
	if runs != 1 {
		t.Fatalf("runs = %d, want 1", runs)
	}
	// Additive input accepted (unknown fields ignored).
	if err := w.worker.Work(ctx, mkJob(`{"order_id":"f9","future_field":"x"}`)); err != nil {
		t.Fatalf("additive input: %v", err)
	}
	// Both executions reached the provider with the SAME
	// site-bound EffectID (second is a redelivery: dedup by
	// journal means the cap may see it once or twice depending
	// on journal state — but every observation carries the
	// deterministic id).
	want := sdk.EffectID(ids.EffectID("ten1", "t.followup", "fol:f9", "send", nil))
	for i, got := range w.cap.observed() {
		if got != want {
			t.Fatalf("observation %d: id %q, want %q", i, got, want)
		}
	}
	if len(w.cap.observed()) == 0 {
		t.Fatal("provider never observed (handler did not reach Effect?)")
	}
}

func TestBindRefusals(t *testing.T) {
	w := newB1World(t)
	if err := BindJob(nil, w.app, JobBinding[followupIn]{}); err == nil {
		t.Error("nil host accepted")
	}
	ghost := w.jobRef // bound op name, wrong app registry
	other := sdk.New("other")
	if err := BindJob(w.host, other, JobBinding[followupIn]{Ref: ghost,
		Spec: sdk.Spec[followupIn]{Permission: "t.followup",
			LogicalKey: func(in followupIn) string { return in.OrderID }},
		Handler: func(ctx sdk.Task, in followupIn) error { return nil }}); err == nil {
		t.Error("cross-app bind accepted")
	}
	// F10: version mismatch between registry (v1) and bind
	// literal. (The Version>=1 floor mirrors BindFlow as
	// defense-in-depth; it is unreachable via sdk
	// registration, which panics on async Version 0.)
	if err := BindJob(w.host, w.app, JobBinding[followupIn]{Ref: w.jobRef,
		Spec: sdk.Spec[followupIn]{Permission: "t.followup",
			LogicalKey: func(in followupIn) string { return in.OrderID }, Version: 2},
		Handler: func(ctx sdk.Task, in followupIn) error { return nil }}); err == nil {
		t.Error("version mismatch accepted")
	}
	badDecls := []sdk.CapabilityDeclaration{
		{},
		{Name: "x", Kind: sdk.CapabilityMutatingEffect},
		{Name: "x", Kind: sdk.CapabilityMutatingEffect,
			Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID}},
		{Name: "x", Kind: sdk.CapabilityMutatingEffect,
			Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
				Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionFinite, Window: 1}}},
		{Name: "x", Kind: sdk.CapabilityReadOnly,
			Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID}},
	}
	for i, d := range badDecls {
		if err := ValidateDeclaration(d); err == nil {
			t.Errorf("decl %d accepted", i)
		}
	}
}

// TestSnoozeLeaseCoupling (M-07): the guard test the JobSnooze
// comment promises — held-work rechecks MUST exceed the fx K6
// lease by a wide margin (a pre-lapse wake just re-holds),
// and the version hold MUST exceed JobSnooze (deploy skew
// resolves on human timescales; durations distinguishable).
// Effective policy values, never duplicated literals.
func TestSnoozeLeaseCoupling(t *testing.T) {
	if JobSnooze < 5*fx.DefaultLeaseTTL {
		t.Fatalf("JobSnooze %v < 5× lease %v (rechecks would race the lease)",
			JobSnooze, fx.DefaultLeaseTTL)
	}
	if VersionHoldSnooze <= JobSnooze {
		t.Fatalf("VersionHoldSnooze %v <= JobSnooze %v (deploy skew must outlast held rechecks)",
			VersionHoldSnooze, JobSnooze)
	}
}
