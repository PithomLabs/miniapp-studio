package operator

// PH4-03 report tests: deterministic golden over a fixture Evidence record,
// hostile strings sanitized at the render boundary, and the absent record
// never rendered as success.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func reportFixture() *Evidence {
	t1 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 20, 10, 5, 0, 0, time.UTC)
	return &Evidence{
		Operation: OperationEvidence{Tenant: "t1", Operation: "fx.order", LogicalKey: "k1",
			ExecRef: "v1:abc", Class: "async(job/flow)", InitiatedBy: "u1",
			InputFingerprint: "sha256:in", PinnedVersion: 2, DefinitionFP: "sha256:def",
			CreatedAt: &t1},
		Verdict: EvidenceCompleted,
		Flow: &FlowEvidence{WorkflowID: "k1", Kind: "fx.order", Version: "facade/2",
			Status: "completed", NextStep: 3, Attempts: 2, Fence: 7, WaitChannel: "sig.approve",
			CreatedAt: t1, UpdatedAt: t2,
			Steps:         []StepEvidence{{Name: "s1", Status: "completed", Attempts: 1, Bytes: 12}},
			Signals:       map[string]int{"sig.x": 2},
			Expiries:      []string{"sig.timer"},
			Adoptions:     []string{"v1→v2 by op at 2026-12-20T10:01:00Z"},
			CorrelationID: "t1/fx.order/k1"},
		Events: []EventEvidence{{Source: "kernel", ID: "1", At: t2, Actor: "u1",
			Action: "effect.decided", Outcome: "ok", Object: "obj",
			Correlation: "t1/fx.order/e1/attempt-1", Provenance: "kernel/minirun",
			Details: map[string]string{"op": "e1", "outcome": "CONFIRMED"}}},
		Decisions: []DecisionEvidence{{EffectID: "e1", Attempt: 1, Principal: "u1",
			GrantVersion: 3, RequestDigest: "sha256:req", CreatedAt: t2}},
		Approvals: ApprovalEvidence{
			Flow: []FlowApprovalEvidence{{Signal: "sig.approve", SubjectID: "subj",
				SubjectRevision: 4, Digest: "sha256:v", RequestedBy: "u1", BoundAt: t1,
				AcceptedAt: &t2, AcceptedRevision: ptr(int64(4)), AcceptedDigest: "sha256:v"}},
			ClassA: []ClassAApprovalEvidence{{ApprovalID: "ap1", Principal: "u1",
				SubjectID: "fx.order:k1", Revision: 2, Digest: "sha256:in", Permission: "fx.execute",
				ExpiresAt: t2, CreatedAt: t1}},
			Studio: []StudioApprovalEvidence{}, Reached: false},
		Deliveries: []DeliveryEvidence{{Signal: "sig.approve", EventID: "ev1",
			ValueFP: "fp", Decision: "accepted", DecidedAt: t2}},
		Effects: []EffectEvidence{{Correlation: CorrelationNamespaceOnly, Namespace: "fx.order",
			EffectID: "e1", State: "CONFIRMED", Version: 3, UpdatedAt: t2,
			Attempts: []AttemptEvidence{{Attempt: 1, State: "CONFIRMED", CloseEvidenceBytes: 80,
				CloseEvidenceSHA: "sha256:abc", CreatedAt: t2}},
			Receipts: []ReceiptEvidence{{Attempt: 1, Outcome: "CONFIRMED", Actor: "u1",
				Digest: "sha256:r", At: t2, EvidenceBytes: 90, EvidenceSHA: "sha256:def",
				Enveloped: true, Capability: "fx.order.charge"}}}},
		Revision: RevisionEvidence{OperationVersion: 2,
			EffectVersions:    []EffectRevision{{EffectID: "e1", Version: 3, State: "CONFIRMED"}},
			ApprovalRevisions: []ApprovalRevision{{Kind: "flow", Reference: "sig.approve", Revision: 4, Consumed: true}},
			DurablePointer:    3, DurableAttempts: 2},
		Retries: RetryEvidence{KernelAttempts: 1,
			RiverAttempts:   []RiverAttempt{{ID: 9, Kind: "miniapp.flow", Queue: "flows", State: "completed", Attempts: 1}},
			DurableAttempts: 2},
		Readback: []ReadbackEvidence{{Source: "kernel_receipt", Reference: "fx.order/e1/attempt-1",
			Bytes: 90, SHA256: "sha256:def", Enveloped: true, Capability: "fx.order.charge",
			Correlation: CorrelationNamespaceOnly}},
		Gaps: []string{
			"effects: correlated by (tenant, operation namespace); effect ids are one-way hashes, so the logical-key link requires the deployed definition source",
			"approvals.studio: studio.approval_requests not reachable from this database handle",
		},
	}
}

func TestReportGolden(t *testing.T) {
	got := Report(reportFixture()).String()
	path := filepath.Join("testdata", "report-golden.txt")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden missing (%v); rendered:\n%s", err, got)
	}
	if got != string(want) {
		t.Fatalf("golden mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestReportSanitizesHostileValues(t *testing.T) {
	cases := []struct {
		name      string
		hostile   string
		forbidden string
	}{
		{"aws key", "AKIAIOSFODNN7EXAMPLE", "AKIAIOSFODNN7EXAMPLE"},
		{"stripe key", "sk-live-abcdefghijklmnopqrstuvwx", "sk-live-"},
		{"github token", "ghp_abcdefghijklmnopqrstuvwxyz0123456789", "ghp_"},
		{"slack token", "xoxb-1234567890-abcdefghij", "xoxb-"},
		{"jwt", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U", "eyJhbGciOiJIUzI1NiJ9"},
		{"bearer", "Bearer abcdefghijklmnopqrstuvwxyz012345", "abcdefghijklmnopqrstuvwxyz012345"},
		{"dsn password", "postgres://user:supersecretpw@host:5432/db", "supersecretpw"},
		{"pem key", "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEA\n-----END RSA PRIVATE KEY-----", "MIIEowIBAAKCAQEA"},
		{"terminal controls", "bell\x1b[31m\rcarriage\u202eoverride", "\x1b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := reportFixture()
			ev.Operation.InitiatedBy = "u1 " + tc.hostile
			ev.Flow.WaitChannel = tc.hostile
			ev.Retries.RiverAttempts[0].Error = tc.hostile
			out := Report(ev).String()
			if strings.Contains(out, tc.forbidden) {
				t.Fatalf("hostile %s reached the report:\n%s", tc.name, out)
			}
			if strings.ContainsAny(out, "\x1b\r") || strings.ContainsRune(out, '\u202e') {
				t.Fatalf("terminal control reached the report:\n%q", out)
			}
			if !strings.Contains(out, "u1") {
				t.Fatalf("useful identity was dropped:\n%s", out)
			}
		})
	}
}

func TestReportAbsentIsNotSuccess(t *testing.T) {
	got := Report(nil).String()
	if !strings.Contains(got, "absent") || strings.Contains(got, "completed") {
		t.Fatalf("absent record rendered as: %q", got)
	}
}

func TestReportDeterministic(t *testing.T) {
	a := Report(reportFixture()).String()
	b := Report(reportFixture()).String()
	if a != b {
		t.Fatal("report is not deterministic")
	}
}
