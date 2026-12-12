> **Alignment note (G5-06, 2026-12-11):** this document is the
> Capability System design source. The normative v0.2.0 catalog is
> `policy/catalog.json` (eight areas, surviving mechanisms only,
> honest supported/deferred classification) bound by the EX
> registry (`policy/exregistry.json`) and the framework manifest
> (`framework-contract/v0.2.0.json`). Where older v2-era language
> below conflicts with V3 §§25–27 or the generated catalog, the
> canonical artifacts govern. Zero production Layer-2 provider
> implementations exist at G4 closeout (catalog records the gap);
> see `docs/architecture/api-v3-authoring.md` and
> `docs/architecture/freeze-guidance.md`.

Your observation is actually the larger product idea behind Capability: **AI coding agents should build business applications using existing framework capabilities, rather than repeatedly inventing infrastructure and lifecycle code for every Go application.**

Think of Miniapp Studio as providing a reusable operating foundation for Go applications running on Fly.io and using Neon PostgreSQL.

An AI coding agent should be able to focus on implementing a business requirement while Studio already provides the established way to configure, run, secure, connect, supervise, and operate that application.

There is one important architectural distinction: **not every framework feature should be an Effect or a Capability.** We should organize the machinery into three layers.

## **1. Three layers of framework-provided functionality**

**Layer 1 — Framework-managed lifecycle**

Automatic

Common Go application infrastructure that developers should not have to reinvent.

Configuration and validation

Neon connection pools

Health and readiness

Graceful shutdown

River worker lifecycle

Structured logging and telemetry

Cancellation and deadlines

Migration tooling

**Layer 2 — Typed Capabilities**

Developer invoked

Reusable operations that applications explicitly request through defined contracts.

Provider connections

Scoped resource access

Isolated execution

File and document operations

Approved external services

Framework-managed integrations

**Layer 3 — Durable Effects**

Authority-controlled

Consequential or uncertain operations requiring durable execution and reconciliation.

Durable dispatch

Idempotency and deduplication

Retry classification

Lease and fencing

Outcome reconciliation

Authoritative business effects

Roadmap 3 establishes the important rule for the third layer: isolated execution is exposed through a typed Capability invoked through the existing Effect protocol, rather than an independent execution function.&#x20;

roadmap3_consolidated(1).md



## **2. What this looks like in actual Go application development**

Imagine an AI coding agent is instructed:

> Build a Miniapp that handles customer appointment bookings, checks availability, confirms bookings, and sends notifications.

Without a framework, the coding agent has to make many infrastructure decisions itself.

| Concern         | What the agent would otherwise reinvent            | What Studio should provide               |
| --------------- | -------------------------------------------------- | ---------------------------------------- |
| Configuration   | Environment parsing and validation                 | Standard configuration contract          |
| Database        | DSN parsing, TLS, pool creation, connection checks | Neon-aware database infrastructure       |
| Schema          | Migration execution and version management         | Standard migration tooling               |
| HTTP server     | Readiness, health, shutdown handling               | Runtime lifecycle                        |
| Background jobs | Queue construction and workers                     | River integration and worker supervision |
| External APIs   | Credential storage and token handling              | Connectors, grants and broker            |
| Reliability     | Retries, deduplication and concurrency control     | Effect and durability primitives         |
| Observability   | Correlation IDs, job timelines and error handling  | Standard telemetry and execution records |
| Deployment      | Fly Machine configuration and lifecycle            | Deployment adapters and operator tooling |

The coding agent should implement booking rules, availability calculations, and customer-specific behavior.

It should not create its own competing PostgreSQL pool manager, Fly API client, worker supervisor, credential manager, or retry engine.

This is the developer experience described in Roadmap 3: developers declare task inputs, output schemas, requirements, and permitted capabilities rather than implementing Fly wake logic, credential projection, supervision, leases, and reconciliation themselves.&#x20;

roadmap3_consolidated(1).md



## **3. A concrete example: Neon and Fly lifecycle**

Consider a newly deployed Role 2b Go application.

1. **Application starts**

   Studio's runtime loads configuration, validates required settings and resolves the application's authorized database configuration.
2. **Database becomes available**

   The framework validates the Neon endpoint and TLS requirements, creates the managed pool, and verifies database readiness. Application code doesn't hand-roll connection lifecycle management.
3. **Application becomes ready**

   Health and readiness checks are managed through framework lifecycle contracts.
4. **Background work starts**

   River workers are started with the correct database pool and application identity. The developer supplies business handlers; the framework manages worker lifecycle.
5. **Application receives SIGTERM**

   Stop accepting new work, drain active jobs, complete or safely fence in-flight work, and close the database pool in the prescribed order.
6. **Application restarts**

   Durable state remains in Neon. Work can be recovered according to the existing durable execution contract.

The important detail: the application developer should not independently implement this sequence in every Miniapp.

The framework should supply the lifecycle contract, reusable implementation, sensible defaults, and conformance tests. Your v2 plan already includes important parts of this through `dbenv`, Neon enforcement, River lifecycle, shutdown, and recovery work.&#x20;

implementation-plan-v2.md

implementation-plan-v2.md



One qualification: migrations should run through an explicit controlled migration operation, not automatically through every application boot.

## **4. Where AI coding agents fit**

This is where the idea becomes especially powerful.

The framework should give coding agents four things:

**1. Discoverable Skills and documentation**

Explain which existing framework capabilities to use, when to use them, and which implementations are prohibited.

