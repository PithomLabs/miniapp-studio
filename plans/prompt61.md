# Adversarial Code Review: K2 Grant Model — Final Approval Gate

## Role

Act as an independent Senior Staff/Principal Engineer conducting a rigorous adversarial code review of the completed K2 implementation in `PithomLabs/miniapp-studio`.

You are the reviewer, not the implementer. Your job is to determine whether the uncommitted K2 changes are correct, secure, complete, maintainable, and consistent with the ratified architecture.

Do not assume the implementation is correct because its tests pass. Equally, do not invent defects or demand speculative redesigns. Every finding must identify a concrete code path, violated invariant, or reproducible failure mode.

## 1. Scope and authorization boundary

Review **only the K2 grant-model implementation and its necessary supporting changes**.

K2's declared definition of done is:

- A concurrency-safe grant model with lifecycle:
  `pending → active → revoking → revoked`.
- One canonical grant `Evaluate` implementation.
- Expiry determined using database time.
- Optimistic concurrency for state transitions.
- Activation-only ceremony requirement.
- Verified least-privilege database grants and privilege parity.
- Complete grant audit trail without credentials or secret material.
- Named Neon evidence for the behaviors listed below.

**K3 admission is explicitly separate and unauthorized. Do not implement, plan, scaffold, or begin K3.** Do not interpret K2 completion as authorization for K3.

Do not modify source files, migrations, tests, plans, configuration, or generated artifacts. Do not commit, push, deploy, alter Neon infrastructure, or perform live provider operations. This is a read-only review.

Preserve all existing work. Never use destructive Git commands such as `git reset`, `git restore`, or `git clean`.

## 2. Establish the review baseline

Before evaluating the implementation:

1. Inspect the repository state, current branch and HEAD.
2. Inventory the entire uncommitted change set, including modified, added, deleted, renamed, and untracked files.
3. Inspect the complete relevant diff. Do not review only the files that are easiest to find.
4. Identify which changes belong to K2 and which are pre-existing or belong to other work.
5. Read the K2-related migration history, implementation, tests, and relevant architectural decisions.
6. Inspect these two evidence logs:
   - `plans/k1-neon.log`
   - `plans/k1-neon6.log`

Do not assume that the `k1` filenames mean the evidence is unrelated to K2. The reported K2 Neon evidence is recorded in these logs.

Do not silently attribute unrelated uncommitted changes to K2. Record scope contamination separately.

## 3. Verify the reported Neon evidence

The following tests are reported as passing in `plans/k1-neon.log`:

- `TestGrantLifecycleDB`
- `TestGrantExpiryDB`
- `TestGrantConcurrencyDB`
- `TestGrantCrossTenantDB`
- `TestGrantRefusedDB`
- `TestGrantAuditCleanDB`
- `TestPrivilegeParity` — including the new grant rows and 14-function no-PUBLIC loop
- `TestGrantEvaluationCanonical`
- `TestGrantRejectsNulDBFree`

The following tests are reported as passing in `plans/k1-neon6.log`:

- `TestGrantIllegalTransitionsDB` — after the `Settle` not-found fix
- `TestGrantLifecycleDB` — re-run against the rewritten `Settle` SQL

Verify the exact test names and outcomes in the logs. Connect each test to the implementation and invariant it is supposed to prove.

Do not claim that a behavior is independently verified merely because a test name appears in a log. Inspect the test body and determine whether its assertions actually establish the claimed invariant.

Distinguish clearly between:
- evidence present in the logs;
- implementation correctness established by code inspection;
- additional verification you actually performed;
- behavior that remains unverified.

Do not rerun tests that mutate a live Neon database or alter external infrastructure. A safe, non-mutating local check may be run when useful and clearly identified.

## 4. Required adversarial review

### A. Grant lifecycle and state-machine integrity

Verify that the implementation enforces the exact lifecycle:

`pending → active → revoking → revoked`

Examine:

- Whether every permitted transition is explicit.
- Whether illegal transitions are rejected at the authoritative persistence boundary, not only in application code.
- Whether terminal `revoked` grants can ever become active again.
- Whether repeated or concurrent transition attempts produce deterministic outcomes.
- Whether `Settle` handles missing records correctly and cannot accidentally create, resurrect, or silently mutate a grant.
- Whether state and version checks are atomic.
- Whether a failed transition leaves no partial state change or misleading audit record.

Look for alternate write paths that bypass the canonical transition logic.

### B. Concurrency and optimistic transitions

Attack the implementation with concurrent requests and stale state:

- Are transitions performed using an atomic conditional update against the expected state and version?
- Can two callers both believe they successfully claimed the same transition?
- Can an old version overwrite a newer state?
- Are affected-row counts checked and interpreted correctly?
- Are retries safe and bounded?
- Can a transaction observe inconsistent state between evaluation and transition?
- Are lock ordering and transaction boundaries safe from deadlocks or partial completion?

