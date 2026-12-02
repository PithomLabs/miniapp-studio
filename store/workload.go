package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/receipts"
)

// WorkloadIdentity is one platform principal for a Miniapp workload,
// resolved from an opaque bearer token. The identity is the
// principal; the token merely authenticates it. TenantID comes from
// the database, never the caller.
type WorkloadIdentity struct {
	ID        string
	TenantID  string
	BindingID string
	ExpiresAt time.Time
}

// ErrWorkloadRefused reports that workload_identity_issue's guards
// declined: the binding is missing, deactivated, or the expiry is
// out of bounds. Callers map it to 401, never 500.
var ErrWorkloadRefused = errors.New("store: workload issue refused (binding not provisioned?)")

// ErrNoWorkload reports an unknown, expired, or revoked token.
// Callers map it to unauthenticated without distinguishing why.
var ErrNoWorkload = errors.New("store: no such workload identity")

// WithEmitter attaches audit emission to workload issue/revoke. The
// emitter writes inside the state transaction: audit rolls back with
// state (no silent loss), and emission failure fails the operation.
func (s *Store) WithEmitter(e *receipts.Emitter) *Store {
	s.emit = e
	return s
}

// IssueWorkload mints one workload identity for a provisioned
// (tenant, binding) pair and returns the plaintext token exactly
// once. ttl bounds the token lifetime (the database caps it at 30
// days); non-positive ttl is refused. The binding must exist and be
// active or issuance fails closed.
func (s *Store) IssueWorkload(ctx context.Context, tenantID, bindingID string, ttl time.Duration) (string, WorkloadIdentity, error) {
	if tenantID == "" || bindingID == "" {
		return "", WorkloadIdentity{}, fmt.Errorf("store: tenant and binding are required")
	}
	if ttl <= 0 {
		return "", WorkloadIdentity{}, fmt.Errorf("store: workload ttl must be positive")
	}
	token, err := MintToken()
	if err != nil {
		return "", WorkloadIdentity{}, err
	}
	id, err := RandomHex(16)
	if err != nil {
		return "", WorkloadIdentity{}, err
	}
	expires := time.Now().UTC().Add(ttl)
	var out WorkloadIdentity
	err = InTenantTx(ctx, s.pool, tenantID, func(tx pgx.Tx) error {
		var created sql.NullString
		if err := tx.QueryRow(ctx,
			`SELECT studio.workload_identity_issue($1, $2, $3, $4, $5)`,
			id, HashToken(token), tenantID, bindingID, expires,
		).Scan(&created); err != nil {
			return fmt.Errorf("store: issue workload: %w", err)
		}
		// The function returns NULL (never zero rows) when guards refuse.
		if !created.Valid {
			return ErrWorkloadRefused
		}
		out = WorkloadIdentity{ID: id, TenantID: tenantID, BindingID: bindingID, ExpiresAt: expires}
		return s.emitWorkload(ctx, tx, tenantID, "workload.issued", "ok", map[string]string{"binding": bindingID, "identity": id})
	})
	if err != nil {
		return "", WorkloadIdentity{}, err
	}
	return token, out, nil
}

// LookupWorkload resolves one token hash through the SECURITY DEFINER
// function. It returns ErrNoWorkload for forged, expired, or revoked
// tokens. The returned TenantID is authoritative: callers MUST use it
// (comparing against the server-derived tenant, Admit-style) and must
// never accept a caller-supplied tenant alongside a workload token.
func (s *Store) LookupWorkload(ctx context.Context, tokenHash string) (WorkloadIdentity, error) {
	var out WorkloadIdentity
	err := s.pool.QueryRow(ctx,
		`SELECT id, tenant_id, binding_id, expires_at FROM studio.workload_identity_lookup($1)`, tokenHash,
	).Scan(&out.ID, &out.TenantID, &out.BindingID, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkloadIdentity{}, ErrNoWorkload
	}
	if err != nil {
		return WorkloadIdentity{}, fmt.Errorf("store: lookup workload: %w", err)
	}
	return out, nil
}

// RevokeWorkload marks one token revoked. Revoking an unknown token
// succeeds silently: revocation is idempotent by design.
func (s *Store) RevokeWorkload(ctx context.Context, tokenHash string) error {
	// Resolve tenant first (definer lookup needs no RLS context);
	// unknown tokens succeed silently with nothing to audit.
	id, err := s.LookupWorkload(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrNoWorkload) {
			return nil
		}
		return err
	}
	return InTenantTx(ctx, s.pool, id.TenantID, func(tx pgx.Tx) error {
		var revoked sql.NullBool
		if err := tx.QueryRow(ctx,
			`SELECT studio.workload_identity_revoke($1)`, tokenHash,
		).Scan(&revoked); err != nil {
			return fmt.Errorf("store: revoke workload: %w", err)
		}
		if !revoked.Valid {
			return nil
		}
		return s.emitWorkload(ctx, tx, id.TenantID, "workload.revoked", "ok", map[string]string{"identity": id.ID})
	})
}

func (s *Store) emitWorkload(ctx context.Context, tx pgx.Tx, tenant, action, outcome string, details map[string]string) error {
	if s.emit == nil {
		return nil
	}
	return s.emit.EmitTx(ctx, tx, receipts.Receipt{
		Tenant: tenant, Tool: receipts.ToolWorkload, Action: action, Outcome: outcome,
		Agent: "studio-workload", AuthorityKind: receipts.AuthorityOwner, AuthorityID: "local-operator",
		Details: details,
	})
}
