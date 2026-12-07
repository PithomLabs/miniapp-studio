package execb

// AP1-B trigger conformance: schedule fires (real River periodic),
// webhook ingress (auth, occurrence, convergence/conflict), trigger
// revocation, binding refusals. DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type trigIn struct {
	Window string `json:"window"`
}

// everySecond is a 1s test schedule (production uses real crons).
type everySecond struct{}

func (everySecond) Next(current time.Time) time.Time { return current.Add(time.Second) }

// everyHalfSecond is a sub-second test schedule (OQ-4 defect
// probe: same-wall-second fires must still be distinct fires).
type everyHalfSecond struct{}

func (everyHalfSecond) Next(current time.Time) time.Time { return current.Add(500 * time.Millisecond) }

func trigWorld(t *testing.T) (*b1World, *TriggerWorker) {
	t.Helper()
	w := newB1World(t)
	app := w.app
	// Re-snapshot the execa executor AFTER registering t.tick: the
	// executor seals the app registry at construction (deliberate),
	// so triggers need their own executor over the extended app.
	ref := sdk.Job[trigIn](app, "t.tick",
		sdk.Spec[trigIn]{Permission: "t.tick",
			LogicalKey: func(in trigIn) string { return "tick:" + in.Window }, Version: 1},
		func(ctx sdk.Task, in trigIn) error { return nil })
	// Bind into BOTH executors (execa callee for Start, execb op for decode).
	// The executor's Auth is the DYNAMIC grant store (production shape:
	// static policies cannot express runtime revocation).
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	texec, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: app,
		Auth: grants, River: mustClient(t, w)})
	if err != nil {
		t.Fatal(err)
	}
	w.exec = texec
	if err := execa.BindJob(w.exec, ref, sdk.Spec[trigIn]{Permission: "t.tick",
		LogicalKey: func(in trigIn) string { return "tick:" + in.Window }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if err := BindJob(w.host, app, JobBinding[trigIn]{Ref: ref,
		Spec: sdk.Spec[trigIn]{Permission: "t.tick",
			LogicalKey: func(in trigIn) string { return "tick:" + in.Window }, Version: 1},
		Handler: func(ctx sdk.Task, in trigIn) error { return nil }}); err != nil {
		t.Fatal(err)
	}
	tw, err := NewTriggerWorker(w.host, w.exec)
	if err != nil {
		t.Fatal(err)
	}
	return w, tw
}

func mustClient(t *testing.T, w *b1World) *river.Client[pgx.Tx] {
	t.Helper()
	// River validates inserts against the client's worker bundle:
	// miniapp.job must be registered even on insert-only clients.
	workers := river.NewWorkers()
	river.AddWorker(workers, w.worker)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 1}},
		Workers: workers,
	})
	if err != nil {
		t.Fatalf("river client: %v", err)
	}
	return client
}

func grantStoreOf(t *testing.T, w *b1World) (*fx.GrantStore, error) {
	t.Helper()
	return fx.NewGrantStore(w.pool)
}

