# W0 Record — Durable Scheduler + Bridge Model (Finding B, spec)

Date: 2026-12-01. Status: specified; measurements pending owner
probes; provisioning/ownership recorded in W1 per finding B.6.

## Ownership (frozen)

The always-on orchestrator (managed Fly Machine) owns: the durable
schedule, per-connection/folder poll cursors, leases, dedup keys,
retry state, and reconciliation. The Sprite-based Box Bridge owns
nothing durable — it executes dispatched poll jobs and returns
frozen material + evidence.

## Tick design (I-D7 pattern, adapted)

- Poll is a dispatched Class B job, never an in-process Sprite
  timer: the orchestrator's durable scheduler claims due poll
  rows (FOR UPDATE SKIP LOCKED, sender precedent), invokes or
  wakes the bridge, and settles the row on the bridge result.
- Busy-guard per connection/folder (one in-flight poll per
  cursor); bounded attempt history per cursor; external wake
  request wakes a sleeping bridge Sprite before dispatch.
- cursors advance only on committed results. Commit shape (one
  transaction): `UPDATE poll_cursors SET cursor, updated_at`
  + `INSERT` normalized events (deduped by provider event ID +
  Box file identity/version). Crash between bridge result and
  commit replays the poll; commit makes it effective once.
- Webhooks (if W0 proves support + scopes): acceleration only.
  Every webhook event re-enters the same dedup + cursor path;
  poll/reconciliation remains the correctness path, so overlap
  collapses to one task and gaps self-heal.

## Bridge constraints (frozen)

- Dedicated bridge identity per tenant/workspace/connection
  boundary; isolated bridge Sprite; never cross-tenant, never
  per-task. Exact provisioning point recorded in W1.
- Gateway-only, least-privilege, read-only, folder-scoped Box
  access (I-D1 ladder minus direct/local per §11.4). The bridge
  returns frozen prompt material + evidence, never broad
  connector credentials; the generator receives frozen bundles
  only (see prompt-transport.md).
- Bootstrap modeled on a setup script + zero-secret check
  (I-D11); per-connection allow-listing verified, never
  allow-all.

## Poll interval (measured default, not a guarantee)

"~30s" is the probe value. Production value is set from W0
measurements (Box rate limits, p50/p99 poll latency, cost per
poll/day) with a config knob + runbook note. If limits forbid a
useful interval, webhooks (if proven) or a longer interval with
documented detection-latency SLO applies — recorded, not assumed.

## Failure modes (must-hold table)

| Event | Required behavior |
|---|---|
| Missed tick / orchestrator restart | Next tick resumes from committed cursor; no loss, no dup |
| Poll/webhook overlap | Dedup keys collapse to one task |
| Rate limit / transient error | Backoff with jitter; cursor unmoved; attempt recorded |
| Bridge unreachable / asleep | Wake attempt, then backoff; row stays queued, no burn on wake-only waits |
| Mid-poll crash after bridge result | Re-poll replays; commit dedups; generator never sees partial bundles |
