package orch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Outbox states.
const (
	OutboxQueued  = "queued"
	OutboxClaimed = "claimed"
	OutboxDone    = "done"
	OutboxError   = "error"
)

// OutboxItem is one claimed or queued outbox row.
type OutboxItem struct {
	ID      int64
	Tenant  string
	Key     string
	Kind    string
	Payload json.RawMessage
	State   string
}

// Enqueue inserts one outbox row, or returns the existing row's id when the
// dedup key is already present. inserted reports which happened.
func Enqueue(ctx context.Context, db DBTX, tenant, key, kind string, payload []byte) (id int64, inserted bool, err error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, false, err
	}
	if payload == nil {
		payload = []byte("{}")
	}
	err = db.QueryRow(ctx, `
INSERT INTO studio.orch_outbox (tenant_id, dedup_key, kind, payload)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, dedup_key) DO NOTHING
RETURNING id`,
		tenant, key, kind, payload).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	if err := db.QueryRow(ctx, `
SELECT id FROM studio.orch_outbox WHERE tenant_id = $1 AND dedup_key = $2`,
		tenant, key).Scan(&id); err != nil {
		return 0, false, err
	}
	return id, false, nil
}

// Claim takes up to batch queued rows (plus claims expired past the TTL)
// for claimer, skipping rows locked by other workers. TTL is integer
// seconds (a bare 60 means 60 seconds — durations invited a fatal
// nanoseconds misread, so the type no longer allows one).
func Claim(ctx context.Context, db DBTX, tenant, claimer string, batch int, claimTTLSeconds int64) ([]OutboxItem, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	if claimTTLSeconds <= 0 {
		return nil, fmt.Errorf("orch: claim TTL must be positive")
	}
	rows, err := db.Query(ctx, `
UPDATE studio.orch_outbox SET state = 'claimed', claimed_by = $1,
  claimed_at = now(), attempts = attempts + 1
WHERE id IN (
  SELECT id FROM studio.orch_outbox
  WHERE tenant_id = $2
    AND (state = 'queued' OR (state = 'claimed' AND claimed_at < now() - make_interval(secs => $3)))
  ORDER BY id ASC LIMIT $4
  FOR UPDATE SKIP LOCKED
)
RETURNING id, tenant_id, dedup_key, kind, payload, state`,
		claimer, tenant, float64(claimTTLSeconds), batch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxItem
	for rows.Next() {
		var it OutboxItem
		if err := rows.Scan(&it.ID, &it.Tenant, &it.Key, &it.Kind, &it.Payload, &it.State); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// ClaimKind is Claim restricted to one job kind (W2-F1: without it,
// multi-kind workers steal each other's jobs — the intake poll worker
// must never claim agent jobs and vice versa). Claim itself is
// unchanged; existing callers keep cross-kind behavior.
func ClaimKind(ctx context.Context, db DBTX, tenant, claimer, kind string, batch int, claimTTLSeconds int64) ([]OutboxItem, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	if kind == "" {
		return nil, fmt.Errorf("orch: claim kind required")
	}
	if claimTTLSeconds <= 0 {
		return nil, fmt.Errorf("orch: claim TTL must be positive")
	}
	rows, err := db.Query(ctx, `
UPDATE studio.orch_outbox SET state = 'claimed', claimed_by = $1,
  claimed_at = now(), attempts = attempts + 1
WHERE id IN (
  SELECT id FROM studio.orch_outbox
  WHERE tenant_id = $2 AND kind = $5
    AND (state = 'queued' OR (state = 'claimed' AND claimed_at < now() - make_interval(secs => $3)))
  ORDER BY id ASC LIMIT $4
  FOR UPDATE SKIP LOCKED
)
RETURNING id, tenant_id, dedup_key, kind, payload, state`,
		claimer, tenant, float64(claimTTLSeconds), batch, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxItem
	for rows.Next() {
		var it OutboxItem
		if err := rows.Scan(&it.ID, &it.Tenant, &it.Key, &it.Kind, &it.Payload, &it.State); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Done marks a claimed row terminal-success.
func Done(ctx context.Context, db DBTX, id int64) error {
	_, err := db.Exec(ctx, `UPDATE studio.orch_outbox SET state = 'done' WHERE id = $1`, id)
	return err
}

// Fail releases a claimed row back to queued, or parks it in error when
// terminal is set. Attempts already counted at claim time.
func Fail(ctx context.Context, db DBTX, id int64, terminal bool) error {
	state := OutboxQueued
	if terminal {
		state = OutboxError
	}
	_, err := db.Exec(ctx, `
UPDATE studio.orch_outbox SET state = $1, claimed_by = NULL, claimed_at = NULL WHERE id = $2`,
		state, id)
	return err
}
