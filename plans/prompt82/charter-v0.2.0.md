# Miniapp Studio — Framework Architecture Charter

**Charter:** v0.2.0 target architecture  
**Date:** 2026-12-10  
**Status:** Owner-directed governing baseline for the Miniapp Studio v0.2.0 release  
**Scope:** Go framework, Miniapp contracts, Fly.io runtime adapters, Neon PostgreSQL integration, security enforcement, local development, conformance, and release engineering

---

## 1. Purpose and governing decisions

Miniapp Studio is a **Go framework for building durable, secure, maintainable Miniapps**. It is not a hosted coding-agent platform, application-authoring SaaS, remote Builder, remote development workspace, tenant/project control plane, or generic PaaS abstraction.

External coding agents work in their own normal development environments. They consume Miniapp Studio's versioned public Go APIs, primitives, Skills, guidelines, generators/scaffolds, machine-readable policies, analyzers, admission checks, conformance tests, examples, Taskfiles, and release documentation. Miniapp Studio does not host, provision, supervise, authenticate, or orchestrate coding-agent sessions.

The framework's purpose is to make correct architecture the easy path and prohibited architecture hard to express, easy to detect, and impossible to authorize through supported pathways. Because Go cannot statically prove arbitrary programs safe, enforcement must be layered across typed APIs, package/dependency checks, static analysis, build/admission tooling, runtime libraries, PostgreSQL controls, and Fly infrastructure.

**There are exactly two numbered Miniapp application runtime roles:**

- **Role 2a — bounded conversational-agent runtime:** interprets customer/user intent, reasons within a bounded turn, uses approved model access and declared tools, and proposes actions.
- **Role 2b — deterministic business authority and durable Core:** owns authoritative application state, validates policy and authorization, coordinates durable work, authorizes and executes consequential effects, and records authoritative outcomes.

The framework is **not an application role, runtime principal, business authority, hosted control plane, or authority over an application's business data**. Only Role 2a and Role 2b are numbered Miniapp application roles. Every cross-cutting governance and security obligation that belongs in the reusable platform is enforced through framework contracts, typed APIs, policy metadata, generators, static/admission checks, conformance tests, and runtime libraries. Do not create or preserve a separate numbered framework/governance role. Human approvals remain with the human owner and the owner's repository, CI, release, and provider-authorization processes.

A UI/Edge process may provide presentation and ingress, but it is not a third business role. It has no independent business authority and uses Role 2b's authorized APIs.

The release objective is **Miniapp Studio v0.2.0**. This charter describes the target, not the current implementation state. The implementation plan must inspect the actual repository, tags, API/package versions, tests, CI, and worktree before setting a release cut line.

## 2. Product boundaries and repository ownership

### 2.1 What the framework provides

Miniapp Studio provides reusable, domain-agnostic facilities:

- typed Go primitives and public contracts for Capabilities, Effects, identity, authorization, durable work, state access, configuration, secret references, lifecycle, resiliency, health, observability, and resource limits;
- Fly.io-specific runtime/deployment adapters for supported Fly Machines and Fly Sprites workloads;
- PostgreSQL/pgx integration with Docker PG18/PG19 local compatibility and Neon deployment;
- Fly Connector integration where the current provider surface supports the required target and security contract;
- local developer tooling, Taskfiles, scaffolding, generators, static analyzers, admission/validation tools, policy metadata, and conformance tests;
- Twelve-Factor guidance, Dapr-inspired building-block contracts, Skills, `AGENTS.md` templates, examples, migration guidance, and release documentation;
- versioned APIs, compatibility guarantees, and release artifacts;
- framework-side enforcement of application declarations, role boundaries, policy compliance, artifact provenance, configuration validity, target compatibility, and lifecycle conformance without a hosted governance service.

These are **framework capabilities and enforcement mechanisms**, not a hosted governance service. Human approvals remain in human-owned repository/CI/release processes and Fly/Neon owner-authorized operations. The framework may validate that required approvals/evidence are present in a local or CI artifact, but it does not host an approval workflow or become the approver.

### 2.2 What the framework does not provide

Do not build or retain as target functionality:

- hosted Builder or coding-agent workspaces, remote coding agents, remote IDEs, agent sessions, or agent orchestration;
- Agent Gateway or coding-agent prompt/callback/webhook/approval/review workflows;
- a hosted Studio control plane, tenant/project SaaS, hosted developer UI/API/MCP, or centralized application registry solely to manage coding agents or Miniapp lifecycle;
- a separate numbered Studio runtime role or central business-policy authority;
- framework ownership of Miniapp customer data, business rules, records, conversations, tickets, bookings, or business effects;
- generic cloud/multi-cloud/alternate-PaaS adapters;
- Dapr runtime, sidecar, service mesh, control plane, or wholesale Dapr feature parity;
- a new queue, workflow engine, scheduler, policy engine/service, or generic process orchestrator without a demonstrated cross-Miniapp need and explicit approval.

Inventory existing code and docs in these categories. Classify each as `REMOVE`, `REPLACE`, `RETAIN`, or `OWNER-DECISION`. Do not delete a reusable authorization, Effect, secret, process-supervision, observation, or lifecycle primitive merely because it was originally built for Builder/Agent Gateway. Prove that it has no valid framework or Role 2a/2b use before removing it.

### 2.3 Two-repository boundary

The Miniapp Studio repository owns reusable framework code, public contracts, local/CI tooling, provider adapters and conformance assets. The `PithomLabs/miniapps` repository owns deployable Miniapps, their application-specific Role 2a/Role 2b code, business domain, business data, examples, and application plans/evidence. Studio is a framework dependency consumed by applications; it is not a hosted authoring, approval, deployment, tenant, credential, or evidence control plane.

The framework must not pull application business logic into itself or import private application packages. Miniapp applications must consume only versioned public Studio APIs/modules and must not import Studio `internal` packages or copy private framework authority code. If a required framework capability is absent, propose the smallest public API/contract addition; do not fork private implementation.

