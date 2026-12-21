package orch

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// SetCeiling creates or replaces the ceiling for (tenant, scope, unit).
func SetCeiling(ctx context.Context, db DBTX, tenant, scope, unit string, ceiling int64) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if !ValidUnit(unit) {
		return fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if ceiling < 0 {
		return fmt.Errorf("orch: budget ceiling must be >= 0")
	}
	_, err := db.Exec(ctx, `
INSERT INTO studio.orch_budgets (tenant_id, scope, unit, ceiling, consumed, updated_at)
VALUES ($1, $2, $3, $4, 0, now())
ON CONFLICT (tenant_id, scope, unit) DO UPDATE SET ceiling = excluded.ceiling, updated_at = now()`,
		tenant, scope, unit, ceiling)
	return err
}

// TryConsume charges delta against the ceiling, atomically. Missing budget
// rows refuse (fail closed: no budget configured, no spend). Over-ceiling
// charges refuse with ErrBudgetExhausted. Non-positive deltas are rejected.
func TryConsume(ctx context.Context, db DBTX, tenant, scope, unit string, delta int64) (int64, error) {
	if err := checkTenantID(tenant); err != nil {
		return 0, err
	}
	if !ValidUnit(unit) {
		return 0, fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if delta <= 0 {
		return 0, fmt.Errorf("orch: consume delta must be > 0")
	}
	var consumed int64
	err := db.QueryRow(ctx, `
UPDATE studio.orch_budgets SET consumed = consumed + $1, updated_at = now()
WHERE tenant_id = $2 AND scope = $3 AND unit = $4 AND consumed + $1 <= ceiling
RETURNING consumed`,
		delta, tenant, scope, unit).Scan(&consumed)
	if err == nil {
		return consumed, nil
	}
	var exists bool
	if qerr := db.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM studio.orch_budgets WHERE tenant_id = $1 AND scope = $2 AND unit = $3)`,
		tenant, scope, unit).Scan(&exists); qerr != nil {
		return 0, qerr
	}
	if !exists {
		return 0, fmt.Errorf("%w: %s/%s/%s", ErrNoBudget, tenant, scope, unit)
	}
	return 0, fmt.Errorf("%w: %s/%s/%s", ErrBudgetExhausted, tenant, scope, unit)
}

// PrecheckSpend reports whether delta would fit under the
// ceiling, without consuming anything (the PRE half of the
// pre/during enforcement API; TryConsume is DURING). Missing
// rows refuse with ErrNoBudget, over-ceiling asks with
// ErrBudgetExhausted — the same failures consumption would
// hit, so callers can gate before doing work. Non-negative
// deltas only (zero asks always fit an existing envelope).
// Like all budget reads, the answer is advisory at check
// time; the guarded UPDATE in TryConsume is the arbiter.
func PrecheckSpend(ctx context.Context, db DBTX, tenant, scope, unit string, delta int64) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	if !ValidUnit(unit) {
		return fmt.Errorf("orch: unknown budget unit %q", unit)
	}
	if delta < 0 {
		return fmt.Errorf("orch: precheck delta must be >= 0")
	}
	var ceiling, consumed int64
	err := db.QueryRow(ctx, `SELECT ceiling, consumed FROM studio.orch_budgets
		WHERE tenant_id = $1 AND scope = $2 AND unit = $3`,
		tenant, scope, unit).Scan(&ceiling, &consumed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: %s/%s/%s", ErrNoBudget, tenant, scope, unit)
		}
		return err
	}
	if consumed+delta > ceiling {
		return fmt.Errorf("%w: %s/%s/%s", ErrBudgetExhausted, tenant, scope, unit)
	}
	return nil
}

// Agent execution envelope (ARD-11 / PH3-06).
//
// The envelope is a fixed set of named dimensions stored as ordinary
// studio.orch_budgets rows (scope "agent.<dimension>", one canonical unit
// each). There is no second ledger and no parallel budget service: ceiling
// provisioning, guarded atomic consumption and tenant scoping are exactly
// the existing SetCeiling/TryConsume/PrecheckSpend authority. A dimension
// with no row is unbounded, so RequireEnvelope denies until every
// dimension has been provisioned (default deny, never default unlimited).
type EnvelopeDimension string

const (
	DimTurns       EnvelopeDimension = "turns"
	DimToolCalls   EnvelopeDimension = "tool_calls"
	DimPeerCalls   EnvelopeDimension = "peer_calls"
	DimFanout      EnvelopeDimension = "fanout"
	DimConcurrency EnvelopeDimension = "concurrency"
	DimRetries     EnvelopeDimension = "retries"
	DimRecursion   EnvelopeDimension = "recursion"
	DimWallClock   EnvelopeDimension = "wall_clock"
	DimTokens      EnvelopeDimension = "tokens"
	DimSpend       EnvelopeDimension = "spend"
)

const envelopeScopePrefix = "agent."

// EnvelopeDimensions returns the complete required set in a stable
// order. Every element must be provisioned; the list is the definition
// of "bounded agent work", so adding a dimension is a deliberate edit.
func EnvelopeDimensions() []EnvelopeDimension {
	return []EnvelopeDimension{
		DimTurns, DimToolCalls, DimPeerCalls, DimFanout, DimConcurrency,
		DimRetries, DimRecursion, DimWallClock, DimTokens, DimSpend,
	}
}

// Scope is the orch_budgets scope for this dimension.
func (d EnvelopeDimension) Scope() string { return envelopeScopePrefix + string(d) }

// Unit is the one canonical unit per dimension: durations are
// milliseconds, model usage is tokens, money is minor units and every
// other dimension is a count.
func (d EnvelopeDimension) Unit() (string, error) {
	switch d {
	case DimWallClock:
		return UnitMilliseconds, nil
	case DimTokens:
		return UnitTokens, nil
	case DimSpend:
		return UnitMinor, nil
	case DimTurns, DimToolCalls, DimPeerCalls, DimFanout, DimConcurrency, DimRetries, DimRecursion:
		return UnitCounts, nil
	default:
		return "", fmt.Errorf("orch: unknown envelope dimension %q", d)
	}
}

// SetEnvelopeCeiling provisions (or replaces) one dimension's ceiling.
func SetEnvelopeCeiling(ctx context.Context, db DBTX, tenant string, d EnvelopeDimension, ceiling int64) error {
	unit, err := d.Unit()
	if err != nil {
		return err
	}
	return SetCeiling(ctx, db, tenant, d.Scope(), unit, ceiling)
}

// ConsumeEnvelope atomically charges delta against one dimension. Missing
// dimension or exhausted ceiling refuses; the guarded UPDATE in TryConsume
// is the arbiter under concurrency.
func ConsumeEnvelope(ctx context.Context, db DBTX, tenant string, d EnvelopeDimension, delta int64) (int64, error) {
	unit, err := d.Unit()
	if err != nil {
		return 0, err
	}
	return TryConsume(ctx, db, tenant, d.Scope(), unit, delta)
}

// RequireEnvelope denies unless every dimension is provisioned. Call it
// before starting agent work; a missing row would otherwise be an
// unbounded dimension.
func RequireEnvelope(ctx context.Context, db DBTX, tenant string) error {
	for _, d := range EnvelopeDimensions() {
		unit, err := d.Unit()
		if err != nil {
			return err
		}
		if err := PrecheckSpend(ctx, db, tenant, d.Scope(), unit, 0); err != nil {
			return fmt.Errorf("orch: envelope %s: %w", d, err)
		}
	}
	return nil
}

// EnvelopeEntry is one read-only envelope row.
type EnvelopeEntry struct {
	Dimension EnvelopeDimension `json:"dimension"`
	Unit      string            `json:"unit"`
	Ceiling   int64             `json:"ceiling"`
	Consumed  int64             `json:"consumed"`
}

// EnvelopeStatus lists the provisioned dimensions (read-only; used by
// budget_status). Dimensions absent from the result are unbounded and
// must be treated as denied.
func EnvelopeStatus(ctx context.Context, db DBTX, tenant string) ([]EnvelopeEntry, error) {
	if err := checkTenantID(tenant); err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT scope, unit, ceiling, consumed
FROM studio.orch_budgets WHERE tenant_id = $1 AND scope LIKE 'agent.%'
ORDER BY scope`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EnvelopeEntry
	for rows.Next() {
		var scope string
		var e EnvelopeEntry
		if err := rows.Scan(&scope, &e.Unit, &e.Ceiling, &e.Consumed); err != nil {
			return nil, err
		}
		e.Dimension = EnvelopeDimension(scope[len(envelopeScopePrefix):])
		out = append(out, e)
	}
	return out, rows.Err()
}
