package operator

// AP1-OP battery: seven actions over the same authorities +
// audit, §20.9 tenant-isolation legs, evidence-gate negatives,
// topology pins. DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/execb"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/secretspan"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

type opWorld struct {
	pool *pgxpool.Pool
	op   *Operator
	ks   *kpgstore.Store
	t1   *tdurable.PGStore
}

func opGrants() authz.Policy {
	return authz.NewStaticPolicy([]authz.Grant{
		{Subject: "op-alice", Object: "operator", Operation: "explain"},
		{Subject: "op-alice", Object: "operator", Operation: "evidence"},
		{Subject: "op-alice", Object: "operator", Operation: "verifyreceipts"},
		{Subject: "op-alice", Object: "operator", Operation: "listheld"},
		{Subject: "op-alice", Object: "operator", Operation: "resolve"},
		{Subject: "op-alice", Object: "operator", Operation: "redrive"},
		{Subject: "op-alice", Object: "operator", Operation: "cancel"},
		{Subject: "op-alice", Object: "operator", Operation: "contractcheck"},
		{Subject: "op-alice", Object: "operator", Operation: "contractdiff"},
	})
}

func newOpWorld(t *testing.T) *opWorld {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return newOpWorldWithRoot(t, root)
}

func newOpWorldWithRoot(t *testing.T, frameworkRoot string) *opWorld {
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
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution",
		"miniapp_exec_refs", "miniapp_delivery_identities", "miniapp_approval_bindings",
		"miniapp_version_adoptions", "miniapp_wait_expiries", "miniapp_step_markers",
		"river_job", "kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts",
		"kernel_receipts", "miniapp_effect_grants", "durable_workflows", "durable_steps", "durable_signals"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	op, err := New(ctx, Config{Pool: pool, Auth: opGrants(), DevStudioRoot: frameworkRoot})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(op.Close)
	return &opWorld{pool: pool, op: op, ks: ks, t1: mustT1(t, pool)}
}

func mustT1(t *testing.T, pool *pgxpool.Pool) *tdurable.PGStore {
	t.Helper()
	s, err := tdurable.NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// seedExec stages one async execution (intake + exec-ref +
// optional durable row + optional river job row).
func seedExec(t *testing.T, w *opWorld, tenant, op, key, ref string, withFlow bool, flowStatus string) {
	t.Helper()
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version, callee_def_fp)
VALUES ($1, $2, $3, 'fp', 'u1', 1, 'def')`, tenant, op, key); err != nil {
		t.Fatal(err)
	}
	if ref != "" {
		if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_exec_refs
(exec_ref, tenant_id, operation, logical_key) VALUES ($1, $2, $3, $4)`,
			ref, tenant, op, key); err != nil {
			t.Fatal(err)
		}
	}
	if withFlow {
		if err := w.t1.CreateWorkflow(ctx, tdurable.Workflow{ID: key, Tenant: tenant,
			Kind: op, Version: "facade/1", Status: tdurable.Status(flowStatus),
			Input: []byte(`{"id":"x"}`)}); err != nil {
			t.Fatal(err)
		}
	}
}

func seedJob(t *testing.T, w *opWorld, kind, tenant, op, key, state string) int64 {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"tenant": tenant, "operation": op, "key": key,
		"fingerprint": "fp"})
	finalized := "NULL"
	if state == "completed" || state == "cancelled" || state == "discarded" {
		finalized = "now()"
	}
	var id int64
	q := `INSERT INTO river_job
(kind, queue, state, args, max_attempts, finalized_at) VALUES ($1, 'default', $2, $3, 25, ` + finalized + `)
RETURNING id`
	if err := w.pool.QueryRow(context.Background(), q, kind, state, args).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// TestOperatorTopologyPins: local mirrors equal the facade
// topology consts (drift fails loudly, not silently).
func TestOperatorTopologyPins(t *testing.T) {
	if resumeQueue != execb.QueueResumes {
		t.Fatalf("resumeQueue %q != facade %q", resumeQueue, execb.QueueResumes)
	}
	if execa.QueueFlows != "flows" {
		t.Fatalf("flows queue = %q", execa.QueueFlows)
	}
	got := liveStates()
	want := []string{"available", "pending", "running", "scheduled", "retryable"}
	if len(got) != len(want) {
		t.Fatalf("live states = %v", got)
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Fatalf("live states = %v", got)
		}
	}
}

