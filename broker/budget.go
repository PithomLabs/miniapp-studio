package broker

// Hard cost budgets (G1-04): caps that pause new cost-bearing work.
// One row per (tenant, scope) in minor currency units. Absent row =
// unbounded (explicit adoption); spent >= cap = hard pause. The
// effect-time check (fx) calls CheckBudget before every provider
// send; spend RECORDING lands with the G2 Mint path (RecordSpend
// is provided + tested now as its hook). Pool-based free functions
// (no KEK: budgets are accounting, not crypto). Every op runs
// inside pgutil.InTenantTx (the inviolable tenant-context rule).

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/pgutil"
)

// BudgetExhaustedError reports a hard-paused scope: spent reached
// cap. Callers hold cost-bearing work (never send, never queue
// behind the pause — redelivery re-checks).
type BudgetExhaustedError struct {
	Tenant string
	Scope  string
	Spent  int64
	Cap    int64
}

func (e *BudgetExhaustedError) Error() string {
	return fmt.Sprintf("broker: budget exhausted for %s/%s (spent %d >= cap %d)",
		e.Tenant, e.Scope, e.Spent, e.Cap)
}

// Budget is one cap row.
type Budget struct {
	CapMinor   int64
	SpentMinor int64
}

// GetBudget reads one budget row. exists=false (nil error) means no
// cap adopted — the scope is unbounded.
func GetBudget(ctx context.Context, pool *pgxpool.Pool, tenant, scope string) (Budget, bool, error) {
	var b Budget
	var exists bool
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `SELECT cap_minor, spent_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2`, tenant, scope).Scan(&b.CapMinor, &b.SpentMinor)
		if qerr != nil {
			if qerr == pgx.ErrNoRows {
				return nil
			}
			return fmt.Errorf("broker: get budget: %w", qerr)
		}
		exists = true
		return nil
	})
	if err != nil {
		return Budget{}, false, err
	}
	return b, exists, nil
}

// SetBudget adopts or replaces the cap for one scope (spend kept).
// Negative caps refuse (a cap is a bound, never a debt).
func SetBudget(ctx context.Context, pool *pgxpool.Pool, tenant, scope string, capMinor int64) error {
	if scope == "" {
		return fmt.Errorf("broker: budget scope required")
	}
	if capMinor < 0 {
		return fmt.Errorf("broker: negative budget cap refused")
	}
	return pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO studio.broker_budgets
(tenant_id, scope, cap_minor, spent_minor, updated_at)
VALUES ($1, $2, $3, 0, now())
ON CONFLICT (tenant_id, scope) DO UPDATE SET
cap_minor = EXCLUDED.cap_minor, updated_at = now()`,
			tenant, scope, capMinor); err != nil {
			return fmt.Errorf("broker: set budget: %w", err)
		}
		return nil
	})
}

// RecordSpend adds minor units to one scope's spend. Scopes with no
// row stay rowless (unbounded scopes track nothing — no surprise
// rows). Negative amounts refuse. Atomic single-row update; the
// G2 Mint path calls this as spend commits.
func RecordSpend(ctx context.Context, pool *pgxpool.Pool, tenant, scope string, amountMinor int64) error {
	if amountMinor < 0 {
		return fmt.Errorf("broker: negative spend refused")
	}
	if amountMinor == 0 {
		return nil
	}
	return pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE studio.broker_budgets
SET spent_minor = spent_minor + $3, updated_at = now()
WHERE tenant_id = $1 AND scope = $2`, tenant, scope, amountMinor)
		if err != nil {
			return fmt.Errorf("broker: record spend: %w", err)
		}
		_ = tag // zero rows = unbounded scope: nothing to track
		return nil
	})
}

// CheckBudget enforces the hard pause: unbounded scopes pass; a
// present cap with spent >= cap fails with *BudgetExhaustedError
// (errors.As). Every cost-bearing send path checks before sending.
func CheckBudget(ctx context.Context, pool *pgxpool.Pool, tenant, scope string) error {
	b, exists, err := GetBudget(ctx, pool, tenant, scope)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if b.SpentMinor >= b.CapMinor {
		return &BudgetExhaustedError{Tenant: tenant, Scope: scope, Spent: b.SpentMinor, Cap: b.CapMinor}
	}
	return nil
}

// IsBudgetExhausted reports hard-pause refusals.
func IsBudgetExhausted(err error) bool {
	var be *BudgetExhaustedError
	return errors.As(err, &be)
}

