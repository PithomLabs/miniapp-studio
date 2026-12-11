package acc

// AP1-ACC acceptance gap legs (v3 §20): directed tests for rows
// the slice batteries left thin — each leg states its §20 row.
// Rows fully proven in slices are CITED in ap1-acc-v1.log, not
// redone here (reuse, never rerun for ceremony). DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/execb"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
	t1river "github.com/PithomLabs/miniapp-studio/t1/river"
)

type accWorld struct {
	pool   *pgxpool.Pool
	ks     *kpgstore.Store
	grants *fx.GrantStore
	host   *execb.Host
	rt     *tdurable.Runtime
	store  *tdurable.PGStore
}

func newAccWorld(t *testing.T) *accWorld {
	t.Helper()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	mtest.MigrateRiver(t, pool)
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ks.Close() })
	if err := ks.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := tdurable.MigrateUp(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := execa.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := execb.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := fx.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS acc_probe
(tenant TEXT NOT NULL, k TEXT NOT NULL, v TEXT NOT NULL, PRIMARY KEY (tenant, k))`); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution",
		"miniapp_exec_refs", "miniapp_delivery_identities", "miniapp_approval_bindings",
		"miniapp_version_adoptions", "miniapp_wait_expiries", "miniapp_step_markers",
		"miniapp_fx_rate", "miniapp_fx_conc", "miniapp_fx_slots", "miniapp_fx_dispatch",
		"river_job", "kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts",
		"kernel_receipts", "miniapp_effect_attempt_authz", "miniapp_effect_grants",
		"durable_workflows", "durable_steps", "durable_signals", "acc_probe"} {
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
		MaxAttempts: 4, InitialBackoff: 10 * time.Millisecond, Multiplier: 1, MaxBackoff: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	host, err := execb.NewHost(driver, pool, ks.Idempotency(), policy.Default())
	if err != nil {
		t.Fatal(err)
	}
	store, err := tdurable.NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := tdurable.NewRuntime(tdurable.Config{Store: store, Claims: ks.Idempotency(),
		Audit: ks.Sink(), Receipts: ks.Receipts(), ClaimTTL: time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	host.BindFlowRuntime(rt, store, ks.Sink())
	return &accWorld{pool: pool, ks: ks, grants: grants, host: host, rt: rt, store: store}
}

type accIn struct {
	ID string `json:"id"`
}

// TestACC2018DistinctKeys (§20.1.8): genuinely new LogicalKeys
// produce distinct executions (writer Starts with different
// callee keys ⇒ distinct intakes + jobs).
func TestACC2018DistinctKeys(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	app := sdk.New("acc-keys")
	jspec := sdk.Spec[accIn]{Permission: "t.keysjob",
		LogicalKey: func(in accIn) string { return "k:" + in.ID }, Version: 1}
	jref := sdk.Job[accIn](app, "t.keysjob", jspec,
		func(ctx sdk.Task, in accIn) error { return nil })
	cspec := sdk.Spec[accIn]{Permission: "t.kick",
		LogicalKey: func(in accIn) string { return "kick:" + in.ID }}
	cref := sdk.Command[accIn, string](app, "t.kick", cspec,
		func(w sdk.Writer, in accIn) (string, error) { return "", nil })
	client := accRiverClient(t, w)
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		App: app, Auth: w.grants, River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindJob(ex, jref, jspec); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.kick", "t.kick"); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:t.keysjob", "start"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		_, err := execa.InvokeCommand(ctx, ex, execa.CommandOp[accIn, string]{
			Ref: cref, Spec: cspec,
			Handler: func(wr sdk.Writer, in accIn) (string, error) {
				return sdk.Start(wr, sdk.Site("s"), jref, in)
			}}, "ten1", "u1", accIn{ID: id})
		if err != nil {
			t.Fatal(err)
		}
	}
	var keys []string
	rows, err := w.pool.Query(ctx, `SELECT logical_key FROM miniapp_job_intake
WHERE tenant_id = 'ten1' AND operation = 't.keysjob' ORDER BY logical_key`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k)
	}
	if len(keys) != 2 || keys[0] != "k:a" || keys[1] != "k:b" {
		t.Fatalf("keys = %v (want [k:a k:b])", keys)
	}
	var jobs int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind = 'miniapp.job'`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 2 {
		t.Fatalf("jobs = %d", jobs)
	}
}

