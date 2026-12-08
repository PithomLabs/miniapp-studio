# Miniapp Studio — Vision and Phased Implementation Plan v2.2

**North star:** *The user states the intent. Their coding agent makes it real. Studio keeps the work within the framework and its guardrails.*

**Product definition:** Miniapp Studio is a local-first, agent-facing software development framework and governance system. The user works in a coding agent of their choice. That agent drives the reasoning and implementation loop and consults Studio through MCP. Studio supplies the Miniapp framework, versioned skills, authoritative project state, policies, validators, approvals and guarded lifecycle operations. Generated Miniapps execute the intended business process independently of Studio and the coding-agent session.

**Version:** 2.2 — consolidated vision and phased implementation plan  
**Status:** Proposed canonical direction. This document supersedes v2.1 where the interaction model, MCP surface, orchestration responsibilities and MVP sequencing differ. It retains compatible decisions from the earlier vision, v2.1 and the attached alignment. It does not itself authorize repository changes or implementation.

---

## 1. Executive vision

Miniapp Studio should let a person describe a business outcome in ordinary language to a coding agent they already use, then have that agent build a working Miniapp within a trusted, opinionated development framework—without requiring the user to become a software architect, framework author, security engineer, database administrator or DevOps operator.

The user's chosen coding agent is the primary conversational and reasoning interface. The agent—not Studio—decides how to investigate, which relevant skills to consult, how to sequence its reasoning and implementation work, and when to ask the user a question. Studio is the framework the agent works within: it supplies approved capabilities and conventions, gives the agent authoritative project context, enforces lifecycle prerequisites and security policy, validates artifacts independently, and performs protected operations under explicit authorization.

The defining division of responsibility is:

- **The user owns intent and consequential decisions.** The user describes the business outcome, confirms material assumptions and acceptance scenarios, approves permissions/data access/spend, and authorizes release through the required human controls.
- **The user's coding agent is the brain and driver.** The user chooses the agent (for example Claude Code, OpenCode, Codex, Hermes or another MCP-capable agent). It reasons, plans, explores the repository, reads skills, edits code, runs its permitted development tools, interprets feedback and implements the request. Studio does not provide or own this agent.
- **Miniapp Studio is the governing framework and authority.** It provides the Studio skill library, Miniapp SDK/contracts/templates, project metadata and state, policy and approval checks, validators, evidence, credential custody, and controlled GitHub/Fly/Neon operations. It responds to the agent's MCP requests. It does not invoke, schedule or supervise the coding agent's reasoning loop.
- **Agent skills are reusable development procedures.** Skills describe how to perform bounded tasks in the Studio framework. They are versioned, reviewed, discoverable and compatible with supported agent skill conventions. The agent chooses when and how to use them; Studio checks references, prerequisites and resulting artifacts at protected boundaries.
- **Generated Miniapps are the product.** They are secure, versioned Go applications that perform the customer's business processes independently of Studio and the coding-agent session.
- **Fly and PostgreSQL are the execution machinery.** Docker-managed PostgreSQL is the local-first database. Neon PostgreSQL is the production destination. Fly Sprites provide isolated build/test environments where required; Fly Machines run production Miniapps.

Miniapp Studio is an **intent-to-software framework**, not an agent orchestrator, a Studio-provided coding agent, a generic agent runtime or merely an MCP server. MCP is the primary integration surface through which the user's agent accesses Studio. Studio's internal Go contracts and policy remain authoritative; MCP is the interface, not the authority.

## 2. The operating model: user-owned agent, Studio-governed work

### 2.1 The user chooses and operates the coding agent

