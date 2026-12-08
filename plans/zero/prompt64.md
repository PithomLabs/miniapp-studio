# Assignment: Independent Adversarial Code Review — Miniapp Studio Phases 1–3

## 1. Role and objective

Act as an independent Principal Engineer, Security Architect, and Go/PostgreSQL reviewer.

Your assignment is to conduct a rigorous, evidence-based adversarial code review of the Miniapp Studio implementation delivered across:

- Phase 1: WU-KLIB, WU-SPEC, WU-ADM
- Phase 2: WU-KEFFECT
- Phase 3: WU-RTB/C, WU-DRY

You are reviewing another agent's implementation. Do not assume that its completion reports, architectural explanations, tests, or self-assessments are correct.

Independently inspect the actual repository, reconstruct the implementation and its dependencies, and determine whether the code genuinely satisfies the frozen architecture, security invariants, and contracts.

The objective is to discover defects that implementation-time testing may have missed, especially defects involving concurrency, security, authorization, crash recovery, data integrity, and architectural boundaries.

**This is a review-only assignment. Do not implement fixes.**

## 2. Canonical architecture and authority

Treat the following as authoritative:

- `plans/roadmap8.3.md` — frozen architecture and Kernel v0 contracts.
- `plans/roadmap8_plan.md` — implementation sequencing and execution-class context.
- `plans/mode.md` — generation, admission, classification, and review workflow.
- `docs/DBOS.md` — DBOS decision criteria and rejection conditions.
- The actual repository implementation and tests.

Preserve the ratified architecture. Do not redesign it, introduce new primitives, or reopen closed decisions without concrete evidence of a defect.

The Kernel v0 contract is the frozen set of exactly eight primitives:

- K1: workload/platform identity context
- K2: tenant context
- K3: Miniapp-local authorization contract
- K4: Miniapp audit/evidence sink
- K5: effect journal and fencing
- K6: business-operation idempotency
- K7: bounded retry/backoff
- K8: effect receipts

No ninth primitive is authorized.

The canonical storage invariant is one Miniapp-owned PostgreSQL adapter for K5, K6, and K8, extended through the existing `kernel/pgstore` package and migration path. Studio control-plane state and Miniapp business/effect state remain separate authority domains.

Class A–D are execution classes, not risk levels. Risk, trust, and placement are independent axes. Class assignments belong to operations/workflow slices, not whole Miniapps.

## 3. Review boundaries

Review the actual Phase 1–3 implementation, including relevant dependency and integration paths.

At minimum inspect:

### Phase 1
- `kernel/identity/`
- `kernel/tenant/`
- `kernel/authz/`
- `kernel/audit/`
- `kernel/idempotency/`
- `kernel/pgstore/`
- `kernel/kerneltest/` or equivalent conformance tests
- `spec/`
- `geninput/`
- `genbuild/`
- `admit/`
- `cmd/studio/` admission and review wiring
- Kernel task/build configuration and module-boundary checks

### Phase 2
- `kernel/journal/`
- `kernel/retry/`
- `kernel/receipts/`
- `kernel/pgstore/` migrations and implementations
- Corresponding memory and PostgreSQL conformance tests

### Phase 3
- `minirun/` tick and batch execution
- `minirun/DoEffect` or equivalent authorization/effect path
- `kernel/dryrun/` or equivalent fixture and replay harness
- `admit.Summarize` and manifest review integration
- Corresponding tests, fixtures, and documentation

Follow imports and call paths beyond these directories whenever necessary to establish whether an invariant can be bypassed.

Do not restrict the review to changed lines. A defect may arise from the interaction of new code with existing infrastructure.

First inspect `git status`, the current diff, and relevant history to establish the real review surface. Preserve all uncommitted work and unrelated changes. Do not assume the implementation report's file list is complete.

## 4. Mandatory review dimensions

### A. Frozen architecture and primitive contracts

For each K1–K8 primitive, verify the implementation against the exact contract in roadmap8.3.

Determine whether:

- Each primitive has one coherent implementation and ownership boundary.
- No private duplicate implementation or competing abstraction has appeared.
- Public contracts are stable, appropriately minimal, and difficult to misuse.
- Miniapps can use the Kernel without importing Studio internals.
- Runtime and business-specific concerns have not leaked into the Kernel.
- Authority domains remain distinct.
- Failure modes are explicit and fail closed where required.

Pay particular attention to accidental contract changes, missing guarantees, misleading method names, and behavior that exists only in tests rather than production paths.

### B. Identity, tenancy, authorization, and audit

Adversarially examine:

**K1 — Identity**
- Identity construction and propagation.
- Whether untrusted callers can forge, overwrite, or confuse workload identity.
- Whether identity is preserved across nested calls and execution boundaries.

**K2 — Tenant isolation**
- Whether tenant context can be omitted, replaced, or confused.
- Whether repository operations consistently bind to the correct tenant.
- Cross-tenant reads, writes, idempotency keys, journals, receipts, and audit evidence.
- Whether missing context fails closed.

**K3 — Authorization**
- Default-deny behavior.
- Permission vocabulary and evaluation semantics.
- StaticPolicy and DenyAll behavior.
- Whether policy failures, missing policy, malformed inputs, or unknown permissions can accidentally allow effects.
- Whether callers can bypass the authorization path.
- Whether standing business policies remain userland data and cannot be activated or modified by an agent without owner authority.

Check that the implementation does not confuse Studio grants with Miniapp-local authorization.

**K4 — Audit**
- Append-only behavior and immutability.
- Attribution of actor, tenant, workload, operation, and policy version where required.
- Whether denials and failures are correctly recorded.
- What happens when audit persistence fails.
- Whether an operation can succeed while its required evidence silently disappears.

### C. PostgreSQL adapter and migration integrity

Treat PostgreSQL as the concurrency and consistency authority.

Inspect transaction boundaries, isolation assumptions, unique constraints, foreign keys, conditional updates, row locks, connection handling, and migration ordering.

Specifically verify:

- One canonical `pgstore` adapter, pool, schema-migration mechanism, and database ownership model.
- K5/K6/K8 use the same Miniapp-owned PostgreSQL store.
- Migrations are safe, ordered, repeatable where required, and compatible with existing schemas.
- Concurrent operations settle correctly in PostgreSQL, not through unsafe in-process assumptions.
- No time-of-check/time-of-use gaps undermine security or correctness.
- Context cancellation and database failures cannot produce falsely reported success.
- The memory implementation does not conceal weaker PostgreSQL semantics.

Inspect PostgreSQL 16 and 18 compatibility claims against actual SQL and behavior.

Do not connect to live Neon, production databases, or external services.

### D. K5 — Journal, transitions, and fencing

Independently reconstruct the complete state machine:

`PENDING → ATTEMPTING → CONFIRMED | FAILED | UNKNOWN`

Verify every legal and illegal transition.

Attack:

- Concurrent BeginAttempt and Decide.
- Stale fencing tokens and stale workers.
- Double decisions and duplicate claims.
- Retries without recorded no-effect evidence.
- UNKNOWN resolution without adequate reconciliation evidence.
- Attempts to restart UNKNOWN operations.
- Attempts to turn terminal states back into active states.
- Crash windows between provider execution, journal decisions, receipts, and audit.
- Partial transaction failures and ambiguous database results.

Confirm fencing is effective across processes and not merely within one process.

Check that immutable attempt evidence cannot be overwritten, fabricated, detached from its operation, or silently omitted.

### E. K6 — Idempotency

Examine key derivation, scope, uniqueness, retention assumptions, claim ownership, completion, failure, and replay.

Try to identify ways that:

- Different tenants collide.
- Different business operations accidentally share keys.
- The same logical operation uses different keys after restart.
- A failed or incomplete claim becomes permanently wedged.
- A completed operation executes again.
- A caller mistakes an unresolved outcome for a successful or failed outcome.
- Concurrent claimers perform the same effect.

