package mcp

import (
	"context"
	"strings"
	"testing"
)

type stubBudgetService struct {
	calls int
	data  BudgetStatusData
	err   error
}

func (s *stubBudgetService) BudgetStatus(_ context.Context, tenant, projectID string) (BudgetStatusData, error) {
	s.calls++
	if s.err != nil {
		return BudgetStatusData{}, s.err
	}
	if tenant == "" || projectID == "" {
		panic("empty tenant/project reached the service")
	}
	return s.data, nil
}

func TestBudgetStatusWire(t *testing.T) {
	for _, princ := range []Principal{testPrincipal(), ownerPrincipal(), workerPrincipal()} {
		svc := &stubBudgetService{data: BudgetStatusData{
			Envelope: true, Measured: []any{},
			Estimate: map[string]any{"agent_spend_minor": int64(0), "measured": false},
		}}
		a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, princ, NewCatalog(t.TempDir()))
		if err != nil {
			t.Fatal(err)
		}
		a.SetBudgetService(svc)
		res := callTool(t, a, ToolBudgetStatus, map[string]any{"project_id": "p1"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.calls != 1 {
			t.Fatalf("%s: calls = %d", princ.Class, svc.calls)
		}
		if !strings.Contains(resultText(t, res), "estimate") {
			t.Fatalf("%s: missing estimate: %s", princ.Class, resultText(t, res))
		}
	}
	svc := &stubBudgetService{}
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetBudgetService(svc)
	res := callTool(t, a, ToolBudgetStatus, map[string]any{})
	if !res.IsError {
		t.Fatal("empty project_id accepted")
	}
	a2, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a2, ToolBudgetStatus, map[string]any{"project_id": "p1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}