// ErrBudgetUnconfigured reports a scope with no cap row. The reservation
// contract fails closed: absence is never implicit unlimited spending.
var ErrBudgetUnconfigured = errors.New("broker: no budget configured for scope")

// Reservation states.
const (
	ReservationReserved = "reserved"
	ReservationSettled  = "settled"
	ReservationReleased = "released"
)

// ReserveAll asks Reserve to hold the scope's whole remaining cap
// (conservative when the provider cost is not known before the send).
const ReserveAll = int64(-1)

// BudgetReservation is the durable pre-send hold.
type BudgetReservation struct {
	ID          string
	Scope       string
	AmountMinor int64
}

// Reserve atomically holds cap room before a provider send. amountMinor < 0
// (ReserveAll) holds all remaining room. Idempotent per reservationID: a
// repeated Reserve of a live reservation returns the original amount. A
// settled one refuses. A RELEASED one may be re-held: a release is only ever
// a proven no-send, and a crash-adopted retry of the same try identity must
// not wedge (the hold is new accounting, never a second charge). One
// transaction, budget row locked: concurrent reserves serialize and cannot
// oversubscribe.
func Reserve(ctx context.Context, pool *pgxpool.Pool, tenant, scope, reservationID string, amountMinor int64) (BudgetReservation, error) {
	if scope == "" || reservationID == "" {
		return BudgetReservation{}, fmt.Errorf("broker: reservation needs scope and id")
	}
	if amountMinor < ReserveAll {
		return BudgetReservation{}, fmt.Errorf("broker: invalid reservation amount %d", amountMinor)
	}
	var out BudgetReservation
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		// lockCap locks the budget row and returns the amount to hold.
		lockCap := func() (int64, error) {
			var capMinor, spentMinor, reservedMinor int64
			err := tx.QueryRow(ctx, `SELECT cap_minor, spent_minor, reserved_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2 FOR UPDATE`, tenant, scope).Scan(&capMinor, &spentMinor, &reservedMinor)
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, fmt.Errorf("%w: %s/%s", ErrBudgetUnconfigured, tenant, scope)
			}
			if err != nil {
				return 0, err
			}
			remaining := capMinor - spentMinor - reservedMinor
			amount := amountMinor
			if amount == ReserveAll {
				amount = remaining
			}
			if amount < 0 || remaining <= 0 || amount > remaining {
				return 0, &BudgetExhaustedError{Tenant: tenant, Scope: scope,
					Spent: spentMinor + reservedMinor, Cap: capMinor}
			}
			return amount, nil
		}
		bumpReserved := func(amount int64) error {
			if _, err := tx.Exec(ctx, `UPDATE studio.broker_budgets
SET reserved_minor = reserved_minor + $3, updated_at = now()
WHERE tenant_id = $1 AND scope = $2`, tenant, scope, amount); err != nil {
				return fmt.Errorf("broker: hold reservation: %w", err)
			}
			return nil
		}
		var priorAmount int64
		var priorState, priorScope string
		err := tx.QueryRow(ctx, `SELECT amount_minor, state, scope FROM studio.broker_budget_reservations
WHERE tenant_id = $1 AND reservation_id = $2 FOR UPDATE`, tenant, reservationID).Scan(&priorAmount, &priorState, &priorScope)
		if err == nil {
			if priorScope != scope {
				return fmt.Errorf("broker: reservation %q is bound to scope %q, not %q", reservationID, priorScope, scope)
			}
			switch priorState {
			case ReservationReserved:
				out = BudgetReservation{ID: reservationID, Scope: scope, AmountMinor: priorAmount}
				return nil
			case ReservationReleased:
				amount, lerr := lockCap()
				if lerr != nil {
					return lerr
				}
				if _, uerr := tx.Exec(ctx, `UPDATE studio.broker_budget_reservations
SET state = 'reserved', amount_minor = $3, updated_at = now() WHERE tenant_id = $1 AND reservation_id = $2`,
					tenant, reservationID, amount); uerr != nil {
					return uerr
				}
				if berr := bumpReserved(amount); berr != nil {
					return berr
				}
				out = BudgetReservation{ID: reservationID, Scope: scope, AmountMinor: amount}
				return nil
			default:
				return fmt.Errorf("broker: reservation %q is already %s", reservationID, priorState)
			}
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		amount, lerr := lockCap()
		if lerr != nil {
			return lerr
		}
		// Savepoint: a duplicate INSERT aborts the transaction, so the
		// convergence read is only possible after rolling back to here.
		// The budget bump below stays AFTER a successful insert so the
		// convergence path never double-counts the hold.
		if _, err := tx.Exec(ctx, `SAVEPOINT reserve_insert`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO studio.broker_budget_reservations
(tenant_id, reservation_id, scope, amount_minor, state) VALUES ($1, $2, $3, $4, 'reserved')`,
			tenant, reservationID, scope, amount); err != nil {
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
				return fmt.Errorf("broker: insert reservation: %w", err)
			}
			// Concurrent duplicate: converge on the winner's row instead of
			// surfacing a raw unique violation.
			if _, rerr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT reserve_insert`); rerr != nil {
				return rerr
			}
			var ra int64
			var rs, rscope string
			if rerr := tx.QueryRow(ctx, `SELECT amount_minor, state, scope FROM studio.broker_budget_reservations
WHERE tenant_id = $1 AND reservation_id = $2`, tenant, reservationID).Scan(&ra, &rs, &rscope); rerr != nil {
				return rerr
			}
			if rscope != scope || rs != ReservationReserved {
				return fmt.Errorf("broker: reservation %q concurrently %s under scope %q", reservationID, rs, rscope)
			}
			out = BudgetReservation{ID: reservationID, Scope: scope, AmountMinor: ra}
			return nil
		}
		if _, err := tx.Exec(ctx, `RELEASE SAVEPOINT reserve_insert`); err != nil {
			return err
		}
		if berr := bumpReserved(amount); berr != nil {
			return berr
		}
		out = BudgetReservation{ID: reservationID, Scope: scope, AmountMinor: amount}
		return nil
	})
	return out, err
}

