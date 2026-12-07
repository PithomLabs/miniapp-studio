package execb

// AP1-D-04 sweep battery: due-expiry wakes, stuck redrive,
// unservable skip (no burn), unique single-flight, and the
// queue-topology proof (D kinds never ride default).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// testTopoExecutor builds a bare executor over the world pool
// (StartDetached routing proof — no commander needed).
func testTopoExecutor(t *testing.T, w *flowWorld) (*execa.Executor, error) {
	t.Helper()
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		return nil, err
	}
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		App: flowApp, Auth: w.grants, River: client})
	if err != nil {
		return nil, err
	}
	if err := execa.BindFlow(ex, demoFlowRef, flowSpec); err != nil {
		return nil, err
	}
	return ex, nil
}

func topoTrigger(id string) execa.TriggerSource {
	return execa.TriggerSource{Kind: "schedule", TriggerID: id, Occurrence: "topo-1"}
}

// TestSweepExpiryWake: a due+waiting expiry gets a stamped resume
// on the resumes queue; driving it resolves via the timeout
// path (sweep supplies the wake; the hook decides).
func TestSweepExpiryWake(t *testing.T) {
	w := newSigWorldH(t, "t.sweep", "sig.to", sigTimeoutHandler("sig.to"))
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.to", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "sw1", "u1")
	travelWaitDue(t, w, "ten1", "sig:sw1", "sig.to", time.Now().Add(-time.Minute))
	sw, err := NewSweepWorker(w.host, w.client)
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.Work(context.Background(), nil); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	var queue, state string
	var tenant string
	err = w.pool.QueryRow(context.Background(), `SELECT queue, state, args->>'tenant_id'
FROM river_job WHERE kind = 'durable-resume'`).Scan(&queue, &state, &tenant)
	if err != nil {
		t.Fatalf("no resume enqueued: %v", err)
	}
	if queue != QueueResumes || tenant != "ten1" {
		t.Fatalf("resume queue=%q tenant=%q", queue, tenant)
	}
	_ = state
	// Second sweep single-flights (unique ByArgs — no duplicate).
	if err := sw.Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := w.pool.QueryRow(context.Background(), `SELECT count(*) FROM river_job
WHERE kind = 'durable-resume'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("resume jobs = %d, want 1 (single-flight)", n)
	}
	// The wake resolves via the timeout path.
	if err := driveFlow(t, w.host, "ten1", "sig:sw1"); err != nil {
		t.Fatalf("drive: %v", err)
	}
	out, found, err := w.host.OutputFor(context.Background(), "ten1", w.op, "sig:sw1")
	if err != nil || !found || !strings.Contains(string(out), "timed-out:sw1") {
		t.Fatalf("output = %q found=%v err=%v", out, found, err)
	}
}

// TestSweepSkipsUnservable: stuck/due candidates whose pin is
// bound NOWHERE get no resume (no burn — OP surfaces them for
// bind/adopt instead).
func TestSweepSkipsUnservable(t *testing.T) {
	w := newSigWorldH(t, "t.sweepu", "sig.to", sigTimeoutHandler("sig.to"))
	if err := BindSignal(w.host, w.op, SignalBinding[string]{
		Name: "sig.to", Mode: sdk.DeliveryRepeat, Expiry: time.Hour}); err != nil {
		t.Fatal(err)
	}
	parkSignalFlow(t, w, "ten1", "sw2", "u1")
	travelWaitDue(t, w, "ten1", "sig:sw2", "sig.to", time.Now().Add(-time.Minute))
	// Unbind the version (white-box deploy-narrowing): empty the
	// registry for this op (DefinitionFor already ran — binds
	// frozen, but direct map surgery simulates the deploy).
	w.host.flowVersions[w.op] = map[int]boundFlow{}
	sw, err := NewSweepWorker(w.host, w.client)
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := w.pool.QueryRow(context.Background(), `SELECT count(*) FROM river_job
WHERE kind = 'durable-resume'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("resume jobs = %d for unservable pin (want 0 — no burn)", n)
	}
}

