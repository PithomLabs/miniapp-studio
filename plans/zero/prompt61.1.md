# K2 Remediation: Close Adversarial Review Findings

## Role

Act as the Senior Go/PostgreSQL Engineer responsible for implementing the corrections from the independent K2 adversarial code review.

Repository: `PithomLabs/miniapp-studio`

Primary review report: `plans/adv_review_k2.md`

Your assignment is to close the identified K2 defects with the smallest durable corrections, add regression tests, and produce implementation evidence suitable for one bounded independent re-review.

You are the implementer, not the final approver. Do not approve your own work.

## 1. Authorization and scope

You are authorized to implement corrections for these findings:

- K2-H1 — multi-grant evaluation semantics.
- K2-H2 — ceremony binding verification.
- K2-M1 — database error classification.
- K2-M2 — audit actor attribution and `created_by` validation.
- K2-M3 — audit-table mutability assessment and disposition.
- K2-L1 — NULL-expiry documentation.
- K2-L2 — lifecycle API consistency and edge cases.

**K3 admission remains explicitly unauthorized.**

Do not implement, scaffold, plan, or activate K3. Do not introduce production grant callers, agent dispatch, admission workflows, or new authorization entry points. Zero K3 production callers must remain true.

Do not expand the architecture or replace the existing grant model. Reuse the established packages, contracts, database patterns, and security primitives.

## 2. Preserve existing work and establish the baseline

Before editing:

1. Inspect branch, HEAD, working-tree status, and the complete changed/untracked-file inventory.
2. Read `plans/adv_review_k2.md` in full.
3. Inspect the current grant implementation, tests, migration history, audit emitter, approval/ceremony implementation, RLS and privilege policies.
4. Inspect the test evidence in:
   - `plans/k1-neon.log`
   - `plans/k1-neon6.log`
5. Identify the exact current implementation corresponding to each finding. Do not rely on stale line numbers from the review.
6. Record any changes made by other workstreams. Do not overwrite, discard, or attribute unrelated work to K2.

Preserve all existing passing behavior, especially:
- the four-state grant lifecycle;
- optimistic concurrency;
- cross-tenant isolation and RLS;
- effective privilege parity;
- the 14-function no-PUBLIC verification;
- atomic secret-free audit emission;
- the corrected `Settle` not-found behavior.

Never use destructive Git commands such as `git reset`, `git restore`, or `git clean`.

Do not commit, push, merge, deploy, or perform unrelated infrastructure operations.

## 3. K2-H1 — Correct multi-grant evaluation

### Defect

The current `Evaluate` selects only the latest-updated matching grant using an ordering equivalent to:

`ORDER BY updated_at DESC LIMIT 1`

This violates the documented existential contract:

A grant decision must authorize if at least one matching grant is active and unexpired.

A newer expired, pending, or revoking grant must not shadow an older valid grant.

### Required correction

Investigate the current SQL and preserve its tenant, subject, object, and operation matching constraints.

Implement deterministic authorizing-first evaluation:

1. Find all grants matching the complete authorization tuple.
2. Determine authorization using database time.
3. An active, unexpired matching grant must win whenever one exists.
4. If no matching grant authorizes, select a deterministic representative for the refusal result.
5. Define stable tie-breaking so identical timestamps cannot produce flapping decisions.
6. Preserve fail-closed behavior on database errors.
7. Preserve the existing refusal taxonomy where meaningful; do not falsely report `no-grant` when a matching but non-authorizing grant exists.

Prefer a query that makes the existential authorization condition obvious and reviewable. Do not create another evaluation implementation or a parallel authorization path.

### Required regression tests

At minimum:

- Older active/unexpired + newer expired → ALLOW.
- Older active/unexpired + newer pending → ALLOW.
- Older active/unexpired + newer revoking → ALLOW, provided the older grant remains valid.
- Newer active/unexpired + older expired → ALLOW.
- Only expired matching grants → DENY with the correct reason.
- Only pending/revoking matching grants → DENY with the correct reason.
- No matching grant → DENY with the existing no-grant result.
- Multiple valid grants → deterministic ALLOW.
- Same-timestamp candidates → deterministic result.
- Different tenant, subject, object, or operation → no accidental match.

Use database time for expiry. Include the NULL-expiry case and the exact expiry boundary in the tests where appropriate.

Do not weaken RLS or introduce broader lookup permissions to implement this.

## 4. K2-H2 — Verify and consume activation ceremonies

### Defect

The current activation gate checks only that `ceremony_ref` is a nonempty string. Any arbitrary string can activate any grant, and the reference can be replayed or substituted across grants and tenants.

The review identified the existing `approve.Record` mechanism in `approve/approve.go`. Reuse the established approval/ceremony architecture rather than inventing a parallel authorization system.

### Required contract

Preserve the ratified rule:

**A valid ceremony is required only when a grant is activated.**

Pending grant creation, revocation, and settlement must not acquire an unrelated activation-ceremony requirement.

Activation must establish all of the following:

- The ceremony actually exists and was validly recorded.
- Its tenant matches the grant tenant.
- Its actor/owner identity is valid and attributable.
- Its purpose is the required grant-activation purpose.
- It is bound to the exact grant being activated.
- It has not already been consumed.
- It cannot be replayed or substituted for another grant or tenant.
- Verification and consumption are atomic with grant activation.

### Implementation direction

First inspect the full `approve` implementation, persistence model, transaction APIs, and ownership semantics.

Reuse `approve.Record` and existing ceremony verification wherever possible.

If the existing approval record cannot safely provide grant-bound, single-use semantics, add the smallest durable ceremony-binding mechanism needed. A ceremony ledger may record the ceremony identity, tenant, grant, actor, purpose, fingerprint or equivalent provenance, and consumption state.

Do not build a general approval framework. Do not duplicate the existing approval package.

The verification and single-use consumption must participate in the same authoritative database transaction as activation. A ceremony must not be consumed when activation rolls back, and concurrent activation attempts must not consume the same ceremony twice.

Use a forward-only migration if schema changes are required. Inspect existing migration/test conventions before choosing the migration strategy. Never silently rewrite an already-applied migration.

### Required regression tests

- Missing ceremony is rejected.
- Unknown ceremony reference is rejected.
- Arbitrary nonempty string is rejected.
- Wrong tenant is rejected.
- Wrong actor/owner is rejected.
- Wrong purpose is rejected.
- Ceremony bound to another grant is rejected.
- Replayed or already-consumed ceremony is rejected.
- Concurrent activation attempts cannot consume one ceremony more than once.
- Activation and ceremony consumption roll back atomically.
- Pending creation does not require a ceremony.
- Revocation and settlement do not require a new activation ceremony.
- Valid activation succeeds and leaves durable, auditable evidence.

### Do not weaken the contract

Do not solve H2 by silently treating a nonempty string as valid evidence.

Do not narrow the ratified ceremony requirement yourself. If the existing approval architecture makes the required guarantee impossible without a substantive Owner decision, stop at that decision point and document the exact conflict. Do not invent a weaker security rule to make the implementation pass.

## 5. K2-M1 — Distinguish not-found from database failures

### Defect

Transition lookup paths currently convert every database error into `ErrNotFound`.

This can hide connection failures, permission errors, serialization failures, and other operational problems. In particular, a caller might wrongly conclude that an active grant does not exist and fail to complete revocation.

### Required correction

For transition paths such as `Activate`, `Revoke`, and `Settle`:

- Map `pgx.ErrNoRows` to `ErrNotFound`.
- Propagate other database errors with their original cause preserved.
- Preserve fail-closed authorization behavior.
- Do not change `Evaluate` into an authorization-success fallback. A failed evaluation must still deny.

### Required tests

