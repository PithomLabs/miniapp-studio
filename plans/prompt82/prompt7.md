# Independent Adversarial Review — Miniapp Studio v0.2.0 G1 Exit

## 1. Your assignment

Act as an independent senior Go systems architect and security reviewer. Conduct a focused, evidence-driven adversarial review of the completed **G1 — Core Public Contracts** implementation for Miniapp Studio v0.2.0.

You are reviewing work produced by another coding agent. You must independently inspect the repository, implementation, tests, commit history, evidence records, and current tracker.

Your job is to determine whether G1 actually satisfies its architectural and implementation requirements and whether it provides a sound foundation for starting G2.

This is a **bounded G1 exit review**, not a redesign of Miniapp Studio, not a review of the entire v0.2.0 plan, and not an invitation to introduce new architecture.

The review must be independent. Do not accept the implementing agent's completion claims, tracker checkboxes, commit messages, or test summaries as proof without inspecting the supporting evidence.

**Do not modify code, change the architecture, edit the tracker, commit, push, merge, or start G2 implementation. This is a read-only review.**

## 2. Project context

Miniapp Studio v0.2.0 is being built as a reusable, framework-only Go project.

It is explicitly NOT:
- A hosted coding-agent platform.
- A Builder or remote coding workspace.
- A hosted Studio control plane.
- A third numbered application role.
- A new business application or business-domain framework.

The framework supplies reusable Go APIs, lifecycle facilities, typed Capabilities, policy enforcement, admission, runtime libraries, deployment adapters, and conformance tests. External coding agents use these mechanisms from their own normal development environments.

### Application architecture

There are exactly two numbered Miniapp application roles:

**Role 2a — Bounded conversational-agent runtime**
- Interprets customer language and reasons within bounded turns.
- Uses approved model access and explicitly declared tools.
- Produces proposals; it does not authorize consequential business effects.
- Has no direct database access, unrestricted provider credentials, or authority to bypass Core.
- Uses a dedicated persistent Fly Sprite when deployed.

**Role 2b — Deterministic business authority / Core**
- Owns authoritative business state.
- Owns authorization of consequential operations.
- Controls database access, provider Connections, durable Effects, fencing, budgets, receipts, and reconciliation.
- Runs on Fly Machines with Neon PostgreSQL when deployed.

**UI/Edge**
- Is a non-authoritative ingress and presentation layer.
- Communicates with Core through supported APIs.
- Has no direct database or business-effect authority.

The framework itself is not a role. External coding agents are not Role 2a.

### Infrastructure and database constraints

- Fly.io is the approved compute/PaaS provider.
- Neon is the hosted PostgreSQL provider.
- Docker PostgreSQL 18 is the required local database lane.
- PostgreSQL 19 compatibility is deferred and is NOT a v0.2.0 requirement.
- Fly Managed Postgres and other PaaS/DBaaS providers are prohibited within this scope.
- `sslmode=verify-full` and the approved `dbenv.Pool` path remain mandatory.
- No Dapr runtime, sidecar, service mesh, new queue, workflow engine, scheduler, or policy engine is being introduced.

### Kernel constraints

The Kernel is a deliberately closed contract containing K1–K8:
- Identity
- Tenant
- Authorization
- Audit
- Journal
- Idempotency
- Retry
- Receipts

There is no ninth primitive in v0.2.0, no second canonical PostgreSQL adapter, and no provider-specific behavior in Kernel.

Kernel growth must follow its existing separate growth discipline. Do not recommend broadening Kernel simply to make another layer easier to implement.

### Domain-agnostic framework rule

ADR-0017 establishes that Studio owns generic framework responsibilities while Miniapps own their business entities, domain rules, business authorization, and business outcomes.

A single Miniapp use case does not justify a new framework subsystem. Existing APIs and mechanisms should be extended before introducing another abstraction.

## 3. Governing documents and implementation baseline

Use the following as your review authority:

