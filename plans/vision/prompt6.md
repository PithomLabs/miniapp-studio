I’ve consolidated your attached `prompt5.md` with additional checks for the full v3 contract, module boundaries, delegated ADR decisions, evidence integrity, and whether the accepted residuals prevent an honest claim of API v3 completeness.

The key distinction is that the reviewer must independently assess **implementation completeness**, not simply confirm that AP1's acceptance criteria were met.

# Adversarial Code Review — Miniapp Application API v3 (AP1)

## Mission

Act as a hostile-but-fair principal reviewer: senior Go engineer, distributed-systems architect, database correctness specialist, and security auditor.

Your job is to independently determine whether the AP1 implementation actually fulfills the **Miniapp Application API — Consolidated Interface v3** contract.

Find correctness defects, security vulnerabilities, concurrency races, architectural boundary violations, incomplete requirements, weak tests, and overstated evidence.

Do not praise the implementation, redesign the architecture, or refactor for style. Your goal is to establish what is genuinely complete, what is incomplete, what is broken, and what cannot be verified.

**AP1 has been declared complete and accepted by the owner. Treat that as a claim to independently verify, not as evidence that the implementation is correct.**

This is an adversarial review, not an implementation task.

## 1. Review scope

Review the complete AP1 implementation, including uncommitted changes, all relevant source files, tests, architecture decisions, acceptance evidence, and canonical tracker.

Primary implementation scope:

- `sdk/`
- `runtime/`
- `flowtranslate/`
- `admit/`
- `templates/`
- `miniapps/mom-n-pop/`
- `runtime/cmd/studio-op/`
- `Taskfile.op.yml`
- All relevant nested Go modules and vendor directories.
- Supporting runtime, database, security, provider, and conformance packages.

Authoritative documents:

- Contract: `plans/api/interface_consolidated_v3.md` — read-only.
- Implementation plan: `plans/api/v3_implementation_plan.md`.
- Canonical tracker: `plans/vision/todo.md`.
- Decisions: `docs/adr/0018` (SG-1), `0019` (OD-1), `0020` (OD-2), `0021` (B1), and any subsequent AP1 decision ADRs.
- Evidence: all `plans/evidence/vision/ap1-*.log`, including `ap1-acc-v1.log`.
- Residual register: R-ACC1–R-ACC10 and all slice-level residuals.
- Policy gates: `policy/` and their Taskfile/CI entry points.
- Frozen authorities: `kernel/`, `t1/`, K1–K8 contracts, `minirun`, River, `t1/durable`, `minirun.RunBatch`, and `CursorStore`.

Do not limit the review to the files named above. Follow actual imports, call paths, database operations, and authority boundaries into every relevant package.

## 2. Reported acceptance state — verify independently

The owner reports:

- AP1-0 and AP1-A completed and proven.
- AP1-B1 authorization resolved through ADR-0021.
- B/C runtimes implemented with kill-between-every-pair conformance batteries.
- SG-1 ratified through ADR-0018.
- OD-1/OD-2 ratified through ADR-0019/0020, with split-transaction recovery explicitly labeled as such.
- D-01: Flow host and translator.
- D-02: transaction windows.
- D-03: signals and approvals, including §10.8 matrix, §20.2 approval revalidation race, and crash-Deliver kill tests.
- D-04: version registry, AdoptVersion, expiry wakes, sweeps, queue topology, callbacks, and §20.7(D) compatibility.
- OP: seven operator actions, CLI, and Taskfile tasks.
- ACC: §20 acceptance map, A-legs, T-210, and readiness declaration.
- Every applicable §20.1–§20.13 row is reported PASS, except:
  - §20.5 branch vacation under ADR-0019.
  - Rule-21 RLS deferral under R-ACC3, owner-gated.
- Runtime-applicable A01–A17 legs PASS. Product-owned attacks are NOT RUN with responsible tracks identified.
- Ten residuals registered as R-ACC1–R-ACC10.
- The following previously discovered gaps were reportedly closed:
  - Effect retention-window enforcement.
  - Authoritative provider limiter.
  - SiteFor.
  - B/C kill-between-every-pair tests.
  - ListHeld UNKNOWN source.
  - Live-state resume uniqueness.
  - Return-marker output truth.
