> SUPERSEDED — provenance only. The governing vision is `vision2.2.md`
> (implemented per `plan2.md`). Do not cite this file as authority.
> Content below preserved byte-identical.

# Miniapp Studio — Vision and Phased Implementation Plan v2.1

**North star:** *Intent is the interface. Software is the outcome.*

**Product definition:** Miniapp Studio is a local-first, agent-powered software lifecycle orchestrator. Users express business intent; coding agents provide the reasoning and implementation; Studio coordinates and governs the work; generated Miniapps execute the business processes; Fly and PostgreSQL infrastructure provide the execution machinery.

**Version:** 2.1 — consolidated canonical vision and phased plan  
**Status:** Proposed canonical direction for post-v0.1.0 development. This document supersedes the earlier `vision.md`, `vision2.md`, `vision_adversarial_review.md` and `vision_mvp_implementation_plan.md` as the single consolidated reference. It retains compatible decisions, resolves conflicts and incorporates the latest local-PostgreSQL clarification. It does not itself authorize repository changes or implementation.

---

## 1. Executive vision

Miniapp Studio should let a person describe a business outcome in ordinary language and receive working, secure, maintainable software without having to become a software engineer, database administrator, AI-agent operator or DevOps engineer.

The user should not need to decide which framework, execution class, database, coding-agent harness, cloud resource, deployment topology, retry strategy or integration transport to use. Studio determines the simplest sufficient solution, explains consequential business decisions, obtains the necessary approvals, coordinates implementation, verifies the result, provisions the required infrastructure, deploys the approved artifact and continues to steward the software through its lifecycle.

The defining division of responsibility is:

- **Coding agents are the brains:** they reason, investigate, design, plan, implement, test, diagnose and recommend. They are replaceable workers, not authorities.
- **Miniapp Studio is the conductor:** it owns user intent, durable orchestration state, policy, approvals, budgets, task coordination, execution placement, validation, release eligibility, deployment records and software lifecycle coordination.
- **Studio-generated Miniapps are the hands:** they are deterministic Go applications that execute the customer's business processes independently of Studio and coding-agent sessions.
- **Fly and PostgreSQL are the machinery:** Fly Sprites provide isolated execution; Fly Machines run production applications; Docker-managed PostgreSQL is the local-first database; Neon PostgreSQL is the production database and durable production destination.
- **Agent skills are the primary units of reasoning work:** the SDLC is decomposed into versioned, scoped, reusable skills. Studio Core remains small and deterministic.

Studio is an **intent-to-software platform**, not an intent-to-agent-execution platform. The product is not an MCP server, a coding-agent framework, a cloud dashboard or a generic workflow engine. Those technologies are means, not the product.

## 2. Two intent paths, one platform

Studio accepts business intent at two levels of granularity. Both paths use the same platform, contracts, security model, generation lifecycle and delivery process.

### 2.1 Fine-grained intent: build a focused capability

The user asks for one useful capability or a small application:

- Summarize documents I upload.
- Notify me through Slack when a specified event occurs.
- Create an API that converts invoices into structured records.
- Build a voice agent for customer inquiries.
- Create a customer-support assistant.

Studio should first look for an existing approved capability, template or Miniapp that can be configured or composed. It should not start a coding agent or create a complete software project when a smaller approved solution is sufficient.

The result may be a focused Miniapp or an extension of an existing Miniapp.

### 2.2 Coarse-grained intent: automate an entire business process

The user describes an outcome spanning multiple operations, states, integrations and exceptions:

- Automate customer onboarding from registration through activation.
- Qualify leads, prepare proposals, notify sales and schedule follow-up.
- Process invoices, detect discrepancies, request approval and update accounting.
- Automate recruitment from application through interview scheduling and evaluation.

Studio must discover the actual process, business rules, decision points, exceptions, permissions and acceptance criteria. The result is a complete business-process Miniapp composed from focused capabilities and appropriate execution classes.

### 2.3 Convergence

These are not separate products. Both paths converge on:

1. Intent understanding and an approved Intent Contract.
2. A solution plan and approval envelope.
3. A validated task/skill graph.
4. Agent-led implementation against the frozen Miniapp API contract.
5. Independent functional, contract, conformance and security validation.
6. Human-authorized release through GitHub.
7. Exact-artifact deployment and handoff.
8. Software lifecycle maintenance.

The MVP proves the fine-grained path first. The coarse-grained path follows after the Class C/D prerequisites and their acceptance proofs are satisfied.

## 3. The local-first operating model

### 3.1 Normative definition: local PostgreSQL first

**Local-first means Studio runs locally and uses a Docker-managed local PostgreSQL database as its default database.** It does not mean that local Studio must connect to Neon for ordinary local development or orchestration.

The local database is the authoritative store for the local Studio environment. It contains the local project's durable SDLC records: intents, plans, approvals, task graphs, skill invocations, agent execution results, events, evidence, artifact metadata, budgets and audit records.

The default local experience should work without provisioning a cloud control plane:

- Studio runs as a local Go application.
- PostgreSQL runs locally through the repository's Docker/Compose and Taskfile workflow.
- Local schema creation and upgrades use the same versioned migrations as production.
- Local records survive Studio restarts and machine reboots through persistent Docker volumes and documented backup/restore.
- The user can create, inspect, plan, build, test and resume work locally.
- Hosted model inference and external services may still require connectivity; the local control experience and local state store do not.

Local PostgreSQL is not a disposable in-memory test substitute. It is the durable database for the local environment. Tests that claim database correctness must use real PostgreSQL.

### 3.2 Neon is the production destination

Neon is the production PostgreSQL platform for:

1. The production Studio Orchestration Store after a project or Studio workspace is promoted to production.
2. Each generated Miniapp's production business data, isolated from Studio's orchestration records.

The same PostgreSQL schemas and migration contracts must run against local Docker PostgreSQL and Neon. Avoid provider-specific SQL unless deliberately encapsulated and tested.

**Promotion is not continuous bidirectional replication.** Local-to-Neon movement is a controlled, versioned, idempotent promotion/import operation. There must never be two writers silently competing for the same production state.

### 3.3 Local-to-Neon promotion and cutover

When a project is approved for production, Studio performs a controlled promotion:

1. Freeze the local promotion snapshot at a known project revision and schema version.
2. Create or select the target Neon project/branch and provision the required least-privilege roles.
3. Apply the same versioned migrations to Neon.
4. Export the promotable Studio project state in a versioned manifest. Include stable IDs, approved Intent Contracts, plans, approvals, task/attempt summaries, structured agent events, evidence references, budgets, audit records, source/skill fingerprints, PR/merge references and artifact digests as applicable.
5. Exclude secrets, credentials, raw model chain-of-thought, transient process memory, local caches, temporary files and unnecessary sensitive payloads. Store artifact references and digests rather than large binaries.
6. Import idempotently into Neon using stable identifiers and promotion IDs. Do not silently overwrite conflicting rows.
7. Verify schema version, row counts, foreign-key integrity, hashes, audit continuity, approvals, artifact references and required invariants.
8. Record the promotion manifest, source snapshot digest, destination identity and validation evidence.
9. Cut the production project over so Neon becomes the authoritative store for its production lifecycle. Future production lifecycle changes are written to Neon, not independently to local PostgreSQL.
10. Retain the local source snapshot as a development/recovery record; do not delete it as part of promotion.

