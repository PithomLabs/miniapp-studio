# Prompt: Adversarially Reviewed Next-Sprint Implementation Plan — Miniapp Studio

## Mission

Act as the principal architect and adversarial planning reviewer for Miniapp Studio.

Produce one authoritative, implementation-ready plan for the next sprint.

The goal is to simplify and optimize the existing codebase while building the essential capabilities needed to deliver durable, robust Miniapps.

This is not a feature-accumulation exercise.

**Your primary responsibility is to identify what the product genuinely needs, what already exists, what can be consolidated, and what should be deferred or removed.**

The five supplied documents are design proposals and discussion records:

1. `architecture(4).md`
2. `deepseek(3).md`
3. `deepseek_discussion.md`
4. `z(1).md`
5. `z_discussion.md`

Read all five completely. Do not skim, rely on summaries, or treat earlier assistant conclusions as authoritative. If the files are inaccessible in the repository environment, explicitly report that limitation and use the supplied discussion content as reference material.

Treat the Doorman architecture as third-party reference material. Do not assume its implementation, security guarantees, or Fly platform claims are verified for Miniapp Studio.

The output must be based on the current Miniapp Studio repository, its frozen architecture, actual implementation, existing tests, and the five source documents.

**Do not implement anything. Do not modify source code. Do not start the sprint.**

---

## 1. Authority and source precedence

Before proposing changes, discover the repository's actual canonical files and read them fully.

At minimum inspect:

- Frozen product mandate and canonical vision.
- Current implementation plan and live tracker.
- Existing implementation prompts and amendments.
- All relevant ADRs.
- Miniapp API v3 contract.
- K1–K8 Kernel contracts.
- T1 catalogue and contracts.
- Existing approval, grant, policy, audit, and credential custody mechanisms.
- Existing MCP tools, resources, transports, and authentication.
- Existing local CLI and Taskfiles.
- Skills catalogue and installed skill conventions.
- Template generation and framework versioning.
- Validation and admission pipelines.
- Fly Sprite and Machine adapters.
- Secrets and database environment management.
- Existing evidence and security test results.
- CI and test parity.

Locate these files from the actual repository. Do not assume their old paths or names from the attached prompts.

Use this authority order:

1. Frozen owner mandate and canonical vision.
2. Frozen implementation plan and approved amendments.
3. Frozen API, Kernel, T1, and ADR contracts.
4. Current implementation and independently verified tests.
5. The five attached discussion documents.
6. Your own architectural recommendations.

When sources conflict, do not silently resolve the conflict. Record it, state which source governs, and provide the smallest compliant recommendation.

Do not reopen a frozen contract to accommodate a proposed feature.

## 2. First deliverable: adversarial source review

Before designing the sprint, produce a structured review of the five documents.

For every significant proposal, determine:

- What problem is it solving?
- Is the problem real in the current repository?
- Does the capability already exist?
- Does another existing mechanism already solve it?
- Does the proposal introduce a second authority or duplicate state?
- Does it conflict with the canonical vision or frozen contracts?
- Does it increase operational complexity beyond its value?
- Is there a smaller implementation that preserves the required invariant?
- What is the security consequence of retaining or removing it?

Classify every proposed capability as exactly one of:

- **KEEP** — essential to the next sprint.
- **CONSOLIDATE** — reuse or simplify an existing implementation.
- **DEFER** — valuable but not necessary for this sprint.
- **REMOVE/DEPRECATE** — redundant, unused, or unnecessarily expensive; include a safe migration strategy.
- **REJECT** — conflicts with architecture, security boundaries, or frozen contracts.

Do not classify features as essential merely because an attachment proposes them.

### Required contradictions to resolve

Address these explicitly.

**A. Role separation**

The intended distinction is:

- Role 1: Studio as the local-first, Custodian-style authoring MCP server.
- Role 2a: Studio Framework embedded in an agentic Miniapp running in a Fly Sprite.
- Role 2b: Studio Framework embedded in a deterministic service Miniapp running in a Fly Machine or another production environment.

The current MVP prioritizes Role 1 and Role 2b. Role 2a is deferred unless an approved product requirement proves it essential.

Role 1 does not own, choose, invoke, schedule, dispatch, or supervise the user's coding agent. The user-selected harness owns the development loop.

The handoff boundary must remain explicit: Role 1 produces a validated and deployable artifact; its authority ends at the approved handoff.

Verify this against current source documents and existing implementation.

**B. MCP versus harness guards**

Some source documents claim that MCP itself provides the universal guard. Others describe harness-native hooks and adapters.

Resolve the distinction correctly:

- MCP provides the standard agent-facing authority and dynamic-context protocol.
- MCP connectivity does not prove that every shell command, file write, subprocess, or network operation made by a coding harness is intercepted.
- Harness-native hooks or adapters may provide deeper interception where supported.
- Actual execution isolation remains an infrastructure responsibility.

Do not claim MCP alone is a security boundary.

Identify the smallest useful harness integration for the sprint. Do not build Claude, Codex, and Hermes adapters simultaneously without concrete justification.

**C. `studio_invoke_skill`**

One proposal introduces an MCP tool that spawns skill processes.

Adversarially determine whether this conflicts with the rule that the user's coding agent owns the development loop.

Do not introduce a Studio-owned execution or orchestration authority merely to execute local skills. Prefer versioned local skill files consumed by the chosen harness.

Only retain a remotely invoked skill executor if it is a narrowly scoped, deterministic operation with a demonstrated need that cannot be met locally.

**D. MCP tool count**

