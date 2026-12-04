# Decision1 implementation plan v1 — RT River adapter + WU-RTD PG-native Class D

| Field | Value |
|---|---|
| Version | **v1** |
| Date | 2026-12-04 (UTC) |
| Status | PROPOSED (awaiting `go`; executes without regenerating on approval) |
| Supersedes | None |
| Authority | `plans/prompt76/decision1.md` (Owner rulings, frozen); this plan adds no new direction |
| Baseline | `main` @ `2b5ce5f`, 78 worktree entries, no `river/`/`rtd/` dirs |

## Goal

Implement exactly the two authorized deliverables — RT (minimal River adapter
per §1) and WU-RTD (limited PG-native Class D runtime per §2) — in RT-first
order, hermetic-first with BLOCKED live legs, under TDD red-green and
versioned-evidence discipline. w1pilot stays intact; frozen kernel stays
untouched; no Docker/local-PG/Testcontainers anywhere.

## Success Criteria

- RT: pinned River deps with compat evidence; `river/` adapter (enqueue,
  workers, periodic, run interface, shutdown, tenancy/fencing, migrations via
  Studio path); conformance + cross-tenant/forged-tenant regressions green;
  B+river admission pending flipped to marker checks; live legs green on Neon.
- WU-RTD: userland runtime delivering every INCLUDE capability and none of the
  DEFER list; all seven §4 proofs green (recovery, no-replay, timers/signals,
  cancel/fencing, isolation, idempotency/UNKNOWN, Memory/Neon consistency);
  D+pgnative pending flipped to marker checks; live legs green on Neon.
- Cross-cutting: `task policy:check` green; admit suite converged (baseline-7
  minus resolved pendings, zero new); full build green; `w1pilot/` byte-identical;
  `todo.md` current; every claim evidence-backed.

## Approach

RT first, then WU-RTD, with an explicit gate: RT's contract tests **and**
Neon-backed live legs complete before WU-RTD uses its delivery layer
(mandate §4). WU-RTD design and contract-level build may proceed in parallel
against River's interface, but integration + live proof wait on RT5.
Hermetic work (unit, fakes, rivertest, deterministic fault injection) runs
without Neon; anything needing a live branch reports BLOCKED with a runbook —
never PASS-unexecuted. TDD throughout: no production code without a watched
failure; each unit lands its own evidence log under
`plans/evidence/tech-boundary/` (`rt-*`, `rtd-*`).

Key decisions (all derived from decision1.md, none invented):
- Pin selection happens at execution (RT1) with an evidence bar (exact
  versions, dependency diff, release/API refs, pgx v5.13 compat proof) —
  never pre-pinned, never unpinned.
- WU-RTD is userland-only on K5/K6/K8; workflow tables live in the app DB.
  Any future kernel proposal must demonstrate an irreducible gap first.
- w1pilot frozen; DBOS migration needs a separate plan + approval (out of scope).
- `withoutPending` test filter narrows at RT4 (B leg) and is deleted at RTD4
  (D leg) — the recorded revisit trigger firing, not drift.

## Steps

### RT track — River adapter

- **RT1 Pin + inventory.** Select latest stable River/`riverpgxv5`/`rivertest`
  compatible with pgx v5.13; record versions, dependency diff, release/API
  refs, compat evidence; update `policy/testdata/inventory-v1.json` (else the
  gate drifts red). Acceptance: `task policy:check` green with new deps.
- **RT2 Adapter package.** New top-level `river/` package: transactional
  enqueue participating in the caller's pgx tx; worker execution with bounded
  concurrency; periodic scheduling; run interface + graceful shutdown;
  tenant-scoped context with K6-fenced execution (ownership validated, claims
  bound to tenant, no cross-job leakage); River's version-pinned migration
  set through the Studio migrator (no auto-migrate at startup). No UI.
- **RT3 Conformance.** Hermetic suites: enqueue atomicity (same-tx proof),
  fencing semantics, cross-tenant + forged-tenant regressions, shutdown
  behavior, periodic scheduling. DB legs to Neon go BLOCKED with runbook.
- **RT4 Admission flip.** B+river `substrate/pending` becomes marker checks
  (River enqueue/worker entrypoints + Tick safety per TB5 markers); fixtures
  updated; suite re-converged; `withoutPending` narrowed to D-only.
- **RT5 Live legs (owner env).** Neon-backed delivery/periodic/fencing proofs
  per runbook. BLOCKED until Neon provisioned. Gates WU-RTD integration.

### WU-RTD track — PG-native Class D runtime

- **RTD1 Design note (versioned doc).** Userland library shape on K5/K6/K8:
  identity/creation, named sequential steps, checkpoints, waits/signals/
  timers, resume, cancel+fencing, version identity/refusal, status/history
  via K4/K8, K5/K6 effects. Restates INCLUDE/DEFER as acceptance boundary
  and the no-kernel-change constraint. Reviewed before RTD2 starts.
- **RTD2 Implementation.** Runtime package + versioned migration set for the
  app DB (workflow state, checkpoints, waits, timers, versions), integrated
  with the Studio migrate path. No interpreter, DAG, saga, cron engine,
  live migration, or UI — any pressure toward them stops for a ruling.
- **RTD3 Proofs.** Crash/restart recovery, no-replay of completed steps,
  timer/signal wakeups, cancellation + concurrent-worker fencing, tenant
  isolation, effect idempotency + UNKNOWN reconciliation, Memory/Neon
  consistency. Deterministic fault injection where hermetic; live legs
  BLOCKED with runbooks otherwise.
- **RTD4 Admission flip.** D+pgnative `substrate/pending` becomes marker
  checks; fixtures updated; `withoutPending` deleted (revisit trigger met);
  suite re-converged.
- **RTD5 Live legs (owner env).** The seven §4 proofs on Neon. BLOCKED
  until provisioned.

### Closeout (both tracks)

- Re-verify: full build, policy gate, admit convergence, `w1pilot/` diff
  empty, no Docker/Testcontainers/localhost-DSN strings introduced
  (repo-wide grep, documented negatives only).
- Check `todo.md` boxes with evidence pointers + activity lines, same turn.

## Validation Plan

- Per unit: RED-observed TDD cycles in evidence logs; gofmt/vet/build clean;
  affected suites green; new fixtures red-proofed (violation in → finding
  out) as well as green-proofed.
- Admission flips: full admit suite re-converged with explicit before/after
  accounting (no silent expectation edits; every changed assertion justified
  in evidence, TB6-style).
- Live legs: BLOCKED + runbook until owner env exists; then green logs or
  defect reports. Highest-risk validations: enqueue+claim atomicity (RT3),
  no-replay after kill -9 (RTD3), fencing under concurrency (both).
- Non-goals enforced by grep at closeout: no `kernel/` surface change, no
  DBOS expansion, no UI/dashboard code, `w1pilot/` untouched.

## Risks / Open Questions

- River API drift at pin time → contained by RT1 evidence bar gating RT2.
- Same-tx enqueue+claim semantics may not compose cleanly → RT2/RTD1 must
  prove the shape or document the window plus reconciler; irreconcilable
  conflict stops per mandate (genuine structural blocker).
- Live proof waits on owner Neon provisioning (both tracks) — scheduled,
  not blocking hermetic work.
- Concurrent actor in `tools/` + `prompt74/todo.md` — do not touch; verify
  no overlap before each phase.
- Open questions: None — decision1.md is decision-complete; version
  selection is evidence-gated execution, not a question.