For an already-promoted project, local Studio may connect to the production Neon store as an authenticated client when operating on production lifecycle state. If disconnected, it may continue local planning or local development in its own local environment, but it must not present queued or stale state as a committed production action. Conflicts require explicit reconciliation, never last-writer-wins overwrite.

This promotion design applies to Studio orchestration records. Generated Miniapp business data is separate: development uses local Docker PostgreSQL; production uses that Miniapp's Neon database. Moving actual customer/business data is a distinct, explicitly authorized migration, not an automatic side effect of deploying code.

### 3.4 Same engine, environment profiles

Studio should have a small number of explicit profiles, not an elaborate deployment matrix:

| Profile | Process location | Orchestration DB | Purpose |
|---|---|---|---|
| Local | User's machine | Docker PostgreSQL | Default development and owner-operated Studio |
| Production-connected local | User's machine | Production Neon, over authenticated TLS | Operate an already-promoted production project |
| Hosted Studio (later, optional) | Fly Machine | Production Neon | Explicit always-on lifecycle operation |

Hosted Studio is the same Go binary and contracts in a different execution location, not a second product or a separate relay architecture. It is deferred beyond the MVP. It must use Neon leases/fencing and restricted roles so concurrent local and hosted workers cannot both own the same task.

Local mode is initially a single-owner trust domain. Local audit data is durable but cannot be described as tamper-proof against an owner or attacker with full host/database control. Production authority requires stronger credential custody, role separation, audit protection, backups and controlled access in Neon.

## 4. Three planes and two orchestration loops

Preserve the simple three-plane model:

### 4.1 Studio control plane — the conductor

A local-first Go application responsible for:

- Receiving and tracking user intent.
- Enforcing the deterministic lifecycle state machine.
- Persisting orchestration state to the active PostgreSQL profile.
- Enforcing identity, authorization, approval envelopes, budget limits and revocation.
- Building and leasing bounded task graphs.
- Dispatching skills through agent-harness adapters.
- Selecting execution placement using a small policy table.
- Running or invoking machine-owned validators.
- Managing GitHub, Fly and Neon through typed provider adapters.
- Recording evidence, provenance, releases, deployments and maintenance events.

Studio Core is intentionally small. Reasoning, interpretation, implementation and diagnostic procedures are skills. Deterministic authority and acceptance cannot be delegated to skills.

### 4.2 Generation plane — coding agents as replaceable brains

OpenCode is the initial harness. Codex, Hermes and other harnesses may be added through adapters after the first complete path is reliable.

Harnesses differ in session lifecycle, structured events, question/answer behavior, cancellation, resume, tool permissions and artifact reporting. Each adapter must pass a conformance suite. A harness that cannot support a required security or lifecycle property is not treated as equivalent.

Agents receive bounded task context, pinned skills, an explicit budget and short-lived scoped capabilities. Their workspaces are isolated. They produce diffs, structured outputs, test results, artifact references and recommendations. They do not own Studio state, policy, approval, release authorization or deployment authority.

Multiple agents may collaborate on larger work, but Studio owns the task graph, dependency management, concurrency, worktree isolation, shared context, integration and acceptance.

### 4.3 Miniapp data plane — generated software as the hands

Each Miniapp is a deterministic, versioned Go application that executes the customer's business process independently of Studio and agent sessions.

In production:

- Fly Machines run the application and its long-running services.
- Neon PostgreSQL stores that Miniapp's business state.
- The Miniapp uses the frozen API design v3 and Miniapp Foundation/T1 contracts.
- K1–K8 provide the existing Miniapp execution-safety foundation.
- Provider integrations are typed, bounded and authorized.

A Miniapp is not an embedded coding agent, a permanent OpenCode/Codex/Hermes session or an MCP-dependent runtime. AI may be used as an application capability, but the business behavior, authorization, state, side effects and recovery must be deliberately implemented and bounded.

### 4.4 Two orchestration loops

- **Outer loop:** Studio's durable lifecycle and authority loop. It owns plans, task state, approvals, budgets, leases, evidence, release and reconciliation.
- **Inner loop:** a coding agent's temporary reasoning and implementation loop. It works within one bounded assignment and returns structured results.

The agent loop never becomes a second durable orchestrator. Miniapp runtime business execution is the data plane, not a third Studio/agent orchestration loop.

## 5. Studio Core: small deterministic responsibilities

Keep Studio Core limited to the capabilities that must be deterministic and authoritative:

1. **Lifecycle and persistence:** typed state transitions, PostgreSQL access, migrations, transaction boundaries, idempotency, task leases and fencing.
2. **Authority and policy:** identity, scope, approvals, capability checks, revocation, budget gates, actor attribution and audit.
3. **Harness dispatch:** adapter contract, bounded session start/stop, event ingestion, task-scoped local API, cancellation and recovery.
4. **Validation and evidence:** invoke trusted validators, verify their provenance and bind their outputs to the exact plan, source revision and artifact.
5. **Provider and placement adapters:** small typed interfaces for local PostgreSQL, Neon, Fly Sprites, Fly Machines, GitHub and MCP. Preserve native Sprite/Machine differences; do not force them into a lowest-common-denominator cloud abstraction.

No bespoke reasoning subsystem is needed for intent interpretation, planning, implementation, test diagnosis, skill authoring or production diagnosis. Those are skills.

Do not add a new Kernel primitive, K9, a second effect journal, a second scheduler or a second Miniapp workflow authority. The Studio Orchestration Store is a distinct domain for software-factory lifecycle records; it does not replace each Miniapp's K5–K8 business-effect journal.

## 6. Skills-first implementation model

### 6.1 A skill is the principal unit of agent work

A skill is a versioned, human-reviewed unit with:

- Name and semantic version.
- Task types and purpose.
- Typed input and output schemas.
- Required context and artifacts.
- Allowed tools/capabilities and placement requirements.
- Budget and timeout limits.
- Validators that must be invoked.
- Stop conditions, failure behavior and escalation triggers.
- A procedure and prompt instructions.
- A content fingerprint recorded for every invocation.

Skills live in a version-controlled skills repository using the `SKILL.md` convention. Git is the source of truth for skill source. The active PostgreSQL store records skill catalog metadata, version, repository revision, fingerprint, deprecation state and every pinned invocation. Do not make Neon a second mutable source of skill code.

Decompose as far as it creates a cohesive, independently useful, testable and reusable responsibility. Do not split work into trivial one-line skills merely to maximize the count. Excessive skill boundaries create invocation latency, coordination overhead and brittle DAGs. Start with cohesive skills and split when reuse, verification or failure isolation justifies it.

