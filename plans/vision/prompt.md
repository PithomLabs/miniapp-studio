# Task: Create the Prioritized, Phased Implementation Plan for Miniapp Studio v2.2

## Mission

Act as the **principal software architect and implementation planner** for the existing Miniapp Studio repository.

Produce a comprehensive, technically grounded, dependency-aware implementation plan that turns the approved `vision2.2.md` into an executable roadmap, prioritizing the highest-impact work required to deliver an MVP that I can use immediately with my chosen coding agent as the authoritative framework and guardrails for generating Miniapps.

The outcome I want is:

> I open my chosen coding agent, state my intent, and the agent uses Studio through MCP to access the authoritative Miniapp framework, skills, contracts, project state, metadata, validators and protected operations. The agent does the reasoning and implementation. Studio enforces the standards, permissions, lifecycle prerequisites and acceptance requirements. The resulting Miniapp conforms to the Studio framework.

**Studio is the development framework and authority. The coding agent is the user's chosen reasoning and implementation interface. MCP is the primary integration surface.**

This is a planning task. Investigate the repository and produce the implementation plan and associated TODO tracking. Do not start implementing the plan's source-code changes.

## 1. Authoritative source material

Read and reconcile these sources before planning:

1. The supplied `vision2.2.md` — the governing product vision, operating model, architecture, security requirements, MVP boundary and roadmap.
2. The supplied `vision2.2_review.md` — the independent reviews and approval of v2.2.
3. The repository's root `AGENTS.md` and every applicable nested `AGENTS.md`.
4. The actual repository: current code, packages, interfaces, tests, migrations, ADRs, Taskfiles, CI, existing plans and documentation.
5. Existing TODO and implementation-planning conventions established by `AGENTS.md`.

Do not reconstruct the vision from conversation memory. Read the actual source documents. If an expected attachment is unavailable, locate its repository copy. If it cannot be found, record the missing source as a blocker rather than silently substituting an older version.

### Authority order

- `AGENTS.md` governs how you work in the repository, including the zero-CLI rule, TODO workflow and secrets management.
- `vision2.2.md` governs product and architecture decisions.
- `vision2.2_review.md` confirms approval and identifies non-blocking risks to incorporate.
- Existing code and tests establish what is actually implemented and proven.

Do not reopen approved architectural decisions merely to offer alternatives. Identify genuine contradictions or implementation blockers only.

## 2. Locked architectural decisions — do not change

The implementation plan must preserve these invariants:

### User and agent interaction

- The user chooses, configures and operates the coding agent.
- Studio does not provide or own a mandatory coding agent.
- The coding agent drives the reasoning and implementation loop.
- The agent chooses when to inspect the project, retrieve skills, plan, implement, test and iterate.
- Studio never invokes, schedules, dispatches, selects or supervises the coding agent.
- There is no Studio-driven agent-harness orchestration or skill-dispatch subsystem in the MVP.
- Studio's MCP server is the primary agent-to-Studio interface.
- The CLI is an operational convenience, not the primary user interface.

### Studio's authority

Studio is the entire managed development framework, not merely a prompt repository or an MCP wrapper. It supplies and enforces:

- Miniapp API v3 and T1 contracts.
- Frozen K1–K8 requirements.
- Versioned, reviewed, fingerprinted agent skills.
- Canonical Miniapp templates and SDK.
- Project identity, intent, plans, state and metadata.
- Capability grants, permissions, approval and budget checks.
- Independent admission, conformance, security and acceptance validators.
- Immutable source snapshots and digest-bound evidence.
- Credential custody and protected provider operations.
- GitHub PR preparation, human merge authorization and controlled deployment.

Skills are reusable development procedures. They guide the agent but do not confer authority. Retrieving a skill or declaring that it was followed is provenance, not proof of compliance.

### Persistence and infrastructure

