package mcp

// PH3-07 adapter budget gate tests.

import (
	"context"
	"errors"
	"testing"

	"github.com/PithomLabs/miniapp-studio/tools"
)

type recordingGate struct {
	tenants []string
	calls   [][]BudgetDimension
	err     error
}

func (g *recordingGate) Consume(_ context.Context, tenant string, dims ...BudgetDimension) error {
	g.tenants = append(g.tenants, tenant)
	g.calls = append(g.calls, append([]BudgetDimension{}, dims...))
	return g.err
}

type fakeBudgetService struct{ called int }

func (f *fakeBudgetService) BudgetStatus(context.Context, string, string) (BudgetStatusData, error) {
	f.called++
	return BudgetStatusData{}, nil
}

func TestAgentBudgetGateChargesTurnAndTool(t *testing.T) {
	a, _ := matrixAdapter(t, &scriptInvoker{}, workerPrincipal())
	g := &recordingGate{}
	a.SetBudgetGate(g)
	res := callTool(t, a, ToolFrameworkGet, map[string]any{})
	if res.IsError {
		t.Fatalf("budgeted read refused: %q", resultText(t, res))
	}
	if len(g.calls) != 1 || len(g.calls[0]) != 2 ||
		g.calls[0][0] != BudgetTurn || g.calls[0][1] != BudgetToolCall {
		t.Fatalf("charged %v, want [turn tool_call]", g.calls)
	}
}

func TestAgentBudgetGatePeerDimension(t *testing.T) {
	dims := budgetDimsFor(ToolKinds[ToolPlanSubmit])
	want := map[BudgetDimension]bool{BudgetTurn: true, BudgetToolCall: true, BudgetPeerCall: true}
	if len(dims) != len(want) {
		t.Fatalf("command dims = %v", dims)
	}
	for _, d := range dims {
		if !want[d] {
			t.Fatalf("unexpected command dimension %q", d)
		}
	}
	for _, kind := range ToolKinds {
		for _, d := range budgetDimsFor(kind) {
			if d == BudgetFanout {
				t.Fatalf("MCP boundary charges fan-out")
			}
		}
	}
}

// TestAgentBudgetGateChargesEveryDispatchPath pins that the one registration
// wrapper charges canonical reads, canonical agent commands and framework
// tools exactly once, with the peer dimension only for commands.
func TestAgentBudgetGateChargesEveryDispatchPath(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		want []BudgetDimension
	}{
		{ToolFrameworkGet, map[string]any{}, []BudgetDimension{BudgetTurn, BudgetToolCall}},
		{"build_status", map[string]any{"build_id": "b1"}, []BudgetDimension{BudgetTurn, BudgetToolCall}},
		{"agent_claim_next", map[string]any{}, []BudgetDimension{BudgetTurn, BudgetToolCall, BudgetPeerCall}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Scoped reads resolve the caller's assignment scope first.
			inv := &scriptInvoker{results: map[string]map[string]any{
				tools.ToolAgentAssignmentStatus: {"assignments": []any{map[string]any{"build_id": "b1"}}},
			}}
			a, _ := matrixAdapter(t, inv, workerPrincipal())
			g := &recordingGate{}
			a.SetBudgetGate(g)
			res := callTool(t, a, tc.name, tc.args)
			if res.IsError {
				t.Fatalf("%s refused: %q", tc.name, resultText(t, res))
			}
			if len(g.calls) != 1 {
				t.Fatalf("%s charged %d times, want exactly 1", tc.name, len(g.calls))
			}
			if len(g.calls[0]) != len(tc.want) {
				t.Fatalf("%s dims = %v, want %v", tc.name, g.calls[0], tc.want)
			}
			for i := range tc.want {
				if g.calls[0][i] != tc.want[i] {
					t.Fatalf("%s dims = %v, want %v", tc.name, g.calls[0], tc.want)
				}
			}
		})
	}
}

// A client-supplied tenant in the arguments never reaches the gate: the
// charge is always for the authenticated principal's tenant (AM-33).
func TestAgentBudgetGateChargesPrincipalTenant(t *testing.T) {
	a, _ := matrixAdapter(t, &scriptInvoker{}, workerPrincipal())
	g := &recordingGate{}
	a.SetBudgetGate(g)
	_ = callTool(t, a, ToolFrameworkGet, map[string]any{
		"tenant": "t-other", "tenant_id": "t-other", "tenant-id": "t-other",
	})
	if len(g.tenants) != 1 {
		t.Fatalf("gate calls = %d, want exactly 1", len(g.tenants))
	}
	if g.tenants[0] != "t-mcp-a" {
		t.Fatalf("gate charged tenant %q, want the principal's t-mcp-a", g.tenants[0])
	}
}

// A refusal on a canonical agent path must happen before the invoker runs.
func TestAgentBudgetGateDeniesBeforeCanonicalDispatch(t *testing.T) {
	inv := &scriptInvoker{}
	a, _ := matrixAdapter(t, inv, workerPrincipal())
	a.SetBudgetGate(&recordingGate{err: errors.New("envelope exhausted")})
	res := callTool(t, a, "agent_claim_next", map[string]any{})
	if !res.IsError {
		t.Fatalf("exhausted envelope dispatched: %q", resultText(t, res))
	}
	if len(inv.calls) != 0 {
		t.Fatalf("denied call delegated %d canonical calls", len(inv.calls))
	}
}

func TestAgentBudgetGateExhaustedDenies(t *testing.T) {
	a, _ := matrixAdapter(t, &scriptInvoker{}, workerPrincipal())
	a.SetBudgetGate(&recordingGate{err: errors.New("envelope exhausted")})
	res := callTool(t, a, ToolFrameworkGet, map[string]any{})
	if !res.IsError {
		t.Fatalf("exhausted envelope dispatched: %q", resultText(t, res))
	}
	if got := resultText(t, res); got != `{"code":"denied","message":"budget refused"}` {
		t.Fatalf("refusal = %q", got)
	}
}

func TestBudgetStatusNeverConsumes(t *testing.T) {
	a, _ := matrixAdapter(t, &scriptInvoker{}, workerPrincipal())
	g := &recordingGate{}
	a.SetBudgetGate(g)
	fb := &fakeBudgetService{}
	a.SetBudgetService(fb)
	res := callTool(t, a, ToolBudgetStatus, map[string]any{"project_id": "p1"})
	if res.IsError {
		t.Fatalf("budget_status refused: %q", resultText(t, res))
	}
	if fb.called != 1 {
		t.Fatalf("budget service called %d times", fb.called)
	}
	if len(g.calls) != 0 {
		t.Fatalf("budget_status consumed %v (must stay read-only)", g.calls)
	}
}

func TestNonAgentClassesNotCharged(t *testing.T) {
	for _, p := range []Principal{ownerPrincipal(), testPrincipal()} {
		a, _ := matrixAdapter(t, &scriptInvoker{}, p)
		g := &recordingGate{}
		a.SetBudgetGate(g)
		if res := callTool(t, a, ToolFrameworkGet, map[string]any{}); res.IsError {
			t.Fatalf("%s refused: %q", p.Class, resultText(t, res))
		}
		if len(g.calls) != 0 {
			t.Fatalf("%s charged %v", p.Class, g.calls)
		}
	}
}