1. The supplied **Miniapp Studio v0.2.0 Implementation Plan v3**. It is the current implementation baseline for this work.
2. The supporting `capability.md` design specification.
3. The repository's current `AGENTS.md` and relevant role-boundary instructions.
4. `docs/adr/0017-domain-agnostic-studio.md`.
5. Kernel README, package documentation, tests, and existing Kernel growth rules.
6. Relevant G1 implementation cards, ADRs, package maps, policy rules, test suites, and evidence logs.
7. The canonical implementation tracker for `plans/miniapp-studio-v0.2.0/`.

Plan V3 preserves V2's owner-approved PG18-only decision and adds the complete Framework Capability System, API v3 coding-agent enforcement, v0.2.0 framework freeze, and permanent Framework Growth Gate.

V3 is explicit that historical evidence must be revalidated against the exact current source commit. A previous green test result is useful evidence but is not automatically proof that the current code still satisfies the contract.

### Reported implementation progress — independently verify

The implementing agent has reported:

**G0**
- V2-scope exit: commits `99f15ab..31d1511`, with all reported gates green.
- G0-08 instruction reconciliation and drift gate: commit `5b81323`.
- G0-09 charter amendment: draft prepared for owner approval before G6.
- V3 adoption/reconciliation: `v3-adoption-v1.log`, tracker updated.
- G0-10 Capability preservation audit: verify the actual evidence and closure status; do not assume it is complete solely from the tracker.

**G1**
- G1-01 dispatch-certainty machine: commit `4eacfa1`.
- G1-02 River seam: commit `41714c7`.
- G1-03 call-site identity rules: commit `d50bf03`.
- G1-04 fencing and budgets: commit `ad5fe69`.
- G1-10 API versioning scheme: commit `690044f`.
- G1-05 through G1-09 and G1-11: reported complete in the canonical tracker. Discover and verify their actual commits and evidence rather than assuming their status.

The implementing agent reports that G1-01 through G1-11 are complete and that G1 is fully closed.

G2-01 Factor III configuration closure is grounded and is the next intended implementation task. Do not implement it as part of this review.

## 4. What G1 is required to establish

G1 is the foundational public-contract and durability-authority gate. Its exit statement in V3 is:

**Contracts frozen, seams ruled, supervision replaced, and no overlapping execution authority.**

Review all eleven cards.

### G1-01 — Dispatch-certainty machine

Verify:
- The dispatch states `NotDispatched`, `Dispatched`, and `Unknown` are distinct and semantically correct.
- Ownership of each state and transition is explicit.
- Evidence and next actions are defined.
- Unknown outcomes cannot silently become NotDispatched.
- There is no blind redispatch after an ambiguous outcome.
- Reconciliation, hold, and recovery paths are explicit.
- Tests cover relevant failure and concurrency paths.

Pay particular attention to the difference between dispatch certainty and the final business execution outcome.

### G1-02 — River seam

Verify:
- There is one canonical River integration seam, or a clearly justified and tested split.
- `t1/river` and direct imports elsewhere do not create conflicting worker or dispatch ownership.
- The chosen arrangement has a clear dependency direction.
- Tests demonstrate the intended integration and prevent accidental duplication.

A documented split is acceptable only when its responsibilities are genuinely distinct and independently tested.

### G1-03 — Call-site identity

Verify:
- Stable logical identity is based on business identity and stable call-site identity.
- Attempt IDs, timestamps, randomness, and source line numbers are not substituted for stable call-site identity.
- Identity survives retries and process restarts.
- Identity collisions and duplicate logical operations are handled correctly.
- Existing golden vectors and structural tests provide evidence for the rules.

Do not require a duplicate test merely because a rule is already structurally guaranteed. Verify that the existing proof actually covers the rule.

### G1-04 — Fencing primitives and hard budgets

Verify:
- Fencing is decided by the authoritative Core, not Role 2a or a Sprite clock.
- Stale generations and callbacks cannot regain authority.
- Cancellation, lease expiry, renewal, and takeover/hand-back cannot create two authoritative actors.
- Budgets are enforced at the consequential operation boundary.
- Budget exhaustion pauses or refuses the operation instead of relying on a notification or later best-effort action.
- Relevant race, cancellation, restart, and concurrency tests exist.

Check the implementation's actual guarantees, not just its type names and comments.

The implementing agent reported a P7 result with 242 green tests and a runtime DB regression. Verify the final database-regression verdict and its evidence.