The source documents propose different tool counts and overlapping tool inventories.

Do not optimize for an arbitrary count.

Derive the smallest interface from actual authority transitions and dynamic context requirements. Identify redundant tools, static-content reads that can move to local artifacts, and compatibility obligations before proposing deprecation.

**E. Machine credential custody**

Preserve the actual distinction:

- Sprites use the Fly Connector model, where credentials are held outside the Sprite and injected through the gateway.
- Machines do not have an equivalent connector custody model. Fly app secrets are injected into the Machine process environment and are readable by that process.

Do not claim these tracks provide equivalent security.

For the Role 2b MVP, evaluate the smallest acceptable app-scoped secret-injection model. Enforce one Fly app per Miniapp if required by the canonical design.

Use provider-derived credentials only when the provider actually supports the required scoped-token issuance. Do not invent a generic credential-minting capability.

Never put credential values in coding-agent context, source manifests, SOS, receipts, or logs.

The Machine Credential Gateway and sidecar-proxy option must be independently justified. Prefer deferring them unless the approved golden intent cannot safely operate without them.

Explicitly disclose that app-env credentials are visible to the Miniapp process.

**F. Five-layer pipeline**

Evaluate the proposed:

`Propose → Channel → Decide → Execute → Receipt`

Use it as a conceptual architecture to map current implementations.

Do not build a second policy engine, approval authority, execution kernel, transaction coordinator, scheduler, effect ledger, or audit authority.

Reuse existing Miniapp Studio control-plane and Kernel mechanisms. Extract shared code only when actual duplication creates a correctness or maintenance problem.

**G. Audit chain**

Inspect the actual current audit and receipt implementation before proposing changes.

If tamper-evident chaining is missing, plan the smallest correct addition to the existing authoritative audit mechanism.

Do not create another audit table or ledger.

Do not automatically add Merkle infrastructure, a separate signing service, or a new audit MCP tool. Establish whether an external anchor is necessary for the actual threat model before recommending it.

Do not describe a hash chain stored entirely in a mutable database as impossible to rewrite.

**H. Validation sandbox**

Inspect actual O2 and Fly isolation work before adding another sandbox implementation.

The required security properties are:

- Untrusted generated code executes outside Studio's credential custody boundary.
- Network egress is deny-by-default with only required dependency endpoints allowed.
- Privileges and resources are constrained.
- The validation environment is restored or recreated from a known-good state.
- The immutable source snapshot is the input to authoritative validation.
- Validation policy and validator versions are tied to the evidence.
- Isolation is proved through actual probes rather than descriptive claims.

Verify the correct ordering of policy application, checkpoint restoration, snapshot mounting, and execution against actual Fly semantics.

For Go modules, assess whether the approved registry endpoints are sufficient. Preserve checksum verification; do not silently switch to `GOPROXY=direct` if that weakens supply-chain verification.

A malicious `go.mod` test must verify actual credential and network isolation. Do not rely on a simplistic static pattern scan as the primary security guarantee.

**I. Local development and authoritative validation**

The intended model is:

- Static framework contracts, skills, templates, and supported validator artifacts are installed locally through `studio setup`.
- Local validation is advisory.
- Studio's authoritative validation runs its own validators against its own immutable registered snapshot.
- The agent cannot substitute self-reported test results for Studio's verdict.
- Version compatibility checks detect incompatible tooling, but a client-supplied version claim must not be treated as a security attestation.

Avoid maintaining duplicate, independently authoritative copies of framework policy.

**J. Degraded operation**

Define fail-closed behavior for actual protected operations and their real dependencies.

At minimum inspect approval availability, policy loading, incomplete validation, database availability during deployment, contradictory agent-supplied state, and incompatible toolkit versions.

Do not create a generalized matrix of hypothetical services that do not exist. Every row must map to a real code path and a test.

---

## 3. Target architecture for the plan

Use the following as the working direction, subject to verification against canonical repository facts.

### Role 1 — Studio Factory

A local-first MCP server and authority plane.

It provides:

- Authority transitions.
- Dynamic project state and resumption.
- Approval and authorization enforcement.
- Immutable snapshot registration.
- Authoritative validation.
- PR and deployment gates.
- Handoff evidence.
- Versioned framework and skill distribution.

It does not run the user's coding agent.

### Local development toolkit

The coding harness consumes:

- Versioned `SKILL.md` files.
- Framework contracts.
- Template scaffolds.
- Local validator binaries or packages.
- A version manifest checked by `studio doctor`.

The agent iterates locally without repetitive MCP conversations.

Local validation is feedback, not authority.

### Role 2b — deterministic service Miniapps

Prioritize the portable Go runtime and existing Kernel/API contracts for standard CLI, HTTP, or worker services.

Use the existing framework and frozen API v3; do not create a second runtime kernel.

The first deliverable should be one shared, minimal Role 2b vertical slice.

Use the approved golden intent or intents from the canonical vision. If both document summarizer and Slack notifier are mandatory, build them on the same shared service scaffold rather than creating two frameworks. If the canonical sources do not require both in this sprint, select the smallest useful golden path and explicitly defer the other.

### Role 2a — agentic Sprite Miniapps

Defer the embedded agent loop, runtime harness, and Sprite-based agent product unless a canonical requirement makes it essential.

Keep the architecture extensible without implementing this profile in the next sprint.

### Shared control model

Preserve these invariants:

1. The agent proposes; Studio's existing authority decides.
2. Authority comes from trusted identity and stored grants, not agent assertions.
3. Credential values do not enter agent context.
4. Decisions use typed inputs and authoritative stored state, not persuasive prose.
5. Protected operations fail closed.
6. Consequential decisions leave durable, value-free evidence.
7. Execution and validation use existing authorities.