- Missing grant returns `ErrNotFound`.
- Closed pool or equivalent database failure does not return `ErrNotFound`.
- Other database failures preserve useful error information.
- Existing illegal-transition and concurrency tests remain green.

Use DB-free tests for the closed-pool error-classification behavior where possible.

## 6. K2-M2 — Correct audit actor attribution

### Defect

Audit emission currently hardcodes `AuthorityID` to `local-operator`, while `created_by` accepts unvalidated arbitrary or empty values.

This can produce misleading audit evidence.

### Required correction

Inspect the existing identity, authority, and approval packages first.

- Remove the hardcoded `local-operator` actor.
- Thread explicit actor identity through the grant operations and audit emission using the existing trusted identity contract where available.
- Require `created_by` to be nonempty and validate its format/length at the authoritative API boundary.
- Ensure actor, tenant, grant, and transition attribution remain consistent.
- Never treat a caller-supplied payload string as authenticated identity merely because it is nonempty.
- Never invent an actor when no trusted identity is available.

If K2 has no authenticated production caller because K3 is not implemented, make this limitation explicit. A future production adapter must provide authenticated actor identity before it can call the grant API. Preserve the no-production-callers boundary; do not implement K3 to solve attribution.

The audit representation must not falsely claim that an unverified caller identity has been authenticated.

### Required tests

- Empty `created_by` is rejected.
- Invalid actor data is rejected.
- Correct actor is present in creation and transition audit records.
- No event defaults to `local-operator`.
- Tenant/actor/grant attribution remains consistent.
- No credentials, raw tokens, or secret material enter the audit event.

## 7. K2-M3 — Audit table UPDATE/DELETE privileges

### Defect

The review found the application role has UPDATE/DELETE privileges on `app.audit_events`, even though K2's own audit emission is append-only and atomic.

The reviewer noted this is a pre-existing privilege design, not introduced by K2, and that no current application writer uses UPDATE/DELETE.

### Required disposition

Investigate every current reader and writer, including other packages and migrations.

Prefer revoking UPDATE/DELETE from the application role if the impact analysis proves those privileges are unnecessary.

If revocation is safe:

- Implement it using the repository's migration and ACL ownership conventions.
- Preserve INSERT/SELECT requirements.
- Update privilege parity expectations and tests.
- Verify effective privileges, not merely migration statements.
- Ensure rollback does not silently restore insecure PUBLIC access.

If revocation would break a legitimate existing feature, do not make a speculative global privilege change. Instead:

- Explicitly narrow the K2 audit guarantee to what is actually enforced.
- Record the broader tamper-resistance gap, affected writer, and required follow-up.
- Do not claim that application-role audit rows are immutable when UPDATE/DELETE remains available.

This finding must have an explicit, evidence-backed disposition in the implementation report.

## 8. K2-L1 — Document NULL expiry semantics

The established intended behavior is:

`expires_at IS NULL` means the grant does not expire.

Document this in the relevant Go API comments and/or migration/schema documentation.

Ensure evaluation continues to use database time and denies at the defined expiry boundary.

Do not change the expiry contract inadvertently.

## 9. K2-L2 — Lifecycle API consistency

Review each of the reported API edges:

1. `Revoke` and `Settle` return sparse grant structs compared with `Request` and `Activate`.
2. Calling `Settle` on an already-revoked grant returns an error rather than idempotent success.
3. `Activate` currently permits activation of an already-expired grant, even though `Evaluate` denies it.

Choose and implement the smallest consistent API contract.

Preferred behavior:

- Return complete, authoritative grant state after successful lifecycle mutations, using the existing database row/RETURNING pattern.
- Make repeated settlement of an already-revoked matching grant idempotent without incrementing version or emitting duplicate success transitions.
- Reject activation when the grant is already expired according to database time. Do not activate a grant that can never authorize.

If existing callers or lifecycle semantics require another behavior, document the reason and preserve compatibility deliberately.