### G1-05 — Package and public-surface freeze

This is a particularly important review area.

Verify:
- Export lists are complete and reflect the actual public surface.
- Root and nested Go modules are included where required.
- Every relevant `internal/` tree has been inventoried.
- The package dependency map is accurate.
- Cross-module and cross-role dependency restrictions are enforced.
- Admission rules are active and tested, not merely documented.
- Double-import or duplicate-authority checks are green.
- Golden snapshots are complete and cannot silently omit public packages or APIs.
- The new package/export freeze does not omit a required Capability contract or lock consumers out of the intended supported public API.

Check whether the final G1-11 Capability decision is reflected in the G1-05 frozen package/export surface.

A package freeze that accidentally excludes a required public Capability is a structural blocker, even if package-level tests pass.

### G1-06 — Supervisor replacement

Verify:
- The approved supervisor replacement is implemented.
- It owns only its intended lifecycle responsibilities.
- It does not duplicate Effect, River, process, or deployment authority.
- The EX-04 test battery covers the required failure and lifecycle cases.
- The old implementation is removed or rendered unreachable as intended.

### G1-07 — Outbox-family decision

Verify:
- The old Gateway-specific outbox-family was explicitly classified as extract or remove.
- Reusable durable execution responsibilities survive in the canonical Effect-over-Postgres authority.
- Business-state mutation and durable dispatch remain within the required atomic transaction boundary.
- River can consume the surviving durable work without depending on removed Gateway machinery.
- Duplicate dispatch, retry, Unknown outcome, and reconciliation guarantees remain intact.
- No second outbox or dispatch engine has been created.

Destructive removal is not justified merely because the old Gateway product is being removed.

### G1-08 — DBOS deferral

Verify:
- DBOS runtime is explicitly deferred for v0.2.0.
- The reason and scope of the deferral are documented.
- Existing DBOS-related gates and future decision points are retained where required.
- No accidental DBOS dependency or competing workflow authority has been introduced.
- Documentation and code do not falsely claim DBOS is already a required runtime.

### G1-09 — Dapr-inspired component contracts

Verify that the adopted/adapted concepts map to the existing framework machinery rather than a Dapr runtime.

In particular:
- Configuration and health/readiness have appropriate framework ownership.
- Service invocation and provider bindings use typed, scoped contracts.
- Pub/sub and jobs retain the River/Effect boundaries.
- Workflow responsibilities do not introduce another workflow engine.
- State remains Role 2b-only through approved PostgreSQL mechanisms.
- Secrets and identity use the approved reference/grant mechanisms.
- Resiliency and coordination retain existing retry, lease, and fencing authority.
- Rejected concepts (actors, sidecars, mesh, remote configuration store, framework conversation API) are not accidentally reintroduced.

### G1-10 — API versioning scheme

This card has a specific reported implementation that must be independently reviewed.

Reported changes in commit `690044f`:

- `APIVersion = 3` lockstep constants in:
  - `sdk/sdk.go`
  - `t1/api.go`
  - `runtime/api.go`
- The naming aligns with the existing `connector.Descriptor.APIVersion` precedent.
- The Connector descriptor remains at its own generation 1 and is not coupled to the SDK/API generation.
- Two concepts remain separate:
  - **Contract generation:** which API contract a component implements; cross-checked across participating modules.
  - **Per-operation Version:** which operation version is requested/served within that generation.
- Servability remains per-operation through `versionServable`.
- Unsupported skew parks rather than inventing a global version ceiling.
- Async Job/Batch/Flow operations require positive `Version`; synchronous operations permit zero.
- Tests include `TestContractVersionAgreement` and `TestAsyncVersionFloor`.
- SDK, T1, and runtime frozen roots gained reviewed, insertion-only goldens.

Verify all of these against actual code and tests.

In particular:
- Does a mismatched contract generation fail closed?
- Is per-operation routing still independent from API generation?
- Are async version requirements enforced correctly?
- Are synchronous zero-version semantics preserved?
- Is Connector versioning genuinely independent?
- Do the export snapshots cover the complete public surfaces?
- Are test-count and root-inventory completeness mechanisms reliable?

