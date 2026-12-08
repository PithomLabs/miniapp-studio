package orch

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// SetCeiling creates or replaces the ceiling for (tenant, scope, unit).
func SetCeiling(ctx context.Context, db DBTX, tenant, scope, unit string, ceiling int64) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if !ValidUnit(unit) {
		return fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if ceiling < 0 {
		return fmt.Errorf("orch: budget ceiling must be >= 0")
	}
	_, err := db.Exec(ctx, `
INSERT INTO studio.orch_budgets (tenant_id, scope, unit, ceiling, consumed, updated_at)
VALUES ($1, $2, $3, $4, 0, now())
ON CONFLICT (tenant_id, scope, unit) DO UPDATE SET ceiling = excluded.ceiling, updated_at = now()`,
		tenant, scope, unit, ceiling)
	return err
}

// TryConsume charges delta against the ceiling, atomically. Missing budget
// rows refuse (fail closed: no budget configured, no spend). Over-ceiling
// charges refuse with ErrBudgetExhausted. Non-positive deltas are rejected.
func TryConsume(ctx context.Context, db DBTX, tenant, scope, unit string, delta int64) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if !ValidUnit(unit) {
		return 0, fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if delta <= 0 {
		return 0, fmt.Errorf("orch: consume delta must be > 0")
	}
	var consumed int64
	err := db.QueryRow(ctx, `
UPDATE studio.orch_budgets SET consumed = consumed + $1, updated_at = now()
WHERE tenant_id = $2 AND scope = $3 AND unit = $4 AND consumed + $1 <= ceiling
RETURNING consumed`,
		delta, tenant, scope, unit).Scan(&consumed)
	if err == nil {
		return consumed, nil
	}
	var exists bool
	if qerr := db.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM studio.orch_budgets WHERE tenant_id = $1 AND scope = $2 AND unit = $3)`,
		tenant, scope, unit).Scan(&exists); qerr != nil {
		return 0, qerr
	}
	if !exists {
		return 0, fmt.Errorf("%w: %s/%s/%s", ErrNoBudget, tenant, scope, unit)
	}
	return 0, fmt.Errorf("%w: %s/%s/%s", ErrBudgetExhausted, tenant, scope, unit)
}

// PrecheckSpend reports whether delta would fit under the
// ceiling, without consuming anything (the PRE half of the
// pre/during enforcement API; TryConsume is DURING). Missing
// rows refuse with ErrNoBudget, over-ceiling asks with
// ErrBudgetExhausted — the same failures consumption would
// hit, so callers can gate before doing work. Non-negative
// deltas only (zero asks always fit an existing envelope).
// Like all budget reads, the answer is advisory at check
// time; the guarded UPDATE in TryConsume is the arbiter.
func PrecheckSpend(ctx context.Context, db DBTX, tenant, scope, unit string, delta int64) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if !ValidUnit(unit) {
		return fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if delta < 0 {
		return fmt.Errorf("orch: precheck delta must be >= 0")
	}
	var ceiling, consumed int64
	err := db.QueryRow(ctx, `SELECT ceiling, consumed FROM studio.orch_budgets
		WHERE tenant_id = $1 AND scope = $2 AND unit = $3`,
		tenant, scope, unit).Scan(&ceiling, &consumed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: %s/%s/%s", ErrNoBudget, tenant, scope, unit)
		}
		return err
	}
	if consumed+delta > ceiling {
		return fmt.Errorf("%w: %s/%s/%s", ErrBudgetExhausted, tenant, scope, unit)
	}
	return nil
}