Add focused regression tests. Do not perform an unrelated public API redesign.

## 10. Preserve the ratified architecture and security properties

The implementation must continue to enforce:

- The exact four-state lifecycle:
  `pending → active → revoking → revoked`.
- Only active, unexpired grants authorize.
- One canonical `Evaluate` implementation.
- Database-time expiry.
- Optimistic concurrency and expected-version checks.
- Tenant-bound access and RLS.
- Activation-only ceremony requirements.
- Least-privilege grants and effective privilege parity.
- Atomic audit emission.
- Secret-free audit evidence.
- Owner-controlled workload bindings and definer-only access.
- No unintended PUBLIC privileges.
- No bypass around canonical evaluation or lifecycle transitions.

Do not create a second grant model, a parallel evaluation path, a new authorization service, or a generic policy framework.

Do not modify unrelated W0, W1, W2, Kernel, or Miniapp Studio roadmap work.

## 11. Verification requirements

Run the narrowest appropriate checks first, then the relevant broader suite:

- `gofmt`
- relevant package unit tests
- relevant DB-free tests
- `go vet` for affected packages
- repository build/test gates required by the existing Taskfiles
- grant lifecycle, expiry, concurrency, cross-tenant, refusal, audit, privilege-parity, canonical-evaluation, NUL-rejection, and illegal-transition suites.

Inspect tests to ensure they prove the invariant rather than merely exercising the code path.

### Neon evidence

The previous K2 evidence is in `plans/k1-neon.log` and `plans/k1-neon6.log`; preserve it as historical evidence.

The corrected SQL and ceremony behavior need fresh database evidence.

Use only a disposable, explicitly authorized Neon branch/database for mutating DB tests. Do not run migrations or tests against production or a shared environment. Do not create branches, alter Neon settings, rotate credentials, or perform other live infrastructure operations without separate Owner authorization.

If an authorized disposable database is not already available:

- Complete safe local/DB-free checks.
- Provide the exact Neon test commands and required environment prerequisites.
- Mark Neon verification as PENDING.
- Do not claim database verification passed.

For the H1 and H2 changes, the new tests must specifically prove the corrected multi-grant and ceremony binding invariants.

## 12. Required implementation report

Create:

`plans/k2-remediation-report.md`

Include:

### A. Baseline and scope
- Branch and HEAD.
- Initial working-tree status.
- Exact files changed.
- Any unrelated changes left untouched.

### B. Finding-by-finding disposition
For K2-H1, H2, M1, M2, M3, L1, and L2:
- Root cause.
- Exact correction.
- Files and migrations changed.
- Regression tests added.
- Verification result.
- Any remaining limitation.

### C. Security and architecture confirmation
Explicitly confirm:
- No parallel grant model or alternate Evaluate path.
- No tenant-isolation or privilege regression.
- Audit attribution and atomicity behavior.
- Ceremony replay/substitution protection.
- No K3 production callers or scaffolding.
- No unauthorized live infrastructure action.

### D. Test evidence
List exact commands, test names, outcomes, and whether they were DB-free or Neon-backed.

Do not use a generic statement such as "all tests pass" without the actual evidence.

### E. Remaining blockers
List anything not closed, its owner/action dependency, and why it remains open.

### F. Readiness recommendation
Choose:
- Ready for one bounded independent re-review.
- Not ready, with exact remaining corrections.

Do not declare Owner approval.

## 13. Final execution boundary

This is one bounded remediation cycle.

- Implement the listed corrections.
- Add regression tests.
- Preserve existing work.
- Do not commit or push.
- Do not deploy.
- Do not perform unauthorized Neon operations.
- Do not begin K3.
- Do not reopen the overall architecture or roadmap freeze.
- Do not start another broad design/review loop.

When finished, report the exact changed files, test evidence, unresolved conditions, and whether the corrected K2 patch is ready for the independent re-review specified in `plans/adv_review_k2.md`.