Conduct a **read-only, scoped adversarial review of the completed remediation for all 2 MAJOR + 11 MINOR findings** from the NEEDS-REWORK review.

Target: current HEAD plus the complete uncommitted worktree. Treat implementation claims and evidence summaries as untrusted until verified against source code, tests, and actual command output.

## 1. Review F1 — Durable fencing (MAJOR)

Independently verify that stale turns cannot mutate durable state.

Attack:
- K6 adoption followed by delayed or failed fence installation.
- Same-generation installation retries and competing generation installations.
- Renewal succeeds, then another runtime adopts before the stale turn writes.
- Stale writes through every mutation path: Checkpoint, CAS, ParkWait, IncrementAttempts, signal consumption, and AdoptVersion.
- Concurrent Memory and PostgreSQL operations.
- Crash/restart between adoption, installation, reconciliation, and execution.

Verify that:
- InstallFence is the actual durable-write ownership linearization point.
- Installation is monotonic and idempotent for the same generation.
- Every durable mutation checks the installed generation atomically in its store transaction or critical section.
- Stale generations fail closed; no stale write can alter business state.
- Renewal is strictly a liveness mechanism, not the safety mechanism.
- Stale-turn errors preserve redelivery and recovery rather than silently completing River jobs.
- Memory and PostgreSQL implement equivalent semantics.

Read the implementation and assertions. Do not accept test names or green output as proof that the dangerous interleavings are covered.

## 2. Review F2 — River retry budget and recovery sweep (MAJOR)

Independently verify:
- Effective River MaxAttempts is explicitly 50, and its headroom over durable attempts is justified against every identified River-only attempt burn.
- Configuration assertions prove the actual effective value, not merely a constant.
- Every non-terminal RUNNING workflow has a valid driver or can be safely detected and redriven.
- The River-side sweep remains the sole recovery/delivery mechanism; `durable/` has not acquired a competing scheduler.
- Job-state classification is correct, including pending, available, running, retryable, scheduled/snoozed, completed, cancelled, discarded, and missing jobs.
- Terminal workflow states cannot be accidentally resurrected.
- Concurrent sweeps and crashes between detection and enqueue cannot create unsafe duplicate execution or permanently lose work.
- The pending-first-drive path is understood and its unverified status is accurately reported.

Challenge the claimed invariant:
**Every non-terminal RUNNING workflow eventually has a valid driver or is detected and safely redriven.**

## 3. Review all 11 MINOR findings

Verify each original finding against its actual fix and regression test:

1. EffectKey collision-free encoding and persisted-identity compatibility.
2. Timer deadline precision consistency across backends.
3. Timer arrival/checkpoint crash recovery.
4. ADR reference symlink confinement and bounded reads.
5. Migration down/up correctness and version bookkeeping.
6. Dot-import detection for minirun class binding.
7. Positive DBOS substrate markers and symmetric admission.
8. Permanent River precondition errors versus retryable transient errors.
9. Audit attribution guarantees and accurate evidence/receipt claims.
10. AdoptVersion compatibility enforcement.
11. Kernel ADR status header: confirm the Ratified header and classify as not reproducible without modifying it.

Look for incomplete fixes, uncovered callers, vacuous assertions, compatibility regressions, and changes that merely weaken tests to obtain green results.

## 4. Independently verify gates and evidence

Run or inspect the actual evidence for:

- `go test ./durable/ ./river/ -race -count=1`
- `task policy:check`
- `go test ./admit/ -count=1`
- `go build ./...`
- Neon PG18 durable and River live legs.
- Migration tests and the recorded migration lifecycle coverage.

**Important: resolve the admit baseline question explicitly.**

The seven admit failures are claimed to be known pre-existing fixture failures. Locate the authoritative baseline failure-name set and diff it against the current observed failure-name set.

- Require exact equality, not merely a count of seven.
- Report additions, removals, and differences.
- If the baseline artifact is unavailable or its provenance cannot be established, report the admit convergence result as NOT VERIFIED. Do not call it baseline-equivalent based on the count alone.

Inspect `plans/evidence/tech-boundary/review-fixes-v1.log`, `review-fixes-live-v1.txt`, and `plans/prompt76/todo.md`. Confirm that evidence corresponds to the reviewed source and current tree. Treat PG16 as NOT RUN because no PG16 project exists; do not imply PG18 proves PG16.

## 5. Frozen-boundary and residual audit

Verify:
- `kernel/` and `w1pilot/` are unchanged.
- No new Kernel primitives or framework fork.
- D1 authority split remains intact.
- No scheduler or queue/retry authority has leaked into `durable/`.
- No generated credentials, DSNs, temporary artifacts, or unintended evidence residue remain.
- Existing residuals are accurately represented:
  - AdoptVersion step reordering remains human-reviewed.
  - ADR reference TOCTOU remains an acknowledged limitation.
  - Pending-first-drive remains unverified.

Assess whether these residuals are genuinely bounded and compatible with the claimed completion status. Do not silently expand scope or relabel an unresolved risk as fixed.

## Review rules

- Read-only: **do not modify application code, tests, plans, evidence, or fixtures**.
- Quote exact `file:line` references for every finding.
- Distinguish BLOCKER, MAJOR, MINOR, and informational observations.
- For each defect, provide a concrete trigger/interleaving, consequence, and smallest root-cause correction.
- Clearly distinguish PASS, FAIL, BLOCKED, and NOT VERIFIED.
- Do not rerun expensive Neon legs merely for appearances if the recorded evidence is sufficient and verifiable.
- Preserve the worktree exactly as found.

## Deliverable

Produce one adversarial review report containing as prompt76/adv_review2.md

1. Verdict: APPROVE / NEEDS-REWORK / REJECT.
2. Findings table with severity, `file:line`, trigger, consequence, and evidence.
3. Detailed F1 and F2 assessments.
4. A finding-by-finding disposition for all 11 MINORs.
5. Exact admit baseline diff, or an explicit NOT VERIFIED result.
6. Gate and live-evidence verification matrix.
7. Frozen-boundary audit and residual-risk assessment.
8. A clear statement of whether the work is ready for the Owner's commit decision.

The purpose is to establish whether the reported remediation is genuinely correct and complete, not to initiate another implementation or review cycle. Be skeptical, precise, and bounded. Do not invent findings, but do not let green tests substitute for proof.