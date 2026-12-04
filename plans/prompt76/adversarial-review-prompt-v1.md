# Adversarial code review prompt v1 — RT-track + WU-RTD (prompt76/decision1)

Target SHA: `2b5ce5f16bec925d11b13d2e9980573e70c9406e` + uncommitted worktree.
Scope authority: `plans/prompt76/todo.md` (RT1–RT5, RTD1–RTD6, live legs).
Mandate: `plans/prompt76/decision1.md`. Plan: `plans/prompt76/decision1-plan-v1.md`.

## Role

You are a hostile senior reviewer (Go, Postgres, distributed systems). Assume
bugs exist. Your job is to FIND them, not to praise the design. Green tests
prove nothing until you have read the code they exercise and confirmed the
assertions bite. Every claim below must be verified against source, not
evidence prose.

## Scope (read all of it)

- `durable/` (types, memory, pgstore, runtime, migrate, migrations ×2, all tests)
- `river/resume.go`, `river/resume_test.go`, RT-track `river/` deltas
- `admit/` deltas: substrate, classbind, M13 pin, fixtures (4 new + victims)
- `policy/boundary.go` (durable core registration)
- Evidence: `plans/evidence/tech-boundary/{rt1,rt2,rt3,rt4,rt5,rt5-live,rtd1,rtd2,rtd3,rtd4,rtd5,rtd5-live,rtd6}-v1.log`
- `Taskfile.live.yml`, `plans/prompt76/todo.md` (box-check accuracy)

## Ground rules

1. Quote `file:line` for every finding. No vague concerns.
2. Severity per finding: BLOCKER (correctness/safety/isolation hole) /
   MAJOR (liveness, data loss, broken guarantee, dishonest test) /
   MINOR (clarity, dead code, weak margin).
3. For each finding: trigger (exact interleaving/input), consequence, fix sketch.
4. Re-run at least: full `go test ./durable/ -race`, the admit suite
   convergence check, and `task policy:check`. Report observed output.
5. Do NOT fix code. Do NOT expand scope (kernel/, w1pilot/, tools/ are frozen).

## Attack checklist (non-exhaustive — go beyond it)

**RTD6 consumed-step recovery.** The pointer-equality argument rests on
NextStep monotonicity — try to break it (crafted store states, definition
edits mid-flight, same-channel waits, multi-channel interleavings). Is
`-1` vs index `0` airtight in both backends? Does migration 000002 strand
in-flight v1 waits (backfilled `-1` never equals any index)? Was the retired
SKIP pin's coverage fully replaced by the new runtime test? Is the
deterministic-channel contract enforceable or wishful?

**Waits and timers.** Stored-deadline-wins: find an interleaving (spurious
wake, sweep + signal race, DST/leap-second, µs truncation at the due
boundary) that fires early, late, or never. Is µs truncation lossless for
all DueWakeups comparisons? Grace backstop: exactly which lost wakeups does
it heal, and which stay stuck?

**Fencing and redelivery.** Two overlapping turns (lease break): trace every
shared write (Checkpoint upsert, receipts per attempt, ParkWait re-park).
Can nondeterministic step code corrupt state? Do River snooze + middleware
snooze + durable BusyError compose or deadlock under adversarial timing?
Is the MaxAttempts sizing obligation sufficient AND stated everywhere it
must be? Is the single-process≡multi-process equivalence claim actually
true (any process-local state in pg paths, pools, prepared statements)?

**Cancellation.** Cancel landing at every program point (before claim,
mid-step, between Checkpoint and receipt, between consume and Checkpoint,
during reconcile): prove each stands down silently with zero resurrection
and zero partial effects. Any escaping error that burns River attempts?

**Isolation.** Cross-tenant read/write at every seam (store methods,
DueWakeups tenant mixing, sweep fan-out stamping the wrong tenant, receipt
keys, effect keys). Forged sweep job with a valid tenant: exact blast radius.

**R25 evidence split.** Receipts fail closed: any path that advances durable
state while dropping evidence? Audit best-effort: enumerate what a total
audit outage hides; is "cross-detectable via receipts" mechanically true
(write the cross-check query mentally)? Advisory claim markers: prove the
terminal short-circuit dominates in ALL orders.

**Admission (RTD4).** M13 durable pin: construct a handler that reaches
host power (pool, MigrateUp, DueWakeups sweep) — if impossible, prove why
pools are unreachable. Dual rule: find a marker combination that slips
through (dbos+river+durable triples, allow-line escapes on marker imports).
R16 keep-last: is admission truly binary everywhere Check/CheckEx results
are consumed? De-substrated fixtures: does any changed fixture still test
what its test name claims? withoutModulesEnv: could it mask a real finding?

**Postgres backend.** Every SQL statement: tenant predicate present?
Parameter order correct? NULL vs empty (`BYTEA`, `wait_chan`, timer)?
`SELECT ... FOR UPDATE` deadlock freedom (lock order workflows→signals —
any path that inverts it)? `SKIP LOCKED` + `LIMIT 1` under contention:
prove no loss, no dup, no starvation. Migration set: fresh-apply order,
idempotent re-run, down-file correctness (anyone run them?).

**Tests.** Hunt vacuous assertions (conditions that pass regardless),
over-tolerant filters, sleeps that encode race windows, budgets that hide
flakes (150s race, 35s e2e sleep, skew margins). Does any test assert on
fixture behavior that env noise could mask? Is `SignalRace` still a valid
exact-once proof after RTD6 touched consume paths?

**Live evidence.** Are `rtd5-live-v1.log`/`rt5-live-v1.log` complete and
unedited runs (timestamps, durations, exit codes consistent)? Do the
runbook commands reproduce them? Is the e2e cascade diagnosis (attempt-0,
+66s scheduled_at) the only consistent explanation? Any red hidden?

**Mandate compliance.** No kernel/ surface change, no new primitives, no
framework fork, no DBOS expansion, no UI, w1pilot untouched, D1 authority
split intact (no scheduler/queue/retry engine in durable/, no competing
authorities). `todo.md`: every checked box has on-disk evidence; every
activity line matches observed results.

## Deliverable

1. Findings table: `SEVERITY | file:line | title | trigger | consequence`.
2. Full detail per BLOCKER and MAJOR.
3. Explicit verdict: APPROVE (ship it) / NEEDS-REWORK (blocking list) /
   REJECT (approach unsound) — with the single strongest reason.
4. Anything you could NOT verify and what it would take.
