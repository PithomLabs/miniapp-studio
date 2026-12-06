# SetVersion unbounded-commit — tracked production correctness item v1
date-utc: 2026-12-04 — status: SPECIFIED, NOT IMPLEMENTED (P7-4 default per review §F)

## Defect (proven, not theoretical)
`migratedb/ops.go:SetVersion` wraps BeginTx + TRUNCATE + INSERT +
Commit in `withDeadline(60s)` and claims the marker write is
"bounded as a unit". The claim is false for the final step:
`database/sql.Tx.Commit()` takes no context, so a server that
never answers the COMMIT hangs past every deadline. S5 proved it
live: store's `TestMigrateDownRoundTrip` sat 7+ minutes inside
`SetVersion → Tx.Commit` (devtest.log goroutine dump) with a 60s
OpTimeout that could not fire it.

## Why a naive timer is wrong
Wrapping Commit in a goroutine + select only bounds the WAIT, not
the outcome: a timed-out commit may still have landed server-side
(TRUNCATE+INSERT all-or-nothing in one tx). Reporting "rolled
back" on timeout would be a lie; retrying blindly risks double
application (mitigated here only because the marker write is
idempotent-by-shape — TRUNCATE+INSERT converges — but callers
must not rely on luck).

## Required fix shape (for the owning mandate)
1. Run Commit in a goroutine; select on completion vs ctx.Done().
2. On timeout: poison the driver (existing `poisoned` flag),
   close the connection (never reuse an ambiguous tx), and
   reconcile over a FRESH connection: read the version table.
   Marker row present → committed (record + proceed).
   Marker absent → not committed (safe to retry once, then fail).
   Reconcile unreadable → report UNKNOWN (never definite
   rollback), poison, surface to operator.
3. Soundness note: single-tx TRUNCATE+INSERT makes read-based
   reconcile decisive (no partial state exists server-side).

## Acceptance tests (must all exist before close)
- Normal commit path unchanged (existing tests green).
- Commit failure before persistence → definite error, retry works.
- Ambiguous commit (kill -9 proxy / blackhole at COMMIT) →
  reconcile reports the TRUE outcome via independent conn.
- Reconcile-unreadable → UNKNOWN reported, driver poisoned, no
  retry, no false rollback claim.
- Concurrent SetVersion callers cannot interleave markers.

## Blast radius + why separate
`migratedb` is the production migration driver (framework +
Studio chains, owner-terminal migrate, every test bootstrap). A
concurrency + ambiguity-semantics change there needs its own
mandate, review, and rollout — not a line item inside a testing
overhaul. Nothing in P7-4 depends on this fix; P7-4's migration
tests run on healthy local clusters where commit returns in ms.
