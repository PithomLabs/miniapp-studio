# Adversarial Review — RT-track + WU-RTD (prompt76/decision1)

Brief: `plans/prompt76/prompt_adv.md`. Target: `2b5ce5f` + worktree.
Scope: `durable/`, `river/resume.go`, admit deltas, `policy/boundary.go`,
evidence `plans/evidence/tech-boundary/{rt*,rtd*}-v1.log`, `Taskfile.live.yml`,
`todo.md` accuracy. Read-only; this file is the sole artifact.

## Verdict: NEEDS-REWORK

Strongest reason: overlapping turns silently corrupt workflow state —
no renewal, no fence re-check on any write path — so a turn outliving
ClaimTTL plus redelivery regresses the pointer, loses consumed signals,
and last-wins step records (F1). One more MAJOR (attempt-budget
stranding, F2) and eleven MINORs below. No REJECT: the architecture is
sound; the defects are bounded mechanisms with small fixes.

## Findings table

| SEVERITY | file:line | title | trigger | consequence |
|---|---|---|---|---|
| MAJOR | durable/runtime.go:326-392 | Overlapping turns corrupt state (no fence on writes) | Turn exceeds ClaimTTL (mis-size/stall/clock jump) + River redelivery adopts; stale turn keeps writing | Pointer regression → step re-execution; consumed-unreflected signals lost; last-wins records |
| MAJOR | river/resume.go:48-52 + buildRiverConfig | River MaxAttempts == durable MaxAttempts (25==25), obligation unimplemented | 25× pre-increment failures (e.g. receipt outage burns River-only) → job discarded | RUNNING workflow stranded (sweep covers waiting-only; nothing re-enqueues) |
| MINOR | durable/runtime.go:66 | EffectKey raw "/" concat (H8 pattern) | Complementary slashes in (workflow,step) pairs (validator permits) | Cross-workflow K6 fence confusion via the blessed helper |
| MINOR | durable/pgstore.go:327-331 | PG rounds µs deadlines, contract says truncate | Sub-µs fraction ≥0.5µs | ≤1µs late vs Memory + contract-letter violation |
| MINOR | durable/runtime.go:380-388 + pgstore/memory ParkWait | Timer arrival clears deadline pre-checkpoint | Crash in arrival→Checkpoint window | Relative deadline lost; redelivery re-parks later (bounded by MaxAttempts) |
| MINOR | admit/substrate.go:124-143 | checkADRRef: intermediate-symlink + unbounded read | Symlinked parent dir / giant record in submission | Paperwork gate bypassed via outside file; reviewer DoS |
| MINOR | durable/migrations/*.down.sql | Downs never run; 000001-down keeps version rows | Manual down-then-up | Schema silently unapplied (dev-only; L4 repeat) |
| MINOR | admit/classbind.go:126-142 | Dot-imported Tick/RunBatch evades detection | `import . minirun` + bare `Tick()` in Class A | B-code admitted as A (review-surface mislabel; safe direction for B) |
| MINOR | admit/classbind.go:186-250 | C/D+dbos lack positive marker requirement | dbos substrate, zero dbos imports | Over-declaration admitted (asymmetric vs river/pgnative legs) |
| MINOR | river/resume.go:60-69 | Misconfig errors retry instead of cancel | Nil Runtime / unfenced ctx (permanent) | Burns River attempts to exhaustion; same for sweep preconditions |
| MINOR | durable/runtime.go:215-228 | Cross-detectability overstated; cancel attribution audit-only | Total audit outage | Cancel/fail/hold/park actor/reason lost; receipts cover completions only |
| MINOR | durable/runtime.go:560-573 | AdoptVersion skips compatibility | Incompatible version adopted | Silent step skip/misalignment (operator procedure is the only control) |
| MINOR | docs/adr/kernel/0001-*.md:1-18 | ADR header stale (PROPOSED vs ratified+implemented) | Reader relies on header | Authorization-status confusion |

## Full detail per MAJOR

### F1 — Overlapping turns corrupt state (durable/runtime.go)

Claims touched only at turn entry (`Claim`/`Adopt`, runtime.go:280-297)
and terminal markers (ignored); zero renewal, zero generation/fence
re-verification before `Checkpoint`/`ParkWait`-consume/`CompareAndSwapStatus`.
`Checkpoint` sets `next_step` blindly (pgstore.go:144-147, memory.go:94 —
no monotonicity guard); `ParkWait` consume paths take no fence token.
Two live turns interleave freely: stale pointer overwrites (6→4),
each consumes a distinct signal (only one survives in the record),
step records last-win. External double-effects contained ONLY by
downstream K5/K6 discipline (stable op identity required; `Attempt`
in StepCtx tempts otherwise). Trigger is operationally credible
(TTL mis-size, stall past TTL, forward clock jump) + any redelivery.
Fix sketch: renew the K6 claim on long turns AND verify generation
before every durable write (stand down on loss); belt-and-braces:
version-fence `Checkpoint` on expected `next_step` so stale turns
fail loudly instead of regressing.

### F2 — Attempt budgets equal; stranding on River exhaustion

`buildRiverConfig` sets no MaxAttempts → River default 25 ==
durable `DefaultMaxAttempts` 25. The `resume.go:48` host obligation
("must exceed with headroom") is a comment only: no config, no
per-job `InsertOpts`, no test, no runbook line. Reconcile-failure
turns burn River attempts with ZERO durable increments (return
before line 303), so 25× transient infra failures discard the job
while the workflow sits non-terminally RUNNING — invisible to the
waiting-only sweep, with no other driver. Verified by code path;
`JobSnooze` confirmed non-burning (attempt-1) so BusyError is
correctly excluded. Fix: set River MaxAttempts ≫ durable (client
default or resume/sweep `InsertOpts`) + config-assertion test +
runbook line. (Sweep/forged-sweep analyzed: extra passes are
idempotent; burns need race-wins; no finding.)

## Verified sound (adversarial questions closed)

- RTD6 pointer-equality: sound given monotonic NextStep; `-1` vs `0`
  airtight both backends (CHECK ≥0, insert default -1, redelivery
  requires == idx≥0); migration backfill correct for greenfield
  (pre-RTD6 in-flight waits were already lost by the v1 defect —
  unchanged, not worsened); deterministic-channel contract stated
  with failure mode (Park doc); version skew → held enforced.
- SKIP LOCKED vacuous-but-harmless (workflow lock serializes first).
- LastConsumed id-order==consume-order holds under that serialization.
- Receipt Op proven collision-free (kind fixed per row, namespace
  separates); `digest()` NUL-delimited ✓.
- Cancel at every program point stands down silently (traced all six);
  no escaping error burns River attempts except genuine infra.
- Tenant predicates on every id-scoped statement (audited all);
  DueWakeups intentionally system-wide with per-row stamping
  (tested); forged sweep = one extra idempotent pass (bounded).
- Terminal short-circuit dominates in all orders (checked before
  every claim read; markers write-only).
- SignalRace still a valid exact-once proof post-RTD6 (consume
  arbitration unchanged; 50/50 distinct asserted).
- M13 durable pin grants no host power: pools unreachable (no pool
  in any handler signature; Studio DSNs never in scope; compiler
  enforces the one-way rule — a cycle wouldn't build).
- R16 binary: all 3 CheckEx consumers refuse on findings+errors.
- Migration set: fresh-apply ordered, re-run idempotent
  (advisory-locked, per-version tx); CHECK coverage complete.
- w1pilot untouched; kernel package set identical, zero
  durable/river references; D1 split intact (DueWakeups is a
  query, not a scheduler; no queue/retry engine in durable/).
- Live logs complete: rtd5 9/9+1/1 ok-lines, rt5 4/4 with the
  disclosed red-then-green e2e (poll-budget sleep fix, honest).
  Brief's verbatim "attempt-0/+66s" strings not found on disk —
  the on-disk diagnosis (stacked snoozes vs 60s poll) is the
  consistent explanation; rerun passed.

## Gates observed

- `go test ./durable/ -race -count=1` → ok 6.086s.
- `go test ./admit/ -count=1` → exactly baseline-7 (names match
  tb6-v1.log; all `modules/unverified` env cause).
- `task policy:check` → deps+boundary+endpoint gates passed.

## Could NOT verify

- Live Neon behavior (branch deleted): would take re-provision +
  `task live:decision1`. Live claims rest on evidence logs only.
- PG16 (live ran PG18): SQL is version-agnostic standard; would
  take a PG16 branch run.
- Soak/long-run stability (loops here are functional, not soak).

## R25 appendix (as required)

Audit outage hides: create/parked/recovered/completed/failed/
held/step.error/canceled/adopted narrative + cancel actor/reason
(stored nowhere else). Mechanically cross-detectable: step
completions only —
```sql
SELECT s.tenant_id, s.workflow_id, s.name
FROM durable_steps s JOIN durable_workflows w
  ON w.tenant_id=s.tenant_id AND w.id=s.workflow_id
WHERE s.status='completed' AND NOT EXISTS (
  SELECT 1 FROM kernel_receipts r
  WHERE r.tenant=s.tenant_id AND r.namespace='durable/'||s.workflow_id
    AND r.op=w.kind||'/'||s.name AND r.attempt=s.attempts);
```
(non-empty = reconcile debt or outage footprint).