**2. Scaffolds and idiomatic Go APIs**

Generate the standard application structure, configuration, database access patterns, lifecycle hooks and worker registration.

**3. Static checks and admission**

Detect when the agent hand-rolls prohibited infrastructure, bypasses authorization, imports private packages, or creates a competing execution mechanism.

**4. Conformance and runtime guarantees**

Prove that framework-provided mechanisms behave correctly under failures, duplicate requests, restarts, cancellation, and security boundaries.

This follows Roadmap 3's four enforcement levels: instructions, typed APIs/static analysis, artifact admission, and runtime/infrastructure enforcement. Skills alone are never the security boundary.&#x20;

roadmap3_consolidated(1).md



## **5. What Capability should mean in Miniapp Studio**

I would define it this way:

> **A Capability is a discoverable, typed, governed framework-provided operation that a Miniapp can use without implementing the underlying infrastructure mechanics. Its authorization, execution, lifecycle, and outcome guarantees are supplied by the framework and enforced at the appropriate boundary.**

But we should not make Capability a giant universal interface containing everything from database connections to HTTP servers.

Instead:

- Framework lifecycle services are automatically composed.
- Typed Capabilities expose explicit reusable operations.
- Grants determine who can exercise them.
- Effects provide durable authority when operations have consequential or uncertain outcomes.
- Adapters integrate the underlying provider.
- Skills teach coding agents which supported mechanisms to use.

That keeps Go development idiomatic while preventing every AI coding agent from inventing its own infrastructure architecture.

## **6. My recommendation for the current v0.2.0 implementation**

The P6 addendum should explicitly capture this broader interpretation, not only isolated Sprite execution.

I would require a **framework capability and lifecycle catalog** with a traceability matrix for:

| Area                   | Framework responsibility                              |
| ---------------------- | ----------------------------------------------------- |
| Application foundation | Bootstrap, config, readiness, shutdown                |
| Database               | Neon connection, TLS, pools, migration tooling        |
| Background execution   | River workers, durable effects, recovery              |
| Security               | Identity, grants, credentials, tenant isolation       |
| Infrastructure         | Fly Machine/Sprite adapters and lifecycle             |
| Execution              | Capabilities, Effect integration, process supervision |
| Observability          | Correlated logs, traces, job outcomes                 |
| Developer experience   | Scaffolds, Skills, checks and conformance             |

Not every item needs a new API or package. The exercise should reuse what already exists and identify only genuine gaps.

**The product vision is simple:** a coding agent should be able to create a Miniapp that looks like ordinary, idiomatic Go business software, while Miniapp Studio quietly supplies the hard-earned operational machinery underneath it.

That is a much stronger developer experience than merely giving agents a collection of framework libraries.


# Miniapp Studio Capability and Framework-Managed Operations Guidelines

**Status:** Design guideline for the Miniapp Studio v0.2.0 implementation  
**Scope:** Framework APIs, runtime composition, admission, policy enforcement, execution, lifecycle, and coding-agent experience  
**Database baseline for v0.2.0:** PostgreSQL 18 (PG18) locally and Neon-hosted PostgreSQL; PG19 compatibility is deferred  
**Architecture:** Framework-only; Role 2a, Role 2b, and non-authoritative UI/Edge

## 1. Purpose and governing principle

Miniapp developers should concentrate on business behavior. Miniapp Studio should supply the reusable operating foundation required to build, run, secure, and maintain Go applications on the supported platform.

A developer should describe business inputs, outputs, rules, and intended outcomes. The developer should not have to reinvent database-pool lifecycle, configuration validation, worker supervision, credential brokering, durable dispatch, fencing, deployment adapters, shutdown ordering, or operational telemetry in every Miniapp.

The coding agent is expected to discover and use existing framework facilities before writing infrastructure plumbing. The framework makes the supported path convenient, checks it during development and admission, and enforces the guarantees that matter at runtime and infrastructure boundaries.

This is not a promise that all infrastructure work becomes invisible or that arbitrary Go code is proven safe. The framework owns common mechanics and their contracts. The Miniapp still owns its business rules, business authorization decisions, domain data, and business outcomes.

**Central rule:** application code expresses *what the business needs*; the framework supplies *how supported operations are configured, authorized, executed, observed, and recovered*.

## 2. Terminology: the Capability System has three layers

The *Framework Capability System* is the whole framework-provided operating model. It consists of three cooperating layers. Do not use the word `Capability` so broadly that the three layers become indistinguishable.

### Layer 1 — Framework-managed lifecycle

Common application machinery that is composed by the framework's Go runtime libraries, standard bootstrap, scaffold, or process lifecycle. Developers configure and extend it through supported hooks; they do not reimplement it in each application.

Examples include configuration loading and validation, database-pool construction, health/readiness, structured telemetry, process lifecycle, graceful shutdown, and River worker startup/drain/stop integration.

“Automatically composed” means ordinary in-process Go packages and runtime composition using the approved application entry point. It does **not** mean a hosted Studio service, sidecar, daemon, remote control plane, hidden network dependency, or implicit authorization grant. Features with external effects remain explicit and policy-controlled. Database migrations are explicit administrative operations, not an automatic action on every application boot.

### Layer 2 — Typed Capabilities

A **Capability** is a discoverable, typed, governed framework-provided operation that application code can request through a supported public API. The framework provides the implementation path and its authorization, execution, lifecycle, and outcome guarantees at the appropriate boundary.