func TestScheduleFireEndToEnd(t *testing.T) {
	w, tw := trigWorld(t)
	ctx := context.Background()
	if err := BindSchedule(w.host, mustClient(t, w), "sched-1", "ten1", "t.tick", everySecond{},
		func(occ string) (any, error) {
			return trigIn{Window: occ}, nil
		}); err != nil {
		t.Fatal(err)
	}
	_ = tw
	// Fire twice directly (deterministic; the River periodic loop
	// itself is River's tested machinery — our proof is binding→
	// StartDetached convergence, exercised through Work).
	mkFire := func(occ string) *river.Job[TriggerFireArgs] {
		return &river.Job[TriggerFireArgs]{Args: TriggerFireArgs{
			TriggerID: "sched-1", Source: "schedule", Tenant: "ten1",
			Target: "t.tick", Occurrence: occ,
		}}
	}
	// Grant the trigger principal first (uniform K3 authority).
	grants, err := grantStoreOf(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:sched-1", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	if err := tw.Work(ctx, mkFire("1000")); err != nil {
		t.Fatalf("fire1: %v", err)
	}
	if err := tw.Work(ctx, mkFire("1001")); err != nil {
		t.Fatalf("fire2: %v", err)
	}
	var jobs int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 2 {
		t.Fatalf("jobs = %d, want 2 (distinct occurrences)", jobs)
	}
	// Same occurrence twice → converges (one logical execution).
	if err := tw.Work(ctx, mkFire("1000")); err != nil {
		t.Fatalf("replay fire: %v", err)
	}
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 2 {
		t.Fatalf("jobs after replay = %d, want 2", jobs)
	}
	// Same occurrence, divergent payload (inputFn changed under a
	// claimed occurrence) → conflict, terminal (JobCancel), and no
	// silent second execution.
	w.host.triggerInputs["sched-1"] = func(occ string) (any, error) {
		return trigIn{Window: "MUTATED"}, nil
	}
	if err := tw.Work(ctx, mkFire("1000")); err == nil ||
		!strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("divergent replay err = %v", err)
	}
	// Wrong-type inputFn output → terminal (never a poison redrive).
	w.host.triggerInputs["sched-1"] = func(occ string) (any, error) {
		return "not-a-trigIn", nil
	}
	if err := tw.Work(ctx, mkFire("1003")); err == nil ||
		!strings.Contains(err.Error(), "input type mismatch") {
		t.Fatalf("wrong-type err = %v", err)
	}
	// Revoke → next fire denied (nothing enqueued).
	if err := grants.Revoke(ctx, "ten1", "trigger:sched-1", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	if err := tw.Work(ctx, mkFire("1002")); err == nil {
		t.Fatal("revoked trigger fired")
	}
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 2 {
		t.Fatalf("jobs after revoked fire = %d", jobs)
	}
	// Unknown trigger → terminal cancel.
	if err := tw.Work(ctx, &river.Job[TriggerFireArgs]{Args: TriggerFireArgs{
		TriggerID: "ghost", Source: "schedule", Tenant: "ten1", Target: "t.tick", Occurrence: "1",
	}}); err == nil || !strings.Contains(err.Error(), "unknown trigger") {
		t.Fatalf("ghost err = %v", err)
	}
}