Verify first-wins and write-once behavior under real PostgreSQL concurrency, not just memory tests.

Do not assume exactly-once external execution. Evaluate whether the implementation correctly handles unavoidable ambiguity.

### F. K7 — Retry behavior

Compare the implementation line by line with the frozen K7 contract.

Inspect:

- Maximum attempts and bounded exponential backoff.
- Deadline and cancellation behavior.
- Jitter requirements.
- Retry-After support where required by the contract.
- Error classification and typed outcomes.
- Retry without an error.
- Sleeper/clock injection and production timer behavior.
- Overflow, invalid policies, and boundary values.
- Whether cancellation can race with another attempt.
- Whether the implementation can retry a non-idempotent or ambiguous effect incorrectly.

Identify any mismatch between the frozen contract, implementation, and tests.

### G. K8 — Receipts

Verify:

- Strict write-once semantics across memory and PostgreSQL.
- Correct operation/attempt identity.
- Receipt association with journal state and provider evidence.
- No receipt can be silently rewritten or substituted.
- Recovery reads do not accidentally append or mutate evidence.
- Failure to persist a receipt is handled safely.
- Concurrent appends produce consistent results.

Examine whether receipt, journal, and audit ordering leaves gaps that can misrepresent what actually happened.

### H. Class B — One-shot background execution

Review `minirun.Tick` and all underlying claim/replay behavior.

Verify:

- Stable tick identity across redelivery and process restart.
- Exactly one logical winner.
- Losing workers wait only within a bounded deadline.
- Timeout is explicit and never becomes a guessed success/failure.
- Terminal failures replay without re-executing effects.
- A crash at every execution boundary has a defined recovery result.
- Identity and tenant isolation are preserved.
- No hidden unbounded goroutines, waits, or retries exist.

Test whether concurrent callers can bypass the same tick identity or create divergent outcomes.

### I. Class C — Bounded batch execution

Review `minirun.RunBatch`.

Verify:

- `MaxItems` is enforced before any effect occurs.
- The bound cannot be bypassed by malformed input, integer overflow, or resume behavior.
- Per-item idempotency keys are stable and correctly scoped.
- Cursor advancement is atomic with the relevant item outcome.
- Partial failures have the documented Continue/Abort semantics.
- Aborted or undecided work can safely resume.
- Completed batches replay the original result without re-execution.
- Shape changes are rejected before fast paths or effects.
- Counters and reports remain correct across crashes and retries.
- Concurrent batch execution cannot corrupt cursor state or duplicate effects.
- UNKNOWN items cannot be silently treated as completed or safe to retry.

Pay particular attention to the crash window between an item effect, its journal decision, and cursor advancement.

### J. Effect execution and authorization

Review `minirun.DoEffect` or the actual equivalent end to end.

The required order and guarantees must be established from code, not comments.

Adversarially test:

- Authorization denial before journal or provider effects.
- Current authorization versus stale or cached authorization.
- Policy revocation during a wait or between attempts.
- Duplicate calls and replay.
- Crashes before, during, and after the external effect.
- Journal, receipt, or audit persistence failures.
- UNKNOWN outcomes and quarantine.
- Typed failure outcomes and caller handling.
- Bypass paths that call effect execution without K3.
- Whether irreversible operations can execute without explicit individual approval or a valid owner-authorized standing policy.

An authorization check that happened once in the past is not automatically valid at the time of a resumed or retried irreversible effect.

The implementation must not treat a local transaction as proof that an external provider effect occurred exactly once.

### K. Admission and generated-code safety

Review the actual `admit/` implementation and its wiring into `studio app validate`.

Verify:

- Strict manifest decoding and rejection of unknown or malformed fields.
- Class-enum and axis validation.
- Control-plane import restrictions.
- Correct handling of justified `admit:allow` escapes.
- Class-D determinism analysis and its bypass resistance.
- Crash-test gates.
- Offline-safe module allowlist behavior.
- Fail-closed behavior when toolchain/module inspection is unavailable.
- Whether the CLI's backward-compatible path can bypass required admission.
- Whether the review summary accurately reflects the executable manifest.
- Whether admission results can become stale after code or manifest mutation.