Examples may include approved provider operations, scoped resource operations, or isolated execution when a concrete supported workload requires it. A Capability is not just a package import, a string in a manifest, a permission, or a raw provider client.

A Capability declaration does not itself authorize use. Authorization comes from validated identity, scope, and grants.

### Layer 3 — Durable Effects

The existing Effect protocol is the durable authority path for consequential, asynchronous, externally dispatched, or otherwise uncertain operations. It supplies stable logical identity, durable dispatch, deduplication, retry classification, dispatch certainty, reconciliation, and fencing as applicable.

An Effect is **not** another Capability and must not become a second workflow or dispatch engine. A Capability that has durable or uncertain consequences is invoked through the existing Effect authority. Pure calculations and safe synchronous operations should not be forced through durable Effect machinery when there is nothing to persist or reconcile.

### Relationship

```text
Miniapp business code
        |
        +--> framework-managed lifecycle (Layer 1 is composed around the app)
        |
        +--> typed Capability (Layer 2, when the app requests an operation)
                    |
                    +--> grant / identity / scope validation by the authority
                    |
                    +--> existing Effect protocol (Layer 3, when durable execution is required)
                                |
                                +--> approved provider / Fly adapter
                                +--> fenced result, reconciliation, and outcome
```

The implementation must preserve the distinction between these layers. For example, creating a database pool is normally Layer 1; requesting a scoped external operation is Layer 2; durably dispatching and reconciling a consequential operation is Layer 3.

## 3. Eight-area framework capability and lifecycle catalog

Use the eight areas below as the primary inventory axis. Every catalog entry must be tagged with its layer or layers, actual surviving mechanism, owner package/API, implementation gate/card, and verification evidence. The Dapr concept mapping in §4 is a secondary cross-reference, not a competing catalog.

| Area | Layer(s) | What application developers express | What Studio supplies | Enforcement / evidence focus |
|---|---|---|---|---|
| **Foundation** | 1 | Application configuration, supported lifecycle hooks, health semantics | Bootstrap, typed configuration and validation, readiness, signals, graceful shutdown, common process lifecycle | Startup rejects invalid configuration; shutdown order and cancellation tests; no secret defaults or ambient environment inheritance |
| **Database** | 1 (and Layer 2 only for explicitly scoped data operations) | Domain queries and transactions through approved Role 2b interfaces | PG18-compatible pool creation, Neon endpoint/TLS validation, pool limits, connection lifecycle, migration tooling, test database support | `dbenv.Pool` and `sslmode=verify-full` contract; endpoint provenance before Store opens; Role 2a has no DB handle; migration is an explicit admin task |
| **Background execution** | 1 + 3 | Business job handlers and scheduling intent through supported contracts | River integration, worker startup, health, claim/drain/shutdown; Effect-backed durable dispatch and recovery | Worker drain before pool close; transaction/dispatch atomicity where required; duplicate, retry, lease, cancellation, and restart tests |
| **Security** | 1 + 2 + 3 | Required application roles and business authorization rules | Identity propagation, grants/broker, secret references, environment projection, tenant/application isolation, enforcement hooks | Capability declaration is not a grant; Role 2b validates every consequential operation; Role 2a gets no ambient DB/provider credentials; negative cross-tenant and scope tests |
| **Infrastructure** | 1 + 2 | Target requirements and supported deployment intent | Fly Machine/Sprite adapters, target binding, resource profiles, deploy/boot verification, provider abstraction | Static target matrix, immutable artifact/deploy checks, first-boot verification, actual egress controls, teardown and residue evidence |
| **Execution** | 2 + 3 | Typed inputs, outputs, operation intent, resource/deadline requirements | Typed Capability APIs, execution envelope, adapters, cancellation, supervision, Effect dispatch, fencing, result validation | No arbitrary untracked dispatch; stable LogicalKey + call-site identity; Unknown reconciliation; schema validation; process and isolation tests |
| **Observability** | 1 + 3 | Business-relevant events and application context | Structured logs, traces, metrics, correlation IDs, durable run timeline and operational signals | Correlate logical effect, attempt, app/tenant, target, dispatch certainty, lease/fence, retry, cleanup, and terminal outcome; telemetry is not business authority |
| **Developer experience (DX)** | Cross-cutting | Business types, domain logic, handlers, acceptance criteria | Scaffolds, idiomatic examples, versioned Skills, `studio check`, admission diagnostics, conformance harness, remediation guidance | Agent guidance is not a security boundary; generated examples must use supported public contracts; CI detects policy/Skill drift |

### Inventory record required for each item

Each concrete catalog item must identify:

1. **Stable name and purpose** — the framework concern and the repeated application boilerplate it removes.
2. **Layer** — 1, 2, 3, or an explicit combination; do not label ordinary lifecycle services as typed Capabilities merely to fit the name.
3. **Reusable responsibility** — what belongs in Studio and what remains business-specific.
4. **Source mechanism** — the current package, API, test, adapter, or documented gap.
5. **Disposition** — RETAIN, REPLACE, EXTRACT, REMOVE, or DEFER.
6. **Canonical survivor** — exact package/API or approved replacement; no vague “framework handles it” entry.
7. **Role and target** — where it is available and where it is prohibited.
8. **Authorization and policy** — identity, grants, scope, budgets, and relevant EX policy IDs.
9. **Implementation owner** — gate/card and dependencies.
10. **Proof** — positive tests, negative tests, conformance tests, and evidence references.

