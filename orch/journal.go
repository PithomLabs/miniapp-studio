package orch

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Journal record kinds. Effects post only after provider confirmation.
const (
	JournalEffect  = "effect"
	JournalRefusal = "refusal"
	JournalVoid    = "void"
	JournalCancel  = "cancel"
	// JournalObserved records one provider-observed intake file (W2-F2:
	// W2 normalized intake events; additive — no W1 path changed).
	JournalObserved = "observed"
)

// JournalEntry is one committed journal row.
type JournalEntry struct {
	Seq     int64
	Tenant  string
	Kind    string
	ID      string
	Record  string
	Owner   string
	Epoch   int64
	Payload json.RawMessage
	At      time.Time
}

func validJournalKind(k string) bool {
	switch k {
	case JournalEffect, JournalRefusal, JournalVoid, JournalCancel, JournalObserved:
		return true
	}
	return false
}

// Append verifies (owner, epoch) and appends one journal row in the same
// transaction. Owner is required: unleashed system records go through
// AppendSystem, never by passing empty credentials here.
func Append(ctx context.Context, db DBTX, tenant, kind, id, record, owner string, epoch int64, payload []byte) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if !validJournalKind(record) {
		return 0, fmt.Errorf("orch: unknown journal kind %q", record)
	}
	if owner == "" || epoch < 1 {
		return 0, fmt.Errorf("orch: journal append requires a verified lease holder: %w", ErrFenced)
	}
	if err := Verify(ctx, db, tenant, kind, id, owner, epoch); err != nil {
		return 0, err
	}
	if payload == nil {
		payload = []byte("{}")
	}
	var seq int64
	err := db.QueryRow(ctx, `
INSERT INTO studio.orch_journal (tenant_id, entity_kind, entity_id, kind, lease_owner, lease_epoch, payload)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING seq`,
		tenant, kind, id, record, owner, epoch, payload).Scan(&seq)
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// AppendSystem appends an unleashed system record (lifecycle receipts).
// Orchestrator transitions must use Append, never this.
func AppendSystem(ctx context.Context, db DBTX, tenant, kind, id, record string, payload []byte) (int64, error) {
	if !validJournalKind(record) {
		return 0, fmt.Errorf("orch: unknown journal kind %q", record)
	}
	if payload == nil {
		payload = []byte("{}")
	}
	var seq int64
	err := db.QueryRow(ctx, `
INSERT INTO studio.orch_journal (tenant_id, entity_kind, entity_id, kind, payload)
VALUES ($1, $2, $3, $4, $5)
RETURNING seq`,
		tenant, kind, id, record, payload).Scan(&seq)
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// ListSince returns journal rows after seq, oldest first.
func ListSince(ctx context.Context, db DBTX, tenant, kind, id string, sinceSeq int64, limit int) ([]JournalEntry, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `
SELECT seq, tenant_id, entity_kind, entity_id, kind,
       COALESCE(lease_owner, ''), COALESCE(lease_epoch, 0), payload, created_at
FROM studio.orch_journal
WHERE tenant_id = $1 AND entity_kind = $2 AND entity_id = $3 AND seq > $4
ORDER BY seq ASC LIMIT $5`,
		tenant, kind, id, sinceSeq, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JournalEntry
	for rows.Next() {
		var e JournalEntry
		if err := rows.Scan(&e.Seq, &e.Tenant, &e.Kind, &e.ID, &e.Record,
			&e.Owner, &e.Epoch, &e.Payload, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
