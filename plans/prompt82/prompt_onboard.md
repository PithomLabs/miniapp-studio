# Prompt17 — Miniapp Studio v0.2.0: New Agent Onboarding, V3 Roadmap Audit and Delivery Gap Assessment

## 1. Your assignment

You are joining Miniapp Studio as a new senior Go framework engineer and technical delivery auditor.

You are taking over a substantial implementation from previous coding agents. You have no access to their private conversations, unstated decisions, or assumptions.

Your first responsibility is to become independently familiar with the existing codebase, its governing architecture, implementation history, and actual delivery state.

Your assignment is to produce an accurate, comprehensive assessment of:

1. What Miniapp Studio is intended to become.
2. What the approved Implementation Plan V3 requires.
3. What has actually been implemented and verified.
4. What is partially implemented, deferred, missing, or incorrectly marked complete.
5. Which dependencies remain between workstreams.
6. What the correct next implementation work is.
7. Where independent adversarial review is required.
8. What must happen before code can safely be pushed to GitHub, merged into `main`, and ultimately released.

This is a **read-only onboarding and assessment assignment**. Do not implement features, modify existing documentation, update trackers, create commits, push, merge, or deploy.

You may create one new assessment report in the canonical worktree as described in Section 16. Do not alter any other repository files.

Your report must be useful enough that the project owner can rely on it to direct the entire remaining V3 delivery without having to explain the project history again.

---

## 2. Canonical repository and operating environment

There is one authoritative implementation worktree:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

Repository:
`PithomLabs/miniapp-studio`

Expected development branch:
`vision/v02-impl`

The previous main worktree at:

`/home/chaschel/Documents/go/miniapp-studio`

is no longer part of the active execution workflow.

The owner consolidated the project trackers into the implementation worktree. The canonical tracker files are:

- `plans/miniapp-studio-v0.2.0/todo.md`
- `plans/miniapp-studio-v0.2.0/todo_plan.md`

**The implementation worktree is the sole source of truth for active development, trackers, plans, evidence, and commits.**

Do not depend on the old main worktree. Do not update it. Do not recreate a second active tracker.

There may be historical copies under `plans/prompt82/` or other locations. Identify their status, but do not treat them as competing canonical trackers.

Before anything else, establish:

- Repository root and origin.
- Current branch and HEAD SHA.
- Worktree and index status.
- All untracked files.
- Whether the canonical trackers exist and are consistent.
- Remote branch and its current HEAD, using read-only inspection.
- Current local-only commit range.
- Whether any commits have appeared after the previous milestone report.
- Whether the repository has diverged from the history described in previous evidence.

Never assume that a milestone report's HEAD or file state remains current.

---

## 3. Standing execution mandate

The owner has established a permanent autonomous execution mandate in `AGENTS.md`.

Read it in full.

The assignment is to deliver **the entire approved Miniapp Studio v0.2.0 Implementation Plan V3**, covering G0 through G6.

This is not merely a G2 implementation project.

The coding agents are expected to:
- Select the next unblocked V3 card autonomously.
- Implement within the approved architecture.
- Test and verify their work.
- Record versioned evidence.
- Update the canonical tracker.
- Commit focused work locally.
- Advance to the next unblocked card without requesting routine approval.

The owner retains architectural authority and approval over exceptional operations.

### The four primary stop conditions

1. Structural blocker or contradiction with the approved architecture.
2. Owner-reserved architectural, product, or scope decision.
3. Privileged or owner-controlled operations, including push/merge/release/deployment and live infrastructure actions.
4. Mandatory independent adversarial-review checkpoints.

Routine implementation difficulties, test failures, bounded remediation, and ordinary engineering decisions are not reasons to interrupt the owner.

A bounded adversarial-review finding must normally be corrected autonomously. Escalation is for genuine structural blockers or decisions that cannot be resolved within approved contracts.

### Mandatory adversarial-review checkpoints

The governing process identifies these principal review boundaries:

- G2-02 credential/Mint/Effect boundary — completed.
- Integrated G2 — pending.
- Post-G3 framework enforcement integration — pending.
- Pre-G6 release readiness — pending.

A focused review may also be warranted for a newly introduced critical security boundary, as occurred for Forced RLS.

Do not request an independent review for every implementation card.

An adversarial review is not automatically a project stop. Resolve bounded findings and continue. Stop the affected workstream for structural blockers.