Reuse existing B1/D1/C4/Dapr and implementation evidence where the source and repository state still match. Reverify package paths, importers, call sites, and behavior when the relevant implementation branch changes; historical evidence is not proof of a newly moved or replaced implementation.

## 4. Dapr cross-reference: retain useful concepts, not the Dapr runtime

The Dapr matrix is a secondary mapping of reusable concepts into the eight-area catalog. It does not authorize adopting Dapr itself, sidecars, actors, a mesh, remote configuration service, or a new plugin/runtime system.

| Concept | Catalog area | Layer | Studio treatment |
|---|---|---:|---|
| Configuration | Foundation / Security | 1 | Adopt typed configuration, strict validation, secret references, and fail-fast readiness |
| Health and readiness | Foundation / Observability | 1 | Adopt lifecycle and health contracts; readiness reflects required dependencies and startup checks |
| Service invocation | Infrastructure / Execution | 2 | Adapt as typed, identity-scoped Capability calls over approved transport; no arbitrary service proxy |
| Pub/sub | Background execution | 1 + 3 | Adapt through existing River and durable Effect contracts; no new broker or queue engine |
| Workflow | Background execution / Execution | 3 | Use existing Effect and workflow mechanisms where justified; DBOS remains deferred unless an approved class proves need |
| State | Database | 1 | Typed PostgreSQL access under Role 2b authority; no general state API or DB access for Role 2a |
| Bindings / provider integrations | Infrastructure / Execution | 2 | Adapt provider-neutral typed contracts behind verified adapters |
| Secrets | Security | 1 + 2 | Use references and broker-mediated resolution; no raw long-lived secrets in Role 2a or source/build artifacts |
| Resiliency | Background execution / Execution | 1 + 3 | Reuse bounded retry, Effect outcome, and reconciliation rules; no retry policy that blindly redispatches Unknown |
| Observability | Observability | 1 + 3 | Adopt correlated telemetry and run timeline; never use logs as an authority ledger |
| Identity | Security | 1 + 2 + 3 | Reuse identity, grants, and fencing; validate at the authoritative boundary |
| Jobs | Background execution | 1 + 3 | River-native jobs and explicit admin processes; no second scheduler |
| Locks / coordination | Background execution / Execution | 3 | Reuse PostgreSQL-backed leases, claims, and fencing; no generic actor/lock service |
| Actors | — | — | Reject for v0.2.0; not required by the approved model |
| Sidecar / service mesh | — | — | Reject; no Dapr runtime or sidecar dependency |
| Framework conversation API | — | — | Reject; Role 2a owns model invocation through approved model integration |
| Remote configuration store | — | — | Reject; process configuration is local environment projected under the Factor III contract |
| Crypto block | — | — | Defer unless a concrete cross-Miniapp requirement and separate approval emerge |

If the repository's canonical Dapr matrix uses a different row count or labels, preserve that historical inventory and use this table as a conceptual crosswalk; do not delete or silently rewrite earlier evidence.

## 5. Capability contract and descriptor

A Layer 2 Capability is a typed public contract, not an unrestricted function pointer. Its declaration should make the following discoverable to application developers, coding agents, admission, and runtime enforcement:

| Field | Required meaning |
|---|---|
| Stable ID and API version | Namespaced identity and compatibility version; never identify a Capability by an unversioned display name alone |
| Purpose | Human-readable operation and supported use case |
| Input / output | Typed Go inputs and outputs plus schema/version where data crosses a process or trust boundary |
| Allowed roles | Role 2a, Role 2b, UI/Edge, or trusted operator tooling; explicit deny by default |
| Required grants | Permission scope, target resources, expiry/revocation expectations; declaration does not issue the grant |
| Effect classification | Pure/local, bounded synchronous, read-only external, or durable/consequential/uncertain; state why Effect is or is not required |
| Targets and profiles | Approved Fly target(s), resource bounds, isolation and egress needs; no dynamic placement engine |
| Lifecycle | Deadline, cancellation, cleanup, disposal, and restart behavior |
| Outcome semantics | Typed result and failure classes; whether outcome can be Unknown and how it is reconciled |
| Policy bindings | Applicable EX policy IDs and actual enforcement points |
| Observability | Correlation fields, audit events, metrics, and terminal outcome |
| Verification | Positive, negative, race/failure, conformance, and fake-adapter tests |
| Compatibility and owner | Maintainer, deprecation rules, migration path, and release support |

This is the required information model, not a mandate to introduce a new runtime registry or duplicate the existing policy registry. Prefer deriving discoverability and generated documentation from the canonical typed API and its metadata. Add a machine-readable catalog only where admission, Skills, or tooling need it; there must not be independently maintained competing sources of truth.

There is no arbitrary runtime plugin loading or marketplace in v0.2.0. The set of supported Capabilities is compiled, versioned, and reviewed as framework code. Unknown or unsupported Capability IDs fail closed at admission and runtime boundaries.

## 6. How enforcement works

Enforcement is layered. Skills and documentation teach the supported route; they do not certify that the route was followed.

### 6.1 Typed API and package boundaries

