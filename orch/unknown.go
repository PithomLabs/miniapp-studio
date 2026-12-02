package orch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// UNKNOWN record states.
const (
	UnknownOpen       = "open"
	UnknownReconciled = "reconciled"
	UnknownExpired    = "expired"
)

// UnknownRecord is one quarantined ambiguous outcome.
type UnknownRecord struct {
	ID       int64
	Tenant   string
	Kind     string
	EntityID string
	Key      string
	Detail   json.RawMessage
	State    string
	At       time.Time
}

// Record quarantines one ambiguous outcome under dedup_key. Repeats return
// the existing id with inserted=false; the first record wins.
func Record(ctx context.Context, db DBTX, tenant, kind, entityID, key string, detail []byte) (id int64, inserted bool, err error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, false, err
	}
	if detail == nil {
		detail = []byte("{}")
	}
	err = db.QueryRow(ctx, `
INSERT INTO studio.orch_unknown (tenant_id, entity_kind, entity_id, dedup_key, detail)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (tenant_id, dedup_key) DO NOTHING
RETURNING id`,
		tenant, kind, entityID, key, detail).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	if err := db.QueryRow(ctx, `
SELECT id FROM studio.orch_unknown WHERE tenant_id = $1 AND dedup_key = $2`,
		tenant, key).Scan(&id); err != nil {
		return 0, false, err
	}
	return id, false, nil
}

// Reconcile resolves one open record on fresh evidence. Only reconciled
// and expired outcomes exist; anything else is rejected.
func Reconcile(ctx context.Context, db DBTX, tenant, key, outcome string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if outcome != UnknownReconciled && outcome != UnknownExpired {
		return fmt.Errorf("orch: unknown outcome %q", outcome)
	}
	tag, err := db.Exec(ctx, `
UPDATE studio.orch_unknown SET state = $1, resolved_at = now()
WHERE tenant_id = $2 AND dedup_key = $3 AND state = 'open'`,
		outcome, tenant, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("orch: no open UNKNOWN record for key")
	}
	return nil
}

// ListOpen returns open UNKNOWN records, oldest first.
func ListOpen(ctx context.Context, db DBTX, tenant string, limit int) ([]UnknownRecord, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `
SELECT id, tenant_id, entity_kind, entity_id, dedup_key, detail, state, created_at
FROM studio.orch_unknown
WHERE tenant_id = $1 AND state = 'open'
ORDER BY id ASC LIMIT $2`,
		tenant, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UnknownRecord
	for rows.Next() {
		var r UnknownRecord
		if err := rows.Scan(&r.ID, &r.Tenant, &r.Kind, &r.EntityID, &r.Key,
			&r.Detail, &r.State, &r.At); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