// TestOperatorExplain: full picture, shapes only (business bytes
// never emitted — canary token planted in a step result + job
// args must not appear), cross-tenant refs denied.
func TestOperatorExplain(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	seedExec(t, w, "tenA", "o.flow", "k1", "v1:refA1", true, "waiting")
	if _, err := w.pool.Exec(ctx, `INSERT INTO durable_steps
(tenant_id, workflow_id, name, status, result, attempts) VALUES
('tenA', 'k1', 'gate', 'completed', '"tok-canary-SECRET"', 1)`); err != nil {
		t.Fatal(err)
	}
	seedJob(t, w, "miniapp.flow", "tenA", "o.flow", "k1", "completed")
	ex, err := w.op.Explain(ctx, "tenA", "op-alice", "v1:refA1")
	if err != nil {
		t.Fatal(err)
	}
	if ex.Operation != "o.flow" || ex.Key != "k1" || ex.Class != "D" {
		t.Fatalf("identity = %+v", ex)
	}
	if ex.WorkflowStatus != "waiting" || len(ex.Steps) != 1 || ex.Steps[0].Bytes == 0 {
		t.Fatalf("progress = %+v", ex)
	}
	raw, _ := json.Marshal(ex)
	if strings.Contains(string(raw), "canary") || strings.Contains(string(raw), "SECRET") {
		t.Fatalf("business bytes leaked: %s", raw)
	}
	// Literal op/key form works too.
	if _, err := w.op.Explain(ctx, "tenA", "op-alice", "o.flow/k1"); err != nil {
		t.Fatalf("op/key form: %v", err)
	}
	// Cross-tenant ref denied (indistinguishable from unknown).
	seedExec(t, w, "tenB", "o.flow", "k9", "v1:refB9", true, "waiting")
	if _, err := w.op.Explain(ctx, "tenA", "op-alice", "v1:refB9"); err == nil {
		t.Fatal("cross-tenant explain ACCEPTED")
	}
	// Role denied.
	if _, err := w.op.Explain(ctx, "tenA", "nobody", "v1:refA1"); err == nil {
		t.Fatal("unroled explain ACCEPTED")
	}
}

