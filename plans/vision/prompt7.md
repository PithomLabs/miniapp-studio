The review identifies five load-bearing defects that invalidate the previous AP1 completion claim: tenant-blind authorization, unsafe keyless effect retries, conditional approval serialization, missing B/C schema compatibility, and absent release migration ownership.&#x20;

ap1-adversarial-v1.md



I would give the coding agent the following instruction. It explicitly rejects superficial patches and requires fixing the underlying invariants, including the 18 minor findings and understated residuals.

# Remediation Mandate: Fix AP1 Adversarial Review Findings at Their Root Causes

## 1. Authorization and objective

You are authorized to implement the corrective work identified in:

`plans/evidence/vision/ap1-adversarial-v1.md`

Your objective is to restore the correctness, security, and specification fidelity of Miniapp Application API v3 (AP1).

**Fix the underlying causes, not merely the observed symptoms or failing tests.**

The previous AP1 completion and acceptance declaration is invalidated by the adversarial findings. Do not preserve a misleading COMPLETE status merely because existing acceptance suites pass.

You have authorization to investigate, design, implement, test, document, and synchronize the canonical tracker autonomously. Do not ask for routine approval or another planning cycle.

The review is read-only and must remain unchanged. Its findings are the input to this remediation.

### Required outcome

- F-01 through F-05 are genuinely resolved, or precisely reported as unresolvable structural blockers.
- M-01 through M-18 are addressed according to their actual risk and architectural significance.
- R-ACC1–R-ACC10 and all slice residuals are reconciled with the newly established facts.
- All affected security, concurrency, compatibility, migration, and acceptance tests prove the corrected invariants.
- The canonical tracker reflects the actual state.
- AP1 readiness is restored only after independent verification of the affected guarantees.

## 2. Non-negotiable engineering principles

### Root-cause first

For each finding:

1. Trace the complete code path and identify the underlying violated invariant.
2. Determine why the current architecture permits the defect.
3. Identify all affected callers, data paths, concurrency paths, and lifecycle transitions.
4. Choose the smallest durable design that makes the invalid behavior impossible or fails closed.
5. Add regression tests that reproduce the original defect.
6. Add tests for adjacent failure modes and adversarial interleavings.
7. Verify the fix using the real database and authoritative components.
8. Update evidence, ADRs where necessary, residuals, and tracker.

Do not simply add a conditional to make the reported reproduction pass.

Do not weaken the v3 contract, remove a failing test, narrow a test's assertion, convert a mandatory check into a warning, or add an undocumented exception to restore green status.

### Architecture boundaries

Preserve:

- No new Kernel primitive or K1–K8 contract change.
- No T1 catalogue expansion.
- No second scheduler, fencing authority, effect ledger, idempotency authority, receipt authority, cursor store, or workflow engine.
- Existing K5–K8, River, `minirun`, `RunBatch`/`CursorStore`, and PostgreSQL-native durable execution remain authoritative.
- No Studio-owned coding-agent invocation.
- No domain-specific business logic in Studio Core.
- No facade-over-claim.
- SDK remains standard-library-only.
- Runtime-to-SDK dependency remains one-way.
- Identity implementation remains under `runtime/internal/ids/`.
- Nested module and offline-build guarantees remain intact.
- Preserve all tenant isolation, credential custody, secret redaction, and sandbox boundaries.

Do not modify the frozen v3 contract, `kernel/`, or `t1/`. A necessary contract or frozen-authority change is a structural escalation, not a routine workaround.

## 3. Priority 0 — Correct the canonical acceptance state

Before changing implementation:

- Capture current Git status, tracked and untracked diffs, branch, and baseline.
- Preserve all pre-existing changes.
- Read `AGENTS.md`, TODO instructions, and the current canonical tracker.
- Reconcile the five Critical/Major findings with R-ACC1–R-ACC10.
- Register F-01 through F-05 and KEYLESS-RESIDUAL as explicit remediation items.
- Expand R-ACC3 to disclose the tenant-free grant plane and migration ownership gap. Do not describe grants as tenant-filtered while the implementation lacks tenant identity.
- Correct the stale acceptance caveats and tracker desynchronization.
- Temporarily withdraw AP1 COMPLETE and v3 COMPLETE claims until the relevant corrections are independently verified.

