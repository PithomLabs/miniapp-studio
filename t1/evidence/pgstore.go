package evidence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore is the durable Store over an application-database pool.
// Timestamps are normalized in Go before insert (see normTime), so
// digests verify identically on every backend. The pool must
// already be migrated (MigrateUp, explicit host run).
type PGStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PGStore)(nil)

// beginTenantTx begins a tx armed with the transaction-local
// tenant GUC (G2-06 forced RLS; local equivalent of
// pgutil.InTenantTx — t1 cannot import the pinned root
// snapshot's pgutil).
func beginTenantTx(ctx context.Context, pool *pgxpool.Pool, tenant string) (pgx.Tx, error) {
	if tenant == "" {
		return nil, fmt.Errorf("evidence: tenant required for RLS tx (fail-closed)")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenant); err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("evidence: arm tenant tx: %w", err)
	}
	return tx, nil
}

// NewPGStore opens the durable store over pool.
func NewPGStore(pool *pgxpool.Pool) (*PGStore, error) {
	if pool == nil {
		return nil, fmt.Errorf("evidence: pgstore pool required")
	}
	return &PGStore{pool: pool}, nil
}

func (s *PGStore) Append(ctx context.Context, r Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.validate(); err != nil {
		return err
	}
	if r.At.IsZero() {
		r.At = time.Now().UTC()
	}
	r.At = normTime(r.At)
	r.Digest = digestOf(r)
	tx, err := beginTenantTx(ctx, s.pool, r.Tenant)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
INSERT INTO evidence_records (tenant, key, layer, decision, reason, at, digest)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		r.Tenant, r.Key, string(r.Layer), r.Decision, r.Reason, r.At, r.Digest); err != nil {
		return fmt.Errorf("evidence: pg append: %w", err)
	}
	return tx.Commit(ctx)
}

func (s *PGStore) Query(ctx context.Context, f Filter) ([]Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.Tenant == "" {
		return nil, fmt.Errorf("evidence: filter tenant required")
	}
	if f.Layer != "" {
		switch f.Layer {
		case LayerAudit, LayerReceipt, LayerDiagnostic:
		default:
			return nil, fmt.Errorf("evidence: invalid filter layer %q", f.Layer)
		}
	}
	tx, err := beginTenantTx(ctx, s.pool, f.Tenant)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
SELECT tenant, key, layer, decision, reason, at, digest
FROM evidence_records
WHERE tenant = $1 AND ($2 = '' OR layer = $2) AND ($3 = '' OR key = $3)
ORDER BY seq`,
		f.Tenant, string(f.Layer), f.Key)
	if err != nil {
		return nil, fmt.Errorf("evidence: pg query: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var r Record
		var layer string
		if err := rows.Scan(&r.Tenant, &r.Key, &layer, &r.Decision, &r.Reason, &r.At, &r.Digest); err != nil {
			return nil, fmt.Errorf("evidence: pg scan: %w", err)
		}
		r.Layer = Layer(layer)
		out = append(out, r)
	}
	return out, rows.Err()
}
