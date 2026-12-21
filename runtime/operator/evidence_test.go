package operator

// PH4-01/PH4-02 evidence record tests: the record is a read model over
// existing rows, its disclosure surface is a structural allowlist, and an
// end-to-end seeded operation is reconstructable without emitting payloads.
// The DB leg needs TEST_MINIAPP_DATABASE_URL (Docker PG18).

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// --- structural allowlist -------------------------------------------------

func operatorStructTypes(root reflect.Type) map[reflect.Type]bool {
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Map {
			walk(typ.Elem())
			return
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		if typ.PkgPath() != reflect.TypeOf(Evidence{}).PkgPath() {
			return // time.Time and other stdlib structs are scalars here
		}
		seen[typ] = true
		for i := 0; i < typ.NumField(); i++ {
			walk(typ.Field(i).Type)
		}
	}
	walk(root)
	return seen
}

// TestReportFieldsAllowlisted: every exported field of every Evidence-graph
// struct is listed, and the allowlist carries no stale entries.
func TestReportFieldsAllowlisted(t *testing.T) {
	types := operatorStructTypes(reflect.TypeOf(Evidence{}))
	if len(types) < 15 {
		t.Fatalf("walked %d structs; expected the full graph", len(types))
	}
	for typ := range types {
		want := reportFields[typ.Name()]
		if want == nil {
			t.Fatalf("%s missing from reportFields", typ.Name())
		}
		allowed := map[string]bool{}
		for _, name := range want {
			allowed[name] = true
		}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if !f.IsExported() {
				continue
			}
			if !allowed[f.Name] {
				t.Errorf("%s.%s not in the disclosure allowlist", typ.Name(), f.Name)
			}
		}
		if typ.NumField() != len(want) {
			t.Errorf("%s has %d fields but %d allowlisted entries", typ.Name(), typ.NumField(), len(want))
		}
	}
	for name := range reportFields {
		found := false
		for typ := range types {
			if typ.Name() == name {
				found = true
			}
		}
		if !found {
			t.Errorf("stale allowlist entry %q", name)
		}
	}
}

// TestEvidenceGraphCarriesNoPayloadTypes: no raw bytes, raw JSON, interface
// or open map may appear in the record; only allowlisted string maps and
// integer count maps are admitted.
func TestEvidenceGraphCarriesNoPayloadTypes(t *testing.T) {
	for typ := range operatorStructTypes(reflect.TypeOf(Evidence{})) {
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			ft := f.Type
			for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
				ft = ft.Elem()
			}
			switch {
			case ft.Kind() == reflect.Interface:
				t.Errorf("%s.%s is %s (payload-capable)", typ.Name(), f.Name, f.Type)
			case ft.Kind() == reflect.Map && (ft.Elem().Kind() == reflect.Interface || ft.Elem().Kind() == reflect.Map):
				t.Errorf("%s.%s is an open map %s", typ.Name(), f.Name, f.Type)
			case f.Type == reflect.TypeOf(json.RawMessage{}):
				t.Errorf("%s.%s is raw JSON", typ.Name(), f.Name)
			}
		}
	}
}

// --- sanitization ---------------------------------------------------------

func TestSafeHelpersRedactAndSanitize(t *testing.T) {
	hostile := "sk-live-abcdefghijklmnopqrstuvwx\u001b[31m\r\nnext\u202e"
	for name, got := range map[string]string{"line": safeLine(hostile), "text": safeText(hostile)} {
		if strings.Contains(got, "sk-live-") {
			t.Errorf("%s leaked the credential: %q", name, got)
		}
		if strings.ContainsAny(got, "\x1b\r") || strings.ContainsRune(got, '\u202e') {
			t.Errorf("%s kept terminal controls: %q", name, got)
		}
	}
	if got := safeLine("plain-name"); got != "plain-name" {
		t.Errorf("clean value rewritten: %q", got)
	}
}

func TestAllowDetailsWithholdsUnlistedKeys(t *testing.T) {
	raw := `{"op":"fx-1","outcome":"CONFIRMED","http_calls":"2","tenant":"t-evil","payload":"SECRET"}`
	got := allowDetails(raw)
	if got["op"] != "fx-1" || got["outcome"] != "CONFIRMED" || got["http_calls"] != "2" {
		t.Fatalf("allowlisted details = %v", got)
	}
	if _, ok := got["tenant"]; ok {
		t.Fatal("unlisted tenant detail emitted")
	}
	if _, ok := got["payload"]; ok {
		t.Fatal("unlisted payload detail emitted")
	}
}

