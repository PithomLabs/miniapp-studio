# Miniapp Studio v0.2.0 — New Coding Agent Handoff and G2-02 Execution Brief

## 1. Your role and operating instructions

You are taking over an existing, active implementation of **Miniapp Studio v0.2.0**. You are a new coding agent and must assume that you have no access to the previous agent’s conversation, private reasoning, or unstated decisions.

This document is your initial project briefing. The repository, governing implementation plan, architecture decisions, ADRs, source code, tests, and committed evidence remain authoritative. This briefing provides orientation and explicit operating constraints; it does not replace verification against the repository.

Act as a senior Go framework engineer and implementation owner.

Your job is to:
1. Establish the actual repository state and recover the project’s governing contracts.
2. Preserve completed work and its evidence.
3. Record and address the bounded findings from the latest adversarial review.
4. Design the next implementation workstream, **G2-02**, without prematurely implementing it.
5. Leave a reviewable, evidence-backed handoff for the next workstream.

Operate autonomously within the approved scope. Do not ask the owner to approve routine implementation details already covered by the governing plan. Escalate only when a real architectural conflict, missing owner decision, credential requirement, live-infrastructure action, destructive operation, or scope change makes progress unsafe or impossible.

The owner retains authority over:
- Architecture and scope changes.
- Credentials, grants, and live infrastructure access.
- Destructive operations.
- Merges, releases, and other expressly owner-controlled actions.
- Decisions explicitly reserved for owner approval in the implementation plan.

Do not expand the project into a hosted control plane, hosted coding-agent platform, Builder, or another product category.

**Do not perform an endless review cycle.** The project’s agreed review cadence is focused reviews at meaningful boundaries, with the next full integration-level adversarial review after G3. Reopen completed findings only when new evidence demonstrates a genuine structural issue.

---

## 2. Project identity and product boundary

Miniapp Studio is a **framework-only Go project** for building and operating domain-agnostic Miniapp software.

It is not:
- A hosted application control plane.
- A hosted coding-agent environment.
- A general-purpose workflow SaaS.
- A business-specific CRM, payroll, booking, or automation product.
- A multi-cloud infrastructure abstraction.
- A new business-domain logic framework.

The framework supplies reusable runtime, authorization, durability, execution, infrastructure, observability, developer-experience, and enforcement mechanisms. The Miniapp application owns its own domain concepts, data, business rules, and business outcomes.

The governing domain-agnostic filter is **ADR-0017**. Apply it to every proposed abstraction: generic framework responsibility belongs in Studio; business-specific behavior belongs in the Miniapp.

### Locked infrastructure decisions

- Fly.io is the exclusive PaaS/compute platform.
- Neon Postgres is the only deployed database platform.
- Local development requires Docker PostgreSQL 18.
- PostgreSQL 19 is deferred and is not a v0.2.0 image, CI, test-matrix, or release requirement.
- Fly Managed Postgres is prohibited.
- Database connections use `sslmode=verify-full`.
- `dbenv.Pool` is the required pool construction path.
- Endpoint/provenance validation must happen before Store access.
- Fly Machines run durable Role 2b and UI/Edge workloads.
- Fly Sprites run bounded Role 2a workloads.
- Do not introduce AWS, GCP, Azure, or a multi-cloud abstraction.
- Do not assume a Fly product capability exists without verifying the relevant adapter and supported API surface.

The owner-approved PG18-only decision supersedes older planning language that referred to PG19. A versioned amendment to the charter is required before G6 release acceptance. Do not silently rewrite historical charter material or present the amendment as owner-approved before that approval occurs.

---

## 3. The two-role architecture is mandatory

Miniapp Studio has exactly two numbered Miniapp application roles.

### Role 2a — bounded conversational-agent runtime

Role 2a is the deployed agent runtime, normally running in a dedicated persistent Fly Sprite for an application/trust boundary.

It may:
- Interpret customer language.
- Reason within a bounded turn loop.
- Use an approved model connector.
- Invoke explicitly declared and permitted tools.
- Read only information exposed through authorized Core APIs.
- Produce proposals and requests for deterministic execution.

It must not:
- Access the authoritative database directly.
- Hold database handles.
- Read or own authoritative business state.
- Mint or grant its own authority.
- Hold broad provider credentials.
- Authorize consequential external effects.
- Bypass Core APIs to access Role 2b internals.
- Turn a proposal into an authorized action merely because the model requested it.

Role 2a is non-authoritative. It must remain safe under suspend/wake, process restart, duplicated callbacks, and other expected Sprite lifecycle events.

### Role 2b — deterministic durable Core

Role 2b is the authoritative Core, normally deployed on a Fly Machine and backed by Neon Postgres.

It owns:
- Authoritative Miniapp state.
- Persistence and transaction boundaries.
- Authentication and authorization decisions.
- Grants and credential-broker authority.
- Provider Connections.
- Durable Effects.
- Dispatch certainty and reconciliation.
- Idempotency and deduplication.
- Generation fencing.
- Durable budgets and execution constraints.
- Authoritative receipts and business-outcome readback.

Role 2b must independently validate authorization and policy before executing consequential operations. A request from Role 2a is a request, not an authorization decision.

### UI/Edge

UI/Edge is a presentation and ingress boundary. It is not a third numbered application role.