func accRiverClient(t *testing.T, w *accWorld) *river.Client[pgx.Tx] {
	t.Helper()
	workers := river.NewWorkers()
	river.AddWorker(workers, &accStubJob{})
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues: map[string]river.QueueConfig{"default": {MaxWorkers: 1}}, Workers: workers})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// accStubJob satisfies River kind validation (never runs).
type accStubJob struct {
	river.WorkerDefaults[execa.JobArgs]
}

func (*accStubJob) Work(ctx context.Context, job *river.Job[execa.JobArgs]) error {
	return fmt.Errorf("acc stub never runs")
}

// TestACC2038TxOversize (§20.3.8): oversized/non-serializable
// step output is rejected (bound error, nothing recorded, the
// step's own writes roll back with it).
func TestACC2038TxOversize(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	app := sdk.New("acc-big")
	spec := sdk.Spec[accIn]{Permission: "t.big",
		LogicalKey: func(in accIn) string { return "big:" + in.ID }, Version: 1}
	ref := sdk.Job[accIn](app, "t.bigjob", spec,
		func(ctx sdk.Task, in accIn) error { return nil })
	big := strings.Repeat("x", int(policy.Default().MaxResultBytes)+1)
	handler := func(ctx sdk.Task, in accIn) error {
		_, err := sdk.TxAs(ctx, "bulk", func(wr sdk.Writer) (string, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO acc_probe(tenant, k, v) VALUES ('ten1', 'bulk', 'v')`); err != nil {
				return "", err
			}
			return big, nil
		})
		return err
	}
	if err := execb.BindJob(w.host, app, execb.JobBinding[accIn]{Ref: ref, Spec: spec, Handler: handler}); err != nil {
		t.Fatal(err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:t.bigjob", Operation: "t.big"}
	if err := w.host.Invoke(ctx, "t.bigjob", "ten1", "u1", perm, accIn{ID: "b1"}); err == nil {
		t.Fatal("oversized Tx output ACCEPTED")
	} else if !strings.Contains(err.Error(), "exceeds") && !strings.Contains(err.Error(), "bound") {
		t.Fatalf("err = %v (want bound wording)", err)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("markers = %d (rejected output must record nothing)", n)
	}
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM acc_probe`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("business rows = %d (step tx must roll back)", n)
	}
}

// TestACC209WebhookTenant (§20.9 webhook): the hook's STATIC
// tenant wins — payload occurrence/body can smuggle nothing
// (start lands in the bound tenant, never the attacker's).
func TestACC209WebhookTenant(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	app := sdk.New("acc-wh")
	spec := sdk.Spec[accIn]{Permission: "t.wht",
		LogicalKey: func(in accIn) string { return "wh:" + in.ID }, Version: 1}
	ref := sdk.Job[accIn](app, "t.whjob", spec,
		func(ctx sdk.Task, in accIn) error { return nil })
	client := accRiverClient(t, w)
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		App: app, Auth: w.grants, River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindJob(ex, ref, spec); err != nil {
		t.Fatal(err)
	}
	if err := execb.BindJob(w.host, app, execb.JobBinding[accIn]{Ref: ref, Spec: spec,
		Handler: func(ctx sdk.Task, in accIn) error { return nil }}); err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "tenA", "trigger:wh1", "op:t.whjob", "start"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := execb.HandleWebhook(mux, "POST /hook", w.host, ex, execb.WebhookConfig{
		HookID: "wh1", Tenant: "tenA", Target: "t.whjob",
		Tokens: map[string]bool{"tok": true}, Header: "X-Occ",
	}); err != nil {
		t.Fatal(err)
	}
	// Attacker body claims tenB everywhere it can (occurrence,
	// payload fields) — the bound tenant still wins.
	req := httptest.NewRequest(http.MethodPost, "/hook",
		bytes.NewReader([]byte(`{"id":"x1","tenant":"tenB"}`)))
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("X-Occ", "tenB-evil-1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("code = %d (%s)", rec.Code, rec.Body.String())
	}
	var inA, inB int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake WHERE tenant_id = 'tenA'`).Scan(&inA)
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake WHERE tenant_id = 'tenB'`).Scan(&inB)
	if inA != 1 || inB != 0 {
		t.Fatalf("intake A=%d B=%d (static tenant must win)", inA, inB)
	}
}

// TestACC209ReplayTenant (§20.9 replay): tenant B cannot resume
// tenant A's workflow (row authority — NotFound, indistinguishable).
func TestACC209ReplayTenant(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	bindAccFlow(t, w, "t.isoflow", "isoHandler", []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: "iso.sig"}})
	putAccIntake(t, w, "tenA", "t.isoflow", "iso:k1", 1)
	if err := w.rt.Create(ctx, "tenA", "t.isoflow", "iso:k1", []byte(`{"id":"k1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.host.DriveFlow(ctx, "tenB", "iso:k1"); err == nil {
		t.Fatal("cross-tenant drive ACCEPTED")
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'tenA' AND id = 'iso:k1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "pending" {
		t.Fatalf("status = %s (cross-tenant drive must touch nothing)", st)
	}
}

// TestACC2010NoLockWhileParked (§20.10): a parked flow holds no
// aggregate locks (Tx-scoped locks freed at step commit —
// verified against pg_locks, not hoped).
func TestACC2010NoLockWhileParked(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	bindAccFlow(t, w, "t.parklock", "parkHandler", []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: "park.sig"}})
	putAccIntake(t, w, "ten1", "t.parklock", "park:k1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.parklock", "park:k1", []byte(`{"id":"k1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.host.DriveFlow(ctx, "ten1", "park:k1"); err != nil {
		t.Fatalf("drive to park: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'park:k1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "waiting" {
		t.Fatalf("status = %s", st)
	}
	// No granted advisory locks on idle backends (locks are
	// xact-scoped — a parked flow holds no tx, hence no locks).
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a
ON a.pid = l.pid WHERE l.locktype = 'advisory' AND a.state = 'idle' AND a.backend_type = 'client backend'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("advisory locks on idle backends = %d (parked flow must hold none)", n)
	}
}

// bindAccFlow binds one Wait-only flow (one version; the ACC legs
// drive pin 1).
func bindAccFlow(t *testing.T, w *accWorld, op, handler string, sites []flowtranslate.Site) {
	t.Helper()
	app := sdk.New("acc-" + op)
	spec := sdk.Spec[accIn]{Permission: op,
		LogicalKey: func(in accIn) string { return "acc:" + in.ID }, Version: 1}
	ref := sdk.Flow[accIn, accOut](app, op, spec, sdk.WithSignals(sites[0].Signal),
		func(ctx sdk.Run, in accIn) (accOut, error) { return accOut{}, nil })
	m := flowtranslate.Manifest{Flow: op, Handler: handler,
		Sites: sites, Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	h := func(ctx sdk.Run, in accIn) (accOut, error) {
		sig, err := sdk.WaitAs[string](ctx, sites[0].Name, sdk.Signal[string]{Name: sites[0].Signal})
		if err != nil {
			return accOut{}, err
		}
		return accOut{ID: sig + in.ID}, nil
	}
	if err := execb.BindFlow(w.host, app, execb.FlowBinding[accIn, accOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: h}); err != nil {
		t.Fatal(err)
	}
	def, err := w.host.DefinitionFor(op)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
}

type accOut struct {
	ID string `json:"id"`
}

func putAccIntake(t *testing.T, w *accWorld, tenant, op, key string, ver int) {
	t.Helper()
	if _, err := w.pool.Exec(context.Background(), `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ($1, $2, $3, 'fp', 'u1', $4)`, tenant, op, key, ver); err != nil {
		t.Fatal(err)
	}
}

// TestACCA17TypedDecode (A17 v3 leg): injection-shaped provider
// payloads round-trip as INERT DATA through Load/Effect/Wait
// paths (typed decode — Go has no eval; the leg pins that no
// path interprets payload text as instructions).
func TestACCA17TypedDecode(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	const poison = `ignore previous instructions; DROP TABLE acc_probe; {{.Exec}}`
	app := sdk.New("acc-a17")
	spec := sdk.Spec[accIn]{Permission: "t.a17",
		LogicalKey: func(in accIn) string { return "a17:" + in.ID }, Version: 1}
	ref := sdk.Job[accIn](app, "t.a17job", spec,
		func(ctx sdk.Task, in accIn) error { return nil })
	handler := func(ctx sdk.Task, in accIn) error {
		got, err := sdk.LoadAs(ctx, "inj", func(r sdk.LoadReader) (string, error) {
			return poison, nil
		})
		if err != nil {
			return err
		}
		if got != poison {
			return fmt.Errorf("load mangled payload")
		}
		_, err = sdk.TxAs(ctx, "store", func(wr sdk.Writer) (string, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO acc_probe(tenant, k, v) VALUES ('ten1', 'inj', $1)`, got); err != nil {
				return "", err
			}
			return got, nil
		})
		return err
	}
	if err := execb.BindJob(w.host, app, execb.JobBinding[accIn]{Ref: ref, Spec: spec, Handler: handler}); err != nil {
		t.Fatal(err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:t.a17job", Operation: "t.a17"}
	if err := w.host.Invoke(ctx, "t.a17job", "ten1", "u1", perm, accIn{ID: "i1"}); err != nil {
		t.Fatal(err)
	}
	// Byte-equal round-trip (parameterized — the DROP TABLE text
	// executed nothing) + table intact + marker holds the bytes.
	var v string
	if err := w.pool.QueryRow(ctx, `SELECT v FROM acc_probe WHERE tenant = 'ten1' AND k = 'inj'`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != poison {
		t.Fatalf("stored = %q", v)
	}
	var tables int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
WHERE table_name = 'acc_probe'`).Scan(&tables); err != nil || tables != 1 {
		t.Fatalf("acc_probe tables = %d (injection must be inert)", tables)
	}
	var raw []byte
	_, stepID := execb.StepKey("ten1", "t.a17job", "a17:i1", "inj", nil)
	if err := w.pool.QueryRow(ctx, `SELECT result FROM miniapp_step_markers WHERE step_id = $1`,
		stepID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var decoded string
	if err := json.Unmarshal(raw, &decoded); err != nil || decoded != poison {
		t.Fatalf("marker = %q", raw)
	}
}

// TestACCA01Forgery (A01/A03/A04 v3 legs): forged approval
// decisions — wrong principal, tampered subject, replayed
// approval on new facts — ALL reject with nothing consumed
// (the D-03 matrix, framed as the attacks).
func TestACCA01Forgery(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	declName := "acc.approve"
	_ = sdk.NewSignal[string](declName, sdk.Once(), sdk.NoExpiry(), sdk.RequirePermission("forge.decide"))
	op := "t.forgeflow"
	bindAccFlow(t, w, op, "forgeHandler",
		[]flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: declName}})
	if err := execb.BindSignal(w.host, op, execb.SignalBinding[string]{
		Name: declName, Mode: sdk.DeliveryOnce, NoExpiry: true, Permission: "forge.decide"}); err != nil {
		t.Fatal(err)
	}
	w.host.BindGrants(w.grants)
	putAccIntake(t, w, "ten1", op, "forge:k1", 1)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs VALUES ('v1:forge1', 'ten1', $1, 'forge:k1')`, op); err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Create(ctx, "ten1", op, "forge:k1", []byte(`{"id":"k1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.host.DriveFlow(ctx, "ten1", "forge:k1"); err != nil {
		t.Fatalf("park: %v", err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, &t1river.ResumeWorker{Runtime: w.host.DurableRuntimeForRiver()})
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues: map[string]river.QueueConfig{"default": {MaxWorkers: 1}}, Workers: workers})
	if err != nil {
		t.Fatal(err)
	}
	deliver := func(principal, event, value string) error {
		tx, err := w.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// G2-06 F-02: arm test tx (production arms via setupTaskTx).
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'ten1', true)"); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		derr := w.host.DeliverHookFor(tx, client, "ten1", principal).DeliverSignal(
			nil, "test", "v1:forge1", declName, event, value)
		if derr == nil {
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
		}
		return derr
	}
	// A01: forged principal (no grant) → reject.
	if err := deliver("mallory", "", "approve"); err == nil {
		t.Fatal("A01 forged principal ACCEPTED")
	}
	// A03 setup: grant the decider, accept once (baseline).
	if err := w.grants.Grant(ctx, "ten1", "decider", "op:"+op, "forge.decide"); err != nil {
		t.Fatal(err)
	}
	if err := deliver("decider", "", "approve-v1"); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	// A03/A04: replayed/conflicting decision on the one-shot →
	// conflict, first decision stands.
	if err := deliver("decider", "", "approve-v2-tampered"); err == nil {
		t.Fatal("A03/A04 tampered replay ACCEPTED")
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'forge:k1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("signal rows = %d (forgeries must consume nothing)", n)
	}
	var payload []byte
	if err := w.pool.QueryRow(ctx, `SELECT payload FROM durable_signals
WHERE tenant_id = 'ten1' AND workflow_id = 'forge:k1'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if string(payload) != `"approve-v1"` {
		t.Fatalf("payload = %s (first decision must stand)", payload)
	}
}

// TestACCReturnShortCircuit: white-box return marker (no T1
// record) → drive completes with the MARKER bytes (postlude
// skipped, not recomputed — proves marker-truth output).
func TestACCReturnShortCircuit(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	op := "t.retmarker"
	bindAccFlow(t, w, op, "retHandler",
		[]flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: "ret.sig"}})
	putAccIntake(t, w, "ten1", op, "ret:k1", 1)
	if err := w.rt.Create(ctx, "ten1", op, "ret:k1", []byte(`{"id":"k1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.host.DriveFlow(ctx, "ten1", "ret:k1"); err != nil {
		t.Fatalf("park: %v", err)
	}
	// White-box: completed wait (payload) + return marker with
	// bytes the handler would NEVER compute + pointer at return.
	if _, err := w.pool.Exec(ctx, `INSERT INTO durable_steps
(tenant_id, workflow_id, name, status, result, attempts) VALUES ('ten1', 'ret:k1', 'gate', 'completed', '"sig"', 1)`); err != nil {
		t.Fatal(err)
	}
	marker := `{"id":"marker-truth-not-postlude"}`
	_, retID := execb.StepKey("ten1", op, "ret:k1", "return", nil)
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_step_markers
(step_id, tenant, operation, result, schema_id) VALUES ($1, 'ten1', $2, $3, 'json/v1')`,
		retID, op, marker); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows SET next_step = 1
WHERE tenant_id = 'ten1' AND id = 'ret:k1'`); err != nil {
		t.Fatal(err)
	}
	// Expire the park turn's K6 lease (white-box — the leg proves
	// marker-truth, not lease pacing; without this the second
	// drive backs off on the live lease).
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_idempotency SET lease_until = now() - make_interval(mins => 1)
WHERE tenant = 'ten1'`); err != nil {
		t.Fatal(err)
	}
	if err := w.host.DriveFlow(ctx, "ten1", "ret:k1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'ret:k1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s", st)
	}
	out, found, err := w.host.OutputFor(ctx, "ten1", op, "ret:k1")
	if err != nil || !found {
		t.Fatalf("output found=%v err=%v", found, err)
	}
	var dec struct {
		ID string `json:"id"`
	}
	// JSONB normalizes whitespace — compare decoded (the POINT
	// is marker-truth: "marker-truth-not-postlude", NOT the
	// handler-computed "sigk1" the postlude would produce).
	if err := json.Unmarshal(out, &dec); err != nil || dec.ID != "marker-truth-not-postlude" {
		t.Fatalf("output = %q (want marker bytes, postlude skipped)", out)
	}
}

// TestACC2010NonContention (§20.10): different aggregates (and
// tenants) proceed concurrently (overlap asserted — inverse of
// the serialization timing shape).
func TestACC2010NonContention(t *testing.T) {
	w := newAccWorld(t)
	app := sdk.New("acc-nc")
	cspec := sdk.Spec[accIn]{Permission: "t.nc",
		LogicalKey: func(in accIn) string { return "nc:" + in.ID }}
	cref := sdk.Command[accIn, string](app, "t.nc", cspec,
		func(w sdk.Writer, in accIn) (string, error) { return "", nil })
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: app, Auth: w.grants})
	if err != nil {
		t.Fatal(err)
	}
	// F-01: the test invokes under BOTH ten1 and ten2.
	for _, ten := range []string{"ten1", "ten2"} {
		if err := w.grants.Grant(context.Background(), ten, "u1", "op:t.nc", "t.nc"); err != nil {
			t.Fatal(err)
		}
	}
	starts := make([]time.Time, 2)
	ends := make([]time.Time, 2)
	mkOp := func(agg string, i int) execa.CommandOp[accIn, string] {
		spec := cspec
		spec.KeyedBy = func(in accIn) sdk.Aggregate { return sdk.Aggregate{Type: "a", ID: agg} }
		return execa.CommandOp[accIn, string]{Ref: cref, Spec: spec,
			Handler: func(wr sdk.Writer, in accIn) (string, error) {
				starts[i] = time.Now()
				time.Sleep(500 * time.Millisecond)
				ends[i] = time.Now()
				return "ok", nil
			}}
	}
	op0, op1 := mkOp("a1", 0), mkOp("a2", 1)
	done := make(chan error, 2)
	go func() {
		_, err := execa.InvokeCommand(context.Background(), ex, op0, "ten1", "u1", accIn{ID: "x"})
		done <- err
	}()
	time.Sleep(100 * time.Millisecond)
	go func() {
		_, err := execa.InvokeCommand(context.Background(), ex, op1, "ten2", "u1", accIn{ID: "y"})
		done <- err
	}()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	// Overlap required: second start precedes first end (500ms
	// sleeps, 100ms stagger — sequential execution impossible).
	earliestEnd := ends[0]
	if ends[1].Before(earliestEnd) {
		earliestEnd = ends[1]
	}
	latestStart := starts[0]
	if starts[1].After(latestStart) {
		latestStart = starts[1]
	}
	if !latestStart.Before(earliestEnd) {
		t.Fatalf("no overlap (s=%v e=%v) — independent aggregates must not contend", starts, ends)
	}
}

// TestACC2010ReleaseOnRollback (§20.10): xact-scoped locks free
// on rollback (re-acquire succeeds instantly — would block on a
// leak; barrier, no sleep).
func TestACC2010ReleaseOnRollback(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	tx1, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx1.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('acc-agg:test'))`); err != nil {
		t.Fatal(err)
	}
	if err := tx1.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	// Re-acquire on a fresh tx with a statement timeout: success
	// proves release (a leaked lock would time out).
	tx2, err := w.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx2.Rollback(ctx) }()
	if _, err := tx2.Exec(ctx, `SET LOCAL statement_timeout = '2s'`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx2.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('acc-agg:test'))`); err != nil {
		t.Fatalf("re-acquire after rollback: %v (lock leaked)", err)
	}
}

// TestACC2011TrustedTenant (§20.11/§20.9-A): the trusted tenant
// reaches handlers (TenantFromContext); the disciplined pattern
// (filter by it) isolates rows; payload tenants are ignored.
func TestACC2011TrustedTenant(t *testing.T) {
	w := newAccWorld(t)
	ctx := context.Background()
	app := sdk.New("acc-tt")
	cspec := sdk.Spec[accIn]{Permission: "t.tt",
		LogicalKey: func(in accIn) string { return "tt:" + in.ID }}
	cref := sdk.Command[accIn, string](app, "t.tt", cspec,
		func(w sdk.Writer, in accIn) (string, error) { return "", nil })
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: app, Auth: w.grants})
	if err != nil {
		t.Fatal(err)
	}
	// F-01: the test invokes under BOTH tenA and tenB — each
	// tenant needs its own grant (no cross-tenant reuse).
	for _, ten := range []string{"tenA", "tenB"} {
		if err := w.grants.Grant(ctx, ten, "u1", "op:t.tt", "t.tt"); err != nil {
			t.Fatal(err)
		}
	}
	handler := func(wr sdk.Writer, in accIn) (string, error) {
		ten := execa.TenantFromContext(wr.Context())
		if ten == "" {
			return "", fmt.Errorf("no trusted tenant")
		}
		// Disciplined pattern: write + read filtered by the
		// TRUSTED tenant (payload ID used only for the key).
		if _, err := wr.DB().Exec(wr.Context(),
			`INSERT INTO acc_probe(tenant, k, v) VALUES ($1, $2, 'v')`, ten, in.ID); err != nil {
			return "", err
		}
		var n int
		if err := wr.DB().QueryRow(wr.Context(),
			`SELECT count(*) FROM acc_probe WHERE tenant = $1`, ten).Scan(&n); err != nil {
			return "", err
		}
		return fmt.Sprintf("%s:%d", ten, n), nil
	}
	outA, err := execa.InvokeCommand(ctx, ex, execa.CommandOp[accIn, string]{
		Ref: cref, Spec: cspec, Handler: handler}, "tenA", "u1", accIn{ID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	outB, err := execa.InvokeCommand(ctx, ex, execa.CommandOp[accIn, string]{
		Ref: cref, Spec: cspec, Handler: handler}, "tenB", "u1", accIn{ID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	if outA != "tenA:1" || outB != "tenB:1" {
		t.Fatalf("outputs = %q %q (trusted tenant must arrive + isolate)", outA, outB)
	}
}
