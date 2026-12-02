package orch

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Lease is one orchestrator lease row.
type Lease struct {
	Kind      string
	ID        string
	Tenant    string
	Owner     string
	Epoch     int64
	ExpiresAt time.Time
}

// Acquire takes or renews the lease for (kind, id): a live owner keeps its
// epoch and extends expiry; an expired or absent lease transfers with
// epoch+1; a live lease held by another owner returns ErrHeld. ttlSecs
// bounds staleness; authority always comes from the epoch.
func Acquire(ctx context.Context, db DBTX, tenant, kind, id, owner string, ttlSecs int64) (Lease, error) {
	if err := checkTenantID(tenant); err != nil {
		return Lease{}, err
	}
	var l Lease
	err := db.QueryRow(ctx, `
INSERT INTO studio.orch_leases AS l (tenant_id, entity_kind, entity_id, owner, epoch, expires_at)
VALUES ($1, $2, $3, $4, 1, now() + make_interval(secs => $5))
ON CONFLICT (tenant_id, entity_kind, entity_id) DO UPDATE SET
  owner      = CASE WHEN l.expires_at <= now() THEN excluded.owner ELSE l.owner END,
  epoch      = CASE WHEN l.expires_at <= now() THEN l.epoch + 1 ELSE l.epoch END,
  expires_at = CASE WHEN l.expires_at <= now() OR l.owner = excluded.owner
                    THEN now() + make_interval(secs => $5) ELSE l.expires_at END,
  updated_at = now()
WHERE l.expires_at <= now() OR l.owner = excluded.owner
RETURNING owner, epoch, expires_at`,
		tenant, kind, id, owner, float64(ttlSecs)).Scan(&l.Owner, &l.Epoch, &l.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Lease{}, fmt.Errorf("%w: %s/%s", ErrHeld, kind, id)
	}
	if err != nil {
		return Lease{}, err
	}
	l.Tenant, l.Kind, l.ID = tenant, kind, id
	return l, nil
}

// Verify refuses unless (owner, epoch) is the current holder. Missing rows
// and mismatches fail closed as fenced.
func Verify(ctx context.Context, db DBTX, tenant, kind, id, owner string, epoch int64) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	var curOwner string
	var curEpoch int64
	err := db.QueryRow(ctx, `
SELECT owner, epoch FROM studio.orch_leases
WHERE tenant_id = $1 AND entity_kind = $2 AND entity_id = $3`,
		tenant, kind, id).Scan(&curOwner, &curEpoch)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: no lease row for %s/%s", ErrFenced, kind, id)
	}
	if err != nil {
		return err
	}
	if curOwner != owner || curEpoch != epoch {
		return fmt.Errorf("%w: %s/%s held by %s@%d", ErrFenced, kind, id, curOwner, curEpoch)
	}
	return nil
}

// Release drops a lease the caller owns. Foreign or absent rows are a
// silent no-op (expiry, not deletion, transfers authority).
func Release(ctx context.Context, db DBTX, tenant, kind, id, owner string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
DELETE FROM studio.orch_leases
WHERE tenant_id = $1 AND entity_kind = $2 AND entity_id = $3 AND owner = $4`,
		tenant, kind, id, owner)
	return err
}

// MutexRegistry holds one in-process mutex per key (per-Sprite contention
// optimization). It never decides cross-instance correctness; the lease
// table does. The zero value is usable; keys are bounded by the caller.
type MutexRegistry struct {
	mu   sync.Mutex
	held map[string]*sync.Mutex
}

// Lock takes the mutex for key and returns its unlocker.
func (r *MutexRegistry) Lock(key string) func() {
	r.mu.Lock()
	if r.held == nil {
		r.held = map[string]*sync.Mutex{}
	}
	m, ok := r.held[key]
	if !ok {
		m = &sync.Mutex{}
		r.held[key] = m
	}
	r.mu.Unlock()
	m.Lock()
	return m.Unlock
}