Use `plans/vision/todo.md` as the single canonical tracker. Preserve existing history and unrelated work.

Do not create a second tracker.

## 4. F-01 — Critical: tenant-free authorization plane

**Finding:** `runtime/fx/grantstore.go`, `runtime/fx/migrations/000001_fx_authz.sql`, and the effect authorization path.

The authorization grant relation is not tenant-scoped. Grant and revoke operations can affect principals with the same subject name across tenants.

This is an authorization-model defect, not merely a missing query filter.

### Required investigation

Trace the authorization path end to end:

- Trusted tenant resolution.
- Principal identity construction.
- Grant creation.
- Grant lookup.
- Revoke.
- `Allows` and `AllowsTx`.
- B1 attempt authorization.
- Job, Batch, Flow, and operator authorization.
- System-principal and webhook authorization.
- Every `Grant()` call site and every database query against the grant relation.

Determine whether principal identity is intended to be globally unique or tenant-local. The implementation must not rely on an undocumented naming convention such as prefixing subjects with tenant IDs.

### Required correction

Make grant identity explicitly tenant-bound.

At minimum:

- Persist trusted tenant identity on every grant.
- Include tenant in uniqueness and lookup identity.
- Resolve tenant exclusively from trusted runtime context.
- Require tenant on grant, check, and revoke operations.
- Make revocation tenant-local.
- Apply equivalent tenant scoping to configured system principals.
- Default-deny missing or untrusted tenant context.
- Ensure the B1 authorization linearization operates on the correct tenant-scoped grant.
- Verify database isolation and restricted-role behavior are consistent with the new model.

Do not implement a global grant followed by an application-side filter. Tenant scoping must be part of the authoritative grant identity and lookup.

### Legacy data

Design the migration of existing unscoped grants carefully.

There is no evidence that an old grant can safely be assigned to every tenant. Do not fan out legacy grants across tenants.

Choose a fail-closed migration disposition, or an explicit mapping mechanism where actual authoritative ownership data exists. Do not silently preserve the vulnerable semantics.

### Required tests

Replace the vulnerable behavior in `TestACC2011TrustedTenant`.

Prove:

1. A grant to tenant A's principal does not authorize the same-named principal in tenant B.
2. Revoking a tenant A grant does not affect tenant B.
3. Tenant B cannot manufacture or select tenant A's grants.
4. Missing tenant context fails closed.
5. Webhook/system-principal grants are tenant- and operation-bound.
6. Same-tenant authorized access still succeeds.
7. Concurrent grant/revoke and effect authorization preserve the intended linearization.
8. All nine ingress paths retain tenant isolation.

Run the tests against real PostgreSQL roles and RLS where applicable.

A test that merely supplies different subject strings is insufficient. The test must exercise same-named principals across two tenants.

## 5. F-02 — Critical: unsafe keyless-provider adopt and retry

**Finding:** `runtime/fx/fx.go`, particularly `oneProviderTry`, `retentionHold`, and the adopt/re-entry path.

A process can die after a keyless provider has applied a mutation but before the engine records the result. Adoption can then repeat the mutation without evidence that the first attempt was not applied.

A stable internal EffectID does not make a provider without idempotency support safe to call twice.

### Required invariant

For `NoProviderIdempotency` providers:

**A repeated mutating Call is permitted only when the existing attempt is definitively proven NotApplied or independent reconciliation evidence establishes that another attempt is safe.**

UNKNOWN must not become a retry merely because ownership changed or a worker restarted.

### Required correction

Fix the underlying effect state machine and adoption behavior.

- Inspect the capability declaration before every relevant retry/adopt path.
- Preserve the original EffectID and request fingerprint.
- Reconcile an unresolved attempt before considering another mutation.
- For a keyless provider with no authoritative reconciliation mechanism, hold the operation rather than resend.
- Permit a retry only after definitive NotApplied evidence.
- Persist enough outcome information to prevent subsequent adoption from forgetting why a retry was prohibited.
- Keep provider idempotency-retention rules effective across adoption and recovery.
- Never treat an absent finite retention window as proof that repeated requests are safe.
- Preserve K5–K8 authority; do not create a second retry ledger.

Do not fix this by checking only the normal retry path while leaving `AdoptAndRun` or equivalent crashed-OPEN recovery able to resend.

