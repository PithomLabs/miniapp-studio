package broker

// Reservation listing tests (R-2): the read-only, tenant-scoped view the
// operator reconciliation surface consumes. DB legs skip honestly without a
// database binding (same lane as budget_test.go).

import (
	"context"
	"testing"
)

func TestBudgetListReservations(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	// Unique tenants, cleaned only for this test: the package shares one run
	// database with the other budget tests (repeat-safe, no cross-test wipe).
	const tenA, tenB = "list-tenant-a", "list-tenant-b"
	for _, stmt := range []string{
		`DELETE FROM studio.broker_budget_reservations WHERE tenant_id IN ($1, $2)`,
		`DELETE FROM studio.broker_budgets WHERE tenant_id IN ($1, $2)`,
	} {
		if _, err := owner.Exec(ctx, stmt, tenA, tenB); err != nil {
			t.Fatal(err)
		}
	}
	// tenant-a: one reserved, one settled, one released.
	if err := SetBudget(ctx, owner, tenA, "list-scope", 1000); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenA, "list-scope", "keep-1", 100); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenA, "list-scope", "settled-1", 200); err != nil {
		t.Fatal(err)
	}
	if err := Settle(ctx, owner, tenA, "settled-1", 150); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenA, "list-scope", "released-1", 300); err != nil {
		t.Fatal(err)
	}
	if err := Release(ctx, owner, tenA, "released-1"); err != nil {
		t.Fatal(err)
	}
	// tenant-b: same scope name, different tenant.
	if err := SetBudget(ctx, owner, tenB, "list-scope", 1000); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenB, "list-scope", "other-tenant", 50); err != nil {
		t.Fatal(err)
	}

	// State filter: only the retained hold.
	reserved, err := ListReservations(ctx, owner, tenA, ReservationReserved)
	if err != nil {
		t.Fatal(err)
	}
	if len(reserved) != 1 || reserved[0].ReservationID != "keep-1" {
		t.Fatalf("reserved = %+v", reserved)
	}
	row := reserved[0]
	if row.Scope != "list-scope" || row.AmountMinor != 100 || row.State != ReservationReserved {
		t.Fatalf("row = %+v", row)
	}
	if row.CreatedAt.IsZero() || row.UpdatedAt.IsZero() {
		t.Fatalf("timestamps = %+v", row)
	}

	// No filter: every tenant-a state, never tenant-b's row.
	all, err := ListReservations(ctx, owner, tenA, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("all = %+v (want 3)", all)
	}
	states := map[string]string{}
	for _, r := range all {
		states[r.ReservationID] = r.State
	}
	if states["keep-1"] != ReservationReserved || states["settled-1"] != ReservationSettled ||
		states["released-1"] != ReservationReleased {
		t.Fatalf("states = %v", states)
	}
	other, err := ListReservations(ctx, owner, tenB, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 1 || other[0].ReservationID != "other-tenant" {
		t.Fatalf("other tenant rows = %+v", other)
	}

	// Tenant is required (InTenantTx refuses before touching the pool).
	if _, err := ListReservations(ctx, owner, "", ""); err == nil {
		t.Fatal("tenantless list accepted")
	}
	// Unknown state is a loud filter error, never a silent empty answer.
	if _, err := ListReservations(ctx, owner, tenA, "bogus"); err == nil {
		t.Fatal("bogus state filter accepted")
	}
}
