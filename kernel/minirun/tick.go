package minirun

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-kernel/idempotency"
)

// TickPolicy bounds duplicate handling for one-shot ticks.
type TickPolicy struct {
	// Await caps how long a duplicate waits for the winner's
	// outcome before failing loudly. Zero means a single attempt:
	// duplicates of a live in-progress tick fail immediately (an
	// EXPIRED lease still adopts immediately — adoption is not
	// waiting).
	Await time.Duration
	// Lease is the winner's hold: it must be positive (fail closed
	// — unbounded claims never issue). The winner renews it
	// automatically while the handler runs; duplicates may adopt
	// past its expiry (crashed winners recover by rule, never by
	// raw SQL).
	Lease time.Duration
}

// Tick executes one scheduled one-shot under a stable identity:
// the first claim wins and runs fn; concurrent or redelivered
// duplicates read the winner's committed outcome instead of
// re-executing; duplicates past a crashed winner's lease expiry
// ADOPT the tick (single-winner) and run it themselves. fn's
// returned bytes are the durable result; a nil error with empty
// bytes is a valid (empty) result, while a non-nil error fails the
// tick terminally.
//
// actor attributes the audit trail (required — unattributed ticks
// never claim). tenant/namespace/tickID must be stable across
// redeliveries of the same logical tick (e.g. the cron fire time) —
// unstable IDs fork effects instead of deduping them, and no library
// can detect that; name them carefully.
//
// Fencing: the winner holds generation N of a K6 lease and renews it
// while fn runs. If renewal fails (adopted, or store outage), the
// run's context cancels (in-flight provider calls abort) and the
// winner stands down WITHOUT completing — no provider call lands
// after fence loss, and no outcome is recorded without provable
// ownership.
func Tick(ctx context.Context, s *Stores, tenant, namespace, tickID, actor string, pol TickPolicy, fn TickFunc) (result []byte, duplicate bool, err error) {
	key := idempotency.Key{Tenant: tenant, Namespace: namespace, Key: tickID}
	if err := key.Validate(); err != nil {
		return nil, false, err
	}
	if actor == "" {
		return nil, false, fmt.Errorf("kernel: tick actor required (unattributed ticks never claim)")
	}
	if pol.Lease <= 0 {
		return nil, false, fmt.Errorf("kernel: tick lease must be positive")
	}
	if fn == nil {
		return nil, false, fmt.Errorf("kernel: tick handler required")
	}
	held, out, err := s.Idempotency.Claim(ctx, key, pol.Lease)
	if err != nil {
		return nil, false, err
	}
	if !held {
		return awaitOrAdopt(ctx, s, key, out, tenant, actor, tickID, pol, fn)
	}
	return runWinner(ctx, s, key, out.Generation, tenant, actor, tickID, pol.Lease, fn, "tick.started")
}

// runWinner runs fn as the holder of (key, generation): started
// audit, renewal loop, fenced completion. On fence loss the provider
// context cancels and NOTHING is recorded (stand down, loudly).
func runWinner(ctx context.Context, s *Stores, key idempotency.Key, generation int64, tenant, actor, tickID string, lease time.Duration, fn TickFunc, startEvent string) ([]byte, bool, error) {
	if err := emit(ctx, s, tenant, actor, startEvent, "ok",
		map[string]string{"tick": tickID}); err != nil {
		return nil, false, err
	}
	leaseCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	r := startRenewal(s.Idempotency, key, generation, lease, cancel)
	defer r.Stop()
	result, err := fn(HandlerCtx{Context: leaseCtx, stores: s})
	r.Stop()
	if r.Lost() {
		// Evidence joins the operation error (neither is lost).
		if aerr := emit(ctx, s, tenant, actor, "tick.fenced", "fenced",
			map[string]string{"tick": tickID}); aerr != nil {
			return nil, false, errors.Join(idempotency.ErrFenced, aerr)
		}
		return nil, false, idempotency.ErrFenced
	}
	// Final synchronous ownership proof before the write (a stale
	// winner adopted between the last renewal tick and now must not
	// record — its generation already lost).
	if err := s.Idempotency.Renew(ctx, key, generation, lease); err != nil {
		if aerr := emit(ctx, s, tenant, actor, "tick.fenced", "fenced",
			map[string]string{"tick": tickID}); aerr != nil {
			return nil, false, errors.Join(err, aerr)
		}
		return nil, false, err
	}
	if err != nil {
		failErr := s.Idempotency.Fail(ctx, key, err.Error())
		auditErr := emit(ctx, s, tenant, actor, "tick.failed", "failed",
			map[string]string{"tick": tickID, "error": err.Error()})
		if failErr != nil || auditErr != nil {
			return nil, false, errors.Join(err,
				wrapErr("fail-record", failErr), auditErr)
		}
		return nil, false, err
	}
	if err := s.Idempotency.Complete(ctx, key, result); err != nil {
		return nil, false, err
	}
	if err := emit(ctx, s, tenant, actor, "tick.completed", "ok",
		map[string]string{"tick": tickID}); err != nil {
		return nil, false, err
	}
	return result, false, nil
}

// awaitOrAdopt resolves a duplicate: decided outcomes replay;
// in-progress ticks await (bounded) while the lease is live and
// adopt past expiry (single-winner — losers keep awaiting or fail
// at the deadline, never double-execute).
func awaitOrAdopt(ctx context.Context, s *Stores, key idempotency.Key, first idempotency.Outcome, tenant, actor, tickID string, pol TickPolicy, fn TickFunc) ([]byte, bool, error) {
	deadline := time.Now().Add(pol.Await)
	out := first
	for {
		if out.Completed {
			return out.Result, true, nil
		}
		if out.Failed {
			return nil, true, fmt.Errorf("kernel: tick failed: %s", out.ErrText)
		}
		adopted, err := s.Idempotency.Adopt(ctx, key, pol.Lease)
		switch {
		case err == nil:
			// Adopted but unaudited: fail before running (the
			// lease expires and a later duplicate resumes —
			// never execute without the adoption record).
			if aerr := emit(ctx, s, tenant, actor, "tick.adopted", "ok", map[string]string{
				"tick": tickID, "generation": fmt.Sprintf("%d", adopted.Generation),
			}); aerr != nil {
				return nil, true, aerr
			}
			res, _, err := runWinner(ctx, s, key, adopted.Generation, tenant, actor, tickID, pol.Lease, fn, "tick.redriven")
			return res, false, err
		case errors.Is(err, idempotency.ErrAlreadyDecided):
			out, err = s.Idempotency.Lookup(ctx, key)
			if err != nil {
				return nil, true, err
			}
			continue
		case errors.Is(err, idempotency.ErrLeaseHeld):
			// Live lease: await the winner (bounded).
		case errors.Is(err, idempotency.ErrNoClaim):
			// Winner vanished mid-flight (impossible via the API —
			// claims never delete): re-claim once, else fail loud.
			held, fresh, err := s.Idempotency.Claim(ctx, key, pol.Lease)
			if err != nil {
				return nil, true, err
			}
			if held {
				return runWinner(ctx, s, key, fresh.Generation, tenant, actor, tickID, pol.Lease, fn, "tick.redriven")
			}
			out = fresh
			continue
		default:
			return nil, true, err
		}
		if time.Now().After(deadline) {
			return nil, true, fmt.Errorf("kernel: tick still in progress after %s", pol.Await)
		}
		select {
		case <-ctx.Done():
			return nil, true, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
		out, err = s.Idempotency.Lookup(ctx, key)
		if err != nil {
			return nil, true, err
		}
	}
}