// SettlementResult reports one settlement/release outcome so a caller can
// audit a real mutation distinctly from an idempotent no-op (AR-01).
type SettlementResult struct {
	ReservationID string
	Scope         string
	AmountMinor   int64
	ActualMinor   int64
	State         string
	// Already is true when the reservation was already in the requested
	// terminal state: nothing changed.
	Already bool
}

// Settle converts a live reservation into spend exactly once (compatibility
// wrapper; see SettleResult).
func Settle(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID string, actualMinor int64) error {
	_, err := SettleResult(ctx, pool, tenant, reservationID, actualMinor)
	return err
}

// EffectKey derives the canonical effect identity from a reservation id
// (tenant/namespace/key/attempt-N/try-M): everything before the final
// /attempt- segment. Every settlement path shares this one derivation.
func EffectKey(reservationID string) (string, bool) {
	i := strings.LastIndex(reservationID, "/attempt-")
	if i <= 0 {
		return "", false
	}
	return reservationID[:i], true
}

// ErrEffectAlreadySettled reports a second settlement for one effect identity
// (the database-enforced at-most-once invariant).
var ErrEffectAlreadySettled = errors.New("broker: effect already settled by another hold")

// SettleResult converts a live reservation into spend exactly once
// (compatibility wrapper without a per-effect identity; see
// SettleResultForEffect).
func SettleResult(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID string, actualMinor int64) (SettlementResult, error) {
	return settleResult(ctx, pool, tenant, reservationID, "", actualMinor)
}

// SettleResultForEffect is SettleResult with the per-effect identity: at most
// one reservation per (tenant, effectKey) can become spend, enforced by a
// partial unique index. Concurrent settlements of different holds of one
// effect therefore converge on exactly one winner; the loser gets
// ErrEffectAlreadySettled and its whole transaction (including the budget
// update) rolls back.
func SettleResultForEffect(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID, effectKey string, actualMinor int64) (SettlementResult, error) {
	if strings.TrimSpace(effectKey) == "" || len(effectKey) > 512 ||
		strings.ContainsFunc(effectKey, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return SettlementResult{}, fmt.Errorf("broker: effect identity required (printable, bounded)")
	}
	return settleResult(ctx, pool, tenant, reservationID, effectKey, actualMinor)
}