- Docker-managed PostgreSQL is the local-first Studio Orchestration Store (SOS).
- Neon PostgreSQL becomes authoritative for production through controlled, verified, one-way promotion.
- No uncontrolled bidirectional synchronization.
- Studio SOS is separate from every Miniapp's business database.
- Agents never receive Studio database credentials or production provider credentials.
- Fly Sprites provide isolation for untrusted development and validation where required.
- Fly Machines run production Miniapps.
- Miniapps operate independently of Studio and the coding-agent session.

### Security and release

- T0 owns Studio identity, authorization, capabilities, approvals, lifecycle authority and authoritative audit.
- T1 and K1–K8 remain frozen. No K9.
- No second effect journal, duplicate scheduler or competing workflow authority.
- Consequential operations require deterministic T0 authorization and authoritative audit.
- Studio validators determine acceptance; agent self-report does not.
- The human merge in GitHub remains the release authorization event.
- Studio deploys only the exact verified, approved and human-merged artifact.
- No production credentials or raw production data enter agent context.
- MCP is not an OS sandbox. Isolation claims must be supported by real host, container or Sprite controls.
- Class C remains gated by SG-1. Class D remains gated by OD-1 and OD-2.

## 3. Planning objective: prioritize the MVP by impact

Do not mechanically copy the phase descriptions from v2.2 without examining the current repository.

First establish what already exists and what is genuinely missing. Avoid planning duplicate implementations of completed or proven capabilities.

Rank work according to:

1. **Immediate usefulness:** Does it let an external coding agent use Studio to generate a conformant Miniapp?
2. **Authority and safety:** Does it prevent Studio from accepting unauthorized, nonconformant or unverified work?
3. **Critical-path dependency:** Does subsequent work depend on it?
4. **Risk reduction:** Does it eliminate a high-consequence architectural or security uncertainty?
5. **Implementation leverage:** Does it establish a reusable foundation that supports many Miniapps rather than one demonstration?
6. **User effort:** Does it reduce the technical knowledge, manual setup and CLI activity required from the user?

Prioritize a working vertical slice over a broad collection of unfinished components.

### The most important product outcome

The first useful Studio capability should allow the user's chosen MCP-capable coding agent to:

1. Discover the Studio framework and supported Miniapp contracts.
2. Retrieve approved, versioned skills and templates.
3. Query authoritative project state and metadata.
4. Submit structured intent and proposed plans.
5. Obtain the required human approvals through Studio's trusted approval mechanism.
6. Generate a Miniapp using the Studio framework.
7. Register an immutable source snapshot.
8. Have Studio independently validate the Miniapp and report actionable evidence.
9. Iterate on failures using authoritative Studio feedback.

The complete MVP must then prove the approved v2.2 golden paths, production delivery and adversarial security gates.

Distinguish clearly between:
- **First usable increment:** the earliest secure, useful agent-to-Studio workflow.
- **MVP completion:** the full v2.2 MVP exit criteria, including end-to-end and adversarial evidence.

Do not call an early prototype the completed MVP.

## 4. Required investigation before proposing phases

Inspect the actual repository and establish:

- Current branch, working-tree state and existing uncommitted work.
- Existing Studio Core architecture and implemented interfaces.
- Current MCP implementation or its absence.
- Existing database contracts, SOS schema and migrations.
- Existing local Docker PostgreSQL setup and Neon integration.
- Existing T0/T1, API v3 and K1–K8 implementation and tests.
- Existing Miniapp templates, SDK and validation mechanisms.
- Existing skills, their source repository, metadata and versioning.
- Existing GitHub, Fly and Neon provider integrations.
- Existing approval, capability, budget, audit and secret-management mechanisms.
- Existing setup and zero-CLI workflow.
- CI and reproducible verification capabilities.
- Existing plans, TODO files, ADRs and work already completed.

For each relevant capability, classify it honestly:

`IMPLEMENTED_AND_PROVEN`, `IMPLEMENTED_UNPROVEN`, `PARTIAL`, `MISSING`, `BLOCKED`, or `NOT_APPLICABLE`.

Cite repository paths, symbols, tests and evidence for material conclusions. Do not infer implementation completeness from a package name or documentation claim.

Preserve uncommitted user work. Never clean, reset, stash, discard, overwrite or rewrite existing work to make planning easier.