func TestSummarizeEvidenceJSONFindsEnvelope(t *testing.T) {
	env := "\x1fFxEnv1\n" + `{"cap":"fx.test","schema":{"version":"json/v1","root":{"kind":"string"}},"data":{"private":"CANARY"}}`
	raw, _ := json.Marshal(map[string]string{"evidence": env})
	enveloped, capID, fp := summarizeEvidenceJSON(string(raw))
	if !enveloped || capID != "fx.test" || fp == "" {
		t.Fatalf("summary = %v %q %q", enveloped, capID, fp)
	}
	if strings.Contains(string(raw), "CANARY") && strings.Contains(capID+fp, "CANARY") {
		t.Fatal("payload leaked into the summary")
	}
	if enveloped, _, _ := summarizeEvidenceJSON(`{"evidence":"raw payload"}`); enveloped {
		t.Fatal("legacy raw evidence claimed as framed")
	}
}

// --- verdict vocabulary ---------------------------------------------------

func TestEvidenceVerdictsStayDistinct(t *testing.T) {
	base := func() *Evidence {
		return &Evidence{Operation: OperationEvidence{Class: "async(job/flow)"},
			Approvals: ApprovalEvidence{}, Effects: []EffectEvidence{}, Events: []EventEvidence{}}
	}
	cases := []struct {
		name string
		mut  func(*Evidence)
		want string
	}{
		{"absent", func(e *Evidence) { e.Operation.Class = "pending-unknown" }, EvidenceAbsent},
		{"incomplete", func(e *Evidence) {
			e.Flow = &FlowEvidence{Status: "waiting"}
		}, EvidenceIncomplete},
		{"completed", func(e *Evidence) {
			e.Flow = &FlowEvidence{Status: "completed"}
		}, EvidenceCompleted},
		{"failed", func(e *Evidence) {
			e.Flow = &FlowEvidence{Status: "failed"}
		}, EvidenceFailed},
		{"unknown", func(e *Evidence) {
			e.Flow = &FlowEvidence{Status: "completed"}
			e.Effects = []EffectEvidence{{State: "UNKNOWN"}}
		}, EvidenceUnknown},
		{"denied", func(e *Evidence) {
			e.Events = []EventEvidence{{Outcome: "denied"}}
		}, EvidenceDenied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := base()
			tc.mut(ev)
			if got := evidenceVerdict(ev); got != tc.want {
				t.Fatalf("verdict = %q, want %q", got, tc.want)
			}
		})
	}
}

// --- DB end-to-end --------------------------------------------------------

