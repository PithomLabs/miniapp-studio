# Prompt40 Plan — W1 DBOS Pilot Acceptance and Live Verification

## Goal

Establish through reproducible evidence whether the W1 DBOS pilot
satisfies its eight acceptance conditions and is safe to operate,
per prompt40. Verification and narrowly scoped defect correction
only — no feature work, no platform-wide DBOS adoption, no ADR
changes. Deliverable: updated `docs/rpa-s2-dbospilot-evidence.md`
plus a PILOT verdict and an ADOPT/DEFER/REJECT recommendation.

## Success Criteria

- All eight conditions individually evidenced (PASS/FAIL/PARTIAL/
  BLOCKED/NOT APPLICABLE, no inflation), each tracing to a
  reproduced command, test, measurement, or explicitly missing one.
- Live Neon gates executed (owner terminal): preflight, v35
  migrations clean, serial DB suites, process-kill drill, cost
  measurements — or precisely documented blockers with
  reproducible commands.
- OSS edition verified per-API against the pinned v1.9.0
  dependency source not feature prose.
- Adversarial review completed; genuine defects root-fixed with
  regression tests; frozen contracts untouched.
- Evidence reconciles every test name, command, package, and
  migration against the actual tree (nothing invented).

## Approach

Research-first, then execute in dependency order. Key structural
facts established before drafting (prompt §2 reconciliation):

**Baseline reconciliation (verified this run):**
- PILOT authorization is REAL but mislocated by the prompt: the
  decision (PILOT, W1 Lead-to-Payment, 2026-11-28) lives in
  `plans/owner-gate-results.md`, not in ADR-001 — ADR-001 is the
  generic selective-adoption policy pointing per-workload
  records at `miniapps/`. No W1 entry exists in the framework
  inventory; the studio gate file is the authoritative record.
- `executor/dbosexec` exists as framework package
  `miniapp/executor/dbos` (package name `dbosexec`), consumed
  by `w1pilot/w1pilot.go` — there is no studio `executor/`
  path. All substrate claims resolve to these two files.
- `docs/DBOS.md` exists in the studio repo (landed during
  planning; byte-identical to the framework copy) with §7
  obligations and §9 decision template; all DBOS-doc claims
  resolve to the studio copy.
- DBOS Go SDK pinned at exactly v1.9.0 in `go.mod`.
- Migration `000035_pilot_waits` exists with RLS+ENABLE+FORCE
  and no-DELETE grants; `pilot_waits`/`pilot_markers` are in
  the grant mirror, parity test, and `w1pilot/` is in
  `dbTestPackages`. Latest version is v35.
- All six §5 DB tests exist with the prompt's names
  (`TestPilotThreeWaits/RestartRecovery/Redelivery/
  VersionDraining/TenantIsolation/TimeoutAndCancel`).
- The existing restart test is graceful in-process
  Shutdown + new Service — NOT a process kill. The §6 drill
  is genuinely unproven and is the plan's critical path.

**Execution split (standing sandbox reality):** this environment
cannot reach Neon (established across sessions), so live gates
run owner-side via exact commands; everything else — matrix,
static verification, OSS source inspection, adversarial review,
drill design, measurement procedures — executes here. The
process-kill drill is designed and harness-reviewed here but
executed owner-side (it needs live Neon + real process
control); no mock/substitute executor paths.

## Steps

1. **Matrix + inventory.** Build the eight-condition matrix
   with existing evidence per condition, gaps, exact test
   names/commands, and execution environment. Inventory WP-R1,
   WP-R2, Increment 4, and pilot suites by reading (not
   trusting) the evidence docs and test bodies.
2. **Static acceptance groundwork.** Verify §7 obligations
   against `w1pilot.go` (determinism, tx boundaries, identity,
   versioning, payload discipline); OSS per-API check against
   the v1.9.0 module source in the local module cache;
   migration/grant/parity source review incl. 000035 down.
3. **Adversarial review.** Exercise the §10 failure modes
   against actual code; root-fix genuine defects with
   regression tests; record dispositions. Frozen contracts
   untouched.
4. **Drill + measurement design.** Write the process-kill drill
   (isolated run DB, dedicated tenant, kill -9 semantics,
   replacement executor, no-repeat + signal-forward proofs)
   and the cost-measurement procedure (process count,
   CPU/mem idle/active, pool use, wait-polling writes,
   recovery time, drain time, inspection runbooks) as
   owner-executable procedures with expected outputs.
5. **Owner live gate #1.** Preflight (`dev:setup`,
   `dev:doctor`), `dev:init` (expect v35 clean), serial DB
   suites (`dev:test` focused patterns for WP-R1/WP-R2/
   Increment-4/pilot). Exact commands + evidence capture
   format handed off; results triaged on return.
6. **Owner live gate #2.** Process-kill drill + operational
   measurements per step 4 procedures. Triage on return.
7. **Evidence + verdict.** Update
   `docs/rpa-s2-dbospilot-evidence.md` (§12's 16 items),
   keeping proven-local / proven-live / process-level /
   simulated / assumed strictly separated. Deliver one of
   PILOT ACCEPTED / CONDITIONALLY ACCEPTED / NOT ACCEPTED /
   INCOMPLETE plus an ADOPT/DEFER/REJECT recommendation.
   Never flip ADR-001 to ADOPT.

## Validation Plan

- Matrix completeness: every condition maps to ≥1 reproduced
  command/test/measurement or a named gap; every cited name
  grepped in-tree before writing.
- Local gates before handoff: `gofmt -l .`, `go build ./...`,
  `go vet ./...`, `go test ./... -count=1` green (DB tests
  skip honestly); `-race` on touched packages.
- Live-gate acceptance: owner pastes full output; triage
  requires package lines + durations + any `--- FAIL` blocks
  (per the R36-04 lesson, `[no tests to run]` lines are
  checked, never assumed).
- Kill-drill acceptance: abrupt termination (not graceful),
  same-DB replacement executor, no repeated completed steps,
  forward signal transition — each with quoted evidence.
- OSS acceptance: each used DBOS API cited to v1.9.0 source
  with file/symbol; polling path exercised by a test.
- Verdict audit: status of every condition re-checked against
  its cited evidence immediately before delivery.

## Risks / Open Questions

- The PILOT record's location (`plans/owner-gate-results.md`
  vs ADR-001) should be confirmed as intentional by the owner
  at the GO review; execution treats the gate file as
  authoritative per prompt §1's substance.
- `000035` has never applied anywhere; first-apply risk is
  real (R36-01/42501 lesson) — but its DDL is plain
  migrator-owned (no functions), so the known trap class does
  not apply; still, down-file reversibility gets explicit
  review in step 2.
- Live gates depend on owner-terminal availability; if
  unavailable the deliverable becomes procedures + BLOCKED
  statuses, never simulated passes.
- F35-08 full `Registry.Load` routing stays deferred per the
  carried boundary; no prompt40 step depends on it.
- No questions block starting: scope is fully specified, the
  environment split follows established reality, and all
  material ambiguities above resolve to documented verification
  steps rather than choices.