It must:
- Communicate with Core through supported APIs.
- Avoid direct database access.
- Avoid holding business-effect authority.
- Avoid minting grants or bypassing Core authorization.

Do not grant `ui-edge` authority merely to make admission or configuration tests convenient.

### Code ownership

The package ownership boundary is:

| Code area | Responsibility |
|---|---|
| `distance/agent/` | Role 2a |
| `distance/core/` | Role 2b |
| `distance/db/` | Role 2b persistence |
| `distance/core/runtime/v1/` | Shared, authority-free versioned contract |
| `distance/ui/` | UI/Edge |

Do not move Core authority into the agent process. Do not import database, Store, or `pgx` packages into Role 2a production code.

No Miniapp application should import Studio private packages. Miniapps consume versioned public APIs.

---

## 4. Consequential execution and Effects

The Core is the only authority for consequential operations.

The architecture must preserve these rules:

1. Role 2a may propose an operation but cannot authorize it.
2. Role 2b must independently check the trusted principal, tenant, policy, grants, target, budgets, and operation identity.
3. An authorized consequential operation must enter the existing durable Effect protocol.
4. The Effect protocol is the sole authority for durable external dispatch.
5. Never add a second workflow, dispatch, retry, or durable-effect engine.
6. An uncertain external outcome must be reconciled, not blindly redispatched.
7. Do not promise exactly-once transport. The system must instead preserve at-most-one authoritative business effect through durable identity, deduplication, fencing, and reconciliation.
8. Generation and fencing authority remain Core-owned.
9. Provider adapters must not become independent authorization authorities.
10. Durable Effect records and receipts must support inspection and recovery.

The existing Effect protocol is not optional for operations that are asynchronous, externally dispatched, consequential, or uncertain.

Safe synchronous operations may remain synchronous when they do not need durable dispatch or uncertainty handling.

---

## 5. Kernel and framework constraints

The Kernel contract is frozen at K1–K8.

The eight existing primitives cover:
- Identity.
- Tenant.
- Authorization.
- Audit.
- Journal.
- Idempotency.
- Retry.
- Receipts.

There is no K9. Do not add a ninth Kernel primitive or a second canonical Postgres adapter.

The Kernel package boundary is intentionally narrow:
- Standard library.
- `pgx`.
- Canonical adapter at `kernel/pgstore` for the established primitives.
- `kerneltest` conformance.

Respect the root `AGENTS.md` governance and the Kernel export/import freeze rules.

The framework is framework-agnostic at the business-domain level, but the infrastructure decisions listed in this handoff remain locked. Do not reinterpret “framework-agnostic” as permission to add arbitrary infrastructure providers or duplicate canonical implementations.

---

## 6. Governing implementation plan

The authoritative implementation baseline is:

**Miniapp Studio v0.2.0 Implementation Plan V3**

Expected file:
`miniapp-studio-v0.2.0-implementation-plan-v3.md`

V3 supersedes V2 as the active implementation baseline. V1 and V2 remain historical records; do not rewrite or delete them.

Before making changes:
1. Locate the canonical V3 plan in the repository.
2. Read its scope, architecture, G0–G6 workstream definitions, acceptance requirements, test matrix, release boundary, Capability System sections, Growth Gate, and coding-agent enforcement section.
3. Read relevant ADRs, especially ADR-0017 and the Kernel governance.
4. Read the root and nested `AGENTS.md` files.
5. Inspect the current Taskfiles and test conventions.
6. Compare the tracker and evidence files with actual source code and commit history.

Do not rely on this briefing as proof that a card is currently complete. Verify the current tree and evidence.

### Workstream map

The V3 plan defines G0–G6. The relevant workstreams include:

- **G0:** scope, governance, instruction reconciliation, PG18-only charter amendment, and Capability preservation.
- **G1:** foundational runtime and contract work, including dispatch certainty, River seam, identity, fencing/budgets, API v3 and related framework contracts.
- **G2:** configuration, credential custody, authorization, broker/Connector integration, Capability enforcement and execution foundations.
- **G3:** policy, Skills, admission, provenance, conformance, framework manifest, drift checks, and agent-enforcement gates.
- **G4:** Fly lifecycle, target binding, Role 2a Sprite and Role 2b Machine operation, update/drain/teardown, and role-manifest integration.
- **G5:** PostgreSQL 18 lane, documentation, downstream proposal, final contract alignment and freeze.
- **G6:** release-candidate and release gates, including owner-controlled hosted Neon/Fly operations and final owner release.

Do not work ahead in ways that bypass dependencies. The current assigned task is to establish the G2-02 design boundary, not to begin all of G2 or G3.

---

## 7. API v3 and coding-agent enforcement

API v3 is the mandatory Miniapp business-code authoring boundary.

The public SDK includes typed operations such as:
- Query.
- Command.
- Job.
- Batch.
- Flow.

The SDK contract includes fields and concepts such as:
- Permission.
- LogicalKey.
- KeyedBy.
- Uses.
- Version.

The supported SDK interfaces and their sealed contexts must remain the preferred authoring route.

The admission system uses import-aware AST extraction and static rules. The current implementation includes:
- `admit/v3register.go`
- `admit/v3rules.go`
- `admit/derived.go`
- `admit/verify.go`
- `admit/policy.go`