Cross-repository pins, caches, and test integrations may be retained only when they serve reproducible framework compatibility/conformance testing. They must not imply that Studio hosts, provisions, approves, or operates Miniapp applications. The implementation plan must specifically inspect whether legacy `.miniapps-pin`, sync tasks, or `MINIAPPS_DIR` test paths are still useful as test fixtures; remove or redesign control-plane-only behavior.


### 2.4 Coding agents are not Role 2a

An external coding agent that writes Miniapp code is a development tool. It is not Role 2a, does not become Role 2a by using an LLM, and does not become Role 2b by editing Core code. Role 2a is the deployed Miniapp's bounded conversational/business-facing agent runtime. Never conflate the two.

### 2.5 Governance obligations are enforced by the framework, not assigned to a role or hosted service

The framework must preserve the valid security, governance, and lifecycle obligations found in legacy Studio/Role-boundary documents while removing the assumption that a hosted Studio control plane performs them. Translate each obligation into a concrete mechanism and identify who actually operates it:

| Concern | Framework responsibility | Authority/operator boundary | Must not become |
|---|---|---|---|
| Development standards and agent guidance | Versioned Skills, `AGENTS.md` templates, examples, typed APIs, scaffolds and policy references | External coding agent consumes them; repository CI independently checks output | Hosted coding-agent service or remote workspace |
| Application role declarations | Versioned manifest/schema and role-specific APIs | Application declares Role 2a/2b; admission validates; runtime checks identity/profile | A third numbered role or role-selection service |
| Plan/spec/approval requirements | Schemas, validation rules, required evidence formats and fail-closed gates | Human owner approves in repository/CI/release/provider process | Hosted approval workflow or Studio approval database |
| Admission and policy conformance | Static analysis, dependency checks, immutable-artifact admission, policy registry and negative tests | Local/CI/release tooling evaluates; owner-controlled release process accepts | Hosted central policy engine/service |
| Connector and credential boundaries | Public credential-reference/grant contracts, target-specific adapters and runtime checks | Fly Connectors where verified; application-owned Role 2b broker/grant state; owner-held Fly deploy credentials | Central Studio credential vault/service or raw secret injection into Role 2a |
| Application state and effects | Typed state/Effect/Capability primitives and conformance requirements | Role 2b owns the Miniapp's own Neon database and authoritative effects | Studio-owned business database or shared business authority |
| Deployment and infrastructure | Fly-only deploy/runtime adapters, manifests, validation, Taskfile/CLI tooling and first-boot checks | Trusted operator tooling uses owner-held credentials for authorized Fly/Neon operations | Hosted Studio deployer/control plane or app-held Fly organization token |
| Artifact and lifecycle provenance | Reproducible build metadata, artifact/config/policy digests, audit/event contracts and evidence formats | Repository, CI, release artifacts and Role 2b records retain their respective evidence | Hosted Studio registry/evidence database |
| Human decisions and release | Explicit owner-action gates, approval metadata validation and go/no-go checklist | Human owner retains approval, merge, release and live-operation authority | Agent self-approval or framework self-authorization |

The framework may provide executable validators and local operator commands, but it does not host a multi-tenant service, central registry, approval queue, credential service, or application database. No Studio database is introduced for v0.2.0. Where runtime grant/lease metadata must persist, it belongs to the Miniapp's own database and is owned by Role 2b; framework packages may provide schemas and store logic over an injected application-owned `pgx` pool. Raw secret values remain in the approved provider/Connector or secret boundary and must not be stored in application grant metadata.

Human authorization is not replaced by a green test. The framework can prove that required metadata, policy and evidence are present and valid; only the owner can grant approvals, credentials, merge, release, or authorize live infrastructure mutations.

## 3. The two application runtime roles

### 3.1 Role 2a — bounded conversational-agent runtime

Role 2a owns language understanding, conversational flow, approved knowledge retrieval, extraction, qualification, bounded reasoning, declared-tool selection, and proposing useful next actions.

For each turn, Role 2a:

1. receives a durable run request and scoped context from Role 2b;
2. loads the exact approved knowledge and responder-policy versions/digests for that run;
3. invokes its configured model through an approved, narrowly scoped provider Connector;
4. uses only declared tools and the scope, deadline, and budgets supplied for the run;
5. interprets tool results and continues the bounded loop where useful;
6. produces a response and structured proposal allowed by the public contract;
7. reports progress, tool calls, completion/failure, and usage to Role 2b.

Role 2a **must not**:

- connect directly to PostgreSQL or own authoritative application persistence;
- own durable conversations, messages, contacts, tickets, bookings, agent-run state, tool-result history, effect records, or audit receipts;
- implement the authoritative inbox, deduplication store, transactional outbox, durable dispatcher, scheduler, or business-effect ledger;
- authorize or independently execute consequential business effects;
- hold direct CRM, calendar, payment, payroll, or unrestricted messaging credentials;
- use shell, arbitrary filesystem, arbitrary HTTP, arbitrary SQL, arbitrary MCP, or unrestricted dynamic tool discovery to escape its declared tool surface;
- change tenant policy, consent, recipients/destinations, budgets, tool definitions, approval state, or Connector grants;
- bypass Role 2b authorization, idempotency, generation fencing, human takeover, or budget enforcement;
- treat process memory, Sprite-local files, prompt history, or model memory as authoritative business state.

Role 2a is stateless **per turn** with respect to authoritative business/run state. It must tolerate process restart, Sprite warm pause/cold wake, duplicate delivery, delayed callbacks, and unavailable dependencies without inventing local authority. Persistent Sprite storage, if present, is operational/cache state only and must not leak data across tenants or become a source of truth.

### 3.2 Role 2b — deterministic business authority and durable Core

Role 2b is the application's system of record and enforcement point. Its critical authorization and business-effect paths must be deterministic and correct when Role 2a is wrong, duplicated, delayed, restarted, compromised by untrusted content, or unavailable.

Role 2b owns, as applicable:

