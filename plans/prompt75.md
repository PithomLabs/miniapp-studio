# Adversarial Code Review — K3-tx, Single-Charge Flake Fix, and M5 Closeout

You are the independent senior kernel architect and adversarial code reviewer for `PithomLabs/miniapp-studio` and its kernel implementation.

Conduct a rigorous, evidence-driven review of the complete **ADR-Kernel-0001 v6 K3-tx implementation**, including the subsequent `TestItemSingleChargeMemory` flake fix, Row 16 re-proof, and M5 completion claim.

This is an implementation review, not an invitation to reopen the ratified architecture or start another planning cycle.

## 1. Review mandate

Your job is to find defects that could survive the current tests and cause:

- Unauthorized cancellation or cross-tenant interference.
- A race that violates lifecycle, K6, or lease-fencing invariants.
- Duplicate external effects, especially duplicate charges.
- Lost, poisoned, or incorrectly finalized journal decisions.
- Incorrect recovery, adoption, replay, or cancellation behavior.
- Divergent Memory and PostgreSQL semantics.
- A false-positive M5 completion verdict.

Do not accept green tests, implementation summaries, or evidence filenames as proof by themselves. Inspect the actual implementation, test bodies, migrations, diffs, and recorded gate output.

Be adversarial about correctness, but disciplined about scope. Report genuine defects and structural risks—not style preferences, speculative edge cases without a credible failure path, or opportunities for unrelated refactoring.

## 2. Establish the review baseline

Before reviewing:

1. Confirm repository, branch, HEAD SHA, and worktree state.
2. Identify the exact commits and uncommitted changes containing K3-tx and the flake fix. The original ADR target was `0a2edca`; do not assume that remains the current HEAD.
3. Preserve all existing work. Do not reset, clean, overwrite, or amend unrelated changes.
4. Read the ratified `docs/adr/kernel/0001-txpolicy-cancel-authz.md` and its v6 amendment. Treat ADR v6 as the approved design authority.
5. Inspect the implementation and relevant evidence in full. At minimum, inspect:
   - `kernel/authz/`
   - `kernel/minirun/`, especially `cancel.go`, `bundle.go`, and `effect.go`
   - `kernel/pgstore/`, including lifecycle, cursor, policy, and migration code
   - Migration `000007`
   - `kernel/kerneltest/` and all affected Memory/PostgreSQL tests
   - The relevant Taskfiles and test harnesses
   - The current M5 tracker and evidence ledger

Do not silently infer that a file or test exists because a report says it does.

## 3. Adversarial review of ADR-Kernel-0001 v6 / K3-tx

Check the implementation against every applicable invariant in the ratified ADR.

### 3.1 Transaction-capable authorization

Review `authz.TxPolicy`, `CheckTx`, and `ErrDenied`.

Verify:

- Authorization and the protected lifecycle mutation are actually serialized in the same transaction or Memory bundle.
- The PostgreSQL policy evaluates against the supplied transaction, not a separate connection or pre-transaction check.
- Grant identity binds the intended subject, object, and operation.
- Subject identity originates at the trusted authenticated Miniapp boundary, not caller-controlled input.
- Authorization denial is distinguishable from infrastructure failure.
- Infrastructure failures never become false authorization denials.
- Denial audit behavior is correct, including post-rollback persistence where required.
- Revocation and authorization obey the ADR's specified lock order and serialization semantics.

Attack the implementation with concurrent grant creation, revocation, cancellation, tenant mismatch, namespace mismatch, and infrastructure-failure scenarios.

### 3.2 Lifecycle and K6 atomicity

Verify the specified atomic relationship among lifecycle records, K6 claim/adopt operations, terminalization, completion, and cancellation.

In particular:

- Check every applicable tick and batch claim/adopt path.
- Confirm canceled or cancel-requested lifecycle states block subsequent claims/adoptions without unintended K6 writes or handler execution.
- Confirm execution-wins and cancellation-wins outcomes are both legal and deterministic.
- Examine completion-versus-cancellation and recovery-versus-cancellation races.
- Verify that recovery observes durable state before making new decisions.
- Confirm record bundles preserve the intended relationship between lifecycle transitions and K6 outcomes.
- Verify renewal-hook and record-gate quiescence, including correct stand-down behavior for fenced holders.
- Check typed replay errors preserve the actual durable outcome rather than manufacture success or failure.

Inspect the implementation for lock-order inversions, partial commits, stale-generation writes, and windows between state checks and mutations.

### 3.3 Absent-row and pre-emptive cancellation races

Adversarially examine the first tick-control and first batch-cursor creation races.

Verify that:

- The PostgreSQL implementation does not rely on `SELECT FOR UPDATE` to lock a nonexistent row.
- Create-if-absent and lifecycle arbitration really occur within the intended atomic boundary.
- A primary-key conflict is followed by a correct lock-and-follow path.
- An aborted first inserter cannot leave another contender in an unbounded wait or incorrect state.
- Pre-emptive cancellation creates the durable terminal state required to prevent a later first claim.
- Memory implements equivalent arbitration under the shared bundle lock.
- Concurrent duplicate creates, cancellation-wins, execution-wins, and rollback/crash cases are meaningfully tested.

Do not accept a test that merely exercises the happy path without proving the competing operation cannot violate the invariant.

### 3.4 Memory/PostgreSQL parity

Compare the Memory and PostgreSQL implementations directly.

Look for semantic differences in:

- Locking and serialization.
- Authorization and revocation.
- Lifecycle state transitions.
- K6 reads and writes.
- Cancellation replay.
- Cursor save predicates.
- Audit persistence and rollback.
- Failure propagation and typed errors.
- Recovery and adoption.

Verify PostgreSQL behavior against both PG16 and PG18. Check migration upgrade, downgrade, and convergence behavior, including the widened cursor constraint and tick-controls table.

Review the documented retirement of two PG wrapper-injection legs and one PG wrapper-audit subtest. Confirm that each retired test was genuinely superseded by a stronger native PostgreSQL proof and that no important failure mode disappeared with the wrapper tests.

## 4. Adversarial review of the single-charge flake fix

This is a critical part of the review. Inspect the actual changes in `kernel/minirun/effect.go`, not just the description below.

### Reported root cause

The reported failure sequence was:

1. Item renewal failed first, in an approximately 50 ms timing window.
2. Item cancellation cascaded into `DoEffect`.
3. The effect's own renewal was still healthy and its generation still matched.
4. `DoEffect` therefore journaled the fence-caused error as operation `FAILED`.
5. The journal became poisoned: a later resume reported “previously failed” rather than adopting.
6. The batch aborted.
7. The executor discarded that outcome anyway, so the journal decision was misleading and harmful.

The reported fix is:

- `DoEffect` and `AdoptAndDecideOwned` stand down with `ErrFenced` when the caller's context is canceled, deciding nothing.
- `context.DeadlineExceeded` continues to produce the established timeout decision; timeout semantics must remain intact.
- Adopt-and-decide can resume past expiry using provider-key deduplication.

### Required adversarial questions

**Cancellation and decision boundaries**

- Does the caller-context cancellation check happen at the correct point relative to all durable journal decisions?
- Can the caller context become canceled between the check and decision persistence, leaving the same poison race possible?
- Are all relevant paths covered, including normal execution, owned adoption, replay, and recovery?
- Does `ErrFenced` propagate without being converted into an operation failure, retryable application error, or terminal journal decision?
- Does the executor consistently discard the fenced outcome without leaving misleading durable state?
- Is a canceled caller correctly distinguished from a genuine operation failure?

**Deadline semantics**

- Is `context.Canceled` handled distinctly from `context.DeadlineExceeded`?
- Does an actual deadline expiry still produce the established timeout outcome and durable evidence?
- Can cancellation handling accidentally swallow a timeout, or can timeout handling accidentally journal an ancestor-cancellation error?
- Are wrapped errors and `errors.Is` behavior correct throughout the call chain?