The known static rule set includes checks for permission, logical keys, versioning, Capability references, operation/site Uses, provider restrictions, batch sources, signals, Flow handlers, class manifests, and registration.

Do not overclaim what static analysis can prove. The enforcement model has four complementary layers:

1. **Guidance:** Skills and instructions tell agents how to use the framework.
2. **Typed/static:** supported APIs make incorrect use difficult or statically detectable.
3. **Artifact/admission:** source, manifests, digests, and immutable snapshots are checked before acceptance.
4. **Runtime/infrastructure:** actual principal, grant, target, budget, effect, fencing, and lifecycle authority are checked at execution time.

The framework follows a Rust-inspired principle: make supported correct behavior easy and unsupported behavior difficult to express, detect, reject, or contain. Go cannot statically prevent every unsafe action in arbitrary user code. Do not pretend that it can.

Skills are guidance and discovery metadata, not the security boundary. Missing framework functionality must be raised through the Framework Growth Gate instead of invented by an agent.

The API v3 contract, framework Capability catalog, SDK `CapabilityRef`, and `spec/primitives.go` primitive-kind registry are distinct concepts. Do not merge them into one ambiguous registry or introduce a competing source of truth.

---

## 8. The Capability System is a first-class v0.2.0 deliverable

The Capability System has three distinct layers.

### Layer 1 — framework-managed lifecycle

The framework composes the common in-process application lifecycle, including:
- Configuration and validation.
- Pool construction and close.
- Readiness and health.
- Telemetry.
- Process lifecycle.
- Graceful shutdown.
- River worker startup, drain, and stop.
- Explicit administrative migration tooling.

This does not imply a hosted service, sidecar, daemon, remote control plane, hidden network dependency, or implicit grant.

### Layer 2 — typed Capabilities

A Capability is a discoverable, versioned, typed, governed operation requested through public APIs.

A Capability is not merely:
- A package import.
- A string constant.
- A permission.
- A raw provider client.
- An arbitrary function pointer.
- A statement that something is allowed.

Its descriptor must make the operation’s identity, version, purpose, typed inputs and outputs, role restrictions, required grants, effect classification, supported targets/profiles, lifecycle, deadlines, cancellation, cleanup, outcomes, reconciliation behavior, policy bindings, observability, tests, owner, and compatibility contract discoverable.

Declaring a Capability does not authorize it.

### Layer 3 — Durable Effects

The existing Effect protocol remains the sole authority for durable, consequential, uncertain, and externally dispatched operations.

Layer 2 Capabilities that require durable external execution must use that existing protocol. Do not create another dispatch or workflow system.

### Catalog

The primary Capability catalog has eight areas:

1. Foundation.
2. Database.
3. Background execution.
4. Security.
5. Infrastructure.
6. Execution.
7. Observability.
8. Developer Experience.

Dapr mapping may be supplementary. It must not become a competing catalog.

### Capability governance

Additions and removals must follow the controlled lifecycle in V3:
- Establish the generic framework need.
- Search existing mechanisms first.
- Classify the requested operation into the correct layer.
- Define a typed public contract and descriptor.
- Implement one canonical path.
- Enforce the relevant EX/LC controls.
- Add positive, negative, race, failure, and conformance tests.
- Update Skills, documentation, scaffolding, diagnostics, and the catalog.
- Record compatibility and evidence.

Removal requires caller/importer inventory, migration, grant revocation, cleanup, and negative rejection tests.

Do not add an isolated or dynamically loaded plugin system without a demonstrated need and security proof.

---

## 9. Verified baseline from the latest scoped adversarial review

The latest review examined G2-01 Factor III and the G1 F1–F10 remediation set.

Review identity recorded in the report:
- Repository: `PithomLabs/miniapp-studio`
- Worktree: `/home/chaschel/Documents/go/worktrees/studio-v02-impl`
- Branch: `vision/v02-impl`
- HEAD at review time: `2e93eb1715ff3d54548a32a1f3a0225b2c681207`
- The review reported no source modifications in its review worktree.
- Commits verified in the relevant implementation sequence:
  - `8666cea`
  - `0b72fed`
  - `b521485`
  - `abe25b5`
  - `2e93eb1`
  - `690044f`

These are historical review facts, not proof of your current checkout. Verify the current branch, HEAD, worktree, and commit ancestry before you act.

### Latest review verdict

**PASS WITH REMEDIATIONS — G2-02 may proceed.**

The reviewer concluded:
- The canonical strict Factor III path is substantively implemented and tested.
- F2–F10 were genuinely closed as specified.
- F1 still has a bounded remediation.
- G2-02 design may proceed.
- The remaining remediation items are not an architectural blocker.
- Some findings must be resolved before specific G2-02 implementation work depends on them.
- The next full integration-level adversarial review belongs after G3, not immediately.

Do not interpret this verdict as “all G2-01 work is fully closed.” Preserve the distinction between completed work, bounded remediation, and deferred dependencies.

### G2-01 Factor III state

The implementation covers strict versioned configuration specifications, naming rules, precedence, typed fields, typed getters, unknown-key checks, provenance, Reload allowlists, downgrade protections, role checking, cross-field validation, and admission checks.

Important limitations identified by review:

- The strict `LoadSpec` / `LoadEnvSpec` path is the intended Factor III path.
- Legacy `Load` / `LoadEnv` can bypass important strict validation and must not be treated as Factor III-compliant.
- Secret error messages may expose plaintext values in typed-field validation failures.
- The current `Snapshot.Ref()` behavior returns the raw environment value; it is not an opaque broker reference.
- The current secret-reference implementation therefore must not be confused with a broker-owned opaque credential reference.
- `CheckRole(Role2a)` rejects authority fields, but `ui-edge` currently passes authority fields and needs correction before role-manifest binding.
- Role-sensitive admission is a declared G4 dependency because the required production role manifest is not yet available.
- Provenance digest encoding has a delimiter-ambiguity observation.
- Rotation is currently a contract/expectation in this configuration layer; actual rotation execution is assigned to later broker/Connector work.
- The strict safe configuration path must use the complete allowed-key set; do not use an empty key set where that disables unknown-key rejection.

The review also noted that a format regular expression may be unanchored unless its author explicitly anchors it.

### F1–F10 state

- **F1:** Reconciliation logic exists, but a Dispatching/ATTEMPTING or UNKNOWN hold case maps to a Dispatching self-transition that is not currently allowed by the CAS transition allowlist. This is R-05 below.
- **F2:** Legal CAS transition allowlist verified.
- **F3:** Sweep disposition split verified.
- **F4:** River alias constructor gate verified, with documented static-scan limits.
- **F5:** Site-string identity checks verified for the covered verb arguments and fixtures, with documented function-value alias limits.
- **F6:** Kernel root freeze verified.
- **F7:** SDK package enumeration gate verified.
- **F8:** Kernel import pin wired into CI and verified statically.
- **F9:** Catalogue-lock check verified, though not independently wired as a CI task in the reviewed state.
- **F10:** Host bind checks verified for the covered binding functions and operation-version floor.

Do not reopen F2–F10 merely because the review documented known static-analysis limits. Reopen only if new evidence demonstrates an actual bypass or contract failure.

---

## 10. Open review findings and required dispositions

The following findings are the immediate handoff. Confirm whether they have already been addressed since the reviewed HEAD before making changes. Do not duplicate fixes.

### R-01 — Secret validation error leakage

**Severity:** Security remediation.

The review found that `t1/config/typed.go` validation errors can echo supplied values using formatted output. This affects checks such as bool, integer, port, duration, URL, enum, and format validation.

The validation occurs before the Secret split in both configuration loading and Reload paths. As a result, an invalid typed Secret field can expose its plaintext value in an error.

Required remediation:
- Secret-field validation errors must not contain the supplied value.
- Prefer field-name-only or otherwise safely redacted diagnostics.
- Preserve useful non-secret diagnostics for ordinary fields.
- Add a negative test proving the secret value is absent from the returned error.
- Cover both initial load and Reload where applicable.

**Dependency:** This must land before G2-02 implementation begins relying on typed Secret configuration fields.

### R-02 — Legacy configuration loader bypass

The legacy `Load` / `LoadEnv` route uses a non-strict path and bypasses parts of Factor III validation, including secret-default, naming, duplicate/reserved-key, unknown-key, type/bounds/format, downgrade, and cross-field checks.

Required disposition:
- Decide whether the legacy functions are compatibility-only shims to be deprecated and forbidden for Miniapp production use, or whether they should be brought into the strict contract.
- Verify actual callers first.
- Record the decision in source documentation, admission rules, tracker, and/or migration plan as appropriate.
- Do not let G2-02 use the legacy loaders.
- Preserve compatibility deliberately; do not silently remove public APIs.

This finding does not block G2-02 design.

### R-03 — UI/Edge role authority acceptance

`CheckRole` currently permits authority fields for `ui-edge`, even though UI/Edge is non-authoritative. The empty-role compatibility case also needs explicit treatment.

Required remediation:
- Ensure UI/Edge cannot declare Role 2a or other authority fields.
- Add tests for the rejected configurations.
- Preserve intended legacy behavior only if explicitly justified and documented.
- Integrate with role-manifest binding when the G4 role source becomes available.

This should be completed before G4 role binding. Do not invent an admission role field before the authoritative role-manifest design exists.

### R-04 — Provenance digest delimiter ambiguity

The provenance digest currently encodes key/value pairs using delimiter-based text. Newline or delimiter content in values could make different inputs serialize ambiguously.

This is low priority. Prefer an unambiguous canonical encoding, such as length-prefixing or an equivalent stable encoding, when it can be addressed without unnecessary scope expansion. Add collision-oriented tests if fixed.

Do not let this distract from the security and reconciliation findings.

### R-05 — Dispatching self-transition missing from CAS allowlist

**Severity:** Bounded remediation required before reconciler callers are wired.

The `ReconcileDispatch` path can identify an ATTEMPTING or UNKNOWN state where redispatch is unsafe and the correct behavior is to hold the operation.

The current mapping attempts a Dispatching-to-Dispatching hold transition, but the legal CAS allowlist does not permit that self-transition. As a result, the intended hold path can fail with an illegal transition rather than persist the hold decision.