- Kernel, T1, and frozen v3 contract diffs are reportedly zero.
- No second scheduler, fence, ledger, idempotency authority, receipt authority, cursor store, or workflow authority was introduced.
- Everything remains uncommitted, with the canonical tracker synchronized.

Verify these claims against source code, database schemas, tests, commands, and evidence. A report or tracker status is not proof.

## 3. Rules of engagement

1. **Read-only review.** Do not modify, fix, reformat, or refactor implementation files. Do not alter existing ADRs, the v3 contract, implementation plan, tracker, policy gates, or existing evidence.
2. The only permitted file creation is the final adversarial report specified below.
3. Disposable local Docker PostgreSQL for tests is allowed. Never run mutating commands against Neon, production, shared databases, or owner-managed infrastructure.
4. Preserve the initial Git state. Capture `git status` and relevant diffs before running tests. Never reset, clean, stash, checkout, or discard existing work.
5. Avoid commands that regenerate vendor files, modify Go module manifests, or alter generated source. Do not run `go mod tidy`, `go mod vendor`, or formatters.
6. Evidence before assertion. Every finding needs a concrete location, defect mechanism, and reproducible trigger or proof gap.
7. Run tests rather than merely reading reports. Clearly distinguish tests you executed from results reported by the implementation agent.
8. Use tri-state verdicts for every review dimension:
   - **PASS:** independently verified.
   - **FAIL:** demonstrated defect or materially false claim.
   - **NOT VERIFIED:** insufficient evidence or a concrete environmental limitation.
9. Do not invent failures. A concern without a reproducible defect belongs in Open Questions, not Findings.
10. Do not propose frozen Kernel/T1/v3-contract edits as ordinary fixes. Structural changes may be discussed only as explicitly labeled options after proving no compliant solution exists.
11. Do not approve, commit, push, merge, deploy, migrate, or implement fixes.
12. Stop after producing the report. The owner will decide dispositions.

## 4. First task: establish the actual review baseline

Before reviewing behavior:

- Capture branch, commit, Git status, tracked diff, untracked files, and relevant file changes.
- Distinguish AP1 implementation changes from pre-existing user-owned dirty state.
- Identify all AP1 source, test, schema, evidence, and configuration files.
- Check for files or generated artifacts missing from the review inventory.
- Verify that the canonical tracker is `plans/vision/todo.md`.
- Verify the eight AP1-0/AP1-A evidence logs and all B1/B/C/D/OP/ACC evidence files exist.
- Reconcile the implementation plan, tracker, ADRs, residual register, and actual tree.
- Identify evidence files whose claims no longer correspond to current source/test versions.

Do not assume that a test result is current merely because its log exists.

## 5. Review dimensions — attack in this order

### Dimension 1 — Authority boundaries

This is the highest-severity review dimension.

Prove or refute that there is exactly one authoritative implementation for each responsibility:

- Scheduler: River or the explicitly approved existing scheduling mechanism.
- Ownership/fencing/lease authority: K6.
- Effect lifecycle and journal: existing K5–K8/minirun path.
- Idempotency authority.
- Receipt authority.
- Batch cursor authority: `minirun.RunBatch`/`CursorStore`.
- Durable workflow authority: existing T1 PostgreSQL-native durable engine.
- Provider limiter authority.
- Signal/delivery authority.
- Operator recovery authority.

Attack the seams:

- `resolvePinned` and its compatibility pads.
- `AdoptVersion`: compare intake pin, registry pin, T1 row version, and actual handler resolution.
- Sweeps: distinguish a delivery/backstop mechanism from a second scheduler.
- Provider limiter tables and enforcement: determine whether they are merely policy state or a competing rate/concurrency authority.
- Every `miniapp_*` table: classify identity, pin, marker, audit, log, and lifecycle data against SG-1 and OD-1/OD-2. Determine which table owns what and whether the ADR classifications are honest.
- `flowtranslate`: prove whether declared-step translation maps to the existing durable authority without adding a parallel workflow engine.
- `Start`/`Deliver`: verify the transaction and continuation authorities remain singular.
- Confirm that no new authority is hidden behind an adapter or package boundary.

Verify the following diffs are zero:

- `kernel/`
- `t1/`
- Frozen v3 contract file(s)

Also inspect dependency/import fences and policy checks to ensure no new Kernel primitive, T1 catalogue expansion, or circular dependency has been introduced.