- tenant/project identity and authorized actors;
- contacts, channel identities, conversations, participants, messages, and interaction history;
- tickets, notes, assignments, priorities, bookings, requests, and application business records;
- approved knowledge/policy version references used at runtime;
- agent runs, attempts, leases, context references, usage, and outcomes;
- inbound inbox/deduplication records and transactional outbox events;
- tool calls, proposals, authorization decisions, effect execution records, provider references, and receipts;
- authoritative state transitions and generation/fencing values;
- applicable budgets, deadlines, concurrency limits, retry limits, and hard-pause state;
- ambiguous `UNKNOWN` external outcomes and reconciliation state;
- the authoritative source for application read-model projections and audit receipts.

Role 2b must validate each consequential operation at the point of execution: current tenant/project and actor scope, business state, conversation generation, policy, consent, destination/recipient, payload identity/digest, idempotency, budget, expiry, and provider constraints. It owns durable state transitions, Effect authorization, dispatch/reconciliation, provider execution at the approved effect boundary, and the authoritative result.

Role 2b does not need an LLM in its critical authorization path. It must not absorb prompt orchestration, conversational reasoning, customer-language interpretation, or Role 2a's agent loop. If the model provider is unavailable, Role 2b must still durably accept eligible events, preserve state, enforce takeover, pause unsafe work, reconcile uncertain outcomes, and surface pending owner action.

Human takeover and hand-back are Role 2b state transitions. Takeover atomically changes ownership/state and increments a monotonic generation/fencing value. Every Role 2a run carries the generation under which it began; Role 2b rejects stale proposals/effects at the effect authorization boundary. Hand-back is explicit and advances the generation so earlier work remains stale. A UI stop button or prompt instruction alone is not fencing.

Role 2b enforces hard budgets and pauses new cost-bearing work at or before approved caps. It must not continue work and merely notify afterward. Model-generated usage estimates are not authoritative billing records. Customer messages, attachments, retrieved content, provider responses, and model outputs are untrusted data and cannot change tenant policy, consent, permissions, budgets, tool definitions, or Connector grants.

### 3.3 Shared contracts and UI/Edge

Role 2a and Role 2b communicate through versioned public contracts and authenticated, narrowly scoped APIs/callbacks. They must not share private implementation packages, mutable internal structs as an implicit protocol, database access, or filesystem authority.

The accepted Distance v1 contract is currently located at `distance/core/runtime/v1/` in the Miniapps repository. Its physical location under `distance/core/` does not make it Role 2b business logic; it is a logically shared, authority-free contract. The attached role-boundary reference describes it as standard-library-only and execution-free. The v0.2.0 plan must verify that against the actual target commit, preserve the purity if still valid, and avoid moving it based solely on stale scaffolding paths.

UI/Edge may receive inbound HTTPS requests, verify transport signatures/replay constraints, display Core-owned state, and issue narrowly authorized commands. It must not query/write Core tables directly, authorize business effects, hold unrestricted business-provider credentials, or become another business authority. All durable acceptance, deduplication, run creation, effect authorization, and outcome recording belong to Role 2b.

### 3.4 Canonical downstream application placement

For the current Distance application, the supplied `AGENTS.md` and `AGENTS_ROLE_BOUNDARIES.md` define the following canonical ownership map. Preserve these placements unless an explicit owner-approved architecture change replaces them:

| Path in `PithomLabs/miniapps` | Responsibility | Rule |
|---|---|---|
| `distance/agent/` | Role 2a | Bounded agent loop, model invocation, approved knowledge retrieval, tool selection, proposals, agent-side protocol client |
| `distance/core/` | Role 2b | Domain orchestration, state transitions, authorization, durable work/effect coordination, Core APIs |
| `distance/db/` | Role 2b | PostgreSQL repositories, migrations, schema and persistence tests |
| `distance/core/runtime/v1/` | Shared contract | Public, versioned, authority-free Role 2a/2b protocol |
| `distance/ui/` | UI/Edge | Presentation and narrow ingress/commands through Core APIs; no direct DB |
| `distance/fakes/` | Test fixture | Deterministic, authority-free doubles for tests and approved local tooling only |
| `distance/local/` | Local infrastructure | Local startup, lifecycle drills and self-checks; not production business authority |
| `distance-agent-2a/`, `distance-agent-2b-ui/` | Planning/governance material | Not alternate application implementation roots |

Other example Miniapps remain independent examples; do not force them into the Distance-specific directory map. Classify code by responsibility and authority, not folder labels alone. Preserve downstream repository module rules when integrating: its canonical root module, explicit nested-module allowlist, pinned dependencies, restricted local replacements, offline sandbox expectations and no-private-Studio-import rule. Verify exact current values in that repository rather than copying historical assumptions.

For Distance, the supplied repository guidance identifies P4 (Core durability and effects) as a Role 2b workstream. P4 changes belong in `distance/core/`, `distance/db/`, the designated shared contract, or test fixtures as appropriate. A Role 2a production implementation file in a P4 change is a blocker. The Studio v0.2.0 framework release is a separate workstream: it may publish or improve public primitives consumed by P4, but it does not absorb P4 application implementation or authorize a P4 phase GO.

## 4. Infrastructure and database architecture

### 4.1 Fly.io is the exclusive compute/PaaS target

Fly.io is the only supported PaaS/compute provider. Do not introduce AWS, GCP, Azure, Kubernetes, another PaaS, or a generic multi-cloud abstraction. Fly-specific deployment/runtime code belongs behind narrow framework adapters and tooling; business logic should depend on framework contracts, not Fly SDK types.

The intended deployed topology is:

| Application component | Fly target | Purpose and boundary |
|---|---|---|
| Role 2a, when the Miniapp includes it | Dedicated persistent Fly Sprite | Bounded conversational runtime; per-turn stateless with respect to business truth; no direct Neon DB or consequential business-provider authority |
| Role 2b | Fly Machine | Durable Core, authorization, Neon access, inbox/outbox, workers, Effect execution and authoritative state |
| UI/Edge | Fly Machine when deployed separately | Public ingress/presentation only; no independent business authority |
| Optional one-shot isolated Miniapp task | Fresh/clean Fly Sprite | Bounded task; no durable ledger, broad credentials or ambient DB access |