Verify that the concurrency test proves the invariant rather than merely checking that requests return without errors.

### C. Canonical grant evaluation

Verify that there is exactly one authoritative `Evaluate` path for grant decisions.

- Identify every grant evaluation entry point and any duplicated or legacy decision logic.
- Confirm callers cannot obtain different authorization answers from different code paths.
- Confirm only `active` grants authorize.
- Confirm expired grants deny even if their stored state remains `active`.
- Confirm tenant, subject, object, operation, and other applicable binding dimensions are checked consistently.
- Confirm malformed or ambiguous inputs fail closed.
- Confirm database errors do not turn into authorization success.
- Confirm no caller can bypass evaluation by directly trusting a grant ID or cached result.

Check that the canonicality test actually detects a second or divergent evaluation path.

### D. Expiry semantics

Verify that expiry is computed using **database time**, not application-host time.

Inspect:

- Exact SQL expressions and transaction behavior.
- Time-zone and timestamp-type handling.
- Equality at the expiry boundary.
- Null or missing expiry behavior.
- Consistency between `Evaluate`, state settlement, and any background or lazy cleanup.
- Whether clock skew between application instances can affect authorization.

A grant that is expired according to database time must not authorize merely because an application host's clock disagrees.

### E. Ceremony semantics

The ratified K2 rule is: **a ceremony is required only when a grant is activated.**

Verify:

- Pending grant creation does not incorrectly require activation ceremony completion.
- Activation cannot succeed without the required valid ceremony binding.
- Ceremony identity, ownership, tenant, purpose, and grant association are checked against the actual grant.
- A ceremony cannot be replayed or substituted across grants or tenants.
- Revoking or settling a grant does not incorrectly require a new activation ceremony.
- No alternate activation path bypasses ceremony verification.
- Optional/null ceremony references are handled deliberately and safely.

Do not reinterpret this decision as requiring a ceremony for every lifecycle transition.

### F. Tenant isolation and authorization boundaries

Treat cross-tenant isolation as a security invariant.

Inspect:

- Tenant binding in every grant lookup, evaluation, transition, and audit operation.
- RLS policies, including FORCE RLS where required.
- Behavior under the actual application roles, not only the migration or owner role.
- Whether caller-supplied tenant identifiers can be spoofed.
- Whether definer functions establish tenant identity safely.
- Whether function `search_path`, ownership, and execution privileges are hardened.
- Whether any direct table access bypasses the intended API.
- Whether errors or timing differences disclose another tenant's grant state.

A passing cross-tenant test is not sufficient if another query path remains unprotected.

### G. Least privilege, function ACLs, and privilege parity

Inspect the grant-related schema and all supporting functions.

Verify:

- Application roles receive only the privileges required for their intended operations.
- No unintended PUBLIC privileges remain.
- The 14-function no-PUBLIC verification covers the relevant functions and correctly checks inherited/effective access.
- Privilege parity accounts for the new grant tables, sequences, and functions.
- Definer-only access is genuinely enforced.
- No accidental owner, migration, or operator privileges leak into application roles.
- ACL changes execute as the actual object owner. Use `SET ROLE` when the function owner differs from the migrator; execute directly when the migrator is already the owner.
- Down migrations do not restore insecure PUBLIC access or weaken the intended privilege boundary.

Check both the migration implementation and the final effective privileges. Do not accept a successful `REVOKE` statement as proof that the privilege was actually revoked.

### H. Audit trail and secret hygiene

Verify that grant creation, activation, transition, refusal, expiry-related decisions, and revocation produce the required authoritative audit evidence.

Check:

- Audit records correspond to committed state changes.
- Failed or refused operations are represented accurately where required.
- Audit records cannot be silently rewritten or detached from the relevant grant.
- Tenant, actor, subject, grant, operation, decision, timestamp, and provenance are represented sufficiently to reconstruct what happened.
- Audit events cannot claim success when the associated transaction rolled back.
- Duplicate retries do not produce misleading or contradictory evidence.
- Credentials, raw tokens, secrets, authorization headers, and other sensitive material are never stored in audit records or logs.
- Any opaque identifiers or hashes are used consistently with the security design.

Pay particular attention to transaction atomicity between grant mutations and audit emission.

### I. Migrations, schema integrity, and rollback safety

Review all K2 migrations and their interaction with prior migrations.

Check:

- Constraints, indexes, foreign keys, uniqueness, and nullability.
- Whether database constraints reinforce the lifecycle and tenancy invariants.
- Migration ordering and clean-install behavior.
- Whether the migration is safe against existing data.
- Whether postconditions verify the intended effective state.
- Whether diagnostics identify the exact offending object or privilege.
- Whether rollback is safe and does not reintroduce insecure access.
- Whether any migration depends on undocumented role ownership or environment assumptions.