Read `AGENTS_DEVT.md` to understand the complete development-to-GitHub publication and merge policy.

---

## 4. Product identity and architectural boundaries

Miniapp Studio is a **framework-only Go project** for building domain-agnostic Miniapp software.

It is not:
- A hosted application control plane.
- A hosted coding-agent platform.
- A Builder product.
- A business-specific CRM, payroll, booking, or automation application.
- A multi-cloud infrastructure abstraction.

The framework supplies reusable capabilities for execution, security, authorization, persistence, lifecycle, infrastructure, observability, admission, and developer experience.

The Miniapp owns its domain data, business concepts, rules, authorization decisions specific to its business, and business outcomes.

Apply **ADR-0017** as the domain-agnostic filter.

### Exactly two numbered application roles

**Role 2a — bounded conversational agent**

- Interprets customer language.
- Reasons within bounded turns.
- Uses approved model connectors and declared tools.
- Makes proposals and requests.
- Cannot own authoritative business state.
- Cannot access the database directly.
- Cannot Mint authority, grant itself privileges, or authorize consequential operations.
- Cannot hold broad provider credentials.

**Role 2b — deterministic durable Core**

Owns authoritative state, persistence, authorization, grants, credential custody, Connectors, durable Effects, dispatch, reconciliation, fencing, budgets, and receipts.

Every consequential operation must be authorized by Role 2b.

**UI/Edge** is presentation and ingress only, not a third numbered role. It must communicate through supported Core APIs and cannot acquire database or consequential-effect authority.

Review the actual source package ownership and verify that these boundaries are enforced rather than merely documented.

---

## 5. Locked infrastructure and technical decisions

These constraints remain governing:

| Area | Decision |
|---|---|
| PaaS/compute | Fly.io exclusive |
| Deployed database | Neon Postgres only |
| Local database | Docker PostgreSQL 18 |
| Fly Managed Postgres | Prohibited |
| Database TLS | `sslmode=verify-full` |
| Pool construction | `dbenv.Pool` and approved checked construction paths |
| Durable Role 2b | Fly Machines |
| Bounded Role 2a | Dedicated Fly Sprites |
| Multi-cloud abstraction | Prohibited |
| PostgreSQL 19 | Deferred; not a v0.2.0 requirement |

The PG18-only decision supersedes historical PG19 wording. The versioned charter amendment requires owner approval before G6. Do not silently rewrite history or mark the owner decision complete without evidence.

Do not undertake hosted Neon/Fly operations without owner authorization.

---

## 6. Kernel, Effects and durability

### Kernel

Kernel K1–K8 is the frozen primitive contract:
- Identity.
- Tenant.
- Authorization.
- Audit.
- Journal.
- Idempotency.
- Retry.
- Receipts.

There is no K9.

Do not introduce a ninth primitive or a competing canonical Postgres adapter.

The canonical adapter and conformance boundaries must remain aligned with root `AGENTS.md`.

### Durable Effects

The existing Effect protocol is the sole authority for consequential asynchronous, externally dispatched, uncertain operations.

Required properties include:
- Stable logical identity.
- Durable dispatch.
- Deduplication.
- Retry classification.
- Dispatch certainty.
- Reconciliation.
- Generation fencing.
- Durable budgets.
- Authoritative receipts.

UNKNOWN must never become automatic redispatch.

Do not add another workflow engine, durable dispatch engine, or parallel Effect protocol.

Distinguish safe synchronous operations from durable external Effects.

---

## 7. API v3 and agent enforcement

API v3 is the mandatory Miniapp application authoring boundary.

The typed public SDK includes Query, Command, Job, Batch, and Flow operations and their associated permissions, identities, Uses, versioning, and typed handlers.

The admission system includes import-aware AST extraction, static rules, derived source contracts, manifest comparison, immutable snapshot verification, and runtime policy enforcement.

The complete enforcement model uses four layers:

1. Guidance through Skills and agent instructions.
2. Typed APIs and static detection.
3. Artifact admission, manifest checks, and immutable snapshots.
4. Runtime and infrastructure enforcement.

Do not claim static Go analysis proves arbitrary code safe.

Distinguish:
- Framework Capability catalog.
- SDK `CapabilityRef`.
- `spec/primitives.go` primitive-kind registry.

They are separate concepts, not one registry.

Missing generic framework functionality must follow the Framework Growth Gate rather than being implemented as an undocumented private workaround.