A Miniapp with no Role 2a does not need a Sprite. A Miniapp with Role 2a uses the approved dedicated Sprite deployment pattern; it must not silently place Role 2a beside Role 2b in the durable Machine. No coding-agent workspace is deployed to either target.

For local development, Role 2a and Role 2b may run as local processes/containers using the same public contracts, with Role 2b pointed to local Docker PostgreSQL. Local co-location does not weaken logical role and credential boundaries.

For demo environments, a documented cost/complexity concession may allow UI/Edge to share a Machine with Role 2b as separate processes, but the two roles retain distinct identities, APIs, and credential scopes. Production-like topology keeps Role 2b private and separate from public UI/Edge; Role 2a runs in its own dedicated Sprite. Co-location never merges authority.

### 4.2 Role 2a Sprite lifecycle

A Role 2a Sprite may be persistent and dedicated to one Miniapp/application trust domain, as described by the downstream role-boundary reference. This is **not** a Builder workspace. It does not host external coding agents or grant arbitrary shell/code-generation powers.

The Role 2a runtime must remain per-turn stateless with respect to authoritative business data. The plan must define:

- exact tenant/app isolation when one Role 2a Sprite can serve multiple tenants;
- what may persist (for example, immutable code or non-sensitive caches) and what is prohibited (business records, raw credentials, unscoped customer data, authoritative run history);
- safe cleanup of per-turn temporary data and prevention of cross-tenant cache/key collisions;
- warm pause/cold wake, process restart, duplicate turn and delayed callback behavior;
- short-lived scoped Connector/callback grants and revocation behavior;
- a separate disposable clean-start contract for optional one-shot Sprite tasks.

A persistent Role 2a Sprite and a fresh per-task isolated Sprite are different workload contracts. Do not apply a per-task destroy-after-every-turn policy to the persistent Role 2a deployment without justification, and do not use persistence as a justification for local business truth or cross-tenant data retention.

### 4.3 Role 2b Machine lifecycle

Role 2b and durable workers run on Fly Machines. They own application database connectivity to Neon, business authorization, durable state and external-effect authority. Define separate web/Core and worker process groups where useful, with explicit start/stop/health/drain behavior. A worker stops claiming new jobs before draining existing work; database pools close only after active work is complete or safely fenced/reconciled.

A Machine process must verify its admitted application/role profile and configuration before readiness. It must not gain authority merely by sharing a Fly app, network, Machine, or organization with another process.

### 4.4 Workload target binding

Role and workload class are explicit in the Miniapp manifest/profile. Admission checks the role-to-target matrix. Deployment uses the matching Fly API and records the actual resource identity. First boot checks the actual target, application identity, role, policy/config versions and grant set before accepting work. Unknown, conflicting or modified targets fail closed.

Minimum mapping:

- Role 2a conversational runtime → dedicated Sprite target;
- Role 2b durable Core/worker → Machine target;
- UI/Edge → Machine target, with demo co-location only as an explicit documented non-production concession;
- isolated one-shot task → clean Sprite target.

No coding-agent target class exists. Configuration or application code cannot change the target after admission. The plan must include negative tests for every mismatch.

### 4.5 Neon is the only deployment PostgreSQL provider

The database topology is intentionally:

**Local development/test: Docker PostgreSQL 18 + Docker PostgreSQL 19 → deployed Miniapps: Neon PostgreSQL.**

Fly Managed Postgres is prohibited. Do not research it as an option, add an adapter, recommend it as a fallback, or create a configuration branch for it. Do not introduce any other hosted PostgreSQL provider.

Neon deployment contracts must cover project/branch identity and provenance, per-application least-privilege roles, RLS/tenant boundaries, accepted `sslmode=verify-full` TLS verification, pgx pool limits/timeouts, migration locks/order, schema compatibility, credentials, rotation, backup/recovery, and decommission. Verify current accepted Neon ADRs and implementation; do not invent a different TLS or branch model.

Role 2a has no direct Neon DB credential or database connection. Role 2b alone receives the least-privilege Neon credential needed for its approved persistence responsibility. Local development must not silently connect to Neon; deployed runtime must not use a developer's Docker endpoint.

### 4.6 PostgreSQL compatibility matrix

For Miniapp Studio v0.2.0, Docker PG18 and PG19 are separate mandatory local test lanes. Each applicable DB-backed suite must run independently against both. The aggregate database gate passes only if both pass. A hermetic Go test run does not establish DB-backed test success.

The supplied `PithomLabs/miniapps` `AGENTS.md` currently specifies a PG18 Docker harness. The v0.2.0 framework's PG18/PG19 requirement is the framework target; do not silently claim that the downstream application repository already tests PG19 or silently edit its policy. The plan must identify the alignment gap, determine whether downstream conformance needs both versions, and propose the smallest owner-authorized update if required.

All PG18/PG19 containers must use the common container lifecycle contract in `AGENTS_CONTAINER.md`: canonical digest-pinned images, unique names, managed/creator-PID/start-time/boot-ID/lane labels, verified-dead-only safe reaping, preservation of live/foreign/unverifiable owners, no blind pre-remove, bounded normal/red-exit cleanup, next-reconciliation after abrupt owner death, and complete removed/kept/failed accounting. `--rm` alone is insufficient. No unmanaged ad-hoc containers, shared fixed names, mutable tags, extra probe majors, or cross-PID-namespace reaping assumptions.

### 4.7 Neon deployment and live operations

Neon branch/role provisioning, live migrations against hosted branches, credential issue/rotation/revocation, branch deletion, and production data operations are owner-authorized. Agents should use existing approved file/env binding mechanisms, never request pasted DSNs/tokens/passwords, never log credentials, and never fall back to local/hosted endpoints silently. Distinguish local Docker proof from owner-authorized Neon proof.

## 5. Dapr-inspired framework paradigms