### 6.2 Skill governance

1. Skill instructions cannot override API v3, T0/T1, K1–K8, the approved plan or the authorization envelope.
2. `tools_allowed` for a skill must be a subset of the task's explicitly granted capabilities. Studio validates this before dispatch.
3. Every task pins an exact skill version and fingerprint. Attempts record that pin for reproducibility.
4. Agents may propose skill changes through GitHub PRs. They cannot self-approve or activate skill versions.
5. A new reusable procedure should normally begin as a skill. Core code is added only when determinism, trust or repeatable infrastructure integration requires it.
6. Validators are not merely skills. Skills may prepare inputs, invoke validators and interpret results, but Studio-owned machine validators independently determine acceptance.

### 6.3 Initial skill catalog

| Skill | Responsibility | Initial phase |
|---|---|---:|
| `intent.extract` / `intent.compile` | Convert user language into structured Intent IR; preserve unknowns | 1 |
| `intent.clarify` | Ask only questions that materially affect behavior, implementation, access or cost | 1 |
| `intent.contract` | Draft outcome, assumptions, acceptance scenarios, non-goals and constraints | 1 |
| `plan.draft` | Propose capabilities, execution classes, architecture and task/skill graph | 1 |
| `plan.explain` | Produce the plain-language business explanation from validated plan facts | 1 |
| `repo.investigate` | Discover existing code, templates and approved capabilities | 1 |
| `skill.dag.propose` | Later: propose a DAG for novel/coarse-grained requests | 6 |
| `miniapp.scaffold` | Create a v3-conformant application skeleton | 2 |
| `miniapp.implement.query` | Implement synchronous query behavior | 2 |
| `miniapp.implement.command` | Implement state-changing command behavior | 2 |
| `miniapp.implement.job` | Implement bounded background work | 2 |
| `miniapp.test.author` | Propose acceptance and regression test cases from the Intent Contract | 2 |
| `miniapp.test.diagnose` | Interpret machine-reported test failures and propose fixes | 2 |
| `miniapp.security.prepare` | Prepare bounded artifacts and inputs for the Studio security suite | 2 |
| `pr.prepare` | Prepare diff, evidence mapping, provenance and PR description | 2 |
| `deploy.prepare` | Prepare deployment configuration and migration plan | 3 |
| `handoff.prepare` | Produce operator instructions, ownership and evidence packet | 3 |
| `ops.diagnose` | Diagnose production issues using redacted/synthetic context | 7 |
| `ops.fix.propose` | Implement a bounded fix in an isolated workspace | 7 |
| `skills.author` | Propose a new skill or revision; human review required | 0 |

`validate.*` operations remain machine-owned deterministic validators even where there is a companion skill to explain or repair their failures.

## 7. Intent Contract, planning and approvals

### 7.1 Intent Contract is the root of truth for "working"

Before implementation, Studio freezes an Intent Contract inside the existing `studio-plan/v1` contract rather than creating a competing authority document.

The Intent Contract includes:

- Original outcome in the user's words.
- Structured outcome and business entities.
- Assumptions made by Studio, explicitly labeled for confirmation.
- Unknowns and material clarifying answers.
- Owner-approved acceptance scenarios in business language.
- Data classes and data sources involved.
- Required integrations and proposed capabilities.
- Permissions and external effects.
- Budget/spend ceilings and relevant resource constraints.
- Non-goals and out-of-scope behavior.
- Applicable failure, retry, recovery and human-escalation expectations.

Example: "When a lead submits the form, it appears in the lead list and an authorized Slack recipient is notified within the agreed time." This is a business acceptance scenario, not an implementation instruction.

The Intent Contract is frozen and hashed before code generation. A material change creates a new version and may require re-approval.

### 7.2 Studio, not the agent, renders approval facts

The agent may explain its proposal, but the facts shown for approval must be computed by Studio from the Intent Contract, derived Miniapp contract, actual artifact and validator outputs. Agent prose is clearly marked as commentary and never constitutes proof.

Studio compares:

- What the user approved.
- What the implementation actually declares and uses.
- What the independent validators observed.
- What the deployment will actually run.

Any mismatch in permissions, data access, external effects, capability grants, budget or acceptance scope blocks release pending resolution.

### 7.3 Three approvals, three responsibilities

1. **Business intent and acceptance approval — business owner.** Confirms the requested outcome, assumptions and acceptance scenarios.
2. **Permissions, data and spend approval — data/business owner.** Confirms actual capabilities, data access, recipients, external effects and budget shown from Studio-derived facts.
3. **Release authorization — qualified human release operator.** Confirms release readiness after independent automated gates. GitHub human merge remains the release authorization event.

For the single-owner MVP, the owner may hold all three roles only when qualified to make the release decision. For non-technical customers, the business owner can approve intent and permissions while a designated qualified operator/reviewer authorizes the release. A non-technical user must never be asked to rubber-stamp a code diff they cannot evaluate.

## 8. State, persistence and evidence

### 8.1 Studio Orchestration Store (SOS)

Use PostgreSQL for the full durable SDLC state. The active database follows the environment profile: local Docker PostgreSQL before production; Neon PostgreSQL after production promotion.

The logical schema should cover:

- `projects` and environment/profile metadata.
- `intents`, structured IR and frozen Intent Contract revisions.
- `clarifications` and owner answers.
- `plans`, approval envelopes, hashes and approvals.
- `tasks`, dependencies, placement, budgets and leases.
- `task_attempts`, harness, skill pins, session references, timestamps, exit reasons and costs.
- `agent_events`, append-only structured progress and tool/action summaries.
- `evidence`, validator identity/version, verdict and references to raw evidence.
- `artifacts`, digests, SBOM/provenance references and repository revisions.
- `prs`, head/merge SHAs, merge actor and timestamps.
- `promotions`, source snapshot, destination, schema revision, digest and reconciliation status.
- `deployments`, artifact digest, Fly target, health and rollback references.
- `maintenance_events`, classifications and disposition.
- `budget_ledger`, limits, usage and breach records.
- `audit_log`, actor, action, object, envelope hash and timestamp.
- `skill_versions` / catalog metadata and `skill_invocations`.

This is a logical model, not a mandate to create one oversized table or schema before validating access patterns. Use migrations, constraints, explicit ownership and indexes. Keep sensitive or large data out of JSONB rows where a content-addressed artifact reference is more appropriate.

### 8.2 What must be durable

Persist every fact needed to understand, resume, verify or audit the SDLC:

- User intent and approved contract revisions.
- Clarification questions and answers.
- Plans and their exact approval envelope/hash.
- Task graph, state transitions, attempt identities and leases.
- Skill and harness version/fingerprint.
- Structured agent outputs, execution results, tool/action summaries, relevant progress events, exit status and cost/usage.
- Validator results and evidence references.
- Artifact digests, SBOM/provenance and source commit references.
- PR, human merge and release decisions.
- Environment provisioning, promotion and deployment records.
- Budgets, consumption, revocations and authoritative audit events.