---

## 8. The Capability System — mandatory V3 deliverable

The Capability System contains three layers.

**Layer 1 — framework-managed lifecycle**

In-process composition of configuration, validation, pools, health/readiness, telemetry, lifecycle, graceful shutdown, River workers, and migration tooling.

**Layer 2 — typed Capabilities**

Discoverable, versioned, typed and governed operations with descriptors defining identity, roles, inputs/outputs, grants, effect classification, targets, lifecycle, cancellation, outcomes, reconciliation, observability, compatibility and tests.

Declaration does not authorize execution.

**Layer 3 — Durable Effects**

The existing Effect protocol remains the authority for consequential, uncertain, externally dispatched work. Durable Capabilities use it rather than creating another dispatch engine.

The eight catalog areas are:

1. Foundation.
2. Database.
3. Background execution.
4. Security.
5. Infrastructure.
6. Execution.
7. Observability.
8. Developer Experience.

Inspect the implementation and acceptance state of all three layers. Do not treat a documented Capability catalog as proof that the typed lifecycle and execution mechanisms are implemented.

---

## 9. Relevant implementation and review history

The following records provide orientation. They are historical claims to verify, not current-state guarantees.

Read the milestone reports, implementation evidence, review reports, and commit history. Prioritize actual source and tests over report summaries.

### G0 and G1

The previous implementation established:
- Scope and governance reconciliation.
- PG18-only decision and charter amendment requirements.
- Capability preservation.
- Dispatch certainty and River integration.
- Identity, fencing, budgets and runtime contracts.
- API v3 and SDK/admission foundations.
- Public Capability contract.

The original G1 F1–F10 remediation set was addressed. Prompt10 reviewed its remediation state and allowed G2-02 design to proceed.

Verify actual completion against V3 and its evidence.

### G2-01 and G2-02

G2-01 delivered strict Factor III configuration and associated controls.

Important history:
- R-01: Secret validation errors no longer expose plaintext.
- R-02: Legacy `Load`/`LoadEnv` deprecated and prohibited for Miniapp production code through admission.
- R-03: UI/Edge cannot declare prohibited authority fields.
- R-04: provenance encoding ambiguity tracked.
- R-05: Dispatching reconciliation hold self-transition corrected.
- R-06: Snapshot formatting and serialization redacted.
- N-06: strict `LoadSpec` rejects a nil allowed-key set.

G2-02 delivered:
- Role 2b `CredentialMinter` seam.
- Broker/grants adapter.
- Per-send Mint/Consume inside `oneProviderTry`.
- Credential injection into controlled provider calls.
- Trusted principal/tenant and Capability binding checks.
- Metered `RecordSpend`.
- Crash recovery and UNKNOWN handling.
- P12-M1 concurrency serialization.
- P12-M2 CapID consistency while preserving intended legacy behavior.

Prompt12 approved the amended design. Prompt13 independently reviewed the implementation and returned PASS WITH REMEDIATIONS.

Important Prompt13 dispositions:
- P13-01: credentialed reconciliation initially failed closed; later resolved through a fresh Mint/Consume/injection path in G2-09 slice 1.
- P13-02: revoked/not-enrolled classification corrected.
- P13-03: declaration and Capability reference equality enforced.
- P13-04: broker-side failure attribution tracked in G2-05.
- P13-05: injection header validation and redaction improved.
- P13-06: concurrent refresh-token rotation risk tracked in G2-05.
- P13-07: spend-under-record crash window documented.

Do not confuse Prompt12's design approval with implementation review. Prompt13 was the implementation review.

### G2-03 through G2-06 initial slices

Milestone1 recorded:
- G2-03 descriptor runtime gate, grant mapping and type-split decision.
- G2-04 ConnectorClient custody hardening.
- G2-05 refresh-token rotation persisted at Mint finalize.
- G2-02 closeout and evidence.

These cards were expressly left open because their first slices were not complete deliverables.

### Forced RLS and G2-06

Forced RLS Steps 0–5 delivered:
- Catalog test and application-role test harness.
- Kernel RLS pilot.
- FX RLS.
- execa and execb RLS.
- T1 durable, approvals, evidence RLS.
- Sweep SECURITY DEFINER functions.
- Role hardening and privilege assertions.

The mandatory role split proves tests execute as restricted application role rather than owner/superuser.

