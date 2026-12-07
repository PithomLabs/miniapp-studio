package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubAuditService struct {
	calls int
	last  string
	limit int
	out   AuditEvents
	err   error
}

func (s *stubAuditService) AuditEvents(_ context.Context, tenant, projectID string, limit int, cursor string) (AuditEvents, error) {
	s.calls++
	s.last = projectID + "/" + cursor
	s.limit = limit
	if s.err != nil {
		return AuditEvents{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.out, nil
}

func boundAuditAdapter(t *testing.T, p Principal, svc *stubAuditService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetAuditService(svc)
	return a
}

func TestAuditEventsWire(t *testing.T) {
	for _, princ := range []Principal{testPrincipal(), workerPrincipal(), ownerPrincipal()} {
		svc := &stubAuditService{out: AuditEvents{
			Events:     []AuditEvent{{Seq: 9, At: "2026-12-07T00:00:00Z", Tool: "intent.submit", Action: "invoke", Outcome: "submitted", Detail: "{}"}},
			NextCursor: "9",
		}}
		res := callTool(t, boundAuditAdapter(t, princ, svc), ToolAuditEvents, map[string]any{"project_id": "p1"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.calls != 1 || svc.last != "p1/" || svc.limit != 50 {
			t.Fatalf("%s: calls=%d last=%q limit=%d (want default 50)", princ.Class, svc.calls, svc.last, svc.limit)
		}
		if !strings.Contains(resultText(t, res), "intent.submit") {
			t.Fatalf("%s: events missing: %s", princ.Class, resultText(t, res))
		}
	}
}

func TestAuditEventsDenials(t *testing.T) {
	bad := []map[string]any{
		{},
		{"project_id": "p1", "limit": 101},
		{"project_id": "p1", "limit": -1},
	}
	for i, args := range bad {
		svc := &stubAuditService{}
		res := callTool(t, boundAuditAdapter(t, testPrincipal(), svc), ToolAuditEvents, args)
		if !res.IsError || !strings.Contains(resultText(t, res), "invalid") {
			t.Fatalf("bad[%d]: %v %q, want invalid", i, res.IsError, resultText(t, res))
		}
		if svc.calls != 0 {
			t.Fatalf("bad[%d]: invalid call reached the service", i)
		}
	}
}

func TestAuditEventsUnbound(t *testing.T) {
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, ToolAuditEvents, map[string]any{"project_id": "p1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("got %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestAuditEventsTypedErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&ServiceError{Code: ErrInvalid, Msg: "unknown project"}, "invalid"},
		{errors.New("boom"), "internal"},
	} {
		svc := &stubAuditService{err: tc.err}
		res := callTool(t, boundAuditAdapter(t, testPrincipal(), svc), ToolAuditEvents, map[string]any{"project_id": "p1"})
		if !res.IsError || !strings.Contains(resultText(t, res), tc.want) {
			t.Fatalf("err=%v: got %q, want %q", tc.err, resultText(t, res), tc.want)
		}
	}
}

func TestNewReadsWriteNothing(t *testing.T) {
	inv := &fakeInvoker{result: map[string]any{"ok": true}}
	auditSvc := &stubAuditService{out: AuditEvents{}}
	handoffSvc := &stubHandoffService{pkt: HandoffPacket{DeploymentID: "d1"}}
	a, err := NewAdapter(inv, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetAuditService(auditSvc)
	a.SetHandoffService(handoffSvc)
	r1 := resultText(t, callTool(t, a, ToolAuditEvents, map[string]any{"project_id": "p1"}))
	r2 := resultText(t, callTool(t, a, ToolAuditEvents, map[string]any{"project_id": "p1"}))
	if r1 != r2 {
		t.Fatal("audit_events not repeatable")
	}
	_ = resultText(t, callTool(t, a, ToolHandoffGet, map[string]any{"deployment_id": "d1"}))
	if inv.calls != 0 {
		t.Fatalf("invoker calls = %d, want 0 (reads must not dispatch)", inv.calls)
	}
}