Explore possible bypasses through aliases, wrappers, indirect calls, build tags, generated files, symlinks, unusual imports, reflection, and other relevant Go mechanisms.

Do not assume a lint is sound merely because its fixture tests pass.

**Carry-forward requirement:** the `crypto/rand` allowance must not make replayed Class-D workflows nondeterministic. Establish the current exact rule and its limitations. Phase 4 must resolve this with a sound boundary: values needed by replayed workflows are generated outside replayed bodies and persisted. Do not silently broaden the review into implementing that change.

### L. Dry-run and fixture isolation

Review the dry-run harness.

Verify that:

- External effects are impossible by construction, not merely disabled by convention.
- Provider clients and live credentials cannot enter the harness through indirect dependencies.
- Memory stores are isolated between scenarios.
- Deterministic plans are stable and complete.
- Time normalization does not hide meaningful nondeterminism.
- Golden comparisons detect meaningful drift.
- Save/Check workflows cannot overwrite or conceal unexpected differences.
- A dry-run result cannot be mistaken for proof of a real external effect.
- Dry-run and actual execution use equivalent decision logic where the design requires parity.

### M. Cross-cutting security and reliability

Look for:

- Race conditions and data races.
- Deadlocks and lock-order inversions.
- TOCTOU vulnerabilities.
- Resource exhaustion and unbounded inputs.
- Tenant-boundary violations.
- Information leakage in errors and logs.
- Unsafe default behavior.
- Ambiguous or swallowed errors.
- Cancellation propagation failures.
- Time and clock assumptions.
- Partial failure and recovery inconsistencies.
- Hidden dependencies on Studio availability after handoff.
- Duplicate or parallel sources of truth.
- Test-only guarantees absent from production code.

## 5. Review method

Work independently.

1. Establish the actual working tree and changed-file surface.
2. Read the frozen architecture and exact primitive contracts before evaluating code.
3. Trace implementation paths from public entry points through storage and recovery.
4. Examine the SQL and migrations directly.
5. Reconstruct important state machines and transaction boundaries.
6. Challenge tests with adversarial scenarios and inspect whether they actually prove the claimed invariants.
7. Run existing relevant tests only where doing so is safe and does not alter user data or existing work.
8. Identify missing tests where the implementation's correctness cannot be established.
9. Perform a bounded self-review for missed cross-cutting risks.
10. Deliver the findings and stop.

Do not merely rerun the implementation agent's test commands and call the result a review.

## 6. Test execution and environment safety

The review is read-only with respect to the repository.

Permitted:
- Source inspection.
- Git status and read-only diff/history inspection.
- Static analysis and existing tests where safe.
- Existing test infrastructure using explicitly disposable databases.
- Temporary review artifacts outside the repository, provided they do not disturb existing user data.

Prohibited:
- Editing, formatting, fixing, or generating repository files.
- Changing migrations or test fixtures.
- Running destructive Git commands (`git reset`, `git restore`, `git clean`, or equivalent).
- Committing, amending, rebasing, or pushing.
- Deploying or changing live infrastructure.
- Connecting to production/Neon databases or live providers.
- Using real provider credentials or executing real effects.
- Deleting or modifying pre-existing databases, containers, files, or unrelated work.
- Changing any other agent's work.

If tests require infrastructure that cannot be safely isolated, mark them NOT RUN and explain why. Do not weaken the environment restrictions to obtain a green result.

A test that was not run is not a pass. A static inspection is not an executed test.

## 7. Findings format

Report every material finding using this structure:

### [SEVERITY] Short finding title

