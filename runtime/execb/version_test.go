package execb

// AP1-D-04 version battery (v3 §20.7(D)): concurrent
// multi-version routing (new deployments never retarget old
// executions), same-version def-fingerprint rejection (bind-time
// + runtime), adoption guards + divergence net, return-marker
// output truth. DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

// tdurableRuntime builds a second T1 runtime over the shared
// world store (second-deploy shape — mirrors the skew test).
func tdurableRuntime(t *testing.T, w *flowWorld) (*tdurable.Runtime, error) {
	t.Helper()
	return tdurable.NewRuntime(tdurable.Config{Store: w.store, Claims: w.ks.Idempotency(),
		Audit: w.audit, Receipts: w.ks.Receipts(), ClaimTTL: time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
}

// verWorld binds v1 ([Tx commit]) + v2 ([Tx commit, Tx audit])
// of one op (shared site-name prefix — positional lineage).
// The v2-only audit site observes WHICH code ran.
type verWorld struct {
	*flowWorld
	op   string
	v1fp string
	v2fp string
}

func verManifest(op, handler string, sites ...flowtranslate.Site) flowtranslate.Manifest {
	m := flowtranslate.Manifest{Flow: op, Handler: handler,
		Sites: sites, Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	return m
}

func bindVer(t *testing.T, w *flowWorld, op string, app *sdk.App, ver int, m flowtranslate.Manifest, h func(sdk.Run, flowIn) (flowOut, error)) {
	t.Helper()
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "ver:" + in.ID }, Version: ver}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec,
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: h}); err != nil {
		t.Fatalf("bind v%d: %v", ver, err)
	}
}

func newVerWorld(t *testing.T, op string) *verWorld {
	t.Helper()
	w := newFlowWorld(t)
	m1 := verManifest(op, "verHandlerV1",
		flowtranslate.Site{Name: "commit", Verb: "Tx"})
	m2 := verManifest(op, "verHandlerV2",
		flowtranslate.Site{Name: "commit", Verb: "Tx"},
		flowtranslate.Site{Name: "audit", Verb: "Tx"})
	bind := func(app *sdk.App, ver int, m flowtranslate.Manifest, h func(sdk.Run, flowIn) (flowOut, error)) {
		t.Helper()
		bindVer(t, w, op, app, ver, m, h)
	}
	commitCB := func(tag string) func(ctx sdk.Run, in flowIn) (flowOut, error) {
		return func(ctx sdk.Run, in flowIn) (flowOut, error) {
			if _, err := sdk.TxAs(ctx, "commit", func(wr sdk.Writer) (int, error) {
				if _, err := wr.DB().Exec(ctx.Context(),
					`INSERT INTO taskverb_probe(tenant, k, v) VALUES ('ver', $1, 1)`, tag); err != nil {
					return 0, err
				}
				return 1, nil
			}); err != nil {
				return flowOut{}, err
			}
			return flowOut{ID: in.ID}, nil
		}
	}
	bind(sdk.New("ver-v1"), 1, m1, commitCB("v1-commit"))
	bind(sdk.New("ver-v2"), 2, m2, func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.TxAs(ctx, "commit", func(wr sdk.Writer) (int, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO taskverb_probe(tenant, k, v) VALUES ('ver', 'v2-commit', 1)`); err != nil {
				return 0, err
			}
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		if _, err := sdk.TxAs(ctx, "audit", func(wr sdk.Writer) (int, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO taskverb_probe(tenant, k, v) VALUES ('ver', 'v2-audit', 1)`); err != nil {
				return 0, err
			}
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	})
	def, err := w.host.DefinitionFor(op)
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Steps) != 3 { // longest (v2: 2 verbs) + return
		t.Fatalf("def steps = %d, want 3", len(def.Steps))
	}
	if def.Version != FacadeProtocolVersion {
		t.Fatalf("def version = %q, want %q", def.Version, FacadeProtocolVersion)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	return &verWorld{flowWorld: w, op: op, v1fp: m1.Fingerprint, v2fp: m2.Fingerprint}
}

