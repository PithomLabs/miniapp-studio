package pgstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// beforeDecide is the closure-1 test seam: when non-nil it runs
// INSIDE the DecideAtomic transaction after K6 verification and
// before the K5 decision (holding the K6 row lock). Production
// leaves it nil; same-package tests arm it to pause the old worker
// deterministically at exactly that point (race test) or to fail
// the bundle mid-transaction (crash-injection test — a non-nil
// return rolls everything back).
var beforeDecide func() error

// beforeBeginAttemptCommit is the rollback-test seam for
// BeginAttemptAtomic: it runs after the K5 state update and attempt insert,
// immediately before commit. A non-nil return rolls the K5 writes back.
// Production leaves it nil.
var beforeBeginAttemptCommit func() error

// lockSendPermitTx serializes external sends and ownership takeover for one
// effect identity. Adopt takes the same advisory lock, so a takeover cannot
// transfer generation while a send permit is held. Unlike a K6 row lock this
// does not block healthy lease renewal. Tick/batch K6 keys are managed by the
// lifecycle bundle under their own key identity and are not effect send keys.
func lockSendPermitTx(ctx context.Context, tx pgx.Tx, tenant, namespace, key string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		"fx-send\x1f"+tenant+"\x1f"+namespace, key)
	return err
}

// DecideAtomic implements minirun.AtomicEffectDecider: fenced
// decide + receipt + audit as ONE transaction (the closure-1 K6↔K5
// binding). Lock order is fixed K6→K5 (documented deadlock-freedom:
// every tx in the adapter takes K6 before K5, never the reverse).
// Verify-then-decide is one atomic step, never two checks: an
// adopter either blocks on the K6 lock (old worker commits first)
// or commits first (the old worker's in-tx re-read mismatches →
// ErrFenced, zero writes). Attempt-number fencing stays beneath as
// defense in depth.
func (s *Store) DecideAtomic(ctx context.Context, d minirun.AtomicDecision) error {
	if err := d.Op.Validate(); err != nil {
		return err
	}
	switch d.Outcome {
	case journal.StateConfirmed, journal.StateFailed, journal.StateUnknown:
	default:
		return fmt.Errorf("kernel: outcome %q not terminal", d.Outcome)
	}
	if strings.TrimSpace(d.Evidence) == "" {
		return fmt.Errorf("kernel: decide requires decision evidence (a reasonless decision is H10's hole)")
	}
	tx, err := beginTenantTx(ctx, s.pool, d.Op.Tenant)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// 1. K6 first: lock + re-verify the fence inside the tx.
	var gen int64
	var completed, failed bool
	err = tx.QueryRow(ctx, `
SELECT generation, completed, failed FROM kernel_idempotency
WHERE tenant = $1 AND namespace = $2 AND key = $3 FOR UPDATE`,
		d.Op.Tenant, d.Op.Namespace, d.Op.Key).Scan(&gen, &completed, &failed)
	if err != nil {
		if err == pgx.ErrNoRows {
			return idempotency.ErrNoClaim
		}
		return err
	}
	if completed || failed || gen != d.FenceGeneration {
		return idempotency.ErrFenced
	}
	if beforeDecide != nil {
		if err := beforeDecide(); err != nil {
			return err
		}
	}
	// 2. K5 second: lock + mirror Decide's transition rules.
	var state string
	var latest int
	err = tx.QueryRow(ctx, `
SELECT e.state, (SELECT max(a.attempt) FROM kernel_attempts a
 WHERE a.tenant = e.tenant AND a.namespace = e.namespace AND a.op = e.op)
FROM kernel_effects e WHERE e.tenant = $1 AND e.namespace = $2 AND e.op = $3 FOR UPDATE`,
		d.Op.Tenant, d.Op.Namespace, d.Op.Key).Scan(&state, &latest)
	if err != nil {
		if err == pgx.ErrNoRows {
			return journal.ErrNoEffect
		}
		return err
	}
	if state != journal.StateAttempting {
		return &journal.ErrBadTransition{From: state, Op: "decide"}
	}
	if latest != d.Attempt {
		return journal.ErrFenced
	}
	atag, err := tx.Exec(ctx, `
UPDATE kernel_attempts SET state = $4, close_evidence = $5
WHERE tenant = $1 AND namespace = $2 AND op = $3 AND attempt = $6 AND state = 'ATTEMPTING'`,
		d.Op.Tenant, d.Op.Namespace, d.Op.Key, d.Outcome, d.Evidence, d.Attempt)
	if err != nil {
		return err
	}
	if atag.RowsAffected() != 1 {
		return journal.ErrFenced
	}
	tag, err := tx.Exec(ctx, `
UPDATE kernel_effects SET state = $4, version = version + 1, updated_at = now()
WHERE tenant = $1 AND namespace = $2 AND op = $3 AND state = 'ATTEMPTING'`,
		d.Op.Tenant, d.Op.Namespace, d.Op.Key, d.Outcome)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return journal.ErrFenced
	}
	// 3. Receipt + audit inside the same tx (crash between pairs
	// becomes impossible — rollback leaves zero writes). Both rows
	// validate exactly like the interface impls (parity — the tx
	// never persists what Append would refuse), and receipt
	// write-once errors like Append (a duplicate is a fencing bug
	// upstream, never a silent skip).
	ev, err := json.Marshal(map[string]string{"evidence": d.Evidence})
	if err != nil {
		return fmt.Errorf("kernel: receipt encode: %w", err)
	}
	digest := minirun.EffectDigest(d.Op, d.Attempt, d.Outcome, d.Evidence)
	if err := (receipts.Receipt{
		Outcome: d.Outcome, Evidence: map[string]string{"evidence": d.Evidence},
		At: time.Now(), Actor: d.Actor, Digest: digest,
	}).Validate(); err != nil {
		return err
	}
	var wrote bool
	err = tx.QueryRow(ctx, `
INSERT INTO kernel_receipts AS r (tenant, namespace, op, attempt, outcome, evidence, at, actor, digest)
VALUES ($1, $2, $3, $4, $5, $6, now(), $7, $8)
ON CONFLICT (tenant, namespace, op, attempt) DO NOTHING
RETURNING true`,
		d.Op.Tenant, d.Op.Namespace, d.Op.Key, d.Attempt, d.Outcome, ev, d.Actor, digest).Scan(&wrote)
	if err != nil {
		if err == pgx.ErrNoRows {
			return receipts.ErrDuplicateReceipt
		}
		return err
	}
	details, err := json.Marshal(d.AuditDetails)
	if err != nil {
		return fmt.Errorf("kernel: audit encode: %w", err)
	}
	if err := (audit.Event{
		Tenant: d.Op.Tenant, Actor: d.Actor, Action: "effect.decided",
		Outcome: "ok", Details: d.AuditDetails, At: time.Now(),
		Object: d.Audit.Object, CorrelationID: d.Audit.Correlation,
		Provenance: d.Audit.Provenance,
	}).Validate(); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO kernel_audit_events
 (tenant, actor, action, outcome, details, at, object, correlation_id, provenance, digest)