// TestEvidenceReconstructsOperation seeds a consequential Flow operation
// across the existing stores and reconstructs it from the record, proving
// correlation and sanitization together.
func TestEvidenceReconstructsOperation(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	tenant, op, key := "t-ev", "fx.order", "k1"
	seedExec(t, w, tenant, op, key, "v1:ref-ev", true, "completed")
	seedJob(t, w, "miniapp.flow", tenant, op, key, "completed")

	effectID := "effect-abc"
	env := "\x1fFxEnv1\n" + `{"cap":"fx.order.charge","schema":{"version":"json/v1","root":{"kind":"string"}},"data":{"private":"CANARY-PAYLOAD"}}`
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.pool.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`INSERT INTO kernel_effects (tenant, namespace, op, state, version)
VALUES ($1,$2,$3,'CONFIRMED',3)`, tenant, op, effectID)
	mustExec(`INSERT INTO kernel_attempts (tenant, namespace, op, attempt, state, open_evidence, close_evidence)
VALUES ($1,$2,$3,1,'CONFIRMED','open',$4)`, tenant, op, effectID, env)
	receipt, _ := json.Marshal(map[string]string{"evidence": env})
	mustExec(`INSERT INTO kernel_receipts (tenant, namespace, op, attempt, outcome, evidence, actor, digest)
VALUES ($1,$2,$3,1,'CONFIRMED',$4,'u1','sha256:r')`, tenant, op, effectID, string(receipt))
	mustExec(`INSERT INTO kernel_audit_events (tenant, actor, action, outcome, details, object, correlation_id, provenance, digest)
VALUES ($1,'u1','effect.decided','ok','{"op":"`+effectID+`","outcome":"CONFIRMED","http_calls":"1","payload":"CANARY-AUDIT"}',
'obj','`+tenant+`/`+op+`/`+effectID+`/attempt-1','kernel/minirun','sha256:a')`, tenant)
	mustExec(`INSERT INTO miniapp_effect_attempt_authz (tenant, namespace, op_key, attempt, principal, version, request_digest, legacy)
VALUES ($1,$2,$3,1,'u1',2,'sha256:req',false)`, tenant, op, effectID)
	mustExec(`INSERT INTO miniapp_approval_bindings (tenant_id, flow_key, signal, subject_id, subject_revision, digest, view_json, requested_by)
VALUES ($1,$2,'sig.approve','subj',4,'sha256:view','{}','u1')`, tenant, key)
	mustExec(`INSERT INTO miniapp_approval_accepts (tenant_id, flow_key, signal, subject_id, subject_revision, digest, subject_table, subject_key)
VALUES ($1,$2,'sig.approve','subj',4,'sha256:view','tbl','{}')`, tenant, key)
	mustExec(`INSERT INTO miniapp_approval_records (tenant_id, approval_id, principal, subject_id, revision, digest, permission, consumed_at, expires_at)
VALUES ($1,'ap-1','u1',$2,2,'sha256:in','fx.execute',now(),now()+interval '1 hour')`, tenant, op+":"+key)
	mustExec(`INSERT INTO miniapp_delivery_identities (tenant_id, flow_key, signal, event_id, value_fp, decision)
VALUES ($1,$2,'sig.approve','ev-1','fp','accepted')`, tenant, key)
	mustExec(`INSERT INTO durable_steps (tenant_id, workflow_id, name, status, result, attempts)
VALUES ($1,$2,'step-1','completed','{"private":"CANARY-STEP"}',2)`, tenant, key)

	ev, err := w.op.Evidence(ctx, "op-alice", tenant, op+"/"+key)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Verdict != EvidenceCompleted {
		t.Fatalf("verdict = %q, want completed", ev.Verdict)
	}
	if ev.Operation.Tenant != tenant || ev.Operation.Operation != op || ev.Operation.LogicalKey != key ||
		ev.Operation.ExecRef != "v1:ref-ev" || ev.Operation.PinnedVersion != 1 {
		t.Fatalf("operation = %+v", ev.Operation)
	}
	if ev.Flow == nil || ev.Flow.Status != "completed" || len(ev.Flow.Steps) != 1 || ev.Flow.Steps[0].Bytes == 0 {
		t.Fatalf("flow = %+v", ev.Flow)
	}
	if len(ev.Effects) != 1 || ev.Effects[0].EffectID != effectID ||
		ev.Effects[0].Correlation != CorrelationNamespaceOnly {
		t.Fatalf("effects = %+v", ev.Effects)
	}
	if len(ev.Effects[0].Attempts) != 1 || len(ev.Effects[0].Receipts) != 1 {
		t.Fatalf("journal = %+v", ev.Effects[0])
	}
	if !ev.Effects[0].Receipts[0].Enveloped || ev.Effects[0].Receipts[0].Capability != "fx.order.charge" {
		t.Fatalf("receipt summary = %+v", ev.Effects[0].Receipts[0])
	}
	if len(ev.Decisions) == 0 { // may come from authz rows appended by the effect collector
		t.Fatal("no decisions captured")
	}
	if len(ev.Approvals.Flow) != 1 || ev.Approvals.Flow[0].AcceptedAt == nil ||
		len(ev.Approvals.ClassA) != 1 || ev.Approvals.ClassA[0].ApprovalID != "ap-1" {
		t.Fatalf("approvals = %+v", ev.Approvals)
	}
	if len(ev.Deliveries) != 1 || ev.Deliveries[0].EventID != "ev-1" {
		t.Fatalf("deliveries = %+v", ev.Deliveries)
	}
	if len(ev.Readback) == 0 {
		t.Fatal("no readback summaries")
	}
	if ev.Revision.OperationVersion != 1 || len(ev.Revision.EffectVersions) != 1 ||
		len(ev.Revision.ApprovalRevisions) != 2 || ev.Revision.DurableAttempts != 0 {
		t.Fatalf("revision = %+v", ev.Revision)
	}
	joined := strings.Join(ev.Gaps, "|")
	if !strings.Contains(joined, "namespace") || !strings.Contains(joined, "app.audit_events") ||
		!strings.Contains(joined, "studio.approval_requests") {
		t.Fatalf("gaps = %v", ev.Gaps)
	}

	// Disclosure: no payload canary reaches the marshaled record or the
	// rendered report.
	raw, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	report := Report(ev).String()
	for _, want := range []string{
		"operation t-ev/fx.order/k1", "flow k1 status=completed",
		"decision effect=effect-abc", "approval.flow signal=sig.approve",
		"approval.class-a id=ap-1", "effect effect-abc", "revision operation=1",
		"readback kernel_receipt", "gaps ",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report lacks %q:\n%s", want, report)
		}
	}
	for _, canary := range []string{"CANARY-PAYLOAD", "CANARY-AUDIT", "CANARY-STEP"} {
		if strings.Contains(string(raw), canary) || strings.Contains(report, canary) {
			t.Fatalf("evidence leaked %s (json=%v report=%v)", canary,
				strings.Contains(string(raw), canary), strings.Contains(report, canary))
		}
	}

	// Tenant isolation: the same locator under another tenant is unknown.
	if _, err := w.op.Evidence(ctx, "op-alice", "t-other", op+"/"+key); err == nil {
		t.Fatal("cross-tenant evidence resolved")
	}
	// Role authorization is required.
	if _, err := w.op.Evidence(ctx, "op-bob", tenant, op+"/"+key); err == nil {
		t.Fatal("unauthorized actor read evidence")
	}
}