Do **not** persist hidden model chain-of-thought. Persist structured decisions, agent deliverables, execution metadata, event summaries and evidence—not private reasoning traces. Redact secrets and unnecessary personal/customer data from logs and records.

### 8.3 Transaction and concurrency rules

- Every authoritative state transition is committed transactionally with its audit event.
- Task claims use leases and monotonically increasing fencing tokens. Stale workers cannot advance task state.
- Idempotency keys make retries/replay safe.
- Approvals, policy changes and release authorizations are human/Studio-Core-only and never worker-claimable.
- Agent processes never receive database credentials. They communicate through Studio's task-scoped local API with short-lived tokens bound to project, attempt, approved envelope hash, permitted operations, expiry and budget.
- Studio Core performs the durable writes.
- Local command outboxes may queue external actions when the network is unavailable, but they are not a competing database of record. Every action is replayed idempotently and reconciled before being reported as complete.
- A timeout, incomplete transcript or unavailable test is UNPROVEN/UNRUN, never PASS.

### 8.4 Studio state is not Miniapp business state

The SOS records the factory's lifecycle: intent → plan → task → evidence → release → deployment → maintenance.

Each generated Miniapp owns its own business data and K5–K8 effect state in its own PostgreSQL/Neon environment. Do not put customer business records into the Studio SOS and do not create a second Miniapp effect/workflow journal in Studio.

## 9. Fly, Docker and Neon execution model

### 9.1 Local Docker PostgreSQL

- Default database for Studio's local orchestration state.
- Default database for generated Miniapp development and integration tests.
- Started, migrated, checked and backed up through Taskfile-first workflows.
- Use a persistent named volume; make destructive reset an explicit owner action.
- Test fresh bootstrap, migrations, upgrades, restart/recovery and local-to-Neon compatibility.
- Keep the PostgreSQL major version and migration semantics aligned with the supported Neon production target.

### 9.2 Fly Sprites

Use Sprites for isolated, persistent or task-scoped untrusted execution:

- Coding-agent Builder workspaces.
- Task-isolated worktrees and parallel implementation.
- Builds and tests of generated/untrusted code when local sandbox restrictions are insufficient.
- Security/adversarial test workers.
- Preview workloads where isolation is valuable.

Builder Sprites never receive production database credentials, production provider credentials or unrestricted access to Studio secrets. Use dev-only resources and narrowly scoped network access. A prepared Builder checkpoint may reduce startup time, but it must not contain secrets or mutable shared authority.

### 9.3 Fly Machines

Use Machines for production Miniapp execution and intentionally long-running services. Keep real-time voice, audio, media and latency-sensitive WebSocket paths on Machines unless a different execution substrate has proven suitable. Production applications must not depend on a sleeping Sprite or a live coding-agent session.

A Fly Machine may host the same Studio binary in a future optional hosted mode for always-on lifecycle work. That is deferred; it is not the default Studio control plane and does not create a separate cloud orchestration product.

### 9.4 Neon PostgreSQL

Use Neon for:

- Production Studio orchestration state after controlled promotion.
- Each generated Miniapp's production business database.
- Isolated staging/verification branches when proving production migration compatibility.

Provision least-privilege roles deliberately and assert their memberships/privileges after creation. Never assume a newly created role is least-privileged. Require verified TLS, environment separation, migration discipline, tenant-aware RLS and independent cross-tenant tests.

### 9.5 Execution placement v1 is a policy table

Do not build a machine-learning placement engine or general-purpose cloud scheduler. Start with deterministic policy:

| Activity | Default placement |
|---|---|
| Intent intake, review, plan approval | Local Studio + local Docker PostgreSQL |
| Intent/planning reasoning | Initial supported coding agent/model; local interaction, hosted inference permitted |
| Repository investigation and code generation | Builder Sprite worktree by default for untrusted code; local only for explicitly safe/lightweight tasks |
| Unit/build tests | Restricted local container or Builder Sprite according to trust and workload |
| PostgreSQL integration tests | Local Docker PostgreSQL first; Neon branch for production-compatibility proof where necessary |
| Security/adversarial tests | Isolated Sprite/CI environment with no production credentials |
| Local Miniapp development | Local process/container + local Docker PostgreSQL |
| Production Miniapp | Fly Machine |
| Production Miniapp database | Dedicated Neon project/branch and least-privilege role |
| Real-time voice/media | Fly Machine unless streaming and latency proof justifies otherwise |
| Production maintenance diagnosis | Redacted/synthetic evidence to an isolated Builder Sprite |

Every placement decision and reason is recorded in the task attempt. The skill may state placement requirements, but Studio policy has final say.

## 10. Integration, provider capabilities and MCP

### 10.1 Typed capabilities first

Generated Miniapps should use small typed application capabilities such as `SlackNotifier.SendEscalation`, `DocumentSummarizer.Summarize` or `CustomerDirectory.Lookup`. They should not receive generic HTTP proxies or unrestricted provider SDK access by default.

Studio resolves approved providers and credentials through constrained runtime adapters. Credentials are never put into prompts, MiniappSpec, source, artifacts, logs or Builder Sprites.

### 10.2 Fly Connectors and Connector Companion

Fly Connectors are useful credential-mediated infrastructure, but discovery is not authorization and Connector access is not business-level user authorization.

The target architecture may use a dedicated Connector Companion Sprite for production Connector access when its proof gates pass. It must have no coding agent, Builder checkout or unrestricted shell; it exposes only narrow typed, application-specific operations. The Miniapp authorizes the user and object; the Companion validates the delegated capability; the Fly Connector supplies the provider credential.

This is not an MVP dependency. Start with the constrained typed provider transport and protected runtime credential resolution. Adopt Connector Companion only after proving:

- Machine-to-Sprite private connectivity, authentication and lifecycle behavior.
- Independent tenant/customer provider connection isolation in the intended Fly organization topology.
- Binding of delegated requests to tenant, app, provider, operation, resource/destination, expiry and replay protection.
- Credential refresh and revocation.
- Latency, availability, wake/sleep and concurrency suitability.
- Streaming suitability for any real-time use case.

If native Connector isolation cannot represent separate customer identities safely, use a suitable isolation boundary or app-owned credential broker. Never share a provider connection across tenants as a convenience.

### 10.3 MCP is an adapter, not the product or authority

MCP should improve harness portability and external interoperability without becoming Studio's control plane, authorization system, durable workflow engine or mandatory Miniapp runtime dependency.

Use MCP in three possible roles, introduced progressively:

1. **Studio/agents consume approved MCP servers:** governed discovery and access to approved contextual resources and tools.
2. **Studio exposes an agent-facing local MCP server:** a thin adapter over internal Go contracts and the task API, exposing scoped project context, approved plans, task status/reporting and evidence submission. Requests are proposals; Studio authorization decides.
3. **External clients consume Studio via remote MCP:** deferred until authentication, authorization, tenancy, audit and remote threat models are independently proven. Expose business-level Studio operations, not raw infrastructure administration.

