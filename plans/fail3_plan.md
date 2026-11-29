# Fail3 Plan — VersionDraining stuck-registered (fencing/ownership)

## Goal

Prove why lead-4's wait never decides in
`TestPilotVersionDraining` (pilot row stuck `registered` 60s
despite a successfully sent signal) and fix it at the defective
layer — no band-aid, no timing loosening, no assertion
weakening. Locked troubleshooting principle applies.

## Success Criteria

- Complete live results known for all 10 w1pilot DB tests.
- Root cause proven with a discriminating chain from the DBOS
  ownership warning to the unflipped pilot row.
- Fix at the defective layer with regression coverage; full
  w1pilot suite green live, including the kill drill.

## Approach

Established facts (verified, not assumed):

- The orphaned workflow IS lead-4's: `RunIDFor` format verified
  in source, recomputed ID matches the log's `w1-f68c…` exactly.
- DBOS fences outcome recording on an owner token; the log's
  `recorded=false` warning proves lead-4's function returned
  while another fencing holder owned the row.
- Naive cross-version steal is RULED OUT: launch recovery and
  steady-state dequeue both filter on the worker's own
  application version (v1.9.0 source read).
- The decide-step CTE is valid SQL (PK/CTE/params verified
  against 000035); stuck-`registered` proves it never committed
  in any execution.
- Signal send succeeded (test passed that line); the row never
  flipped in any of 120+ Status polls.

Ranked hypotheses with discriminators:

- H1 (leading, refined 11-29): cancelled-mid-step
  duplicate. Proven: signal consumed (Recv recorded with
  payload — H3 DEAD for this instance); NO step record of
  any kind exists; workflow terminal ERROR/null. Per SDK
  source, step errors ARE recorded — the only non-recording
  exit is workflow-context cancellation mid-step (tx rolled
  back, pilot untouched), and the parked `no longer owned`
  warning is a second execution's failed record. Prime
  suspect: a recovered duplicate driven by a shutting-down
  executor (bootstrap Shutdown vs in-flight step); canceller
  identity unproven. Discriminators: full verdicts (was
  VersionDraining alone?); notifications/pilot/aggregate
  rows; step-error surfacing live probe if needed.
- H2: the outcome step itself fails at runtime (RLS, grant,
  deadlock, tx semantics under `RunAsTransaction`) in every
  execution. WEAKENED: a runtime step failure would leave
  an error row — none exists. Kept only until direct CTE
  replay + full results close it.
- H3: signal never woke any waiter. DEAD: Recv completed
  with the signal payload (recorded).

## Steps

1. **Evidence completion.** Obtain FULL w1pilot package output
   (all 10 verdicts). Single most load-bearing fact: whether
   signal-driven tests (ThreeWaits, Redelivery) passed —
   decides drain-specific vs systemic before any fix work.
2. **Mechanism confirmation.** Query DBOS-side state for
   w1-f68c (`workflow_status` status/owner/executor/version;
   step records and errors) on the run DB if retained, else
   reproduce with added step-error surfacing (temporary,
   diagnostic-only logging at the step boundary — removed or
   kept as a deliberate improvement only if justified).
   Eliminate to one hypothesis using the discriminators.
3. **Root fix.** Implement at the proven layer (topology /
   fencing / step / signal path as evidence dictates) with
   a regression test that fails pre-fix. Timeouts, sleeps,
   and assertions are frozen.
4. **Re-gate.** Full w1pilot suite live, then the prompt40
   serial gate; record the incident, chain, fix, and results
   in the evidence doc.

## Validation Plan

- Verdict names the fired discriminator and quotes the
  evidence; no hypothesis is assumed.
- Regression fails pre-fix (live demonstration, since the
  path is DB-only).
- Post-fix: `task dev:test -- -- -run
  'TestPilot|TestDecideStep' -timeout 30m -count=1` green,
  then the full serial gate green.

## Risks / Open Questions

- `plans/fail3.md` shows one FAIL and no other verdicts —
  step 1 exists because the defect cannot be scoped without
  them.
- If H1 confirms shared-DB executor-id collision, the kill
  drill's parent/victim topology gets re-checked, not
  assumed.
- Framework SDK changes stay out of scope unless SDK source
  proves a defect; all current evidence implicates pilot or
  harness layers.
