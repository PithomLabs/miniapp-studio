package orch

// PH3-06 envelope tests: the agent execution envelope is the existing
// tenant-scoped orch_budgets authority, defaults deny, and consumption is
// atomic under concurrency. DB legs need TEST_DATABASE_URL (Docker PG18).

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

// TestEnvelopeEveryDimensionRefusesAtLimit is the table-driven per-dimension
// proof: with no row the dimension refuses, at the ceiling it refuses the
// next unit, and the status read agrees. It exercises the same storage
// authority every consumer uses.
func TestEnvelopeEveryDimensionRefusesAtLimit(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	for i, d := range EnvelopeDimensions() {
		tenant := fmt.Sprintf("o-dim-%d", i)
		if _, err := ConsumeEnvelope(ctx, pool, tenant, d, 1); !errors.Is(err, ErrNoBudget) {
			t.Fatalf("%s: missing dimension err = %v, want ErrNoBudget", d, err)
		}
		if err := SetEnvelopeCeiling(ctx, pool, tenant, d, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := ConsumeEnvelope(ctx, pool, tenant, d, 1); err != nil {
			t.Fatalf("%s: first unit: %v", d, err)
		}
		if _, err := ConsumeEnvelope(ctx, pool, tenant, d, 1); !errors.Is(err, ErrBudgetExhausted) {
			t.Fatalf("%s: over-limit err = %v, want ErrBudgetExhausted", d, err)
		}
		entries, err := EnvelopeStatus(ctx, pool, tenant)
		if err != nil || len(entries) != 1 || entries[0].Dimension != d || entries[0].Consumed != 1 {
			t.Fatalf("%s: status = %+v, %v", d, entries, err)
		}
	}
}

func TestEnvelopeDimensionsComplete(t *testing.T) {
	dims := EnvelopeDimensions()
	if len(dims) != 10 {
		t.Fatalf("dimensions = %d, want 10", len(dims))
	}
	seenScope := map[string]bool{}
	for _, d := range dims {
		if seenScope[d.Scope()] {
			t.Fatalf("duplicate scope %q", d.Scope())
		}
		seenScope[d.Scope()] = true
		u, err := d.Unit()
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		if !ValidUnit(u) {
			t.Fatalf("%s: invalid unit %q", d, u)
		}
	}
	if _, err := EnvelopeDimension("unknown").Unit(); err == nil {
		t.Fatal("unknown dimension accepted")
	}
}

func TestEnvelopeRequiresEveryDimension(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant := "o-envelope-require"
	if err := RequireEnvelope(ctx, pool, tenant); !errors.Is(err, ErrNoBudget) {
		t.Fatalf("unprovisioned envelope err = %v, want ErrNoBudget", err)
	}
	dims := EnvelopeDimensions()
	for _, d := range dims[:len(dims)-1] {
		if err := SetEnvelopeCeiling(ctx, pool, tenant, d, 10); err != nil {
			t.Fatal(err)
		}
	}
	if err := RequireEnvelope(ctx, pool, tenant); !errors.Is(err, ErrNoBudget) {
		t.Fatalf("partial envelope err = %v, want ErrNoBudget naming the missing dimension", err)
	}
	if err := SetEnvelopeCeiling(ctx, pool, tenant, dims[len(dims)-1], 10); err != nil {
		t.Fatal(err)
	}
	if err := RequireEnvelope(ctx, pool, tenant); err != nil {
		t.Fatalf("complete envelope refused: %v", err)
	}
}

func TestEnvelopeAtomicConsume(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant := "o-envelope-atomic"
	if err := SetEnvelopeCeiling(ctx, pool, tenant, DimTurns, 10); err != nil {
		t.Fatal(err)
	}
	const racers = 20
	var wg sync.WaitGroup
	ok, exhausted := 0, 0
	var mu sync.Mutex
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := ConsumeEnvelope(ctx, pool, tenant, DimTurns, 1)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, ErrBudgetExhausted):
				exhausted++
			default:
				t.Errorf("unexpected consume error: %v", err)
			}
		}()
	}
	wg.Wait()
	if ok != 10 || exhausted != 10 {
		t.Fatalf("ok=%d exhausted=%d, want 10/10", ok, exhausted)
	}
	if _, err := ConsumeEnvelope(ctx, pool, tenant, DimTurns, 1); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("over-budget err = %v, want ErrBudgetExhausted", err)
	}
}

func TestEnvelopeTenantIsolation(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := SetEnvelopeCeiling(ctx, pool, "o-envelope-b", DimToolCalls, 5); err != nil {
		t.Fatal(err)
	}
	if _, err := ConsumeEnvelope(ctx, pool, "o-envelope-a", DimToolCalls, 1); !errors.Is(err, ErrNoBudget) {
		t.Fatalf("other tenant's envelope reachable: %v", err)
	}
}

func TestEnvelopeStatus(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tenant := "o-envelope-status"
	if err := SetEnvelopeCeiling(ctx, pool, tenant, DimTokens, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := ConsumeEnvelope(ctx, pool, tenant, DimTokens, 40); err != nil {
		t.Fatal(err)
	}
	got, err := EnvelopeStatus(ctx, pool, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Dimension != DimTokens || got[0].Ceiling != 100 || got[0].Consumed != 40 ||
		got[0].Unit != UnitTokens {
		t.Fatalf("status = %+v", got)
	}
}
