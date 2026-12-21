package server

// PH3-07: the adapter vocabulary maps onto the one envelope definition in
// orch; an unknown dimension must refuse, never fall through.

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
)

func TestEnvelopeDimensionMapping(t *testing.T) {
	want := map[mcp.BudgetDimension]orch.EnvelopeDimension{
		mcp.BudgetTurn:     orch.DimTurns,
		mcp.BudgetToolCall: orch.DimToolCalls,
		mcp.BudgetPeerCall: orch.DimPeerCalls,
		mcp.BudgetFanout:   orch.DimFanout,
	}
	for in, w := range want {
		got, err := envelopeDimension(in)
		if err != nil || got != w {
			t.Errorf("%s -> %q, %v (want %q)", in, got, err, w)
		}
	}
	if _, err := envelopeDimension("bogus"); err == nil {
		t.Fatal("unknown dimension accepted")
	}
}

// TestConsumeAgentBudgetDB drives the real server binding into the
// tenant-scoped orch_budgets authority on PG18: missing envelope denies,
// dimensions charge atomically, and a refusal consumes nothing.
func TestConsumeAgentBudgetDB(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant := "t-budget-gate"
	if err := s.ConsumeAgentBudget(ctx, tenant, mcp.BudgetTurn); !errors.Is(err, orch.ErrNoBudget) {
		t.Fatalf("missing envelope err = %v, want ErrNoBudget", err)
	}
	for _, d := range orch.EnvelopeDimensions() {
		if err := orch.SetEnvelopeCeiling(ctx, s.pool, tenant, d, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ConsumeAgentBudget(ctx, tenant, mcp.BudgetTurn, mcp.BudgetToolCall); err != nil {
		t.Fatalf("consume: %v", err)
	}
	consumed := func(d orch.EnvelopeDimension) int64 {
		var n int64
		if err := s.pool.QueryRow(ctx, `SELECT consumed FROM studio.orch_budgets
WHERE tenant_id = $1 AND scope = $2 AND unit = $3`, tenant, d.Scope(), mustUnit(t, d)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if consumed(orch.DimTurns) != 1 || consumed(orch.DimToolCalls) != 1 {
		t.Fatalf("consumed turns=%d tools=%d, want 1/1", consumed(orch.DimTurns), consumed(orch.DimToolCalls))
	}
	// Exhaust turns; the whole set must refuse and tool_calls must not move.
	if err := orch.SetEnvelopeCeiling(ctx, s.pool, tenant, orch.DimTurns, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeAgentBudget(ctx, tenant, mcp.BudgetTurn, mcp.BudgetToolCall); err == nil {
		t.Fatal("exhausted envelope accepted")
	}
	if got := consumed(orch.DimToolCalls); got != 1 {
		t.Fatalf("partial consumption on refusal: tool_calls=%d, want 1", got)
	}
}

func mustUnit(t *testing.T, d orch.EnvelopeDimension) string {
	t.Helper()
	u, err := d.Unit()
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// TestConsumeAgentBudgetRefusesEachMappedDimension proves all-or-nothing when
// a LATER dimension refuses: turn/tool/peer are charged first, then the
// target dimension fails, and the whole tenant transaction rolls back.
func TestConsumeAgentBudgetRefusesEachMappedDimension(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	dims := []mcp.BudgetDimension{mcp.BudgetTurn, mcp.BudgetToolCall, mcp.BudgetPeerCall, mcp.BudgetFanout}
	for _, target := range dims {
		tenant := "t-rollback-" + string(target)
		for _, d := range orch.EnvelopeDimensions() {
			if err := orch.SetEnvelopeCeiling(ctx, s.pool, tenant, d, 2); err != nil {
				t.Fatal(err)
			}
		}
		dim, err := envelopeDimension(target)
		if err != nil {
			t.Fatal(err)
		}
		if err := orch.SetEnvelopeCeiling(ctx, s.pool, tenant, dim, 0); err != nil {
			t.Fatal(err)
		}
		if err := s.ConsumeAgentBudget(ctx, tenant, dims...); err == nil {
			t.Fatalf("%s: exhausted dimension accepted", target)
		}
		entries, err := orch.EnvelopeStatus(ctx, s.pool, tenant)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Consumed != 0 {
				t.Fatalf("%s: partial consumption %s=%d after refusal", target, e.Dimension, e.Consumed)
			}
		}
	}
}

// TestConsumeAgentBudgetConcurrentAtomic: concurrent multi-dimension charges
// never exceed the ceiling and never leave one dimension ahead of another.
func TestConsumeAgentBudgetConcurrentAtomic(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant := "t-budget-concurrent"
	for _, d := range []orch.EnvelopeDimension{orch.DimTurns, orch.DimToolCalls} {
		if err := orch.SetEnvelopeCeiling(ctx, s.pool, tenant, d, 10); err != nil {
			t.Fatal(err)
		}
	}
	const racers = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, refused := 0, 0
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.ConsumeAgentBudget(ctx, tenant, mcp.BudgetTurn, mcp.BudgetToolCall)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ok++
			} else {
				refused++
			}
		}()
	}
	wg.Wait()
	if ok != 10 || refused != 10 {
		t.Fatalf("ok=%d refused=%d, want 10/10", ok, refused)
	}
	entries, err := orch.EnvelopeStatus(ctx, s.pool, tenant)
	if err != nil {
		t.Fatal(err)
	}
	got := map[orch.EnvelopeDimension]int64{}
	for _, e := range entries {
		got[e.Dimension] = e.Consumed
	}
	if got[orch.DimTurns] != 10 || got[orch.DimToolCalls] != 10 {
		t.Fatalf("consumed = %v, want turns=10 tool_calls=10 (never a torn pair)", got)
	}
}