Optional Miniapp MCP endpoints may be generated only when a real business use case requires them. They remain behind each Miniapp's authentication, object authorization, tenant boundaries and K5–K8 effect safety.

MCP tool discovery does not grant authority. A tool being visible to an agent does not mean the agent may exercise it. GitHub merge, policy changes, approvals, production secrets and deployment remain Studio/human-controlled. Critical Fly/Neon provisioning stays behind deterministic provider adapters and T0 authorization.

## 11. Security and trust model — mandatory from the first MVP path

Security is a platform invariant and a condition of every phase, not a later feature.

### 11.1 Authority boundaries

- T0 owns Studio identity, project/tenant authority, authorization, approvals, capability grants, revocation, admission, lifecycle authorization and authoritative audit.
- T1 provides secure-by-default application contracts: authentication, object-level authorization, tenant-aware data access, validation, provider integration and reusable execution safety.
- Existing Miniapp Kernel K1–K8 remain frozen. No K9, no parallel workflow/effect journal and no T1 expansion without a concrete reuse case and approved contract change.
- Fly, Docker/OS, network boundaries and PostgreSQL roles reinforce application-level controls; none replaces them.

### 11.2 Non-negotiable controls

1. **No production credentials in agents or Builders.** Agents never get direct Neon, Fly, provider-secret or orchestration database credentials.
2. **T0 for consequential actions.** Every action traces to identity, project scope, a human-approved envelope and authoritative audit.
3. **Object-level and tenant authorization.** Every protected read, write, export, download, bulk operation and background job enforces object ownership and tenant scope. RLS and application checks reinforce each other.
4. **Fail closed.** Unknown skill versions, contracts, permissions, provider capabilities, identities or evidence states are denied, not downgraded to warnings.
5. **Prompt-injection containment.** Repository contents, dependencies, issue text, provider responses, documents and MCP resources are untrusted data. They cannot create authority or alter policy.
6. **Task-scoped capabilities.** Agent tokens are short-lived and bound to project, task, attempt, approval-envelope hash, permitted tools/actions, budget and expiry. Revocation takes effect.
7. **No approval laundering.** Studio renders approvals from contract-derived facts and independent validation evidence. Agent-authored summaries are commentary only.
8. **Artifact supply-chain evidence.** Pin dependencies, record SBOM/provenance, sign or otherwise attest trusted builds as designed, and deploy the exact digest of the human-merged artifact.
9. **Effect safety.** Use the frozen API v3 and K1–K8 contracts. UNKNOWN effects are reconciled or held, not blindly retried. No second journal.
10. **Budget enforcement.** Enforce time/token/compute/spend limits before and during execution; kill or hold on breach and record the event.
11. **Sensitive-data minimization.** Do not send production data to coding agents. Maintenance diagnosis uses redacted telemetry and synthetic reproductions unless a separately approved data-handling design explicitly allows more.
12. **Credential lifecycle.** Rotation, revocation and provider scope changes are tested, not assumed.
13. **Production DB least privilege.** Use separate runtime and migration roles, verified TLS, RLS and post-provisioning privilege assertions.
14. **Evidence is honest.** PASS requires an actual successful validator result bound to an exact source/artifact fingerprint. Timeout is UNPROVEN; not run is UNRUN; stale evidence is STALE.

### 11.3 Release authority

Agents may investigate, implement, test, prepare evidence and open PRs. They may not approve plans, change authority, self-approve validation, merge, or bypass gates.

Human GitHub merge remains the release authorization event. Studio deploys only the exact qualifying artifact built from the human-merged revision and records the provenance and deployment evidence.

## 12. MVP boundary and success definition

### 12.1 MVP scope

The MVP is one complete, secure, repeatable fine-grained intent-to-Miniapp factory using:

- One owner-operated local Studio.
- Local Docker-managed PostgreSQL for Studio orchestration state and Miniapp development/testing.
- One initial coding-agent harness: OpenCode, behind an adapter contract.
- Versioned skills for intent, planning, scaffolding, implementation, test support and PR preparation.
- Fine-grained intents and Class A/B operations only.
- The v3 API contract, fail-closed admission, derived-contract comparison and applicable real-PostgreSQL conformance tests.
- Fly Builder Sprite isolation for untrusted implementation/validation workloads when required.
- Neon production database provisioning and controlled local-to-production promotion.
- Fly Machine deployment of the exact human-merged artifact.
- A complete evidence-backed handoff.
- The full security envelope from the start.

### 12.2 Golden-intent acceptance set

The initial falsifiable end-to-end test set is:

1. **Document summarizer:** "Summarize documents I upload." The generated Miniapp ingests a document through an approved command and processes it through a bounded background job using a typed provider capability. Local Docker PostgreSQL is used first; production state is moved to Neon through the controlled promotion path.
2. **Slack notifier:** "Notify me on Slack when X happens." The generated Miniapp records the trigger and invokes a bounded background job through a typed Slack capability. The permission, target recipient/channel, effect behavior and budget are approved explicitly.

A voice agent remains a valid fine-grained intent, but real-time voice/streaming production execution is not a required MVP golden path until latency, provider, transport and failure semantics are proven.

### 12.3 MVP exclusions

Do not include these in the first complete golden path:

- Class C Batch and Class D Flow generation.
- Coarse-grained workflow discovery and arbitrary agent-designed DAGs.
- Multiple coding-agent harnesses.
- Public/remote Studio MCP endpoint or mandatory MCP in generated Miniapps.
- Production Fly Connector Companion as a dependency.
- Autonomous production remediation or an always-on maintenance relay.
- Multi-user/team Studio, marketplace or broad provider/cloud abstraction.
- A large infrastructure dashboard or customer-visible compute/database controls.
- Real-time media paths whose service behavior has not been proved.

MVP does not mean security can be skipped. The MVP is not complete until the security and acceptance gates pass.

## 13. Phased implementation roadmap

Every phase has evidence-based exit criteria. A phase does not pass by agent self-report, compilation alone or a timeout. Work is decomposed into skills wherever reasoning is involved; Core changes are limited to deterministic authority, persistence, dispatch, adapters and validators.

### Phase 0 — Canonical contracts, local PostgreSQL and skill foundation

**Goal:** Resolve the architecture and prove the data foundation before building orchestration features.

**Scope:**

