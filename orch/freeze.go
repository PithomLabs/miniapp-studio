package orch

import (
	"context"
	"fmt"
)

// IsFrozen reports whether tenant is frozen: a global freeze row or the
// tenant's own row, either present, freezes. Absence means not frozen.
func IsFrozen(ctx context.Context, db DBTX, tenant string) (bool, error) {
	if err := checkTenantID(tenant); err != nil {
		return false, err
	}
	var frozen bool
	err := db.QueryRow(ctx, `
SELECT EXISTS (
  SELECT 1 FROM studio.orch_freeze
  WHERE (scope_kind = 'global' AND scope_id = 'global')
     OR (scope_kind = 'tenant' AND scope_id = $1)
)`, tenant).Scan(&frozen)
	if err != nil {
		return false, err
	}
	return frozen, nil
}

// CheckFrozen refuses with ErrFrozen when tenant is frozen.
func CheckFrozen(ctx context.Context, db DBTX, tenant string) error {
	frozen, err := IsFrozen(ctx, db, tenant)
	if err != nil {
		return err
	}
	if frozen {
		return fmt.Errorf("%w: %s", ErrFrozen, tenant)
	}
	return nil
}

// SetTenantFreeze freezes one tenant. Global rows are operator-managed via
// owner-terminal SQL (see migration 000040); there is no API path to set
// or clear them until the operator-role design lands.
func SetTenantFreeze(ctx context.Context, db DBTX, tenant, reason, by string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if reason == "" || by == "" {
		return fmt.Errorf("orch: freeze requires reason and setter")
	}
	_, err := db.Exec(ctx, `
INSERT INTO studio.orch_freeze (scope_kind, scope_id, tenant_id, reason, set_by)
VALUES ('tenant', $1, $1, $2, $3)
ON CONFLICT (scope_kind, scope_id) DO UPDATE SET reason = excluded.reason,
  set_by = excluded.set_by, created_at = now()`,
		tenant, reason, by)
	return err
}

// ClearTenantFreeze lifts one tenant's freeze. Absence is a no-op.
func ClearTenantFreeze(ctx context.Context, db DBTX, tenant string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
DELETE FROM studio.orch_freeze WHERE scope_kind = 'tenant' AND scope_id = $1`, tenant)
	return err
}