VALUES ($1, $2, 'effect.decided', 'ok', $3, now(), $4, $5, $6, $7)`,
		d.Op.Tenant, d.Actor, details, d.Audit.Object, d.Audit.Correlation, d.Audit.Provenance, digest); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// BeginAttemptAtomic implements minirun.AtomicEffectBinder: verify the K6
// ownership row and perform the K5 PENDING→ATTEMPTING transition in one
// tenant transaction in fixed K6→K5 lock order. No schema migration is
// required: kernel_idempotency.generation already carries ownership.
func (s *Store) BeginAttemptAtomic(ctx context.Context, op minirun.Key, generation int64) (journal.Attempt, error) {
	var zero journal.Attempt
	if err := op.Validate(); err != nil {
		return zero, err
	}
	if generation <= 0 {
		return zero, idempotency.ErrFenced
	}
	tx, err := beginTenantTx(ctx, s.pool, op.Tenant)
	if err != nil {
		return zero, err
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		_ = tx.Rollback(rbCtx)
	}()

	var gen int64
	var completed, failed bool
	err = tx.QueryRow(ctx, `
SELECT generation, completed, failed FROM kernel_idempotency
WHERE tenant = $1 AND namespace = $2 AND key = $3 FOR UPDATE`,
		op.Tenant, op.Namespace, op.Key).Scan(&gen, &completed, &failed)
	if err != nil {
		if err == pgx.ErrNoRows {
			return zero, idempotency.ErrNoClaim
		}
		return zero, err
	}
	if completed || failed || gen != generation {
		return zero, idempotency.ErrFenced
	}

	att, err := beginAttemptTx(ctx, tx, journal.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key})
	if err != nil {
		return zero, err
	}
	if beforeBeginAttemptCommit != nil {
		if err := beforeBeginAttemptCommit(); err != nil {
			return zero, err
		}
	}
	commitCtx, cancelCommit := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancelCommit()
	if err := tx.Commit(commitCtx); err != nil {
		return zero, err
	}
	committed = true
	return att, nil
}

// WithSendPermit implements minirun.AtomicEffectSender. It holds a
// transaction-scoped advisory lock on the effect identity from before the
// ownership/lease check until after the callback returns. K6 Adopt takes the
// same advisory lock, so it cannot transfer ownership or start another send
// while this send may still result in an external action. Renewal does not
// take the advisory lock and can continue extending a healthy lease. Before
// releasing the lock the transaction refreshes lease_until under the same
// generation using clock_timestamp().
func (s *Store) WithSendPermit(ctx context.Context, op minirun.Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	if err := op.Validate(); err != nil {
		return err
	}
	if generation <= 0 {
		return idempotency.ErrFenced
	}
	if lease <= 0 {
		return fmt.Errorf("kernel: send permit lease must be positive")
	}
	if fn == nil {
		return fmt.Errorf("kernel: send permit callback required")
	}
	tx, err := beginTenantTx(ctx, s.pool, op.Tenant)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		_ = tx.Rollback(rbCtx)
	}()
	if err := lockSendPermitTx(ctx, tx, op.Tenant, op.Namespace, op.Key); err != nil {
		return err
	}

	var gen int64
	var completed, failed, live bool
	err = tx.QueryRow(ctx, `