- Establish this v2.1 document as the single canonical vision and retire conflicting wording from earlier vision drafts.
- Record ADRs for: local Docker PostgreSQL as the local default; Neon as production destination; controlled one-way promotion and cutover; Studio-vs-Miniapp state separation; maintenance boundary; MCP as adapter; and approval/release responsibilities.
- Define the Studio Orchestration Store logical schema and versioned migrations.
- Build Docker/Compose + Taskfile-first local PostgreSQL bootstrap, health check, migration, test, backup and restore paths.
- Prove the schema/migrations work against the supported Neon PostgreSQL target on an isolated branch.
- Design and prototype the promotion manifest/import contract: stable IDs, schema version, counts, checksums, audit continuity, idempotency, conflict detection and rollback/recovery.
- Establish the versioned `studio-skills/` repository, metadata schema, review process, fingerprints, pinning and tool-scope linting.
- Create a golden-intent corpus (10–20 examples) with manually annotated expected IR, assumptions, execution classes, capabilities and permissions.
- Draft ADRs for SG-1, OD-1 and OD-2. These are prerequisites for later Class C/D work, not reasons to block Class A/B MVP work unless their interfaces are implicated.

**Exit criteria:**

- Fresh local Docker bootstrap and migrations pass from an empty volume.
- Local database survives restart and backup/restore is verified.
- Local schema passes compatibility tests against an isolated Neon branch.
- A representative local orchestration snapshot promotes idempotently to Neon with validated counts, hashes and referential integrity; a repeated promotion is safe; conflicts fail closed.
- Every state transition in the schema design has an audit representation.
- Skill governance lint rejects unknown versions and tool grants broader than task grants.
- Golden-intent corpus has human-reviewed expected outputs.
- The five adversarial structural findings (S1–S5) have explicit closure evidence or a documented phase gate.

### Phase 1 — Minimal local Studio conductor and intent skills

**Goal:** A local user can describe intent, get a structured interpretation and approved plan, and resume the work durably in Docker PostgreSQL.

**Scope:**

- Implement the small Go Studio Core: lifecycle state machine, local Postgres store, transactional audit, task graph and leases/fencing, budget checks, policy/approval envelope and local task API.
- Add the local CLI and a minimal localhost web experience with four user-facing surfaces: Create, Review, Progress and Operate (Operate may initially show basic local status).
- Implement the initial OpenCode harness adapter and its conformance tests for start/stop, structured progress, questions, cancellation, artifact return, process failure and recovery behavior where supported.
- Implement skills `intent.extract`, `intent.clarify`, `intent.contract`, `plan.draft`, `plan.explain` and `repo.investigate`.
- Freeze the Intent Contract inside `studio-plan/v1`; show owner-approved acceptance scenarios, assumptions, permissions, data access, budget and non-goals.
- Persist skill versions/fingerprints, attempts, structured outputs, costs, events and approvals to local PostgreSQL.
- Keep raw model reasoning transient; persist structured outputs and auditable events only.
- Add budget pre-checks and active enforcement.

**Exit criteria:**

- An ordinary-language intent produces a structured Intent IR and frozen Intent Contract.
- The owner can approve business requirements and permissions from Studio-derived facts.
- The plan/task graph and all skill attempts/events/results are durable in local PostgreSQL.
- A Studio restart can resume from the last committed task state without duplicate dispatch or lost evidence.
- The OpenCode adapter conformance suite passes; unsupported harness behavior is surfaced rather than simulated.
- Agents cannot obtain database credentials or perform actions outside their task-scoped token.

### Phase 2 — Generation skills and the v3 acceptance contract

**Goal:** Generate the first Class A/B Miniapps safely against the frozen Miniapp API contract.

**Scope:**

- Implement `miniapp.scaffold`, `miniapp.implement.query`, `miniapp.implement.command`, `miniapp.implement.job`, `miniapp.test.author`, `miniapp.test.diagnose`, `miniapp.security.prepare` and `pr.prepare`.
- Restrict generation to API v3 registration forms and declarations. Do not let agents invent execution mechanics or private extensions.
- Integrate fail-closed admission checks, `miniapp contract --check`, derived-contract comparison, and the applicable `evalkit.Verify`/conformance suite.
- Prove the relevant v3 cases on real PostgreSQL, including identity/ingress convergence, Job re-entry/kill-and-restart, Class A bounds, tenant isolation and deterministic stable sites.
- Bind acceptance scenarios to the plan and validation suite. Where the same agent writes implementation and tests, independently derive or review the acceptance checks from the owner-approved Intent Contract.
- Record source revision, skill fingerprints, generated contract digest and validator versions in the evidence store.
- Use local Docker PostgreSQL first for development and integration testing. Execute generated/untrusted code only in a disposable restricted sandbox (no production secrets, no host Docker socket, bounded filesystem/network); if the local sandbox cannot satisfy the required isolation policy, do not execute that code locally—use the Builder Sprite path introduced in Phase 3.

**Exit criteria:**

- Both golden intents produce functioning Class A/B Miniapps.
- Each Miniapp passes build, admission, derived-contract, applicable conformance and security checks against real PostgreSQL.
- Deliberately mutated examples (wrong LogicalKey, undeclared capability, replay-unsafe time/randomness, missing Version, out-of-scope tool request) are rejected by the correct machine gate.
- The PR contains evidence bound to the exact head commit and artifact inputs.
- Agent-reported success without re-verified validator evidence is rejected.

### Phase 3 — Fly Builder isolation and production infrastructure pipeline

**Goal:** Turn a locally generated and validated Miniapp into a production application without asking the user to configure infrastructure.

**Scope:**

- Add a small deterministic placement policy: local for interaction and lightweight trusted tasks; Sprite for isolated untrusted agent/build/test work; Machine for production Miniapps.
- Automate Fly Builder Sprite lifecycle and task-isolated worktrees. Keep production secrets and production data out of Builders.
- Automate Neon production project/branch setup, schema migrations, separate migration/runtime roles, least-privilege assertions, RLS and TLS verification.
- Implement the local PostgreSQL → Neon promotion workflow for Studio production lifecycle records. For Miniapp databases, apply migrations to Neon; transfer business data only through a separately approved data migration.
- Automate Fly Machine provisioning, configuration, secrets injection, health checks, rollback and resource recording.
- Produce SBOM/provenance and deploy only a digest-pinned artifact built from the exact human-merged GitHub revision.
- Store promotion, provisioning, deployment and health evidence in the active production Neon SOS after cutover.
- Keep all provider operations behind narrow typed Go adapters and Taskfile-first workflows.

**Exit criteria:**

- The two golden Miniapps move from local Docker PostgreSQL development to Neon production using versioned migrations and the controlled promotion process.
- A least-privilege provisioning test proves an elevated/superuser role is not silently granted.
- A Builder Sprite scan proves there is no production credential material.
- The exact human-merged artifact is deployed to a Fly Machine and serves the expected behavior.
- Health, rollback target, source digest, Neon target and deployment evidence are recorded.
- A failed or repeated promotion/deployment is safe, visible and recoverable.

### Phase 4 — Adversarial security gate and MVP exit

**Goal:** Prove that the end-to-end factory is secure by construction, not merely functional.

**Scope:**