### Dimension 2 — Concurrency, transaction, and crash correctness

Do not trust the ADR proofs. Re-derive the linearization point from implementation code and real database behavior.

#### B1 authorization — ADR-0021

- Verify the authorization/attempt-claim linearization.
- Attack permission revocation racing with claim creation.
- Test stale authorization, retry after revocation, ownership transfer, ambiguous attempt outcome, and restoration of permission.
- Confirm the design does not use advisory locks or a Miniapp-side table as an unauthorized substitute for the approved authority.
- Verify that the actual provider call cannot occur after a revocation that should have prevented it.
- Confirm the tests prove the intended ordering, not merely sequential behavior.

#### SG-1 — ADR-0018

- Re-derive the StepID and marker protocol.
- Verify K6 fencing and claim/adopt transitions.
- Verify business Tx plus marker commit behavior.
- Attack marker absence/presence under crashes and ambiguous commits.
- Verify a completed Tx is not re-executed.
- Verify marker ownership, schema identity, result serialization, and retention.
- Confirm no separate journal or parallel claim authority exists.

#### OD-1/OD-2 — ADR-0019/0020

- Verify the declared-step translation is the actual execution model.
- Verify the v3 §8 amendment and §20.5 branch vacation are explicit, authorized, and completely accounted for.
- Inspect every split-commit window:
  1. Before business transaction.
  2. During business transaction.
  3. After business commit, before durable checkpoint.
  4. During checkpoint.
  5. After checkpoint, before acknowledgement.
  6. During wait retirement and signal/timer transitions.
- Prove recovery resumes from the marker/pointer state without duplicate business mutation, lost progress, or false completion.
- Distinguish crash recovery intent from literal single-transaction atomicity.
- Search the entire repository for claims of "atomic", "same transaction", "single transaction", and equivalent wording that may overstate split-commit guarantees.

#### D-03 signal and approval correctness

- Re-derive the §20.2 approval revalidation linearization.
- Attack the exact approval subject revision, digest, renderer/view pin, and row-lock behavior.
- Race real domain mutations against approval delivery.
- Test self-approval, stale subject, duplicate delivery, forged principal, and pre-park delivery.
- Attack delivery identity convergence and the ordering of signal locks, identity locks, and durable row locks.
- Verify crash-Deliver kills cannot lose or duplicate accepted deliveries.

#### Additional concurrency seams

- Intake upsert-converge: confirm the actual primary-key/unique constraint is the linearization point, not an assumed lock.
- River unique backstop and duplicate delivery.
- Cursor compare-and-swap, source paging, and item progress.
- Live-state resume uniqueness.
- Queue topology and sweep overlap.
- Timer/expiry wake deduplication.
- Fencing changes and stale-owner writes.
- Lease expiry during mutation.
- Redelivery during UNKNOWN/Held states.

For every load-bearing linearization, identify its pinning test. Flag any race with no deterministic test.

#### Kill-test quality

Verify that process-kill tests prove the process reached the claimed state before the kill.

Inspect barriers, `PARKED` signals, persisted row states, journal offsets, and independently observed database state. Flag timing-dependent sleeps or logs that do not establish the actual crash position.

### Dimension 3 — Security and tenant isolation

#### Tenant isolation

Walk every §20.9 ingress as an attacker holding a valid tenant-B credential. Determine whether it is possible to read, mutate, enumerate, resume, redrive, cancel, resolve, or deliver to tenant-A work.

Pay particular attention to:

- Literal `op/key` locators.
- LogicalExecutionRef resolution.
- River job arguments and worker context.
- `TenantFromContext` coverage and handlers that ignore or bypass it.
- Webhook static tenant bindings.
- Trigger argument verification and tenant selection.
- Resume, AdoptVersion, and stale pinned references.
- Operator CLI and MCP access paths.
- Cross-tenant provider and signal references.

Verify that tenant identity always comes from a trusted authority, never from caller-controlled payload fields.

#### Approval and signal attacks

Attack:

- Forged principal/system-principal.
- Unauthorized delivery.
- Self-approval.
- Tampered or stale subjects.
- Revision rollback or reuse.
- Replayed decisions.
- Duplicate and conflicting delivery identities.
- Blind retry after changed approval content.
- Pre-park approval delivery.
- Expired signals and late deliveries.
- Cross-tenant LogicalExecutionRef.
- Policy version unavailable or changed while a Flow is live.

