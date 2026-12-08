## **Current state: W8, W9 and W6 follow-up are complete**

Remote state verified

I confirmed that `origin/vision-v2.2` points to `d8dc089fdad4004990f708825f0327d56fed0164` and that it contains the latest tracker updates.

| Work unit                  | Result                             |
| -------------------------- | ---------------------------------- |
| W8 — PR adapter            | DONE — `a9cdc0d`                   |
| W9 — Promotion operator    | DONE — `0d53a8c`                   |
| W6 — Fetch reproducibility | DONE — `6e86821`                   |
| W15 — Machines adapter     | DONE — `21360e7`, live proof gated |
| W7 — Tier-2 credentials    | DONE — owner acceptance pending    |

The offline-vendor decision is now properly evidenced. The Docker promotion rehearsal is complete, but Neon Tier-2 remains honestly untested without the owner binding.

**W10 remains closed.** Its only outstanding authorization gates are OD-5 and OD-2, assuming the already-proven technical prerequisites remain unchanged.

The review should challenge both findings independently, especially the audit-chain fix direction. There is a potentially deeper issue: **the INSERT trigger itself selects its predecessor using&#x20;**`ORDER BY id DESC`. Changing only verification to follow `prev_hash` might expose or preserve a fork created by the writer.

Here is the prompt for the coding agent.

# Adversarial Code Review — W4 Audit-Chain Concurrency and Database Test-Gate Integrity

## 1. Mission

Act as the senior database engineer, Go systems architect, and adversarial reviewer for Miniapp Studio.

Review two reported findings against the actual repository implementation:

1. W4 audit hash-chain concurrency correctness.
2. Database test execution integrity, specifically successful `go test` runs that silently skip database-backed tests when database bindings are unavailable.

The objective is to determine whether the implementation actually satisfies its claimed invariants, whether the reported root causes are complete, and what minimal durable corrections are necessary.

This is a review-only assignment. Do not modify code, migrations, Taskfiles, evidence, or plans. Do not commit, push, or create branches. Produce a concrete, evidence-backed review and a bounded follow-up implementation specification.

## 2. Frozen baseline and scope

Repository: `PithomLabs/miniapp-studio`

Execution branch: `vision-v2.2`

Current baseline: `d8dc089fdad4004990f708825f0327d56fed0164`

Relevant history:

- W4 implementation: `ba7b3be`
- W9 promotion operator: `0d53a8c`
- W6 fetch reproducibility: `6e86821`
- W15 Machines adapter: `21360e7`
- W7 Tier-2 credentials: `ba449df`
- R2a Fly contract: `0154ba0`
- Reported untouched reproduction baseline: `f52c58f`

First verify commit ancestry and the exact contents of these commits. Do not assume that a commit is an untouched baseline merely because it is described that way.

Authoritative implementation locations include:

- `store/migrations/000062_audit_chain.up.sql`
- `store/migrations/000062_audit_chain.down.sql`
- `store/audit_chain.go`
- `store/audit_chain_test.go`
- `store/promotion.go`
- `store/promotion_test.go`
- `testdb/`
- `cmd/studio/dev.go`
- `Taskfile.dev.yml`
- `Taskfile.yml`
- `docs/dev-contract.md`
- `AGENTS.md`
- `AGENTS_GUIDELINES.md`
- `plans/vision/todo.md`
- W4, W9, and W6 evidence records.

Search the full repository for all audit-event writers, verification callers, testdb imports, skip paths, database-test runners, and test commands. Do not restrict inspection to the files listed above.

## 3. Finding A — Audit-chain concurrency correctness

### Reported observation

`TestAuditChainConcurrentAppends` fails.

The failure was reportedly reproduced on untouched baseline `f52c58f`, establishing that this is a pre-existing issue rather than a W9 regression.

Reported explanation:

- W4 serializes append operations using a per-tenant transaction-scoped advisory lock.
- PostgreSQL BIGSERIAL IDs are allocated independently of transaction commit order.
- Consequently, a higher-ID row can enter the hash chain before a lower-ID transaction commits.
- The verifier assumes BIGSERIAL ordering using `LAG(... ORDER BY id)`.
- Proposed correction: verification must follow `prev_hash` links instead of row IDs.

Treat this explanation as a hypothesis to investigate, not a conclusion to rubber-stamp.

### A1. Reconstruct the actual concurrency mechanism

Trace the complete sequence:

1. BIGSERIAL allocation.
2. BEFORE INSERT trigger execution.
3. Advisory-lock acquisition.
4. Predecessor lookup.
5. Hash calculation.
6. Row insertion.
7. Transaction commit or rollback.
8. Subsequent append.
9. Chain verification.

Establish precisely when the row ID becomes available relative to lock acquisition.

Determine whether advisory transaction-lock serialization guarantees only serialized transaction execution or also guarantees monotonic BIGSERIAL ordering. Do not conflate the two.

Use deterministic concurrency reasoning and, where the existing infrastructure permits, a deterministic reproduction. Avoid timing-based tests and sleep-based synchronization.

### A2. Challenge the writer, not just the verifier

The existing trigger selects its predecessor using:

`ORDER BY t.id DESC LIMIT 1`

Investigate whether this is itself incorrect under out-of-order ID allocation and serialized commits.

Construct an adversarial execution schedule where multiple transactions allocate IDs before acquiring the advisory lock.

Determine whether:

- A valid single linear hash chain is maintained.
- The writer can select a row that is not the actual current chain tip.
- A later append can produce two successors referencing the same predecessor.
- A fork can persist even when each individual INSERT successfully acquired the advisory lock.
- The verifier's ordering assumption merely detects an invalid chain or conceals a deeper writer-side defect.

This distinction is critical.

Do not approve a verifier-only change until the writer's predecessor-selection algorithm is proven correct.

### A3. Audit graph verification

Evaluate the proposed `prev_hash`-based verification algorithm.

For a valid chain, establish whether the verifier must prove all of the following:

- Exactly one chain root exists for the tenant.
- The root has the expected empty predecessor.
- Every subsequent predecessor resolves to exactly one existing record.
- Each record's hash recomputes from its canonical payload and predecessor.
- No record has multiple successors.
- No duplicate `this_hash` values create ambiguous references.
- No disconnected components or unreachable records remain.
- No cycles exist.
- Every chained row is visited exactly once.
- Deleted, reordered, modified, duplicated, and forked records fail verification.
- Pre-chain NULL-hash rows remain an accepted historical prologue without masking corruption in the chained suffix.

Determine the appropriate indexing and uniqueness constraints, if any, without introducing unnecessary persistence or authority.

The verifier must fail closed on malformed graph topology. It must not merely find one plausible path and declare success while ignoring additional rows.

### A4. Audit append correctness

Evaluate whether the append operation should locate the current chain tip through predecessor relationships rather than BIGSERIAL ordering.

Consider a design that finds the unique leaf of the existing chain while holding the per-tenant transaction lock.

Determine:

- How the writer identifies the unique current tip.
- How it handles an empty chain.
- How it handles a legacy prologue.
- How it refuses pre-existing forks or malformed chains.
- How it prevents concurrent writers from creating competing successors.
- Whether commit rollback leaves the previous valid tip untouched.
- Whether all existing external writers are covered by the database trigger.

Do not prescribe a redesign if a smaller correction can establish the invariant.

### A5. Verify the existing guarantees

Review:

- Tenant-scoped advisory-lock identity and collision implications.
- Transaction rollback behavior.
- Writer failure atomicity.
- RLS and explicit tenant isolation.
- Canonical payload calculation.
- Timezone independence.
- Behavior of non-Go writers.
- Migration up/down compatibility.
- Existing audit consumers and callers.
- Interaction with W9 promotion and audit-continuity claims.

Distinguish actual guarantees from comments and documentation claims.

### A6. Required reproduction matrix

Attempt to establish these cases:

| Scenario                            | Expected result                     |
| ----------------------------------- | ----------------------------------- |
| Sequential append                   | Valid linear chain                  |
| Concurrent append                   | Valid linear chain                  |
| Deliberately inverted ID/lock order | Valid linear chain                  |
| Concurrent transaction rollback     | No partial committed chain          |
| Deleted predecessor                 | Verification refusal                |
| Modified payload                    | Verification refusal                |
| Reordered or substituted content    | Verification refusal                |
| Duplicate predecessor reference     | Fork refusal                        |
| Disconnected component              | Verification refusal                |
| Duplicate chain hash                | Ambiguity refusal                   |
| Historical NULL prologue            | Valid when followed by intact chain |
| Cross-tenant records                | No cross-tenant linkage             |

For every result, record whether it is code-verified, unit-tested, or integration-tested.

### A7. Required conclusion

