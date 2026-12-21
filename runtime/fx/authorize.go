package fx

// Per-attempt authorization transaction (ADR-0021, v3 §16.3): the
// DEFINED linearization point between authorization and revocation.
// One tx: grant re-read FOR UPDATE + write-once attempt row. Commit
// order vs revocation-tx commits DEFINES the order — no check-then-
// act gap exists inside this function (the gap the B1-GATE record
// proves frozen DoEffect cannot close on its own).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/pgutil"
)

// ErrAttemptDenied reports an authorization refusal for one effect
// attempt (no provider call was made — zero-call proof lives in the
// journal attempt record + the driver's denied evidence).
var ErrAttemptDenied = errors.New("fx: effect attempt denied")

// Queryer is the read handle for authorization evidence (pool or tx).
type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// AttemptDecision is one committed attempt authorization, read-only
// evidence (never consulted for execution gating).
type AttemptDecision struct {
	EffectID      string
	Attempt       int
	Principal     string
	GrantVersion  int
	RequestDigest string
	CreatedAt     time.Time
}

// AttemptDecisions reads the authorization evidence recorded for one effect.
// READ-ONLY EVIDENCE: callers must never consult it for claims, adoption,
// fencing or results (ADR-0021). It lives here because this file is the one
// owner of the attempt-authz table reference outside DDL.
func AttemptDecisions(ctx context.Context, db Queryer, tenant, namespace, opKey string) ([]AttemptDecision, error) {
	rows, err := db.Query(ctx, `SELECT attempt, principal, version, COALESCE(request_digest,''), created_at
FROM miniapp_effect_attempt_authz WHERE tenant = $1 AND namespace = $2 AND op_key = $3
ORDER BY attempt, principal`, tenant, namespace, opKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AttemptDecision
	for rows.Next() {
		d := AttemptDecision{EffectID: opKey}
		if err := rows.Scan(&d.Attempt, &d.Principal, &d.GrantVersion, &d.RequestDigest, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CheckReplayPayload enforces ADR-0023 on the replay path: a recorded
// identity always means one request. It compares the current canonical
// request digest against every recorded non-legacy digest for the identity.
// Legacy rows (pre payload binding) are grandfathered.
func CheckReplayPayload(ctx context.Context, db Queryer, tenant, namespace, opKey, digest string) error {
	if digest == "" {
		return fmt.Errorf("%w: empty request digest cannot address an identity", ErrAttemptDenied)
	}
	rows, err := db.Query(ctx, `SELECT DISTINCT request_digest FROM miniapp_effect_attempt_authz
WHERE tenant = $1 AND namespace = $2 AND op_key = $3 AND NOT legacy`, tenant, namespace, opKey)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var recorded string
		if err := rows.Scan(&recorded); err != nil {
			return err
		}
		if recorded != digest {
			return fmt.Errorf("%w: payload conflict for %s/%s/%s (same identity, different request)",
				ErrAttemptDenied, tenant, namespace, opKey)
		}
	}
	return rows.Err()
}

// Authorization is the durable authorization handle: the committed
// attempt row's identity. It proves THIS attempt was authorized
// under a recorded principal + policy version; it confers no
// execution rights (K6/journal gate execution — the row is evidence).
type Authorization struct {
	Tenant    string
	Namespace string
	OpKey     string
	Attempt   int
	Principal string
	Version   int
}

// AuthorizeAttempt commits one authorization (or denies). attemptSeq
// SHOULD be journal-attempt-count+1 (see ADR-0021 on adopt-path
// numbering drift — safety-unaffecting, audit-visible). The row
// insert is idempotent-convergent (UNIQUE + re-read): crash retry
// re-authorizes the same sequence without forking.
//
// requestDigest binds the authorization to the canonical request
// payload (ADR-0023): reusing the same (tenant, namespace, op_key)
// identity with a different digest is denied before any provider call.
// An empty digest is refused (it can never create an identity); only
// pre-migration rows marked legacy are exempt from the conflict check.
func AuthorizeAttempt(ctx context.Context, pool *pgxpool.Pool, store *GrantStore,
	perm authz.Permission, tenant, namespace, opKey string, attemptSeq int, requestDigest string,
) (*Authorization, error) {
	if pool == nil || store == nil {
		return nil, fmt.Errorf("fx: authorize needs pool and grant store")
	}
	if attemptSeq < 1 {
		return nil, fmt.Errorf("fx: attempt sequence must be >= 1")
	}
	if requestDigest == "" {
		return nil, fmt.Errorf("%w: empty request digest cannot create an effect identity",
			ErrAttemptDenied)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// G2-06: arm tenant GUC before any protected statement or
	// row lock (CheckTxVersioned reads grants under RLS).
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenant); err != nil {
		return nil, fmt.Errorf("fx: arm tenant tx: %w", err)
	}
	// R5-F01: serialize the WHOLE identity before grant validation and the
	// digest lookup. The grant-row lock alone does not serialize attempts by
	// different principals (different rows). Advisory xact locks release at
	// commit/rollback. Lock order is uniform (identity -> grant) everywhere.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		tenant+"\x1f"+namespace, opKey); err != nil {
		return nil, err
	}
	// F-01: explicit trusted tenant (the attempt row's tenant —
	// the SAME value recorded below, so lookup and evidence can
	// never disagree; ambient mismatch additionally denies).
	ok, version, err := store.CheckTxVersioned(ctx, tx, tenant, perm)
	if err != nil {
		return nil, err
	}
	if !ok {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("%w: %s cannot %s on %s", ErrAttemptDenied,
			perm.Subject, perm.Operation, perm.Object)
	}
	// ADR-0023: one idempotency identity must always mean one request.
	// Only rows explicitly marked legacy (created before payload binding)
	// are exempt: their original digest was never recorded, so no
	// payload-conflict claim can be made for them.
	var conflict bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(
SELECT 1 FROM miniapp_effect_attempt_authz
WHERE tenant = $1 AND namespace = $2 AND op_key = $3
  AND NOT legacy AND request_digest <> $4)`,
		tenant, namespace, opKey, requestDigest).Scan(&conflict); err != nil {
		return nil, err
	}
	if conflict {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("%w: payload conflict for %s/%s/%s (same identity, different request)",
			ErrAttemptDenied, tenant, namespace, opKey)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest, legacy)
VALUES ($1, $2, $3, $4, $5, $6, $7, false) ON CONFLICT DO NOTHING`,
		tenant, namespace, opKey, attemptSeq, perm.Subject, version, requestDigest); err != nil {
		return nil, err
	}
	var gotVersion int
	if err := tx.QueryRow(ctx, `SELECT version FROM miniapp_effect_attempt_authz
WHERE tenant = $1 AND namespace = $2 AND op_key = $3 AND attempt = $4 AND principal = $5`,
		tenant, namespace, opKey, attemptSeq, perm.Subject).Scan(&gotVersion); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &Authorization{Tenant: tenant, Namespace: namespace, OpKey: opKey,
		Attempt: attemptSeq, Principal: perm.Subject, Version: gotVersion}, nil
}

// PriorAttemptAuth reports whether an authorization row already
// exists for this attempt sequence (F-02 re-call gate). A row
// means a previous try reached pre-send authorization — the
// provider Call may have executed (crash between authorize and
// Call return leaves exactly this state) — so the provider is
// possibly-sent. No row means this sequence never reached
// pre-send (denials and authz-infra failures write nothing, and
// both are provably send-free). Journal growth (Retry re-open)
// moves later attempts to new sequences, so a reconciled
// NotApplied re-open never trips on the old row. Query failure
// is an error (callers fail closed — hold, never resend).
func (g *GrantStore) PriorAttemptAuth(ctx context.Context, tenant, namespace, opKey string,
	attemptSeq int, principal string) (bool, error) {
	var prior bool
	err := pgutil.InTenantTx(ctx, g.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM miniapp_effect_attempt_authz
WHERE tenant = $1 AND namespace = $2 AND op_key = $3 AND attempt = $4 AND principal = $5)`,
			tenant, namespace, opKey, attemptSeq, principal).Scan(&prior)
	})
	if err != nil {
		return false, err
	}
	return prior, nil
}
