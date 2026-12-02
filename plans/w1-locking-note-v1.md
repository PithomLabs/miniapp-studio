# W1 Locking-Hierarchy Note v1 (G4)

**Version:** v1 (this file: `plans/w1-locking-note-v1.md`; first version).
**Status:** precedes all P4 production wiring (overlay §I requirement).
**Scope:** authority order, lease/fencing design, provider-idempotency audit,
journal rules, crash windows, guarantee language.

## 1. Authority order (frozen for W1)

1. Postgres leases + monotonically increasing fencing epochs: authoritative
   across orchestrator instances. Lease rows live in `studio.orch_leases`
   (migration 000038).
2. Per-Sprite in-process mutex: contention optimization only. One mutex per
   Sprite identity; a single global mutex is forbidden (it would serialize
   unrelated Sprites). The mutex never decides cross-instance correctness.
3. Every journal/state transition verifies current lease owner + fencing
   epoch inside the same transaction as the state write. A transition
   presenting a stale epoch is refused, never applied.

## 2. Lease design (mirrors migration 000038)

- Row per leased entity: `(entity_kind, entity_id)` → owner, epoch, expires.
- Acquire: insert-or-reacquire; a live owner keeps its epoch; an expired or
  absent lease transfers with `epoch = epoch + 1`. Epochs never decrease.
- Verify: `owner = me AND epoch = presented` in the transition's own tx.
- Release: owner clears only its own row; expiry lets others reacquire.
- Guarantee language: expiry bounds staleness; the epoch decides authority.
  An expired lease whose entity shows a higher epoch elsewhere is fenced
  out, even if the old owner still believes it holds the lease.

## 3. Fly provider-idempotency audit (evidence, not assumption)

Audited `fly/sprites.go` adapter verbs + `sprites-go` client surface:
CreateSprite, GetSprite, DeleteSprite, UpdateURLSettings, CreateService,
GetService, DeleteService, Exec, WriteFile, CreateCheckpoint,
RestoreCheckpoint, GetNetworkPolicy, UpdateNetworkPolicy. Finding: NO
provider call accepts an idempotency key (`sprites-go` exposes none;
adapter signatures carry none). Studio-side per-intention keys
(`fly/lifecycle.go:63,325`) are enforced by us, not the provider.

Consequence: every provider effect goes through claim-check (dedup key
recorded before the call) + UNKNOWN-reconcile (ambiguous outcome becomes
an UNKNOWN record, never a blind retry). Same-key no-double-effect is
proven by OUR journal/dedup, never assumed from the vendor.

## 4. Journal rules

- Append-only; a transition commits if and only if its lease/epoch verifies.
- Executed-only effects post-effect (I-S13: decided ≠ executed): the journal
  records an effect after the provider confirms it, or records UNKNOWN.
- Refusals, cancellations, and voids are receipted with typed reasons (I-S5):
  a refused transition leaves evidence, never silence.

## 5. Crash windows and guarantees

| Window | Guarantee |
|---|---|
| Kill mid-lease-hold | New owner reacquires with higher epoch; stale owner's next transition refused |
| Crash after provider send, before receipt | UNKNOWN record; reconcile on evidence; no blind retry |
| Crash between outbox claim and dispatch | Claim expires; redispatch dedups on the outbox key |
| Orchestrator restart | Resume from committed journal position; uncommitted work replays idempotently |
| Concurrent acquirers, one entity | Exactly one owner per epoch; losers observe and back off |
| Clock skew across instances | Expiry uses Postgres `now()`; never instance wall clocks |

## 6. What this note does not do

It designs no W2 intake behavior, no approval semantics, and no deployment
flow. It constrains only ordering, ownership, and crash recovery for W1.