- Red-team the entire intent → approval → skill dispatch → code generation → validation → PR → merge → local-to-Neon promotion → Fly deployment path.
- Test object-level authorization and cross-tenant isolation on every implemented ingress, including HTTP, background jobs, database access and provider effects.
- Test prompt injection through repositories, dependencies, issue descriptions, uploaded documents, provider responses and MCP content where applicable.
- Attempt task-token scope escalation, lease theft, replay, stale-worker writes, approval laundering and out-of-envelope capability use.
- Verify credential isolation, rotation/revocation, secret scanning of databases/logs/artifacts, TLS and Neon privilege assertions.
- Verify budget kill-switches, cancellation, crash recovery, retries, UNKNOWN effects and safe reconciliation using real PostgreSQL.
- Verify artifact provenance, dependency integrity and exact-digest deployment.
- Verify that production data is not sent to coding agents; diagnosis fixtures use redacted or synthetic data.
- Verify that the human approval UI is computed from artifact/contract facts and not agent-authored assertions.

**Exit criteria:**

- All MVP security gates pass with adversarial evidence.
- All production-facing roles and credentials satisfy least privilege.
- No agent can approve, merge, deploy, alter policy or acquire production secrets.
- Cross-tenant and object-level authorization tests prove the expected denials.
- The local-to-Neon promotion and exact-artifact deployment survive interruption/retry without silent divergence.
- A qualified operator can follow the handoff and operate the Miniapp without needing Studio engineering expertise.
- MVP is declared only after all hard gates pass; UNPROVEN and UNRUN items are never upgraded by inference.

### Phase 5 — MCP integration and harness portability

**Goal:** Make Studio and its agents interoperable without making MCP the platform foundation.

**Scope:**

1. Define stable internal Go capability contracts first.
2. Add an agent-facing local Studio MCP server as a thin adapter over those contracts and the task API. Initial tools/resources may include project context, approved plan, task status, reporting, evidence submission, environment requests and lifecycle status.
3. Add a governed MCP client behind the harness adapter for approved external tools and resources (GitHub, documentation, Box, Slack development, Fly, Neon and tests as approved).
4. Scope every MCP interaction by project, phase, task, envelope and budget; audit invocations and denials.
5. Prove a second harness (Codex or Hermes) can execute a golden-path task using the same Studio capabilities and permission model.

**Exit criteria:**

- A second harness passes the adapter conformance suite and completes a golden-path skill.
- MCP grants outside the approved envelope are denied and audited.
- MCP tool discovery cannot grant new authority.
- The Studio Core does not need a new orchestration architecture to support another harness.

**Deferred:** remote/public Studio MCP, generated-Miniapp MCP endpoints and broad external integrations. Add them only after authentication, authorization, tenancy and business use cases justify them.

### Phase 6 — Coarse-grained intent and full execution-class coverage

**Goal:** Make Studio reliably turn a complete business-process request into a composed Miniapp.

**Scope:**

- Expand the Intent Contract and planning skills for process discovery, actor/role mapping, business states, decision points, exception paths, external effects, human approvals and recovery expectations.
- Add `skill.dag.propose`; the agent proposes a skill/task DAG, but Studio validates schema, acyclicity, dependency rules, skill pins, allowed capabilities, budgets and class prerequisites. The owner approves the business plan and meaningful permissions before execution.
- Add Class C Batch generation only after SG-1 and all required source/record/cursor and per-item re-entry proofs are complete.
- Add Class D Flow generation only after OD-1/OD-2 and the related durable replay, transaction participation, signal, approval, timer and crash-recovery proofs are complete.
- Add reusable process templates for customer onboarding, lead qualification, invoice processing and similar high-value patterns.
- Extend the capability library so future intents reuse safe, approved components instead of generating from scratch.

**Exit criteria:**

- At least one multi-operation, approval-containing coarse-grained business process is generated and deployed end-to-end.
- Every process state and external effect is bound to the approved Intent Contract and existing API v3/K1–K8 semantics.
- Class C/D are enabled only when their named ADR prerequisites and real-PostgreSQL conformance tests pass.
- The task graph remains bounded, auditable and human-reviewable; the agent cannot add unapproved capabilities.

### Phase 7 — Software lifecycle maintenance and optional hosted mode

**Goal:** Studio maintains the software after deployment without taking over the customer's business process.

**Scope:**

- Maintain a minimal Operate experience: health/status, redacted logs, resource/cost view, pause, rollback and request-a-change.
- Ingest production health and security signals into the production SOS.
- Use `ops.diagnose` and `ops.fix.propose` skills in isolated Sprites. Agents receive redacted logs, metrics and synthetic reproduction data by default, not raw production customer records.
- Route fixes through the same validation, provenance, PR and human-merge release path as initial development.
- Add safe rollback and recovery workflows.
- If unattended maintenance is required, allow the same Studio binary to run in an explicitly enabled hosted mode on Fly Machines, using Neon as the production SOS. Do not create a separate full relay/orchestration product.
- Hosted workers may claim only bounded, pre-authorized work using restricted roles and Neon leases/fencing. They cannot approve, merge, alter policy or invent emergency authority. Human release authorization remains required.
- Provide local-first operation when the laptop is available; hosted mode is an opt-in capability for continuity while it is offline.

**Exit criteria:**

- A deliberately introduced production issue is detected, diagnosed with redacted/synthetic evidence, fixed in an isolated workspace, validated and prepared as a PR.
- No agent-created fix reaches production without human merge and exact-artifact verification.
- Rollback is tested and auditable.
- Local and hosted instances cannot double-claim or corrupt project state; lease/fencing behavior is proven.
- The Miniapp continues executing its business process independently while Studio coordinates software maintenance.

### Phase 8 — Advanced Fly Connectors, optional Miniapp MCP and ecosystem

**Goal:** Expand integration leverage only where measured user value and security proofs justify the added machinery.

**Scope:**

- Prove and selectively adopt Fly Connector Companion Sprites for narrow production provider operations.
- Expose optional MCP endpoints from generated Miniapps only where customers need AI-agent interoperability with their business capabilities.
- Add further harnesses and high-value provider capabilities behind stable adapters.
- Grow the capability/template catalog from successful, reviewed Miniapp patterns.
- Add team collaboration, remote Studio access or marketplace features only with a concrete product requirement and separately approved architecture.

**Exit criteria:**

- Every new integration has documented tenant isolation, credential custody, authorization, revocation, replay/idempotency and failure semantics.
- Connector Companion proof gates pass before production use.
- Optional Miniapp MCP endpoints cannot bypass the application's normal identity, object authorization, tenant boundaries or K1–K8 effects.
- New skills and capabilities demonstrate reuse and reduce time/cost or improve reliability without expanding Studio Core unnecessarily.

## 14. Explicit Connector Companion proof gates

Connector Companion is a target option, not an assumed dependency. It may be adopted only after evidence proves:

1. Fly Machine-to-Sprite private connectivity and authentication are supported and operationally reliable.
2. A Connector is scoped to the intended Sprite identity with default-deny policies and strict endpoint path controls.
3. Separate customer OAuth/provider connections and resources are isolated in the intended organization topology.
4. Delegated requests are bound to tenant, app, provider, operation, resource/destination, expiry, nonce/idempotency and replay policy.
5. Credential refresh, rotation and revocation behave correctly.
6. Companion availability, wake/sleep, latency and concurrency meet workload requirements.
7. Real-time/streaming paths are not moved to a sleeping Sprite without measured proof.