Do not add new primitives or duplicate existing Kernel/T1/API v3 contracts.

---

## 4. Required implementation-plan workstreams

Only include work that survives the adversarial review.

### Workstream A — Local development toolkit and MCP simplification

Inspect the current MCP interface and local CLI.

Plan:

- Local installation/versioning of framework contracts, skills, templates, and validators.
- A local advisory validation command using the same versioned validator implementation as authoritative validation where feasible.
- Removal of unnecessary static-content MCP round-trips.
- A minimal set of authority transitions.
- A single reliable dynamic project-state entry point for restart and resumption.
- Safe deprecation of redundant MCP tools, preserving compatibility where required.
- A demonstrated process-kill/restart/resume test without conversational memory.

Measure authoritative transitions per Miniapp and dynamic state reads per session. Treat proposed numeric targets such as 6–9 transitions as hypotheses to compare with the actual baseline, not arbitrary correctness gates.

Do not add high-volume telemetry that has no operator or authority value.

### Workstream B — Policy and authorization consolidation

Inspect current tool handlers, identity resolution, grants, approvals, policy evaluation, budgets, provider scopes, and receipts.

Plan the smallest coherent policy representation that:

- Is operator-owned and versioned.
- Has one authoritative source of truth.
- Can be evaluated consistently at protected MCP transitions.
- Uses default-deny behavior.
- Is digest/version-bound to the relevant approval and evidence.
- Reuses existing grants, approval mechanisms, and transaction boundaries.
- Does not encode Miniapp business logic into Studio.
- Does not duplicate information already owned by the approved plan, manifest, or SOS.

Specify the existing enforcement point and each required missing enforcement point.

Use a shared pipeline only where necessary to eliminate real drift between handlers.

### Workstream C — Credential custody

Map actual credential custody by runtime profile.

Plan only the credential path needed by the next-sprint vertical slice.

For Role 2b, include:

- One app per Miniapp.
- Explicit credential references in manifests and approval records.
- Secure deployment-time resolution outside coding-agent context.
- App-scoped injection only for approved credentials.
- No credential values persisted in database records, receipts, logs, or generated source.
- Minimum provider scope and destination constraints.
- Honest `process` exposure classification.
- Fail-closed behavior when injection cannot be completed safely.

Document rotation and revocation requirements, but defer a separate credential gateway unless essential.

Do not make the validator responsible for guaranteeing that malicious generated code cannot exfiltrate a secret it can read.

### Workstream D — Authoritative validation and isolation

Inspect existing validator and O2 implementations first.

Plan the smallest missing work needed to establish:

- Immutable source snapshot.
- Digest-bound validation evidence.
- Versioned validation policy.
- Isolated Fly Sprite execution.
- Deny-by-default egress.
- Minimum privileges and resource limits.
- Clean checkpoint/recreation behavior.
- No Studio credentials available to the validation worker.
- Actual isolation probe evidence.

Local validation remains advisory. The authoritative validator is independently executed by Studio against the registered snapshot.

### Workstream E — Essential Role 2b vertical slice

Plan one end-to-end service Miniapp demonstrating:

1. Local skill-driven development.
2. Conformance to the existing Miniapp framework.
3. Existing API v3 registration and execution semantics.
4. Local advisory validation.
5. Studio snapshot registration and authoritative validation.
6. Approval and evidence binding.
7. PR preparation and deployment through the existing approved flow.
8. Health check and handoff.
9. Independent runtime operation after handoff.

Do not implement a second Kernel, effect ledger, workflow engine, or business-rule framework.

The responsibility boundary remains: Studio's role ends at the approved deployment and handoff.

---

## 5. Codebase optimization and removal plan

This is a primary deliverable, not an appendix.

Inspect current MCP tools, local commands, skills, templates, duplicated validation code, policy checks, audit paths, credential plumbing, unused adapters, and redundant abstractions.

For each candidate removal or consolidation, record:

| Field | Required content |
|---|---|
| Component | Path, package, command, MCP tool, or abstraction |
| Current role | What it actually does |
| Consumers | Real callers and dependencies |
| Evidence | Code references and tests |
| Disposition | Keep / Consolidate / Defer / Remove / Reject |
| Replacement | Existing or planned smaller mechanism |
| Compatibility | Deprecation, migration, or removal conditions |
| Risk | What breaks if removed |

Look especially for:

- Static content exposed over MCP despite being locally installable.
- Repeated schema, policy, or validator implementations.
- Redundant tools that do not represent authority transitions.
- Abstractions with only one caller and no demonstrated reuse.
- Unused harness adapters or runtime profiles.
- Duplicate audit/receipt representations.
- Policy fields that merely duplicate other authoritative state.
- Unnecessary configuration and dependencies.
- Features imported from Doorman that do not belong in Studio.

Do not delete anything during planning.

Do not remove a feature simply because it is not needed by the first demo if it is required by a frozen contract or an existing consumer.

Where removal is appropriate, provide a safe migration/deprecation sequence and tests that prove no supported consumer depends on it.

## 6. Explicit out-of-scope register

Unless canonical repository evidence establishes otherwise, plan to defer:

- Role 2a agent-in-Sprite runtime.
- Any Studio-owned or Studio-selected coding-agent loop.
- Agent dispatch, scheduling, or orchestration.
- Full Claude/Codex/Hermes hook-adapter suite.
- Machine Credential Gateway.
- Sidecar credential proxy.
- Cross-runtime portability proof beyond the existing contract requirements.
- Merkle infrastructure or separate audit signing service.
- Dashboards and management UI.
- New general-purpose workflow or orchestration abstractions.
- Class C/D expansion if not already required by the approved MVP.
- New MCP tools that merely move ordinary development iteration back into the server.

Explain why each item is deferred and what evidence would justify bringing it back.

## 7. Required plan structure

Produce one implementation plan using the repository's established planning conventions. Preferred location:

`plans/vision/next-sprint-implementation-plan.md`

If an authoritative equivalent already exists, do not overwrite it; use the repository's versioning convention.

The plan must contain:

1. Executive decision and recommended sprint objective.
2. Source hierarchy and repository baseline.
3. Adversarial review of all five input documents.
4. Current-state capability inventory with exact paths, symbols, tests, and status.
5. Role 1 / Role 2a / Role 2b architecture and handoff boundary.
6. Simplified target architecture.
7. Prioritized workstreams and dependency order.
8. Concrete work units with scope, expected files/packages, dependencies, and acceptance criteria.
9. Tests and falsifiable evidence for each work unit.
10. MCP interface before/after matrix and deprecation plan.
11. Policy and credential custody decisions.
12. Validation isolation plan and threat model.
13. Codebase optimization register with KEEP / CONSOLIDATE / DEFER / REMOVE / REJECT classifications.
14. Explicit out-of-scope register.
15. Frozen-contract compatibility audit.
16. Owner decisions required, with a recommended default and the consequence of leaving each undecided.
17. Risks, blockers, and external platform assumptions.
18. Sprint exit criteria.
19. Proposed tracker mapping using existing work-item identifiers wherever possible.
20. A concise final recommendation: the smallest coherent scope that delivers meaningful user value without adding unnecessary architecture.



## Same prompt in principle

# Prompt: Next-Sprint Implementation Plan — Miniapp Studio Simplification and Essential Capabilities

## Mission

Act as the principal architect and adversarial planning reviewer for Miniapp Studio.

Produce one authoritative, implementation-ready plan for the next sprint.

The objective is to **simplify and optimize the existing codebase while implementing the essential capabilities needed to produce durable, secure, deployable Miniapps**.

This is not a feature-expansion exercise.

You must determine:

- What must be built.
- What already exists and should be reused.
- What is unnecessarily complicated.
- What should be consolidated.
- What should be deferred.
- What should be deprecated or removed safely.
- What security and authority guarantees must remain intact.

The five attached documents are the source material to consolidate and challenge:

1. `architecture(4).md` — Doorman security model, Go support, external access, connectors, general agent architecture, and Custodian-style agents.
2. `deepseek(3).md` — proposed next-sprint scope covering role separation, policy, authorization, and MCP streamlining.
3. `deepseek_discussion.md` — evolving discussion about Doorman, Custodian, two credential custody models, harness interoperability, Role 1/Role 2, local development, and MCP's remaining purpose.
4. `z(1).md` — sprint kickoff proposal with the Factory/Framework distinction, credential planes, proposal pipeline, and proposed work units.
5. `z_discussion.md` — successive architectural clarifications concerning role separation, credentials, local development, and MCP.

Read every attachment completely. Do not skim, summarize from memory, or treat a previous assistant's recommendation as an architectural fact.

**Your task is to write the implementation plan only. Do not implement, modify source code, stage, commit, push, merge, deploy, or migrate anything.**

---

# 1. Authority hierarchy and repository investigation

Before designing the sprint, inspect the current repository.

The canonical repository architecture and current implementation take precedence over the attached proposals.

Discover and read the current versions of:

- Frozen owner mandate and product vision.
- Canonical architecture and implementation plan.
- Current roadmap and tracker.
- All applicable ADRs and amendments.
- Miniapp API v3 contract and implementation.
- K1–K8 Kernel contracts and implementations.
- T1 catalogue and enforcement.
- Approval, authorization, policy, and capability-grant mechanisms.
- Audit and evidence mechanisms.
- Existing MCP server, tools, resources, transports, and authentication.
- Local CLI and Taskfile definitions.
- Framework, skill, and template catalogues.
- Validation and admission pipelines.
- Fly Sprite and Machine adapters.
- Credential custody and secret handling.
- Neon/PostgreSQL migrations and runtime configuration.
- CI, test parity, security probes, and existing evidence logs.

Inspect the actual current implementation, not historical paths supplied by the attachments.

The recently published AP1 API v3 implementation and its acceptance evidence are part of the current baseline. Verify the actual HEAD and current source before making recommendations.

If a referenced file does not exist, state that explicitly. Do not silently substitute an old or similarly named document.

### Governing architectural constraints

Preserve the established architecture:

- Studio is a domain-agnostic development and delivery framework.
- Studio's responsibility ends at approved deployment and handoff.
- Miniapp business entities, business rules, data schemas, and workflows remain Miniapp-owned.
- User-selected coding agents own their development loops.
- Studio never chooses, invokes, dispatches, schedules, or supervises the user's coding agent.
- MCP is an authority and context interface, not a security sandbox.
- Existing API v3 is the Miniapp application contract.
- K1–K8 remain the execution-safety authorities.
- T1 remains the interface/catalogue authority.
- Existing AP1, approval, policy, grant, transaction, and audit authorities must be reused.
- No parallel scheduler, lease/fencing authority, effect ledger, idempotency authority, workflow engine, continuation/outbox authority, cursor store, receipt authority, or equivalent system.
- Use the established Go, PostgreSQL, Neon-first, and existing queue/workflow integration decisions. Do not introduce a competing database, workflow runtime, or infrastructure stack.
- Preserve current frozen contracts. No K1–K8, T1, or API v3 changes without explicit owner authorization.