- **Affected area:** Primitive, package, function, migration, or execution path.
- **Evidence:** Exact file paths, symbols, and line ranges.
- **Invariant violated:** Cite the frozen architecture/contract section.
- **Failure scenario:** Concrete sequence of actions, concurrency, crash, or input that exposes the defect.
- **Impact:** Security, data integrity, duplicate effect, authorization bypass, recovery failure, architectural drift, or other consequence.
- **Why existing tests miss it:** Identify the missing assertion or untested path, if established.
- **Required correction:** Describe the underlying invariant that needs to be restored. Do not implement it.
- **Regression evidence required:** Specify the test or proof that would close the finding.

Severity definitions:

- **CRITICAL:** Direct unauthorized external effect, cross-tenant compromise, unrecoverable corruption, or systemic security boundary failure.
- **HIGH:** Serious authorization, fencing, idempotency, concurrency, data-integrity, or recovery defect with realistic impact.
- **MEDIUM:** Material correctness or reliability weakness with constrained impact or viable containment.
- **LOW:** Limited defect, maintainability issue, misleading contract, or missing defense-in-depth.
- **OBSERVATION:** Verified behavior or risk worth recording, but not a defect requiring correction.

Distinguish confirmed defects from suspected risks and unverified concerns. Never invent a finding to make the review appear adversarial.

For each finding, state whether the evidence is:
- Confirmed by code inspection.
- Reproduced by a safe test.
- Inferred but not reproduced.
- Unverifiable in the available environment.

## 8. Required final report

Return one consolidated review report with these sections:

1. **Executive verdict** — CLEAR, CONDITIONAL, or BLOCKED.
2. **Scope inspected** — actual changed files, packages, migrations, and important call paths.
3. **Architecture compliance** — findings against roadmap8.3 and K1–K8.
4. **Security and authority review** — identity, tenancy, K3, approvals, audit, and effect authorization.
5. **PostgreSQL and concurrency review** — transactions, migrations, races, fencing, idempotency, receipts.
6. **Class B/C review** — background execution, batch bounds, cursors, replay, and recovery.
7. **Admission and dry-run review** — soundness, bypasses, and isolation.
8. **Findings register** — all findings in severity order with exact evidence.
9. **Tests and verification** — commands/checks actually run, outcomes, and NOT RUN items.
10. **Residual risks and limitations** — anything that could not be established.
11. **Required remediation sequence** — dependency-aware ordering, without implementation.
12. **Phase 4 readiness decision** — whether WU-RTD may be considered for separate authorization, and precisely what must be resolved first.

## 9. Decision rules

A green test suite is not sufficient to declare the code safe.

Do not approve Phase 4 merely because the implementation reports are complete.

Use these verdicts:

- **CLEAR:** No unresolved Critical or High findings; foundational contracts and boundaries hold; remaining findings are Low/Observations or explicitly accepted non-blocking risks.
- **CONDITIONAL:** No confirmed Critical finding, but one or more material issues must be resolved before Phase 4 or before specific functionality can be activated.
- **BLOCKED:** A confirmed Critical/High issue, foundational contract violation, serious authorization bypass, tenant-isolation failure, unsafe effect/recovery behavior, or inability to establish essential safety properties.

Make the verdict specific. A broad statement such as "tests pass" or "looks good" is not an acceptable conclusion.

## 10. Absolute stop conditions

- Do not implement fixes.
- Do not begin WU-RTD.
- Do not change the frozen Kernel v0 contract.
- Do not introduce a ninth primitive.
- Do not adopt DBOS or another workflow engine.
- Do not implement Mom-n-Pop business functionality.
- Do not perform commits, pushes, deployments, or live operations.
- Do not modify or overwrite the implementation agent's work.
- Do not ask the Owner routine questions or stop for intermediate approval.

If a foundational ambiguity genuinely prevents a reliable judgment, identify the exact ambiguity and its consequences rather than inventing an answer.

## 11. Completion

Finish the independent review, deliver the consolidated report, and stop.

The Owner will review the findings and decide whether remediation is required and whether Phase 4 may be separately authorized.

**This assignment grants review authority only. It grants no implementation authority.**