Do not recommend a global version ceiling or collapse the two version dimensions unless the current implementation demonstrably violates the approved contract.

### G1-11 — Capability layering and public contract

This is the other particularly important review area.

V3 requires the Framework Capability System to be a first-class implementation feature, not merely documentation.

The three layers must remain distinct:

**Layer 1 — Framework-managed lifecycle**
- Standard bootstrap and configuration.
- Database-pool construction and closure.
- Health/readiness.
- Telemetry.
- Process lifecycle and graceful shutdown.
- River worker startup, drain, and stop.
- Explicit administrative migration tooling.

This is composed by ordinary in-process Go packages. It is not a hosted Studio service, sidecar, daemon, remote control plane, or implicit authorization grant.

**Layer 2 — Typed Capabilities**
- Discoverable, versioned, typed, governed operations requested by Miniapp code.
- Narrow public Go APIs.
- Explicit role, target, grant, scope, lifecycle, deadline, cancellation, result, error, and compatibility semantics.
- No unrestricted raw provider client, arbitrary function pointer, or dynamic plugin system.

**Layer 3 — Durable Effects**
- The existing Effect protocol is the sole authority for consequential, asynchronous, externally dispatched, or uncertain operations.
- It owns stable logical identity, durable dispatch, deduplication, retry classification, dispatch certainty, reconciliation, and fencing as applicable.
- It is not another Capability or another workflow engine.

Verify the following distinctions carefully:

1. A Capability declaration is not a grant or authorization.
2. A Capability is not an Effect.
3. A Capability is not a provider adapter.
4. A Capability is not merely an import or permission string.
5. A typed Capability with durable or uncertain consequences uses the existing Effect authority.
6. Pure/safe synchronous operations are not forced into Effect without a durability reason.
7. Role 2a cannot gain direct DB, broad business-provider credentials, grant-minting authority, or consequential-effect authorization.
8. Role 2b remains authoritative for business state, grants, and consequential effects.
9. UI/Edge remains non-authoritative.

Also verify that the implementation preserves the distinct meanings of:
- `sdk.CapabilityRef` and API v3 declared capability uses.
- The `spec/primitives.go` primitive-kind registry.
- The Framework Capability System catalog.

These must not be collapsed into one ambiguous registry or maintained as competing sources of truth.

The G1-11 contract should establish public API ownership, descriptor fields, role/target/effect classification, and the capability contract version. It should not prematurely claim that all G2 runtime authorization or G3 catalog/admission/conformance functionality has already been delivered.

## 5. G0 prerequisites relevant to G1 exit

Do not conduct another broad G0 review. Verify only the prerequisites that directly affect the credibility of the G1 package/API freeze and the transition to G2.

### G0-08 — Instruction reconciliation

Check that the implementing agent's changes actually make the canonical instructions consistent.

In particular, look for contradictory instructions about:
- Hosted control plane and Builder architecture.
- Sprite as a coding-agent workspace.
- Numbered application roles.
- PostgreSQL 19 being mandatory.
- API generation/versioning.
- The framework's public and private package boundaries.

Check that the drift gate actually detects a deliberate contradiction or stale instruction. A documentation-only cleanup with no drift detection does not fully close the card.

### G0-09 — Charter amendment

The owner-approved decision is PG18-only for v0.2.0, with PG19 deferred.

The charter has historical PG19 wording that conflicts with this decision. G0-09 prepares a versioned amendment and preserves the old history.

The amendment is currently reported as an agent-prepared draft for owner approval before G6.

**Do not treat the pending owner approval as a G1 blocker**, provided the approved PG18-only implementation decision is respected and the unresolved charter contradiction remains explicitly recorded as an owner action required before G6.

The agent must not edit ratified charter history silently.

### G0-10 — Capability preservation audit

Verify that the audit has inventoried:
- `capability/` and transitive dependencies.
- Public Capability contracts and canonical survivors.
- `sdk.CapabilityRef` consumers.
- `spec/primitives.go` registry users.
- Callers, importers, and tests.
- Skills and template references.
- Manifest/spec declarations.
- Policy bindings.