Dapr is an architectural reference, not a runtime dependency. Adopt only concepts that improve developer experience, composability, safety and reliability without reproducing Dapr's deployment model or adding a sidecar/control plane.

| Dapr-inspired concept | Miniapp Studio direction | Constraint |
|---|---|---|
| Service invocation | Typed Capability invocation | Explicit identity, tenant, scope and authorization |
| Pub/sub | Existing approved durable delivery/queue contract | Reuse River where already approved; no second queue |
| Workflow | Existing Effect/DBOS contracts where accepted | One durable authority; no new workflow engine |
| State management | Typed PostgreSQL/pgx access | Local PG18/PG19; Neon in deployment; Role 2b only |
| Bindings/connectors | Provider adapters behind narrow contracts | Scope, deadlines, idempotency, auth and conformance |
| Secrets | Opaque secret references and approved broker/Connector mechanisms | Never expose raw long-lived credentials to Role 2a |
| Configuration | Twelve-Factor typed process configuration | No hidden precedence or implicit remote fallback |
| Resiliency | Bounded timeouts, retries, backoff, circuit breaking where justified | Retry only with safe idempotency/reconciliation |
| Health/observability | Readiness/liveness, structured logs, metrics, traces | Correlated, redacted, bounded |
| Identity/security | Explicit role, app, tenant, workload and capability identity | Least privilege; Role 2b remains business authority |
| Jobs/scheduling | Existing approved primitives only | No scheduler by analogy |
| Actors/sidecar/service mesh/generic plugin runtime | Reject or defer | Avoid unnecessary operational complexity |

The component model, where adopted, is a small typed/versioned contract: component type/version, metadata schema, role/app scope, required capabilities, opaque secret references, lifecycle, health, resiliency defaults, and conformance tests. Do not introduce arbitrary plugin loading, a marketplace, untrusted executable plugins, a Dapr sidecar, or a second policy/control service.

## 6. Twelve-Factor App — mandatory framework contract

All twelve factors are framework contracts. Each must map to public APIs/guidance, safe scaffold defaults, relevant static/admission checks, runtime behavior, and executable conformance tests. Classify each guarantee as `typed`, `detected`, or `bounded`; Go cannot prove arbitrary code safe.

| Factor | Required Miniapp contract | Example proof |
|---|---|---|
| I. Codebase | One canonical versioned codebase per deployable Miniapp; artifact bound to source revision | Reject artifact lacking immutable source identity |
| II. Dependencies | Explicit, pinned dependencies and reproducible build inputs; approved module boundaries | Reject forbidden imports, unpinned/unsupported dependencies or unauthorized SDK placement |
| III. Config | Typed, externalized, validated process config; secrets separate | Missing/invalid/unknown config prevents readiness |
| IV. Backing services | Databases and external services are explicit bound resources | PG18/PG19 local tests and Neon deployment contract; no embedded endpoint |
| V. Build, release, run | Immutable build artifact separated from release config and process execution | Artifact digest/config mismatch rejected |
| VI. Processes | Stateless process instances; business state externalized to Role 2b/Neon | Restart Role 2a/2b without losing accepted business state |
| VII. Port binding | Runtime binds declared ports and exposes services through Fly | Startup/health checks verify actual bind and readiness |
| VIII. Concurrency | Scale through process/worker instances with explicit bounds | Race, lease, duplicate-delivery and pool tests |
| IX. Disposability | Fast startup, graceful shutdown, bounded drain, restart and cleanup | Termination/restart/failure-injection tests |
| X. Dev/prod parity | Same artifact/schema/contracts; environment config differs deliberately | PG18/PG19 local plus Neon deployment contract tests |
| XI. Logs | Structured events to stdout/stderr and Fly collection | Correlation/redaction tests; no secret leakage |
| XII. Admin processes | Migrations/maintenance as explicit, bounded, version-matched processes | Migration identity/lock/deadline/recovery tests |

A factor may be marked non-applicable only with a specific rationale, named reviewer/owner approval, and a documented alternative control. “Not implemented yet” is not non-applicability.

## 7. Configuration contract — Factor III

Configuration is a first-class framework API, not scattered `os.Getenv` calls or informal deployment convention.

### 7.1 Canonical schema and loading

- Each Miniapp declares a versioned typed configuration schema.
- The framework loads and validates configuration once at a defined startup boundary into a typed immutable config object.
- Runtime process configuration is supplied through the process environment by the local Taskfile/dev launcher or Fly release/deployment mechanism.
- `.env` is read only by local developer tooling. Production binaries do not load `.env`, search hidden paths, query an undeclared remote store, or implement alternate fallback discovery.
- Use one documented environment-variable naming and nested-value mapping convention. No undocumented aliases.
- Record schema version, environment/profile, non-secret source identity, and non-secret config digest. Never record secret values.

### 7.2 Deterministic precedence

Define one precedence order in the implementation plan and enforce it. Safe non-secret framework defaults may be lowest priority; explicitly projected process environment is authoritative at runtime. The local launcher may read a developer-local env file and project its values into the child environment; the application binary must not independently merge multiple config sources. Required/security-sensitive values have no permissive fallback. Conflicts and unknown keys are errors, not last-writer-wins surprises.

### 7.3 Validation and startup

Validate required keys, types, URL schemes, ports, enums, durations, resource bounds, unknown keys, cross-field invariants, environment, role and target compatibility before readiness or work intake. Missing or invalid configuration prevents readiness and fails startup with actionable diagnostics that do not reveal secrets. Role 2a's schema must not admit Neon DB credentials or Role 2b-only authority.

### 7.4 Configuration versus credentials

Ordinary configuration contains non-secret settings and opaque secret/Connector references. Raw credentials are delivered only by approved runtime credential boundaries. Never place secrets in source, generated code, committed `.env`, build args, Docker context, image layers, artifacts, ordinary config, logs, stdout/stderr, evidence, or Sprite files.

Neon DB credentials, model-provider credentials, business-provider credentials, Fly Connector grants, and Fly infrastructure API credentials are distinct categories with distinct principals, scopes and lifetimes.

