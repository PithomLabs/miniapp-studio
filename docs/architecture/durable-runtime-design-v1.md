# PG-native Class D Runtime — Design Note v1 (RTD1)

| Field | Value |
|---|---|
| Version | **v1** |
| Date | 2026-12-04 (UTC) |
| Status | PROPOSED (design-complete; build authorized by decision1.md §2) |
| Authority | decision1.md §2 (GO, userland-first); D1 composition; patterns3 T1 doctrine |
| Constraint | Zero kernel changes (stdlib+pgx kernel untouched; no new K-tables or
contracts). Userland library on K4/K5/K6/K8 + River delivery. Any future
kernel proposal needs demonstrated irreducible-gap evidence first. |

## 1. Shape

New top-level package `durable/` (userland library, versioned with the repo).
Consumers: in-repo miniapps (Class D workflows) via direct import; admission
markers key on the import path + registration calls (RTD4).

- Workflow-specific persistence lives in the APPLICATION database
  (`durable_workflows`, `durable_steps`, `durable_signals` tables), applied
  by a versioned SQL set through the host app's migrate path
  (`durable.MigrateUp`, same pattern as `river.MigrateUp`). No kernel tables.
- Delivery/scheduling/retries stay River's: timers fire via a River periodic
  sweep the package provides; signals enqueue immediate resume jobs. The
  runtime never polls, never crons, never reaps on its own timers.

## 2. Authority split (restated, binding)

| Concern | Owner |
|---|---|
| Delivery, scheduling, queue retries | River (`river/` adapter) |
| Workflow state, checkpoints, waits, versions | `durable/` (this runtime) |
| Execution safety (claims, fencing, idempotency, UNKNOWN) | minirun/K5–K8 |
| Effect records | K5 journal + K8 receipts (runtime writes, never redefines) |
| Audit trail | K4 sink |

## 3. Core model

- **Identity:** caller-stable workflow ID + definition name + definition
  version (e.g. `lead-qualify/v3`). Creation records all three.
- **Definition:** ordered named steps; no branches, no parallelism (enforced
  by construction: a slice + a single execution pointer).
- **Step:** `{Name string, Run func(StepCtx) error}`. StepCtx carries ctx,
  tenant, workflow ID/version, attempt counts, and a pre-bound effect key
  helper (`durable.EffectKey`: K6 Key{tenant, kind/step, workflowID:step}).
- **Checkpoint:** after each step succeeds, persist (next index, step result
  summary, updated_at). Completed steps NEVER re-execute: resume starts at
  the pointer. Checkpoint write and effect journaling compose per K5 rules.
- **Waits:** a step may park awaiting a signal (`durable_signals` row keyed
  by workflow + channel) or a one-shot timer (due_at timestamp). Parked =
  persisted state, zero in-memory footprint.
- **Wakeups:** `Signal(ctx, workflowID, channel, payload)` inserts the signal
  row + enqueues an immediate River resume job. Timer sweep is a provided
  River periodic definition resuming due waits. All execution enters through
  the queue — exactly one delivery authority.
- **Resume:** stateless `Resume(ctx, workflowID)`: load row → version check →
  claim workflow key (K6, per-attempt TTL) → run from pointer → checkpoint.
  Crash-safe: any interrupted attempt leaves rows behind; the next trigger
  adopts past lease expiry (Adopt, never raw age checks).
- **Cancel:** `Cancel(ctx, workflowID)` transitions running/waiting → canceled
  via conditional UPDATE (only from non-terminal states). In-flight attempts
  check status + fence before each step (cooperative). Completed history is
  immutable; cancel never rewrites it.
- **Versions:** resume/start compares row.version to the registered definition
  version. Mismatch → status HELD (visible, non-terminal, operator-owned) +
  `AdoptVersion` operator API to re-point after human review. Never silent
  execution of incompatible code.
- **Status/history:** statuses pending/running/waiting/completed/failed/
  canceled/held (+ transitions table below); step completions journaled
  (K5) + receipted (K8); audit events to K4. Minimal durable history =
  rows + receipts, no UI.

## 4. Status transitions (the contract)

pending → running → waiting → running → … → completed | failed | canceled.
Any non-terminal → canceled (Cancel API, conditional UPDATE).
Any version-mismatched resume → held (AdoptVersion → running).
Terminal states (completed/failed/canceled) accept no transitions, ever.
Failed = step error exhausted River attempts (effect-safe to inspect; resume
creates a NEW attempt from the checkpoint, never rewrites history).
Transitions execute as single conditional UPDATEs (lost-update-proof).

## 5. K6/K5/K8/K4 integration points (exact APIs verified at RTD2)

- Attempt fencing: `idempotency.Store.Claim/Adopt` on
  Key{tenant, "durable/"+kind, workflowID}; stale generations stand down
  (ErrFenced); decided outcomes short-circuit redelivery.
- Effect keys: `durable.EffectKey(wf, step)` helper → Key{tenant,
  kind+"/"+step, workflowID+":"+step}; workers journal effects (K5) and
  receipt them (K8) under these keys; UNKNOWN preserved + reconciled.
- History: step completion writes K8 receipt + K4 audit event (sinks passed
  in, never constructed — test Memory fakes keep RTD3 hermetic).

## 6. Admission markers (RTD4 input)

- Import marker: `PithomLabs/miniapp-studio/durable` in workflow files.
- Registration marker: `durable.Define`/`Register` call (exact API set in
  RTD2; markers doc updated alongside).
- D+pgnative code without markers → mismatch; D+dbos code → existing
  DBOS-consistency rules (unchanged); dual engine markers → existing
  dual rule (unchanged).

## 7. Acceptance boundary (from mandate, restated as gates)

INCLUDE (each with red-green proof): identity/creation; sequential steps;
checkpoints + no-replay; signal + timer waits; crash resume; fenced cancel;
version identity/refusal; status/history via K4/K8; K5/K6 effects with
UNKNOWN reconciliation. DEFER (filing any of these stops for a ruling):
interpreter/builder, DAG/branching, saga/auto-compensation, cron engine,
live migration machinery, history UI. NEVER: exactly-once external effects
claims; automatic rollback of external actions.

## 8. Test strategy

- Hermetic: Memory K6/K4/K8/K5 fakes + injected clock/sleeper; crash
  simulation by dropping mid-execution state handles (no real kill needed
  for logic); determinism via seeded scenarios.
- Live (RTD5, Neon): real resume-after-restart, timer/signal wakeups,
  concurrent-worker fencing races, tenant isolation, idempotency +
  UNKNOWN end-to-end, Memory/Neon behavior parity spot-checks.
- Migration tests: fresh-apply + idempotent re-run + version list
  introspection (same pattern as river/).

## 9. Open design risks (owned, not blocking RTD2)

- K6 lease TTL vs long steps: attempts must fit TTL or renew (same
  documented obligation as river fencing; renewal hook future work).
- Signal-before-park race: signal arriving before the wait checkpoint must
  not be lost → wait-registration and signal-insert share a
  check-then-park transaction (RTD2 proves with a race test).
- Timer precision: sweep-interval granularity (documented; business timers
  are minute-scale, sweeps second-scale — no sub-second promises).