Prompt14 identified:
- F-01: fresh database durable migration role provisioning failure.
- F-02: execb approval/signal test transaction arming failure and hang.
- F-03: insufficient catalog policy-body pinning.

Prompt15 independently re-reviewed the fixes and returned APPROVE. These findings are closed.

F-04 empty-tenant constraint remains tracked hardening.
F-05 audited operator CLI pool exceptions are deferred to G6.
F-06 sweep definer enumeration is accepted within the trusted-host sweep design.

R15-01 was addressed by exact sweep-owner role pinning and was included in an approved push range.

G2-06 still has policy-v2 documentation and owner-controlled hosted work to account for. Verify its current status; do not assume everything is complete merely because Forced RLS Steps 0–5 passed.

### G2-07

Milestone4 records G2-07 as complete **within its scoped deliverables**, including:
- Factor IV: embedded DSN admission prohibition.
- Factor XI: value-pattern scrubbing, including the `api_key` gap.
- Factor VIII: per-component bounds doctrine.

Other 12-factor obligations remain mapped to G3–G6.

Do not misrepresent G2-07 as completion of all twelve factors.

### G2-08 and G2-09

The latest known Milestone5 report records:

**G2-08**
- Forged identity fence.
- `BusinessAuthorizer` seam before Mint.
- Terminal deny/no-send behavior.
- Disposition of declaration versus grant, subject type, RLS scope, target checks, expiry/revocation and budget.
- Structured Grants work mapped to G3-08.
- Attestation source mapped to G4 D-01.

G2-08 was closed as scoped in commit `533f053`.

**G2-09**
- Slice 1 routes credentialed reconciliation through budget, descriptor/business gates, fresh Mint/Consume and credential injection.
- Failures are rejected before adapter invocation.
- Targeted PG18 evidence verifies Bearer injection and two Mint operations over the relevant path.

The G2-09 remainder is:
- Concrete typed-operation adapters.
- Framework-managed lifecycle composition evidence.

### Current known status snapshot

The last supplied milestone report recorded:

- Local HEAD: `533f053` on `vision/v02-impl`.
- GitHub remote previously at `ad00da3`.
- Local commits beyond `ad00da3` were not yet approved for push.
- G2-08 closed as scoped.
- G2-09 slice 1 landed, remainder open.
- G2-03, G2-04, G2-05 remain open.
- G2-06 has remaining policy-v2 documentation and owner-controlled hosted requirements.

**This snapshot is not a substitute for checking current HEAD and tracker state.** The branch may have advanced.

---

## 10. G2 completion and integrated-G2 checkpoint

G2 is not complete merely because G2-07 and G2-08 are closed or G2-09 has its first slice.

The complete G2 acceptance must account for:
- G2-02 credential custody and Effect boundary.
- G2-03 descriptor, grant-object and operation mapping.
- G2-04 ConnectorClient custody.
- G2-05 broker evidence, receipt attribution, rotation and residual guarantees.
- G2-06 Neon/RLS/Managed exclusion, policy-v2 and required deployment contracts.
- G2-07 factor gaps.
- G2-08 Capability authorization.
- G2-09 typed adapters and lifecycle composition.

The integrated-G2 adversarial review is mandatory after these workstreams are genuinely complete.

It must evaluate the complete trust chain, not isolated unit tests:
- Trusted principal and tenant.
- Capability declaration and target binding.
- Grant evaluation and revocation.
- Credential resolution and Mint/Consume.
- Connector credential custody.
- Effect creation and execution.
- Budget and spend.
- Dispatch certainty and reconciliation.
- Fencing and recovery.
- Capability adapters and lifecycle composition.
- Database isolation and evidence.

P13-01 authorized-path reconciliation must be explicitly covered.

The prior fail-closed workaround must not be mistaken for completion of the authorized credentialed reconciliation contract.

After a passing integrated-G2 review, proceed to G3 under the mandate.

---

## 11. Remaining V3 delivery destination

### G3 — Framework enforcement integration

Inspect the complete V3 card list. Expected themes include:
- Policy registry and EX/LC controls.
- Skills generation and drift CI.
- Role/target manifest.
- CI meta-tests.
- Provenance and conformance.
- API v3 authoring/admission/derived/immutable snapshot/runtime split.
- Capability catalog and conformance.
- Framework manifest and export snapshots.
- `task framework:check`.
- Growth Gate enforcement and drift meta-tests.