// TestEvidenceAddressesClassA: Class A commands write no intake row; the
// record still addresses them by (tenant, operation, logical key).
func TestEvidenceAddressesClassA(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	tenant, op, key := "t-ev-a", "cmd.pay", "k2"
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_command_results
(tenant_id, operation, logical_key, input_fingerprint, result) VALUES ($1,$2,$3,'fp-in','{"ok":true}')`,
		tenant, op, key); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `INSERT INTO miniapp_approval_records
(tenant_id, approval_id, principal, subject_id, revision, digest, permission, consumed_at, expires_at)
VALUES ($1,'ap-a','u1',$2,1,'sha256:in','pay',now(),now()+interval '1 hour')`, tenant, op+":"+key); err != nil {
		t.Fatal(err)
	}
	ev, err := w.op.Evidence(ctx, "op-alice", tenant, op+"/"+key)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Operation.Class != "A(command)" || ev.Operation.Status != "recorded" || ev.Verdict != EvidenceCompleted {
		t.Fatalf("class A evidence = %+v verdict=%q", ev.Operation, ev.Verdict)
	}
	if len(ev.Approvals.ClassA) != 1 || ev.Approvals.ClassA[0].ConsumedAt == nil {
		t.Fatalf("class A approval = %+v", ev.Approvals.ClassA)
	}
	if ev.Flow != nil {
		t.Fatalf("class A has a durable flow: %+v", ev.Flow)
	}
}

// TestEvidenceSnapshotIsReadOnly: the collector never mutates rows.
func TestEvidenceSnapshotIsReadOnly(t *testing.T) {
	w := newOpWorld(t)
	ctx := context.Background()
	tenant, op, key := "t-ev-ro", "fx.ro", "k3"
	seedExec(t, w, tenant, op, key, "", false, "")
	counts := func() map[string]int {
		t.Helper()
		out := map[string]int{}
		for _, tbl := range []string{"kernel_effects", "kernel_attempts", "kernel_receipts",
			"durable_workflows", "durable_steps", "miniapp_approval_records", "miniapp_approval_bindings"} {
			var n int
			if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM `+tbl).Scan(&n); err != nil {
				t.Fatal(err)
			}
			out[tbl] = n
		}
		return out
	}
	beforeCounts := counts()
	before, err := w.op.Evidence(ctx, "op-alice", tenant, op+"/"+key)
	if err != nil {
		t.Fatal(err)
	}
	after, err := w.op.Evidence(ctx, "op-alice", tenant, op+"/"+key)
	if err != nil {
		t.Fatal(err)
	}
	if afterCounts := counts(); fmt.Sprint(afterCounts) != fmt.Sprint(beforeCounts) {
		t.Fatalf("collector mutated business tables: before %v after %v", beforeCounts, afterCounts)
	}
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	if string(b) != string(a) {
		t.Fatalf("record is not deterministic:\n%s\n%s", b, a)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_audit_events WHERE action = 'op.evidence'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("operator audit rows = %d, want 2 (one per read)", n)
	}
}