Do not create a new framework merely to organize existing functionality differently.

The Taskfile-first development convention and zero-CLI burden on the owner must be respected. Prefer a single guided `studio setup` path, with owner-only terminal actions only when credentials or production authorization genuinely require them.

---

# 2. Adversarial review of the five source documents

Before writing the plan, produce a source-by-source adversarial reconciliation.

For every substantial proposal, answer:

1. What problem is it intended to solve?
2. Does that problem actually exist in the current repository?
3. Is there an existing capability that already solves it?
4. Does the proposed solution duplicate an authority or store?
5. Does it contradict a frozen architecture decision?
6. Does it introduce unnecessary operational complexity?
7. Is there a smaller solution that preserves the required invariant?
8. What breaks if the proposed feature is removed or deferred?

Classify every proposal as exactly one:

- **KEEP** — essential for the next sprint.
- **CONSOLIDATE** — implement through an existing capability or a smaller shared mechanism.
- **DEFER** — potentially valuable but not essential now.
- **DEPRECATE/REMOVE** — redundant, unused, or unnecessarily complex, with a safe migration strategy.
- **REJECT** — incompatible with the architecture, authority boundaries, or security model.

Record evidence using actual file paths, symbols, callers, tests, and existing tracker items.

Do not preserve a proposed feature merely because it appears in multiple attachments. Repetition is not evidence of necessity.

## 2.1 Required contradictions to resolve

### A. Role separation

Keep three distinct entities:

**Role 1 — Studio Factory**

The local-first, Custodian-style authoring MCP server. It owns the Miniapp development authority and gates, but not the coding-agent loop.

**Role 2a — Agentic Miniapp**

The Studio Framework embedded in an AI-agent Miniapp running on a Fly Sprite. Its runtime includes an agent loop. This is deferred unless a concrete approved requirement makes it essential.

**Role 2b — Service Miniapp**

The Studio Framework embedded in a portable Go service, CLI, HTTP application, or worker running on Fly Machines or another production environment. This is the MVP runtime target.

Document the handoff boundary precisely:

Role 1 produces an approved source snapshot, validation evidence, deployable artifact, runtime contract, and handoff packet. Its authority ends at the approved deployment and handoff.

Role 1 does not become the business runtime, monitor Miniapp business operations, or reconcile business effects after handoff.

Do not conflate API v3 execution classes with deployment profiles. Class A/B/C/D and Role 2a/2b describe different dimensions.

Verify the canonical golden intents. The document summarizer and Slack notifier should use a shared Role 2b foundation. Do not invent separate runtime frameworks.

Clarify that a deterministic service may make bounded model/provider calls without becoming an autonomous agent loop.

### B. Doorman versus Custodian

Generalize the shared invariant:

**A proposer requests an action; trusted authority decides; a controlled executor acts; durable evidence records the decision.**

The proposer can be:

- A direct LLM loop owned by an application.
- An external coding harness such as Claude Code, Codex, or Hermes.
- A future embedded agent.

The decision and evidence model remains independent of the proposer.

However, the MVP is the external-harness model. Do not introduce an embedded Doorman-style loop into Studio.

Do not confuse loop ownership with authority ownership.

### C. MCP versus harness-specific guards

MCP is the provider-neutral authority and dynamic-context interface.

But MCP does not intercept arbitrary shell commands, local file writes, subprocesses, or network requests made outside its interface.

Therefore:

- MCP must remain the common authority protocol.
- Optional native hooks may be used where a harness exposes reliable interception points.
- Do not claim complete enforcement for a harness merely because it supports MCP.
- Do not build Claude, Codex, and Hermes adapters simultaneously without a demonstrated need.
- Identify which actions are enforceable through MCP and which require OS/network isolation or harness-native interception.

The actual security boundary must be stated honestly.

### D. The proposed `studio_invoke_skill`

Adversarially inspect this proposal.

A local `SKILL.md` consumed by the user's coding harness is fundamentally different from an MCP tool that causes Studio to spawn a process.

Reject a general `studio_invoke_skill` that makes Studio the executor or orchestrator of the development loop.

A deterministic, bounded Studio-owned utility may execute through a controlled adapter where necessary, but it must not run the user's coding agent or arbitrary agent-authored workflows.

Identify whether any actual existing operation requires such an executor. Do not add it speculatively.

### E. MCP surface and arbitrary tool counts

The attachments propose incompatible counts: eight tools, roughly ten tools, and other inventories.

Do not optimize for a number.

Inspect the actual MCP surface and derive the minimum necessary interface from:

- Authority transitions.
- Dynamic project state and resumption.
- Approval status and human escalation.
- Authoritative validation results.
- Deployment and handoff evidence.

Move static framework documentation, skills, and templates into versioned local artifacts.

Use resources for genuinely dynamic state, such as project state, audit/provenance, and budget where the current architecture requires them.

Preserve compatibility through deliberate deprecation. Do not delete existing tools without checking consumers and the applicable migration policy.

### F. Declarative policy

One proposal introduces a large `policies/<project>.json` containing allowed tools, execution classes, capability envelope, provider scopes, approval requirements, sandbox policy, model allowlist, and degraded-mode settings.

Do not implement this schema simply because it is proposed.

Inspect which of these properties already have authoritative representations in:

- Project state.
- Approved plan.
- Miniapp manifest.
- Capability envelope.
- Grant store.
- Approval records.
- Validator configuration.
- Environment or infrastructure policy.

Avoid multiple sources of truth.

Prefer one minimal, versioned, operator-owned policy authority for platform-level restrictions. Store the effective policy identity/version/digest in existing authoritative records where required.

Do not create a general-purpose policy language or project-specific copy of every configuration setting.

Separate Studio platform policy from Miniapp-owned business policy.

### G. Five-layer proposal pipeline

Evaluate:

`Propose → Channel → Decide → Execute → Receipt`

Use it to map the current MCP write handlers and locate real duplication.

It is a conceptual review model, not an instruction to add five new subsystems.

Do not introduce a second transaction pipeline, policy engine, approval authority, executor framework, or ledger.

Reuse existing AP1/admission, authorization, transaction, provider-adapter, and evidence mechanisms.

Consolidate handlers only when the source audit demonstrates actual policy drift or duplicated correctness-sensitive logic.

### H. Audit and receipts

Inspect the current audit implementation and determine whether it already has tamper-evident properties.

If hash chaining is missing and materially required:

- Extend the existing authoritative audit mechanism.
- Define canonical event encoding and hash computation.
- Preserve value-free records.
- Ensure concurrent appends are correctly serialized.
- Pin the relevant policy, source, approval, and operation identities.
- Test row tampering, deletion, reordering, and chain discontinuity.

Do not create a second ledger or a separate `audit_events` authority.

Do not introduce Merkle trees, external signing infrastructure, or a new audit MCP tool unless a concrete threat model and existing owner decision require it.

Be honest: a hash chain stored solely in a mutable database does not make an entire chain impossible for a sufficiently privileged attacker to rewrite. State the actual guarantee.

Local agent-generated telemetry is not authoritative evidence. A coding harness must not be able to forge Studio decisions or authoritative receipts.

### I. Credential custody

Preserve the actual substrate distinction.

**Fly Sprites**

Use Fly Connectors. Provider credentials remain in Fly's control plane and are injected at request time through the gateway. The Sprite does not receive the provider token.

Validation workers must not possess Studio management or provider credentials.

**Fly Machines**

There is no equivalent Sprites Connector custody model. App secrets are injected as environment variables and are readable by the Miniapp process.

For Role 2b:

- One Fly app per Miniapp if required by the security contract.
- Explicit credential references, never values, in manifests and approvals.
- Deployment-time resolution outside the coding agent's context.
- Minimum necessary, app-scoped credentials.
- Names and digests only in logs, SOS, receipts, and evidence.
- Explicit exposure classification for process-visible credentials.
- Rotation/revocation behavior must be defined.

Do not claim that a generic provider-derived credential can be minted unless the provider actually supports it.

A static secret-exfiltration scanner is not a security boundary and cannot guarantee that malicious code will not export an environment variable.

Treat the Machine Credential Gateway and sidecar proxy as alternatives requiring independent justification. Defer them unless the MVP cannot operate safely without one.

### J. Validation sandbox

Inspect existing Fly Sprite validation, O2 evidence, and actual platform adapter semantics before proposing a new sandbox.

The essential properties are:

- Untrusted source executes outside Studio credential custody.
- Default-deny network egress.
- Explicit dependency allowlists.
- Minimum privileges and resource caps.
- Known-good toolchain and checkpoint.
- Immutable source snapshot.
- Validator and policy versions bound to evidence.
- Independent isolation probes.

For Go modules:

- Preserve checksum verification.
- Prefer the Go module proxy and checksum database where needed (`proxy.golang.org`, `sum.golang.org`, and the required storage endpoint).
- Do not silently switch to `GOPROXY=direct` and weaken checksum verification.
- Pin Go toolchain and dependencies.
- Build the golden validation image with the toolchain already installed.
- Avoid unrestricted toolchain installation or arbitrary `go install @latest` in the untrusted validation environment.

Verify the actual ordering and Fly semantics for policy application, checkpoint restoration, snapshot mounting, and code execution. Do not assert that policies survive a restore unless tested.

The malicious `go.mod` test must prove the relevant isolation properties through actual execution and network probes, not only source scanning.

### K. Local development and authoritative validation

Plan the separation:

**Local, advisory development capabilities**

- Framework contracts.
- Skill procedures.
- Templates.
- Versioned local validator distribution.
- Local advisory validation.
- Local version/installation diagnostics.

**Studio authority**

- Intent and plan state.
- Approval.
- Immutable source registration.
- Authoritative validation.
- PR preparation.
- Deployment authorization.
- Handoff.
- Durable project state and evidence.

The local validator may share the validator implementation and pinned version with authoritative validation, but its result is never authoritative.

Studio must re-run authoritative validators against its own immutable snapshot.

Local version checks and hashes are tooling compatibility checks, not security attestations of the coding agent's behavior.

Prove parity on identical source snapshots. Report mismatches as tooling defects.

### L. Degraded-mode behavior

Inspect real dependency failure paths and specify fail-closed behavior.

At minimum examine:

- Approval service unavailable.
- Policy unavailable or invalid.
- Validator incomplete.
- Neon unavailable during a protected transition or deployment.
- Agent-supplied state contradicting authoritative stored state.
- Local toolkit incompatible with the server.
- Fly API unavailable during validation or deployment.
- Credential injection incomplete.

Every row must map to an actual code path and deterministic test.

Do not create hypothetical subsystems or a huge policy matrix for services that do not exist.

---

# 3. Recommended target architecture

