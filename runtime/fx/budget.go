package fx

// Effect-time hard-budget checks (G1-04). Before EVERY provider send
// (each K7 try — a retry is new cost), the driver asks its
// BudgetChecker whether (tenant, scope) may spend. Exhaustion holds
// (never sends, never queues behind the pause); redelivery
// re-checks, so funding unpauses without intervention. A nil
// checker disables the gate (hosts without budgets — existing
// flows behave exactly as before).
//
// Layering: the interface is capability-scoped (fx's domain); the
// broker-backed implementation maps scope→budget row (broker's
// domain); the HOST injects it (execb.BindBudgets). fx never
// interprets broker grains; broker never sees capabilities.

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/broker"
)

// BudgetChecker gates cost-bearing sends. Implementations must be
// cheap, read-only, and safe to call per try; a nil error spends,
// any error holds with its evidence.
type BudgetChecker interface {
	CheckBudget(ctx context.Context, tenant, scope string) error
}

// brokerBudgets is the broker-backed BudgetChecker: scope names the
// budget row directly (capability IDs today; the G2 Mint path adds
// provider rollups without changing this seam).
type brokerBudgets struct {
	pool *pgxpool.Pool
}

// BrokerBudgets builds the broker-backed checker over pool.
func BrokerBudgets(pool *pgxpool.Pool) BudgetChecker {
	return &brokerBudgets{pool: pool}
}

// CheckBudget implements BudgetChecker.
func (b *brokerBudgets) CheckBudget(ctx context.Context, tenant, scope string) error {
	return broker.CheckBudget(ctx, b.pool, tenant, scope)
}

// SpendRecorder is the optional write side of the budget gate
// (G2-02): after a metered credentialed send applies, the
// driver records spend exactly once for that send. Recorded
// below from the broker budgets rows; replay of a CONFIRMED
// journal attempt never re-enters the send path, so recording
// cannot double-count an applied operation.
type SpendRecorder interface {
	RecordSpend(ctx context.Context, tenant, scope string, amountMinor int64) error
}

// RecordSpend implements SpendRecorder.
func (b *brokerBudgets) RecordSpend(ctx context.Context, tenant, scope string, amountMinor int64) error {
	return broker.RecordSpend(ctx, b.pool, tenant, scope, amountMinor)
}

// BudgetAuthority is the MANDATORY pre-send reservation contract. A
// provider attempt reserves atomically against the tenant cap before the
// send, settles exactly once when applied, releases on a confirmed no-send,
// and retains its hold on an unknown outcome. Implementations must be
// idempotent per reservationID and must fail closed when no cap exists.
type BudgetAuthority interface {
	// Reserve holds room for one attempt. amountMinor < 0 (ReserveAll)
	// holds all remaining room. Returns the held amount.
	Reserve(ctx context.Context, tenant, scope, reservationID string, amountMinor int64) (int64, error)
	// Settle converts the hold into spend exactly once (actual <= held).
	Settle(ctx context.Context, tenant, reservationID string, actualMinor int64) error
	// Release returns the hold without spend (confirmed no-send only).
	Release(ctx context.Context, tenant, reservationID string) error
}

// ReserveAll asks the authority to hold the scope's whole remaining cap.
const ReserveAll = int64(-1)

var _ BudgetAuthority = (*brokerBudgets)(nil)

func (b *brokerBudgets) Reserve(ctx context.Context, tenant, scope, reservationID string, amountMinor int64) (int64, error) {
	r, err := broker.Reserve(ctx, b.pool, tenant, scope, reservationID, amountMinor)
	return r.AmountMinor, err
}

func (b *brokerBudgets) Settle(ctx context.Context, tenant, reservationID string, actualMinor int64) error {
	// One canonical effect identity shared with the operator path: without it
	// a hold settled here would be invisible to the per-effect invariant.
	ek, ok := broker.EffectKey(reservationID)
	if !ok {
		return fmt.Errorf("fx: reservation %q has no effect identity", reservationID)
	}
	_, err := broker.SettleResultForEffect(ctx, b.pool, tenant, reservationID, ek, actualMinor)
	return err
}

func (b *brokerBudgets) Release(ctx context.Context, tenant, reservationID string) error {
	return broker.Release(ctx, b.pool, tenant, reservationID)
}