### Required deterministic regression tests

Use a provider stub that deliberately does NOT deduplicate by EffectID.

1. Provider applies the external mutation.
2. Simulate response loss.
3. Kill the worker before durable outcome recording.
4. Adopt the crashed OPEN attempt in an independent process.
5. Prove no second provider mutation occurs.
6. Prove unresolved outcome enters Held/reconciliation state.
7. Prove definitive NotApplied evidence allows a safe retry.
8. Prove definitive Applied reconciliation returns the existing outcome.
9. Prove UNKNOWN remains held.
10. Prove an expired provider idempotency-retention window cannot permit blind resend.

The keyless test must assert the actual number of applied external mutations, not merely the number of internal EffectID records.

Register KEYLESS-RESIDUAL until this proof is green, then remove or close it with evidence.

## 6. F-03 — Major: engine-enforced approval subject serialization

**Finding:** `runtime/execb/deliver.go`, `runtime/execb/signals.go`, `sdk/signals.go`, and the §20.2 race tests.

The existing race proof succeeds only when the Miniapp binder voluntarily performs a locking read. The engine does not guarantee that lock, and the SDK invites a non-locking implementation.

This violates the v3 guarantee that approval delivery is serialized against changes to the approved subject.

### Required investigation

Trace the complete lifecycle:

- Capture `BindTo` subject identity, revision, and View.
- Delivery-time `BindTo` revalidation.
- Transaction isolation and locking behavior.
- Approval acceptance and signal consumption.
- Wait consumption.
- Reshow behavior.
- Subsequent business Tx that applies the approved decision.

Determine how a domain mutation can commit between subject revalidation and acceptance or between acceptance and application.

Do not assume PostgreSQL SERIALIZABLE automatically solves the problem. Prove its behavior against the exact interleaving and commit ordering. A serialization level change without a demonstrated stale-approval rejection is not an acceptable fix.

### Required correction

Implement an enforceable engine-level subject-concurrency contract.

The engine must ensure that:

1. The exact subject identity/revision/View is captured for presentation.
2. Delivery-time revalidation uses the same trusted tenant and authoritative transaction.
3. Subject changes cannot race acceptance unnoticed.
4. An implementation cannot obtain unconditional approval semantics merely by supplying a non-locking `BindTo`.
5. The business Tx applying the decision checks that the subject revision still matches the approved revision in that same transaction.
6. A stale or changed subject is rejected, does not silently authorize changed content, and follows an explicit reshow/reapproval path.

Investigate the smallest generic solution consistent with the frozen architecture. Possible mechanisms include an engine-enforced subject-lock protocol, a mandatory typed locking primitive integrated with domain mutation transactions, or another formally proven concurrency-control design.

Whichever design is selected must be mechanically enforced, not merely written in comments or left as a Miniapp convention.

If an approval declaration cannot meet the required locking/revalidation contract, fail closed at admission or delivery.

Do not introduce a parallel journal or a new authorization authority.

### Required tests

- Retain the existing locking-BindTo test.
- Add a non-locking-BindTo test.
- Race a real domain subject mutation against delivery.
- Exercise the relevant commit orderings and repeated runs.
- Prove a changed subject cannot be accepted as the previously displayed subject.
- Change the subject after acceptance but before application; prove the applying Tx rejects the stale revision.
- Prove the reshow path presents the newly captured View.
- Kill delivery at relevant boundaries and verify no signal loss or double consumption.
- Retain self-approval, duplicate, expiry, and wrong-tenant negatives.

The test must prove the engine guarantee. It must not pass solely because the fixture voluntarily locks the row.

Correct misleading `FOR SHARE` and lock-capability comments throughout.

## 7. F-04 — Major: B/C input and result schema compatibility

**Finding:** `admit/derived.go` and `runtime/operator/contract.go`.

The derived contract omits input/result schema identity. Same-Version breaking changes can therefore pass compatibility checking and silently reinterpret in-flight work.

### Required investigation

Inspect:

- Registration input types.
- JSON encoding/decoding paths.
- Persisted Job and Batch input.
- SG-1 recorded results and schema IDs.
- Capability request/response schemas.
- Source and cursor contracts.
- Version comparison.
- ContractDiff and worker resolution.

