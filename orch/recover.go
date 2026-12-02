package orch

import (
	"context"
)

// LatestSeq returns the newest committed journal seq for an entity, or 0
// when nothing is committed. Recovery resumes from this position: rows at
// or below it are settled; anything else replays idempotently. Note seq
// is table-global and gap-yielding (rolled-back inserts consume values),
// so callers must compare relatively, never against absolute positions.
func LatestSeq(ctx context.Context, db DBTX, tenant, kind, id string) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	var seq int64
	err := db.QueryRow(ctx, `
SELECT COALESCE(max(seq), 0) FROM studio.orch_journal
WHERE tenant_id = $1 AND entity_kind = $2 AND entity_id = $3`,
		tenant, kind, id).Scan(&seq)
	if err != nil {
		return 0, err
	}
	return seq, nil
}