Required remediation:
- Verify the current reconciliation state machine.
- Add the narrowly justified Dispatching-to-Dispatching hold transition if it remains the correct contract.
- Add a focused test for Dispatching + ATTEMPTING.
- Add the analogous UNKNOWN test where appropriate.
- Add the relevant PG18 DB integration leg.
- Preserve the no-blind-redispatch guarantee.
- Do not weaken other transition constraints.

**Dependency:** Fix this before wiring production `ReconcileDispatch` callers or claiming automatic reconciliation is available.

### R-06 — Snapshot has no redacting formatter

The current Snapshot does not have a redacting `String()` / `GoString()` / JSON representation. Formatting it using `%v` or `%+v` may expose its internal secret-reference map.

Required remediation:
- Add a safe redacting formatter based on the canonical redacted representation.
- Ensure common formatting paths do not expose stored secret values.
- Add negative formatting tests for the secret value.
- Inspect whether any JSON logging or debug representation is separately exposed.
- Do not introduce a formatter that accidentally reveals the raw `Ref()` result.

This should land before broad typed-secret integration.

### O-01 — `Ref()` is not an opaque broker reference

This is a key integration warning.

The review established that the current configuration `Snapshot.Ref()` returns the raw environment value. It does not return an opaque identifier understood by the credential broker.

The existing broker Mint implementation was reported to resolve refresh tokens from its own broker database using inputs such as tenant, provider, capability, and intent hash. The configuration reference path is not currently part of that resolution path.

Therefore:
- Do not treat `Snapshot.Ref()` as a broker reference.
- Do not send it to the broker under the assumption that it is an opaque identifier.
- Do not log it, serialize it into evidence, or include it in diagnostics.
- Do not give it to Role 2a.
- Do not claim credential isolation merely because callers use a method named `Ref()`.
- Inspect the actual current Mint and credential lookup implementation before designing its caller.
- Explicitly document the distinction between configuration secrets and broker-managed provider credentials.

If the current code has changed, establish that from source and tests. Do not rely only on names or old comments.

### O-02 — Empty strict allowed-key set

The review observed that a strict configuration load with a nil/empty allowed-key set can disable unknown-key rejection. The safe environment loader constructs keys from the environment, but callers must use the intended strict path and full key set.

G2-02 must not rely on a weakened strict-load invocation.

### O-03 — Static scanning limits

Known limitations include:
- Function-value aliases.
- Backtick import-path forms.
- Explicit scanner escape annotations such as `admit:allow`.

These limits are not automatically structural blockers. The later G3-07 work should assess the branded-site or equivalent enforcement boundary. Do not claim AST scans prove arbitrary Go code safe.

### O-04 — Delimiter collision

See R-04. Keep it tracked and address it proportionately.

### O-05 — Missing `APP_SCHEMA_VERSION`

The review observed that an absent `APP_SCHEMA_VERSION` may leave a legacy path available. Launchers must project the intended version consistently, with enforcement completed at the appropriate G4/G6 boundary.

### Deferred dependencies

**D-01 — Role-sensitive admission:** depends on the actual G4 role manifest. Do not fabricate a role field in the admission contract before that decision.

**D-02 — Production reconciliation wiring:** the `ReconcileDispatch` implementation has no production caller in the reviewed state. G2-02 must not claim that automatic dispatch reconciliation exists. Production wiring is dependent on the relevant later work, and R-05 must be fixed first.

**D-03 — Credential rotation execution:** the configuration layer documents the rotation contract, but execution belongs to the broker/Connector work in G2-02/G2-06. Do not claim rotation is complete merely because configuration Reload supports a contract.

---

## 11. Your immediate workstream: G2-02

The next assigned workstream is **G2-02 — Mint-caller design and Role 2b Effect-boundary wiring**.

At this stage, your task is to produce a rigorous, implementation-ready design and dependency map. **Do not start the G2-02 implementation itself.**

The purpose is to define how an authorized Role 2b caller obtains broker-managed credential authority for an operation that is already being evaluated at the appropriate Core boundary.

Use the established **C4 principal × credential × target** model, but first locate its canonical source in the repository and verify its exact semantics. Do not invent a new C4 definition or quietly alter its meaning.

### Design boundary

The design must make clear:

- Who the trusted caller is.
- Where its principal identity comes from.
- How tenant identity is established and checked.
- How credential identity is selected.
- How provider and capability are bound to that credential.
- How the target is identified and validated.
- How grants are checked.
- What the Role 2b Effect boundary authorizes.
- What is persisted before external execution.
- What is resolved from broker-owned credential storage.
- How the credential is exposed to the provider adapter without leaking it to Role 2a.
- How the operation uses the existing Effect protocol.
- What happens when execution succeeds, fails, times out, or returns an uncertain result.
- How reconciliation and idempotency work.
- How the operation is audited.
- How rotation and revocation affect new and in-flight operations.

### Role 2b caller

The Mint caller must be placed at the appropriate Role 2b authority boundary. A Role 2a agent must never:
- Call Mint directly.
- Receive raw provider credentials.
- Receive a broker credential handle that grants authority beyond its intended role.
- Choose its own grant or target.
- Mint or expand its own authority.

Role 2a may request an operation using an approved API v3 contract. Core decides whether the request is authorized and, where appropriate, uses the broker as part of the trusted execution path.

### Principal × credential × target