Until then, use the constrained typed provider transport and protected runtime credential resolution. Never put production Connector access in a Builder Sprite.

## 15. Product experience and interface

Keep the customer-facing interface deliberately small. The default experience should have four areas:

- **Create:** describe the business outcome in ordinary language.
- **Review:** confirm the Intent Contract, acceptance scenarios, actual permissions, data use, integrations and budget in business language.
- **Progress:** see understandable lifecycle status and meaningful blockers, not raw agent logs or infrastructure IDs.
- **Operate:** see health, alerts, cost, pause/rollback and request a change.

Use progressive disclosure. A technical user may inspect plans, task graphs, evidence, costs and infrastructure details. A non-technical user should not be forced to understand Go, SQL, Docker, Neon branches, Fly Machines, Sprites, MCP or agent harness configuration.

When something fails, Studio should explain the business impact, attempt safe recovery within policy and request human intervention only when authority or a material decision is required.

## 16. Anti-bloat rules

These constraints are normative:

1. One Studio Core and one lifecycle authority per active project/environment.
2. Agents are replaceable; no harness-specific lifecycle or policy leaks into core.
3. Skills hold reasoning procedures; Core holds deterministic authority and acceptance.
4. Use approved templates/capabilities before generating new code.
5. Static placement policy before dynamic optimization or a general scheduler.
6. Docker PostgreSQL locally; Neon in production; no needless database-provider abstraction.
7. Fly Sprites for isolated work; Machines for production. Preserve their native semantics.
8. MCP is an adapter, never the system of record, authority or mandatory Miniapp dependency.
9. Connector Companion, remote MCP, multi-user synchronization, marketplace and autonomous maintenance are gated expansions, not MVP prerequisites.
10. No production data or secrets in coding-agent context by default.
11. No new Kernel primitive or duplicate journal/workflow authority.
12. Do not create a full software project when configuration, composition or a focused extension is sufficient.
13. Do not split skills beyond useful, cohesive and independently verifiable responsibilities.
14. Do not present unavailable, stale, timed-out or inferred evidence as PASS.

## 17. Success measures

Instrument from the first phase and establish baselines before setting numeric targets:

- Time from intent to working, verified Miniapp.
- Number of technical decisions the user must make.
- Number of clarifying questions and rate of material rework.
- Successful generation, validation, promotion and deployment rate.
- Independent acceptance-scenario pass rate.
- Security conformance and adversarial escape rate.
- Cost per successfully delivered Miniapp.
- Recovery/resume success after process or machine interruption.
- Reuse rate of approved skills, templates and capabilities.
- Promotion integrity and reconciliation rate from local PostgreSQL to Neon.
- Post-deployment health, rollback frequency and maintenance recovery time.
- Percentage of Miniapps operating independently of Studio and agent sessions.

The primary product metric is not lines of generated code, number of agents, number of MCP tools, or count of infrastructure integrations. It is **the percentage of user intents that become secure, working, maintainable software with minimal user effort**.

## 18. Conflict-resolution and review closure register

| Finding / conflict | v2.1 resolution |
|---|---|
| Local-first vs Neon durability | Docker PostgreSQL is authoritative for the local environment. Controlled, verified promotion moves production lifecycle state to Neon; Neon is authoritative after production cutover. No uncontrolled bidirectional replication. |
| Who is the authority when local Studio is offline? | MVP is single-owner local mode. Local work is durable in Docker PostgreSQL and resumable. Always-on operation is deferred to the same Studio binary in optional hosted mode, not a separate relay. |
| Non-technical owner vs human merge | Separate business/acceptance approval, permission/data/spend approval and qualified human release authorization. Human GitHub merge remains the release event. |
| Agent-generated claims vs proof | Studio derives approval facts from the Intent Contract, actual Miniapp contract/artifact and machine validator outputs. Agent prose is commentary, not evidence. |
| No objective definition of "working" | Freeze owner-approved acceptance scenarios in `studio-plan/v1` before implementation; trace independent validation to those scenarios. |
| No MVP boundary | Fine-grained Class A/B golden path, one owner, one harness, local Docker PostgreSQL, Fly/Neon production delivery; explicitly defer broader features. |
| Unsafe generation target | API v3, derived-contract comparison, admission and applicable `evalkit`/real-PostgreSQL conformance are prerequisites and non-waivable gates. |
| Skills vs deterministic authority | Skills do reasoning; Studio Core and machine validators own state, authorization, budgets, lifecycle and acceptance. |
| Skills stored in Neon vs version control | Git is the source of truth for skill source; PostgreSQL stores catalog metadata, pinned fingerprints and invocations. |
| SOS vs Miniapp effect journal | SOS tracks software-factory lifecycle only. Each Miniapp's K5–K8 remains its sole business-effect authority. |
| MCP server as ultimate product | Studio's internal Go contracts and lifecycle engine are the product. MCP is a local agent adapter first; remote MCP and Miniapp MCP are deferred/optional. |
| Fly Connector security | Typed constrained transport first; Connector Companion only after tenant-isolation, identity, lifecycle, latency and authorization proof. |
| Production maintenance may leak customer data | Agents receive redacted telemetry and synthetic reproduction by default; production data access requires explicit independent approval. |
| Studio bloat | One core, versioned skills, static placement rules, narrow adapters and gated optional capabilities. |

## 19. Dependencies and hard gates

- API design v3 is the generation boundary. Do not fork, weaken or privately extend it.
- K1–K8 and the T1 catalogue remain frozen; additions require a real cross-Miniapp reuse case, ADR and owner approval.
- SG-1 gates Class C step-journal/re-entry semantics.
- OD-1 and OD-2 gate Class D replay/history and durable transaction participation.
- `evalkit.Verify`, admission and real-PostgreSQL conformance are the independent acceptance authority for applicable classes.
- Production Neon provisioning must prove least privilege, verified TLS, RLS and migration/runtime role separation.
- GitHub remains source truth; human merge authorizes release; Studio deploys the exact qualifying merged artifact.
- A phase cannot waive another phase's hard security or contract gate.

## 20. Final governing principle

Miniapp Studio should hide technical complexity without hiding consequential decisions. The user owns the business intent, acceptance and permissions. Coding agents do the reasoning and implementation. Studio owns orchestration, durable state, authority, validation, execution placement and the software lifecycle. Local Docker PostgreSQL gives the user a genuinely local-first development and orchestration environment; Neon becomes the production source of truth through controlled promotion. Fly Sprites isolate the work; Fly Machines run the software. Skills make the system extensible without bloating its Core. Generated Miniapps execute business processes independently.

**The user expresses intent. Studio determines and governs how to turn it into software. The machinery stays behind the interface.**
