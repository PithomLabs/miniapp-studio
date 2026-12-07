// Package orch implements the W1 durable orchestrator spine: journal,
// transactional outbox, Postgres leases with fencing epochs, dedup,
// freeze switches, budgets, revocation checks, UNKNOWN quarantine,
// reaper, recovery, Bridge lifecycle, identity mapping, hold renewal,
// and the production lifecycle wiring.
//
// Design rules: stores compose inside caller transactions (all funcs take
// DBTX, satisfied by pgx.Tx and *pgxpool.Pool); RLS tenant scope comes
// from the caller's InTenantTx context; refusals are typed and receipted;
// nothing here provisions infrastructure or touches credentials.
package orch

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Typed refusals. Callers compare with errors.Is/As.
var (
	ErrHeld            = errors.New("orch: lease held by live owner")
	ErrFenced          = errors.New("orch: stale lease epoch fenced out")
	ErrRevoked         = errors.New("orch: grant revoked")
	ErrNoGrant         = errors.New("orch: no grant enrolled")
	ErrFrozen          = errors.New("orch: scope frozen")
	ErrBudgetExhausted = errors.New("orch: budget exhausted")
	ErrNoBudget        = errors.New("orch: no budget configured")
	ErrReservedTenant  = errors.New("orch: reserved tenant ID")
)

// ValidTenantID reports whether id may name a tenant: non-empty and not
// the control-plane marker (EmptyScopeNamespace). Every tenant-taking
// orch entry enforces this; tenant-creation paths (W2+) must enforce it
// too, so no real tenant can ever read control-plane rows as its own.
func ValidTenantID(id string) bool {
	return id != "" && id != EmptyScopeNamespace
}

// checkTenantID refuses reserved tenant IDs. Call first, before any SQL.
func checkTenantID(tenant string) error {
	if !ValidTenantID(tenant) {
		return fmt.Errorf("%w: %q", ErrReservedTenant, tenant)
	}
	return nil
}

// Budget units: the I-S6 canonical set, extended once by the
// Phase 1 schema review (plan2 §11) with Minor — integer USD
// cents, fixed-point by construction — because plan budget
// asks are money and no existing unit represents it.
const (
	UnitBytes        = "bytes"
	UnitTokens       = "tokens"
	UnitMilliseconds = "milliseconds"
	UnitCounts       = "counts"
	UnitMinor        = "minor"
)

// ValidUnit reports a canonical budget unit.
func ValidUnit(u string) bool {
	switch u {
	case UnitBytes, UnitTokens, UnitMilliseconds, UnitCounts, UnitMinor:
		return true
	}
	return false
}

// DBTX abstracts *pgxpool.Pool and pgx.Tx so orch stores compose inside
// caller transactions. RLS scope is the caller's responsibility.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