Treat these as distinct authorization dimensions:

- **Principal:** the trusted identity acting through the Core boundary.
- **Credential:** the specific broker-managed credential/Connection being considered.
- **Target:** the resource or destination against which the operation is intended to act.

The design must prevent accidental substitution between these dimensions. A credential that is valid for one provider, tenant, capability, or target must not silently authorize another combination.

Determine the exact binding and validation requirements from existing contracts and code. Explain which checks are admission-time, which are runtime checks, and which must be repeated immediately before a consequential effect.

### Credential custody

The broker must remain the credential authority.

Inspect the actual broker implementation and determine:
- Which records are authoritative for Connections and credentials.
- How the credential is selected.
- How refresh tokens and access tokens are resolved.
- How scopes and grants are validated.
- How raw tokens are held and passed to adapters.
- How credential material is kept out of logs, agent responses, evidence, and persistent effect payloads.
- What is retained for audit without retaining unnecessary secret material.

Do not confuse configuration secret loading with broker credential resolution.

The application owns its database and tenant data. Framework packages may provide typed store logic, schemas, migration mechanisms, and interfaces, but there must not be a hidden central Studio database or hosted credential service.

The framework must operate using injected application-owned database resources, respecting the established `dbenv.Pool` and Neon/Postgres constraints.

### Effect boundary

Consequential execution must flow through the existing Role 2b Effect protocol.

The design must explain:
- The exact point where authorization occurs.
- How the Effect logical identity is formed.
- How duplicate requests are handled.
- How dispatch certainty is recorded.
- How provider calls are associated with the durable Effect.
- How generation fencing prevents stale execution.
- How budget and cancellation rules are applied.
- What constitutes a definite failure versus an uncertain outcome.
- What reconciliation does and does not guarantee.
- How an operator or later reconciliation process can resolve an uncertain operation without blindly repeating it.

Do not design a second broker dispatch engine or another generic workflow runtime.

### Rotation and revocation

Identify how rotation/revocation should affect:
- New Mint requests.
- Existing leases or credential material.
- In-flight Effects.
- Provider refresh operations.
- Retry and reconciliation.
- Audit records and diagnostic outcomes.

Be precise about which of these are G2-02 design decisions and which are later implementation dependencies, particularly G2-06.

Do not claim the configuration layer already performs broker rotation.

---

## 12. G2-02 design deliverables

Produce a design package that another coding agent can implement without needing this conversation.

Use the repository’s existing planning and evidence conventions. Before choosing file names, inspect the current G2 plan and tracker so you do not create duplicate or conflicting artifacts.

The design package must include:

### A. Current-state source audit

Trace the actual current code paths for:
- Role 2b trusted identity/principal.
- Broker Mint entry point.
- Credential and Connection storage.
- Grant validation.
- Connector/provider selection.
- Provider credential custody.
- Existing Effect creation and execution.
- Tenant and target validation.
- Logging and audit.
- Configuration Secret handling.

Cite concrete package/file/function names and call sites. Distinguish verified behavior from intended behavior and gaps.

### B. Trust-boundary and sequence design

Provide an explicit sequence showing:

1. Incoming request or API v3 operation.
2. Role 2b principal and tenant resolution.
3. Request/target validation.
4. Grant and policy authorization.
5. Effect identity and durable record creation.
6. Broker credential resolution/Mint.
7. Provider adapter invocation.
8. Outcome persistence.
9. Receipt and audit.
10. Reconciliation for ambiguous outcomes.

Mark every trust-boundary crossing. Explicitly show that Role 2a never receives raw credential material or Mint authority.

### C. Typed interface proposal

Specify the narrow public/internal interfaces required for:
- Trusted Role 2b Mint caller.
- Broker input and result.
- Credential/Connection identity.
- Principal and target binding.
- Grant/policy evaluation.
- Effect association.
- Provider adapter custody.
- Safe outcomes and errors.

Use existing project naming conventions and types where possible. Do not add interfaces just to create abstraction layers. Show ownership and package location for each proposed type.

Clearly distinguish:
- Public API.
- Internal Role 2b interface.
- Broker interface.
- Store interface.
- Provider adapter interface.

Do not expose private Studio internals to Miniapp applications.

### D. Persistence and transaction boundaries

Define:
- Which records are application-owned.
- Which records are broker-owned.
- Which records represent grants/Connections/credentials.
- Which records represent Effects and dispatch attempts.
- Which references may be persisted.
- Which values must never be persisted.
- Transaction boundaries and ordering.
- Uniqueness/idempotency requirements.
- Concurrency and fencing expectations.

Do not include raw credentials in Effect payloads, audit records, receipts, evidence, or logs.

If a single database transaction cannot cover broker state and an external provider call, explicitly describe the durable state transitions and recovery strategy. Do not imply distributed atomicity where none exists.

### E. Authorization matrix

Create a decision table covering at minimum:

- Role 2a requesting an operation.
- Role 2a attempting direct Mint.
- Role 2b with no grant.
- Role 2b with an expired or revoked grant.
- Credential belonging to a different tenant.
- Credential for the wrong provider.
- Credential lacking the required capability/scope.
- Wrong or unauthorized target.
- Valid principal, credential, grant, and target.
- Revoked credential during an in-flight Effect.
- Stale generation/fenced caller.
- Missing or ambiguous provider outcome.