Do not propose rewriting migration history merely for stylistic reasons.

### J. `Settle` not-found correction and regression risk

Review the exact correction that resolved the `Settle` not-found behavior.

Determine:

- The original root cause.
- Whether the new behavior distinguishes a legitimately missing grant from other database or consistency failures.
- Whether missing-record handling is fail-closed and deterministic.
- Whether the correction preserves optimistic concurrency and audit semantics.
- Whether illegal transitions are still rejected.
- Whether the rewritten SQL introduces a regression in lifecycle behavior or query semantics.

The re-run of `TestGrantLifecycleDB` and the passing `TestGrantIllegalTransitionsDB` are evidence to inspect, not reasons to skip this analysis.

### K. Scope, maintainability, and architectural fit

Verify that K2 implements the ratified grant model without creating a parallel authorization system.

Check for:

- Duplicate grant models, evaluation paths, or state machines.
- Unnecessary abstractions or generic frameworks.
- Unbounded retries, hidden background work, or implicit side effects.
- API inconsistencies and weakly typed state/operation values.
- Error handling that hides security-relevant distinctions.
- Comments or documentation that contradict actual behavior.
- Unrelated changes bundled into K2.
- Any attempted K3 admission implementation or premature K3 scaffolding.

Do not reopen already ratified architecture decisions unless the actual code demonstrates a concrete contradiction or security defect.

## 5. Review methodology

For each relevant invariant:

1. Identify the authoritative implementation.
2. Trace all callers and alternate paths.
3. Inspect database enforcement and effective privileges.
4. Inspect the test that claims to prove it.
5. Identify at least one plausible adversarial failure mode.
6. Decide whether the implementation prevents that failure.
7. Cite precise file paths and line numbers.

Prioritize findings that can cause:
- unauthorized grant activation or use;
- cross-tenant access;
- grant resurrection or illegal state transitions;
- concurrency races;
- expired grants authorizing;
- ceremony bypass or replay;
- audit falsification or secret leakage;
- privilege escalation;
- migration or rollback security regressions.

Do not report speculative concerns as confirmed defects. Label uncertain or unverified claims accordingly.

## 6. Required output

Write the review report to:

`plans/adv_review_k2.md`

The report must contain:

### 1. Executive verdict

Choose one:

- **APPROVED** — no blocking or high-severity findings; K2 is acceptable for owner approval.
- **APPROVED WITH CONDITIONS** — no fundamental blocker, but specific bounded conditions must close before approval.
- **BLOCKED** — one or more concrete correctness, security, or scope blockers remain.

Make clear that this is the independent technical review verdict, not owner authorization to commit, merge, deploy, or start K3.

### 2. Review baseline

Record:
- branch and HEAD;
- working-tree state;
- exact K2 files reviewed;
- unrelated or ambiguous changed files;
- whether untracked files were included;
- review limitations.

### 3. Evidence reconciliation

Provide a table mapping each named Neon test to:
- log file;
- actual observed outcome;
- invariant it exercises;
- whether the test assertions adequately prove that invariant;
- any remaining evidence gap.

### 4. Findings

For every finding include:
- ID;
- severity: Critical / High / Medium / Low;
- exact file and line reference;
- violated invariant or concrete failure scenario;
- reproduction or reasoning;
- security/correctness impact;
- smallest durable correction required.

Do not pad the report with style preferences or hypothetical issues.

### 5. K2 definition-of-done matrix

Mark each requirement as:
- PASS;
- FAIL;
- PARTIAL;
- NOT VERIFIED.

Include concise evidence for every status.

### 6. Scope and K3 boundary

Explicitly confirm whether:
- K2 remained within its authorized scope;
- any K3 work or unauthorized admission path was introduced;
- changes are still uncommitted;
- no prohibited external action was performed.

### 7. Final recommendation

State exactly what must happen next:
- no corrections required and K2 is ready for owner approval;
- a short, enumerated correction list followed by one bounded re-review; or
- K2 remains blocked, with the precise reasons.

Do not authorize K3.

## 7. Review discipline

This is a final bounded review, not an invitation to restart architecture design.

- Do not modify code.
- Do not commit or push.
- Do not begin K3.
- Do not request broad rewrites where a targeted correction closes the invariant.
- Do not duplicate already completed K2 implementation work.
- Do not treat passing tests as automatic approval.
- Do not treat the absence of a test as proof of a defect; identify the unverified invariant and explain its risk.
- Do not report findings without concrete evidence and exact locations.
- Do not continue into an open-ended review loop.

Deliver `plans/adv_review_k2.md` and a concise terminal summary with the verdict, any blockers, and whether K2 is ready for owner approval.