#### Redaction and custody — A16

Use canary-seeded data where safe on disposable local infrastructure.

Exercise Explain, ListHeld, Resolve, Redrive, Cancel, CLI, MCP/operator outputs, error paths, logs, and evidence generation.

Search for:

- HMAC secrets.
- DSNs and connection URLs.
- Provider credentials and authorization headers.
- Tenant secrets.
- Sensitive payload fields.
- Unredacted request/response data.

Verify that secrets never appear in stdout/stderr, logs, error strings, audit output, operator responses, or evidence files.

#### Operator security

Attack all seven operations:

- Explain
- ListHeld
- Resolve
- Redrive
- Cancel
- ContractCheck
- ContractDiff

Test unauthenticated and unauthorized attempts, missing actor/reason, cross-tenant references, terminal work, UNKNOWN work, redrive with changed identity, resolution without evidence, and cancellation semantics.

Confirmed effects and committed business writes must survive cancellation. Verify this against actual data, not an abstract status response.

### Dimension 4 — API v3 specification fidelity

Review the entire v3 specification, Sections 0–27. Do not assume that §20 coverage alone establishes API completeness.

Build a requirement-to-implementation audit covering:

- Four classes and five registration forms.
- Registration and fail-closed admission.
- Typed OperationRef and sealed contexts.
- Canonical encoding, LogicalKey, EffectID, StepID, and fingerprints.
- Site/SiteFor and deterministic execution.
- Load, Tx, Effect, Wait, Sleep.
- Start and Deliver.
- Job and Batch identity, re-entry, retry, source, and cursor.
- Flow translation, signals, approvals, timers, replay/version semantics.
- Capability declarations and runtime Uses enforcement.
- Provider retention, idempotency, reconciliation, and UNKNOWN handling.
- Tenant resolution and all ingress forms.
- Permission re-evaluation and revocation.
- Transaction bounds and Class A database-only restriction.
- Derived contracts and compatibility.
- Operator model.
- Error/outcome taxonomy.
- Security and admission enforcement.
- Migration ownership.
- Responsibilities and non-goals in §§21–23.
- Frozen gates and architectural rules in §§24–26.

For every mandatory requirement, classify it as:

`PASS`, `FAIL`, `NOT VERIFIED`, or `NOT APPLICABLE` with a precise reason.

#### Accepted exceptions must be audited, not assumed valid

**§20.5 branch vacation / ADR-0019**

- Inspect the complete ADR and its authorization.
- Identify every §20.5 row that was vacated, transformed, or retained.
- Check that translation tests cover the semantics that remain normative.
- Verify that no vacated guarantee is still claimed elsewhere.
- Determine whether the contract disposition is explicit and valid, or whether the implementation merely avoids a difficult test.

**Rule-21 RLS deferral / R-ACC3**

- Inspect the residual register and its owning track.
- Determine exactly which RLS/tenant-isolation guarantees remain unproven.
- Check whether all security claims and production-readiness statements disclose the deferral.
- Determine whether the residual is genuinely outside AP1's accepted scope or constitutes an unfulfilled mandatory v3 requirement.
- Do not automatically classify it as harmless because the owner accepted the residual.

**Product-owned attacks NOT RUN**

- Verify owning tracks are named, responsible, and traceable.
- Ensure these are not included in AP1 PASS counts.
- Identify any product-owned untested surface that can still invalidate an AP1 security or correctness claim.

### Dimension 5 — Test rigor and evidence honesty

For each B/C/D-01–D-04/OP/ACC/fx/acceptance/operator battery:

- Are barriers based on observed state?
- Does each kill test prove the intended point?
- Are negative tests failing for the asserted reason rather than incidental setup failure?
- Are assertions non-vacuous?
- Are concurrency tests actually concurrent?
- Are tests exercising real authorities rather than mocks or stubs?
- Are cross-process and fresh-connection properties demonstrated?
- Are test results sensitive to the environment in ways that mask defects?
- Does a successful test command actually run the expected package/suite?
- Are any relevant tests silently skipped?

Audit the §20.1–§20.13 map row by row. For each claimed PASS, confirm that the cited test proves precisely that normative requirement.

Call out citation drift explicitly, for example:

"§20.2 row X cites test Y, but Y verifies only Z and does not exercise the approval mutation race."

Spot-check at least five claims across independent evidence logs by executing the named tests yourself.

Check the full residual register R-ACC1–R-ACC10 and slice residuals. Identify any residual whose severity, owner, scope, or acceptance disposition understates its actual risk.

Reconcile:

- Implementation evidence.
- ADR decisions.
- Canonical tracker.
- Readiness declaration.
- Current code and test state.

No test timeout, environmental skip, missing assertion, or unexecuted command may be counted as PASS.

### Dimension 6 — Go module, packaging, and offline-build architecture

Explicitly review the accepted module deviations:

1. `sdk/` is a separate standard-library-only module.
2. Runtime implementation lives in a separate `runtime/` module.
3. Identity helpers moved to `runtime/internal/ids/`.
4. Mom n Pop host is a nested Go module.

Verify:

- SDK does not import Runtime or infrastructure dependencies.
- Runtime imports SDK in the correct direction.
- The SDK module remains standard-library-only.
- `runtime/internal/ids/` is inaccessible to external modules and has no external consumers.
- No public helper unintentionally exposes internal engine identity machinery as supported developer API.
- Vendor directories are synchronized and match module manifests.
- `replace` directives are correct and no local development path leaks into release artifacts.
- The runtime and nested host modules build independently.
- Empty module-cache and no-network builds succeed for every module that claims offline compatibility.
- Taskfile and CI explicitly execute all nested module tests.
- Dependency and boundary policy gates catch regressions.
- No module-boundary workaround creates duplicated types, duplicate authorities, or incompatible API versions.

Run the relevant offline and drift checks without regenerating module or vendor files.

### Dimension 7 — Architecture and acceptance claims

Check whether the implementation genuinely preserves:

- Maximal Engine, Minimal Interface.
- Domain-agnostic Studio Core.
- Three-plane separation.
- User-owned coding-agent autonomy.
- MCP-first integration.
- No Studio-side agent invocation.
- No second authority.
- No sandbox claims from Go types or static checks.
- Correct secret custody and redaction.
- Release/runtime ownership of schema migrations.
- Existing Kernel/T1 frozen boundaries.

Specifically investigate:

- Whether the runtime module split introduces accidental duplication.
- Whether Miniapp-owned marker tables are correctly classified under SG-1.
- Whether provider limiter persistence is an authority or merely policy state.
- Whether sweep and timer logic introduce a second scheduler.
- Whether translated Flow code still meets the developer-facing v3 intent.
- Whether operator actions reuse the same authorities and audit trail.
- Whether the implementation has hidden dependencies on Studio being present at Miniapp runtime.

## 6. Required independent execution

Capture the exact commands run and their results.

At minimum, inspect and, where safe, run:

- `task runtime:test`
- `task runtime:test:db`
- `task sdk:test`
- `task mompop:host:test`
- All relevant admission tests.
- Server tests and integration tests.
- `task policy:check`
- Drift checks.
- Runtime/SDK offline sandbox build checks.
- Kernel and T1 hermetic test suites that are safe and relevant.
- B/C/D/OP/ACC conformance tests.
- Relevant operator CLI and Taskfile targets.

Use disposable local Docker PostgreSQL only. Do not access Neon or any production/shared DB.

When the environment prevents a test, record `NOT VERIFIED` and the exact reason.

Budget awareness: prioritize dimensions 1–3 over exhaustive citation checking. However, do not omit a dimension. Sample dimension 4–6 intelligently and disclose the sampling method.

## 7. Overall completeness verdict

In addition to the per-dimension verdicts, provide one overall verdict:

- **COMPLETE:** the implementation satisfies the normative v3 contract, apart from explicitly authorized and properly scoped contract dispositions; no material correctness/security gaps remain.
- **COMPLETE WITH ACCEPTED RESIDUALS:** implementation is sound within its accepted scope, but specific owner-accepted residuals remain outside the verified guarantees. State exactly what cannot be claimed.
- **PARTIAL:** material mandatory requirements remain unimplemented or unproven, but the implementation has no demonstrated critical defect.
- **NOT COMPLETE — DEFECTS FOUND:** one or more demonstrated Critical/Major defects invalidate completeness or acceptance claims.
- **NOT VERIFIED:** insufficient independent execution or evidence to make a defensible overall determination.