func seedVer(t *testing.T, w *verWorld, tenant, id string, ver int) string {
	t.Helper()
	key := "ver:" + id
	putFlowIntake(t, w.pool, tenant, w.op, key, "fp-"+id, "u1", ver)
	if err := w.rt.Create(context.Background(), tenant, w.op, key,
		[]byte(`{"id":"`+id+`"}`)); err != nil {
		t.Fatal(err)
	}
	return key
}

func verProbe(t *testing.T, w *verWorld, k string) int {
	t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), `SELECT count(*) FROM taskverb_probe
WHERE tenant = 'ver' AND k = $1`, k).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestVersionConcurrentRouting: v1-pinned rows run v1 code and
// v2-pinned rows run v2 code on ONE host (new deployments never
// retarget old executions; old code keeps running).
func TestVersionConcurrentRouting(t *testing.T) {
	w := newVerWorld(t, "t.verroute")
	ctx := context.Background()
	k1 := seedVer(t, w, "ten1", "r1", 1)
	k2 := seedVer(t, w, "ten1", "r2", 2)
	if err := driveFlow(t, w.host, "ten1", k1); err != nil {
		t.Fatalf("drive v1: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", k2); err != nil {
		t.Fatalf("drive v2: %v", err)
	}
	for _, tc := range []struct{ id, want string }{
		{k1, "completed"}, {k2, "completed"},
	} {
		var st string
		if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = $1`, tc.id).Scan(&st); err != nil {
			t.Fatal(err)
		}
		if st != tc.want {
			t.Fatalf("%s status = %s", tc.id, st)
		}
	}
	if n := verProbe(t, w, "v1-commit"); n != 1 {
		t.Fatalf("v1-commit rows = %d, want 1", n)
	}
	if n := verProbe(t, w, "v2-commit"); n != 1 {
		t.Fatalf("v2-commit rows = %d, want 1", n)
	}
	if n := verProbe(t, w, "v2-audit"); n != 1 {
		t.Fatalf("v2-audit rows = %d, want 1 (v2 code ran for v2 row)", n)
	}
	// The v1 row completed WITHOUT the v2-only site (pads, not
	// execution): exactly one audit row total (v2's own).
	if n := verProbe(t, w, "v2-audit"); n != 1 {
		t.Fatalf("audit rows = %d (v1 row must not run v2 sites)", n)
	}
	// Output truth via the return marker (both versions).
	for _, k := range []string{k1, k2} {
		out, found, err := w.host.OutputFor(ctx, "ten1", w.op, k)
		if err != nil || !found {
			t.Fatalf("output %s: found=%v err=%v", k, found, err)
		}
		if !strings.Contains(string(out), `"id"`) {
			t.Fatalf("output %s = %s", k, out)
		}
	}
	// The v1 row's T1 "return" record is a PAD (mixed-length
	// aliasing — OutputFor, not the T1 record, is truth).
	var raw []byte
	if err := w.pool.QueryRow(ctx, `SELECT result FROM durable_steps
WHERE tenant_id = 'ten1' AND workflow_id = $1 AND name = 'return'`, k1).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if !isPadRecord(raw) {
		t.Fatalf("v1 T1-return = %q, want pad frame", raw)
	}
}

// TestVersionBindLineage: same version + changed manifest is
// refused at bind (deploy bug, fail-fast); identical rebind is
// idempotent; site renames across versions are refused (new op
// required); reserved "return" sites are refused.
func TestVersionBindLineage(t *testing.T) {
	w := newFlowWorld(t)
	mk := func(handler string, sites ...flowtranslate.Site) flowtranslate.Manifest {
		m := flowtranslate.Manifest{Flow: "t.lin", Handler: handler,
			Sites: sites, Subset: flowtranslate.SubsetVersion}
		m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
		return m
	}
	one := []flowtranslate.Site{{Name: "commit", Verb: "Tx"}}
	h := func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil }
	bind := func(app *sdk.App, ver int, m flowtranslate.Manifest) error {
		spec := sdk.Spec[flowIn]{Permission: "t.lin",
			LogicalKey: func(in flowIn) string { return "lin:" + in.ID }, Version: ver}
		ref := sdk.Flow[flowIn, flowOut](app, "t.lin", spec,
			func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
		return BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
			Spec: spec, Manifest: m, Handler: h})
	}
	mA := mk("hA", one...)
	if err := bind(sdk.New("lin-v1"), 1, mA); err != nil {
		t.Fatal(err)
	}
	if err := bind(sdk.New("lin-v1b"), 1, mA); err != nil {
		t.Fatalf("identical rebind: %v (must be idempotent)", err)
	}
	mB := mk("hB", one...) // same sites, different handler ⇒ different fp
	if err := bind(sdk.New("lin-v1c"), 1, mB); err == nil {
		t.Fatal("same-version changed manifest ACCEPTED (must refuse)")
	} else if !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("err = %v, want immutable wording", err)
	}
	renamed := mk("hC", flowtranslate.Site{Name: "commit2", Verb: "Tx"})
	if err := bind(sdk.New("lin-v2"), 2, renamed); err == nil {
		t.Fatal("site rename across versions ACCEPTED (must refuse)")
	} else if !strings.Contains(err.Error(), "positional-stable") {
		t.Fatalf("err = %v, want lineage wording", err)
	}
	reserved := mk("hD",
		flowtranslate.Site{Name: "commit", Verb: "Tx"},
		flowtranslate.Site{Name: "return", Verb: "Tx"})
	if err := bind(sdk.New("lin-v3"), 3, reserved); err == nil {
		t.Fatal(`site "return" ACCEPTED (must refuse)`)
	} else if !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("err = %v, want reserved wording", err)
	}
	// Append-only evolution binds fine.
	appended := mk("hE",
		flowtranslate.Site{Name: "commit", Verb: "Tx"},
		flowtranslate.Site{Name: "audit", Verb: "Tx"})
	if err := bind(sdk.New("lin-v4"), 4, appended); err != nil {
		t.Fatalf("append evolution: %v", err)
	}
	// Bind-after-define is refused (def length frozen).
	if _, err := w.host.DefinitionFor("t.lin"); err != nil {
		t.Fatal(err)
	}
	if err := bind(sdk.New("lin-v5"), 5, appended); err == nil {
		t.Fatal("bind-after-define ACCEPTED (must refuse)")
	}
}

// TestVersionDefFpRuntime: same op+version, divergent code on two
// deploys (the deploy bug): the divergent deploy drives →
// TERMINAL def-fingerprint reject (loud, audited, never silent
// reinterpretation). Legacy unpinned intakes auto-pin first-sight.
func TestVersionDefFpRuntime(t *testing.T) {
	w := newFlowWorld(t)
	ctx := context.Background()
	mk := func(handler string) flowtranslate.Manifest {
		m := flowtranslate.Manifest{Flow: "t.deffp", Handler: handler,
			Sites:  []flowtranslate.Site{{Name: "commit", Verb: "Tx"}},
			Subset: flowtranslate.SubsetVersion}
		m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
		return m
	}
	h := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.TxAs(ctx, "commit", func(wr sdk.Writer) (int, error) {
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	bindSpec := func(appName string) (*sdk.App, sdk.Spec[flowIn], sdk.AsyncOperationRef[flowIn]) {
		app := sdk.New(appName)
		spec := sdk.Spec[flowIn]{Permission: "t.deffp",
			LogicalKey: func(in flowIn) string { return "deffp:" + in.ID }, Version: 1}
		ref := sdk.Flow[flowIn, flowOut](app, "t.deffp", spec,
			func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
		return app, spec, ref
	}
	mA, mB := mk("hA"), mk("hB")
	if mA.Fingerprint == mB.Fingerprint {
		t.Fatal("fixture fps identical (need divergence)")
	}
	appA, specA, refA := bindSpec("deffp-a")
	if err := BindFlow(w.host, appA, FlowBinding[flowIn, flowOut]{Ref: refA,
		Spec: specA, Manifest: mA, Handler: h}); err != nil {
		t.Fatal(err)
	}
	defA, err := w.host.DefinitionFor("t.deffp")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(defA); err != nil {
		t.Fatal(err)
	}
	h2 := secondHost(t, w)
	appB, specB, refB := bindSpec("deffp-b")
	if err := BindFlow(h2, appB, FlowBinding[flowIn, flowOut]{Ref: refB,
		Spec: specB, Manifest: mB, Handler: h}); err != nil {
		t.Fatal(err)
	}
	rt2, err := tdurableRuntime(t, w)
	if err != nil {
		t.Fatal(err)
	}
	h2.BindFlowRuntime(rt2, w.store, w.audit)
	defB, err := h2.DefinitionFor("t.deffp")
	if err != nil {
		t.Fatal(err)
	}
	if err := rt2.Register(defB); err != nil {
		t.Fatal(err)
	}
	// Start pins fpA (BindFlowManifest-equivalent: intake write).
	putFlowIntake(t, w.pool, "ten1", "t.deffp", "deffp:x1", "fp-x", "u1", 1)
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_job_intake SET callee_def_fp = $1
WHERE tenant_id = 'ten1' AND operation = 't.deffp' AND logical_key = 'deffp:x1'`, mA.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Create(ctx, "ten1", "t.deffp", "deffp:x1", []byte(`{"id":"x1"}`)); err != nil {
		t.Fatal(err)
	}
	// Divergent deploy drives → terminal reject (no burn: the
	// wrapper records FAILED and the turn ends nil).
	if err := driveFlow(t, h2, "ten1", "deffp:x1"); err != nil {
		t.Fatalf("drive: %v (terminal records end nil)", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'deffp:x1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed", st)
	}
	found := false
	for _, e := range w.audit.Events() {
		if e.Action == "flow.def-fingerprint" && e.Outcome == "failed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no def-fingerprint audit (events: %+v)", w.audit.Events())
	}
	// Legacy unpinned intake auto-pins first-sight and proceeds.
	putFlowIntake(t, w.pool, "ten1", "t.deffp", "deffp:legacy", "fp-l", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.deffp", "deffp:legacy", []byte(`{"id":"legacy"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", "deffp:legacy"); err != nil {
		t.Fatalf("legacy drive: %v", err)
	}
	var pinned string
	if err := w.pool.QueryRow(ctx, `SELECT callee_def_fp FROM miniapp_job_intake
WHERE tenant_id = 'ten1' AND logical_key = 'deffp:legacy'`).Scan(&pinned); err != nil {
		t.Fatal(err)
	}
	if pinned != mA.Fingerprint {
		t.Fatalf("auto-pinned = %.12s, want fpA", pinned)
	}
	var st2 string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'deffp:legacy'`).Scan(&st2); err != nil {
		t.Fatal(err)
	}
	if st2 != "completed" {
		t.Fatalf("legacy status = %s, want completed", st2)
	}
}

// TestAdoptMigration: mid-flight v1→v2 migration runs v2 code
// after the pin moves (the v2-only audit site executes), with
// the attested record. Replay of the v1 prefix under v2 skips
// via markers (no re-execution).
func TestAdoptMigration(t *testing.T) {
	w := newVerWorld(t, "t.adoptmig")
	ctx := context.Background()
	// Park the v1 row mid-flight: drive only to pointer... the
	// Tx-only flow completes in one turn, so adopt BEFORE any
	// drive (pending, pointer 0 — empty prefix trivially
	// complete) and prove v2 code runs for the whole flight.
	k := seedVer(t, w, "ten1", "m1", 1)
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, k, 1, 2, "op-u", "rollout"); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	if err := driveFlow(t, w.host, "ten1", k); err != nil {
		t.Fatalf("drive: %v", err)
	}
	if n := verProbe(t, w, "v2-audit"); n != 1 {
		t.Fatalf("v2-audit rows = %d, want 1 (v2 ran post-adoption)", n)
	}
	if n := verProbe(t, w, "v1-commit"); n != 0 {
		t.Fatalf("v1-commit rows = %d (v1 must not run post-adoption)", n)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = $1`, k).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s", st)
	}
	var fromV, toV int
	var actor, reason string
	if err := w.pool.QueryRow(ctx, `SELECT from_version, to_version, actor, reason
FROM miniapp_version_adoptions WHERE tenant_id = 'ten1' AND logical_key = $1`, k).Scan(
		&fromV, &toV, &actor, &reason); err != nil {
		t.Fatalf("adoption record: %v", err)
	}
	if fromV != 1 || toV != 2 || actor != "op-u" || reason != "rollout" {
		t.Fatalf("record = %d→%d %s/%s", fromV, toV, actor, reason)
	}
	// Ensure-semantics: re-adopting the satisfied intent
	// succeeds idempotently (no duplicate record).
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, k, 1, 2, "op-u", "again"); err != nil {
		t.Fatalf("re-adopt: %v (must succeed idempotently)", err)
	}
	var records int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_version_adoptions