## 5. Explicitly address the six v2.2 review observations

The review approved v2.2 without structural blockers. Incorporate these observations into the implementation sequence.

**O1 — Approval integrity**

The agent may request approval and query approval status, but cannot assert, record or simulate owner approval.

Plan an early proof of an owner-authenticated user-presence mechanism that resists agent automation. Evaluate WebAuthn/device-bound user verification and a credible fallback, such as OS-level authentication or companion-device confirmation. A localhost page with an ordinary Approve button is not sufficient unless its resistance to agent automation is demonstrated.

The approval must bind to the exact Studio-derived facts and digest shown to the human.

**O2 — Local agent isolation and secrets**

Determine whether the chosen coding-agent host can be kept away from production credentials and sensitive production data.

Do not assume MCP protects resources that the agent can access through its shell, filesystem or other host tools.

If local isolation cannot prove the required boundary, plan the minimum necessary isolated Builder/Sprite execution for untrusted or credential-sensitive work. Never grant credentials to an agent merely to make the workflow convenient.

**O3 — Agent compatibility**

The design must remain vendor-neutral and use the stable MCP contract.

Select and explicitly name an initial real coding-agent integration target based on repository evidence and practical availability. Recommend a second MCP-capable agent for a smoke test before MVP exit. Keep the support matrix honest: a universal compatibility claim requires evidence, not an assumption.

**O4 — Local-to-Neon promotion**

Do not leave promotion integrity until the final production phase.

Bring a promotion preflight/dry-run prototype into Phase 0 or Phase 1. Define the manifest, schema compatibility, stable IDs, checksums, idempotency, interruption recovery, conflict behavior and authoritative cutover. Test against an isolated Neon branch. This concerns Studio lifecycle records; Miniapp business-data migration remains separate.

**O5 — MCP read/write semantics**

Create a complete MCP operation matrix. For every tool/resource, specify:

- Read-only query, durable command/state transition, or protected side effect.
- Identity and project scope.
- Required approval/capability/budget checks.
- Idempotency and concurrency behavior.
- What is persisted and audited.
- What evidence is returned.

Material state changes, submissions, security actions and evidence must be durable. Read-only queries need not create database writes. Never journal hidden chain-of-thought or create noisy rows merely to claim every MCP call is persisted.

**O6 — Initial agent target**

Resolve the initial agent integration target explicitly. Provide a reasoned recommendation and a practical fallback. Keep the MCP protocol independent of that choice.

## 6. Required phased roadmap

Use v2.2 Phases 0–4 as the baseline MVP structure, but optimize ordering based on actual dependencies and the highest-impact risks.

The plan must cover these outcomes:

### Phase 0 — Repository baseline, architecture contracts and risk-reduction proofs

Establish the verified implementation baseline, freeze the first MCP contract, prove the minimal MCP connection with a real external agent, define the SOS/read-write model, and de-risk approval integrity, local-agent isolation and local-to-Neon promotion early.

Do not let high-consequence unresolved design questions remain hidden until deployment.

### Phase 1 — Minimum viable Studio framework and trusted project state

Make Studio useful to a real coding agent through MCP: framework discovery, skill discovery/retrieval, project context/state, version and fingerprint metadata, durable intent/plan submissions and the minimum authoritative policy/state model.

Prove crash/restart durability and meaningful state recovery.

### Phase 2 — Approval, Miniapp framework and Class A generation

Implement the trusted Intent Contract and approval path, capability envelope, canonical Miniapp scaffolding, versioned Studio templates/SDK and Class A generation.

Implement immutable source registration and independent admission, build, contract, conformance and applicable isolation validators. Bind all verdicts to exact source digests and approved acceptance scenarios.

The phase must deliver a genuinely usable first Miniapp-generation workflow.

### Phase 3 — Class B, production delivery and controlled promotion

Extend to the v2.2 Class B Job requirements and the Slack-notification golden path.

Implement evidence-bound PR preparation, human GitHub merge checks, controlled SOS promotion to Neon, least-privilege database provisioning, Fly deployment, health verification and handoff.

