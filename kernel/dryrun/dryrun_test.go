package dryrun

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

// scenarioOpts varies one axis of the fixed B+C+effect script (one
// tick, one two-item batch, one confirmed effect). Zero value = the
// canonical script. Deterministic by construction (no clocks in
// assertions — plans normalize time; the httptest URL's random port
// never enters the plan, only the call count does).
type scenarioOpts struct {
	tickVal    string // default "ok"
	effectEv   string // default "provider:ok"
	items      []minirun.Item
	batchFirst bool
	httpCall   bool
	httpURL    string
	effectKey  string // default "send-1"
}

func runScenario(t *testing.T, h *Harness) {
	t.Helper()
	runScenarioOpts(t, h, scenarioOpts{})
}

func runScenarioOpts(t *testing.T, h *Harness, o scenarioOpts) {
	t.Helper()
	ctx := context.Background()
	// WU-BC D1: the fixed B+C+effect script now passes runner entry
	// checks — precise tick/batch grants alongside the effect grant.
	h.Stores.Authz = authz.NewStaticPolicy([]authz.Grant{
		{Subject: "owner", Object: "campaign:7", Operation: "send"},
		{Subject: "op", Object: minirun.TickObject("t", "ns", "fire-1"), Operation: minirun.OpTickExecute},
		{Subject: "op", Object: minirun.BatchObject("t", "ns", "batch-1"), Operation: minirun.OpBatchExecute},
	})
	tickVal, effectEv, effectKey := o.tickVal, o.effectEv, o.effectKey
	if tickVal == "" {
		tickVal = "ok"
	}
	if effectEv == "" {
		effectEv = "provider:ok"
	}
	if effectKey == "" {
		effectKey = "send-1"
	}
	items := o.items
	if items == nil {
		items = []minirun.Item{{ID: "a"}, {ID: "b"}}
	}
	doTick := func() {
		if _, _, err := minirun.Tick(ctx, h.Stores, "t", "ns", "fire-1", "op",
			minirun.TickPolicy{Lease: time.Minute, MaxDuration: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
				return []byte(tickVal), nil
			}); err != nil {
			t.Fatal(err)
		}
	}
	doBatch := func() {
		if _, _, err := minirun.RunBatch(ctx, h.Stores, "t", "ns", "batch-1", items,
			minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute, MaxDuration: time.Minute, ItemTimeout: time.Minute, MaxPayloadBytes: 1 << 20, MaxConcurrency: 1}, "op",
			func(minirun.HandlerCtx, minirun.Item) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if o.batchFirst {
		doBatch()
		doTick()
	} else {
		doTick()
		doBatch()
	}
	err := minirun.DoEffect(ctx, h.Stores, minirun.EffectSpec{
		Op:    journal.Key{Tenant: "t", Namespace: "ns", Key: effectKey},
		Perm:  authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"},
		Actor: "op",
		Lease: time.Minute,
	}, func(actx minirun.AttemptCtx) (string, string, error) {
		if o.httpCall {
			if _, err := actx.HTTP().Do(ctx, minirun.HTTPRequest{Method: "GET", URL: o.httpURL}); err != nil {
				return "", "", err
			}
		}
		return journal.StateConfirmed, effectEv, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// decodePlan unmarshals golden JSON generically (drift tests assert
// on bytes, never on Plan fields, so each test compiles — and
// fails — against the pre-fix narrow snapshot too).
func decodePlan(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func planLen(t *testing.T, raw []byte, section string) int {
	t.Helper()
	m := decodePlan(t, raw)
	v, ok := m[section]
	if !ok || v == nil {
		return 0
	}
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("section %s is %T", section, v)
	}
	return len(arr)
}

// TestDryRunDeterministic proves run-twice-identical: two fresh
// harnesses running the same scenario produce byte-identical plans.
func TestDryRunDeterministic(t *testing.T) {
	h1, h2 := New(), New()
	runScenario(t, h1)
	runScenario(t, h2)
	dir := t.TempDir()
	p1, p2 := h1.Snapshot(), h2.Snapshot()
	if err := p1.Save(filepath.Join(dir, "a.json")); err != nil {
		t.Fatal(err)
	}
	if err := p2.Check(filepath.Join(dir, "a.json")); err != nil {
		t.Fatalf("identical runs differ: %v", err)
	}
	// The plan actually observes behavior (not an empty shell):
	// one effect, one receipt, audit events, four K6 claims (one
	// tick key, two item keys, the effect's fence key), one cursor.
	// Generic-JSON assertions (see decodePlan).
	raw, err := json.Marshal(p1)
	if err != nil {
		t.Fatal(err)
	}
	if planLen(t, raw, "effects") != 1 || planLen(t, raw, "receipts") != 1 ||
		planLen(t, raw, "audit") == 0 || planLen(t, raw, "idempotency") != 4 ||
		planLen(t, raw, "cursors") != 1 {
		t.Fatalf("thin plan: %s", raw)
	}
	if !strings.Contains(string(raw), `\"t\"/\"ns\"/\"send-1\"`) {
		t.Fatalf("effect fence key missing or ambiguous: %s", raw)
	}
	if !strings.Contains(string(raw), "provider:ok") {
		t.Fatalf("receipt evidence missing: %s", raw)
	}
}

// TestDryRunDetectsDrift proves a behavior change fails the golden
// with both blobs attached for review.
func TestDryRunDetectsDrift(t *testing.T) {
	h := New()
	runScenario(t, h)
	dir := t.TempDir()
	golden := filepath.Join(dir, "plan.json")
	if err := h.Snapshot().Save(golden); err != nil {
		t.Fatal(err)
	}
	// Tamper the golden: removal must be caught.
	raw, _ := os.ReadFile(golden)
	tampered := strings.Replace(string(raw), `"state": "CONFIRMED"`, `"state": "FAILED"`, 1)
	if tampered == string(raw) {
		t.Fatal("fixture lacks the expected marker")
	}
	if err := os.WriteFile(golden, []byte(tampered), 0644); err != nil {
		t.Fatal(err)
	}
	h2 := New()
	runScenario(t, h2)
	err := h2.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("drifted golden accepted")
	}
	if !strings.Contains(err.Error(), "golden") || !strings.Contains(err.Error(), "actual") {
		t.Fatalf("diff lacks both blobs: %v", err)
	}
}

// TestDryRunCheckMissingGolden pins the loud missing-file error.
func TestDryRunCheckMissingGolden(t *testing.T) {
	h := New()
	if err := h.Snapshot().Check(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("missing golden accepted")
	}
}

// saveGolden runs the canonical script and saves its plan.
func saveGolden(t *testing.T, dir string) string {
	t.Helper()
	h := New()
	runScenario(t, h)
	golden := filepath.Join(dir, "plan.json")
	if err := h.Snapshot().Save(golden); err != nil {
		t.Fatal(err)
	}
	return golden
}

// TestDryRunDriftEvidenceAxis: changed effect evidence (receipt
// evidence + attempt close-evidence) fails the golden. Pre-fix the
// snapshot omits both, so the drift passes silently (red).
func TestDryRunDriftEvidenceAxis(t *testing.T) {
	dir := t.TempDir()
	golden := saveGolden(t, dir)
	h := New()
	runScenarioOpts(t, h, scenarioOpts{effectEv: "provider:DIFFERENT"})
	err := h.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("evidence drift accepted")
	}
	if !strings.Contains(err.Error(), "provider:DIFFERENT") {
		t.Fatalf("diff hides the evidence axis: %v", err)
	}
}

// TestDryRunDriftResultAxis: a changed tick value (K6 recorded
// result) fails the golden. Pre-fix claims snapshot keys only
// (red).
func TestDryRunDriftResultAxis(t *testing.T) {
	dir := t.TempDir()
	golden := saveGolden(t, dir)
	h := New()
	runScenarioOpts(t, h, scenarioOpts{tickVal: "ok2"})
	err := h.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("result drift accepted")
	}
	if !strings.Contains(err.Error(), "ok2") {
		t.Fatalf("diff hides the result axis: %v", err)
	}
}

// TestDryRunDriftCursorAxis: different item IDs with identical item
// audits (success emits no per-item audit) fail the golden via the
// cursor report. Pre-fix there is no cursor section (red).
func TestDryRunDriftCursorAxis(t *testing.T) {
	dir := t.TempDir()
	golden := saveGolden(t, dir)
	h := New()
	runScenarioOpts(t, h, scenarioOpts{items: []minirun.Item{{ID: "a"}, {ID: "c"}}})
	err := h.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("cursor drift accepted")
	}
	// The cursor report embeds done:["a","c"] as an escaped JSON
	// string — the diff must show it.
	if !strings.Contains(err.Error(), `\"c\"`) {
		t.Fatalf("diff hides the cursor axis: %v", err)
	}
}