Do not declare G3 complete merely because individual static checks pass. It must prove consistency among source APIs, manifests, Skills, admission, runtime controls, and conformance tests.

A full post-G3 adversarial review is mandatory.

### G4 — Fly lifecycle and application roles

Verify all V3 requirements around:
- Role 2a Sprite lifecycle.
- Role 2b Machine lifecycle.
- Target binding and infrastructure identity.
- Provision/update/reconcile/drain/teardown.
- Network/egress constraints.
- Role manifest and admission binding.
- Reconciliation production wiring.
- Attestation and other assigned dependencies.

D-01 and D-02 must be resolved in their proper workstreams.

### G5 — Database, documentation and framework freeze

Verify:
- PG18 local test lane.
- Neon deployed DB requirements.
- `sslmode=verify-full`.
- dbenv enforcement and Managed Postgres exclusion.
- Migration and deployment contracts.
- Policy-v2 documentation.
- Capability and API documentation.
- Downstream proposal and compatibility documentation.
- Framework freeze requirements.
- Manifest and growth-gate documentation.
- Charter amendment status.

The V0.2.0 framework contract and versioned manifest must reflect actual supported behavior, not planned features.

### G6 — Release readiness

G6 includes:
- Release-candidate acceptance.
- Complete freeze verification.
- Reproducible acceptance evidence.
- Owner-controlled hosted Neon/Fly operations.
- Remaining owner approvals.
- Release handoff.

The agent should finish every non-owner-controlled G6 task autonomously and identify the exact operations requiring owner access.

Do not equate a locally green suite with hosted release readiness.

---

## 12. Container-sprawl and testing lifecycle governance

The owner previously required restoration and reconciliation of container-sprawl prevention rules.

Read the current:
- Root `AGENTS_CONTAINER.md`, if present.
- Root `AGENTS.md` references to it.
- Lifecycle contract and strategy documents.
- `internal/testlifecycle` implementation, if present.
- All active Taskfiles and container-creating test scripts.

The central rule is:

**Every container a local workflow creates must be traceable to a live owner and reconciled when that owner dies.**

The expected policy includes:
- Managed ownership identity.
- Unique container names.
- No blind pre-remove.
- Safe owner classification.
- Unknown ownership is preserved.
- Bounded cleanup on normal and failed exits.
- SIGKILL handled through subsequent reconciliation.
- Safe pruning by default.
- Digest-pinned PostgreSQL 18 service images.
- Lane registration and sweep coverage.
- Honest cleanup accounting.

Do not assume the previously supplied revised `AGENTS_CONTAINER.md` was installed. Verify the actual file.

Audit all active container creation paths, including:
- `task dev:test`.
- `task runtime:test:db`.
- Migration and module integration tests.
- Local shell scripts.
- CI.
- Adversarial-review probes.
- New testing helpers.

Identify orphan/leak risks and duplicate lifecycle mechanisms.

Do not create probe containers during this assignment.

---

## 13. Development, GitHub push and merge policy

Read `AGENTS_DEVT.md` and the relevant root `AGENTS.md` rules.

### Local execution

Agents may autonomously:
- Implement approved cards.
- Run relevant tests.
- Fix bounded defects.
- Commit focused changes.
- Update canonical trackers.
- Maintain versioned evidence.
- Continue to the next unblocked card.

### GitHub push

A push is permitted only after the owner has received the relevant independent adversarial-review report and ChatGPT has assessed and explicitly approved the complete commit range intended for publication.

No unreviewed commits may be silently included in an approved push.

No force-push or history rewrite.

The last known publication point was `ad00da3`, but independently verify the actual remote branch.

### Merge

The agreed target is to merge `vision/v02-impl` into `main` after:
1. G2 is complete.
2. The integrated-G2 adversarial review passes.
3. ChatGPT has assessed the review and the complete candidate commit range.
4. The owner explicitly authorizes merge.

Do not wait until all G3–G6 work is finished merely to become eligible for the G2 merge.

However, do not merge automatically. Merge, release, deployment and live infrastructure actions are owner-controlled.

### Future pushes

After G2 merge, continue the planned G3–G6 development process under the appropriate branch and publication controls. Do not assume a merged branch grants permission for future pushes to `main`.

---

## 14. Testing and evidence discipline

Do not rerun every test merely to create a new assessment report.

Use:
- Existing committed evidence.
- Current test transcripts.
- Current source diffs.
- Current CI results where available.
- Focused execution only where needed to resolve a material uncertainty.