// TestSweepStuckRedrive: a RUNNING-untouched workflow (crash-
// orphaned turn) gets a driver; the turn after completes.
func TestSweepStuckRedrive(t *testing.T) {
	w := newVerWorld(t, "t.sweepstuck")
	ctx := context.Background()
	k := seedVer(t, w, "ten1", "st1", 1)
	// White-box a stuck turn: RUNNING + untouched past the bound.
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows
SET status = 'running', updated_at = now() - make_interval(mins => 30)
WHERE tenant_id = 'ten1' AND id = $1`, k); err != nil {
		t.Fatal(err)
	}
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sw, err := NewSweepWorker(w.host, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.Work(ctx, nil); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	var queue string
	if err := w.pool.QueryRow(ctx, `SELECT queue FROM river_job
WHERE kind = 'durable-resume'`).Scan(&queue); err != nil {
		t.Fatalf("no redrive: %v", err)
	}
	if queue != QueueResumes {
		t.Fatalf("queue = %q", queue)
	}
	// The redriven turn completes (no lease actually held —
	// the stuck row was purely orphaned state).
	if err := driveFlow(t, w.host, "ten1", k); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = $1`, k).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s", st)
	}
}

// TestSweepSourceIndependent (M-17): a failing expiries source
// neither starves the stuck backstop (its resume still
// enqueues) nor silences the failure (the tick reports
// partial with the source named).
func TestSweepSourceIndependent(t *testing.T) {
	w := newVerWorld(t, "t.sweepind")
	ctx := context.Background()
	k := seedVer(t, w, "ten1", "st1", 1)
	if _, err := w.pool.Exec(ctx, `UPDATE durable_workflows
SET status = 'running', updated_at = now() - make_interval(mins => 30)
WHERE tenant_id = 'ten1' AND id = $1`, k); err != nil {
		t.Fatal(err)
	}
	// Break ONLY the expiries source (due/stuck read durable
	// tables — unaffected).
	if _, err := w.pool.Exec(ctx, `DROP TABLE miniapp_wait_expiries`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := MigrateTestDB(ctx, w.pool); err != nil {
			t.Fatalf("restore: %v", err)
		}
	}()
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sw, err := NewSweepWorker(w.host, client)
	if err != nil {
		t.Fatal(err)
	}
	err = sw.Work(ctx, nil)
	if err == nil || !strings.Contains(err.Error(), "expiries") {
		t.Fatalf("sweep err = %v (must name the failed source)", err)
	}
	if !strings.Contains(err.Error(), "1 enqueued") {
		t.Fatalf("sweep err = %v (must account progress)", err)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind = 'durable-resume'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("resumes = %d err=%v (stuck source must still run)", n, err)
	}
}

// TestQueueTopology: D kinds ride D queues (never default);
// B/C kinds stay on default. Starts route by callee class.
func TestQueueTopology(t *testing.T) {
	w := newFlowWorld(t)
	ctx := context.Background()
	bindDemoFlow(t, w)
	// Flow start → flows queue (StartDetached path exercises
	// class routing without a Commander).
	exec, err := testTopoExecutor(t, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.grants.Grant(ctx, "ten1", "trigger:q1", "op:t.demoflow", "start"); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.StartDetached(ctx, "ten1", "t.demoflow", flowIn{ID: "q1"},
		topoTrigger("q1")); err != nil {
		t.Fatalf("start: %v", err)
	}
	var queue string
	if err := w.pool.QueryRow(ctx, `SELECT queue FROM river_job
WHERE kind = 'miniapp.flow'`).Scan(&queue); err != nil {
		t.Fatalf("no flow job: %v", err)
	}
	if queue != "flows" {
		t.Fatalf("flow queue = %q, want flows", queue)
	}
	var other int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind IN ('miniapp.flow', 'durable-resume', 'miniapp.flow.sweep') AND queue = 'default'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	if other != 0 {
		t.Fatalf("%d D jobs on default (topology violated)", other)
	}
}
