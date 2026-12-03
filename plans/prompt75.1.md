# F1 Remediation — Root-Cause Investigation and Implementation Plan

You are the senior Go kernel engineer and architect responsible for Miniapp Studio's K1–K8 execution kernel.

Read the complete adversarial review:

`plans/evidence/wu-bc/adversarial-k3tx-review.md`

The review verdict is BLOCKED on one Medium finding (F1) and three Low findings (F2–F4).

Your immediate assignment is to produce a precise, evidence-backed remediation plan for F1. **This assignment does not authorize implementation or modification of source files.**

## 1. Objective

Resolve the semantic defect involving fenced handler outcomes and outer cancellation.

The independent review reports:

**F1 [Medium]**

1. Fenced handler outcomes are recorded as terminal item/tick failures instead of being treated as redriveable ownership/fencing outcomes.
2. Batch Memory and PostgreSQL behavior diverges deterministically under outer cancellation:
   - Memory records a failure.
   - PostgreSQL returns a conflict.
3. Three deterministic reproductions were recorded.

Treat these as reported observations. Independently inspect the implementation and reproduce the behavior before proposing a correction.

The goal is to establish one coherent execution contract across Memory and PostgreSQL, preserving the kernel's lifecycle, fencing, journal, and recovery guarantees.

## 2. Investigate the actual root cause

Inspect the complete relevant paths, not just the functions named by the reviewer.

At minimum, investigate:

- `kernel/minirun/effect.go`
- `kernel/minirun/bundle.go`
- `kernel/minirun/cancel.go`
- Tick execution and outcome recording.
- Batch execution, cursor/item lifecycle, and outcome recording.
- Memory bundle implementation.
- PostgreSQL bundle implementation.
- K6 claim, adoption, lease renewal, and fencing behavior.
- Existing cancellation and redrive tests.
- The Row 16 single-charge fix and its regression tests.
- ADR-Kernel-0001 v6 and relevant lifecycle contracts.

Trace the complete execution path from handler invocation through cancellation, fencing, durable outcome recording, and subsequent recovery.

Identify exactly where a fencing-related outcome is converted into a terminal business failure.

Determine whether the problem is:

- Incorrect error classification.
- Incorrect lifecycle transition.
- Incorrect interpretation of caller cancellation.
- Incorrect Memory/PostgreSQL parity.
- An inappropriate durable write after ownership has been lost.
- A combination of these.

Do not assume the immediate failing branch is the root cause.

## 3. Define the required semantic contract

Before recommending code changes, explicitly define the distinction between:

**Business failure:** the handler actually executed and produced a valid business-level failure that should be durably recorded.

**Fencing/ownership loss:** the handler must stand down because its execution ownership is no longer valid. It must not manufacture a terminal business decision merely because its local execution was interrupted.

**Caller cancellation:** the caller has withdrawn the current execution. Determine the exact interaction with fencing and recovery semantics.

**Deadline exceeded:** preserve the already-established timeout behavior. Do not accidentally convert genuine timeout decisions into ordinary cancellation stand-down.

The plan must answer:

1. Which outcomes are permitted to be durably recorded by a fenced or canceled owner?
2. Which conditions must leave an item/tick eligible for safe recovery or adoption?
3. Which owner is allowed to record the terminal business outcome?
4. What must happen when the handler has already produced a result but loses its lease before recording it?
5. How must Memory and PostgreSQL arbitrate the same sequence?
6. What should a subsequent adoption observe?
7. How are previously confirmed external effects protected from duplicate execution?

Provide a transition table covering at least:

- Normal success.
- Genuine handler failure.
- Context cancellation.
- Deadline exceeded.
- Lease renewal failure.
- Stale generation.
- Cancellation concurrent with outcome recording.
- Recovery/adoption after the previous owner stands down.
- An external effect completed before local cancellation.
- An external effect with an ambiguous provider outcome.

Do not invent a new terminal state or kernel primitive to avoid resolving the actual contract.

## 4. Protect the Row 16 single-charge fix

The Row 16 correction must remain valid.

Its established behavior is:

- Ancestor context cancellation causes `DoEffect` and `AdoptAndDecideOwned` to stand down with `ErrFenced`, deciding nothing.
- `context.DeadlineExceeded` retains its timeout decision semantics.
- Adoption after expiry uses stable provider-key deduplication.
- No poisoned FAILED journal decision is written when the execution was fenced by its caller.

Your F1 proposal must not regress these guarantees.

In particular, examine whether a retry or adoption after outer cancellation can:

- Reissue an already-completed provider effect.
- Generate a different idempotency key.
- Overwrite a previously confirmed decision.
- Convert UNKNOWN into an unjustified FAILED or success result.
- Allow a stale owner to commit after a replacement owner adopts.

Preserve the principle that a real external effect and its durable evidence must never be confused with the lifetime of the process that attempted it.

## 5. Design a minimal correction

Recommend the smallest correction that restores one coherent contract.

Consider alternatives only where necessary. For each viable alternative, record:

- Exact files and symbols affected.
- Why it corrects the underlying invariant.
- How it affects Memory and PostgreSQL.
- Whether it changes any public API or frozen contract.
- Compatibility with ADR-Kernel-0001 v6.
- Potential deadlocks, lock-order changes, TOCTOU windows, or stale writes.
- Recovery and crash behavior.
- Test coverage needed.

Prefer fixing the shared semantic contract over implementing unrelated backend-specific workarounds.

Do not broaden TxPolicy beyond the two ratified cancellation entrypoints. Do not change K5/K6 vocabulary or introduce another cancellation framework.

## 6. Required regression evidence

Specify deterministic tests that prove the defect before the fix and the corrected behavior afterward.

The test plan must cover both Memory and PostgreSQL and include:

1. Fenced tick handler outcome does not become a false terminal business failure.
2. Fenced batch item outcome does not become a false terminal business failure.
3. Outer cancellation produces equivalent Memory and PostgreSQL semantics.
4. Valid business failures remain durably terminal.
5. Genuine deadline-exceeded semantics remain unchanged.
6. Stale generations cannot write durable outcomes.
7. A subsequent valid owner can adopt and recover safely.
8. Completed items are never replayed.
9. External single-charge behavior is preserved.
10. Concurrent cancellation/outcome-recording races have only legal terminal outcomes.
11. Storage and commit failures do not produce false success or false failure.
12. Existing K3-tx cancellation and Row 16 regressions remain green.

Tests must use deterministic synchronization barriers, controlled cancellation, or fault-injection seams. Do not rely on sleeps or probabilistic race reproduction.

Explain what each test proves about the invariant. Merely increasing `-count` is not a sufficient correction.

## 7. Low findings F2–F4

Review the three Low findings in the adversarial report:

- F2: Batch cursor-creation mechanism deviates from ADR text despite behavioral conformance.
- F3: Tracker rows 9/12 cite retired tests.
- F4: ADR header is stale.

For each, recommend the smallest documentation correction and identify its exact file.

Do not change those files during this planning assignment.

They must not trigger a redesign or reopen settled ADR decisions.

## 8. Architecture and technology boundaries

All work remains subject to existing architectural decisions:

- Preserve K1–K8. No ninth primitive.
- Preserve the ratified ADR-Kernel-0001 v6 contract.
- No second persistence adapter.
- No DBOS or Riverqueue additions to the kernel.
- No changes to the kernel's PostgreSQL-only storage contract.
- No business-domain policy inside the kernel.
- No weakening of K5/K6 guarantees.
- No unapproved authority, workflow engine, or scheduler.
- Do not introduce a workaround that makes Memory and PostgreSQL agree by weakening both.

The larger Miniapp Studio framework remains technology-agnostic at the application-library layer except for the explicitly mandated PostgreSQL/Neon and Class A–D execution substrates. This kernel remediation must not create additional stack dependencies or expand kernel responsibilities.

## 9. Repository and infrastructure safety

Before investigation:

1. Confirm current branch, HEAD SHA, and worktree state.
2. Preserve existing modifications and evidence.
3. Identify the source revision corresponding to the review's findings.
4. Record the commands used for reproductions.
5. Use isolated test state.

Do not:

- Modify source code.
- Modify migrations.
- Modify ADR or tracker files.
- Commit, reset, stash, rebase, or clean.
- Remove or recreate retained PG16/PG18 containers.
- Modify or overwrite existing evidence logs.

The PG16 and PG18 containers are intentionally retained. Do not run destructive cleanup.

## 10. Deliverable

Write one consolidated plan:

`plans/evidence/wu-bc/f1-remediation-plan.md`

It must contain:

1. Executive summary.
2. Verified baseline and source SHA.
3. Exact deterministic reproductions of F1.
4. Root-cause explanation with file/symbol references.
5. Canonical outcome and lifecycle contract.
6. Memory/PostgreSQL behavior comparison.
7. Recommended minimal correction.
8. Alternatives considered and rejected.
9. Row 16 and single-charge compatibility analysis.
10. Deterministic regression-test matrix.
11. Exact verification commands.
12. F2–F4 documentation correction list.
13. Risks, residuals, and explicit acceptance criteria.

End with one of these verdicts:

- **READY FOR IMPLEMENTATION** — root cause established, contract unambiguous, correction narrowly scoped, and regression tests specified.
- **STRUCTURAL DECISION REQUIRED** — a genuine conflict with the ratified ADR or frozen kernel contracts prevents a safe implementation. State the exact conflict and evidence.

Do not use the second verdict for ordinary implementation uncertainty.

## 11. Execution discipline

This is a focused remediation, not another architecture review cycle.

Investigate the actual invariant failure. Do not produce multiple competing plans, speculative redesigns, or an expanded roadmap.

No code changes during this assignment. Once the plan is delivered, the Owner will authorize implementation.

Raise only genuine structural blockers involving correctness, authorization, data integrity, durability, or the ratified architecture.

The objective is to close F1 permanently, preserve the already-proven K3-tx and Row 16 guarantees, and restore independently verified M5 completion.