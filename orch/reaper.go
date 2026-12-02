package orch

import (
	"context"
	"fmt"
)

// Retention rule: purge windows must exceed the maximum redelivery horizon
// plus the outbox claim TTL. Purging a dedup key re-arms "same key →
// single effect" for post-purge redeliveries, so retention is a safety
// property, not housekeeping. Concrete horizons pin when W2 redelivery
// lands; until then callers pass explicit windows and dry-run first.
// Windows are integer seconds, matching Claim TTLs: durations invited a
// fatal nanoseconds misread, so the type no longer allows one.
func checkWindow(olderThanSeconds int64) error {
	if olderThanSeconds <= 0 {
		return fmt.Errorf("orch: reaper window must be positive")
	}
	return nil
}

// DryRunOutbox counts terminal outbox rows older than the cutoff without
// deleting anything. Every execute pass must dry-run first.
func DryRunOutbox(ctx context.Context, db DBTX, tenant string, olderThanSeconds int64) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if err := checkWindow(olderThanSeconds); err != nil {
		return 0, err
	}
	var n int64
	err := db.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_outbox
WHERE tenant_id = $1 AND state IN ('done', 'error')
  AND created_at < now() - make_interval(secs => $2)`,
		tenant, float64(olderThanSeconds)).Scan(&n)
	return n, err
}

// PurgeOutbox deletes up to limit terminal rows older than the cutoff.
func PurgeOutbox(ctx context.Context, db DBTX, tenant string, olderThanSeconds int64, limit int) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if err := checkWindow(olderThanSeconds); err != nil {
		return 0, err
	}
	tag, err := db.Exec(ctx, `
DELETE FROM studio.orch_outbox WHERE id IN (
  SELECT id FROM studio.orch_outbox
  WHERE tenant_id = $1 AND state IN ('done', 'error')
    AND created_at < now() - make_interval(secs => $2)
  ORDER BY id ASC LIMIT $3
)`, tenant, float64(olderThanSeconds), limit)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// DryRunDedup counts dedup keys older than the cutoff.
func DryRunDedup(ctx context.Context, db DBTX, tenant string, olderThanSeconds int64) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if err := checkWindow(olderThanSeconds); err != nil {
		return 0, err
	}
	var n int64
	err := db.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_dedup
WHERE tenant_id = $1 AND created_at < now() - make_interval(secs => $2)`,
		tenant, float64(olderThanSeconds)).Scan(&n)
	return n, err
}

// PurgeDedup deletes up to limit dedup keys older than the cutoff.
func PurgeDedup(ctx context.Context, db DBTX, tenant string, olderThanSeconds int64, limit int) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if err := checkWindow(olderThanSeconds); err != nil {
		return 0, err
	}
	tag, err := db.Exec(ctx, `
DELETE FROM studio.orch_dedup WHERE (tenant_id, dedup_key) IN (
  SELECT tenant_id, dedup_key FROM studio.orch_dedup
  WHERE tenant_id = $1 AND created_at < now() - make_interval(secs => $2)
  ORDER BY created_at ASC LIMIT $3
)`, tenant, float64(olderThanSeconds), limit)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
