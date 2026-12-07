package execb

// AP1-D-04 D-trigger + callback battery: schedule/webhook fires
// onto Flow targets (occurrence-dominated StartDetached +
// flows-queue routing), bearer/HMAC callback auth (pure unit
// legs + HTTP legs), bind refusals. DB legs need
// TEST_MINIAPP_DATABASE_URL; validator legs are pure.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// Pure validator legs (no DB).
func TestCallbackAuthValidators(t *testing.T) {
	if !validateBearer(map[string]bool{"a": true, "b": true}, "Bearer b") {
		t.Fatal("rotation token b refused")
	}
	if !validateBearer(map[string]bool{"a": true}, "Bearer a") {
		t.Fatal("token refused")
	}
	if validateBearer(map[string]bool{"a": true}, "Bearer z") {
		t.Fatal("unknown token accepted")
	}
	if validateBearer(map[string]bool{"a": true}, "a") {
		t.Fatal("bare token accepted (scheme required)")
	}
	secret := []byte("s3cr3t")
	body := []byte(`{"id":"w1"}`)
	macOf := func(payload []byte) string {
		m := hmac.New(sha256.New, secret)
		m.Write(payload)
		return hex.EncodeToString(m.Sum(nil))
	}
	plain := &HMACConfig{Secret: secret, Header: "X-Sig", Scheme: "plain"}
	if err := verifyHMAC(plain, macOf(body), body); err != nil {
		t.Fatalf("plain: %v", err)
	}
	if err := verifyHMAC(plain, "sha256="+macOf(body), body); err != nil {
		t.Fatalf("plain prefixed: %v", err)
	}
	if err := verifyHMAC(plain, macOf([]byte("tampered")), body); err == nil {
		t.Fatal("tampered body accepted")
	}
	if err := verifyHMAC(plain, "zzzz", body); err == nil {
		t.Fatal("non-hex accepted")
	}
	fixed := time.Unix(1_700_000_000, 0)
	stamp := &HMACConfig{Secret: secret, Header: "X-Sig", Scheme: "timestamped",
		Now: func() time.Time { return fixed }, Tolerance: 5 * time.Minute}
	mkTs := func(ts int64, payload []byte) string {
		return fmt.Sprintf("t=%d,v1=%s", ts, macOf([]byte(fmt.Sprintf("%d.%s", ts, payload))))
	}
	if err := verifyHMAC(stamp, mkTs(fixed.Unix(), body), body); err != nil {
		t.Fatalf("timestamped: %v", err)
	}
	if err := verifyHMAC(stamp, mkTs(fixed.Unix()-600, body), body); err == nil {
		t.Fatal("stale signature accepted")
	} else if !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale err = %v", err)
	}
	if err := verifyHMAC(stamp, mkTs(fixed.Unix()+600, body), body); err == nil {
		t.Fatal("future signature accepted")
	}
	if err := verifyHMAC(stamp, "t=abc,v1=zzz", body); err == nil {
		t.Fatal("malformed timestamp accepted")
	}
	if err := verifyHMAC(stamp, "v1="+macOf(body), body); err == nil {
		t.Fatal("missing timestamp accepted")
	}
	if err := verifyHMAC(&HMACConfig{Secret: secret, Scheme: "weird"}, "x", body); err == nil {
		t.Fatal("unknown scheme accepted")
	}
}

// dtrigWorld wires one flow + executor + trigger worker.
type dtrigWorld struct {
	*flowWorld
	exec *execa.Executor
	tw   *TriggerWorker
	op   string
}