For each case, show the expected decision, enforcement point, persisted evidence, and whether a provider call is permitted.

### F. Failure and uncertainty matrix

Define behavior for:
- Mint failure.
- Missing Connection.
- Missing credential.
- Invalid or revoked grant.
- Provider authentication failure.
- Provider rate limit.
- Provider timeout before dispatch certainty is known.
- Timeout after a request may have reached the provider.
- Duplicate worker.
- Stale generation.
- Worker cancellation.
- Process restart.
- Sprite suspend/wake.
- Neon transaction failure.
- Unknown provider outcome.
- Credential rotation during execution.

Every failure outcome must have a clear retry/reconciliation classification. Unknown must not mean “retry immediately.”

### G. Test plan

Specify positive, negative, concurrent, race, failure-injection, and conformance tests.

At minimum cover:
- Correct principal × credential × target binding.
- Wrong tenant.
- Wrong provider.
- Wrong target.
- Missing/revoked grant.
- Role 2a direct Mint rejection.
- Role 2a never receives raw secret material.
- Duplicate requests and idempotency.
- Concurrent Mint and revocation.
- Rotation and in-flight effects.
- Fencing and stale generations.
- Provider timeout with ambiguous outcome.
- No blind redispatch of UNKNOWN.
- Redacted logs, errors, snapshots, and receipts.
- Effect recovery after process restart.
- PG18 persistence/concurrency integration cases.

Separate hermetic tests from PG18 integration tests and hosted Fly/Neon tests. Do not report tests as run unless they were actually run.

### H. G2 dependency and card breakdown

Map the work to the existing V3 cards. Keep G2-02 narrowly scoped and identify dependencies on:
- R-01 and R-06 before typed Secret integration.
- R-05 before any production reconciliation wiring.
- R-02 disposition.
- G2-03 grant-to-Connector checks and grant split.
- G2-04 ConnectorClient custody/token minimization.
- G2-05 broker residual guarantees.
- G2-06 Neon enforcement and rotation execution.
- G2-08 Capability authorization.
- G2-09 Capability execution adapters/lifecycle composition.
- G4 role manifest and role-sensitive admission.

Do not silently move later work into G2-02.

### I. Open questions and owner decisions

Separate:
- Decisions already locked by architecture.
- Engineering decisions you can make within the existing contract.
- Decisions that require an owner.
- Questions that can be resolved by source inspection.

Do not escalate a question merely because the old agent did not answer it. First inspect the code, V3 plan, ADRs, and evidence.

---

## 13. Bounded remediation execution

Before or alongside the G2-02 design, verify the status of R-01 through R-06. If any have already landed after the reviewed HEAD, record the commit and evidence rather than repeating the work.

Within this handoff, you may implement the following narrowly bounded fixes if they remain open and the current repository state confirms the finding:

**R-01:** prevent secret validation errors from echoing plaintext; add negative tests.

**R-06:** add a safe redacting Snapshot formatter; add negative formatting tests.

These two remediations must be completed before any G2-02 implementation depends on typed Secret configuration.

You may implement **R-05** only as the narrowly described legal Dispatching self-transition plus focused hermetic and PG18 tests. Do not wire production reconciliation callers as part of this task. The R-05 fix must preserve no-blind-redispatch semantics.

For **R-02**, make and document the compatibility/deprecation disposition after inspecting callers. Do not silently remove legacy APIs.

For **R-03**, record the required UI/Edge rejection and G4 integration dependency. You may implement the narrow CheckRole rejection if it is independently safe and does not invent the future role-manifest contract.

For **R-04**, make a proportionate decision. Do not allow this low-priority encoding observation to become a major redesign.

Every remediation must have:
- A narrowly scoped change.
- A regression test.
- Relevant focused tests.
- A brief evidence record.
- A tracker update.
- A commit only if consistent with repository conventions and the current branch’s rules.

Do not bundle unrelated changes. Do not claim a remediation is complete on the basis of a code edit alone.

---

## 14. Working rules and developer experience

The project prioritizes secure defaults and smooth developer experience.

### Taskfile-first

Taskfile is the canonical command interface.

- Inspect the existing root and submodule Taskfiles.
- Prefer existing tasks and add narrowly scoped tasks when justified.
- Do not require the owner to remember long sequences of raw CLI commands.
- Do not introduce a parallel shell-script orchestration system without a clear need.
- Preserve the existing owner workflow: ordinary work should not require CLI steps beyond pushing to GitHub and running an owner command when credentials or privileged access are missing.

### Testing discipline

Use the repository’s pinned tasks. Do not improvise different commands that avoid the intended checks.

Run focused tests for the changed packages and then the appropriate aggregate gates. Respect the environment constraints and record skipped integration tests honestly.

Where PG18 integration needs Docker or host permissions, first determine whether the environment permits it. Do not claim a database integration test passed if it was skipped or only inferred from a previous log.

### Repository hygiene

Before work:
- Inspect `git status`.
- Inspect branch and HEAD.
- Inspect recent commits.
- Identify generated files and evidence conventions.
- Establish whether another agent has already changed the relevant files.

