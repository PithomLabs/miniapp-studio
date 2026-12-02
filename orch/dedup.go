package orch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

// DedupKey derives a stable dedup key from ordered parts. Deterministic:
// same parts always yield the same key.
func DedupKey(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// TryInsert records key with result exactly once per tenant. On repeat
// calls it returns inserted=false with the originally recorded result.
func TryInsert(ctx context.Context, db DBTX, tenant, key string, result []byte) (inserted bool, prior json.RawMessage, err error) {
	if err := checkTenantID(tenant); err != nil {
		return false, nil, err
	}
	if result == nil {
		result = []byte("{}")
	}
	err = db.QueryRow(ctx, `
INSERT INTO studio.orch_dedup (tenant_id, dedup_key, result)
VALUES ($1, $2, $3)
ON CONFLICT (tenant_id, dedup_key) DO NOTHING
RETURNING result`,
		tenant, key, result).Scan(&prior)
	if err == nil {
		return true, prior, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, nil, err
	}
	if err := db.QueryRow(ctx, `
SELECT result FROM studio.orch_dedup WHERE tenant_id = $1 AND dedup_key = $2`,
		tenant, key).Scan(&prior); err != nil {
		return false, nil, err
	}
	return false, prior, nil
}

// Get returns the recorded result for key, or ErrNoRows-equivalent when absent.
func Get(ctx context.Context, db DBTX, tenant, key string) (json.RawMessage, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	var out json.RawMessage
	err := db.QueryRow(ctx, `
SELECT result FROM studio.orch_dedup WHERE tenant_id = $1 AND dedup_key = $2`,
		tenant, key).Scan(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}