Determine which types and serialization behaviors influence the actual persisted wire format.

Do not treat Go type names alone as schema compatibility. Do not assume `encoding/json` will reject missing fields, renamed fields, or zero-value substitutions.

### Required correction

Implement canonical schema identity and compatibility enforcement for persisted B/C work.

At minimum:

- Capture the input schema identity at registration/bind time.
- Capture output/result schema identity for durable results.
- Include the relevant site result schemas, Effect request/response schemas, and capability contract identity in the derived contract.
- Include schema identity and serialization version in contract fingerprints.
- Persist the schema/fingerprint identity required to interpret existing work.
- Compare deployed and recorded contract identities before executing a pending Job or Batch item.
- Reject or hold incompatible work before invoking business logic.
- Do not allow a Version number to remain unchanged while an incompatible wire schema is silently accepted.
- Preserve genuinely compatible additive changes only where old payloads and recorded results retain their meaning.
- Fail closed for custom or opaque serialization behavior whose compatibility cannot be safely derived.

Use deterministic schema derivation from the actual wire contract. A reflection-only fingerprint is acceptable only if it correctly handles JSON tags, pointers, nested types, aliases, custom marshalers, omitted fields, and other behaviors that materially affect persistence. Otherwise require an explicit schema descriptor or reject unsupported cases.

Do not merely compare raw Go struct names or hash the current manifest text.

### Required regression tests

Build old and new registration/runtime versions and test:

- Same-Version renamed input field.
- Same-Version removed field.
- Same-Version type change.
- Added required field.
- Changed JSON tag.
- Changed nested type.
- Changed result schema.
- Changed Effect request/response schema.
- Compatible additive change.
- Version bump without safe migration.
- In-flight old payload with a newly deployed incompatible worker.

Prove an incompatible pending operation enters the defined hold/disposition path before its handler runs. Verify no zero-value substitution silently changes business meaning.

Update derived-contract depth and ContractDiff tests accordingly.

## 8. F-05 — Major: real versioned release migration ownership

**Finding:** runtime schema files, `MigrateTestDB`, Mom n Pop host startup, `runtime/execa/schema.go`, and AP1 acceptance claims.

Migration/bootstrap ownership belongs to release/runtime tooling under v3 §24.6. The current test-oriented migration helper is not a production release migration system.

### Required correction

Implement an actual versioned release/runtime migration mechanism for the Miniapp runtime-owned schema.

It must provide:

- Ordered, immutable migration versions.
- A durable applied-migration history.
- Checksums for applied migration contents.
- Transactional application where PostgreSQL permits it.
- Appropriate locking to prevent concurrent migrators.
- Explicit detection of checksum drift or edits to an already-applied migration.
- Fail-closed behavior for unknown or inconsistent schema states.
- A clear separation between test database setup and release/runtime migration.
- A deterministic migration verification/check command.
- A safe upgrade path from every currently supported schema version.

Do not move `MigrateTestDB` into a production entry point and rename it.

Do not automatically apply migrations from `miniapp.New`, normal handler registration, or ordinary application startup.

### Reference host correction

Remove test-migration ownership from the Mom n Pop production/reference host main path.

The host must consume a schema that has already been prepared by release/runtime tooling. It should fail clearly and safely when the schema is missing or incompatible.

Test helpers may use the migration definitions for disposable databases, but must not become the production migration owner.

### Schema drift correction

Investigate `Schema()` and the checksum claims.

Either wire a real deterministic schema/migration checksum verification mechanism into the release tooling and CI, or remove the unsupported checksum claims. A function that has no callers and a comment that says "drift detected" do not constitute a gate.

### Migration tests

- Fresh install.
- Upgrade from the previous schema.
- Upgrade through multiple sequential versions.
- Repeated migration execution.
- Concurrent migrator processes.
- Modified historical migration checksum.
- Missing or malformed migration history.
- Application startup against stale schema.
- Application startup against correct schema.
- F-01 legacy grant migration with fail-closed tenant disposition.
- Migration failure and transaction rollback.
- Schema checksum drift detection.

Never migrate Neon, production, or shared databases under this task.

### Correct false statements

Correct the unsupported claims in AP1 acceptance/evidence and comments:

1. Mom n Pop has release migrations as a precedent.
2. Schema drift is detected by a checksum test in AP1-A-03.
3. AP1-A-03 proved versioned release migrations.

Replace each with the actual implementation and evidence.

## 9. Minor findings M-01–M-18

After the five load-bearing fixes, address the following as one bounded engineering hygiene pass. Do not ignore these findings simply because they are labeled Minor.

### M-01 — authorization no-read gate scope

`runtime/fx/fx_test.go`.

The gate scans only `fx/`, while the ADR says it covers any decide path.

Either widen the automated architectural gate to cover every relevant package and call path, or narrow the ADR claim through an explicit amendment. Prefer the broader executable invariant.

### M-02 — benign marker insert races

`runtime/execb/steps.go`, `taskverbs.go`, `wait.go`.

A concurrent marker commit can make a retrying insert return a uniqueness error that is misreported as corruption.

After a uniqueness conflict, re-read the authoritative marker and verify its identity/schema/result. Return the recorded result when it matches; fail closed only for a genuine conflict or inconsistent state.

Unify error handling across Load, Tx, Effect, and Wait paths.

### M-03 — attempt sequence fallback

`runtime/fx/fx.go:nextAttemptSeq`.

A journal read error must not silently invent sequence 1.

Propagate the storage failure or enter the explicit safe state. Never fabricate an attempt identity when authoritative history is unavailable.

Add a regression test that injects a journal-read failure with an existing attempt.

### M-04 — hard-coded provider marker SQL

Remove the duplicated `LIKE '%provider_calls=0%'` literal. Use a shared constant, structured persisted marker, or a typed state representation.

Test that marker semantics remain aligned with the writer.

### M-05 — provider limiter semantics and dead state

`runtime/fx/limits.go`.

Address the bounded two-times fixed-window edge burst explicitly. Either preserve it as a declared/tested property or implement a correctly proven tighter algorithm.

Do not introduce another limiter authority.

Investigate `miniapp_fx_conc.active`: remove it through a migration if it is genuinely dead state, or make it an authoritative field with real readers and lifecycle semantics. Do not leave a misleading write-only column.

### M-06 — unused Job intake status

`miniapp_job_intake.status` has no writers, although comments claim worker transitions.

Determine the true authoritative lifecycle. Remove the dead column through a migration or implement genuine state ownership if justified by the existing architecture.

Correct all misleading comments. Do not invent a second claim mechanism.

### M-07 — Job snooze and lease coupling

Add a real automated invariant test for the required relationship between JobSnooze and the applicable lease duration, or remove the coupling if it is not required.

Test the effective policy values, not duplicated numeric literals.

### M-08 — approval-binding comments

Correct comments that misdescribe first-wins insert, reshow update, and rebinding semantics. Make documentation match actual concurrency and state behavior.

Add or retain a test that pins the intended reshow transition.

### M-09 — strict ingress body parsing

`runtime/ingress/ingress.go`.

Do not silently truncate oversized or multi-value JSON request bodies.

Read with an explicit maximum plus one byte and reject overflow. Require exactly one valid JSON value and reject trailing non-whitespace content. Preserve bounded memory and request-time protections.

Add oversized-body, multiple-JSON-value, malformed-body, and exact-boundary tests.

### M-10 — error leakage and redaction coverage

Do not return raw PostgreSQL/business `err.Error()` values to external HTTP clients.

Map internal errors to stable sanitized response codes/messages. Keep diagnostic detail in appropriately protected, redacted logs with correlation identifiers.

Expand canary tests from Explain-only to every relevant operator action, ingress response, CLI output, error path, and evidence path. Verify secret-shaped data does not escape.

Do not log raw SQL errors merely because the client response is sanitized.

### M-11 — canonical tracker desynchronization

Synchronize `plans/vision/todo.md` with implementation, ADRs, residuals, and acceptance evidence.

Preserve history. Do not mark a phase complete while a relevant finding remains open.

### M-12 — v3 contract baseline claim

There is no tracked Git history for `plans/api/` on the reviewed branches.

Do not claim zero historical v3-document diff when no Git baseline exists.

Use a recorded, independently verifiable content digest for the frozen contract and state the limitation honestly. Do not fabricate Git history or change the frozen contract.

### M-13 — stale runtime module comment