func newDTrigWorld(t *testing.T, op string) *dtrigWorld {
	t.Helper()
	w := newFlowWorld(t)
	app := sdk.New("dtrig")
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "dt:" + in.ID }, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec,
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	m := flowtranslate.Manifest{Flow: op, Handler: "dtHandler",
		Sites:  []flowtranslate.Site{{Name: "commit", Verb: "Tx"}},
		Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	h := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		if _, err := sdk.TxAs(ctx, "commit", func(wr sdk.Writer) (int, error) {
			if _, err := wr.DB().Exec(ctx.Context(),
				`INSERT INTO taskverb_probe(tenant, k, v) VALUES ('dtrig','run',1)`); err != nil {
				return 0, err
			}
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	if err := BindFlow(w.host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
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
	workers := river.NewWorkers()
	river.AddWorker(workers, &TriggerWorker{})
	fw, err := NewFlowWorker(w.host, w.pool)
	if err != nil {
		t.Fatal(err)
	}
	river.AddWorker(workers, fw)
	client, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues: map[string]river.QueueConfig{"default": {MaxWorkers: 1}}, Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	ex, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(),
		App: app, Auth: grants, River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := execa.BindFlow(ex, ref, spec); err != nil {
		t.Fatal(err)
	}
	tw, err := NewTriggerWorker(w.host, ex)
	if err != nil {
		t.Fatal(err)
	}
	return &dtrigWorld{flowWorld: w, exec: ex, tw: tw, op: op}
}

func dtrigFire(op, tenant, target, occ string) *river.Job[TriggerFireArgs] {
	return &river.Job[TriggerFireArgs]{Args: TriggerFireArgs{
		TriggerID: op, Source: "schedule", Tenant: tenant, Target: target, Occurrence: occ}}
}

// TestScheduleToFlow: schedule fire → StartDetached → FlowArgs on
// the flows queue + intake; occurrence domination holds for D
// (replay converges, divergent conflicts cancel).
func TestScheduleToFlow(t *testing.T) {
	w := newDTrigWorld(t, "t.dtsched")
	ctx := context.Background()
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:sch1", "op:t.dtsched", "start"); err != nil {
		t.Fatal(err)
	}
	bindWorkers := river.NewWorkers()
	river.AddWorker(bindWorkers, w.tw)
	bindClient, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues: map[string]river.QueueConfig{"default": {MaxWorkers: 1}}, Workers: bindWorkers})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindSchedule(w.host, bindClient, "sch1", "ten1", "t.dtsched",
		river.PeriodicInterval(time.Hour), func(occ string) (any, error) {
			return flowIn{ID: "w-" + occ}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if err := w.tw.Work(ctx, dtrigFire("sch1", "ten1", "t.dtsched", "fire-1")); err != nil {
		t.Fatalf("fire: %v", err)
	}
	var queue, key string
	if err := w.pool.QueryRow(ctx, `SELECT queue FROM river_job
WHERE kind = 'miniapp.flow'`).Scan(&queue); err != nil {
		t.Fatalf("no flow job: %v", err)
	}
	if queue != "flows" {
		t.Fatalf("queue = %q, want flows", queue)
	}
	if err := w.pool.QueryRow(ctx, `SELECT logical_key FROM miniapp_job_intake
WHERE tenant_id = 'ten1' AND operation = 't.dtsched'`).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "src:schedule:sch1:occh:") {
		t.Fatalf("key = %q (occurrence must dominate)", key)
	}
	// Replay converges (same occurrence, same input → same job).
	if err := w.tw.Work(ctx, dtrigFire("sch1", "ten1", "t.dtsched", "fire-1")); err != nil {
		t.Fatalf("replay: %v", err)
	}
	var jobs int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind = 'miniapp.flow'`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 1 {
		t.Fatalf("flow jobs = %d, want 1 (converge)", jobs)
	}
	// The started execution runs to completion (worker Create
	// + drive path proven D-01; worker-equivalent here).
	if err := w.rt.Create(ctx, "ten1", "t.dtsched", key, []byte(`{"id":"w-fire-1"}`)); err != nil {
		t.Fatal(err)
	}
	if err := driveFlow(t, w.host, "ten1", key); err != nil {
		t.Fatalf("drive: %v", err)
	}
	var st string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM durable_workflows
WHERE tenant_id = 'ten1' AND id = $1`, key).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "completed" {
		t.Fatalf("status = %s", st)
	}
}