### 7.5 Reload, rotation and restart

Process environment is immutable during process lifetime. The default response to changed config is a new release/process replacement, not implicit hot reload. Any reloadable field must be explicitly allowlisted and define atomicity, consistency, race handling, rollback and test coverage. Credential rotation/revocation must specify connection-pool refresh, in-flight effects, lease/fencing and failure behavior.

### 7.6 Environment matrix

The same typed schema applies to local Docker PG18, local Docker PG19, Fly Machine + Neon Role 2b, Fly Sprite Role 2a, and optional isolated task contexts. Values and opaque credential references differ; the same application contract remains. No local-to-Neon or deployment-to-local-Docker fallback is permitted.

## 8. Credentials, Fly Connectors and trust boundaries

The framework must distinguish at least:

1. local Docker PG18/PG19 test credentials;
2. deployed Neon Role 2b database credentials;
3. model-provider access for Role 2a;
4. business-provider Connection credentials used by Role 2b at the authorized Effect boundary;
5. Fly infrastructure credentials used only by the trusted deployment/runtime adapter;
6. narrowly scoped Role 2a callback/protocol capabilities.

For each credential, define issuer, owner, principal, audience, scope, target, lifetime, storage, delivery, refresh, rotation, revocation, audit, leak response, and in-flight behavior.

### 8.1 Fly Connectors

Fly Connectors are the preferred Fly-native credential mediation pattern **where the current official surface supports the exact workload target and use case**. The framework must explicitly inventory and verify their use for Role 2a model calls and any other allowed outbound requests. Do not assume that a feature available to Sprites is also available to Machines or vice versa.

Verify current official provider documentation and exact behavior for target support, connector identity, grant/allow/block/path scopes, egress routing, endpoint restrictions, expiry, refresh, explicit revocation, in-flight behavior, audit, DNS/IPv4/IPv6 and direct-network bypass. A proxy environment variable is not enforcement. A connector is not proof of least privilege unless the underlying provider scope and actual request path are bounded.

Fly Connectors do not automatically replace Neon PostgreSQL authentication or the application's business Connection model. Neon remains a distinct credential path and only Role 2b receives DB access. Role 2a may invoke its model through an approved narrow Fly Connector when the exact Sprite Connector surface is verified. Based on the v0.2.0 provider evidence, Sprite support is the expected path; Machine Connector support is treated as unavailable/negative by default until authoritative documentation and tests prove otherwise. Role 2b must use the approved application-owned grant/broker/secret mechanism at the Effect boundary unless Machine Connector support is explicitly proven. Role 2a must not receive CRM/calendar/payment/payroll/messaging credentials or use connector availability as permission to execute a business effect.

If a needed Fly Connector capability is missing, undocumented, or cannot enforce the required boundary, record the provider gap. Do not inject raw long-lived tokens into Role 2a as a convenience fallback. Use the smallest approved Role 2b-mediated Capability or defer/disable that connector-dependent feature.

### 8.2 Mandatory credential controls

- No long-lived static secrets in source, generated code, build inputs, images, ordinary config, task payloads or logs.
- Admission scans the actual immutable artifact and deployment inputs for secret-shaped values.
- Deployment validates credential reference, principal, target, scope and expiry.
- Role 2a receives no Neon DB credential or raw business-provider credentials.
- Role 2b receives only the minimum Neon role and provider capability required for its approved responsibilities.
- Fly organization/API credentials are never placed in business Miniapp code; a trusted operator/deployment path owns them.
- A grant cannot outlive the run/deployment that justifies it unless explicitly approved and audited.
- Revocation, rotation, in-flight behavior and recovery are explicit and negatively tested.

## 9. Rust-inspired enforcement for Go

The framework adopts Rust's philosophy—make safe use easy, unsafe use difficult, and unsupported authority impossible through supported pathways—without claiming Rust-style compile-time proof from Go.

### 9.1 Four enforcement layers

1. **Guidance:** versioned Skills, docs, examples and scaffold instructions. Valuable but not authoritative.
2. **Typed API and static enforcement:** constrained constructors/interfaces, package/import boundaries, AST analyzers, dependency checks, generated safe patterns and lint/CI gates. Blocks recognized violations and makes the safe path shortest.
3. **Artifact admission and release validation:** validates the immutable artifact that will actually run, its source/build provenance, dependency manifest, policy version, config/component schemas, secret scans, role/target compatibility and required approvals/evidence. Agent self-attestation is never compliance authority.
4. **Runtime and infrastructure enforcement:** Role 2b authorization, database roles/RLS, workload identity, Effect fencing, grant scopes/expiry, Fly network/resource controls, process supervision, budgets, and readiness/shutdown checks.

### 9.2 Guarantee classes

- `typed`: unsupported state cannot be expressed through supported typed APIs; arbitrary Go may bypass the API.
- `detected`: static/artifact analysis rejects recognized forbidden patterns; it does not prove arbitrary Go safe.
- `bounded`: runtime, database, OS or Fly infrastructure controls limit blast radius even when application code is wrong.

Use “accepted after policy checks,” never “proven safe.” Non-Go application artifacts fail closed until a supported analyzer and conformance suite exist.

### 9.3 Canonical policy registry

Use one small versioned machine-readable policy source consumed by existing validation, Skill generation and admission mechanisms. Do not create a policy service/engine. Each rule records ID/version, invariant, scope, severity, lifecycle stage, role/target applicability, guarantee class, enforcement binding, negative test, Skill/docs references, remediation, exception owner and rollout compatibility.

CI fails if a policy lacks an authoritative enforcement binding or executable negative proof; if a Skill references an unknown policy; if a binding references a removed package/test; if generated docs/Skills drift; or if a deliberate divergence fixture is not rejected. Policy tightening defines compatibility, expiry, migration and revocation for already deployed artifacts. No silent grandfathering.

The policy set must encode the two-role model, not a third framework role. At minimum retain EX-01 through EX-12 from the existing roadmap and add a dedicated role-boundary policy (EX-13) covering Role 2a/2b separation, dependency direction, DB/credential isolation, proposal-versus-authorization, and the prohibition on UI/Edge becoming business authority.