Every test must be labeled honestly:
- PASS — executed and green.
- FAIL — executed and failed.
- SKIP — intentionally skipped by the test framework.
- NOT RUN — not executed.
- CARRIED — supported by earlier evidence, not rerun now.

Never convert a historical green result into a current PASS.

Distinguish:
- Hermetic tests.
- Local Docker PG18 integration.
- Hosted Neon/Fly checks.
- External repository compatibility suites.

Do not run hosted operations or create containers during this assessment.

---

## 15. Required audit method

Perform the assessment systematically.

### A. Establish repository truth

Verify branch, commit graph, origin, local-only commits, canonical trackers, worktree status, and current instructions.

### B. Read governing material

Read in full:
- Implementation Plan V3.
- Root `AGENTS.md`.
- `AGENTS_DEVT.md`.
- `AGENTS_CONTAINER.md`, if present.
- All relevant nested `AGENTS.md`.
- ADR-0017.
- Kernel governance.
- Capability System contract.
- Current framework manifest and Skills contract.
- G2–G6 tracker plans.

### C. Reconstruct implementation history

Use git history and milestone/evidence reports to map work to commits.

Read relevant adversarial reviews:
- Prompt10 — G1/G2-01 foundation and remediation review.
- Prompt12 — G2-02 design amendment review.
- Prompt13 — G2-02 implementation and G2-03/G2-04/G2-05 slice review.
- Prompt14 — Forced RLS review.
- Prompt15 — Forced RLS remediation re-review.

Read the supplied milestone reports and subsequent milestone evidence as available.

Do not treat these reports as proof. Corroborate with current code, tests, commits and canonical tracker state.

### D. Audit source and enforcement

For each V3 requirement, identify:
- Its canonical public API or internal implementation.
- Owning package/role.
- Runtime and persistence behavior.
- Static/admission enforcement, where applicable.
- Tests and conformance evidence.
- Documentation and Skills.
- Current card/commit.
- Outstanding dependency or gap.

### E. Audit cards and milestones

For every G0–G6 card, classify it as one of:

- COMPLETE — implementation, acceptance tests, evidence and documentation all present.
- COMPLETE AS SCOPED — the card's approved deliverable is finished, with explicit downstream remainders preserved elsewhere.
- PARTIAL — some work landed but acceptance criteria remain.
- NOT STARTED.
- DEFERRED — with explicit reason and owner/workstream.
- BLOCKED — concrete dependency or structural issue.

A first implementation slice must never be reported as card completion.

A code file existing does not prove that its capability is usable or enforced.

An interface existing does not prove a production path uses it.

A test passing does not prove its intended security role was actually used.

### F. Identify omissions

Compare the plan, tracker, ADRs, source, test inventory, Skills, documentation, manifest, CI, and evidence.

Look for:
- Missing cards or requirements.
- Stale or contradictory status.
- Requirements without an owner.
- Code not registered in the public framework contract.
- Features lacking negative tests.
- Tests using inappropriate owner/superuser privileges.
- Missing integration or failure coverage.
- Capabilities declared but not enforced.
- Incorrectly deferred work.
- Missing evidence.
- Duplicate implementation paths.
- Forgotten compatibility and migration obligations.
- Container creation paths outside the lifecycle contract.
- Unapproved publication or merge assumptions.

Do not silently revise the V3 scope to match the current implementation.

---

## 16. Required deliverable — V3 Roadmap Status and Gap Assessment

Create one new report:

`plans/prompt82/v3-roadmap-status-assessment.md`

Before creating it, check whether a report with that name already exists. Never overwrite an existing report or prior assessment.

The report must contain:

### 1. Executive summary

State:
- Overall V3 completion posture.
- Current workstream.
- Whether G2 is complete.
- Whether an integrated-G2 review is due now or later.
- Current principal risks and structural blockers.
- Whether development can safely continue.

### 2. Verified repository baseline

Include:
- Worktree, branch, HEAD.
- Remote branch and SHA.
- Local-only commit range.
- Worktree cleanliness.
- Canonical tracker locations.
- Existing review checkpoint status.

### 3. Architecture and governance summary

Explain the governing two-role model, domain boundary, Effects, Kernel, API v3, Capability System, infrastructure decisions, and autonomous development mandate.

### 4. G0–G6 completion matrix

For every card, show:

| Workstream/card | V3 requirement | Status | Evidence/commit | Tests | Dependencies | Remaining work |
|---|---|---|---|---|---|---|

Do not omit cards because they are not yet started.

### 5. Capability System assessment

Separate Layer 1, Layer 2 and Layer 3. Show coverage of all eight catalog areas and identify incomplete descriptor, authorization, lifecycle, conformance or documentation requirements.

### 6. Twelve-factor coverage matrix

Show all twelve factors with:
- V3 requirement.
- Current implementation.
- Enforcement layer.
- Owning card/workstream.
- Evidence.
- Remaining gap.

Preserve the existing ownership matrix. Do not declare all twelve complete because Factors IV, VIII and XI have scoped work finished.

### 7. API v3 and coding-agent enforcement assessment

Assess typed SDK, Skills, static rules, admission, derived contracts, manifest, immutable snapshots, runtime policy and conformance.

Identify any gap where an agent could bypass the supported authoring path.

### 8. Security and durability assessment

Assess:
- Role separation.
- Principal and tenant.
- Grant and credential authority.
- Connector custody.
- Effects.
- Dispatch and reconciliation.
- Idempotency and fencing.
- Budget and spend.
- RLS and database privileges.
- Failure and recovery.
- Receipts and audit.

Separate implemented safeguards, tested guarantees, observations and outstanding risks.

### 9. Developer experience and container lifecycle

Assess:
- Taskfile-first workflow.
- Setup and zero-CLI expectations.
- Skills and scaffolding.
- Diagnostics.
- Local PG18 lifecycle.
- Container ownership and reaping.
- Conformance and countcheck discipline.
- Documentation consistency.

### 10. Dependency graph

Provide the remaining dependency graph from the current state through G6.

Identify critical paths, parallelizable cards and prerequisites.

### 11. Risk register

For each finding:
- Unique ID.
- Severity.
- Description.
- Concrete source/evidence.
- Affected V3 card.
- Required action.
- Whether work can continue.
- Whether owner intervention is required.

Do not elevate theoretical concerns to blockers.

### 12. Adversarial-review schedule

Identify:
- Reviews already passed.
- Reviews still mandatory.
- Whether an additional focused review is justified.
- Exact implementation range each review must cover.
- Required tests and security boundaries.

Do not schedule redundant reviews.

### 13. Git publication and merge readiness

Show:
- Last verified published SHA.
- Current local-only range.
- Whether every commit in that range has passed the required review.
- Push eligibility.
- Expected next push checkpoint.
- Integrated-G2 merge eligibility criteria.
- Explicit owner-controlled actions still required.

Do not push, merge or modify remote state.

### 14. Recommended next actions

Provide the next five to ten implementation actions in dependency order.

Clearly distinguish:
- Immediate work.
- Parallelizable work.
- Review gates.
- Owner-only actions.

### 15. Confidence and unverifiable items

List everything you could not verify and why.

Never fill gaps with assumptions.

---

## 17. Critical assessment rules

- Trust repository source, tests, commit ancestry and reproducible evidence over milestone summaries.
- Preserve completed work; do not reopen accepted findings without new evidence.
- Report a completed slice as a slice.
- Preserve historical review verdicts and evidence.
- Do not modify the tracker.
- Do not implement missing features.
- Do not push, merge, create tags, deploy, or mutate live infrastructure.
- Do not run unnecessary full test suites.
- Do not create test containers.
- Do not introduce new architecture.
- Do not ask the owner questions that can be answered by repository inspection.

If you find a real structural blocker, describe it precisely, but do not attempt to fix it during the assessment.

---

## 18. Final recommendation

Finish with one decisive recommendation:

1. CONTINUE IMPLEMENTATION — the next approved V3 cards are unblocked and no new review is due yet.
2. REQUIRE FOCUSED ADVERSARIAL REVIEW — a critical boundary has been reached.
3. STOP FOR STRUCTURAL BLOCKER — continuing would compromise an approved invariant.
4. OWNER ACTION REQUIRED — a specific privileged or reserved decision is needed.

Explain why and identify the exact next action.

The goal is to leave the project with a reliable, evidence-based map from its actual current HEAD to complete V3 delivery.

**Do not turn this into a new project-planning exercise. The V3 plan already exists and is approved. Your job is to discover what remains, verify nothing has slipped through the cracks, and make the next execution decision unambiguous.**