SELECT generation, completed, failed, lease_until > clock_timestamp()
FROM kernel_idempotency
WHERE tenant = $1 AND namespace = $2 AND key = $3`,
		op.Tenant, op.Namespace, op.Key).Scan(&gen, &completed, &failed, &live)
	if err != nil {
		if err == pgx.ErrNoRows {
			return idempotency.ErrNoClaim
		}
		return err
	}
	if completed || failed || gen != generation {
		return fmt.Errorf("kernel: send permit refused: %w", idempotency.ErrFenced)
	}
	if !live {
		return fmt.Errorf("kernel: send permit refused (lease expired): %w", idempotency.ErrFenced)
	}

	callErr := fn(ctx)

	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	tag, rerr := tx.Exec(cleanupCtx, `
UPDATE kernel_idempotency
SET lease_until = clock_timestamp() + make_interval(secs => $4),
    updated_at = clock_timestamp()
WHERE tenant = $1 AND namespace = $2 AND key = $3 AND generation = $5
  AND NOT completed AND NOT failed`,
		op.Tenant, op.Namespace, op.Key, lease.Seconds(), generation)
	if rerr != nil {
		return errors.Join(callErr, fmt.Errorf("kernel: send permit lease refresh: %w", rerr))
	}
	if tag.RowsAffected() != 1 {
		return errors.Join(callErr, idempotency.ErrFenced)
	}
	commitCtx, cancelCommit := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancelCommit()
	if cerr := tx.Commit(commitCtx); cerr != nil {
		return errors.Join(callErr, fmt.Errorf("kernel: send permit commit: %w", cerr))
	}
	committed = true
	return callErr
}