**External side-effect safety**

This is the most important potential failure mode in the fix.

A caller can be canceled after an external provider has accepted or completed an effect but before the local executor has recorded the outcome.

Verify that standing down does not make a later resume blindly repeat that effect.

- Is the provider idempotency key stable across the original attempt, cancellation, expiry, adoption, and retry?
- Does adoption past expiry reconcile or deduplicate using the correct provider key?
- Can a stale owner record a decision after a new owner adopts?
- Can a new owner accidentally generate a new key and charge again?
- Are ambiguous provider outcomes handled safely?
- Does the implementation preserve the single-charge invariant even when cancellation occurs before, during, or immediately after the provider operation?
- Does the code distinguish “no decision was recorded” from “the external effect definitely did not happen”?

Challenge the claim that the discarded outcome makes the decision pure poison. Confirm that this is safe for every point at which a real external side effect may already have occurred.

**Renewal and fencing interactions**

- Can item renewal failure cancel the caller while effect renewal remains healthy?
- Does the effect stand down correctly even if its own generation and lease remain valid?
- Are renewal goroutines, hooks, and resources cleaned up correctly?
- Can the effect continue doing useful work after its caller has been fenced?
- Can a stale operation mutate the journal after stand-down?
- Does the fix preserve normal effect behavior when only the effect lease expires or is fenced?

### Required regression-test review

Inspect the deterministic `ancestor-cancel-stands-down` regression subtest and both reported legs.

Verify that the pre-fix RED result demonstrates the exact poison signature—not merely an unrelated failure—and that the post-fix GREEN result proves:

- Ancestor cancellation produces stand-down.
- No poisoned `FAILED` journal decision is written.
- The subsequent resume/adoption path remains viable.
- The single-charge invariant holds.
- Deadline-exceeded behavior remains correct.
- Relevant Memory and PostgreSQL behavior is consistent.

The reported stability runs are:

- Memory with `-race`: 100/100.
- PG16: 20/20.
- PG18: 20/20.

Check the corresponding logs and test invocation details. Repeated green runs support stability but do not replace an explanation of the race and its invariant-level regression test.

## 5. M5 and Row 16 independent acceptance audit

Do not inherit the completion verdict from the tracker.

Independently verify:

1. All 26 applicable §10.5 rows are complete, with no hidden partial, missing, or waived requirement.
2. Row 16 has a valid re-proof that directly addresses the single-charge flake and the relevant behavior—not merely a green rerun.
3. The other 25 rows remain supported by valid evidence and have not been invalidated by later code changes.
4. The required Memory, PG16, PG18, and race coverage is present for the applicable requirements.
5. The evidence references resolve to actual files and the logs correspond to the reviewed source revision.
6. Any N/A rows are genuinely non-applicable under the acceptance rules, not used to hide missing work.
7. No implementation boundary or ADR requirement was weakened to obtain a green status.
8. The final tracker verdict follows from the acceptance criteria and evidence—not from a manually changed status label.

Inspect at least:

- `plans/evidence/wu-bc/row16-reproof.md`
- The `flake-*-v1.log` evidence files
- `plans/evidence/wu-bc/rows-6-19-11-23-reverify.md`
- The K3-tx T1, DB, and race logs
- `plans/prompt74/todo.md`
- The ratified ADR and its amendment evidence

Confirm that the reported `task kernel:test`, `task kernel:test:db`, and `task kernel:check` all correspond to the reviewed implementation and exit successfully. The PG16 and PG18 containers are reportedly still running; preserve them.

The target conclusion to independently assess is:

**M5 — B/C RUNTIME COMPLETE: COMPLETE, 26/26 applicable §10.5 rows, stable green, no remaining blockers.**

If the evidence does not justify that conclusion, state exactly which acceptance condition fails and why.

## 6. Architecture and scope boundaries

Verify that the implementation remains within the ratified ADR and established kernel boundaries.