func TestSchedulePeriodicLoop(t *testing.T) {
	w, tw := trigWorld(t)
	ctx := context.Background()
	workers := river.NewWorkers()
	river.AddWorker(workers, tw)
	// The job worker too: fires enqueue miniapp.job rows, and a
	// client polling its queue without the kind logs "unhandled
	// job kind" noise. The no-op handler acks them.
	river.AddWorker(workers, w.worker)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 2}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	grants, err := grantStoreOf(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:sched-1", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	if err := BindSchedule(w.host, client, "sched-1", "ten1", "t.tick", everySecond{},
		func(occ string) (any, error) {
			return trigIn{Window: occ}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Stop(context.Background()) })
	// Bounded wait on real state: at least one fire's intake row.
	deadline := time.Now().Add(30 * time.Second)
	for {
		var n int
		_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake WHERE operation='t.tick'`).Scan(&n)
		if n >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("periodic never fired")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestScheduleSubSecondDistinct(t *testing.T) {
	// OQ-4 defect: occurrence minted at wall-second resolution
	// converges same-second fires (lost fire). Every fire must
	// produce its own execution: fire-job count == intake count.
	w, tw := trigWorld(t)
	ctx := context.Background()
	workers := river.NewWorkers()
	river.AddWorker(workers, tw)
	river.AddWorker(workers, w.worker)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 2}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	grants, err := grantStoreOf(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:sched-sub", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	if err := BindSchedule(w.host, client, "sched-sub", "ten1", "t.tick", everyHalfSecond{},
		func(occ string) (any, error) {
			return trigIn{Window: occ}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Stop(context.Background()) })
	// State-observed: wait for >=4 fires, then require intake
	// convergence (fires complete in ms; seconds-mint NEVER
	// converges — intake permanently trails).
	deadline := time.Now().Add(30 * time.Second)
	for {
		var fires, intake int
		_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.trigger.fire'`).Scan(&fires)
		_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake WHERE operation='t.tick'`).Scan(&intake)
		if fires >= 4 && intake == fires {
			t.Logf("sub-second fires converged: %d fires == %d intake", fires, intake)
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("fires=%d intake=%d (same-second fires converged — lost fire)", fires, intake)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestScheduleArgsForgery(t *testing.T) {
	// OQ-4: a fire job whose tenant/target disagree with the
	// static binding is a forgery (or bug) — terminal cancel,
	// nothing started.
	w, tw := trigWorld(t)
	ctx := context.Background()
	if err := BindSchedule(w.host, mustClient(t, w), "sched-1", "ten1", "t.tick", everySecond{},
		func(occ string) (any, error) {
			return trigIn{Window: occ}, nil
		}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		tenant string
		target string
	}{
		{"wrong tenant", "ten2", "t.tick"},
		{"wrong target", "ten1", "t.other"},
	} {
		err := tw.Work(ctx, &river.Job[TriggerFireArgs]{Args: TriggerFireArgs{
			TriggerID: "sched-1", Source: "schedule", Tenant: tc.tenant,
			Target: tc.target, Occurrence: "1",
		}})
		if err == nil || !strings.Contains(err.Error(), "args mismatch") {
			t.Fatalf("%s: err = %v (want terminal args mismatch)", tc.name, err)
		}
	}
	var jobs int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 0 {
		t.Fatalf("forged fires started %d jobs", jobs)
	}
}

func TestWebhookIngress(t *testing.T) {
	w, _ := trigWorld(t)
	ctx := context.Background()
	grants, err := grantStoreOf(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:hook-1", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := HandleWebhook(mux, "/hook", w.host, w.exec, WebhookConfig{
		HookID: "hook-1", Tenant: "ten1", Target: "t.tick",
		Tokens: map[string]bool{"tok-live": true}, Header: "X-Delivery-ID",
	}); err != nil {
		t.Fatal(err)
	}
	post := func(token, delivery, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if delivery != "" {
			req.Header.Set("X-Delivery-ID", delivery)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	mkBody := func(win string) string { return `{"window":"` + win + `"}` }
	// Valid → 202 with ref.
	rec := post("tok-live", "d1", mkBody("w1"))
	if rec.Code != 202 || !strings.Contains(rec.Body.String(), "v1:") {
		t.Fatalf("valid: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var first map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &first)
	// Replay same delivery → 202 SAME ref (converge, not dup).
	rec = post("tok-live", "d1", mkBody("w1"))
	if rec.Code != 202 {
		t.Fatalf("replay: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var second map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &second)
	if first["ref"] != second["ref"] {
		t.Fatalf("refs diverged: %v vs %v", first, second)
	}
	var jobs int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("jobs = %d, want 1", jobs)
	}
	// Same delivery, conflicting body → 409.
	if rec := post("tok-live", "d1", mkBody("OTHER")); rec.Code != 409 {
		t.Fatalf("conflict: code=%d", rec.Code)
	}
	// Bad token → 401; missing delivery → 400.
	if rec := post("tok-bad", "d2", mkBody("w2")); rec.Code != 401 {
		t.Fatalf("bad token: code=%d", rec.Code)
	}
	if rec := post("tok-live", "", mkBody("w2")); rec.Code != 400 {
		t.Fatalf("missing delivery: code=%d", rec.Code)
	}
	// Revoked trigger → 403, nothing enqueued.
	if err := grants.Revoke(ctx, "ten1", "trigger:hook-1", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	if rec := post("tok-live", "d3", mkBody("w3")); rec.Code != 403 {
		t.Fatalf("revoked: code=%d", rec.Code)
	}
}

func TestWebhookBodyPath(t *testing.T) {
	w, _ := trigWorld(t)
	grants, err := grantStoreOf(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(context.Background(), "ten1", "trigger:hook-2", "op:t.tick", "start"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := HandleWebhook(mux, "/hook", w.host, w.exec, WebhookConfig{
		HookID: "hook-2", Tenant: "ten1", Target: "t.tick",
		Tokens: map[string]bool{"tok": true}, BodyPath: "delivery.id",
	}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/hook",
		strings.NewReader(`{"delivery":{"id":"evt-9"},"window":"w9"}`))
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 202 {
		t.Fatalf("body-path: code=%d body=%s", rec.Code, rec.Body.String())
	}
	// Missing path → 400.
	req = httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(`{"window":"w9"}`))
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("missing path: code=%d", rec.Code)
	}
}

func TestTriggerBindRefusals(t *testing.T) {
	w, _ := trigWorld(t)
	if err := BindSchedule(nil, nil, "", "", "", nil, nil); err == nil {
		t.Error("nil schedule bind accepted")
	}
	if err := HandleWebhook(nil, "/h", w.host, w.exec, WebhookConfig{}); err == nil {
		t.Error("nil mux accepted")
	}
	if err := HandleWebhook(http.NewServeMux(), "/h", w.host, w.exec, WebhookConfig{
		HookID: "h", Tenant: "t", Target: "t.tick",
		Tokens:   map[string]bool{"x": true},
		Header:   "H",
		BodyPath: "a.b",
	}); err == nil {
		t.Error("header+body-path accepted (exactly one required)")
	}
	if err := HandleWebhook(http.NewServeMux(), "/h", w.host, w.exec, WebhookConfig{
		HookID: "h", Tenant: "t", Target: "t.ghost-noop",
		Tokens: map[string]bool{"x": true}, Header: "H",
	}); err == nil {
		t.Error("unbound target accepted")
	}
}