// TestOperatorListHeld: four sources, tenant-scoped, mutation-free.
func TestOperatorListHeld(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	seedExec(t, w, "tenA", "o.f", "held1", "v1:h1", true, "held")
	seedExec(t, w, "tenA", "o.f", "stuck1", "", true, "running")
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows SET updated_at = now() - make_interval(mins => 30)
WHERE tenant_id = 'tenA' AND id = 'stuck1'`); err != nil {
		t.Fatal(err)
	}
	seedExec(t, w, "tenA", "o.f", "uncreated1", "", false, "")
	seedExec(t, w, "tenA", "o.f", "exp1", "", true, "waiting")
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_wait_expiries
(tenant_id, operation, flow_key, signal, due) VALUES ('tenA', 'o.f', 'exp1', 's', now() - make_interval(mins => 1))`); err != nil {
		t.Fatal(err)
	}
	stageUnknown(t, w, "tenA", "ns1", "amb1")
	stageUnknown(t, w, "tenB", "ns1", "ambB")
	seedExec(t, w, "tenB", "o.f", "heldB", "", true, "held")
	counts := func() map[string]int {
		m := map[string]int{}
		for _, tbl := range []string{"durable_workflows", "miniapp_job_intake", "river_job"} {
			var n int
			_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM `+tbl).Scan(&n)
			m[tbl] = n
		}
		return m
	}
	before := counts()
	items, err := w.op.ListHeld(ctx, "tenA", "op-alice", ListHeldOptions{})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, it := range items {
		kinds[it.Kind] = true
		if strings.Contains(it.Key, "heldB") || strings.Contains(it.Key, "ambB") {
			t.Fatalf("cross-tenant item listed: %+v", it)
		}
	}
	for _, k := range []string{"held", "stuck", "uncreated", "expired", "unknown-effect"} {
		if !kinds[k] {
			t.Fatalf("kinds = %v (missing %s)", kinds, k)
		}
	}
	after := counts()
	for tbl, n := range before {
		if after[tbl] != n {
			t.Fatalf("table %s changed %d → %d (ListHeld must not mutate)", tbl, n, after[tbl])
		}
	}
}

// stageUnknown drives one effect to UNKNOWN via the public journal
// API (open → begin → decide-UNKNOWN — the honest pre-state for
// Resolve; DoEffect surfaces ambiguity as an error, so the
// stepwise form stages it instead).
func stageUnknown(t *testing.T, w *opWorld, tenant, ns, key string) journal.Key {
	t.Helper()
	ctx := context.Background()
	k := journal.Key{Tenant: tenant, Namespace: ns, Key: key}
	js := w.ks.Journal()
	if _, err := js.Open(ctx, k); err != nil {
		t.Fatalf("open: %v", err)
	}
	a, err := js.BeginAttempt(ctx, k)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := js.Decide(ctx, k, a.Number, journal.StateUnknown, "ambiguous: provider timeout"); err != nil {
		t.Fatalf("decide unknown: %v", err)
	}
	return k
}

// TestOperatorResolve: evidence-gated resolution + every negative.
func TestOperatorResolve(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	k := stageUnknown(t, w, "tenA", "ns1", "eff1")
	if err := w.op.Resolve(ctx, "tenA", "op-alice", k, ResolveConfirmed, "provider receipt R-123"); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	eff, err := w.ks.Journal().Lookup(ctx, k)
	if err != nil {
		t.Fatal(err)
	}
	if eff.State != journal.StateConfirmed || eff.ResolvedEvidence != "provider receipt R-123" {
		t.Fatalf("effect = %+v", eff)
	}
	// Negatives.
	k2 := stageUnknown(t, w, "tenA", "ns1", "eff2")
	if err := w.op.Resolve(ctx, "tenA", "op-alice", k2, ResolveConfirmed, ""); err == nil {
		t.Fatal("empty-evidence resolve ACCEPTED")
	}
	if err := w.op.Resolve(ctx, "tenA", "op-alice", k2, "MAYBE", "ev"); err == nil {
		t.Fatal("bad-outcome resolve ACCEPTED")
	}
	if err := w.op.Resolve(ctx, "tenA", "op-alice", k, ResolveFailed, "ev"); err == nil {
		t.Fatal("resolve of CONFIRMED accepted (must name current state)")
	} else if !strings.Contains(err.Error(), "CONFIRMED") {
		t.Fatalf("err = %v (want state named)", err)
	}
	if err := w.op.Resolve(ctx, "tenB", "op-alice", k2, ResolveConfirmed, "ev"); err == nil {
		t.Fatal("cross-tenant resolve ACCEPTED")
	}
	if err := w.op.Resolve(ctx, "tenA", "nobody", k2, ResolveConfirmed, "ev"); err == nil {
		t.Fatal("unroled resolve ACCEPTED")
	}
	ghost := journal.Key{Tenant: "tenA", Namespace: "ns1", Key: "ghost"}
	if err := w.op.Resolve(ctx, "tenA", "op-alice", ghost, ResolveConfirmed, "ev"); err == nil {
		t.Fatal("unknown-effect resolve ACCEPTED")
	}
}

// TestOperatorRedrive: D unhold+wake, B/C same-row retry, terminal
// + missing + cross-tenant refusals, identity reuse.
func TestOperatorRedrive(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	// D held → unhold + stamped resume on resumes queue.
	seedExec(t, w, "tenA", "o.f", "rh1", "v1:rh1", true, "held")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "v1:rh1"); err != nil {
		t.Fatalf("redrive held: %v", err)
	}
	wf, err := w.t1.GetWorkflow(ctx, "tenA", "rh1")
	if err != nil {
		t.Fatal(err)
	}
	if wf.Status != tdurable.StatusPending {
		t.Fatalf("status = %s, want pending (unheld)", wf.Status)
	}
	var queue, tenant string
	if err := w.pool.QueryRow(ctx, `SELECT queue, args->>'tenant_id' FROM river_job
WHERE kind = 'durable-resume'`).Scan(&queue, &tenant); err != nil {
		t.Fatalf("no resume: %v", err)
	}
	if queue != "resumes" || tenant != "tenA" {
		t.Fatalf("resume queue=%q tenant=%q", queue, tenant)
	}
	// D terminal → refuse.
	seedExec(t, w, "tenA", "o.f", "rdone", "", true, "completed")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "o.f/rdone"); err == nil {
		t.Fatal("redrive completed ACCEPTED")
	}
	// B discarded → same-row retry (identity reused).
	seedExec(t, w, "tenA", "o.job", "rj1", "", false, "")
	jid := seedJob(t, w, "miniapp.job", "tenA", "o.job", "rj1", "discarded")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "o.job/rj1"); err != nil {
		t.Fatalf("redrive job: %v", err)
	}
	var state string
	var args json.RawMessage
	if err := w.pool.QueryRow(ctx, `SELECT state, args FROM river_job WHERE id = $1`,
		jid).Scan(&state, &args); err != nil {
		t.Fatal(err)
	}
	if state != "available" {
		t.Fatalf("job state = %s, want available (re-queued)", state)
	}
	var dec struct {
		Op  string `json:"operation"`
		Key string `json:"key"`
	}
	if err := json.Unmarshal(args, &dec); err != nil || dec.Op != "o.job" || dec.Key != "rj1" {
		t.Fatalf("job args mutated: %s", args)
	}
	// B completed → refuse; missing job → refuse; cross-tenant → refuse.
	jdone := seedJob(t, w, "miniapp.job", "tenA", "o.job", "rj2", "completed")
	_ = jdone
	seedExec(t, w, "tenA", "o.job", "rj2", "", false, "")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "o.job/rj2"); err == nil {
		t.Fatal("redrive completed job ACCEPTED")
	}
	seedExec(t, w, "tenA", "o.job", "rj9", "", false, "")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "o.job/rj9"); err == nil {
		t.Fatal("redrive jobless ACCEPTED")
	} else if !strings.Contains(err.Error(), "re-Start") {
		t.Fatalf("err = %v (want re-Start guidance)", err)
	}
	seedExec(t, w, "tenB", "o.job", "rjB", "", false, "")
	seedJob(t, w, "miniapp.job", "tenB", "o.job", "rjB", "discarded")
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "o.job/rjB"); err == nil {
		t.Fatal("cross-tenant redrive ACCEPTED")
	}
	if err := w.op.Redrive(ctx, "tenA", "nobody", "o.job/rj1"); err == nil {
		t.Fatal("unroled redrive ACCEPTED")
	}
}

// TestOperatorCancel: lifecycle flips only (business rows +
// CONFIRMED effects survive), attested, idempotent, scoped.
func TestOperatorCancel(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	if _, err := w.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS op_probe
(tenant TEXT, k TEXT, v INT, PRIMARY KEY (tenant, k))`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `TRUNCATE op_probe`); err != nil {
		t.Fatal(err)
	}
	// D waiting → canceled; business row survives.
	seedExec(t, w, "tenA", "o.f", "c1", "v1:c1", true, "waiting")
	if _, err := w.pool.Exec(ctx, `INSERT INTO op_probe VALUES ('tenA', 'biz1', 1)`); err != nil {
		t.Fatal(err)
	}
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "v1:c1", "operator halt"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	wf, err := w.t1.GetWorkflow(ctx, "tenA", "c1")
	if err != nil {
		t.Fatal(err)
	}
	if wf.Status != tdurable.StatusCanceled {
		t.Fatalf("status = %s", wf.Status)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM op_probe`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("business rows = %d (cancel must not erase)", n)
	}
	// Idempotent re-cancel; reason required.
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "v1:c1", "again"); err != nil {
		t.Fatalf("re-cancel: %v", err)
	}
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "v1:c1", ""); err == nil {
		t.Fatal("reasonless cancel ACCEPTED")
	}
	// B live → cancelled (job row flips, nothing deleted).
	seedExec(t, w, "tenA", "o.job", "cj1", "", false, "")
	jid := seedJob(t, w, "miniapp.job", "tenA", "o.job", "cj1", "available")
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "o.job/cj1", "halt"); err != nil {
		t.Fatalf("cancel job: %v", err)
	}
	var state string
	if err := w.pool.QueryRow(ctx, `SELECT state FROM river_job WHERE id = $1`, jid).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "cancelled" {
		t.Fatalf("job state = %s", state)
	}
	// Cross-tenant + unroled denied.
	seedExec(t, w, "tenB", "o.f", "cB", "v1:cB", true, "waiting")
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "v1:cB", "x"); err == nil {
		t.Fatal("cross-tenant cancel ACCEPTED")
	}
	if err := w.op.Cancel(ctx, "tenA", "nobody", "v1:c1", "x"); err == nil {
		t.Fatal("unroled cancel ACCEPTED")
	}
}

// opFixture copies admit's pass-v3 fixture (real stubs, real
// manifest, zero-findings baseline proven by admit's own suite)
// into a TempDir for mutation legs.
func opFixture(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "admit", "testdata", "pass-v3")
	dst := t.TempDir()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestOperatorContractCheck: MATCH on the recorded fixture,
// findings on tampered source (A09 v3 leg — stale evidence
// never gates a decision), role-gated.
func TestOperatorContractCheck(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	dir := opFixture(t)
	fs, err := w.op.ContractCheck(ctx, "op-alice", dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("match findings: %v", fs)
	}
	// Tamper the source permission (recorded manifest now
	// stale) → findings.
	main, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(main), `"lead.read"`, `"lead.evil"`, 1)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(tampered), 0644); err != nil {
		t.Fatal(err)
	}
	fs, err = w.op.ContractCheck(ctx, "op-alice", dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) == 0 {
		t.Fatal("tampered contract MATCHED (must find drift)")
	}
	if _, err := w.op.ContractCheck(ctx, "nobody", dir); err == nil {
		t.Fatal("unroled check ACCEPTED")
	}
}

// TestOperatorContractCheckFrameworkProvenance pins F-WIRE: the
// authoritative operator admission entrypoint carries FrameworkRoot, so
// genuine framework composition passes and an inside-root impersonator is
// denied through the SAME entrypoint.
func TestOperatorContractCheckFrameworkProvenance(t *testing.T) {
	ctx := context.Background()
	genuineDir := filepath.Join("..", "..", "admit", "testdata", "pass-t1-kernel-composition")
	w := newOpWorldWithRoot(t, filepath.Join(genuineDir, ".stubs"))
	fs, err := w.op.ContractCheck(ctx, "op-alice", genuineDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("genuine composition denied through operator: %v", fs)
	}

	fakeDir := filepath.Join("..", "..", "admit", "testdata", "fail-inside-root-t1-provenance")
	w2 := newOpWorldWithRoot(t, filepath.Join(fakeDir, "trusted"))
	fs, err = w2.op.ContractCheck(ctx, "op-alice", fakeDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) == 0 {
		t.Fatal("fake framework module admitted through the operator entrypoint")
	}
}

// TestOperatorContractDiff: breaking/additive/migration
// classification + tenant-scoped affected work.
func TestOperatorContractDiff(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	oldDir := opFixture(t)
	newDir := opFixture(t)
	main, err := os.ReadFile(filepath.Join(newDir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	// Breaking: permission change on lead.get.
	if err := os.WriteFile(filepath.Join(newDir, "main.go"),
		[]byte(strings.Replace(string(main), `"lead.read"`, `"lead.read.all"`, 1)), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := w.op.ContractDiff(ctx, "op-alice", oldDir, newDir, "tenA")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range res.Changes {
		if c.Severity == "breaking" && strings.Contains(c.Detail, "permission") {
			found = true
		}
	}
	if !found {
		t.Fatalf("changes = %+v (want breaking permission)", res.Changes)
	}
	// Identical dirs: no changes.
	same, err := w.op.ContractDiff(ctx, "op-alice", oldDir, opFixture(t), "tenA")
	if err != nil {
		t.Fatal(err)
	}
	if len(same.Changes) != 0 {
		t.Fatalf("identical changes = %+v", same.Changes)
	}
	// F-04: input type swap is breaking (same version).
	typeDir := opFixture(t)
	tmain, err := os.ReadFile(filepath.Join(typeDir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(typeDir, "main.go"),
		[]byte(strings.Replace(string(tmain), `miniapp.Query[In, string]`, `miniapp.Query[In2, string]`, 1)), 0644); err != nil {
		t.Fatal(err)
	}
	tres, err := w.op.ContractDiff(ctx, "op-alice", oldDir, typeDir, "tenA")
	if err != nil {
		t.Fatal(err)
	}
	tfound := false
	for _, c := range tres.Changes {
		if c.Severity == "breaking" && strings.Contains(c.Detail, "input type") {
			tfound = true
		}
	}
	if !tfound {
		t.Fatalf("type-swap changes = %+v (want breaking input type)", tres.Changes)
	}
	// F-04 backstop: drift no rule names (a Uses entry, which
	// no per-field rule compares) with no version bump is
	// breaking, never silent.
	backDir := opFixture(t)
	bmain, err := os.ReadFile(filepath.Join(backDir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	added := strings.Replace(string(bmain),
		`Permission: "estimate.create",`,
		"Permission: \"estimate.create\",\n\t\tUses: []miniapp.CapabilityRef{mailer},", 1)
	if added == string(bmain) {
		t.Fatal("backstop tamper did not apply")
	}
	if err := os.WriteFile(filepath.Join(backDir, "main.go"), []byte(added), 0644); err != nil {
		t.Fatal(err)
	}
	bres, err := w.op.ContractDiff(ctx, "op-alice", oldDir, backDir, "tenA")
	if err != nil {
		t.Fatal(err)
	}
	bfound := false
	for _, c := range bres.Changes {
		if c.Severity == "breaking" && strings.Contains(c.Detail, "without version bump") {
			bfound = true
		}
	}
	if !bfound {
		t.Fatalf("backstop changes = %+v (want breaking fingerprint backstop)", bres.Changes)
	}
	// Affected work is tenant-scoped.
	seedExec(t, w, "tenA", "lead.get", "a1", "", false, "")
	seedExec(t, w, "tenB", "lead.get", "b1", "", false, "")
	res, err = w.op.ContractDiff(ctx, "op-alice", oldDir, newDir, "tenA")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.AffectedWork) != 1 || res.AffectedWork[0] != "lead.get/a1" {
		t.Fatalf("affected = %v", res.AffectedWork)
	}
	if _, err := w.op.ContractDiff(ctx, "op-alice", oldDir, newDir, ""); err == nil {
		t.Fatal("tenantless diff ACCEPTED")
	}
	if _, err := w.op.ContractDiff(ctx, "nobody", oldDir, newDir, "tenA"); err == nil {
		t.Fatal("unroled diff ACCEPTED")
	}
}

// TestOperatorCanarySweep (M-10): with a credential-shaped
// canary planted in business state (step results + job args),
// every operator action's outputs — marshaled exactly as the
// CLI prints them — carry no canary (metadata-only design
// pinned per action, not just Explain).
func TestOperatorCanarySweep(t *testing.T) {
	canary := "AKIAIOSFODNN7EXAMPLE"
	if !secretspan.MatchSecretSpan(canary) {
		t.Fatal("canary does not match (test bug)")
	}
	w := newOpWorld(t)
	ctx := context.Background()
	seedExec(t, w, "tenA", "o.flow", "k1", "v1:refA1", true, "waiting")
	if _, err := w.pool.Exec(ctx, `INSERT INTO durable_steps
(tenant_id, workflow_id, name, status, result, attempts) VALUES
('tenA', 'k1', 'gate', 'completed', $1, 1)`, `"`+canary+`"`); err != nil {
		t.Fatal(err)
	}
	seedJob(t, w, "miniapp.flow", "tenA", "o.flow", "k1", "completed")
	clean := func(name string, v any) {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s marshal: %v", name, err)
		}
		if secretspan.MatchSecretSpan(string(raw)) {
			t.Fatalf("%s LEAKED canary: %s", name, raw)
		}
	}
	ex, err := w.op.Explain(ctx, "tenA", "op-alice", "v1:refA1")
	if err != nil {
		t.Fatal(err)
	}
	clean("explain", ex)
	held, err := w.op.ListHeld(ctx, "tenA", "op-alice", ListHeldOptions{})
	if err != nil {
		t.Fatal(err)
	}
	clean("list-held", held)
	if err := w.op.Redrive(ctx, "tenA", "op-alice", "v1:refA1"); err != nil {
		clean("redrive-err", err.Error())
	}
	if err := w.op.Cancel(ctx, "tenA", "op-alice", "v1:refA1", "test"); err != nil {
		clean("cancel-err", err.Error())
	}
	cc, err := w.op.ContractCheck(ctx, "op-alice", opFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	clean("contract-check", cc)
	diff, err := w.op.ContractDiff(ctx, "op-alice", opFixture(t), opFixture(t), "tenA")
	if err != nil {
		t.Fatal(err)
	}
	clean("contract-diff", diff)
}

// TestOperatorIdentityModeRequired pins F-3: the production entrypoint cannot
// silently run in development mode. Exactly one identity mode is required.
func TestOperatorIdentityModeRequired(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := New(ctx, Config{Pool: pool, Auth: opGrants()}); err == nil {
		t.Fatal("operator without any framework identity mode accepted")
	}
	if _, err := New(ctx, Config{Pool: pool, Auth: opGrants(), DevStudioRoot: ".", ReleaseLock: admit.ModulesLock{
		Format: 1, Modules: []admit.FrameworkModule{{Path: "github.com/PithomLabs/miniapp-studio", Version: "v0.2.1", Sum: "h1:x"}},
	}}); err == nil {
		t.Fatal("operator with both identity modes accepted")
	}
}