In particular, confirm there is:

- No ninth kernel primitive.
- No new kernel-owned grant table outside the approved design.
- No second persistence adapter.
- No DBOS or replacement workflow engine.
- No weakening or bypass of K5/K6 guarantees.
- No unapproved scheduler, workflow engine, or execution-class expansion.
- No implicit self-approval, authorization escalation, or deployment authority.
- No unrelated scope expansion disguised as remediation.

Do not reopen already ratified decisions merely because another design might be conceivable. Report an ADR conflict only if the actual implementation violates the approved decision or creates a concrete correctness/security problem.

## 7. Review method and permitted actions

This is a read-only adversarial review.

- Do not modify implementation files.
- Do not fix findings during the review.
- Do not commit, reset, stash, clean, or rebase.
- Do not stop or recreate the retained PG16/PG18 containers.
- You may inspect source, inspect evidence, run non-destructive tests, and perform targeted reproductions.
- Do not edit or replace existing evidence logs.
- Record exact commands, source SHA, and outcomes for any tests you run.

A test that would mutate shared state or disrupt retained infrastructure must not be run without first establishing that it is safe and isolated.

## 8. Required review report

Write one consolidated report:

`plans/evidence/wu-bc/adversarial-k3tx-review.md`

Include:

### A. Executive verdict

Choose exactly one:

- **PASS** — no material correctness, security, durability, or acceptance defect found; M5 COMPLETE is independently supported.
- **PASS WITH NON-BLOCKING OBSERVATIONS** — no structural blocker; list only concrete, non-blocking observations.
- **BLOCKED** — at least one substantiated structural or acceptance defect prevents approval.

### B. Reviewed baseline

Record repository, branch, HEAD SHA, worktree state, relevant implementation diff, and evidence revision.

### C. Findings

For every finding, include:

- Severity: Critical / High / Medium / Low.
- Exact file and line or symbol.
- The violated invariant or requirement.
- A concrete interleaving, failure sequence, or reproduction.
- Impact, including whether authorization, data integrity, single-charge, recovery, or M5 status is affected.
- Evidence and a minimal regression test that would prove the correction.

Do not report vague concerns without a concrete failure mechanism. If no findings exist in a category, say so explicitly.

### D. Required invariant assessment

Give explicit PASS/FAIL results for:

- TxPolicy authorization atomicity.
- Denial versus infrastructure-error separation.
- Trusted subject and tenant binding.
- Grant/revocation serialization.
- Tick and batch cancellation correctness.
- Lifecycle/K6 claim-adopt-complete coordination.
- Absent-row arbitration and pre-emptive cancellation.
- Memory/PostgreSQL semantic parity.
- PG16 and PG18 migration and transaction behavior.
- Audit and rollback correctness.
- Lease fencing and stale-owner protection.
- Ancestor-cancellation stand-down.
- Deadline-exceeded semantics.
- Adopt-after-expiry provider-key deduplication.
- Single-charge invariant.
- Row 16 re-proof.
- Full M5 §10.5 acceptance.

### E. Evidence-backed M5 verdict

State whether M5 is independently COMPLETE. Cite the precise evidence paths, source SHA, test commands, and results that support the decision. Identify any evidence that is missing, stale, or not tied to the reviewed code.

### F. Remaining actions

List only actions genuinely required to close a finding. If there are none, state:

**No blocking action remains. K3-tx and M5 are accepted.**

## 9. Review discipline

Be rigorous, not theatrical.

Do not manufacture findings to make the review appear adversarial. Do not accept a claim merely because it is documented. Follow the code and the actual failure modes.

Do not turn this into another architecture-design cycle. Do not demand another owner approval for work already covered by ADR-Kernel-0001 v6. Do not block on naming, formatting preferences, or speculative improvements.

Raise only genuine structural blockers involving architecture, authorization, correctness, security, data integrity, durable recovery, or explicit Owner authority.

Complete one consolidated review and report. Do not create a cascade of review plans, cards, or approval checkpoints.