WHERE tenant_id = 'ten1' AND logical_key = $1`, k).Scan(&records); err != nil {
		t.Fatal(err)
	}
	if records != 1 {
		t.Fatalf("adoption records = %d, want 1 (no duplicate)", records)
	}
	// Terminal rows with an UNSATISFIED intent refuse.
	kT := seedVer(t, w, "ten1", "mT", 1)
	if err := driveFlow(t, w.host, "ten1", kT); err != nil {
		t.Fatal(err)
	}
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, kT, 1, 2, "op-u", "late"); err == nil {
		t.Fatal("adopt of completed (pin v1) ACCEPTED (must refuse)")
	} else if !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("terminal: err = %v", err)
	}
}

// TestAdoptGuards: every refusal dimension fires with its reason.
func TestAdoptGuards(t *testing.T) {
	w := newVerWorld(t, "t.adoptg")
	ctx := context.Background()
	k := seedVer(t, w, "ten1", "g1", 1)
	cases := []struct {
		name          string
		from, to      int
		actor, reason string
		want          string
	}{
		{"unattested-actor", 1, 2, "", "r", "actor"},
		{"unattested-reason", 1, 2, "u", "", "reason"},
		{"target-unbound", 1, 9, "u", "r", "not bound"},
		{"noop", 1, 1, "u", "r", "no-op"},
		{"noop-stale", 2, 2, "u", "r", "no-op"}, // from==to short-circuits (also stale)
	}
	for _, c := range cases {
		if err := w.host.AdoptVersion(ctx, "ten1", w.op, k, c.from, c.to, c.actor, c.reason); err == nil {
			t.Errorf("%s: ACCEPTED (must refuse)", c.name)
		} else if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
	// Genuine stale intent (pin moved underneath, intent names
	// a third version — needs its own 3-version world since
	// binds freeze at define time).
	w3 := newFlowWorld(t)
	mk3 := func(handler string, sites ...flowtranslate.Site) flowtranslate.Manifest {
		return verManifest("t.stale3", handler, sites...)
	}
	oneTx := []flowtranslate.Site{{Name: "commit", Verb: "Tx"}}
	noopH := func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{ID: in.ID}, nil }
	bindVer(t, w3, "t.stale3", sdk.New("stale-v1"), 1, mk3("h1", oneTx...), noopH)
	bindVer(t, w3, "t.stale3", sdk.New("stale-v2"), 2, mk3("h2", oneTx...), noopH)
	bindVer(t, w3, "t.stale3", sdk.New("stale-v3"), 3, mk3("h3", oneTx...), noopH)
	def3, err := w3.host.DefinitionFor("t.stale3")
	if err != nil {
		t.Fatal(err)
	}
	if err := w3.rt.Register(def3); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w3.pool, "ten1", "t.stale3", "ver:s1", "fp-s", "u1", 1)
	if err := w3.rt.Create(ctx, "ten1", "t.stale3", "ver:s1", []byte(`{"id":"s1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w3.host.AdoptVersion(ctx, "ten1", "t.stale3", "ver:s1", 1, 2, "u", "first"); err != nil {
		t.Fatal(err)
	}
	if err := w3.host.AdoptVersion(ctx, "ten1", "t.stale3", "ver:s1", 1, 3, "u", "second"); err == nil {
		t.Fatal("stale re-adopt ACCEPTED")
	} else if !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale: err = %v", err)
	}
	// Pointer-past-range: white-box a pointer beyond v1.
	k2 := seedVer(t, w, "ten1", "g2", 2)
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows SET next_step = 7
WHERE tenant_id = 'ten1' AND id = $1`, k2); err != nil {
		t.Fatal(err)
	}
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, k2, 2, 1, "u", "downgrade"); err == nil {
		t.Fatal("pointer-past-range ACCEPTED")
	} else if !strings.Contains(err.Error(), "past v") {
		t.Fatalf("range: err = %v", err)
	}
	// Incomplete prefix: pointer 1 with no commit marker.
	k3 := seedVer(t, w, "ten1", "g3", 1)
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows SET next_step = 1
WHERE tenant_id = 'ten1' AND id = $1`, k3); err != nil {
		t.Fatal(err)
	}
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, k3, 1, 2, "u", "gap"); err == nil {
		t.Fatal("incomplete-prefix ACCEPTED")
	} else if !strings.Contains(err.Error(), "unrecorded") {
		t.Fatalf("prefix: err = %v", err)
	}
	// Terminal rows refuse.
	k4 := seedVer(t, w, "ten1", "g4", 1)
	if err := driveFlow(t, w.host, "ten1", k4); err != nil {
		t.Fatal(err)
	}
	if err := w.host.AdoptVersion(ctx, "ten1", w.op, k4, 1, 2, "u", "late"); err == nil {
		t.Fatal("terminal adopt ACCEPTED")
	} else if !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("terminal: err = %v", err)
	}
}