Correct the `runtime/go.mod` comment to describe actual module responsibilities and imports.

### M-14 — nested module CI coverage

Add the SDK, Runtime, and nested Mom n Pop host suites to CI and `ci-parity.sh` as required by `plans/api/prompt2`.

Ensure each nested module is explicitly tested. CI must not assume recursive `go test ./...` crosses module boundaries.

Use appropriate PostgreSQL service setup for DB suites. Preserve offline SDK checks and drift gates.

### M-15 — flow registry map concurrency

`execb.Host.flowVersions` and `definedFlows`.

Either implement synchronized access or enforce a genuinely immutable startup lifecycle before serving. A comment claiming startup-only use is insufficient unless the API and runtime enforce it.

Add race tests for concurrent registration and resolution, or negative tests proving post-start mutation is rejected safely.

### M-16 — dead retryable return value

Remove the unused `retryable` result from `runAttemptLoop` if it has no contract role, or implement the intended behavior if it is required.

Do not preserve a misleading signature.

### M-17 — independent sweep-source progress

`runtime/execb/sweep.go`.

One failing wake source must not silently starve the independent timer/stuck-work backstops.

Give each independent source its own error handling and progress accounting. Preserve idempotency and River as the scheduling authority.

Add a deterministic test where one source fails and the other sources still run.

### M-18 — bidirectional SDK/vendor drift

Extend the drift gate to detect both:

- SDK source missing from vendor.
- Vendor files not represented by SDK source.

Explicitly account for intentional generated or permitted files. Do not allow arbitrary extras to pass.

## 10. Reconcile residuals and open questions

Review every R-ACC item and all slice residuals after the fixes.

Specifically:

- F-01 must no longer be hidden inside generic RLS deferral.
- F-02 KEYLESS-RESIDUAL must be registered and closed only after the keyless crash test proves safe behavior.
- F-03 must distinguish engine-enforced serialization from application-author locking.
- F-04 must identify schema compatibility as a real runtime guarantee.
- F-05 must distinguish test migrations from release migrations.
- R-ACC3 must disclose the actual remaining RLS/database-role and provisioning limitations.
- R-ACC1 must state whether indefinite held-work accumulation has an operational bound.
- Do not claim product-owned attacks were run by AP1. Retain owning tracks and production gates.

Investigate the review's open questions OQ-1 through OQ-6.

In particular:

- OQ-3: establish the real least-privilege production Miniapp DB role model; identify what remains unproven without Neon/live provisioning.
- OQ-4: inspect schedule-trigger tenant and occurrence binding rather than relying on sampled tests.
- OQ-5: examine provider reads that hold database transactions and use `context.Background()`; establish proper cancellation, deadline, and transaction-lifetime semantics.
- OQ-6: complete targeted review of the previously unsampled load-bearing §20.1, §20.6, operator, and T-210 obligations.

Convert an open question into a defect only when you demonstrate a concrete failure or missing normative guarantee. Otherwise preserve it explicitly as NOT VERIFIED or owner-terminal.

## 11. Execution order

Proceed autonomously in the following dependency-aware order:

1. Baseline, tracker correction, and residual registration.
2. F-01 tenant-bound authorization and its migration.
3. F-02 keyless effect state-machine correction.
4. F-03 approval subject serialization and apply-time revalidation.
5. F-04 B/C schema identity and compatibility enforcement.
6. F-05 release migration ownership and reference-host correction.
7. M-01 through M-18 hygiene fixes, ordered by dependency.
8. Residual and open-question reconciliation.
9. Targeted adversarial verification of all corrected areas.
10. AP1 acceptance reassessment.

You may execute independent workstreams in parallel where doing so does not create conflicting changes or weaken evidence.

Do not ask for approval between these phases.

If one technical design is impossible within frozen architecture boundaries, document the precise conflict and continue all independent fixes. Do not let one blocker stop unrelated remediation.

## 12. Testing and evidence requirements

Every fix requires a regression test that would fail against the pre-fix implementation.

Prefer real PostgreSQL and actual runtime authorities. Use disposable local Docker PostgreSQL only.

For concurrency tests:

- Use state-observed barriers, not timing-only sleeps.
- Prove that transactions reached the exact state claimed before releasing or killing them.
- Test both commit orderings and relevant failure interleavings.
- Use independent process/runtime restart for recovery tests.
- Run `-race` where applicable.