Treat the following as a direction to verify, not permission to rebuild.

## Role 1 — Studio Factory

A local-first authoring MCP server.

Its purpose is to guide a user-owned coding harness through the Miniapp development lifecycle and enforce Studio's authority at consequential milestones.

It provides:

- Dynamic project-state reads and crash resumption.
- Intent and plan transitions.
- Approval and authorization.
- Source snapshot registration.
- Authoritative validation.
- PR preparation.
- Deployment authorization.
- Handoff evidence.
- Versioned framework and skill distribution.

It does not run the coding agent, own the development loop, or perform ongoing business operations after handoff.

## Local development toolkit

Delivered by a versioned `studio setup` workflow.

It should install only what the coding harness needs locally:

- Framework contracts.
- Skills (`SKILL.md`).
- Miniapp templates.
- Validator distribution.
- Version manifest and hashes.

A `studio doctor` command verifies installation and compatibility.

A `studio validate-local` command provides fast advisory feedback.

Prefer one guided installation path, not multiple independent package/distribution systems.

## Role 2b — portable Go service Miniapps

Use the existing Studio Framework, API v3, Kernel, and T1 contracts.

The runtime should remain portable Go. Fly-specific deployment and secret adapters should remain outside the portable core.

The first vertical slice should use the existing API and operational authorities, not a new execution framework.

## Role 2a — agentic Sprite Miniapps

Defer the embedded agent loop, runtime harness, and related runtime control plane.

Retain only the minimal architectural seams needed to avoid making future support impossible.

---

# 4. Next-sprint essential workstreams

Do not assume every workstream must be fully implemented in this sprint. Prioritize based on real dependencies and the smallest coherent deliverable.

## Workstream A — Local development experience

Investigate and plan:

1. `studio setup` for versioned local contracts, skills, templates, and validators.
2. `studio doctor` for version and artifact integrity.
3. Local advisory validation.
4. Elimination or deprecation of repetitive static-content MCP calls.
5. A clear path for the coding harness to iterate without conversational back-and-forth.
6. Provenance-only skill citations at authority transitions where already required.

Acceptance evidence must show that the coding harness can generate and iterate on a Miniapp using local skills without repeated Studio MCP requests, while Studio remains authoritative at milestones.

## Workstream B — Minimal MCP authority and dynamic state

Inspect the actual current tools/resources.

Derive the smallest interface that preserves all existing authority transitions.

Plan:

- An authority-transition inventory.
- A dynamic project-state resume entry point.
- Appropriate dynamic audit/provenance and budget reads where required.
- Safe deprecation of static-content tools now served by local files.
- Typed, fail-closed outcomes.
- A process-kill/restart/resume proof using durable Studio state without conversational memory.

Do not introduce speculative tools or an arbitrary fixed tool count.

## Workstream C — Policy and authorization consolidation

Identify the existing authorization and policy enforcement sites.

Plan only the missing work required to achieve:

- One authoritative operator-owned policy model.
- Trusted identity and project binding.
- Default-deny protected operations.
- Consistent authorization across MCP transitions.
- Policy-version/digest binding to approvals and evidence when necessary.
- Honest degraded-mode behavior.

Avoid duplicated policy state and unnecessary shared abstractions.

## Workstream D — Credential and validation isolation

Map the actual credential path for validation and production.

Prioritize:

- Credential-free validation Sprites.
- Fly Connector custody for approved Sprite provider calls.
- Restricted Sprite identities and name-prefix enforcement.
- Default-deny egress and least privileges.
- Golden checkpoint or disposable-worker restoration.
- Immutable source mounting.
- Empirical isolation probes.
- App-scoped Machine credentials only for the approved Role 2b runtime use case.

Separate what must be proven this sprint from deferred higher-assurance infrastructure.

## Workstream E — One shared Role 2b end-to-end vertical slice

Plan a thin but real Go Miniapp path:

1. Coding harness reads local skills and contracts.
2. Agent produces a Miniapp from the approved template.
3. Local validation runs.
4. Studio registers an immutable source snapshot.
5. Studio performs authoritative validation.
6. Required human approvals are bound to authoritative facts.
7. PR preparation is evidence-bound.
8. Deployment uses the approved artifact and runtime contract.
9. Health verification runs.
10. Handoff is generated and Role 1's authority ends.

Use the canonical golden intents. If both document summarizer and Slack notifier are mandatory, they must share the same framework and deployment path.

Prefer one complete vertical slice over a broad but incomplete collection of features.

---

# 5. Codebase optimization and feature removal register

This is a primary output of the plan.

Inspect the actual repository for:

- MCP tools whose behavior can be delivered by local skills or CLI.
- Static resources duplicated by local framework files.
- Redundant validators or duplicated schema implementations.
- Multiple representations of the same policy.
- Duplicate approval, authorization, receipt, or audit abstractions.
- Unused harness integrations.
- Runtime profiles not needed in MVP.
- Dependencies with only one non-essential use.
- Configuration options without active consumers.
- Abstractions that increase indirection without providing real reuse.
- Redundant state persisted both in SOS and local files.
- Generated or stale artifacts that have no supported consumer.

For every candidate, record:

| Required field | Description |
|---|---|
| Component | File, package, symbol, tool, command, or dependency |
| Current behavior | What it actually does |
| Consumers | Real callers and dependency paths |
| Evidence | Source references and tests |
| Classification | KEEP / CONSOLIDATE / DEFER / DEPRECATE / REMOVE / REJECT |
| Replacement | Existing or planned capability |
| Migration | Safe deprecation/removal procedure |
| Risk | What fails if it is removed |
| Acceptance | Test proving supported behavior remains intact |