## 10. Durability, events and effects

- Preserve the approved Effect/Capability protocol as the sole authority for durable external effects.
- Use River and DBOS only as accepted repository contracts require. Precisely distinguish delivery, workflow history/replay, stable identity, effect outcome, authorization and reconciliation ownership. Do not assume the two engines own the same state.
- Role 2b is the only application role that owns authoritative durable business state and consequential effect authorization/execution.
- Role 2a receives durable run requests and returns proposals/results through the versioned contract; its local memory/filesystem are not authoritative.
- Stable logical effect identity derives from business identity and a stable call-site identity, not attempt IDs, timestamps, randomness or source line numbers.
- Dispatch certainty (`NotDispatched`, `Dispatched`, `Unknown`) is distinct from execution outcomes (`Completed`, `Failed`, `TimedOut`, `Cancelled`, `Fenced`).
- Unknown outcomes are reconciled; never blindly redispatched. Execution may occur more than once; the target is at-most-one authoritative accepted business effect through dedupe, authorization and fencing—not exactly-once network execution.
- Fencing is decided by Role 2b, not a Sprite clock. Cover lease expiry/renewal, warm pause/cold wake, cancellation during dispatch, duplicate/delayed callback, human takeover and result-after-cancel.
- All Role 2a outputs and Sprite task results are untrusted inputs. Validate identity, schema version, size, scope, deadline, fencing generation and authorization before use.

The standard application lifecycle is:

1. ingress validates transport signature, timestamp/replay window, app/workspace, event type and size;
2. Role 2b durably accepts inbound event, dedupe identity, state transition and outbox/run request in one verified consistency boundary;
3. a Role 2b durable worker dispatches a stable run identity to Role 2a;
4. Role 2a loads approved context/policy digests, calls an approved model Connector, uses declared tools and returns responses/proposals;
5. Role 2b authenticates/deduplicates callbacks and validates scope/run/generation;
6. immediately before a consequential effect, Role 2b rechecks authorization, policy, consent, state, recipient, payload identity, idempotency, budget, expiry and provider constraints;
7. the approved provider boundary executes the effect and Role 2b records receipt or `UNKNOWN`;
8. UI/Edge displays truthful Core-owned states and never manufactures business truth.

Do not promise exactly-once delivery. Use durable at-least-once dispatch plus deduplication and idempotent/fenced effect authorization to obtain one authoritative business outcome.

## 11. Complete lifecycle, updates and decommission

Every lifecycle stage maps to an authoritative enforcement point and executable negative test.

| Stage | Required coverage |
|---|---|
| LC-1 Authoring/code generation | External coding agents consume versioned contracts/Skills/scaffolds; framework checks independently validate code; no hosted agent runtime |
| LC-2 Build/supply chain | Pinned toolchain/dependencies, artifact provenance, secret hygiene and reproducible build inputs |
| LC-3 Admission | Static/artifact analysis, policy digest, config/component validation, role/target compatibility |
| LC-4 Deploy/first boot | Fly target binding, actual resource identity, Neon config/credential checks, profile self-verification before readiness |
| LC-5 Steady-state runtime | Role boundary, authz, Effects, DB/RLS, Connectors/grants, egress, budgets, health, observability and recovery |
| LC-6 Update/upgrade/rollback | In-flight work, schema/workflow/config/policy compatibility, Connector/grant versioning and rollback |
| LC-7 Scale/suspend/resume | Machine replicas/autostop; persistent Role 2a Sprite warm/cold wake; isolated task lifecycle; fencing |
| LC-8 Drain/shutdown | Stop intake, drain active work, cancellation, process-tree termination, pool close ordering and bounded cleanup |
| LC-9 Teardown/decommission | Revoke grants, dispose isolated tasks, destroy Fly resources, retire Neon roles/branches when authorized, reconcile orphans |
| LC-10 Audit/provenance | Attribute build, admission, deployment, config/policy/grant changes, update, rollback, effect and teardown |

### 11.1 Rolling updates

For Role 2b Machines, new versions verify artifact/profile/config/Neon connectivity/health before readiness. Old workers stop claiming new jobs before draining active work. In-flight effects complete under a compatible old version or enter bounded, fenced recovery. Database pools close only after work is drained or fenced. Old/new overlap is bounded by explicit compatibility for DB schema, workflow history, Effect identity, event formats, config schema, component version and policy version.

For persistent Role 2a Sprites, define version binding and controlled restart/replacement, preserve no authoritative state on the Sprite, prevent cache/temp data from crossing trust boundaries, and ensure old processes/callbacks are fenced. For one-shot task Sprites, do not reuse old or tainted state as a clean new-version environment.

Rollback restores a compatible artifact/config/policy set. It does not automatically compensate external business effects. Test in-flight completion during rollout, failed new boot, migration failure, stale old-version callback, incompatible workflow history, grant expiry/revocation during rollout, partial traffic shift and rollback.

### 11.2 Shutdown and decommission

Specify startup, readiness, health, scale, suspend, cancellation, drain, SIGTERM, timeout, force termination, child-process reaping, DB pool closure, grant revocation, resource destruction, partial cleanup recovery, orphan detection, and audit retention. Distinguish Role 2a Sprite process cleanup from persistent Sprite resource deletion and from one-shot task Sprite disposal.

Revocation/destruction are verified workflows, not intentions. Reconcile orphan Machines/Sprites, active-but-expired grants, Neon roles/branches and incomplete cleanup. Retain necessary audit metadata, not unnecessary secrets or customer data.

## 12. Observability and audit

Use existing framework observation contracts where appropriate. Do not add a second durable business/effect ledger. Correlated events should include application/role/artifact identity, tenant-scoped correlation, logical run/effect/job/attempt, target/resource identity, dispatch/lease/fencing, config/policy/Connector version, retry/dedupe/cancel/revoke/update/drain/rollback/cleanup reasons, authoritative result and evidence reference.