- Expose supported operations through narrow public packages and typed inputs/outputs.
- Keep provider SDKs, raw credentials, Fly API details, database handles, and internal broker exchange mechanisms out of application-facing packages unless specifically authorized by the role contract.
- Use constructors and context types that require explicit identity/scope where appropriate. Do not rely on a caller-supplied tenant string as proof of identity.
- Keep `sdk` and shared public contracts minimal, provider-neutral, and free of privileged implementation dependencies.
- Avoid exposing general-purpose `Execute`, raw HTTP, raw SQL, or arbitrary command APIs where a constrained operation is intended.

Go's type system cannot prove arbitrary application behavior safe. Describe guarantees accurately: typed/unavailable through the supported API, detected by a blocking static check, or bounded by runtime/infrastructure controls.

### 6.2 Capability declaration and admission

- Applications declare the framework capabilities they need through the existing versioned Miniapp specification/manifest or the approved typed registration mechanism.
- Do not add a second manifest or parallel registration service. If the current schema needs extension, version it deliberately, preserve compatibility, and test old and new admitted artifacts.
- Admission verifies that every declared Capability exists, is supported at the declared API version, is allowed for the application's role and target, and has all required policy bindings.
- Admission rejects unknown IDs, unsupported versions, role/target mismatches, forbidden packages/imports, undeclared privileged integrations, and policy violations.
- Static analysis checks known bypass patterns and package boundaries. These checks are blocking for patterns they recognize, not a proof that arbitrary Go code cannot bypass all controls.

### 6.3 Runtime authorization

- Core derives the authenticated principal and application/tenant scope from trusted runtime identity, not from untrusted request fields.
- Core validates the specific grant, resource scope, expiry, revocation, budget, and relevant business authorization at execution time.
- A declared Capability without a valid grant is denied.
- Role 2a receives only the narrow, scoped operation/result interface it needs. It receives no direct database handles, unrestricted business-provider credentials, or broad infrastructure credentials.
- Role 2b remains authoritative for database access, business state, provider Connections, and consequential effects.
- UI/Edge communicates through Core APIs and never obtains direct DB or effect authority.

### 6.4 Effect enforcement

For durable, consequential, asynchronous, or externally uncertain operations:

- Route invocation through the existing Effect protocol and PostgreSQL-backed durable authority.
- Bind stable identity to the business LogicalKey and stable call site; keep attempt IDs distinct.
- Persist dispatch state and outcome using the existing transaction/Effect design. Where a business-state mutation and durable dispatch record must be atomic, prove that they share the required transaction boundary.
- Distinguish `NotDispatched`, `Dispatched`, and `Unknown`.
- Never blindly redispatch Unknown. Reconcile, attach, prove non-dispatch, or use a documented idempotent same-identity recovery rule.
- Deduplicate duplicate logical operations and reject stale callbacks through Core-owned fencing.
- Validate all returned data against declared output schemas before business logic consumes it.

Do not create a second outbox, dispatch engine, scheduler, workflow engine, or execution authority. Removing Gateway-specific outbox machinery is safe only after the independent Effect-over-Postgres authority, transaction atomicity, River consumption, deduplication, and reconciliation tests are demonstrated.

### 6.5 Runtime and infrastructure enforcement

Enforce at the actual boundary:

- Identity, grant scope, tenant/application isolation, and credential access.
- Deadline, cancellation, resource limits, and bounded retries.
- Machine/Sprite target binding and first-boot verification.
- Network egress at a named firewall/proxy/gateway boundary or deny the operation when the restriction cannot be enforced.
- Child-process identity and environment allowlists, process-group termination, bounded reaping, and orphan cleanup.
- Sprite clean starting state, isolation scope, cleanup outcome, and residue prevention.
- Readiness, drain, pool shutdown, and resource teardown.

A policy string or manifest declaration is not enforcement by itself. Each guarantee needs a named enforcing component and a test that proves both the allowed and denied cases.

## 7. Role and authority rules

| Principal | What it may do | What it must not do |
|---|---|---|
| Role 2a | Interpret user intent, use explicitly exposed model/tool Capabilities, prepare proposals, call scoped Core interfaces | Access DB, hold unrestricted provider credentials, mint/expand grants, authorize consequential effects, bypass Core, or run arbitrary infrastructure commands |
| Role 2b | Validate authorization, read/write authoritative Miniapp state, operate grants/broker, invoke durable Effects, reconcile outcomes | Treat untrusted Role 2a output as authorization; blindly retry Unknown; bypass policy or fencing |
| UI/Edge | Authenticate/route requests and present results through Core APIs | Direct DB access, business-effect authority, or privileged provider credentials |
| Trusted operator tooling | Perform explicitly authorized deployment, migration, provisioning, and decommission actions | Leak operator credentials into app processes, build artifacts, Sprite workloads, or coding-agent context |

Role 2a and Role 2b are application roles, not framework service tiers. The framework's own packages are not a third role.

## 8. Layer 1 lifecycle composition rules

Layer 1 is the default operating foundation, composed through the standard Go runtime and scaffold. It must be predictable rather than magical.

- Use one documented application bootstrap path and a small set of explicit lifecycle hooks.
- Validate configuration before readiness; reject unknown fields and invalid combinations; do not silently invent secret defaults.
- Construct and close shared resources centrally. A handler should receive the approved repository/service dependency, not construct a new Neon pool per request.
- Check the Neon endpoint and TLS policy before opening the application Store. Use PG18 for the required v0.2.0 local lane; Neon is the hosted PostgreSQL provider. PG19 remains deferred.
- Run migrations through an explicit administrative command/task with clear identity, locking, deadlines, and evidence. Do not run migrations implicitly on every web/worker boot.
- Start River workers through the framework lifecycle. Stop intake, drain/finish or fence in-flight work within bounded limits, then close database pools.
- Use a standard health/readiness/telemetry surface. Readiness must not be reported before required dependencies and safety checks are satisfied.
- Keep local and hosted authority modes distinct. Docker-local PG18 tests prove local behavior; they do not prove live Neon or Fly behavior.
- Avoid hidden remote calls during ordinary package initialization or application startup unless explicitly part of the documented boot contract.