Every reusable responsibility must have a responsibility-level RETAIN, REPLACE, EXTRACT, REMOVE, or DEFER disposition.

A destructive removal must not proceed if the surviving contract, caller migration, or tests have not been demonstrated.

## 6. Critical architectural invariants

Use these as cross-cutting adversarial checks across all G1 cards:

- Exactly two numbered Miniapp application roles: 2a and 2b.
- UI/Edge is non-authoritative.
- The framework is not a third application role.
- External coding agents are not Role 2a.
- Role 2a cannot access database handles, Neon credentials, unrestricted provider credentials, or business-effect authority.
- Role 2b owns authoritative business state and consequential effects.
- Unknown dispatch outcomes must never be blindly retried.
- At-most-one authoritative accepted business effect is the target; do not claim exactly-once network execution.
- Fencing and hard budgets are enforced at the authority boundary.
- Kernel remains K1–K8.
- No second River/Effect/outbox/workflow authority.
- No Dapr runtime or new policy engine.
- No Fly Managed Postgres, alternate PaaS, or PG19 v0.2.0 requirement.
- Studio remains domain-agnostic under ADR-0017.
- No public API or export change is silently introduced outside the package freeze.
- No Skill or documentation statement is treated as enforcement proof.
- Static Go analysis is not represented as proof that arbitrary Go source is safe.

## 7. Review procedure

### Step 1 — Verify your review target

Inspect the actual worktree:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

Expected branch:

`vision/v02-impl`

First record:
- Repository root and remote.
- Current branch and HEAD.
- Working-tree status.
- Relevant module layout.
- Current canonical tracker location.
- Relevant commits and merge ancestry.
- Any uncommitted or untracked files.

Do not assume this worktree is identical to the canonical repository at `/home/chaschel/Documents/go/miniapp-studio`.

If the worktree, branch, or tracker differs from expectations, record the discrepancy and review the actual target that contains the claimed G1 implementation.

### Step 2 — Reconcile commits and cards

Independently map G1-01 through G1-11 to:
- Implementation commits.
- Changed files and packages.
- Tests.
- Evidence logs.
- Tracker status.
- Relevant V3 acceptance criteria.

Verify the reported commit references. Discover the actual commits for G1-05 through G1-09 and G1-11.

Check that the evidence belongs to the reviewed implementation lineage and that later commits have not invalidated earlier proof.

### Step 3 — Inspect code and enforcement

Read the relevant source, interfaces, constructors, package dependencies, import graphs, tests, goldens, Taskfiles, static policy checks, and documentation.

Do not rely solely on test names or comments. Trace the actual execution and authority boundaries.

### Step 4 — Verify existing evidence

Prefer existing test and CI evidence when it is tied to the exact reviewed code and has not been invalidated by subsequent changes.

Run focused checks only when required to resolve an evidence gap or suspected regression. Do not rerun the entire project suite without a specific reason.

Distinguish:
- Unit-test evidence.
- Integration-test evidence.
- PG18 database evidence.
- Fake-provider evidence.
- Owner-authorized hosted evidence.

A fake Fly or Neon provider does not prove live provider behavior.

### Step 5 — Challenge the implementation

Actively look for:
- Contradictory authority.
- Missing enforcement paths.
- Duplicate or hidden ownership.
- Package boundary holes.
- Unfrozen exports.
- Incorrect identity or fencing behavior.
- Ambiguous retry/Unknown behavior.
- Incomplete API version checks.
- Capability/grant/Effect conflation.
- Destructive package deletion without preserving the reusable contract.
- Tests that pass while bypassing the intended boundary.
- Evidence that refers to an older or different implementation.

Do not invent theoretical threats unrelated to the actual v0.2.0 contract. Findings must identify a concrete violated requirement or a demonstrable missing proof.

## 8. Review boundaries — important

This is intentionally a narrow review.

**In scope:**
- G1-01 through G1-11 exit correctness.
- Relevant G0-08, G0-09, and G0-10 prerequisites.
- Whether G1 provides a sound foundation for G2-01.
- Structural issues that would make later G2/G3 implementation unsafe or require public-contract rework.