Never:
- Reset or discard work you did not create.
- Overwrite another agent’s changes.
- Rewrite shared history.
- Change the canonical tracker without understanding its source-of-truth rules.
- Commit credentials, tokens, private environment values, or raw database URLs.

Keep evidence useful and concise. Do not generate giant logs when a focused result and reproducible command are sufficient.

### Static checks and security honesty

Use the correct distinction:
- Typed: unsupported states are difficult or impossible to express through supported typed interfaces.
- Detected: recognized patterns are rejected by static/admission analysis.
- Bounded: runtime, database, OS, or Fly infrastructure limits the blast radius.

Do not say that an AST rule proves arbitrary Go code safe. Do not say that Skills enforce security. Do not say that declaration equals authorization.

---

## 15. Required first actions

Perform these in order.

### Step 1 — Establish the current checkout

Report:
- Repository root.
- Current branch.
- HEAD SHA.
- Whether the reviewed commits are in the current history.
- `git status` and any dirty files.
- Whether the canonical tracker is in this worktree or elsewhere.
- Any evidence artifacts already present for R-01 through R-06.

Do not assume the worktree path or HEAD from the previous review is still current.

### Step 2 — Recover governing context

Read:
- V3 implementation plan.
- Root and relevant nested `AGENTS.md`.
- ADR-0017.
- Kernel governance and freeze rules.
- Relevant G2 plan/cards.
- Capability System contract.
- Existing broker, Connection, grant, Connector, Effect, and configuration code.
- The latest adversarial review report and prior remediation evidence, if available in the repository or supplied project files.

Create a concise source map that identifies the canonical implementation for every G2-02 concern.

### Step 3 — Verify findings against current code

For each R-01 through R-06:
- Confirm open, fixed, superseded, or not reproducible.
- Identify the exact source location.
- Identify any fix commit.
- Identify test and evidence status.
- Do not duplicate an existing fix.

For O-01, inspect the actual `Ref()` and broker Mint implementation. Confirm whether the prior review’s warning is still true.

### Step 4 — Complete prerequisite remediation

Address R-01 and R-06 before any typed-secret integration. Address R-05 before any production reconciliation wiring. Decide and document R-02. Keep R-03 linked to G4. Handle R-04 proportionately.

### Step 5 — Produce the G2-02 design

Complete the deliverables in Section 12. The design must be specific enough that a different coding agent can implement it without reopening architectural questions.

### Step 6 — Validate the design

Check that it:
- Preserves the two-role architecture.
- Keeps all authority in Role 2b.
- Uses the existing broker and Effect protocol.
- Keeps raw provider credentials away from Role 2a.
- Uses application-owned persistence.
- Uses the established C4 principal × credential × target model.
- Does not treat configuration `Ref()` as an opaque broker reference.
- Does not depend on automatic reconciliation before R-05 and its production wiring exist.
- Does not invent a new workflow engine, provider framework, or authorization registry.
- Respects G2-03 through G2-09 boundaries.
- Is consistent with the V3 plan and ADRs.

### Step 7 — Leave a review-ready handoff

Update the appropriate tracker and evidence artifacts. Summarize:
- What you verified.
- What changed and commit SHAs.
- Which remediations are closed and their test evidence.
- Which findings remain open and why.
- The G2-02 design files and their key decisions.
- Dependencies and the next implementation-ready card.
- Tests actually run and tests not run.
- Any owner-only actions, without asking the owner to do routine engineering work.

Do not implement G2-02 merely because its design is ready. Stop at the design/hand-off boundary unless a separate owner instruction authorizes implementation.

---

## 16. Acceptance criteria for this assignment

This handoff is complete only when all of the following are true:

1. You have established the actual current repository state rather than assuming the old review snapshot.
2. You have read and followed Implementation Plan V3.
3. You have verified the current status of every R-01–R-06 finding.
4. R-01 and R-06 are fixed and regression-tested before typed-secret integration, or their already-completed fixes are verified with commit/test evidence.
5. R-05 is fixed and tested before any production reconciliation caller is introduced; no such caller is added in this assignment.
6. R-02 has an explicit compatibility/deprecation disposition.
7. R-03 remains correctly connected to G4 role-manifest work.
8. The `Ref()` versus broker credential-reference mismatch is explicitly resolved in the design; no raw configuration value is treated as an opaque broker reference.
9. The G2-02 design describes principal, credential, target, grant, custody, Effect, failure, reconciliation, rotation, testing, and package ownership.
10. The design respects all locked architecture and infrastructure decisions.
11. The tracker and evidence reflect the verified state.
12. The final handoff is clear enough for another new coding agent to implement the next authorized card without depending on your conversation.

## 17. Final instruction

Be rigorous, but do not turn this into another broad architecture review.

The latest scoped adversarial review already concluded that G2-02 design may proceed. Preserve that decision. Address only the bounded findings that affect safe implementation, document the remaining dependencies, and produce a concrete G2-02 design.

Prefer a small, enforceable contract over a large collection of conventions. Prefer one canonical implementation path over parallel abstractions. Prefer typed interfaces, static/admission rejection where feasible, and runtime authority checks where necessary. Make unsafe behavior difficult to express, detectable when attempted, and bounded if it still occurs.

The goal is a secure framework with a smooth developer experience—not a framework that requires every coding agent to remember dozens of informal rules.