Do not remove functionality during planning.

Do not remove something that a frozen contract or supported consumer requires merely because it is absent from the first demonstration.

The objective is a smaller codebase with fewer independent authorities, fewer redundant paths, and clearer responsibility—not simply fewer lines of code.

---

# 6. Explicit deferrals and anti-bloat register

Unless actual canonical requirements prove otherwise, recommend deferring:

- Role 2a agent-in-Sprite runtime.
- Studio-owned LLM/agent loop.
- Studio orchestration or coding-agent scheduling.
- Full Claude/Codex/Hermes hook-adapter suite.
- Machine Credential Gateway.
- Machine sidecar credential proxy.
- Merkle infrastructure or external audit signing service.
- New general-purpose policy language.
- New execution or workflow kernel.
- New dashboard/operations UI unless already committed to the sprint.
- Redundant MCP tools and static-content resources.
- New database or queue technology.
- Expanding API v3 execution-class scope.
- Any feature whose only justification is that it appears in a reference architecture.

For each deferral, state:

- Why it is not essential now.
- What existing capability covers the immediate need.
- What concrete requirement or evidence would justify bringing it back.

---

# 7. Required implementation-plan deliverable

Produce one file using the repository's existing planning conventions.

Preferred location:

`plans/vision/next-sprint-implementation-plan.md`

Inspect the existing directory and tracker first. Do not overwrite an existing plan or frozen prompt. Use the established versioning convention if the file already exists.

The plan must include:

1. Executive decision and next-sprint objective.
2. Source hierarchy and repository baseline.
3. Adversarial review of all five attachments.
4. Explicit conflict/contradiction register and resolutions.
5. Current-state inventory with paths, symbols, consumers, tests, and evidence.
6. Role 1 / Role 2a / Role 2b separation and handoff boundary.
7. Target architecture.
8. Essential features and prioritized workstreams.
9. Concrete implementation work units.
10. Dependencies and execution order.
11. Codebase optimization and removal register.
12. MCP current-versus-target surface and migration plan.
13. Policy and authorization consolidation plan.
14. Sprite/Machine credential custody and threat model.
15. Validation sandbox and isolation proof plan.
16. Crash-resume and local-validator parity tests.
17. One end-to-end Role 2b golden vertical slice.
18. Frozen-contract compatibility audit.
19. Explicit out-of-scope register.
20. Owner decisions with recommended defaults and consequences of deferral.
21. Risks, external dependencies, and unresolved platform assumptions.
22. Sprint exit criteria.
23. Mapping to existing tracker IDs or justified proposed IDs.
24. Final recommendation describing the smallest coherent implementation scope.

## Work-unit format

Every work unit must specify:

- ID and title.
- Problem and evidence.
- Current behavior.
- Required change.
- Explicitly excluded work.
- Files/packages expected to be affected.
- Dependencies.
- Acceptance criteria.
- Regression and adversarial tests.
- Evidence deliverable.
- Definition of done.
- Risks and fallback behavior.

Order the work units by actual dependency, not the order in which features appear in the attachments.

Separate mandatory sprint work from optional work and future roadmap items.

---

# 8. Adversarial review of the plan itself

After drafting the implementation plan, perform one scoped adversarial review of the plan.

Attempt to disprove:

1. That each mandatory work item solves a demonstrated current problem.
2. That each proposed new abstraction is necessary.
3. That no existing authority is being duplicated.
4. That the local development model weakens no authoritative gate.
5. That MCP is not misrepresented as a universal harness security boundary.
6. That credential custody claims are technically accurate for Sprites and Machines.
7. That validator results cannot be forged by the agent.
8. That the sandbox protects Studio credentials from untrusted code.
9. That the plan does not reopen frozen contracts.
10. That deferred features are genuinely non-essential.
11. That the proposed removal register preserves all existing consumers.
12. That the sprint can produce a complete, testable vertical slice rather than an architectural skeleton.

Classify each issue as:

- STRUCTURAL BLOCKER
- MAJOR
- MINOR
- NON-BLOCKING OBSERVATION

Fix plan inconsistencies in the planning document itself. Do not implement code fixes.

Do not reopen unrelated architecture or initiate an endless review cycle. One adversarial pass is sufficient unless a structural blocker is found.

---

# 9. Execution and repository discipline

Planning only.

- Do not modify source, tests, migrations, CI, Taskfiles, ADRs, tracker, or frozen contracts.
- Do not create implementation branches.
- Do not stage, commit, push, merge, tag, deploy, or run production migrations.
- Preserve all pre-existing dirty and untracked work.
- Never use `git stash`, `reset`, `clean`, or destructive checkout.
- Do not overwrite existing files.
- Do not create unnecessary ADRs. Recommend a new ADR only when there is a genuine architectural decision not already settled by an existing contract.
- Do not re-plan frozen phases. Map the sprint to the existing approved roadmap and tracker.
- Keep Taskfile-first conventions.
- Use honest statuses: PASS, FAIL, UNPROVEN, UNRUN, STALE, BLOCKED.
- No fabricated test results or claims that uninspected code is already implemented.
- No time estimates.
- No implementation.

Write only the implementation plan document. If useful, include the adversarial review as a section within that document rather than creating a collection of reports.

The document must begin:

**Status: NEXT-SPRINT IMPLEMENTATION PLAN — PROPOSAL AWAITING OWNER APPROVAL. NO IMPLEMENTATION AUTHORIZED.**