**Out of scope:**
- Implementing G2-01 Factor III.
- Reimplementing completed G1 cards.
- A full G2/G3/G4/G5 review.
- A full adversarial review of every v0.2.0 feature.
- Reopening accepted architectural decisions without concrete evidence of contradiction.
- Style, naming, formatting, speculative optimization, and cosmetic refactors.
- New abstractions or broad architectural redesign.
- Reviewing downstream Miniapp business logic as if it were Studio implementation.

The larger integrated V3 review is intentionally deferred until G3 has implemented the policy, API v3 enforcement, Capability catalog/conformance, framework contract manifest, and Growth Gate. Do not duplicate that later review now.

## 9. Finding severity and escalation threshold

Classify each finding:

**BLOCKER — structural**
A real violation or missing guarantee that makes G1 unsafe to close or makes dependent implementation invalid. Examples:
- The public package freeze excludes a required Capability contract.
- A second dispatch or authority mechanism exists.
- Unknown can be blindly redispatched.
- Stale generations can regain authority.
- API generation skew is accepted when it should fail closed.
- A role can obtain authority it must not possess.
- Destructive package removal has lost a required canonical contract.
- The G1 public API is internally contradictory or cannot support its approved consumers.

**REMEDIATION — bounded and non-structural**
A concrete defect or evidence gap that can be repaired without reopening architecture or altering the approved public contract. State whether it must be repaired before G2 or can be tracked as a specific follow-up.

**OBSERVATION — non-blocking**
A useful note that does not violate a requirement and does not justify reopening completed work.

Do not elevate preferences, hypothetical concerns, or missing cosmetic documentation into blockers.

Do not request code changes during this review. Report the precise issue, evidence, and recommended smallest remediation. The implementation agent can then address an accepted finding through a separate task.

## 10. Required output

Return a concise but sufficiently evidenced report in this structure:

### A. Review identity
- Repository/worktree:
- Branch:
- HEAD:
- Working-tree status:
- Tracker:
- Relevant reviewed commit range:

### B. Executive verdict

Choose exactly one:

- **PASS** — G1 exit criteria are met; proceed to G2-01.
- **PASS WITH REMEDIATIONS** — no structural blockers; list bounded fixes and state whether G2-01 can proceed.
- **BLOCKED** — at least one structural blocker prevents safe G1 closure or G2 handoff.

Explain the verdict in a few direct paragraphs.

### C. G1 card assessment

Provide a table for G1-01 through G1-11:

| Card | Commit/evidence | Code inspected | Tests/evidence verified | Verdict | Finding/reference |
|---|---|---|---|---|---|

Use PASS, REMEDIATION, BLOCKED, or NOT VERIFIED. Do not mark an item PASS based only on the tracker.

### D. G0 prerequisite assessment

Report G0-08, G0-09, and G0-10 separately. Clearly distinguish the pending owner approval for G0-09 from agent-controlled work.

### E. Findings

For each finding:
- ID and severity.
- Exact file/package/test/evidence reference.
- Requirement from V3 or governing architecture.
- Concrete failure or missing proof.
- Impact on G1 or G2.
- Smallest recommended remediation.
- Whether it blocks G2-01.

If there are no findings, explicitly state that no structural blockers were identified.

### F. G2-01 readiness

Answer directly:
- Is G1 safe to close?
- Can the implementation agent start V0-G2-01 Factor III?
- Are there any narrowly scoped prerequisites that must be resolved first?
- Which G1 guarantees can G2 rely on?

Do not implement G2-01.

### G. Review limits and unverified claims

List any test, hosted behavior, provider behavior, or evidence you could not independently verify. Never turn NOT-RUN or unavailable evidence into PASS.

## 11. Final instruction

The project goal is autonomous implementation of Miniapp Studio v0.2.0 within the owner-approved architecture.

Do not create unnecessary human escalation. Do not turn this review into endless review cycles.

Challenge the completed G1 implementation rigorously, but only structural blockers justify reopening its architecture or delaying the next gate.

If the review passes, explicitly recommend that the implementation agent proceed to **V0-G2-01 Factor III configuration closure** immediately.

The review agent must not modify the repository or make any owner-only decision.

The final outcome must be evidence-based, actionable, and proportionate to the actual risks.