Rerun affected suites and relevant broader suites:

- `task runtime:test`
- `task runtime:test:db`
- `task sdk:test`
- `task mompop:host:test`
- Admission and server tests.
- Kernel/T1 hermetic suites where appropriate.
- `task policy:check`
- `./scripts/release/ci-parity.sh`
- Bidirectional drift checks.
- Empty-module-cache, no-network SDK and nested-host builds.
- CI workflow validation.

Do not access Neon, production, or shared databases. Do not run production migrations.

Create new evidence under:

`plans/evidence/vision/ap1-remediation-*.log`

Do not overwrite the original adversarial report or previous evidence. Preserve the original failure and proof history.

For each finding record:

- Original failure mechanism.
- Root cause.
- Corrective design.
- Regression test.
- Exact command and result.
- Remaining limitation, if any.
- Updated residual disposition.

## 13. Acceptance criteria

Do not declare AP1 COMPLETE until:

- F-01 tenant isolation is proven at the authorization grant layer.
- F-02 keyless-provider crash recovery cannot cause blind repeated mutation.
- F-03 the engine enforces approval-subject serialization and stale application rejection.
- F-04 incompatible B/C wire-schema changes are detected and held before handler execution.
- F-05 versioned release migration ownership is implemented, tested, and separated from application startup and test helpers.
- M-01 through M-18 are addressed or have precise, justified dispositions.
- All affected §20 rows are independently reverified.
- R-ACC1–R-ACC10 and slice residuals accurately reflect remaining limitations.
- The canonical tracker is synchronized.
- Nested module CI coverage is present.
- All relevant local test suites pass.
- No security, concurrency, or compatibility guarantee is claimed without a corresponding proof.

A test that times out before its assertion is UNPROVEN. A test that passes only with an application author voluntarily following an unenforced convention does not prove an engine guarantee.

Use statuses accurately: `PASS`, `FAIL`, `UNPROVEN`, `UNRUN`, `STALE`, and `BLOCKED`.

## 14. Repository and release boundaries

- Follow `AGENTS.md`, `AGENTS_TODO.md`, and `AGENTS_ZERO_CLI.md`.
- Preserve all existing dirty and untracked files.
- Do not use destructive Git commands.
- Modify only files needed for the corrective implementation, tests, evidence, ADR addenda, and canonical tracker.
- Do not change the frozen v3 contract, `kernel/`, or `t1/`.
- Do not introduce new authorities.
- Do not alter production credentials, Neon configuration, Fly infrastructure, or owner grants.
- No commits, pushes, merges, tags, releases, deployments, or production migrations.
- Do not rewrite the original adversarial report.
- Do not start another planning cycle.

## 15. Final report

At completion, report:

1. Each F-01 through F-05 verdict and the exact evidence proving it.
2. Disposition of M-01 through M-18.
3. Residual register changes, including R-ACC3 and KEYLESS-RESIDUAL.
4. Remaining OQ-1 through OQ-6 limitations.
5. Updated §20 audit for affected rows.
6. Test commands executed, actual results, and any NOT VERIFIED conditions.
7. Canonical tracker state.
8. Whether AP1 acceptance can honestly be restored.
9. Whether the complete normative API v3 contract can honestly be claimed.
10. Any remaining structural blockers, with precise evidence and the smallest decision needed.

**The objective is not to make the adversarial report green. The objective is to make the implementation genuinely correct, secure, recoverable, and compatible with its stated contract.**

Do not stop after making the reported reproductions pass. Fix the design defects that allowed them to exist.

### **One important architectural warning**

The agent should be especially careful with **F-03**. Simply changing the approval transaction to PostgreSQL `SERIALIZABLE` is not automatically sufficient. The fix must prove that a non-locking `BindTo` cannot accept or later apply stale content. The engine needs an enforceable concurrency contract, including the apply-time revision check—not just a stronger isolation setting.

Also, F-01 and F-05 should be treated as related: correcting tenant-scoped grants requires a safe schema migration, and that migration must be owned by the new release/runtime migration mechanism rather than hidden in application startup.

This prompt authorizes corrective engineering, but deliberately preserves your existing boundary: no commits, pushes, production migrations, or deployments.