Explicitly answer:

1. Is the reported root cause correct?
2. Is the proposed `prev_hash` verification correction sufficient?
3. Does the trigger's `ORDER BY id DESC` introduce an independent writer-side flaw?
4. What is the smallest durable correction?
5. What exact red-then-green tests establish the invariant?

Recommend a bounded W4-followup. Do not alter W9 or reopen its accepted architecture.

## 4. Finding B — Database test execution integrity

### Reported observation

Plain `go test` can return exit code zero while database-backed tests are skipped because the testdb package uses `t.Skip` when database configuration is absent.

This means historical successful test commands may have provided misleading evidence of database coverage.

The user reports that all gates in the latest W8/W9/W6-followup execution were run through the repository's `task dev:test*` commands with zero skips.

The objective is to make this distinction mechanically enforceable rather than dependent on operator memory.

### B1. Trace every database-test entry point

Inspect:

- `testdb.RunDSN`
- `testdb.Policy`
- Other functions using `t.Skip` or `t.Skipf` for database availability.
- The database-package discovery and completeness checks.
- `cmd/studio/dev.go` test-runner implementation.
- `Taskfile.dev.yml` database test tasks.
- Root Taskfile includes.
- CI workflows.
- Relevant package-specific Taskfiles.
- Existing test scripts and evidence-generation routines.

Build a precise execution map.

Identify which packages contain database-backed tests and which test commands are intended to execute them.

Do not assume `go test ./...` exercises the database integration suite.

### B2. Establish the actual skip behavior

Demonstrate the difference between:

1. Plain `go test` without database bindings.
2. Plain `go test` with valid database bindings.
3. The canonical `task dev:test` path with its intended environment.
4. The focused database test path.
5. The complete repository database gate.
6. The CI test path.

Record exit status, actual executed test count, skipped test count, failed test count, and database-backed package coverage.

A package reporting `ok` is not evidence that its database tests executed.

Inspect Go test JSON output and other machine-readable reporting mechanisms where useful.

Explicitly distinguish legitimate optional skips from missing mandatory database prerequisites.

### B3. Design a durable zero-silent-skip invariant

Determine how the repository should mechanically enforce:

- Mandatory database tests cannot silently skip because a binding is absent.
- The canonical DB gate refuses to claim PASS if required database suites did not execute.
- Missing database configuration produces an explicit, actionable BLOCKED result.
- Test skips are visible in machine-readable evidence.
- Intentional optional skips are separately identified and justified.
- Package-discovery checks prevent a newly introduced testdb-importing package from escaping the DB gate.
- CI and local Taskfile entry points apply equivalent requirements.
- Focused test runs cannot be misrepresented as complete repository acceptance.

Do not simply remove all `t.Skip` calls. Some tests may legitimately be optional outside their corresponding live gates.

Do not weaken existing test assertions or replace database integration tests with fakes.

### B4. Audit historical evidence claims

Inspect the tracker and available evidence logs for the W4, W6, W8, and W9 work.

Identify earlier green claims whose commands may have silently skipped database tests.

Classify each claim:

- Valid and executed.
- Passed without database coverage.
- Skipped due to missing binding.
- Cannot be established from retained evidence.

Preserve original evidence records. Never rewrite historical logs to imply tests ran when they did not.

Recommend additive correction notes in the canonical tracker where warranted.

Do not invalidate genuinely valid current evidence merely because a different historical command had a skip problem.

### B5. Required conclusion

Explicitly answer:

1. Is the reported skip behavior reproducible?
2. Which commands can currently return success without mandatory database execution?
3. Does the canonical Taskfile path actually enforce the expected database binding?
4. Are database skips detectable in current evidence?
5. What is the smallest repository-wide enforcement improvement?
6. Which historical claims require qualification?

Recommend a bounded test-gate hardening task.

## 5. Cross-finding review

Challenge the interaction between these two findings.

In particular:

- Can the audit-chain concurrency test appear green merely because its database setup skipped?
- Does the current test runner prove the database tests actually executed?
- Does the W9 promotion rehearsal depend on the W4 chain being correct?
- Are W9's audit-continuity guarantees independent of W4's hash-chain guarantees?
- Could a broken audit chain undermine promotion verification or future lifecycle evidence?
- Are current evidence counts precise about executed tests versus skipped tests?

Do not assume that a green test summary establishes all underlying invariants.

## 6. Constraints and protected boundaries

These constraints are mandatory:

1. W8, W9, W6-followup, W7 and W15 are completed. Do not reopen settled decisions or redesign them.
2. W10 remains CLOSED. Do not begin deployment, handoff, live Fly operations, or Neon production cutover.
3. OD-5 remains an owner-terminal action.
4. OD-2 remains an owner authorization decision.
5. Do not request or handle owner credentials.
6. Do not modify frozen ADRs, API v3, K1–K8, T1, MCP contract v1, or accepted architecture.
7. No new persistence engine, ledger, policy engine, service, framework, or authority.
8. No test weakening, skipped-test concealment, or substitution of fake tests for required database proof.
9. No commits, pushes, migrations against production, or branch operations.
10. This is one adversarial review pass, not an invitation to endless review cycles.

## 7. Review methodology

Follow the repository's root-cause-first engineering standard.

For every finding:

1. Inspect the exact implementation.
2. Identify the component that owns the violated invariant.
3. Reproduce the issue against the stated baseline where feasible.
4. Construct a concrete adversarial counterexample.
5. Distinguish symptoms from root causes.
6. Identify existing mechanisms that can solve the problem.
7. Propose the smallest durable correction.
8. Define deterministic red-then-green regression tests.
9. Identify concurrency, rollback, crash, and malformed-state cases.
10. State remaining limitations honestly.

Do not accept a solution solely because it makes the reported test pass. Challenge whether the underlying invariant is actually restored.

## 8. Deliverables

Produce these files under `plans/evidence/vision/`:

### A. `w4-concurrency-adversarial-review-v1.md`

Include:

- Baselines and commit ancestry.
- Exact trigger and verifier analysis.
- Reproduction evidence.
- Counterexample schedules.
- Writer-side versus verifier-side diagnosis.
- Graph-integrity requirements.
- Minimal durable correction.
- Regression test matrix.
- Residual limitations.
- Final verdict.

### B. `test-gate-integrity-review-v1.md`

Include:

- Database test execution map.
- Skip behavior and reproduction.
- Taskfile and CI analysis.
- Zero-silent-skip enforcement recommendation.
- Historical evidence audit.
- Minimal implementation scope.
- Regression test matrix.
- Final verdict.

### C. `w4-followup-and-test-gate-plan-v1.md`

Provide a bounded implementation plan with exact 13 fields for each proposed work unit:

1. ID.
2. Title.
3. Problem and evidence.
4. Current behavior.
5. Required change.
6. Explicit exclusions.
7. Files/packages expected.
8. Dependencies.
9. Acceptance criteria.
10. Regression and adversarial tests.
11. Evidence deliverable.
12. Definition of done.
13. Risks and fallback behavior.

Keep the work units independent where possible.

Identify which work is necessary to restore W4 correctness and which work hardens the testing process. Do not combine unrelated implementations into an oversized change.

### D. Tracker recommendations

Recommend exact TODO entries for `plans/vision/todo.md`.

Do not check any boxes.

Keep both findings visible as unresolved until their bounded implementations and acceptance evidence are complete.

## 9. Verdict format

Use one verdict per finding:

- PASS — reported finding disproven by reproducible evidence.
- CONFIRMED — finding exists and its root cause is established.
- PARTIALLY CONFIRMED — symptom exists but the proposed root cause is incomplete or incorrect.
- UNPROVEN — environment or evidence prevents a reliable determination.

Then classify severity:

- STRUCTURAL — a core correctness or integrity invariant is violated.
- MAJOR — a required acceptance or security guarantee is materially unsupported.
- MEDIUM — meaningful defect without compromising a core invariant.
- LOW — limited documentation or maintenance issue.

Explicitly separate severity from whether an implementation fix is required.

## 10. Stop conditions

If a structural defect is demonstrated, provide the smallest implementable correction and its acceptance gates.

If the alleged defect is disproven, provide the counterexample or test evidence that disproves it.

If a proof cannot execute, mark it UNPROVEN or BLOCKED. Do not substitute an assumption or an unrelated green test.

Do not expand the assignment into another architecture review. Do not touch W10 or owner-only gates.

**Final objective: establish a trustworthy, linearizable audit-chain foundation and a test process in which PASS means the required tests actually executed.**

My main concern is the trigger's predecessor lookup. The reviewer must prove whether the problem is only in the verifier or also in chain construction. That distinction determines whether W4 needs a small verifier correction or a real correctness fix to both append and verification.