// TestWebhookToFlowBearer: bearer webhook onto a Flow target
// (202 + ref; replay converges; conflict → 409; revoked → 403;
// bad token → 401).
func TestWebhookToFlowBearer(t *testing.T) {
	w := newDTrigWorld(t, "t.dtweb")
	ctx := context.Background()
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:hook1", "op:t.dtweb", "start"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := HandleWebhook(mux, "POST /hook", w.host, w.exec, WebhookConfig{
		HookID: "hook1", Tenant: "ten1", Target: "t.dtweb",
		Tokens: map[string]bool{"tok-live": true}, Header: "X-Occ",
	}); err != nil {
		t.Fatal(err)
	}
	post := func(tok, occ, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/hook", bytes.NewReader([]byte(body)))
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		if occ != "" {
			req.Header.Set("X-Occ", occ)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	rec := post("tok-live", "d1", `{"id":"w1"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("code = %d (%s)", rec.Code, rec.Body.String())
	}
	var got struct {
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !strings.HasPrefix(got.Ref, "v1:") {
		t.Fatalf("ref = %q", rec.Body.String())
	}
	// Replay converges (same ref).
	rec2 := post("tok-live", "d1", `{"id":"w1"}`)
	if rec2.Code != http.StatusAccepted {
		t.Fatalf("replay code = %d", rec2.Code)
	}
	var got2 struct {
		Ref string `json:"ref"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &got2)
	if got2.Ref != got.Ref {
		t.Fatalf("refs %q vs %q (must converge)", got.Ref, got2.Ref)
	}
	// Divergent body, same occurrence → 409.
	if rec := post("tok-live", "d1", `{"id":"other"}`); rec.Code != http.StatusConflict {
		t.Fatalf("conflict code = %d", rec.Code)
	}
	// Bad token → 401; revoked trigger → 403.
	if rec := post("nope", "d2", `{"id":"w2"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token code = %d", rec.Code)
	}
	if err := grants.Revoke(ctx, "ten1", "trigger:hook1", "op:t.dtweb", "start"); err != nil {
		t.Fatal(err)
	}
	if rec := post("tok-live", "d3", `{"id":"w3"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("revoked code = %d", rec.Code)
	}
}

// TestWebhookHMAC: provider-signature callbacks (plain +
// timestamped), tamper/stale rejection, ambiguous-auth bind
// refusal.
func TestWebhookHMAC(t *testing.T) {
	w := newDTrigWorld(t, "t.dthmac")
	ctx := context.Background()
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:ph", "op:t.dthmac", "start"); err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:th", "op:t.dthmac", "start"); err != nil {
		t.Fatal(err)
	}
	secret := []byte("provider-secret")
	signPlain := func(payload []byte) string {
		m := hmac.New(sha256.New, secret)
		m.Write(payload)
		return "sha256=" + hex.EncodeToString(m.Sum(nil))
	}
	fixed := time.Unix(1_700_000_000, 0)
	signTs := func(ts int64, payload []byte) string {
		m := hmac.New(sha256.New, secret)
		m.Write([]byte(fmt.Sprintf("%d.%s", ts, payload)))
		return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(m.Sum(nil)))
	}
	mux := http.NewServeMux()
	if err := HandleWebhook(mux, "POST /plain", w.host, w.exec, WebhookConfig{
		HookID: "ph", Tenant: "ten1", Target: "t.dthmac",
		HMAC:   &HMACConfig{Secret: secret, Header: "X-Sig", Scheme: "plain"},
		Header: "X-Occ",
	}); err != nil {
		t.Fatal(err)
	}
	if err := HandleWebhook(mux, "POST /ts", w.host, w.exec, WebhookConfig{
		HookID: "th", Tenant: "ten1", Target: "t.dthmac",
		HMAC: &HMACConfig{Secret: secret, Header: "X-Sig", Scheme: "timestamped",
			Now: func() time.Time { return fixed }, Tolerance: 5 * time.Minute},
		Header: "X-Occ",
	}); err != nil {
		t.Fatal(err)
	}
	post := func(path, sig, occ, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte(body)))
		req.Header.Set("X-Sig", sig)
		req.Header.Set("X-Occ", occ)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	// Plain accept + tamper reject.
	if rec := post("/plain", signPlain([]byte(`{"id":"p1"}`)), "p1", `{"id":"p1"}`); rec.Code != http.StatusAccepted {
		t.Fatalf("plain code = %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := post("/plain", signPlain([]byte(`{"id":"p1"}`)), "p2", `{"id":"p2-x"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tamper code = %d (want 401)", rec.Code)
	}
	// Timestamped accept + stale reject.
	if rec := post("/ts", signTs(fixed.Unix(), []byte(`{"id":"s1"}`)), "s1", `{"id":"s1"}`); rec.Code != http.StatusAccepted {
		t.Fatalf("ts code = %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := post("/ts", signTs(fixed.Unix()-3600, []byte(`{"id":"s2"}`)), "s2", `{"id":"s2"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("stale code = %d (want 401)", rec.Code)
	}
	// Ambiguous auth (both arms) refused at bind; neither refused.
	bad := WebhookConfig{HookID: "x", Tenant: "ten1", Target: "t.dthmac",
		Tokens: map[string]bool{"t": true},
		HMAC:   &HMACConfig{Secret: secret, Header: "X-Sig", Scheme: "plain"},
		Header: "X-Occ"}
	if err := HandleWebhook(http.NewServeMux(), "POST /x", w.host, w.exec, bad); err == nil {
		t.Fatal("both-arms bind ACCEPTED")
	} else if !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("err = %v", err)
	}
	bad.Tokens = nil
	bad.HMAC = nil
	if err := HandleWebhook(http.NewServeMux(), "POST /x", w.host, w.exec, bad); err == nil {
		t.Fatal("no-arm bind ACCEPTED")
	}
}