This phase must explicitly depend on a proven credential-isolation design. Do not expose provider secrets to the coding agent.

### Phase 4 — Real-agent golden path, adversarial security and MVP exit

Run the end-to-end golden intents:

- Document summarizer.
- Slack notifier.

Test the full workflow with the selected primary coding agent and run a second-agent MCP compatibility smoke test before MVP exit.

Complete adversarial testing for approval forgery, plan/permission drift, unauthorized capabilities, skill/version manipulation, untrusted code, validation bypass, cross-tenant access, secret extraction, budget overrun, source-digest mismatch, unmerged deployment and promotion interruption/retry.

The MVP is not complete until all mandatory security, contract, evidence, production and recovery gates pass.

### Post-MVP phases

Plan, but do not pull into MVP without explicit proof and justification:

- Broader agent compatibility and external MCP capabilities.
- Class C, gated by SG-1.
- Class D, gated by OD-1 and OD-2.
- Coarse-grained business-process Miniapps.
- Lifecycle maintenance and optional hosted Studio.
- Connector Companion, Miniapp MCP endpoints and ecosystem expansion.

Keep the MVP focused. Do not introduce a Studio-provided agent, harness dispatcher, skill scheduler, full dashboard, remote MCP service or unnecessary abstraction.

## 7. Zero-CLI user experience

Follow the exact zero-CLI rule in `AGENTS.md`.

The product must not require the user to execute routine terminal commands to install, configure, start, use or maintain Studio.

The chosen coding agent and Studio setup workflow should automate whatever can safely be automated, including local prerequisites, Docker PostgreSQL provisioning, migrations, Studio MCP configuration and health checks.

The CLI may remain available for operational convenience, diagnostics, recovery and administration, but it must not become a mandatory user-facing workflow.

Respect any explicitly documented owner-only exception in `AGENTS.md`, especially where a missing credential or privileged operation genuinely requires human intervention. Do not invent additional manual steps.

Make user effort a measurable acceptance criterion. The user should not be asked to become the operator of Studio just to generate a Miniapp.

## 8. TODO workflow and secrets management

Read and follow `AGENTS.md` exactly.

### TODO

Use the repository's established TODO pattern, lifecycle, naming and update discipline. Do not introduce a competing tracker or a parallel process.

The canonical TODO and all planning artifacts produced by this task must live under:

`plans/vision/`

Keep the TODO synchronized with the implementation plan. Each planned task should have a stable identifier, phase, priority, dependencies, deliverables, verification criteria and status. Do not mark future implementation tasks complete merely because they are planned.

### Secrets

Follow the existing `AGENTS.md` secrets-management policy and existing repository integrations.

- Never ask the user to paste credentials into chat or agent context.
- Never put secret values in plans, TODO files, ADRs, logs, shell output or evidence.
- Never create a new secrets-management mechanism when an approved one already exists.
- Do not expose Neon, Fly, GitHub or provider credentials to a coding agent or untrusted Builder.
- Do not silently weaken secret boundaries to make a phase easier.
- If a credential is unavailable, finish all work possible without it and record the exact owner intervention required, using the existing secrets-management workflow.

## 9. Autonomous planning and escalation policy

Work autonomously within this planning task.

Do not repeatedly ask the user to make routine technical decisions. Inspect the code, use the repository's existing patterns, compare alternatives and make the strongest defensible recommendation.

For decisions that are reversible and within the approved architecture:
- Choose a sensible default.
- Record the rationale, trade-offs and reversibility.
- Continue planning.

Escalate only when human intervention is genuinely required, such as:

- A missing or contradictory source that materially changes the approved vision.
- A security or architectural blocker that cannot be resolved within the frozen decisions.
- A consequential ambiguity that cannot responsibly be resolved through evidence.
- An explicit owner approval or authorization required by `AGENTS.md`.
- A missing credential that requires an owner-controlled action.
- A decision that would alter a frozen API, security contract, release authority or product boundary.