func settleResult(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID, effectKey string, actualMinor int64) (SettlementResult, error) {
	var out SettlementResult
	if actualMinor < 0 {
		return out, fmt.Errorf("broker: negative settlement refused")
	}
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		var scope, state string
		var amount int64
		var settled *int64
		var settledEffect *string
		err := tx.QueryRow(ctx, `SELECT scope, amount_minor, state, settled_minor, effect_key FROM studio.broker_budget_reservations
WHERE tenant_id = $1 AND reservation_id = $2 FOR UPDATE`, tenant, reservationID).Scan(&scope, &amount, &state, &settled, &settledEffect)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("broker: unknown reservation %q", reservationID)
		}
		if err != nil {
			return err
		}
		out = SettlementResult{ReservationID: reservationID, Scope: scope, AmountMinor: amount, State: state}
		switch state {
		case ReservationSettled:
			if settled == nil || *settled != actualMinor {
				got := "unknown"
				if settled != nil {
					got = fmt.Sprint(*settled)
				}
				return fmt.Errorf("broker: reservation %q already settled at %s, not %d", reservationID, got, actualMinor)
			}
			if effectKey != "" && (settledEffect == nil || *settledEffect != effectKey) {
				return fmt.Errorf("%w: %s", ErrEffectAlreadySettled, effectKey)
			}
			out.ActualMinor, out.Already = *settled, true
			return nil
		case ReservationReleased:
			return fmt.Errorf("broker: reservation %q was released", reservationID)
		}
		if actualMinor > amount {
			return fmt.Errorf("broker: settlement %d exceeds held %d", actualMinor, amount)
		}
		tag, err := tx.Exec(ctx, `UPDATE studio.broker_budgets
SET reserved_minor = reserved_minor - $3, spent_minor = spent_minor + $4, updated_at = now()
WHERE tenant_id = $1 AND scope = $2`, tenant, scope, amount, actualMinor)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("broker: budget row %s/%s missing at settlement", tenant, scope)
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.broker_budget_reservations
SET state = 'settled', settled_minor = $3, effect_key = NULLIF($4, ''), updated_at = now()
WHERE tenant_id = $1 AND reservation_id = $2`,
			tenant, reservationID, actualMinor, effectKey); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
				pgErr.ConstraintName == "broker_budget_reservations_one_settlement" {
				// The budget update above rolls back with this transaction.
				return fmt.Errorf("%w: %s", ErrEffectAlreadySettled, effectKey)
			}
			return err
		}
		out.ActualMinor, out.State = actualMinor, ReservationSettled
		return nil
	})
	return out, err
}

// Release returns a live reservation's room without recording spend
// (compatibility wrapper; see ReleaseResult).
func Release(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID string) error {
	_, err := ReleaseResult(ctx, pool, tenant, reservationID)
	return err
}

// ReleaseResult is the confirmed-no-send path: it returns the hold without
// spend. Re-release is a no-op reported as Already; releasing a settled
// reservation refuses.
func ReleaseResult(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID string) (SettlementResult, error) {
	var out SettlementResult
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		var scope, state string
		var amount int64
		err := tx.QueryRow(ctx, `SELECT scope, amount_minor, state FROM studio.broker_budget_reservations
WHERE tenant_id = $1 AND reservation_id = $2 FOR UPDATE`, tenant, reservationID).Scan(&scope, &amount, &state)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("broker: unknown reservation %q", reservationID)
		}
		if err != nil {
			return err
		}
		out = SettlementResult{ReservationID: reservationID, Scope: scope, AmountMinor: amount, State: state}
		switch state {
		case ReservationReleased:
			out.Already = true
			return nil
		case ReservationSettled:
			return fmt.Errorf("broker: reservation %q was settled", reservationID)
		}
		tag, err := tx.Exec(ctx, `UPDATE studio.broker_budgets
SET reserved_minor = reserved_minor - $3, updated_at = now()
WHERE tenant_id = $1 AND scope = $2`, tenant, scope, amount)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("broker: budget row %s/%s missing at release", tenant, scope)
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.broker_budget_reservations
SET state = 'released', updated_at = now() WHERE tenant_id = $1 AND reservation_id = $2`, tenant, reservationID); err != nil {
			return err
		}
		out.State = ReservationReleased
		return nil
	})
	return out, err
}