// TestDryRunDriftOrderAxis: batch-before-tick carries the same audit
// multiset in a different order and must fail the golden (audits
// compare in emission order). Pre-fix the snapshot sorts audits,
// so the reorder passes silently (red).
func TestDryRunDriftOrderAxis(t *testing.T) {
	dir := t.TempDir()
	golden := saveGolden(t, dir)
	rawGolden, _ := os.ReadFile(golden)
	h := New()
	runScenarioOpts(t, h, scenarioOpts{batchFirst: true})
	err := h.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("order drift accepted")
	}
	// Prove the ONLY difference is order: same multiset.
	multiset := func(t *testing.T, raw []byte) []string {
		t.Helper()
		m := decodePlan(t, raw)
		var out []string
		for _, v := range m["audit"].([]any) {
			e := v.(map[string]any)
			out = append(out, e["action"].(string)+"/"+e["outcome"].(string))
		}
		sort.Strings(out)
		return out
	}
	rawActual, _ := json.Marshal(h.Snapshot())
	a, b := multiset(t, rawGolden), multiset(t, rawActual)
	if strings.Join(a, ",") != strings.Join(b, ",") {
		t.Fatalf("multisets differ (not a pure reorder):\n%v\n%v", a, b)
	}
}

// TestDryRunDriftMissingKeyAxis: a key containing "/" renders
// %q-quoted per segment, so no naive split can miss it. Pre-fix
// the key renders as ambiguous slash-joined text (red).
func TestDryRunDriftMissingKeyAxis(t *testing.T) {
	h := New()
	runScenarioOpts(t, h, scenarioOpts{effectKey: "send/1"})
	raw, err := json.Marshal(h.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `\"t\"/\"ns\"/\"send/1\"`) {
		t.Fatalf("slash key ambiguous or missing: %s", raw)
	}
}

// TestDryRunDriftAuditDetailsAxis: one instrumented provider call
// (http_calls 0→1) fails the golden via audit details. Pre-fix
// audits snapshot action/outcome/actor only (red).
func TestDryRunDriftAuditDetailsAxis(t *testing.T) {
	dir := t.TempDir()
	golden := saveGolden(t, dir)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	h := New()
	runScenarioOpts(t, h, scenarioOpts{httpCall: true, httpURL: srv.URL})
	err := h.Snapshot().Check(golden)
	if err == nil {
		t.Fatal("audit-details drift accepted")
	}
	if !strings.Contains(err.Error(), `"http_calls": "1"`) {
		t.Fatalf("diff hides the details axis: %v", err)
	}
}
