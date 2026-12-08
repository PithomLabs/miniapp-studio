# Prompt — Fail3: Adversarially Correct and Execute the Version-Draining Root-Cause Plan

Adversarially review and execute `plans/fail3_plan.md` against `fail.md`, `fail2.md`, and `fail3.md`. The objective is to identify and fix the actual ownership/fencing defect, not make the failing test pass through workarounds.

Before implementation, correct these gaps in the plan:

1. **Expand the evidence scope.** The latest log shows ownership-loss warnings for multiple workflow IDs (`w1-f68c…`, `w1-bc2…`, `w1-ca6…`), not only lead-4. Correlate every ownership-loss warning, timeout, and recovery event with its originating test. Do not assume the defect is isolated to version draining.
2. **Separate historical failures.** The earlier DBOS schema-permission and PostgreSQL NUL-byte failures are distinct incidents. Confirm their fixes remain effective, but do not confuse them with the current ownership failure.
3. **Strengthen H1 verification.** Prove whether multiple DBOS instances sharing `executor_id=local` and a database cause ownership/fencing collisions. Inspect actual v1.9.0 implementation and test topology. Shared executor identity and bootstrap recovery are hypotheses, not established causes.
4. **Correct the discriminators.** A passing signal test elsewhere does not eliminate a notification failure in this workflow. A manually replayed SQL CTE does not prove the actual application transaction path. Use evidence from the precise failing workflow and execution.
5. **Preserve diagnostic state.** Inspect the test database cleanup lifecycle. Retain the failing run database and DBOS state long enough to capture ownership, application version, status, executor identity, and step outcomes. Do not assume `workflow_status` contains historical transitions; verify its actual schema.
6. Remove or correct the nonexistent §14 reference.

Then execute:

- Obtain complete verbose results for all W1 pilot tests.
- Reconstruct the ownership/fencing timeline for each affected workflow.
- Verify version-filtered recovery, dequeue, signaling, cancellation, and outcome-recording paths.
- Determine whether the defect belongs to the pilot, DBOS executor configuration, or test harness.
- Implement the smallest durable root-cause fix at the defective layer.
- Add regression coverage that demonstrably fails under the old behavior.
- Preserve realistic shared-database, multi-version deployment semantics; do not isolate away the condition being tested.

Re-run the targeted regression, process-kill drill, complete W1 pilot suite, and applicable Prompt 40 verification.

**Prohibited:** timeout increases, arbitrary sleeps, weakened assertions, suppressing ownership warnings, replacing shared databases merely to hide contention, or modifying the DBOS SDK without source-level proof of an SDK defect.

Preserve S1/R0, ADR-001 PILOT scope, Increment 4, and all unrelated uncommitted work. Update `plans/fail3_plan.md` and `docs/rpa-s2-dbospilot-evidence.md` with the causal evidence, fix, regression results, and remaining limitations.

Operate autonomously. Do not declare success until the complete live suite and recovery evidence support it.