// BudgetReservationRow is one durable reservation record (read-only view;
// the reservation table stays the single hold authority).
type BudgetReservationRow struct {
	ReservationID string    `json:"reservation_id"`
	Scope         string    `json:"scope"`
	AmountMinor   int64     `json:"amount_minor"`
	State         string    `json:"state"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// GetReservation reads one reservation row. exists=false means unknown.
func GetReservation(ctx context.Context, pool *pgxpool.Pool, tenant, reservationID string) (BudgetReservationRow, bool, error) {
	var r BudgetReservationRow
	r.ReservationID = reservationID
	exists := false
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT reservation_id, scope, amount_minor, state, created_at, updated_at
FROM studio.broker_budget_reservations WHERE tenant_id = $1 AND reservation_id = $2`,
			tenant, reservationID).Scan(&r.ReservationID, &r.Scope, &r.AmountMinor, &r.State, &r.CreatedAt, &r.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BudgetReservationRow{}, false, nil
	}
	if err != nil {
		return BudgetReservationRow{}, false, err
	}
	exists = true
	return r, exists, nil
}

// ListReservations lists one tenant's reservations, optionally filtered to
// one state ("" = every state), oldest first. Read-only: it never mutates a
// hold or a budget row. Tenant-scoped by InTenantTx plus the explicit tenant
// predicate (the RLS policy is the second line, never the only one). An
// unknown state refuses loudly instead of silently returning zero rows.
func ListReservations(ctx context.Context, pool *pgxpool.Pool, tenant, state string) ([]BudgetReservationRow, error) {
	switch state {
	case "", ReservationReserved, ReservationSettled, ReservationReleased:
	default:
		return nil, fmt.Errorf("broker: unknown reservation state %q", state)
	}
	var out []BudgetReservationRow
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		q := `SELECT reservation_id, scope, amount_minor, state, created_at, updated_at
FROM studio.broker_budget_reservations WHERE tenant_id = $1`
		args := []any{tenant}
		if state != "" {
			q += ` AND state = $2`
			args = append(args, state)
		}
		q += ` ORDER BY created_at, reservation_id`
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return fmt.Errorf("broker: list reservations: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var r BudgetReservationRow
			if err := rows.Scan(&r.ReservationID, &r.Scope, &r.AmountMinor,
				&r.State, &r.CreatedAt, &r.UpdatedAt); err != nil {
				return fmt.Errorf("broker: scan reservation: %w", err)
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// EffectIdentityPreflight is the read-only migration preflight for 000005.
// It runs safely BEFORE and AFTER the migration (the effect_key column is
// detected, never assumed) and never rewrites data: a legacy identity that
// cannot be reconstructed is reported, not invented.
type EffectIdentityPreflight struct {
	Tenant string `json:"tenant"`
	// SettledLegacy are settled holds without an effect identity
	// (grandfathered by the partial index).
	SettledLegacy int64 `json:"settled_legacy"`
	// Reserved are live holds; settlement through EffectKey covers them.
	Reserved int64 `json:"reserved"`
	// Unparseable are reservation ids with no /attempt- segment: their effect
	// identity cannot be derived, so they are reported for manual handling.
	Unparseable int64 `json:"unparseable"`
	// DuplicateEffects are settled rows sharing one effect identity. The
	// unique index makes this impossible after 000005; a non-zero value
	// before the migration blocks it and needs reconciliation.
	DuplicateEffects int64 `json:"duplicate_effects"`
}

// PreflightEffectIdentity reports the legacy-data disposition for R25-01.
func PreflightEffectIdentity(ctx context.Context, pool *pgxpool.Pool, tenant string) (EffectIdentityPreflight, error) {
	rep := EffectIdentityPreflight{Tenant: tenant}
	err := pgutil.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		var hasEffect bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
WHERE table_schema = 'studio' AND table_name = 'broker_budget_reservations' AND column_name = 'effect_key')`).Scan(&hasEffect); err != nil {
			return err
		}
		q := `SELECT reservation_id, state, NULL::text FROM studio.broker_budget_reservations WHERE tenant_id = $1`
		if hasEffect {
			q = `SELECT reservation_id, state, effect_key FROM studio.broker_budget_reservations WHERE tenant_id = $1`
		}
		rows, err := tx.Query(ctx, q, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		seen := map[string]int64{}
		for rows.Next() {
			var id, state string
			var effect *string
			if err := rows.Scan(&id, &state, &effect); err != nil {
				return err
			}
			if _, ok := EffectKey(id); !ok {
				rep.Unparseable++
			}
			switch state {
			case ReservationReserved:
				rep.Reserved++
			case ReservationSettled:
				if effect == nil || *effect == "" {
					rep.SettledLegacy++
				} else {
					seen[*effect]++
				}
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, n := range seen {
			if n > 1 {
				rep.DuplicateEffects++
			}
		}
		return nil
	})
	return rep, err
}