The user opens the coding agent they prefer, in the project/workspace where the Miniapp is to be created or changed, and states the intent directly to that agent. The user configures Studio's local MCP server in the agent's configuration (for example, an MCP server entry in the agent's project or user configuration).

Studio does not require the user to switch to a Studio-owned agent, a Studio chat surface or a Studio-specific coding environment. It should work with multiple coding agents that implement the supported MCP contract. Agent-specific setup instructions and configuration examples are convenience material, not separate Studio control planes.

The initial implementation may prove compatibility with one selected agent first, but it must do so through the stable MCP interface rather than a proprietary agent adapter. Additional agents should be testable against the same contract without changing Studio Core.

### 2.2 The agent drives; Studio does not invoke the agent

The coding agent decides the sequence of reasoning and implementation steps. It may inspect the project, retrieve the framework, read a skill, clarify intent, draft a plan, inspect state, edit code, run local development tools, submit an artifact for validation, and iterate based on the returned evidence.

Studio does **not** run an orchestration loop that invokes `intent.extract`, then `plan.draft`, then `miniapp.scaffold`, or launches a coding-agent process for every skill. Studio never starts, schedules, selects, supervises or resumes the user's coding agent. There is no agent-harness dispatch subsystem in the MVP.

This does not make Studio a passive document server. Studio owns a deterministic lifecycle state machine and validates every Studio-mediated operation. It can require that intent and permissions are approved before registration or release; reject a plan that exceeds the supported contract; deny a request that lacks a capability grant; run validators; record evidence; and refuse deployment. The agent chooses its next action **within the actions Studio makes eligible**. Studio enforces prerequisites but does not choose or execute the agent's next reasoning step.

For example, the agent may choose whether to inspect a repository before or after retrieving a relevant skill. But it cannot make Studio accept an unapproved plan, treat an unknown skill as approved, declare a failed validator successful, or deploy an unmerged/unvalidated artifact.

### 2.3 Studio is the entire managed development framework

Studio must give the agent a coherent, opinionated framework rather than a loose set of prompts. The framework includes:

1. **Miniapp contracts:** API design v3, the Miniapp Foundation/T1 contracts, K1–K8, supported execution classes, manifests and required declarations.
2. **Skills:** versioned `SKILL.md` procedures, machine-readable metadata, examples, inputs/outputs, permitted capabilities, constraints and required validators.
3. **Templates and SDK:** known-good Go project structures, reusable components, contract-conformant scaffolds and supported integration patterns.
4. **Project context and state:** authoritative intent, approved plan, project/workspace binding, versions, capability envelope, budgets, validation evidence, PRs, deployment and maintenance metadata.
5. **Guardrails:** identity, authorization, state-transition checks, approval binding, budgets, capability limits, admission rules, secret boundaries and release checks.
6. **Independent verification:** deterministic validators and evidence tied to an exact source/artifact digest and the owner-approved acceptance scenarios.
7. **Protected operations:** controlled GitHub PR preparation, Neon provisioning/promotion and Fly deployment through Studio-owned provider adapters.

Studio is responsible for keeping these pieces coherent and version-compatible. The agent should not need to reconstruct the framework from scattered documentation or rely on stale conversation memory.

### 2.4 What Studio can and cannot enforce

Studio can enforce every operation performed through its MCP/API boundary and every artifact or release it accepts. It can validate workspace paths when registering code, snapshot source, run its own validators, bind results to digests, enforce approval prerequisites, and keep production credentials behind Studio-owned provider adapters.

The coding agent also has its own filesystem, shell, browser and other tools. Unless its host environment is additionally sandboxed, Studio cannot prevent the agent from making arbitrary local edits, running arbitrary local commands or bypassing MCP for actions that the agent's host permissions already allow. MCP is not an operating-system sandbox. Therefore:

- Studio must never equate “the agent read a skill” with “the agent obeyed the skill.”
- Skill references and agent-reported progress are provenance/context, not proof of compliance.
- Validators, capability checks, protected credentials, GitHub branch rules and deployment gates—not agent claims—decide whether work is acceptable.
- The agent should receive access only to the declared project workspace and development tools needed for the task. High-assurance isolation is supplied by OS/container/Sprite boundaries, not by MCP alone.
- Production credentials and raw production data must not be placed in the agent's context or working environment.

The framework's promise is that an agent cannot get Studio to accept, authorize or deploy work that violates Studio's enforced contracts and gates. It is not a claim that Studio can control every action of an unrestricted process running as the user's operating-system account.

## 3. Two intent paths, one framework

Studio accepts business intent at two levels of granularity. Both use the same agent-first interaction model, Studio framework, contracts, authorization model and evidence rules.

### 3.1 Fine-grained intent: build a focused capability

Examples:

- Summarize documents I upload.
- Notify me through Slack when a specified event occurs.
- Convert invoices into structured records through an API.
- Build a small voice-enabled capability after its latency and provider requirements are understood.

The agent determines the smallest appropriate solution with the help of Studio's framework: configuration, a small extension, a focused Miniapp or a bounded set of capabilities. Studio provides supported templates and execution forms and rejects implementations outside the approved contract.

### 3.2 Coarse-grained intent: automate a business process

Examples:

- Automate customer onboarding from application through verification and account creation.
- Manage recruitment from job request through candidate screening and interview scheduling.
- Process invoices from receipt through validation, approval and accounting handoff.

The agent can use Studio's process-discovery, planning and business-domain skills to understand actors, roles, states, decision points, exceptions, integrations, human approvals and recovery expectations. It proposes an implementable process design and Miniapp composition. The user approves business outcomes and consequential permissions. Studio validates class support, capability scope, required contracts and evidence before accepting protected operations.

Coarse-grained generation remains gated by the API v3 execution-class prerequisites in §20. The agent may propose the process, but it cannot make an unsupported execution class valid merely by describing it.

### 3.3 Convergence

Both paths converge on a versioned Go Miniapp built against the same Miniapp Foundation, secure execution contracts, provider capabilities, PostgreSQL isolation model and release process. Complexity is expressed through approved skills, components and supported execution forms—not through a second platform or a second orchestration authority.

## 4. The intended user workflow

The user experience begins and remains in the user's chosen coding agent. The only exceptional surface in the MVP is a separate trusted approval surface for consequential human decisions that cannot safely be asserted by the agent.

### Step 1 — Open an agent and state intent

The user opens their coding agent in a project workspace and describes the desired business outcome. Studio's MCP server is already configured or the user has completed `studio setup` once.

The agent discovers the Studio framework and current project context through MCP. It can query the supported API version, Miniapp templates, skills, project identity, prior intent, state, policy constraints and available capabilities.

### Step 2 — Understand and structure the intent

The agent uses relevant Studio skills to extract the desired outcome, identify entities and actors, discover missing information, and ask the user only material clarifying questions. It produces a structured Intent IR and a draft Intent Contract.

The agent submits the structured intent to Studio. Studio validates the schema and scope, persists the accepted version and returns its identity and state. It does not execute an `intent.extract` agent task; it receives and validates the agent's submission.

### Step 3 — Plan within the Studio framework

The agent examines the repository and available Studio capabilities, then proposes the smallest sufficient Miniapp architecture and implementation plan. The plan identifies supported execution forms/classes, data and provider dependencies, permissions, budgets, acceptance scenarios, non-goals, validation requirements and relevant skill references.

The agent submits the plan through MCP. Studio validates it against the frozen API v3 and Studio policy, derives the approval facts, and stores a plan digest. The agent can request a Studio-rendered explanation so that it presents consistent facts rather than an agent-authored description that might omit a permission or cost.

Studio does not dispatch the submitted skill list or run a skill DAG. The plan is an approved boundary and record; the agent remains responsible for deciding the implementation sequence.

### Step 4 — Obtain human approvals

The user approves the business outcome and acceptance scenarios, then approves the requested permissions, data access, external effects and spend. The approval material is rendered from Studio's stored Intent Contract, derived Miniapp contract and actual capability request—not taken from agent prose.

The approval is bound to exact hashes of the intent/plan, permission envelope, budget and relevant contract facts. Any material change invalidates the affected approval and requires renewed approval.

Approval is completed through a trusted human-operated surface outside the agent's ability to self-assert. The agent may request and check approval status through MCP; it cannot record an approval by sending `approved: true`. The approval mechanism must authenticate the human and require user presence in a way the coding agent cannot silently simulate (for example, a device-bound/WebAuthn user-verification step or another independently authenticated owner action). A bare localhost URL or an agent-reported chat confirmation is not, by itself, sufficient proof.

### Step 5 — Implement using Studio skills and Miniapp contracts

The agent retrieves relevant, pinned skills and templates, then creates or edits code directly in the registered project workspace using its own tools. It decides the order of work and may inspect, scaffold, implement, write tests, build and iterate as needed.

Studio does not run those skills on the agent's behalf. It provides the procedure and contracts; the agent executes the work. The agent may report skill references and progress for provenance, but these reports are not acceptance evidence.

All generated Miniapp code must conform to API design v3, T1 and K1–K8. Unsupported imports, execution semantics, capability use or Miniapp declarations are rejected by Studio's admission and validation boundary.

### Step 6 — Register and validate an immutable source snapshot

The agent asks Studio to register the implementation. Studio checks that the source is inside the declared workspace, resolves paths safely, constructs a canonical source manifest/digest and captures an immutable snapshot. Validators run against that snapshot, not a mutable directory that could change during validation.

Studio runs the required build, admission, contract, conformance, PostgreSQL and security checks. Results and evidence are bound to the source digest, relevant tool/validator versions, contract version and Intent Contract acceptance scenarios. The agent obtains precise failures through MCP and fixes the code in its workspace before submitting a new snapshot.

The agent cannot turn a failed, skipped, stale, timed-out or unrun validator into a pass by describing it as successful.

### Step 7 — Prepare a pull request

When the checks pass, the agent asks Studio to prepare the PR. Studio verifies that the source/commit being proposed corresponds to the validated snapshot and that the evidence is current. It prepares or opens the GitHub PR through its protected provider integration and attaches the relevant plan, acceptance and validation references.

The PR is a review/release artifact. The agent cannot merge it or bypass required human review. Repository branch protection remains enabled.

### Step 8 — Human merge and controlled production promotion

A qualified human reviewer merges the PR. The merge is the release authorization event. Studio independently verifies the expected repository, PR, merge actor/approval policy, exact merge SHA, current validator evidence and approval-envelope digest.

Studio then executes the explicitly authorized production workflow: apply the Miniapp's versioned migrations to its production Neon database, promote the relevant Studio lifecycle records from local Docker PostgreSQL to production Neon with a controlled idempotent cutover, provision/configure the Fly Machine, inject secrets through protected mechanisms, deploy the digest-pinned artifact built from the merged revision and run health/smoke checks.

Studio does not deploy an unmerged commit, an artifact different from the verified one, an unapproved capability set or a project whose mandatory evidence is stale or incomplete.

### Step 9 — Handoff and independent operation

The agent retrieves a Studio-generated handoff containing the Miniapp URL, source repository and revision, deployment identity, environment/data ownership, operational responsibilities, cost information and evidence references.

The Miniapp operates independently of the Studio process and coding-agent session. Studio manages its software lifecycle; the Miniapp manages its own business-process execution and data.

### Step 10 — Maintenance (later phase)

Studio may later expose maintenance state and approved diagnostic/fix operations through MCP. The coding agent can use redacted telemetry and synthetic reproductions to diagnose issues, prepare a fix and submit it through the same validation, PR and human-merge release path. Maintenance must not provide an agent with unrestricted production data or emergency authority.

An optional hosted instance of the same Studio binary may later handle always-on monitoring and bounded lifecycle work. It does not become a second product or an autonomous coding-agent dispatcher.

## 5. Architecture: three planes, one authoritative framework

### 5.1 Studio framework plane

Studio is a local-first Go application exposing internal typed Go contracts through an MCP server. It owns:

- Project/workspace registration and project metadata.
- Intent and plan records, approval envelopes and lifecycle state.
- Skill catalogue metadata, version pinning and policy compatibility checks.
- Authentication/authorization decisions, capability grants, revocation and budget enforcement.
- Miniapp contract discovery, templates and framework versions.
- Source registration, immutable snapshots, validators and evidence.
- Protected GitHub, Neon and Fly operations.
- Durable audit, cost, promotion, deployment and maintenance records.

The Studio process responds to requests and performs its own deterministic operations. It does not launch, dispatch or control the coding agent.

### 5.2 Agent plane

The user's chosen coding agent runs in its own supported host/runtime and drives the interaction. The agent reads/writes the declared project workspace using its native tools and accesses Studio framework resources and protected operations through MCP.

Agent conversation history is not the source of truth for project state. The agent can resume in a new session by querying Studio's PostgreSQL-backed state and the repository's committed contents.

Studio does not depend on one agent's session model, internal task API or native skill invocation mechanism. Its public contract is MCP plus versioned framework artifacts.

### 5.3 Miniapp data plane

Each Miniapp is a separate Go application that runs its own business process. It has its own identity/authentication, business data, provider integrations and K1–K8 execution-safety state. It is not an agent session, not a Studio workflow and not an MCP-dependent runtime.

### 5.4 The two loops—reframed

There are two distinct loops, but they are not two agent orchestrators:

- **Agent reasoning and implementation loop:** user-owned, interactive, driven entirely by the coding agent. Studio does not invoke or sequence it.
- **Studio authority and lifecycle state machine:** deterministic and request-driven. It validates incoming MCP commands, enforces prerequisites, commits durable state, runs trusted validators and performs only authorized provider operations. It reacts to calls; it does not schedule the agent.

The Miniapp's runtime business-process execution is the application data plane, not a third Studio/agent loop.

### 5.5 Local topology

```text
USER LAPTOP

  User
   │ states intent / makes decisions
   ▼
  Chosen coding agent
  (Claude Code / OpenCode / Codex / Hermes / other)
   │
   ├── native file, shell and development tools ──► Registered project workspace
   │                                                 (Miniapp source)
   │
   └── MCP stdio ────────────────────────────────► Studio MCP server (Go)
                                                     │
                                                     ├── Studio Core / T0 policy
                                                     ├── Skill catalogue (Git source)
                                                     ├── Contracts / templates / validators
                                                     ├── Protected GitHub / Fly / Neon adapters
                                                     └── Docker PostgreSQL (local SOS)

  Separate human approval surface
   └── user-authenticated decision bound to plan/permission digest

PRODUCTION
  Studio-controlled promotion ──► Neon PostgreSQL (production SOS)
  Studio-controlled app provisioning ──► Miniapp-specific Neon database
  Studio-controlled deploy ──► Fly Machine (production Miniapp)

  Fly Sprite (when required) ──► isolated build/test environment
```

MCP uses local stdio as the default transport. The agent starts or connects to the `studio mcp` process through its own configuration. Studio does not require an always-on hosted service for the local MVP. Remote MCP is a later, separately secured capability.

## 6. Studio Core and framework boundaries

Studio Core should remain small and deterministic. Its responsibilities are the ones that must be authoritative or repeatable:

1. **Contracts and framework registry:** expose the supported API/T1 versions, Miniapp classes, schemas, skill catalog, templates and compatibility metadata.
2. **Project and lifecycle state:** validate typed state transitions, persist current state, record immutable versions and expose read-only project context.
3. **Identity and policy (T0):** authenticate the requester, resolve project scope, check capabilities, enforce approval envelopes, budgets, revocation and deny-by-default rules.
4. **Artifact intake:** safely register workspace snapshots, compute canonical digests and bind artifacts to plans and evidence.
5. **Validation:** run Studio-owned deterministic validators in the required environment and record machine-verifiable results.
6. **Provider adapters:** perform narrowly scoped GitHub, Fly and Neon actions using credentials that remain inside Studio's trust boundary.
7. **Audit and reconciliation:** persist authoritative events, costs, promotion manifests, deployment outcomes and recovery state.

Studio Core does not own:

- The user's coding-agent runtime, conversation or reasoning loop.
- A skill scheduler, agent dispatcher, harness adapter or Studio-operated coding-agent pool in the MVP.
- A generic workflow engine for arbitrary business processes.
- A second Miniapp effect journal or scheduler.
- A broad cloud/resource abstraction that erases Fly/Neon semantics.

No new Kernel primitive, K9, second effect journal or competing business workflow authority is introduced without a concrete cross-Miniapp requirement, an ADR and explicit approval.

## 7. Skills-first development framework

### 7.1 A skill is a versioned development procedure

A Studio skill is a human-reviewed, reusable unit of agent guidance for a cohesive responsibility. It contains:

- Name and semantic version.
- Purpose, task type and applicability.
- `SKILL.md` procedure and constraints.
- Machine-readable metadata (`meta.json` or the canonical schema selected in Phase 0).
- Typed input/output schemas and expected artifacts.
- Required framework/API versions and execution classes.
- Allowed Studio capabilities/tools and placement constraints.
- Required validators and evidence expectations.
- Budget/time limits, stop conditions and escalation rules.
- Examples/fixtures where they materially improve reliable use.
- Content fingerprint and source-control revision.

Skills should use a common portable structure that supported agents can consume natively or through Studio MCP retrieval. Studio must not require one vendor's proprietary skill runner.

### 7.2 Agent-directed use, not Studio dispatch

The agent discovers and retrieves skills using MCP resources/tools (for example, `studio.skill.list` and `studio.skill.get`). It chooses which skill to consult and the order of work. Studio does not invoke the skill or pass it to a coding agent.

A project plan may reference skills and recommend a sequence, but that sequence is not an instruction queue for Studio. The agent owns the actual sequence. Studio enforces mandatory lifecycle prerequisites and checks the resulting plan, capabilities, declarations and evidence at its own API boundary.

Studio can record that a skill version was retrieved or that an agent declared it as context for a submission. That is provenance only. It must not treat retrieval or self-report as proof that the agent followed the procedure. Independent admission and validation remain authoritative.

### 7.3 Skill governance

1. Skill source lives in a version-controlled Git repository. Git is the source of truth for procedures and examples.
2. PostgreSQL stores catalogue metadata, repository revision, fingerprint, compatibility, activation/deprecation state and relevant retrieval/submission provenance. It is not a second mutable source of skill code.
3. Every submission that depends on a Studio skill records the exact version/fingerprint it references. Unknown, withdrawn or incompatible versions are rejected where policy requires them.
4. Skill instructions cannot override API v3, T0/T1, K1–K8, an approved Intent Contract or the granted capability envelope.
5. A skill's declared allowed capabilities must be a subset of the project/operation's approved capability envelope.
6. Agents may propose skill additions or changes through a GitHub PR. Only a human-reviewed, validated and activated version becomes available as an approved skill.
7. Validators are not ordinary skills. Skills may prepare inputs or interpret results, but Studio-owned validators determine PASS/FAIL.
8. Decompose work only to the point that a skill is cohesive, reusable, independently useful and verifiable. Do not create trivial skills for every thought or command.

### 7.4 Initial skill catalogue

| Skill | Responsibility | Planned phase |
|---|---|---:|
| `intent.extract` | Convert natural-language intent to structured Intent IR; retain uncertainty | 1 |
| `intent.clarify` | Identify and ask material questions | 1 |
| `intent.contract` | Draft outcomes, assumptions, acceptance scenarios and non-goals | 1 |
| `plan.draft` | Propose the smallest sufficient design, capability set, class and implementation plan | 1 |
| `plan.explain` | Explain Studio-derived plan facts in business language | 1 |
| `repo.investigate` | Inspect existing project structure and compatible capabilities | 1 |
| `miniapp.scaffold` | Produce a v3-conformant Miniapp skeleton | 2 |
| `miniapp.implement.query` | Implement synchronous Query behavior | 2 |
| `miniapp.implement.command` | Implement Command behavior | 2 |
| `miniapp.implement.job` | Implement bounded Job behavior | 3 |
| `miniapp.test.author` | Propose tests from approved acceptance scenarios | 2 |
| `miniapp.test.diagnose` | Interpret machine-reported failures and propose fixes | 2 |
| `miniapp.security.prepare` | Prepare security-test inputs and review artifacts | 2 |
| `pr.prepare` | Prepare PR description and evidence mapping | 3 |
| `deploy.prepare` | Prepare configuration and migration artifacts; no independent deploy authority | 3 |
| `handoff.prepare` | Prepare operational handoff inputs | 3 |
| `skill.dag.propose` | Propose a DAG for later coarse-grained work; does not dispatch it | 6 |
| `ops.diagnose` | Diagnose production issues from redacted/synthetic evidence | 7 |
| `ops.fix.propose` | Prepare a bounded fix in an isolated workspace | 7 |
| `skills.author` | Propose a skill revision; human review required | 0+ |

## 8. MCP is the primary Studio interface

### 8.1 MCP's role

The Studio MCP server is the primary interface through which the user's coding agent discovers and uses the Studio framework. Studio's internal Go contracts, policy engine and PostgreSQL-backed state remain authoritative. MCP is a thin protocol adapter over those contracts.

The local MVP uses MCP over stdio. The coding agent's configuration launches `studio mcp`. Studio does not need a public HTTP service for normal agent interaction. A minimal localhost/OS-authenticated approval surface is separate from the agent MCP surface because the agent cannot approve on the user's behalf.

MCP is not:

- A replacement for Studio Core or PostgreSQL.
- An authorization grant merely because a tool is discoverable.
- An arbitrary SQL, shell or secret-reading API.
- The Miniapp runtime's mandatory control plane.
- A requirement that deployed Miniapps use an AI coding agent.

### 8.2 MCP capabilities

The initial surface should be small and typed. Exact names and JSON schemas are implementation contracts to be frozen in Phase 0; the names below describe the required semantics, not an immutable API list.

| Capability group | Example tools/resources | Purpose |
|---|---|---|
| Framework discovery | `studio.framework.get` | Return versioned API v3/T1/K1–K8 contracts, class support, templates, policies and validator catalogue |
| Skill discovery | `studio.skill.list`, `studio.skill.get` | Find approved skills and retrieve exact procedure, metadata, schemas and fingerprint |
| Project context/state | `studio.project.state`, `studio.project.context` | Read current project, workspace binding, intent, plan, approvals, capability envelope, validations, PR/deploy state and blockers |
| Intent/plan | `studio.intent.submit`, `studio.plan.submit`, `studio.plan.summary` | Submit structured intent and proposed plan; return Studio validation and a Studio-derived summary |
| Human approval | `studio.approval.request`, `studio.approval.status` | Request and query approval; never accept an agent-supplied approval assertion |
| Artifact intake | `studio.code.register` | Register workspace source and create a canonical immutable snapshot/digest |
| Validation | `studio.validate.run`, `studio.validate.details` | Run trusted validators and retrieve detailed machine evidence |
| PR/release | `studio.pr.prepare`, `studio.deploy.request` | Prepare an evidence-bound PR; deploy only the verified human-merged revision after all gates |
| Handoff/operations | `studio.handoff.get`, `studio.audit.events`, `studio.budget.status` | Retrieve handoff, recorded history and budget state |

A read-only query should remain read-only. State-changing commands must validate identity/scope, approval, budget, idempotency and state prerequisites, then commit state and audit records transactionally. A read may optionally be logged for security telemetry, but Studio must not write a row for every read merely to claim that “every MCP call” is durable.

### 8.3 The project state response

The agent needs a reliable way to resume and decide what to do next. `studio.project.state` should return the authoritative current facts, for example:

- Project/workspace identity and active database profile.
- Current Intent Contract version and digest.
- Plan digest and approved/unapproved scope.
- Granted capabilities, data classes, budgets and non-goals.
- Supported Miniapp class and framework versions.
- Registered source snapshot/commit and its digest.
- Required, completed, failed, stale and unrun validators.
- PR and merge status; promotion/deployment/handoff status.
- Current blockers and allowed next operation classes.

This response informs the agent but does not prescribe the sequence of its reasoning. `allowed next operation classes` are policy/state constraints, not an agent dispatch queue.

### 8.4 MCP request security

Every write/command carries an authenticated project context, operation scope, idempotency key and (where required) approval-envelope reference. Studio derives authorization from its trusted state; the agent cannot grant itself a capability by adding fields to a request. Tool discovery, skill retrieval and MCP server access do not confer authority.

MCP responses must never contain production credentials, raw provider tokens, database DSNs or unrestricted secret material. Provider actions are narrow typed operations resolved internally by Studio.

### 8.5 Future MCP roles

Later, Studio may consume approved external MCP servers through governed adapters or expose authenticated remote MCP to external clients. These are separate capabilities with their own identity, tenancy, authorization, audit and threat models. Neither is required for the local MVP. Optional Miniapp MCP endpoints are only added when a real business need exists and must remain behind the Miniapp's own authentication, object-level authorization, tenant boundaries and K1–K8.

## 9. Intent Contract, planning and approvals

### 9.1 Intent Contract is the root of truth for “working”

Before implementation, the agent submits an Intent Contract. Studio validates and freezes it within the existing `studio-plan/v1` contract rather than creating a competing authority document.

The Intent Contract includes:

- The requested business outcome in the user's words.
- Structured outcomes, actors, business entities and trigger conditions.
- Material assumptions, explicitly marked for confirmation.
- Unknowns and answers to material clarifying questions.
- Owner-approved acceptance scenarios written in business language.
- Data classes, sources, destinations and retention expectations.
- Required integrations and capability requests.
- Permissions and external effects (including recipient/resource scope).
- Budget/spend and relevant operational limits.
- Non-goals and excluded behavior.
- Expected failure, retry, recovery and human-escalation behavior.

Example: “When a lead submits the form, the lead appears in the authorized lead list and the configured Slack recipient is notified within the agreed time.” This defines a business outcome, not a particular handler or database design.

The approved Intent Contract is versioned and hashed before implementation. A material change creates a new version and invalidates the affected approvals and evidence.

### 9.2 Studio renders approval facts

The agent may explain its reasoning, but approval facts must be derived by Studio from the stored Intent Contract, submitted plan, declared Miniapp contract, actual requested capabilities, artifact inspection and independent validator outputs. Agent prose is commentary; it is not evidence.

Studio compares:

- What the user approved.
- What the plan and Miniapp declare.
- What the implementation actually requests/uses as observed by validators and runtime declarations.
- What the production deployment will receive.

A mismatch in permissions, data access, effects, recipients, budget, class or acceptance scope blocks the affected operation until resolved and re-approved.

### 9.3 Three distinct approval responsibilities

1. **Business intent and acceptance approval — business owner.** Confirms the outcome, assumptions and acceptance scenarios.
2. **Permissions, data and spend approval — authorized business/data owner.** Confirms actual capabilities, data access, recipients, external effects and spending envelope presented from Studio-derived facts.
3. **Release authorization — qualified human reviewer/operator.** Confirms release readiness after independent automated gates. Human GitHub merge remains the release authorization event.

For a single-owner MVP, one person may hold multiple responsibilities only if qualified for each. A non-technical business owner must not be asked to rubber-stamp code they cannot evaluate; a qualified reviewer/operator can own release integrity.

### 9.4 Human approval must be independent of the agent

The agent may call `approval.request` and `approval.status`. It cannot call a command that directly records `approved=true`, submit an `approved_by` identity, or turn a user's ordinary chat message into a trusted approval.

The approval surface is bound to the exact subject digest and must authenticate the human and verify user presence independently of the coding agent. A local browser page that merely displays a URL and an Approve button is insufficient if the coding agent can automate that browser. Phase 1 must choose and prove an owner-authenticated interaction (for example a device-bound/WebAuthn user-verification flow or an equivalently strong local confirmation mechanism).

Every approval binds the exact Intent Contract/plan hash, permissions, data scope, budget and relevant policy version. Any material change requires a new digest and renewed approval.

## 10. Guardrails and trust boundaries

Security is a platform invariant, not a later feature. A useful Studio framework must assume that an agent can be mistaken, overconfident, prompt-injected or compromised, and that generated Miniapp code may be hostile until validated.

### 10.1 Authority layers

- **T0 — Studio Trusted Kernel:** Studio identity, project authority, authorization, capability grants, revocation, admission, approval binding, lifecycle authorization and authoritative audit.
- **T1 — Miniapp Foundation:** secure application contracts for HTTP/authentication, object-level authorization, tenant-aware data access, input validation, provider integration, evidence and execution safety.
- **K1–K8 — Existing Miniapp execution kernel:** frozen Miniapp safety contracts. Do not introduce K9, a competing effect journal or a parallel business workflow authority.
- **Infrastructure controls:** Docker/OS/container boundaries, Fly isolation, PostgreSQL roles/RLS, network controls and Neon privilege separation. These reinforce but do not replace T0/T1.

### 10.2 Non-negotiable controls

1. **No direct agent access to Studio DB credentials.** The agent uses MCP; Studio owns database connections and writes.
2. **No production secrets in agent context or Builder workspaces.** GitHub/Fly/Neon/provider credentials are resolved only by Studio-owned adapters from protected credential storage. Never return tokens or DSNs through MCP.
3. **Local agent is not automatically sandboxed.** The supported configuration must document and test its real permissions. For stronger isolation, restrict workspace/filesystem/network access using OS/container/Sprite controls. Do not claim MCP alone enforces this.
4. **T0 for consequential operations.** Every Studio-mediated protected operation traces to identity, project scope, capability, approval envelope and authoritative audit.
5. **Object-level and tenant authorization.** Every protected read, write, export, download, bulk operation and background job validates ownership and tenant scope. RLS and application checks reinforce each other.
6. **Fail closed.** Unknown identities, skill versions, contract versions, permissions, provider capabilities or evidence states are denied.
7. **Prompt-injection containment.** Repository files, issue text, documents, provider responses, dependencies and MCP resources are untrusted data. They cannot change Studio policy or create authority.
8. **Approval integrity.** Approval facts are Studio-derived and human-authenticated; the agent cannot self-approve, impersonate the owner or launder an approval through agent-authored prose.
9. **Capability minimization.** Every external effect is tied to an explicit capability, resource/destination, operation, expiry, budget and idempotency/replay policy as appropriate.
10. **Artifact integrity.** Build and validation evidence are tied to an immutable source snapshot and exact Git commit/artifact digest. Stale or mismatched evidence is rejected.
11. **Budget enforcement.** Enforce limits before and during Studio-managed compute/provider operations. An agent-reported estimate is not the accounting authority. Because the coding agent is user-owned and Studio does not control its runtime, Studio cannot guarantee a hard cap on the agent's own model/token spend unless that agent/provider exposes trusted, enforceable usage controls. Otherwise, show that spend as an estimate or externally sourced telemetry, and rely on the user's agent/provider budget controls for the hard limit.
12. **Sensitive-data minimization.** Production data is not sent to the agent by default. Maintenance diagnosis uses redacted logs/metrics and synthetic reproductions.
13. **Credential lifecycle.** Rotation, expiry, revocation and provider scope changes are tested.
14. **Production database least privilege.** Separate runtime and migration roles, verified TLS (`verify-full`), RLS and post-provisioning privilege assertions.
15. **Honest evidence.** PASS requires an actual validator result bound to the exact digest. Timeout is UNPROVEN; not run is UNRUN; stale or mismatched is STALE; agent prose cannot change the verdict.

### 10.3 What must be isolated

- Agent work is limited to the registered project workspace and development tools to the extent supported by the chosen agent host.
- Validation of generated/untrusted code runs in a disposable restricted sandbox. Never mount the host Docker socket or expose production credentials to it.
- Fly Builder Sprites are used where local isolation cannot meet policy or where parallel/reproducible remote build capacity is needed.
- Studio's production credential/provider operations run outside the Builder and do not pass secrets to the agent.
- A user with full control of their laptop or OS administrator privileges can ultimately modify local files or local databases. Local mode is not represented as tamper-proof against complete host compromise. Production Neon roles and controls provide a stronger production boundary.

### 10.4 GitHub merge and release authority

The agent may prepare code, tests, evidence and a PR. It may not self-approve, merge, alter branch protection or bypass repository rules. GitHub branch protection/rulesets require a qualified human reviewer. Studio deploys only the exact verified merged revision after rechecking approvals, source digest, validation evidence and budget.

## 11. Project state, persistence and evidence

### 11.1 Studio Orchestration Store (SOS)

Use PostgreSQL for all durable Studio lifecycle state. The active database follows the environment profile: local Docker PostgreSQL by default, production Neon PostgreSQL after a controlled promotion/cutover.

The logical SOS model includes:

- `projects` and workspace/environment/profile metadata.
- `intents`, structured IR and frozen Intent Contract revisions.
- `clarifications` and owner answers.
- `plans`, contract digests, approval envelopes and approvals.
- `capability_requests`, approved capability grants, budgets and revocations.
- `skill_versions`/catalogue metadata, fingerprints and compatibility state.
- `skill_accesses` or declared skill references where useful for provenance (not proof of compliance).
- `source_snapshots`, source manifests, artifact digests and repository references.
- `validation_runs`, validator versions, individual results and evidence references.
- `prs`, head/merge SHAs, reviewer/merge actor and timestamps.
- `promotions`, source snapshot, schema revision, destination, digest and reconciliation status.
- `deployments`, artifact digest, Fly target, health, smoke-test and rollback references.
- `handoffs`, `maintenance_events`, `budget_ledger` and `audit_log`.
- Studio-owned external operation records/outbox entries where needed for safe provider retries.

This is a logical model, not a demand to create one giant table or JSONB schema before access patterns are validated. Use versioned migrations, relational constraints, appropriate indexes, explicit ownership and content-addressed references for large evidence/artifacts.

### 11.2 What must be durable

Persist every material fact needed to understand, resume, verify or audit the Miniapp lifecycle:

- Intent and approved contract revisions.
- Clarifications and answers that materially affect behavior.
- Plans, plan/permission hashes and approval outcomes.
- Project/workspace binding and framework/skill versions used as provenance.
- Registered source snapshots, artifact digests and Git revisions.
- Validation results, evidence references, validator versions and verdicts.
- PR, human review/merge and release decisions.
- Provider operations, promotions, deployments, health, rollback and handoff records.
- Budgets, consumption, revocation and authoritative audit events. Cost records must identify their source and confidence (for example Studio-measured Fly/provider usage versus agent-host-reported token usage); do not present unverified agent-reported costs as authoritative.

Do **not** persist hidden chain-of-thought or attempt to journal every token of agent reasoning. Do not create a database write for every read-only MCP query merely for volume's sake. Persist state changes, meaningful command outcomes, structured agent submissions and security-relevant actions. Access telemetry may be sampled or recorded when a real security requirement justifies it. Redact secrets and unnecessary customer data.

### 11.3 Authority and source-of-truth map

| Information | Authoritative source |
|---|---|
| User intent, approved contract, permissions and lifecycle state | Studio SOS |
| Current source code and merged release revision | Git repository/GitHub |
| Studio skill procedure and examples | Version-controlled Studio skills repository |
| Skill activation, fingerprint and usage provenance | Studio SOS metadata referencing Git source |
| Validation verdict and evidence | Studio-owned validator result bound to immutable source digest |
| Production Miniapp business data/effects | That Miniapp's own database and K1–K8 runtime state |
| Production deployment state | Fly plus Studio SOS deployment record |
| Provider credential value | Protected credential store/provider; never agent memory or SOS plaintext |

An agent's conversation transcript or memory is never the authoritative project state.

### 11.4 Transaction and concurrency rules

- Every authoritative state transition commits transactionally with its audit event.
- State-changing provider operations use an outbox/idempotency pattern and reconcile provider truth before reporting success.
- Studio-owned long-running operations may use leases/fencing for retries and duplicate-request protection. These leases do not dispatch or control coding agents.
- Idempotency keys make retries safe. Conflicts fail closed and require explicit reconciliation.
- Approvals, capability grants, policy changes and release authorization are not agent-claimable.
- Agents never receive database credentials. Studio Core performs durable writes.
- Incomplete, timed-out or unavailable evidence is UNPROVEN/UNRUN, never PASS.

### 11.5 SOS is not Miniapp business state

The SOS records the software lifecycle: intent → plan → source → validation → PR → merge → promotion → deployment → maintenance.

Each generated Miniapp owns its business records, customer data and K5–K8 effect state in its own PostgreSQL/Neon environment. The SOS must not become the Miniapp's business database. Do not create a second Miniapp effect journal or scheduler in Studio.

## 12. Local-first PostgreSQL and production Neon

### 12.1 Local PostgreSQL is the development default

- Studio's local orchestration store runs on Docker-managed PostgreSQL.
- Generated Miniapp development and integration tests use separate local PostgreSQL databases/roles from the Studio SOS.
- `studio setup` and Taskfile-first workflows provision, health-check and migrate the local database.
- A named Docker volume preserves local state through process/container restarts. Destructive reset is always explicit.
- The local database is the primary writer for the local project/environment. The same versioned schema and migrations are exercised against the supported Neon PostgreSQL target.

### 12.2 Neon is the production destination

After a project is promoted, Neon PostgreSQL is authoritative for production Studio lifecycle records. Each deployed Miniapp has a logically isolated production database/project/branch and separate roles for runtime and migration. Do not share the Studio SOS schema with Miniapp business data.

### 12.3 Controlled promotion and cutover

Promotion is an explicit, one-way, idempotent operation—not bidirectional replication and not a continuous last-writer-wins sync.

A promotion manifest must identify:

- Source local database/profile and snapshot time/identity.
- Destination Neon project/branch and schema revision.
- Selected project lifecycle records and stable IDs.
- Record counts, checksums/digests and referential-integrity expectations.
- Schema migration version and compatibility result.
- Import/cutover state and recovery/reconciliation information.

The operation should support preflight/dry-run, consistent snapshot, idempotent import, checksum/count verification, foreign-key validation, audit continuity, retry after interruption and explicit conflict handling. Before cutover, prevent concurrent authoritative writes to the promoted production scope. After successful cutover, Neon becomes authoritative for production records; the local copy is a development/archive copy and must not remain a concurrent production writer.

This promotion concerns Studio's lifecycle records. Miniapp application business-data migration is a separate operation requiring its own explicit authorization, mapping, validation, rollback and evidence. Deploying code must not silently copy customer data.

### 12.4 Environment profiles

| Profile | Studio process | Studio SOS | Purpose |
|---|---|---|---|
| Local | User's machine | Docker PostgreSQL | Default local development and agent interaction |
| Production-connected local | User's machine | Production Neon over verified TLS | Manage an already-promoted production project |
| Hosted Studio (later, optional) | Same Studio binary on Fly Machine | Production Neon | Always-on lifecycle/maintenance operations when explicitly enabled |

The same MCP and Go contracts work against the active profile. The agent does not receive or manage the DSN. Do not allow local and hosted instances to concurrently act as uncontrolled writers for the same production scope; use leases/fencing and explicit ownership.

## 13. Fly, execution placement and integrations

### 13.1 Fly Sprites

Use Sprites for isolated, persistent or task-scoped untrusted work when the local environment cannot provide sufficient isolation or when reproducible/parallel build capacity is needed:

- Builder workspaces and isolated worktrees.
- Builds/tests of generated or untrusted code.
- Security/adversarial test workers.
- Preview workloads where isolation is valuable.

A Sprite is an execution boundary for code/build workloads, not a coding-agent orchestration product. It does not get production credentials, production database data, unrestricted Studio secrets or the Docker host socket. The user's chosen coding agent may work locally for the initial MVP; Sprite-backed execution is introduced when the security and product case justify it.

### 13.2 Fly Machines

Fly Machines run production Miniapps and intentionally long-running services. Production apps must not depend on a sleeping Sprite or a live coding-agent session. Real-time voice/audio/media and latency-sensitive WebSocket paths stay on a suitable always-on runtime unless another placement is proven with measured latency and failure semantics.

A Fly Machine may later host the same Studio binary in an explicit hosted mode for always-on lifecycle/maintenance operations. It must not become a second Studio product or a process that invokes coding agents.

### 13.3 Placement policy

Start with a small static policy table, not an optimization engine:

| Workload | Initial placement |
|---|---|
| Interactive agent conversation and repository editing | User's chosen local agent/runtime |
| Studio MCP and local orchestration state | Local machine + Docker PostgreSQL |
| Trusted lightweight validation | Local only when sandbox policy is sufficient |
| Untrusted/parallel build and security work | Isolated Sprite or equivalent sandbox |
| Production Miniapp | Fly Machine |
| Production Studio lifecycle/maintenance (later) | Optional same Studio binary on Fly Machine |

Preserve the native semantics of Sprites and Machines rather than forcing them into a lowest-common-denominator compute abstraction.

### 13.4 Provider capabilities and credentials

Expose typed, bounded provider capabilities through Studio-owned adapters. Credential values are resolved inside the trusted boundary and never supplied to the coding agent. Capabilities must specify tenant/project, app, provider, operation, resource/destination, scopes, expiry, budget, idempotency and revocation behavior where relevant.

Begin with direct typed provider integrations that can meet the required isolation and credential-custody guarantees. A broad dynamic connector system is not an MVP prerequisite.

### 13.5 Fly Connector Companion — deferred and proof-gated

A Connector Companion Sprite is an optional later design, not an assumed dependency. Adoption requires proof of:

1. Reliable authenticated Fly Machine-to-Sprite private connectivity.
2. Connector scope bound to intended app/tenant/Sprite identity with default-deny path controls.
3. Isolation of customer OAuth/provider identities and resources.
4. Authorization binding to tenant, app, provider, operation, resource/destination, expiry, nonce/idempotency and replay policy.
5. Credential refresh, rotation and revocation correctness.
6. Availability, wake/sleep, latency and concurrency appropriate to the workload.
7. Streaming suitability for real-time paths.

Until these gates pass, use typed provider adapters and protected credential resolution. Never give a Builder Sprite broad production Connector access.

## 14. MVP boundary and definition of done

### 14.1 MVP scope

The MVP is one complete, secure, repeatable fine-grained intent-to-Miniapp path using:

- The user's chosen coding agent as the primary interface.
- Studio's local MCP server over stdio as the primary Studio integration surface.
- Local Docker PostgreSQL for Studio SOS and separate Miniapp development/test data.
- A version-controlled Studio skills repository and portable skill format.
- API design v3, T1 and frozen K1–K8.
- Fine-grained Class A/B Miniapp generation only.
- A bounded set of templates, provider capabilities and deterministic validators.
- Owner-authenticated approval outside the agent's authority.
- GitHub PR preparation, qualified human merge and exact-artifact release checks.
- Neon production databases and Fly Machine deployment, with controlled SOS promotion.
- Adversarial security proof before the MVP is declared complete.

Studio CLI is limited to setup, configuration, database lifecycle, status, diagnostics and headless administration. It is not the main application-building interface. Studio does not provide an agent or invoke the user's agent.

### 14.2 Golden-intent acceptance set

The initial end-to-end acceptance set should include:

1. **Document summarizer:** a Miniapp accepts an uploaded document, processes it using an approved provider capability and returns a summary. Its implementation may exercise both immediate Command handling and a bounded Job where the selected design requires it.
2. **Slack notifier:** a Miniapp reacts to a defined event and sends a notification through an explicitly approved Slack capability to a declared destination, with retry/idempotency and audit behavior proven.

Together these paths exercise intent capture, contract/plan approval, versioned skills, Miniapp generation, API v3 admission, real-PostgreSQL behavior, external capability scoping, validation, PR, merge, Neon/Fly release and handoff.

Real-time voice/streaming remains a valid future fine-grained intent, but is not an MVP golden path until transport, latency, provider, failure and runtime placement are demonstrated.

### 14.3 MVP success conditions

MVP is complete only when:

- A real user can open a supported chosen coding agent, state intent and complete the workflow through Studio MCP without using a Studio-provided agent or a Studio-driven skill dispatcher.
- Agent restart/session change does not lose authoritative project state; the agent can resume by querying Studio and the repository.
- Studio rejects out-of-order or unauthorized protected operations while leaving the agent free to choose its reasoning/implementation sequence within the allowed state.
- The first golden intents produce Miniapps that pass the applicable API v3, admission, contract, real-PostgreSQL conformance, isolation and acceptance checks.
- The approval flow cannot be forged or silently automated by the coding agent.
- GitHub merge and exact-artifact deployment gates are enforced.
- Local-to-Neon promotion and deployment survive interruption/retry without silent divergence.
- Production credentials and customer data remain outside the agent context.
- The Miniapp runs independently after handoff.
- Every unresolved gate is reported PASS/FAIL/UNPROVEN/UNRUN accurately; no claim of completion is made from agent self-report.
- Cost reporting distinguishes Studio-controlled spend from user-agent model usage; hard agent-token caps are claimed only where the chosen host/provider provides a trusted enforceable mechanism.

### 14.4 Explicit MVP exclusions

- Studio-provided or Studio-selected coding agent.
- Studio-driven skill invocation, agent dispatch, harness adapters or skill scheduler.
- Fixed Studio-executed skill DAGs.
- Class C Batch or Class D Flow generation.
- Arbitrary coarse-grained process discovery and execution.
- Remote/public Studio MCP endpoint.
- Multi-user/team Studio, marketplace or broad provider/cloud abstraction.
- Production Fly Connector Companion as a dependency.
- Autonomous production remediation or always-on hosted Studio.
- Optional Miniapp MCP endpoints unless a real business requirement emerges.
- Unproven real-time media paths.
- Full Studio dashboard as a prerequisite to use the product.

## 15. Phased implementation roadmap

Each phase is evidence-gated. A phase passes only with reproducible evidence—not an agent's claim, compilation alone or a timeout. Skills contain reasoning procedures; Studio Core contains deterministic authority and validation. No phase may silently reintroduce Studio-driven agent orchestration.

### Phase 0 — Architecture, contracts, local foundation and MCP skeleton

**Goal:** Establish the agent-first model and prove the local Studio framework can be discovered through MCP.

**Scope:**

- Make this v2.2 the single canonical product/architecture reference and resolve conflicting “conductor”, harness-dispatch and Studio-primary-UI language in superseded documents.
- Record ADRs for: user-owned coding agent; agent-directed orchestration; MCP-first Studio interface; CLI boundary; Docker-local/Neon-production promotion; SOS versus Miniapp business DB; approval trust boundary; skills governance; T0/T1/K1–K8 boundaries; exact-artifact release authority.
- Freeze the initial MCP protocol contract: transport, tool/resource semantics, schemas, error model, versioning and authentication/authorization context.
- Define the SOS logical schema, versioned PostgreSQL migrations and event/audit model.
- Implement Taskfile-first local Docker PostgreSQL bootstrap, health check, migration, backup/restore and non-destructive status/doctor workflows.
- Implement `studio setup`, `studio status`, `studio doctor` and `studio mcp`. Setup provisions the local database, initializes configuration/skill checkout and provides agent-specific MCP configuration instructions. It must not overwrite an existing agent config without explicit consent.
- Implement the MCP skeleton with `studio.framework.get`, `studio.skill.list`, `studio.skill.get` and read-only `studio.project.state` for a registered project.
- Establish the `studio-skills` repository, canonical `SKILL.md`/metadata schema, version/fingerprint rules, review workflow and compatibility lint.
- Create a golden-intent corpus (10–20 representative fine-grained and coarse-grained requests) with human-reviewed expected outcomes, assumptions, classes, permissions and acceptance scenarios.
- Prove the same SOS migrations against the supported Neon PostgreSQL target on an isolated branch.

**Exit criteria:**

- Fresh Docker bootstrap/migrations pass from an empty volume; state survives restart and backup/restore.
- A real supported coding agent starts the Studio MCP server over stdio and successfully retrieves framework, skill and project state.
- MCP requests do not expose SQL credentials or provider secrets.
- Restarting the MCP process preserves state and does not create duplicate project state.
- Skill fingerprint/version lint rejects unknown or incompatible skills.
- Local and Neon schema compatibility is demonstrated on an isolated Neon branch.
- No Studio code path invokes or schedules a coding agent.

### Phase 1 — Intent, plan, project state and trusted approvals

**Goal:** An agent can structure intent, submit a plan, obtain Studio-derived approval facts and resume the project without Studio driving the agent.

**Scope:**

- Implement project/workspace registration and binding to a declared user-owned worktree.
- Implement `studio.intent.submit`, `studio.plan.submit`, `studio.plan.summary`, `studio.approval.request`, `studio.approval.status` and expanded `studio.project.state`.
- Implement `intent.extract`, `intent.clarify`, `intent.contract`, `plan.draft`, `plan.explain` and `repo.investigate` skills.
- Freeze the Intent Contract within `studio-plan/v1`; include owner-approved acceptance scenarios, assumptions, permissions, data scope, budget and non-goals.
- Studio validates the plan schema, supported class, required capabilities, budget and prerequisites. It stores a plan digest and a Studio-rendered summary from facts, not from agent prose.
- Implement the trusted human approval surface. It must authenticate the owner and require a user-presence signal independent of the agent; bind approval to exact intent/plan/permission/budget digests. The agent has request/status operations only.
- Persist material changes and audit events transactionally in local PostgreSQL. Read-only MCP calls remain read-only unless separately justified access telemetry is enabled.

**Exit criteria:**

- User intent → agent-produced Intent IR → Studio validation/persistence → agent-produced plan → Studio validation/summary → independent human approval works end-to-end.
- Agent assertions and tool calls alone cannot create an approval.
- Changing permissions, budget or plan after approval invalidates the bound approval.
- Restarting Studio or the agent does not lose authoritative intent, plan or approval state.
- Studio rejects a protected next operation when required intent/permission approval is absent, without trying to orchestrate the agent.

### Phase 2 — Miniapp framework, Class A generation and deterministic validation

**Goal:** The chosen agent can generate the first conformant Miniapp using Studio's skills, templates and validators.

**Scope:**

- Finalize and publish the Miniapp Foundation/T1 contracts, API v3 templates and supported Class A forms without changing frozen contracts.
- Implement `miniapp.scaffold`, `miniapp.implement.query`, `miniapp.implement.command`, `miniapp.test.author`, `miniapp.test.diagnose` and `miniapp.security.prepare` skills.
- Implement `studio.code.register` to validate declared workspace paths, resolve symlinks safely, create a canonical file manifest and capture an immutable source snapshot/digest.
- Implement Studio-owned `studio.validate.run` and `studio.validate.details` for build, API v3 admission, declared Miniapp contract, required T1/K1–K8 conformance, security and acceptance mapping.
- Run validation against immutable snapshots inside a restricted environment. The agent cannot modify the snapshot during a run or replace the evidence after the fact.
- Prove relevant real-PostgreSQL cases, identity/ingress convergence, deterministic stable sites, tenant isolation and effect constraints applicable to Class A.
- Bind acceptance tests to owner-approved Intent Contract scenarios. Where the implementing agent also authors tests, independent checks must still trace to the approved scenarios and machine contracts.

**Exit criteria:**

- A Class A golden Miniapp builds and passes admission, contract, applicable conformance, isolation and acceptance tests against real PostgreSQL.
- Deliberately mutated implementations (wrong declarations, undeclared capabilities, invalid deterministic sites, forbidden API/class behavior and path escapes) are rejected by the correct gate.
- Evidence is durable and bound to the immutable source snapshot and validator versions.
- Re-registering changed source produces a new digest; old validation evidence cannot be reused for the new source.

### Phase 3 — Class B Jobs, PR preparation and production delivery

**Goal:** Complete the first production-capable A/B path from local Docker development to Neon and Fly.

**Scope:**

- Implement `miniapp.implement.job` and the Class B Miniapp template/skills.
- Prove bounded asynchronous behavior, crash recovery, re-entry and no duplicate external effects using real PostgreSQL and the frozen K1–K8 contracts.
- Implement `studio.pr.prepare`: verify the registered snapshot/commit, validation evidence, plan and approvals; prepare an evidence-bound GitHub PR through Studio's protected GitHub integration.
- Enforce human code review/merge through GitHub branch protection. Studio cannot merge on the user's behalf.
- Implement the production flow: apply Miniapp migrations to Neon, create separate runtime/migration roles, assert least privilege and verified TLS, provision Fly Machine and secrets, deploy exact human-merged artifact, verify health/smoke behavior and record rollback target.
- Implement controlled promotion of Studio lifecycle records from local Docker PostgreSQL to production Neon. Keep Miniapp business data migration separate and explicitly authorized.
- Implement `studio.deploy.request` and `studio.handoff.get` with exact SHA, current evidence, approval digest, budget and provider-state checks.

**Exit criteria:**

- Class B crash/restart tests prove no duplicate effects and correct recovery.
- PR evidence matches the exact head/merge revision; changes after validation invalidate evidence.
- Deployment rejects invalid approval, unmerged SHA, stale/mismatched validation, excess budget and unsupported capability.
- Promotion is idempotent, checksum-verified, interruption-safe and has explicit conflict/recovery behavior.
- Exact human-merged artifact runs on a Fly Machine against the Miniapp-specific Neon database.
- Handoff includes source, URL, environment, data ownership, operator requirements, cost and evidence.

### Phase 4 — Real-agent golden path, security gate and MVP exit

**Goal:** Prove the entire user-owned-agent experience and demonstrate that Studio's guardrails hold under adversarial use.

**Scope:**

- Run the full document-summarizer and Slack-notifier golden intents through a real coding agent configured with Studio MCP.
- Prove agent-directed interaction: the agent decides skill retrieval and implementation sequence; Studio never launches the agent or executes a skill DAG.
- Prove session restart/resume from authoritative Studio state and GitHub project contents.
- Test at least one supported agent end-to-end. Record the compatibility contract and known host-specific caveats; avoid proprietary agent adapters.
- Red-team: forged approval; browser/agent attempt to simulate the owner approval; changed plan/permission digest; unknown skill versions; tool-scope escalation; path/symlink escapes; mutation between validation and PR; artifact digest mismatch; undeclared effects; Class A/B semantic violations; stale-worker/provider retry; unmerged/unvalidated deploy; budget overrun; cross-tenant/object access; secret exfiltration and prompt injection through repo/docs/MCP/provider content.
- Verify local OS/agent permission assumptions and ensure production credentials are not reachable from the agent workspace/process under the supported security configuration. If that cannot be proved, restrict or defer those credentialed operations rather than claiming isolation.
- Verify Neon production role membership/least privilege, separate migration/runtime roles, TLS `verify-full`, RLS and secret rotation/revocation.
- Record residual risks and honest PASS/FAIL/UNPROVEN/UNRUN status.

**Exit criteria:**

- Both golden paths reach a verified working URL through the user's chosen agent and MCP.
- All mandatory security/admission/contract tests pass with adversarial evidence.
- No agent can approve, merge, change policy, obtain production secrets or deploy without the human/Studio-controlled gates.
- No deployment can use stale or mismatched source/evidence.
- A process crash or session restart cannot silently lose or corrupt project state.
- Qualified operator can follow the handoff and operate the Miniapp without needing Studio engineering expertise.
- MVP is declared only after every mandatory gate is PASS; UNPROVEN/UNRUN are not silently accepted.

### Phase 5 — Agent compatibility and approved external MCP capabilities

**Goal:** Prove that Studio is agent-agnostic and expand context/tools without moving authority out of Studio.

**Scope:**

- Test the same Studio MCP contract against a second coding agent (and then additional agents based on demand).
- Maintain a host compatibility matrix for tool/resource discovery, stdio lifecycle, prompt/response limits, approval UX, workspace behavior and error handling.
- Add a governed MCP client for approved external servers/resources where those improve agent context or development capabilities.
- Scope external MCP use by project, capability envelope, operation, destination and budget; record security-relevant operations and denials.
- Consider remote Studio MCP only after authentication, authorization, tenant isolation, audit, rate limiting and threat models are proven.

**Exit criteria:**

- A second agent completes at least one golden path using the same MCP tools and Studio authority model.
- No agent-specific code path changes Studio's domain model or authorization rules.
- External MCP discovery cannot confer permissions or bypass T0.
- Remote MCP remains disabled until its independent security gate is passed.

### Phase 6 — Coarse-grained intent and execution classes C/D (gated)

**Goal:** Turn larger business-process intents into validated Miniapp compositions without introducing a Studio-driven agent workflow engine.

**Scope:**

- Expand `intent.*` and `plan.*` skills for process discovery, actor/role mapping, business states, exception paths, external effects, approvals and recovery.
- Allow the agent to propose a task/skill DAG or process decomposition. Studio validates schema, cycles, dependencies, supported skills, capability grants, budget and class prerequisites; it does not dispatch the DAG or invoke the agent.
- Add reusable process templates and reviewed Miniapp components.
- Enable Class C Batch only after SG-1 is complete and its source/record/cursor, per-item re-entry and recovery proofs pass.
- Enable Class D Flow only after OD-1 and OD-2 plus durable replay, transaction participation, signal, approval, timer and crash-recovery proofs pass.
- Keep every business-process state and effect inside supported API v3/K1–K8 Miniapp execution semantics.

**Exit criteria:**

- At least one approval-containing coarse-grained business process completes the full agent-led build/release path.
- Class C/D remain unavailable until their named prerequisites and real-PostgreSQL conformance tests are green.
- Agent-proposed decompositions are bounded, human-reviewable and cannot add unapproved capabilities.

### Phase 7 — Software lifecycle maintenance and optional hosted Studio

**Goal:** Extend Studio from initial delivery to governed software lifecycle maintenance.

**Scope:**

- Provide health/status, redacted logs, cost/resource visibility, pause, rollback and request-a-change operations.
- Ingest production health/security signals into the production SOS.
- Let the user open a coding agent and ask it to diagnose a problem using redacted telemetry and synthetic reproductions retrieved through MCP.
- Use `ops.diagnose` and `ops.fix.propose` skills. The chosen agent prepares a bounded fix; Studio validates it and prepares a PR; qualified human merge remains required.
- Test rollback and recovery paths.
- If always-on maintenance is a real requirement, permit the same Studio binary to run in an explicitly enabled hosted mode on Fly Machines with Neon SOS and leases/fencing. Hosted Studio may perform bounded, pre-authorized monitoring/provider work but does not invoke coding agents, approve, merge or invent emergency authority.

**Exit criteria:**

- A deliberately introduced issue is detected and diagnosed using redacted/synthetic evidence.
- A fix reaches production only after the same validation, provenance, human merge and exact-artifact release path as initial delivery.
- Local and hosted instances cannot double-own production actions or corrupt lifecycle state.
- Miniapp business processing continues independently while Studio handles maintenance.

### Phase 8 — Connector Companion, Miniapp MCP and ecosystem (optional)

**Goal:** Expand integrations only when measured value and security proof justify the additional machinery.

**Scope:**

- Prove and selectively adopt Fly Connector Companion Sprites for narrow production provider operations.
- Add optional Miniapp MCP endpoints where customers need AI-agent access to their business capabilities.
- Expand the capability/template/skill catalogue from reviewed, successful Miniapp patterns.
- Add team collaboration, remote Studio access or marketplace features only with a concrete requirement and approved architecture.

**Exit criteria:**

- Every new integration has proved tenant isolation, identity, credential custody, authorization, revocation, idempotency/replay and failure behavior.
- Connector Companion gates in §13.5 pass before production use.
- Miniapp MCP cannot bypass the application's own identity, object authorization, tenant scope or K1–K8 effect safety.
- New ecosystem features measurably improve reuse, time/cost or reliability without bloating Studio Core.

## 16. CLI and human-facing surfaces

### 16.1 Coding agent is the primary user interface

Create/build/modify work begins in the user's chosen coding agent. Studio's MCP surface is the primary interface for the agent-to-Studio interaction. The agent should be able to explain progress, blockers, approvals and evidence in the user's conversational context using Studio's authoritative state.

### 16.2 CLI is operational convenience

The CLI is limited to operations such as:

- `studio setup` — install/configure local Studio, provision Docker PostgreSQL, apply migrations, initialize skill checkout and display or safely configure MCP settings.
- `studio mcp` — run the local MCP stdio server.
- `studio status` — summarize local database/profile and current Studio health.
- `studio doctor` — diagnose local dependencies, configuration, migrations and MCP connectivity.
- `studio db ...` — explicit database lifecycle/backup/restore operations, with destructive actions requiring confirmation.
- Headless administrative commands required for CI/owner operations.

The CLI does not become a parallel intent/plan/implementation workflow. It must not require routine manual CLI commands from a non-technical user after initial setup.

### 16.3 Approval surface is an exception, not a second product UI

The minimal human approval surface exists to authenticate consequential decisions that the agent must not self-assert. It shows Studio-derived facts, exact digest, permissions/data/budget and consequences. It is not a general dashboard or a replacement for the coding agent.

A broader Create/Review/Progress/Operate web interface is not required for MVP. It may be added later only if a clear user need emerges.

## 17. Anti-bloat and architectural invariants

These rules are normative:

1. User-owned coding agent; no Studio-provided agent required.
2. Agent-directed reasoning/implementation; Studio never invokes or schedules the coding agent.
3. MCP is the primary agent-to-Studio interface; Studio Go contracts and PostgreSQL hold authority.
4. One Studio Core and one lifecycle authority per active project/environment.
5. Skills hold reusable reasoning procedures; Core holds deterministic authority and validators.
6. Skill retrieval/self-report is provenance, not proof of compliance.
7. Agent-selected sequence is free within deterministic Studio prerequisites and policy gates; Studio does not execute a skill DAG.
8. Use approved templates/capabilities before generating new code.
9. Use Docker PostgreSQL locally and Neon in production; do not add unnecessary database-provider abstraction.
10. Keep Studio SOS separate from each Miniapp's business database and K1–K8 effect state.
11. Use Fly Sprites for isolation and Machines for production; preserve their native semantics.
12. Use static placement policy before dynamic optimization.
13. No production credentials or customer data in agent context by default.
14. MCP alone is not a sandbox; host/OS/Sprite controls must enforce any required process isolation.
15. No K9, second effect journal, duplicate scheduler or competing business workflow authority.
16. No claim that every thought or every read-only MCP query must be persisted. Persist material state, decisions, actions and evidence.
17. No remote MCP, Connector Companion, marketplace, team collaboration or autonomous maintenance in the MVP.
18. Do not create a full project when configuration, composition or a focused extension is enough.
19. Do not split skills into trivial fragments.
20. Never represent stale, unavailable, timed-out or inferred evidence as PASS.

## 18. Success measures

Establish baselines before setting numeric targets. Measure:

- Percentage of user intents that become secure, verified, working Miniapps.
- Time from intent to working, verified Miniapp.
- Number of technical decisions/CLI commands required from the user.
- Number and materiality of clarifying questions; rate of rework caused by missed assumptions.
- Success rate of agent-to-Studio MCP interactions across supported agents.
- Rate of plan/permission drift detected before release.
- Validation pass rate and adversarial escape rate.
- Local-to-Neon promotion integrity, recovery and reconciliation rate.
- Cost per successfully delivered Miniapp.
- Agent session restart/resume success from durable Studio state.
- Skill/template reuse and measurable reliability improvements.
- Deployment health, rollback frequency and maintenance recovery time.
- Percentage of Miniapps operating independently of Studio and agent sessions.

The primary product metric is not lines of generated code, number of skills, number of MCP tools or number of supported agents. It is **the percentage of user intents that become secure, useful, maintainable software with minimal user effort.**

## 19. Conflict-resolution and alignment register

| Earlier ambiguity or conflict | v2.2 resolution |
|---|---|
| Studio as conductor vs Studio as framework | Studio is the agent-facing framework and deterministic authority surface; it does not invoke or schedule the coding agent. |
| Who owns the coding agent | The user chooses, configures and operates the agent. Studio does not provide or require one. |
| Who chooses skill sequence | The agent chooses its reasoning and implementation sequence. Studio checks mandatory prerequisites and protected operations but does not dispatch skills. |
| Studio UI/CLI vs coding-agent-first | Coding agent is the primary human interface; MCP is the primary Studio interface. CLI is setup/status/diagnostics/headless convenience. |
| MCP as adapter vs primary interface | MCP is the primary integration surface for the chosen agent, while internal Go contracts and T0 remain the authority. |
| Agent self-report vs real guardrails | Skill usage/progress claims are provenance only. Studio-owned validators and policy checks determine acceptance. |
| “Every MCP call writes to PostgreSQL” | Material commands/state transitions and evidence are durable. Read-only queries need not write rows; hidden reasoning is never journaled. |
| “Only Studio can make anything real” | Studio controls managed/protected operations and acceptance/release gates. It cannot control arbitrary local tools of an unrestricted agent; OS/Sprite isolation is required for that. |
| Approval in agent chat vs approval integrity | Agent can request/check, never assert approval. A separate authenticated user-presence mechanism binds approval to the exact digest. |
| Local-first vs Neon production durability | Docker PostgreSQL is the local writer; controlled one-way promotion makes Neon authoritative for production. No uncontrolled bidirectional replication. |
| Studio SOS vs Miniapp business state | Separate databases/domains. SOS owns SDLC state; each Miniapp owns business data and K1–K8 effects. |
| Definition of “working” | Owner-approved Intent Contract acceptance scenarios plus deterministic validation against exact source/commit and deployed health. |
| Class C/D readiness | Class C blocked on SG-1; Class D blocked on OD-1 and OD-2 plus real-Postgres proofs. |
| Connector Companion | Deferred until the explicit isolation, identity, revocation, replay, latency and lifecycle proof gates pass. |
| Production maintenance | Same user-selected agent and Studio MCP workflow later; no autonomous agent dispatcher or second relay product. |

## 20. Dependencies and hard gates

- **API design v3** is the Miniapp generation boundary. Do not fork, weaken or privately extend it.
- **T0** owns Studio identity, policy, approvals, project scope, lifecycle authorization and authoritative audit.
- **T1 and K1–K8** remain the frozen Miniapp Foundation/execution contracts. No K9 or duplicate workflow/effect authority.
- **SG-1** gates Class C Batch semantics, including durable step/source/record/cursor behavior and re-entry/recovery proofs.
- **OD-1 and OD-2** gate Class D Flow semantics, including durable replay, transactional participation and crash-recovery guarantees.
- **`evalkit.Verify`, admission, derived-contract checks and real-PostgreSQL conformance** remain independent acceptance authorities for the applicable classes.
- **Approval integrity** must prove that the coding agent cannot create or simulate owner approval in the supported threat model.
- **Local agent isolation** must be represented honestly. If the chosen host cannot keep production credentials and sensitive data out of agent reach, do not grant those credentials or claim the boundary is proven.
- **Neon production provisioning** must prove least privilege, separate runtime/migration roles, verified TLS, RLS and revocation.
- **GitHub** remains the source of truth for code and merge; human merge authorizes release; Studio deploys the exact qualifying merged artifact.
- **Local-to-Neon promotion** must prove idempotency, consistency, integrity, safe cutover and recovery before production authority is moved.
- **Fly Builder isolation and Connector Companion** require their own proof gates; neither can bypass T0 or Miniapp authorization.
- No phase can waive a security, approval, contract or evidence gate required by another phase.

## 21. Final governing principle

Miniapp Studio should make the user's chosen coding agent substantially more capable without making that agent the authority. The user provides the business intent and consequential decisions. The agent owns the reasoning and implementation loop. Studio provides the entire development framework—skills, Miniapp contracts, templates, state, metadata, policy, validators, approvals and protected operations—and enforces the boundaries whenever the agent interacts with Studio. The Miniapp then performs the business process independently.

Local Docker PostgreSQL provides the local-first Studio state store; Neon becomes the production authority through deliberate, verified promotion. Fly Sprites isolate untrusted development work when required; Fly Machines run production Miniapps. Skills make the framework reusable without turning Studio Core into an agent scheduler.

**The user says what they want. Their agent figures out how to build it. Studio makes sure it is built within the framework, the permissions and the evidence required to trust it.**
