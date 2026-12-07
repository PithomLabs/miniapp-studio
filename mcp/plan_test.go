package mcp

import (
	"context"
	"strings"
	"testing"
)

type stubPlanService struct {
	submitCalls  int
	summaryCalls int
	last         PlanSubmission
	rec          PlanReceipt
	summary      string
	err          error
}

func (s *stubPlanService) SubmitPlan(_ context.Context, tenant string, sub PlanSubmission) (PlanReceipt, error) {
	s.submitCalls++
	s.last = sub
	if s.err != nil {
		return PlanReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func (s *stubPlanService) PlanSummary(_ context.Context, tenant, planID string, version int64) (string, error) {
	s.summaryCalls++
	if s.err != nil {
		return "", s.err
	}
	if tenant == "" || planID == "" {
		panic("empty tenant/plan reached the service")
	}
	return s.summary, nil
}

func planArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"intent_id":       "i1",
		"intent_version":  1,
		"plan_markdown":   "# Plan\n",
		"classes":         []any{"A"},
		"capabilities":    []any{"blob.read"},
		"budget_ask":      500,
	}
}

func boundPlanAdapter(t *testing.T, p Principal, svc *stubPlanService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetPlanService(svc)
	return a
}

func TestPlanSubmitWire(t *testing.T) {
	for _, princ := range []Principal{ownerPrincipal(), workerPrincipal()} {
		svc := &stubPlanService{rec: PlanReceipt{ID: "pl1", Version: 1, Digest: strings.Repeat("b", 64), State: "proposed", Summary: "Plan pl1 v1"}}
		res := callTool(t, boundPlanAdapter(t, princ, svc), ToolPlanSubmit, planArgs())
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.submitCalls != 1 {
			t.Fatalf("%s: service calls = %d", princ.Class, svc.submitCalls)
		}
		if svc.last.IntentID != "i1" || svc.last.IntentVersion != 1 {
			t.Fatalf("%s: submission = %+v", princ.Class, svc.last)
		}
		if svc.last.AuthorityKind != princ.Class {
			t.Fatalf("%s: authority = %q", princ.Class, svc.last.AuthorityKind)
		}
		if svc.last.BudgetAsk == nil || *svc.last.BudgetAsk != 500 {
			t.Fatalf("%s: budget ask = %+v", princ.Class, svc.last.BudgetAsk)
		}
	}
}

func TestPlanSubmitDenials(t *testing.T) {
	svc := &stubPlanService{}
	res := callTool(t, boundPlanAdapter(t, testPrincipal(), svc), ToolPlanSubmit, planArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
		t.Fatalf("tenant-read: %v %q, want denied", res.IsError, resultText(t, res))
	}
	if svc.submitCalls != 0 {
		t.Fatal("denied call reached the service")
	}
	badKey := planArgs()
	badKey["idempotency_key"] = "nope"
	badClass := planArgs()
	badClass["classes"] = []any{"C"}
	badVer := planArgs()
	badVer["intent_version"] = 0
	for i, args := range []map[string]any{badKey, badClass, badVer} {
		svc := &stubPlanService{}
		res := callTool(t, boundPlanAdapter(t, ownerPrincipal(), svc), ToolPlanSubmit, args)
		if !res.IsError {
			t.Fatalf("bad[%d] accepted", i)
		}
		if svc.submitCalls != 0 {
			t.Fatalf("bad[%d] reached the service", i)
		}
	}
	a, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolPlanSubmit, planArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestPlanSummaryWire(t *testing.T) {
	// Read: every validated class may read.
	for _, princ := range []Principal{testPrincipal(), ownerPrincipal(), workerPrincipal()} {
		svc := &stubPlanService{summary: "Plan pl1 v1 for intent i1"}
		res := callTool(t, boundPlanAdapter(t, princ, svc), ToolPlanSummary, map[string]any{"plan_id": "pl1"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.summaryCalls != 1 {
			t.Fatalf("%s: summary calls = %d", princ.Class, svc.summaryCalls)
		}
	}
	svc := &stubPlanService{}
	res := callTool(t, boundPlanAdapter(t, testPrincipal(), svc), ToolPlanSummary, map[string]any{})
	if !res.IsError {
		t.Fatal("empty plan_id accepted")
	}
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolPlanSummary, map[string]any{"plan_id": "pl1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}