Define retention, access control, redaction and cardinality limits. Never log secrets, DSNs, raw credentials, prompt payloads containing sensitive data, or unbounded provider responses. Role 2b remains the source of durable business/effect outcomes; logs and traces are diagnostic projections.

## 13. v0.2.0 release objective and acceptance

All implementation planning and prioritization is for **Miniapp Studio v0.2.0**. The plan must inspect the actual repository version/tags and define an honest release cut line using `MUST-v0.2.0`, `SHOULD-v0.2.0`, and `DEFERRED`.

A v0.2.0 candidate must have:

- stable documented public APIs and package/dependency boundaries;
- a clear two-role application contract, enforced by framework mechanisms with no separate framework role;
- Dapr applicability decisions and all twelve factors mapped to code/guidance/enforcement/tests;
- typed configuration schema, deterministic loader and validation, secret separation and explicit reload/restart semantics;
- Fly Machine Role 2b and dedicated Role 2a Sprite patterns where included, with optional isolated task Sprite gated by proof;
- Neon deployment connectivity, role/TLS/migration contract and no Fly Managed Postgres;
- independent local Docker PG18 and PG19 DB-backed test evidence;
- Effect/Capability, River/DBOS responsibility, stable identity, fencing, retry/reconciliation and role-boundary proofs;
- policy registry → enforcement → executable negative test traceability;
- build provenance, artifact/config/policy compatibility and lifecycle/rollback/decommission runbooks;
- zero-CLI, Taskfile-first, evidence-backed operating workflow and safe shared container lifecycle;
- migration guidance for downstream Miniapps consumers and explicit updates needed for obsolete Studio-as-hosted-governance/control-plane wording;
- owner-authorized Neon/Fly release acceptance and honest go/no-go evidence.

Do not attempt complete Dapr feature parity. Prefer a small, coherent framework core over a broad incomplete surface. If optional Sprite capability cannot satisfy the required identity, Connector, egress, lifecycle and cleanup contracts, defer/disable that feature; do not compromise Role 2b's Machine-based durable authority.

## 14. Operating discipline

Before implementation in a downstream Miniapp, the coding agent must read the current repository AGENTS and role-boundary guidance, the approved phase plan/card/ADRs, verify repository/branch/HEAD/worktree, classify each change as Role 2a, Role 2b, Shared Contract, UI/Edge, Test Fixture, Infrastructure, or independent Example, name the destination path, and state allowed/prohibited dependencies. Mixed-role work must be split before coding. If ownership is ambiguous, stop the affected item and propose the smallest contract/ADR/owner decision.

Every downstream implementation PR must carry a file-by-file role classification, placement rationale, dependency evidence, authority statement (who owns durable state and authorizes/executes effects), tests including negative authority tests, contract compatibility, credential-boundary review, and honest evidence status. Directory labels alone are not proof.

- **Zero CLI for the owner:** agents perform routine inspection, builds/tests, log reading and evidence preparation. Do not ask the owner to run command sequences, paste logs or assemble environment variables.
- **Taskfile-first:** inspect `task --list`; use repository Taskfiles for repeatable procedures. Ad-hoc shell is for investigation, not owner procedures.
- **Container lifecycle:** obey the full `AGENTS_CONTAINER.md` contract. PG18 and PG19 must share the common owner/reconciliation mechanism. Unknown ownership is preserved; only positively verified dead owners are safely reaped.
- **Tracker discipline is repository-specific:** in Miniapp Studio, follow its `AGENTS_TODO.md` one-live-`plans/<track>/todo.md` model if that is the governing file. In `PithomLabs/miniapps`, follow its own card and derived `plans/tracker.md` rules. Never create two trackers or copy one repository's tracker model into the other.
- **Evidence honesty:** use the repository's exact statuses (`PASS`, `FAIL`, `UNPROVEN`, `NOT-RUN`, `OWNER-ACTION` or `BLOCKED` as applicable). A box cannot be checked without on-disk evidence. Local Docker PG18/PG19 proof is distinct from owner-authorized Neon/Fly proof. Hermetic tests do not prove DB-backed suites green.
- **Owner authority:** live Neon/Fly operations, credential issue/rotation/revocation, destructive teardown, deployment, commits, pushes, merges and releases require explicit owner authorization. Complete all agent-side work first and provide one consolidated owner action only when genuinely required.

## 15. Non-goals and prohibited scope

Do not introduce:

- a third numbered application role or any hosted Studio governance/control-plane service;
- hosted coding agents, Builder, remote coding-agent Sprites, Agent Gateway or remote workspaces;
- Fly Managed Postgres or any hosted PostgreSQL provider other than Neon;
- any PaaS/compute provider other than Fly.io;
- Dapr runtime, sidecar or control plane;
- a new queue, workflow engine, scheduler, policy engine/service, generic process orchestrator or multi-cloud placement system without specific evidence and owner approval;
- arbitrary executable plugins or unbounded dynamic tool loading;
- business-domain logic or durable customer data ownership in the framework;
- broad Fly organization tokens or raw long-lived provider credentials in Role 2a;
- public API coupling to Fly SDK types where a narrow framework contract suffices.

## 16. Governing summary

Miniapp Studio v0.2.0 is a **Go framework, not a hosted control plane or numbered application role**. It gives external developers and coding agents reusable primitives and enforceable guardrails for Miniapps with exactly two numbered application runtime roles: Role 2a, the bounded conversational-agent runtime (dedicated Fly Sprite when deployed), and Role 2b, the deterministic durable Core (Fly Machine with Neon PostgreSQL). UI/Edge is a non-authoritative presentation/ingress layer. Former hosted-governance responsibilities are expressed as framework contracts, policy checks, admission, conformance, operator tooling and human-owned approval gates; no central Studio service or Studio database is created. Local database development and conformance run against Docker PG18 and PG19; deployed Miniapps use Neon exclusively. Fly is the only compute/PaaS target. The framework adopts useful Dapr paradigms, enforces all twelve factors, and applies Rust-inspired guardrails honestly within Go's limits.
