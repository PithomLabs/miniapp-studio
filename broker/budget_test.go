package broker

// Hard-budget store tests (G1-04): caps pause, absence is unbounded,
// spend accrues, tenants separate. DB legs (RunDSN skips honestly
// without a binding).

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func budgetPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return owner
}

func TestBudgetAbsentIsUnbounded(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := CheckBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil {
		t.Fatalf("absent scope refused: %v", err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil || exists {
		t.Fatalf("absent = %v, %v", exists, err)
	}
	// Spend against an unbounded scope tracks nothing (no surprise row).
	if err := RecordSpend(ctx, owner, "tenant-a", "no-such-scope", 50); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil || exists {
		t.Fatalf("spend created a row: %v, %v", exists, err)
	}
}

func TestBudgetCapPauses(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	ten, scope := "tenant-a", "cap-scope-1"
	if err := SetBudget(ctx, owner, ten, scope, 100); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("funded refused: %v", err)
	}
	if err := RecordSpend(ctx, owner, ten, scope, 60); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("partially spent refused: %v", err)
	}
	if err := RecordSpend(ctx, owner, ten, scope, 40); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); !IsBudgetExhausted(err) {
		t.Fatalf("exhausted passed: %v", err)
	}
	b, exists, err := GetBudget(ctx, owner, ten, scope)
	if err != nil || !exists || b.CapMinor != 100 || b.SpentMinor != 100 {
		t.Fatalf("budget = %+v, %v, %v", b, exists, err)
	}
	// Raising the cap unpauses (spend kept).
	if err := SetBudget(ctx, owner, ten, scope, 150); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("raised cap refused: %v", err)
	}
}

func TestBudgetTenantsSeparate(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := SetBudget(ctx, owner, "tenant-a", "shared-scope", 10); err != nil {
		t.Fatal(err)
	}
	if err := RecordSpend(ctx, owner, "tenant-a", "shared-scope", 10); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, "tenant-a", "shared-scope"); !IsBudgetExhausted(err) {
		t.Fatal("tenant-a should be exhausted")
	}
	// Same scope, other tenant: untouched (absent = unbounded).
	if err := CheckBudget(ctx, owner, "tenant-b", "shared-scope"); err != nil {
		t.Fatalf("tenant-b refused: %v", err)
	}
}

func TestBudgetNegativeRefusals(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := SetBudget(ctx, owner, "tenant-a", "neg", -1); err == nil {
		t.Fatal("negative cap accepted")
	}
	if err := SetBudget(ctx, owner, "", "neg", 10); err == nil {
		t.Fatal("empty tenant accepted")
	}
	if err := RecordSpend(ctx, owner, "tenant-a", "neg", -5); err == nil {
		t.Fatal("negative spend accepted")
	}
	// Zero spend is a no-op (never an error, never a row).
	if err := RecordSpend(ctx, owner, "tenant-a", "neg-zero", 0); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "neg-zero"); err != nil || exists {
		t.Fatalf("zero spend created a row: %v", exists)
	}
}
