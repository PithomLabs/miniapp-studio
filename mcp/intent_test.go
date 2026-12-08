package mcp

import (
	"context"
	"strings"
	"testing"
)

type stubIntentService struct {
	calls int
	last  IntentSubmission
	rec   IntentReceipt
	err   error
}

func (s *stubIntentService) SubmitIntent(_ context.Context, tenant string, sub IntentSubmission) (IntentReceipt, error) {
	s.calls++
	s.last = sub
	if s.err != nil {
		return IntentReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func intentArgs() map[string]any {
	return map[string]any{
		"project_id":         "p1",
		"idempotency_key":    "123e4567-e89b-42d3-a456-426614174000",
		"title":              "Summarize the proposal",
		"narrative_markdown": "One-page brief.",
		"business_context":   map[string]any{"source": "box"},
	}
}

func boundAdapter(t *testing.T, p Principal, svc *stubIntentService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetIntentService(svc)
	return a
}

func TestIntentSubmitWire(t *testing.T) {
	for _, princ := range []Principal{ownerPrincipal(), workerPrincipal()} {
		svc := &stubIntentService{rec: IntentReceipt{ID: "i1", Version: 1, Digest: strings.Repeat("a", 64), State: "submitted"}}
		res := callTool(t, boundAdapter(t, princ, svc), ToolIntentSubmit, intentArgs())
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.calls != 1 {
			t.Fatalf("%s: service calls = %d", princ.Class, svc.calls)
		}
		if svc.last.ProjectID != "p1" || svc.last.Title != "Summarize the proposal" {
			t.Fatalf("%s: submission = %+v", princ.Class, svc.last)
		}
		if svc.last.AuthorityKind != princ.Class {
			t.Fatalf("%s: authority = %q", princ.Class, svc.last.AuthorityKind)
		}
		if !strings.Contains(resultText(t, res), "i1") {
			t.Fatalf("%s: receipt missing id: %s", princ.Class, resultText(t, res))
		}
	}
}

func TestIntentSubmitDenials(t *testing.T) {
	svc := &stubIntentService{}
	res := callTool(t, boundAdapter(t, testPrincipal(), svc), ToolIntentSubmit, intentArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
		t.Fatalf("tenant-read: %v %q, want denied", res.IsError, resultText(t, res))
	}
	if svc.calls != 0 {
		t.Fatal("denied call reached the service")
	}
	// Invalid shapes never reach the service either.
	bad := []map[string]any{
		{"project_id": "p1", "idempotency_key": "not-a-uuid", "title": "t"},
		{"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "title": ""},
		{"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "title": "t", "agent_id": "smuggled"},
	}
	for i, args := range bad {
		svc := &stubIntentService{}
		res := callTool(t, boundAdapter(t, ownerPrincipal(), svc), ToolIntentSubmit, args)
		if !res.IsError {
			t.Fatalf("bad[%d] accepted", i)
		}
		if svc.calls != 0 {
			t.Fatalf("bad[%d] reached the service", i)
		}
	}
	// Unbound service fails closed (unproven, never silent).
	a, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolIntentSubmit, intentArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}