When escalating, present one concise, actionable request: what is blocked, why it matters, what you investigated, the recommended resolution and what work can continue independently.

Do not stop the entire planning task because one non-blocking issue needs human input.

## 10. Deliverables — everything under `plans/vision/`

Create or update the following deliverables, adapting names to existing conventions where necessary:

1. **Main phased implementation plan** — one cohesive, detailed and prioritized plan that serves as the implementation source of truth. Include current-state assessment, target architecture mapping, phase objectives, workstreams, dependencies, risks, deliverables, acceptance criteria and exit gates.
2. **Canonical TODO tracker** — follow the exact repository TODO pattern. It must map every implementation work item to a phase and the main plan.
3. **Decision and risk register** — record unresolved implementation choices, review observations, recommended defaults, owner decisions required, dependencies and proof gates. Do not create this as a redundant document if the repository already has an appropriate register.
4. **Index or README** — only if useful for navigation; link to the main plan and canonical TODO.

Do not scatter overlapping plans across multiple folders. Keep the result easy for a future coding agent to discover and continue.

The main plan must include:

- Executive summary and recommended implementation order.
- Verified repository baseline and evidence.
- Vision-to-code traceability matrix.
- Prioritized MVP scope and explicit exclusions.
- Phase-by-phase implementation tasks.
- Dependency graph and critical path.
- Architecture and data ownership boundaries.
- MCP tool/resource contract and read/write matrix.
- Skills catalogue, governance and version-pinning approach.
- Approval and user-presence design proof.
- Agent isolation and secrets boundary.
- Local PostgreSQL, SOS and Neon promotion plan.
- Miniapp API v3/T1/K1–K8 conformance and validator strategy.
- GitHub merge, deployment and handoff flow.
- Zero-CLI setup and user-experience acceptance criteria.
- Test, security, adversarial and recovery strategy.
- Observable phase exit criteria and final MVP definition.
- Post-MVP roadmap with explicit gates.

For every phase, specify:

1. Objective and measurable outcome.
2. Why it is prioritized at this point.
3. Concrete work items in dependency order.
4. Expected repository packages, interfaces, migrations, skills, templates or integrations affected.
5. Test and verification strategy.
6. Security and failure modes.
7. Deliverables and required evidence.
8. Dependencies and blockers.
9. Objective exit criteria.
10. What is explicitly out of scope for that phase.

Break work into implementation-sized tasks, but avoid trivial task fragmentation. Prefer vertical slices that can be built and verified independently.

## 11. Evidence and planning quality

The plan must be executable, not aspirational.

- Link work items to actual repository paths and existing contracts.
- Distinguish existing capability from proposed work.
- Identify the smallest critical path to a useful Studio experience.
- Make security and authority requirements explicit acceptance gates, not follow-up hardening.
- State which tests are automated, which require real PostgreSQL/Neon/Fly, and which require a human.
- Define how an interrupted coding-agent session resumes from Studio's authoritative state.
- Define how a second agent verifies protocol portability.
- Never claim PASS without evidence.
- Use `PASS`, `FAIL`, `UNPROVEN`, `UNRUN`, `STALE` and `BLOCKED` accurately.
- Record assumptions instead of disguising them as facts.
- Do not invent timelines or estimates unsupported by repository evidence. Where estimates are useful, state confidence and assumptions.

Do not modify source code, frozen contracts, CI, production infrastructure, GitHub state or credentials during this planning task. Do not commit, push, merge, release or deploy.

## 12. Completion report

When the planning deliverables are complete:

- Report the exact files created or updated under `plans/vision/`.
- Summarize the recommended MVP critical path and the earliest usable milestone.
- Identify the highest-risk implementation proofs and how the plan addresses them.
- List only genuine owner decisions or blockers that remain.
- Confirm that the canonical TODO is synchronized with the implementation plan.
- Report any source or repository areas that could not be inspected, with their status.
- State explicitly that the work produced a plan, not an implementation.

**Do not ask for permission to write the planning documents.** This task already authorizes the planning work. Continue autonomously within the scope above and escalate only when a genuine human decision or intervention is required.