// TestAdoptDivergenceNet: adopting to incompatible code fails
// LOUD at replay (divergence → FAILED + audit), never silently
// reinterpreting recorded history.
func TestAdoptDivergenceNet(t *testing.T) {
	w := newFlowWorld(t)
	ctx := context.Background()
	mk := func(handler string) flowtranslate.Manifest {
		m := flowtranslate.Manifest{Flow: "t.divnet", Handler: handler,
			Sites:  []flowtranslate.Site{{Name: "commit", Verb: "Tx"}},
			Subset: flowtranslate.SubsetVersion}
		m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
		return m
	}
	bind := func(appName string, ver int, m flowtranslate.Manifest, h func(sdk.Run, flowIn) (flowOut, error)) {
		t.Helper()
		app := sdk.New(appName)
		spec := sdk.Spec[flowIn]{Permission: "t.divnet",
			LogicalKey: func(in flowIn) string { return "divnet:" + in.ID }, Version: ver}
		ref := sdk.Flow[flowIn, flowOut](app, "t.divnet", spec,
			func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
		if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
			Spec: spec, Manifest: m, Handler: h}); err != nil {
			t.Fatal(err)
		}
	}
	v1h := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.TxAs(ctx, "commit", func(wr sdk.Writer) (int, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO taskverb_probe(tenant, k, v) VALUES ('divnet','c1',1)`); err != nil {
				return 0, err
			}
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	// v2 visits a DIFFERENT verb at the pinned site (replay
	// divergence by construction).
	v2h := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.LoadAs(ctx, "commit", func(r sdk.LoadReader) (string, error) {
			return "x", nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	bind("divnet-v1", 1, mk("h1"), v1h)
	bind("divnet-v2", 2, mk("h2"), v2h)
	def, err := w.host.DefinitionFor("t.divnet")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.rt.Register(def); err != nil {
		t.Fatal(err)
	}
	putFlowIntake(t, w.pool, "ten1", "t.divnet", "divnet:d1", "fp-d", "u1", 1)
	if err := w.rt.Create(ctx, "ten1", "t.divnet", "divnet:d1", []byte(`{"id":"d1"}`)); err != nil {
		t.Fatal(err)
	}
	// Drive v1 to completion of the Tx (pointer 1, commit
	// marker present — but stop before return? The turn runs to
	// completion (no parks). Adopt a COMPLETED row refuses...
	// so adopt BEFORE driving (pending, empty prefix).
	if err := w.host.AdoptVersion(ctx, "ten1", "t.divnet", "divnet:d1", 1, 2, "u", "bad-migration"); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	// Drive under v2: the handler diverges at site 0 (Load vs
	// pinned Tx) → FAILED + audit, nothing executed.
	if err := driveFlow(t, w.host, "ten1", "divnet:d1"); err != nil {
		t.Fatalf("drive: %v (divergence records end nil)", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = 'divnet:d1'`).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("status = %s, want failed (divergence net)", st)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe
WHERE tenant = 'divnet'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("probe rows = %d (divergent code must execute nothing)", n)
	}
}
