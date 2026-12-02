// Package attest is the F0 durable attestations ledger: claims that a
// subject (today: a provider connection) was verified, by whom,
// on what evidence, and until when. Attestation rows are
// append-only (revocation is a flag); superseding means revoke +
// record anew. Capability refresh consumes live rows as its second
// authoritative source. Attestations describe verification — they
// grant nothing and gate no execution path.
package attest

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/secretspan"
	"github.com/PithomLabs/miniapp-studio/store"
)

// Subject kinds. Only connections exist today; the CHECK constraint
// in 000033 enumerates the same set.
const SubjectConnection = "connection"

// TTL bounds: attestations must bound their claim (no immortal
// verification), defaulting to a day.
const (
	DefaultTTL = 24 * time.Hour
	MaxTTL     = 30 * 24 * time.Hour
)

// Attestation is one recorded claim. Evidence carries
// identities-only notes (e.g. "live-list verified"); secret bytes
// must never be recorded (pinned by canary test).
type Attestation struct {
	ID         string
	Tenant     string
	Subject    string
	Provider   string
	Ref        string
	By         string
	Evidence   string
	AttestedAt time.Time
	ExpiresAt  time.Time
	Revoked    bool
}

// Service issues attestation calls against an application-role pool.
type Service struct {
	db *pgxpool.Pool
}

// New wires the service to its pool.
func New(db *pgxpool.Pool) (*Service, error) {
	if db == nil {
		return nil, fmt.Errorf("attest: pool is required")
	}
	return &Service{db: db}, nil
}

// Record stores one attestation and returns its id. The tenant is
// stamped from the authorized parameter, never client input.
func (s *Service) Record(ctx context.Context, tenant, subject, provider, ref, by, evidence string, ttl time.Duration) (string, error) {
	if tenant == "" || provider == "" || ref == "" || by == "" {
		return "", fmt.Errorf("attest: record requires tenant, provider, ref, and attester")
	}
	if subject == "" {
		subject = SubjectConnection
	}
	if subject != SubjectConnection {
		return "", fmt.Errorf("attest: unknown subject kind %q", subject)
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	if ttl > MaxTTL {
		return "", fmt.Errorf("attest: ttl exceeds %s", MaxTTL)
	}
	// Evidence is identities-only by contract; refuse
	// credential-shaped content at the owning boundary (the span
	// table is documented non-exhaustive — this is hygiene depth,
	// not total detection).
	if secretspan.MatchSecretSpan(evidence) || strings.Contains(evidence, "postgres://") {
		return "", fmt.Errorf("attest: evidence must not contain secret material")
	}
	id, err := store.RandomHex(16)
	if err != nil {
		return "", err
	}
	err = store.InTenantTx(ctx, s.db, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO studio.attestations (tenant_id, id, subject_kind, provider, subject_ref, attested_by, evidence, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now() + make_interval(secs => $8))`,
			tenant, id, subject, provider, ref, by, strings.TrimSpace(evidence), ttl.Seconds())
		return err
	})
	if err != nil {
		return "", fmt.Errorf("attest: record for tenant %s: %w", tenant, err)
	}
	return id, nil
}

// Revoke marks one attestation revoked. Unknown, already-revoked,
// or foreign-tenant ids fail uniformly (no enumeration oracle).
func (s *Service) Revoke(ctx context.Context, tenant, id string) error {
	if tenant == "" || id == "" {
		return fmt.Errorf("attest: revoke requires tenant and id")
	}
	var revoked bool
	err := store.InTenantTx(ctx, s.db, tenant, func(tx pgx.Tx) error {
		cmd, err := tx.Exec(ctx, `
UPDATE studio.attestations SET revoked_at = now()
WHERE tenant_id = $1 AND id = $2 AND revoked_at IS NULL`,
			tenant, id)
		if err != nil {
			return err
		}
		revoked = cmd.RowsAffected() == 1
		return nil
	})
	if err != nil {
		return fmt.Errorf("attest: revoke: %w", err)
	}
	if !revoked {
		return fmt.Errorf("attest: revoke: unknown or already revoked")
	}
	return nil
}

// List returns a tenant's attestations, newest first.
func (s *Service) List(ctx context.Context, tenant string) ([]Attestation, error) {
	if tenant == "" {
		return nil, fmt.Errorf("attest: list requires tenant")
	}
	var out []Attestation
	err := store.InTenantTx(ctx, s.db, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
SELECT id, tenant_id, subject_kind, provider, subject_ref, attested_by,
       evidence, attested_at, expires_at, revoked_at IS NOT NULL
FROM studio.attestations WHERE tenant_id = $1 ORDER BY attested_at DESC`, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a Attestation
			if err := rows.Scan(&a.ID, &a.Tenant, &a.Subject, &a.Provider, &a.Ref,
				&a.By, &a.Evidence, &a.AttestedAt, &a.ExpiresAt, &a.Revoked); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("attest: list: %w", err)
	}
	return out, nil
}

// Live returns a tenant's currently valid attestations
// (unexpired, unrevoked) for refresh consumption: the set of
// verified claims the snapshot may cite.
func (s *Service) Live(ctx context.Context, tenant string) ([]Attestation, error) {
	if tenant == "" {
		return nil, fmt.Errorf("attest: live requires tenant")
	}
	var out []Attestation
	err := store.InTenantTx(ctx, s.db, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
SELECT id, tenant_id, subject_kind, provider, subject_ref, attested_by,
       evidence, attested_at, expires_at, false
FROM studio.attestations
WHERE tenant_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY attested_at DESC`, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a Attestation
			if err := rows.Scan(&a.ID, &a.Tenant, &a.Subject, &a.Provider, &a.Ref,
				&a.By, &a.Evidence, &a.AttestedAt, &a.ExpiresAt, &a.Revoked); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("attest: live: %w", err)
	}
	return out, nil
}