Do not conflate "AP1 accepted" with "all of API v3 is implemented." Report both separately:

1. Whether the AP1 acceptance criteria were met.
2. Whether the entire v3 normative contract is implemented and proven.
3. Which contract requirements were explicitly amended, deferred, or accepted with residual risk.
4. What guarantees cannot be claimed for production.

A formally accepted contract amendment may change the conformance target only when the authorization and scope are explicit. A tracker status or evidence log alone cannot amend the contract.

## 8. Finding requirements

Every finding must include:

- Unique finding ID.
- Severity: Critical / Major / Minor.
- Review dimension.
- Exact source location: file and line.
- Exact code or claim being challenged.
- Normative v3 requirement, ADR, or acceptance item affected.
- Concrete defect mechanism.
- Reproduction command, failing input, concurrency interleaving, or proof gap.
- Observed result.
- Production impact and exploitability.
- Whether the defect invalidates a claimed PASS or completeness verdict.
- Smallest compliant remediation direction (do not implement it).

Do not report vague risks as findings. Put unsupported concerns in Open Questions.

Severity:

- **Critical:** reachable production data loss, corruption, duplicate external mutation, tenant breach, authorization bypass, or silent incorrect business result.
- **Major:** broken normative invariant, invalid architectural authority, materially overstated PASS, or missing load-bearing proof.
- **Minor:** non-load-bearing correctness concern, unclear diagnostics, documentation inconsistency, or weak but noncritical test.

## 9. Deliverable

Write the report to:

`plans/evidence/vision/ap1-adversarial-v1.md`

Do not modify existing evidence files.

Structure:

1. **Executive verdict** — overall verdict and separate AP1-acceptance/v3-completeness conclusions.
2. **Verdict table** — one row for each review dimension 1–7, with PASS/FAIL/NOT VERIFIED.
3. **Findings** — numbered and evidence-backed, ordered Critical → Major → Minor.
4. **Requirement completeness matrix** — v3 Sections 0–27, mandatory requirement groups, implementation locations, proof status, and disposition.
5. **§20 acceptance audit** — every row, cited test, actual assertion, and independent verification status.
6. **Decision/ADR audit** — SG-1, OD-1, OD-2, B1, and any additional AP1 decisions; validity, proof, alternatives, consequences, residuals.
7. **Residual challenge register** — R-ACC1–R-ACC10 plus slice residuals; challenge underestimated or misclassified risks.
8. **Architecture/module-boundary audit** — authority inventory and Go module/offline-build findings.
9. **Open questions** — non-demonstrated concerns, clearly separated from findings.
10. **Commands run** — exact commands, environment, outcomes, skips, and limitations.
11. **Recommended dispositions** — smallest corrections or further proof needed, without implementing them.

Cite file paths and line numbers. Include exact test names and evidence log references.

## 10. Final constraints

- Read-only: create only `plans/evidence/vision/ap1-adversarial-v1.md`.
- Preserve all uncommitted changes, including pre-existing user work.
- No source fixes, formatting, generated-code changes, dependency updates, or vendor regeneration.
- No modifications to the frozen contract, ADRs, tracker, policy gates, or existing evidence.
- No commits, pushes, merges, deployments, migrations, or production actions.
- Do not approve the implementation on the owner's behalf.
- Do not start implementing fixes after the report.
- Do not request another planning cycle or routine confirmation.

An adversarial review that finds no defects in a strong area is a successful review. Equally, a successful test suite does not excuse an incorrect authority model, an uncovered race, a weak acceptance test, or an unfulfilled normative contract.

**Your final responsibility is to tell the owner, with independently verifiable evidence, whether AP1 is actually complete, whether API v3 is actually complete, what defects or gaps remain, and precisely which guarantees can safely be claimed.**

I added two particularly important safeguards:

- **Accepted residuals are not automatically harmless.** The reviewer must determine whether R-ACC3 and the §20.5 branch vacation legitimately alter the acceptance scope or leave mandatory v3 requirements outstanding.
- **The reviewer must inspect the changed module architecture.** This includes the separate Runtime module, private `runtime/internal/ids`, nested Mom n Pop host, vendor synchronization, and offline build guarantees.

The result should be an independent assessment, not another implementation plan or a request for more approvals.