## 9. Adding a Capability or framework-managed facility

Adding a capability must solve a repeated framework concern, not merely move one Miniapp's business logic into a reusable package.

### Step 1 — Establish the need

Document at least one concrete use case and why the behavior belongs in Studio. Identify likely reuse across Miniapps. If it is domain-specific, keep it in the Miniapp.

### Step 2 — Search before designing

Inspect existing public APIs, internal packages, Skills, manifests, adapters, policies, tests, and callers. Prefer extending a sound existing mechanism. Do not create a parallel abstraction for a capability already covered by Effect, River, grants/broker, lifecycle, or an adapter.

### Step 3 — Classify the layer

State whether the change is:

- Layer 1: framework-managed lifecycle or common runtime support;
- Layer 2: an explicitly invoked typed Capability;
- Layer 3: a durable Effect behavior;
- or a composition across layers.

Explain why this layer is correct. Do not turn a lifecycle concern into an app-invoked Capability merely for naming consistency.

### Step 4 — Define the contract

Specify stable ID/API version where applicable, typed inputs/outputs, allowed roles, grants, scope, target constraints, lifecycle, error/outcome semantics, policy IDs, observability, compatibility, and owner.

The public API should be the smallest idiomatic Go abstraction that keeps infrastructure details behind the framework boundary.

### Step 5 — Implement the canonical mechanism

Implement or extend the canonical package and adapter. Keep privileged implementation details internal. Do not add dynamic plugin loading or an unreviewed runtime registry. A provider-specific implementation must conform to the same provider-neutral contract.

### Step 6 — Bind policy and enforcement

Identify applicable EX policies and LC lifecycle stages. Name the static/admission/runtime/infrastructure enforcement point for each guarantee. A Skill or document alone cannot close an enforcement requirement.

### Step 7 — Test positive and negative behavior

At minimum, add:

- Public contract and type/API tests.
- Allowed use and denied use tests.
- Missing/expired/revoked grant and wrong-scope tests, where applicable.
- Role/target mismatch and unauthorized credential tests.
- Cancellation, timeout, duplicate, retry, stale-fence, and Unknown-outcome tests when the operation has those semantics.
- Fake-adapter tests and PG18 integration tests when database behavior is involved.
- Lifecycle, cleanup, and residue tests when resources/processes are created.
- Conformance tests demonstrating that an application cannot bypass the supported contract through known import/API paths.

Hosted Fly/Neon guarantees require separately authorized live evidence; fake tests do not establish them.

### Step 8 — Integrate developer experience

Update scaffolds, idiomatic examples, Skills, API docs, `studio check`, admission diagnostics, and remediation guidance. Show what the developer writes and what Studio supplies. Do not require developers to reproduce the provider adapter or lifecycle plumbing.

### Step 9 — Version and release

Define compatibility, rollout, deprecation, and rollback behavior. New required manifest fields, stricter admission rules, or public API changes need versioned compatibility handling. Record the source version and evidence.

### Step 10 — Close traceability

Update the eight-area catalog, Dapr cross-reference, policy bindings, implementation card, tests, and evidence links. No Capability is complete merely because its Go package compiles.

## 10. Changing, deprecating, or removing a Capability

Removal is a controlled lifecycle, not a directory deletion.

1. **Inventory:** find all imports, callers, manifests, generated code, Skills, templates, docs, tests, adapters, policies, grants, and persisted references.
2. **Classify:** decide whether the API is obsolete, duplicated, unsafe, domain-specific, or being replaced. Record why.
3. **Select replacement:** name the canonical replacement and map each retained caller to it. If no replacement is needed, prove no supported v0.2.0 workload depends on the old behavior.
4. **Migrate:** move contracts and callers before deleting the source package. Preserve behavior and authorization boundaries. Do not maintain two independent authorities during transition.
5. **Deprecate:** where consumers exist, mark the old API deprecated, document migration, define a compatibility window, and provide diagnostics. For a security-critical capability, immediate disablement may be required; fail closed and explain the break.
6. **Revoke and clean up:** revoke affected grants, remove obsolete manifest declarations and adapter access, retire credentials/resources using the approved lifecycle, and retain non-secret audit evidence.
7. **Remove references:** update Skills, scaffolds, generated docs, examples, policy bindings, allowlists, and negative tests. Ensure no stale policy or unknown ID is silently accepted.
8. **Prove absence and safety:** rerun importer/caller searches, build, vet, admission, contract and conformance suites, and any PG18 integration tests affected by the change. Add a negative test proving the removed capability is rejected.
9. **Record compatibility:** document the removal/version boundary and rollback strategy. Do not silently grandfather an unsafe capability.

A removal is blocked when a retained caller or required framework responsibility would lose its only implementation, when a durable authority path would be weakened, or when the replacement cannot be demonstrated. A package can be removed while its reusable contract survives elsewhere; conversely, retaining a package name is not proof that its contract is preserved.

## 11. Explicitly prohibited patterns

- Each Miniapp implementing its own Fly client, Neon pool manager, credential broker, worker supervisor, retry engine, durable dispatcher, lease/fencing system, or telemetry correlation format when Studio already provides the supported facility.
- Raw provider credentials, broad Fly tokens, Neon management keys, or ambient parent environment passed to Role 2a or untrusted child execution.
- Role 2a direct database access or authority to execute business effects.
- A Capability declaration treated as authorization.
- Untracked consequential side effects from synchronous request handlers.
- Blind redispatch after `Unknown`.
- A second outbox, queue, scheduler, workflow engine, policy engine, or general placement engine.
- Arbitrary dynamic plugin loading or user-supplied executable Capability implementations.
- A provider-specific public SDK contract where a provider-neutral contract is feasible.
- Automatic application migrations on every boot.
- Claiming arbitrary Go code is sandboxed or proven safe because it passed static checks/admission.
- Treating Skills, documentation, or self-attestation as the enforcement authority.

## 12. Developer and coding-agent workflow

The supported workflow is:

1. **Discover:** inspect the versioned Capability/lifecycle catalog, Skills, public APIs, and framework version.
2. **Select:** identify the smallest existing facilities that satisfy the business requirement; state required roles, grants, targets, and acceptance tests.
3. **Implement business logic:** write domain types, rules, handlers, and business-specific persistence/authorization logic using the supported public interfaces.
4. **Compose:** declare/configure required lifecycle components and explicitly request required Capabilities; do not hand-roll framework plumbing.
5. **Validate:** run local checks, static analysis, policy checks, and admission. Diagnostics identify the violated contract and remediation.
6. **Test:** run fake-adapter, hermetic, and local PG18 tests appropriate to the change. Distinguish local proof from live provider proof.
7. **Deploy:** trusted operator tooling validates immutable artifact identity, policy version, role/target, grants, and provider configuration. The application cannot certify itself.
8. **Operate:** framework lifecycle, Effect timeline, logs, traces, health, and recovery contracts support diagnosis without manually stitching unrelated logs or querying internal tables.

The coding agent may explain why it believes a Capability is appropriate. It cannot self-authorize a grant, waive policy, certify admission, or execute owner-only infrastructure operations.

## 13. Representative developer-experience example

The example below is conceptual, not a prescribed Go signature. It illustrates the division of responsibility for an appointment-booking Miniapp.

| Concern | What the developer/agent would otherwise reinvent | What Studio provides |
|---|---|---|
| Startup | Parse env, validate configuration, initialize resources | Typed config, bootstrap, readiness, lifecycle hooks |
| Database | Parse DSN, configure TLS, create/retry/close pools | Neon-aware Role 2b pool contract, PG18 local test path, endpoint checks |
| Booking rules | Availability, booking validation, customer-specific policy | Remains Miniapp business logic |
| Confirmation | Coordinate DB write, duplicate handling, external confirmation, uncertain result | Typed Capability plus Effect when consequential; stable identity, authorization, reconciliation and fencing |
| Notifications | Manage provider credentials, transport, retries, duplicate sends | Scoped provider integration and durable Effect where required |
| Workers | Start River, stop intake, drain, close pools | Framework worker lifecycle and shutdown ordering |
| Operations | Correlate job, provider attempt, retry, timeout, and final outcome | Standard telemetry and correlated execution timeline |
| Deployment | Hand-roll Fly-specific target and boot assumptions | Approved Fly adapters, target checks, boot verification, operator tooling |

The Miniapp's code remains focused on business intent: validate a booking request, calculate availability, apply booking rules, and decide the business outcome. Studio supplies common lifecycle and execution mechanics. The exact public Go calls must be taken from the verified canonical package/API; this guideline intentionally does not invent signatures.

## 14. v0.2.0 implementation boundaries and preservation gates

This guideline does not expand the approved v0.2.0 release into every possible framework feature.

- PG18 is the only required PostgreSQL compatibility target. PG19 is deferred and is not a v0.2.0 test, CI, digest, or release requirement.
- Neon is the hosted PostgreSQL provider. Fly Managed Postgres remains prohibited.
- Fly Machines and Sprites remain the approved infrastructure targets under the current two-role architecture.
- Implement only common lifecycle and Capability mechanisms supported by concrete v0.2.0 needs. Document unused or unproven optional facilities as deferred.
- Do not reintroduce Gateway/Builder/hosted coding-agent functionality.
- `miniapp-studio-v0.2.0-implementation-plan-v3.md` is the governing implementation plan (amended 2026-12-11 per V3 §3/§21; v1/v2 remain immutable history); this guideline is a supporting contract, not a replacement plan.

### 14.1 Primitive preservation traceability

Before a destructive package removal, map each reusable responsibility to its surviving package/API, implementation card, tests, and dependencies. If a package contains both reusable and product-specific behavior, split the disposition at the responsibility level.

### 14.2 `capability/` preservation gate

Inspect the package, importers, callers, tests, and transitive dependencies. Retain or relocate reusable public Capability contracts before removal. If removed, name the canonical replacement, migrate retained callers, and prove Miniapp usage without private Studio imports. Directory deletion alone does not satisfy this gate.

### 14.3 Outbox / Effect preservation gate

The old Gateway outbox-family may be removed only after demonstrating that the independent Effect-over-Postgres authority survives. Prove:

- Durable Effect records and stable logical identity remain.
- Business-state mutation and durable dispatch records share the required transaction boundary where atomicity is required.
- Duplicate requests deduplicate and retries follow explicit certainty rules.
- `Unknown` outcomes reconcile without blind redispatch.
- River consumes durable work without relying on removed Gateway command machinery.
- Existing failure, concurrency, and duplicate-dispatch tests cover the surviving path.

If this evidence is missing, block the destructive outbox removal. Do not add a second dispatch engine to compensate.

### 14.4 P6 addendum and implementation mapping

The Capability addendum should use the eight-area catalog as its primary axis and retain the Dapr concept matrix as a secondary axis. Each item must have a layer tag, source mechanism, disposition, surviving package/API, implementation gate/card, tests, and dependencies.

Reuse existing evidence when the underlying code and commit are unchanged. Reverify package placement, importers, and behavior after relevant extraction or removal commits. A1 grants/broker extraction may continue if it does not destroy or preclude the Capability contract. A2 destructive removals wait for the applicable primitive-preservation gates to pass.

## 15. Completion criteria

The Capability System is coherent when:

- Developers can identify the supported lifecycle facilities and Capabilities without searching product-specific implementation code.
- Standard Go application lifecycle and infrastructure plumbing are composed from framework libraries and scaffolds rather than reimplemented per Miniapp.
- Typed Capabilities are distinct from grants, Effects, and adapters.
- Admission and runtime both reject unsupported, unauthorized, or incompatible use.
- Consequential/uncertain operations use the existing durable Effect authority.
- Role 2a, Role 2b, and UI/Edge boundaries remain enforced.
- Every reusable primitive has a disposition and a traceable implementation, card, and test.
- Removing old product packages does not remove reusable contracts or durable dispatch authority.
- Adding, changing, deprecating, and removing a Capability has a defined compatibility and evidence process.
- At least one representative Miniapp demonstrates business-focused application code with framework-owned operational mechanics.
- Documentation, Skills, scaffolds, admission, and runtime behavior agree; Skills alone never establish compliance.

**Success looks like ordinary, idiomatic Go business code running on a well-governed foundation—not every AI coding agent building its own miniature platform.**



**Yes. Capability implementation is part of the v0.2.0 roadmap, but it is distributed across G0–G6 rather than being a standalone milestone.**

The distinction is that P6 defines and preserves the Capability architecture; the implementation gates progressively deliver it.

## **Where it happens**

| Roadmap stage                         | Capability implementation                                                                                                                          |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| **G0 — Foundation and preservation**  | Inspect existing packages, preserve reusable primitives, migrate contracts where necessary, and remove obsolete Gateway-specific machinery safely. |
| **G1 — Core contracts**               | Implement or finalize the typed Capability contract, its integration with Effect, identity, dispatch certainty, fencing, and supervision.          |
| **G2 — Security and authorization**   | Connect Capabilities to grants, broker, credentials, resource scope, and runtime authorization.                                                    |
| **G3 — Enforcement**                  | Make declarations discoverable and enforceable through the policy registry, admission, static checks, and conformance tests.                       |
| **G4 — Infrastructure and lifecycle** | Connect the public contracts to supported Fly targets, deployment adapters, resource management, and execution lifecycle.                          |
| **G5 — Developer experience**         | Provide Skills, scaffolds, idiomatic Go examples, documentation, and diagnostics so coding agents use existing facilities.                         |
| **G6 — Acceptance**                   | Prove the complete framework behavior through local PG18 and authorized hosted acceptance tests.                                                   |

This sequencing follows the implementation plan's existing gates. G1 has the public-contract work; G2 the authorization and credentials; G3 policy enforcement; G4 runtime and lifecycle; G5 documentation; and G6 release acceptance.&#x20;

implementation-plan-v2.md



## **What is actually delivered in v0.2.0?**

I would distinguish three deliverables:

Required

**Layer 1 — Framework-managed operating foundation**

The common Go application lifecycle and infrastructure mechanics: configuration, Neon connectivity, pool management, health, shutdown, River lifecycle, observability, and deployment integration.

Required

**Layer 2 — A real, usable typed Capability foundation**

A discoverable and governed contract, with authorization, role boundaries, supported implementations, policy checks, and tests. It must be usable by Miniapp developers without private Studio imports.

Required

**Layer 3 — Existing durable Effect authority**

Preserve and integrate the existing Effect-over-Postgres execution machinery. Do not create another dispatch engine.&#x20;

roadmap3_consolidated(1).md



Conditional / deferred

**Every possible specialized Capability**

Do not implement arbitrary isolated execution, generated-code execution, or unused provider integrations just to create a large Capability catalogue. Each additional operation needs a concrete v0.2.0 requirement and a viable security boundary.

## **One gap I want the P6 addendum to catch**

The current v2 plan has G1-09 for Dapr-inspired component contracts and separate cards for Effect, grants, policies, and adapters. But it does not name a single end-to-end **typed Capability implementation acceptance criterion** clearly enough.

I would make P6 explicitly trace that requirement into G1 and its downstream gates. If G1-09 is insufficient, add a narrowly scoped implementation card. Do not assume that writing a Capability guideline or catalog means the actual public API has been implemented.

**My architectural direction:** v0.2.0 must ship a functioning Capability foundation, not just Capability documentation. But it does not need to ship an unlimited library of operations.

The success test is that an AI coding agent can create a normal Go Miniapp, implement its business rules, and use Studio's supported operating foundation instead of building its own miniature infrastructure platform.