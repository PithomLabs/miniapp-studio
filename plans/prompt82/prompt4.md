# Prompt 4 — Plan Miniapp Studio v0.2.0 as a two-role, Fly + Neon Go framework

## 1. Role and assignment

Act as the principal Go framework architect, Fly.io runtime architect, PostgreSQL/Neon architect, application-security architect, and release planner for PithomLabs / Miniapp Studio.

Your assignment is to inspect the actual Miniapp Studio repository and produce a **repository-grounded, implementation-ready plan for the Miniapp Studio v0.2.0 release**, governed by `miniapp-studio-framework-charter-v0.2.0.md`.

This is a **planning-only task**. Do not implement the roadmap. Do not edit Go source, tests, schemas, migrations, Taskfiles, CI, dependencies, runtime behavior, deployment code, generated code, global agent guidance, Skills, or downstream application repositories. Do not create, stop, or mutate Docker containers. Do not provision or mutate Fly or Neon resources. Do not issue, rotate, revoke or expose credentials. Do not commit, push, merge, tag, or release.

Permitted outputs are:

- one canonical v0.2.0 implementation plan;
- the required tracker workflow files for that plan, using the target repository's governing tracking instructions;
- append-only evidence that this planning task itself legitimately produces;
- at most three ADRs, only if a real owner-level architectural decision cannot be closed from existing approved contracts. Every ADR must correspond to a named unresolved decision, record options/consequences, recommend a default, and identify the exact owner approval required. Do not create ADRs as decoration.

The plan must resolve architecture and sequencing before implementation agents begin. Do not merely restate the charter as tickets. Distinguish current implementation, obsolete product scope, reusable code, replacement design, v0.2.0 requirements, and deliberate deferrals.

## 2. Governing documents and repository boundaries

Read the following documents in full when present in the Studio repository or supplied as task attachments:

1. `miniapp-studio-framework-charter-v0.2.0.md` — governing target architecture.
2. `AGENTS.md`, `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`, `AGENTS_TODO.md`, `AGENTS_ZERO_CLI.md`, `AGENTS_CONTAINER.md`, and applicable Skills in the Studio repository.
3. `AGENTS(20261210-121141).md` — supplied downstream `PithomLabs/miniapps` repository operating reference.
4. `AGENTS_ROLE_BOUNDARIES(1).md` — supplied downstream Distance role-boundary reference.
5. Accepted ADRs, technology-boundary policy, Effect/Capability contracts, River/DBOS contracts, Neon/TLS decisions, Fly Machine/Sprite contracts, public SDK/API contracts, Taskfiles, CI, tests, release/versioning docs and existing plans.
6. Actual Studio source tree, module structure, version markers, tags/releases and worktree state.
7. The downstream `PithomLabs/miniapps` checkout only if it is already locally available or explicitly configured by the repository. Do not clone/fetch it or perform network mutations merely to satisfy this planning task.

### 2.1 Precedence

Apply this precedence:

1. Latest explicit owner decisions and this charter/prompt.
2. Accepted ADRs and still-valid security/technology contracts, except where explicitly superseded here.
3. The framework charter as target architecture.
4. Current source/tests/configuration as evidence of current behavior, not authority to preserve obsolete scope.
5. Supplied downstream `AGENTS.md` and `AGENTS_ROLE_BOUNDARIES.md`, within their stated `PithomLabs/miniapps` / Distance scope and after applying the owner clarification below.
6. Prior roadmaps, old prompts and review commentary after current-applicability classification.
7. Your own recommendation.

**Current repository behavior is current-state truth; the charter is target-state authority.** The downstream AGENTS files provide important Role 2a/2b application boundaries and workflow contracts, but their former description of Miniapp Studio as a hosted authoring/governance control plane is superseded by the latest owner direction. Do not preserve that old control-plane model by precedence or inertia.

### 2.2 Only two numbered Miniapp roles; the framework is not a role

Some legacy documents describe Studio as a separate numbered governance plane. That model is retired. Do not preserve or recreate it as an architectural role, runtime principal, package owner, deployment class, implementation classification, hosted service, or database. The **Studio framework is not an application role at all**. It encodes and enforces cross-cutting requirements through published contracts, typed APIs, static/admission tooling, generated guidance, conformance tests, and runtime libraries used by the two Miniapp roles. Every valid governance obligation must be translated into a concrete framework mechanism or an explicitly human-owned external action; deleting the old service model must not silently delete the required control.

Only the following numbered Miniapp application roles remain:

- **Role 2a:** bounded conversational-agent runtime. It is the deployed Miniapp's product/runtime agent, not the external coding agent that writes source code.
- **Role 2b:** deterministic business authority and durable Core.

UI/Edge may exist as a presentation/ingress process, but it is not a third business role or authority. It calls Role 2b through public APIs and does not own business state/effects.

The plan must identify all obsolete Studio-as-hosted-governance/control-plane statements in supplied and repository docs and prepare a minimal follow-up documentation migration proposal. Replace such wording with the precise framework enforcement mechanism or human-owned approval boundary. Do not edit downstream repositories during this planning task.

### 2.3 Distinguish the two repositories

The Studio repository contains the framework. The downstream `PithomLabs/miniapps` repository contains deployable Miniapps and application business logic. Preserve this boundary. Miniapp apps consume versioned public Studio packages/APIs only; neither repo may import the other's private implementation packages or duplicate private authority code.

The supplied Miniapps repository `AGENTS.md` and role-boundary guide contain valid downstream engineering rules, but some passages describe Miniapp Studio as a separate hosted authoring/governance plane. That description is superseded. Preserve their Role 2a/2b boundaries, code-placement rules, authority separation, shared-contract purity, test ownership, fakes restrictions, Taskfile-first/zero-CLI rules, owner gates, and repository-specific card/tracker conventions. Translate any former Studio governance responsibility into a framework API/policy/admission/conformance mechanism or an explicitly owner-held external action. Decide whether `.miniapps-pin`, sync tasks and caches remain useful strictly as reproducible conformance fixtures. They must not imply that Studio hosts, provisions, approves, deploys, or operates Miniapp applications. Record exact docs/tasks/code requiring later amendment.

## 3. Binding product and technology decisions — do not reopen

### 3.1 Framework-only product

Miniapp Studio is a Go framework and local/CI toolchain for building, checking, and running robust Miniapps. It is not a hosted coding-agent service, Builder platform, remote developer workspace, SaaS control plane, tenant/project portal, or central application business authority.

Coding agents are external development instruments. They use framework APIs, Skills, policy registry, examples, generators, static checks and conformance gates from their own environments. They are not Role 2a and are not deployed by Studio.

No hosted agent runtime, Builder Sprite, managed agent session, Agent Gateway, hosted prompt/callback/approval/review workflow, or coding-agent placement class is target functionality. Inventory such code/docs/resources for `REMOVE`, `REPLACE`, `RETAIN`, or `OWNER-DECISION`. Preserve generic supervision, authorization, secrets, Effect, observability, lifecycle or deployment primitives only when a Miniapp framework need is proved.

### 3.2 Exactly two Miniapp application roles

**Role 2a — bounded conversational-agent runtime:** understands customer/user language, retrieves approved knowledge, reasons within a bounded turn, calls the approved model through a narrow provider Connector, uses only declared tools, and returns response/proposals. It does not own durable business state, direct DB access, consequential business authorization, or raw business-provider credentials.

**Role 2b — deterministic business authority and durable Core:** owns application records, current policy/state, durable acceptance, inbox/outbox, run/effect records, authorization, budgets, idempotency, fencing, external business effects, reconciliation and authoritative receipts. It remains correct when Role 2a is wrong, duplicated, delayed, asleep, restarted or unavailable.

Role 2a proposes; Role 2b validates and authorizes at effect time. A model result, tool call or proposal is never itself permission. Preserve durable at-least-once dispatch with dedupe/idempotent effect behavior; do not promise exactly-once network delivery.

Role 2b does not need an LLM in its critical authorization path. If the model provider is unavailable, Role 2b must still durably accept eligible events, preserve business state, enforce human takeover, pause unsafe work, reconcile uncertain outcomes and surface pending owner action. Human takeover atomically changes ownership/state and increments a monotonic generation; hand-back is explicit and advances generation again. Role 2b rejects stale Role 2a proposals/effects at the effect boundary. UI stop signals and prompt instructions are not fencing. Role 2b enforces hard budgets by pausing new cost-bearing work at or before the approved cap; no continue-and-notify-later behavior. Customer content, retrieved material, provider responses and model outputs are untrusted and cannot change policy, consent, permissions, budgets, tool definitions or Connector grants.

UI/Edge is only an ingress/presentation adapter. It cannot read/write Core tables directly, authorize business effects, or hold unrestricted business-provider credentials.

### 3.3 Cross-role package placement and contract

For the supplied Distance application, preserve these owner-approved placements unless the actual target repository contains a later owner-authorized change:

| Downstream path | Responsibility |
|---|---|
| `distance/agent/` | Role 2a implementation |
| `distance/core/` | Role 2b Core, orchestration, authorization and effect coordination |
| `distance/db/` | Role 2b persistence, migrations and DB tests |
| `distance/core/runtime/v1/` | Shared, authority-free Role 2a/2b contract; verify and preserve audited standard-library-only/execution-free design where still true |
| `distance/ui/` | UI/Edge, no direct DB/business authority |
| `distance/fakes/` | Test-only and approved local-tooling doubles, not production paths |
| `distance/local/` | Local startup/lifecycle tooling, not production authority |
| `distance-agent-2a/`, `distance-agent-2b-ui/` | Planning/governance directories, not application implementation roots |

Other example apps remain independent and must not be forced into Distance's directory structure. Dependency direction is strict: Role 2a and Role 2b share only designated public, authority-free contracts and authenticated APIs/callbacks. No private cross-role imports, shared mutable structs as protocol, direct DB access by Role 2a/UI, or filesystem shortcuts.

The supplied downstream AGENTS documents include a strong role ownership and code-placement model. Preserve the Role 2a/2b invariants, R-0 `distance/` placement, UI/Edge limitation, contract purity, test ownership, fakes restrictions and Taskfile/evidence rules. Remove the old separate Studio-role classification and re-express Studio's responsibilities as framework contracts and enforcement mechanisms. Preserve the downstream P4 ruling: P4 (Core durability and effects) is a Role 2b workstream, limited to Role 2b code, the designated Shared Contract and Test Fixture; a Role 2a production file in P4 is a blocker. Studio v0.2.0 may provide public framework primitives consumed by P4 but does not implement the downstream P4 business feature set or authorize a P4 phase GO.

### 3.4 Fly.io-exclusive compute; Neon-only deployment database

- Fly.io is the exclusive PaaS/compute provider.
- Role 2b and durable workers run on Fly Machines.
- Role 2a, when present in a deployed Miniapp, runs on a dedicated persistent Fly Sprite. This is the product's bounded conversational runtime, **not a coding-agent Builder**. No Role 2a runtime may silently fall back to a Machine or co-locate with durable Core authority in production.
- UI/Edge is deployed on a Fly Machine when separate; demo-only co-location with Role 2b may be permitted as distinct processes/identities and must not be represented as production isolation.
- Optional one-shot isolated Miniapp tasks may use fresh/clean Sprite execution. Persistent Role 2a Sprite and disposable one-shot task Sprite are distinct lifecycle contracts.
- **Neon is the exclusive deployed PostgreSQL provider. Fly Managed Postgres is explicitly prohibited.**
- Local development/database integration uses Docker PostgreSQL 18 and 19 as separate mandatory compatibility lanes.
- No other hosted DB or PaaS providers, no multi-cloud placement layer.

### 3.5 Local Docker PostgreSQL first; Neon for deployment

The required flow is:

**Local development and tests: Docker PG18 + Docker PG19 → deployed Miniapp: Neon PostgreSQL.**

Both local versions run applicable DB-backed suites independently. Both must pass for the framework's local DB compatibility gate. Neon deployment/release acceptance is a separate owner-authorized hosted lane. Local tests never silently connect to Neon; deployed apps never point to developer Docker. Preserve accepted Neon TLS verification (`sslmode=verify-full`), branch provenance, per-application roles/RLS, migrations, pools, credential and recovery contracts.

The supplied downstream `PithomLabs/miniapps` AGENTS reference currently specifies a PG18-only local harness. The Studio v0.2.0 framework matrix is PG18+PG19. Record this current downstream discrepancy; do not claim the downstream repo has PG19 coverage or edit its rules without a separately authorized change.

### 3.6 Dapr-inspired and Twelve-Factor required

Adopt applicable Dapr concepts—typed app-facing building blocks, component contracts, service invocation, pub/sub, state, bindings/connectors, secrets, config, resiliency, identity, health and observability—without Dapr runtime/sidecar/control plane or feature parity.

All Twelve-Factor principles are mandatory framework contracts. Factor III configuration must specify schema, types, naming/mapping, deterministic precedence, defaults, validation, secrets, failure/readiness, reload/restart, rotation and compatibility.

### 3.7 Release objective

All planning is for Miniapp Studio **v0.2.0**. Inspect actual repository version/tags and propose a bounded cut line. Do not claim the release has shipped. Classify work `MUST-v0.2.0`, `SHOULD-v0.2.0`, or `DEFERRED`. Never defer a hard invariant for functionality included in the release; disable/defer unsafe optional features instead.

## 4. Reconcile supplied reviews and references

The supplied `prompt3_review.md` contains both valid lifecycle findings and recommendations written for the older Studio-hosted-agent/Builder model. Classify as follows:

| Finding | v0.2.0 treatment |
|---|---|
| Fly Connectors were not named in the credential mechanism | Retain. Explicitly evaluate as Fly-native credential mediation for supported targets; distinguish from Neon DB auth and app-owned business Connections; verify exact grants/expiry/revocation/egress behavior. |
| “AI agents must run on Sprites, not Machines” | Rewrite precisely. External coding agents are not hosted. The product Role 2a conversational runtime runs on its dedicated Sprite; Role 2b durable authority runs on a Machine. |
| Rolling updates were missing | Retain. Cover Machine/worker drain, in-flight work, persistent Role 2a Sprite restart/replacement, version fencing, schema/workflow compatibility, rollback and grants. |
| Connector inclusion in approved mechanism list | Retain. Include Fly Connectors, app Connectors, framework grants/broker/secrets and Neon credential path, without assuming they are interchangeable. |
| Full lifecycle coverage | Retain: authoring, build, admission, deployment/first boot, runtime, update, scale/suspend, drain/shutdown, teardown/decommission and audit. |
| Builder/Agent Gateway-specific orchestration | Superseded unless a generic reusable primitive is independently required for Miniapp runtime. |
| Residue isolation | Retain, but distinguish a persistent dedicated Role 2a Sprite from a disposable per-task Sprite. Persistent Role 2a must remain per-turn stateless and tenant-safe; one-shot tasks require clean-start/disposal proof. |
| Effect authority, stable identity and `Unknown` reconciliation | Retain. Use the existing Effect/Capability protocol; never introduce a free-standing second effect path or blindly redispatch uncertain work. |
| Go static analysis as “proof of safety” | Reject. Use the honest `typed`, `detected`, `bounded` guarantee classes. |

## 5. Phase 0 — establish repository, downstream and release truth

Inspect before planning. Do not modify the worktree. Record repository root, canonical origin if already configured, branch, HEAD SHA, UTC timestamp and worktree status. Do not reset/stash/clean owner changes.

### 5.1 Studio repository inventory

Inspect and verify:

- version constants, `go.mod`, tags, changelog, release workflow, API/schema/policy versions and v0.2.0 references;
- public/internal package layout, dependencies, package boundaries and generated API/code;
- Effect/Capability protocols, `LogicalKey`, identity/authz, state/lease/fencing, retries/reconciliation and synchronous-vs-durable boundaries;
- River/DBOS imports/adapters and exact ownership of delivery, workflow history, replay, effect identity/outcome and recovery;
- current process supervisor, task holds, environment projection, process groups, signal/drain, child cleanup and orphan reaping—verify which runtime roles actually use each;
- Fly Machine/Sprite adapters and manifests, target identity, startup/readiness, health, scale, pause/wake, networking/egress and cleanup;
- Neon DSN/pool/migration/TLS/branch/role/provenance contracts, including `verify-full`;
- Docker PG18 and PG19 Taskfile/test lanes, image digests, lifecycle labels, sweeper, proof outputs, skip/count pins and lane coverage;
- Fly Connectors, app Connectors, grants/broker/secrets, identity and credential lifecycle for Role 2a and Role 2b;
- Twelve-Factor implementation, config schema/loader/validation, `.env` handling, config precedence and reload behavior;
- policy registry, Skills, analyzers, admission, artifact provenance, conformance tests, release assets and examples;
- legacy Builder, Agent Gateway, hosted control-plane, tenant/project service, remote Sprite workspace and agent session code/docs/resources;
- `.miniapps-pin`, `task dev:miniapps:sync`, `MINIAPPS_DIR`, cross-repo tests and cache behavior: identify whether each is still useful for conformance testing or exists only for old control-plane behavior.

### 5.2 Downstream Miniapps/Distance reference inventory

If `PithomLabs/miniapps` is already available locally or explicitly configured, inspect its current root `AGENTS.md`, role-boundary guidance, Taskfiles, test harness, package layout and current SHA. Otherwise rely only on supplied attachments and label all repo-specific facts as reference-provided/not independently verified.

Preserve the attachments' valid rules: `distance/` is the canonical Distance implementation root; Role 2a lives under `distance/agent/`; Role 2b under `distance/core/` and `distance/db/`; `distance/core/runtime/v1/` is the authority-free shared contract; `distance/ui/` is presentation/ingress only; fakes are test/local-only; code placement follows responsibility, not directory labels; no private Studio imports; no copying private authority code; tests/evidence follow the invariant; production file changes are classified by responsibility. P4 (Core durability/effects) is a downstream Role 2b workstream with its own phase GO and cards. Studio v0.2.0 may provide public primitives consumed by P4 but must not implement downstream P4 business code or infer P4 authorization. The downstream repo's PG18-only Docker harness remains its current policy unless its owner separately authorizes PG19 alignment; Studio's v0.2.0 dual local compatibility requirement does not automatically amend downstream rules. Preserve its own cards and derived `plans/tracker.md` workflow rather than imposing Studio's `todo.md` tracker.

Find and list every legacy statement that treats Studio as a hosted control plane or uses a third Studio role. Propose exact future edits to remove that concept while retaining the two app roles. Do not edit the downstream repository during this planning task.

### 5.3 Evidence labels

For each substantive claim use one of:

- `code-verified`;
- `unit-tested`;
- `integration-tested`;
- `provider-doc-verified`;
- `live-tested` (do not perform live tests during this planning task);
- `reference-provided` (stated in supplied downstream AGENTS but not independently checked);
- `inferred`;
- `not-verified`.

A package path, test name, comment, fake, API option or docs statement is not proof of runtime enforcement. Include exact paths, symbols, tests and evidence references. Never claim a check passed without actual output and a reproducible artifact.

### 5.4 Official provider documentation

Use current official documentation for Fly Machines, Sprites, Connectors, networking/egress, secrets/identity, and Neon. Record lookup date, exact product/API surface, version/release status and limitations. Do not call live APIs or mutate resources. Verify:

- Role 2a Sprite creation, persistence, restart/warm/cold wake, filesystem behavior and destruction;
- Machine deploy, process groups, signal/kill windows, rollout, health and scale/autostop;
- Connector support for Role 2a Sprite and Role 2b Machine, grant/path allow/deny, identity, refresh, expiry, revocation, audit and in-flight semantics;
- actual network egress enforcement and bypass resistance, including DNS/IPv4/IPv6;
- Fly API token scope and how trusted deployment tooling controls resources without broad Fly credentials in Miniapp business code;
- Neon auth, branch/role/provenance, TLS, pooling, migrations and recovery.

Do not assume Connectors are supported on both target classes or that they protect Neon connections. If a provider guarantee is unavailable/undocumented, mark a blocker and defer/disable the feature rather than inventing API behavior or broadening credentials.

## 6. Phase 1 — legacy disposition and v0.2.0 framework architecture

### 6.1 Legacy disposition

Inventory old Studio product surface, including Agent Gateway, Builder, agent sessions, prompt/webhook/callback workflows, remote Sprite workspace provisioning, hosted tenant/project control-plane services/UI/API/MCP, associated DB tables/migrations, Fly apps/secrets/network rules, scripts/Taskfiles/CI/Skills/docs.

For each item assign `REMOVE`, `REPLACE`, `RETAIN`, or `OWNER-DECISION`; record exact path/symbol/caller, why it exists, dependency impact, data/resource/credential impact, tests, sequencing, rollback and residual risk. Do not mutate live resources or delete data/credentials in this plan.

Preserve only reusable framework primitives that have a demonstrated use for Role 2a, Role 2b, or local build/admission/conformance tooling. Only Role 2a and Role 2b are numbered application roles. The framework has no runtime authority or numbered role and must not become a hosted governance/control-plane service.

### 6.2 Package and dependency boundaries

Propose the smallest package layout, based on actual paths, for:

1. public Go framework APIs and authority-free contracts;
2. Role 2a runtime APIs/adapters (where reusable, not Distance business logic);
3. Role 2b durable Core APIs, Effect/Capability and persistence abstractions;
4. PostgreSQL/pgx adapter and Neon deployment config;
5. Fly Machine runtime/deployment adapter;
6. Fly Sprite Role 2a runtime and optional isolated-task adapter;
7. Connector/grants/broker/secret-reference contracts;
8. typed config schema/loader/validation;
9. static analysis/admission/policy/conformance tooling;
10. health, resiliency, observability and lifecycle support;
11. Skills, documentation, examples, scaffolds, Taskfiles and release assets.

Do not invent exact paths before inspection. Keep business-domain logic in downstream Miniapps. Define dependency direction and forbidden imports. Avoid a generic PaaS contract; Fly is the only supported infrastructure provider.

### 6.3 Framework enforcement without a third role

Map every former governance concern into the correct framework enforcement point:

- authoring guidance → versioned Skills/docs/scaffolds consumed externally;
- architectural boundaries → typed public APIs, package rules and static checks;
- policy conformance → local/CI admission and negative conformance tests;
- artifact identity/provenance → reproducible build and immutable artifact metadata;
- Fly target mapping → manifest/profile validation and Fly deployment adapter;
- Connector/credential use → narrow adapter contracts and runtime boundary checks;
- approval → owner-controlled Git/CI/release/Fly/Neon authorization, not a Studio approval service;
- evidence → repository logs, CI artifacts, immutable plan/card evidence, not a hosted Studio evidence database;
- app business authority → Role 2b, never framework code.

For each rule state who runs/enforces it, whether it is local/build/CI/runtime/infra, how an external coding agent sees the result, and the negative test that proves the failure is rejected.

Produce a complete **governance-obligation translation matrix** for every responsibility found in the supplied downstream governance documents that formerly depended on a hosted Studio service. At minimum cover specifications/manifests, human approval, admission, registration/identity, Connector grant and revocation governance, deployment, runtime configuration, artifact provenance, evidence, release, and decommission. For each item choose one of: (a) framework public primitive/contract, (b) static/admission/conformance enforcement, (c) Role 2b application-owned authority, (d) local/operator Taskfile/CLI tooling, or (e) human-owned Git/CI/Fly/Neon action. Name the exact enforcement point and negative test. Do not leave a responsibility in an undefined “Studio” service. Do not move human approval into code or turn the framework into a hosted authority.

**No hosted credential or governance database:** the framework must not create a Studio-owned database, hosted grant service, credential service, approval queue, or central application registry. Where runtime grant/lease metadata must persist, the default design to verify is Miniapp-owned storage in that application's Neon database, administered by Role 2b. The framework may provide typed record schemas and store logic over an injected application-owned `pgx` pool; raw secret values are not stored in those metadata tables. Deployment and Fly resource operations run from trusted operator/deployer tooling in the operator environment under owner-held credentials, not from business Miniapp code. Human approval remains external and explicit.


## 7. Phase 2 — Dapr-inspired primitives and component model

Create an applicability matrix from current stable Dapr concepts: service invocation, pub/sub, workflow/durable execution, state, bindings/connectors, secrets, configuration, resiliency, health/readiness, observability, security/identity, jobs/scheduling, locks, actors, sidecars and other relevant building blocks.

For each mark `ADOPT`, `ADAPT`, `DEFER`, or `REJECT`, with rationale and mapping to existing code or the smallest proposed Go API. Do not add Dapr itself, a sidecar, generic service mesh, second queue/workflow engine, arbitrary plugin server, marketplace, or scheduler by analogy.

For each adopted component contract specify type/version, typed metadata schema, role/application scope, required capabilities, secret references, lifecycle, health, timeout/retry rules, observability, failure semantics and conformance tests. Distinguish component configuration from process configuration under Factor III.

## 8. Phase 3 — Twelve-Factor App and configuration design closure

Map all twelve factors to public API/guidance, scaffold behavior, static/admission rules, runtime behavior and executable tests. State guarantee class (`typed`, `detected`, `bounded`) and justify any non-applicability.

Factor III must resolve:

1. canonical typed configuration schema/version and package owner;
2. one environment-variable naming convention and nested-value mapping;
3. exact deterministic precedence; no hidden file discovery, aliases, remote fallback or ambiguous merge;
4. safe non-secret defaults and explicit required values;
5. local `.env` read by Taskfile/dev tooling only; never loaded by production application binaries;
6. validation of types, URLs, ports, enums, durations, bounds, unknown keys and cross-field invariants;
7. fail-closed startup before readiness/work intake on missing or invalid config;
8. ordinary config versus opaque secret references and raw credential values;
9. schema/profile/environment/source provenance and non-secret digest;
10. immutable-by-default process configuration; explicit reload allowlist only if needed;
11. rotation/revocation, pool refresh, active connection, in-flight effect and fencing semantics;
12. same schema across local PG18, local PG19, Role 2a Sprite and Role 2b Machine + Neon;
13. config-schema compatibility, rollout, downgrade and rollback;
14. negative tests for missing, malformed, out-of-range, unknown, conflicting, stale, secret-bearing and target-incompatible values.

Recommend the same application artifact across local and deployed environments. Only environment config and opaque credential references vary.

## 9. Phase 4 — Fly workload and Neon database contracts

### 9.1 Role-to-target binding

Define role/profile target declarations, manifest schema, admission checks, actual provider API binding, resource identity, first-boot verification and fail-closed mismatch behavior.

Required topology:

- Role 2a → dedicated persistent Fly Sprite when included in the deployed Miniapp;
- Role 2b → Fly Machine;
- UI/Edge → Machine when deployed separately; demo co-location with Core only as an explicit non-production concession;
- optional one-shot isolated task → fresh/clean Sprite.

There is no coding-agent workload class. A coding agent remains external. A Role 2a deployment cannot silently fall back to Machine or share durable authority with Role 2b. Role 2b cannot run on a Sprite. Unknown or conflicting target/profile fails closed.

Negative tests must reject every wrong mapping, target mutation after admission, unknown target, forged resource identity and first-boot mismatch.

### 9.2 Role 2a persistent Sprite contract

Define one dedicated persistent Sprite per application/trust boundary as the default product pattern, consistent with the supplied downstream role guide. It is not a development workspace or arbitrary code-execution environment.

Specify startup/restart, warm/cold wake, per-turn state, allowed cache/temp data, data/tenant isolation, filesystem permissions, model Connector access, declared tools, callback authentication, deadlines/budgets, no DB connection, no business provider credentials, no shell/arbitrary HTTP/MCP escape, resource limits and controlled replacement during upgrades. A shared Sprite across tenants is allowed only if a concrete data-isolation model and adversarial tests prove no cross-tenant leakage; otherwise partition or disable shared use.

### 9.3 Role 2b Machine contract

Resolve exact authority ownership among app runtime, Effect, River, DBOS, Neon/PostgreSQL and Fly Machines for job delivery, workflow state, Effect identity/outcome, authz, fencing, cancellation, business state and final result. Define process groups, web/worker separation, health, readiness, graceful drain, scaling, autostop, startup ordering and Neon pool ownership.

Workers stop claiming jobs before draining; the DB pool closes only after active work completes or is fenced/reconciled. New instances self-verify their role/profile/config/policy/grants before readiness.

### 9.4 Optional one-shot Sprite task adapter

This is separate from the persistent Role 2a Sprite. Define the API through the approved Effect/Capability authority where external outcomes are involved. Role 2b owns stable identity, dispatch certainty, leases/fencing, cancellation, reconciliation and accepted results. Default to fresh per-task isolation; cold wake is not clean reset; cross-tenant/cross-app reuse is prohibited absent proof. Cleanup failure or unknown cleanup makes the environment tainted and unreusable.

If Fly cannot provide least-privilege management, real egress enforcement, verified cleanup and reliable identity without broad Fly organization credentials in business Miniapp code, defer/disable this optional task feature.

### 9.5 Neon deployment database

Neon is the only deployed PostgreSQL provider. Specify project/branch/resource identity and ancestry provenance, per-app least-privilege Role 2b roles, RLS/tenant boundaries, accepted `sslmode=verify-full`, pgx pool/limits/timeouts, migration locks/order, schema compatibility and rollback limitations, credential source/rotation, backup/restore and recovery. No Fly Managed Postgres, no alternate hosted DB, no local Docker in deployment. Do not run hosted operations during planning.

## 10. Phase 5 — credential, Fly Connector and trust architecture

Build a principal × credential × target matrix for:

- local PG18/PG19 test roles;
- deployed Neon Role 2b DB role;
- Role 2a model provider access;
- Role 2b business-provider Connections/effects;
- Fly Connector credentials/grants;
- Fly infrastructure API credentials for trusted deployment tooling;
- Role 2a callback/protocol capabilities.

For every credential define issuer, owner, principal, audience, scope, target, lifetime, storage, delivery, refresh, rotation, emergency revocation, audit, leak response, restart/retry behavior and in-flight behavior.

**Fly Connectors are explicitly in scope as the preferred Fly-native credential mediation pattern where supported.** Verify current official API docs and exact Machine/Sprite compatibility; grants/path allow/block model; connector identity; endpoint restrictions; expiry/refresh/revocation; in-flight request semantics; auditing; direct egress bypass; and DNS/IPv4/IPv6 behavior. Do not assume a Sprite-supported Connector is usable by a Machine or vice versa.

Role 2a may access its model only through a narrow approved Fly Connector when the exact Sprite surface is verified; it receives no Neon credential and no raw CRM/calendar/payment/payroll/messaging credentials. The current provider-evidence baseline is Sprite Connector support with Machine support treated as negative/unavailable by default until authoritative documentation and tests prove otherwise. Role 2b owns consequential business-effect authorization and uses the approved application-owned grants/broker/secrets mechanism at the Effect boundary unless a Machine Connector capability is explicitly proven. Neon authentication is a distinct DB path and must not be described as a Fly Connector unless current provider docs and tests prove that exact capability.

Fly infrastructure tokens stay only in trusted deploy/operator tooling in the operator environment and never in Miniapp business code or a hosted Studio service. Do not create a Studio credential database/service. Runtime grant/lease metadata, where required, is stored in the Miniapp's own Neon database under Role 2b ownership; framework store logic uses an injected application-owned `pgx` pool, while raw secret values remain with the approved provider/Connector/secret boundary. No raw long-lived secrets in source, build args, image, ordinary config, task payload or logs. If a provider primitive lacks expiry/revocation, the framework must record the gap and disable or broker the unsafe path; do not invent guarantees.

Negative tests: embedded secret rejected from source/build/artifact/deploy config; Role 2a with DB credential rejected; revoked/expired grant fails closed; forbidden Connector path denied; direct egress bypass denied; cross-tenant Connector scope denied; Role 2b can perform only currently authorized effect.

## 11. Phase 6 — durability, effects, resiliency and observability

Resolve stable logical run/effect identity and call-site semantics across retries, loops/fan-out, refactor, version changes and intentional re-execution. Define state machines for dispatch certainty (`NotDispatched`, `Dispatched`, `Unknown`) separately from execution outcomes (`Completed`, `Failed`, `TimedOut`, `Cancelled`, `Fenced`). Name the sole authority for each transition and the durable evidence required.

No blind retry after `Unknown`. Fencing must cover lease expiry/renewal, Sprite pause/wake, cancellation during dispatch, duplicate/delayed callback, human takeover/hand-back generation changes and result-after-cancel. Role 2b, not Role 2a or Sprite-local clock, decides whether a callback/result is authoritative. Hard budgets must prevent new cost-bearing work at the approved cap.

Use bounded retry budgets/backoff/timeouts/circuit breakers only where idempotency and reconciliation make them safe. Do not create a second queue/workflow/effect authority. Observability is diagnostic, not a second ledger; define correlation, retention, redaction and cardinality.

## 12. Phase 7 — complete lifecycle, rolling updates and decommission

Use ten lifecycle stages. Every stage maps to an authoritative enforcement point and an executable negative test:

| Stage | Required plan coverage |
|---|---|
| LC-1 Authoring/codegen | External coding agent uses versioned Skills/contracts/scaffolds; independent check validates output; no hosted agent lifecycle |
| LC-2 Build/supply chain | Toolchain/dependency pins, provenance, secret scan, reproducibility and artifact digest |
| LC-3 Admission | Static/artifact check, policy digest, config/component/role/target validation |
| LC-4 Deploy/first boot | Fly target/resource identity, Neon config/credential, self-verification before readiness |
| LC-5 Runtime | Role boundary, authz, Effects, DB/RLS, Connectors/grants, egress, budgets, health and recovery |
| LC-6 Update/upgrade/rollback | In-flight work, schema/workflow/config/policy/Connector compatibility and rollback |
| LC-7 Scale/suspend/resume | Machine replicas/autostop; persistent Role 2a Sprite warm/cold lifecycle; isolated-task lifecycle and fencing |
| LC-8 Drain/shutdown | Stop intake, graceful drain, cancellation, process-tree termination, DB pool close ordering |
| LC-9 Teardown/decommission | Revoke grants, dispose isolated tasks, destroy Fly resources, retire Neon roles/branches when authorized, detect orphans |
| LC-10 Audit/provenance | Actor/principal attribution for build, admission, deploy, config/grant/policy change, effects, update, rollback and teardown |

Explicitly design rolling updates: new version readiness before work/traffic, old worker stop-intake, in-flight work completion or fenced recovery, DB pool close after drain, old/new compatibility window, expand/contract migrations, Role 2a Sprite process replacement, old callback fencing, optional task cleanup, grant rotation and rollback. A rollback does not automatically compensate business effects.

Decommission must revoke/expire grants, dispose task Sprites, stop Role 2a/Role 2b processes, destroy Fly resources, retire Neon roles/branches where authorized, prove cleanup, reconcile partial failures/zombies and retain appropriate audit records.

## 13. Phase 8 — policy registry and Rust-like enforcement

Define one small versioned policy registry consumed by existing analyzers/admission/Skill generation. No policy engine/service. Each entry must include ID/version, invariant, lifecycle stages LC-1..LC-10, roles/targets, severity, guarantee class (`typed`/`detected`/`bounded`), authoritative enforcement binding, executable negative test, Skill/docs reference, remediation, exception owner and rollout/compatibility metadata.

Retain EX-01 through EX-12 from the existing roadmap and add EX-13:

- `EX-01` no ambient credential inheritance;
- `EX-02` explicit workload identity and scope;
- `EX-03` resource and execution-profile compatibility;
- `EX-04` bounded task/process lifetime and supervision;
- `EX-05` controlled target-specific egress;
- `EX-06` approved durable delivery/effect authority only;
- `EX-07` correlated, reconcilable outcomes;
- `EX-08` Role/workload to Fly target binding: Role 2a Sprite; Role 2b Machine; UI/Edge Machine without business authority; isolated task Sprite;
- `EX-09` credential lifecycle and Connector/broker/secret mediation;
- `EX-10` verifiable cleanup, residue isolation and decommission;
- `EX-11` rolling-upgrade and durable-state compatibility;
- `EX-12` end-to-end lifecycle provenance/audit;
- `EX-13` strict two-role boundary: Role 2a proposes and has no DB/business-effect authority; Role 2b owns durable truth and effect authorization; the framework has no numbered role or runtime authority; UI/Edge is non-authoritative.

CI meta-tests fail if a policy lacks a real enforcement binding or executable rejection test, references removed paths/tests, has a Skill reference to an unknown policy, or generated policy/docs drift. Deliberate divergence fixtures prove the guard. Agent self-attestation is never compliance proof. Map all twelve factors and lifecycle stages to the policies.

## 14. Phase 9 — local Docker PG18/PG19, Taskfile-first and zero-CLI

For Studio v0.2.0 both PostgreSQL majors are mandatory local DB lanes. Verify current minor versions and canonical image digests during planning; do not invent/publish a mutable tag as proof. Both lanes independently execute their assigned DB-backed suites; aggregate green requires both.

The Studio target repository's `AGENTS_CONTAINER.md` is normative. Extend one common lifecycle mechanism across PG18 and PG19:

- unique per-run container names;
- digest-pinned, consistently sourced images;
- exact managed, creator PID, process start-time, boot-ID and lane labels;
- no blind pre-remove and no fixed shared names;
- safe mode reaps only positively verified dead owners;
- live, foreign or unverifiable owners are preserved;
- bounded cleanup on normal/red exit using a context independent of the cancelled test context;
- cleanup accounts for every candidate as removed/kept/failed;
- abrupt SIGKILL is reconciled on the next preflight/manual safe sweep, not falsely claimed as immediate cleanup;
- do not use `os.Exit` before deferred cleanup;
- `--rm` is necessary but insufficient;
- no unmanaged container lane, extra probe major or cross-PID-namespace unsafe sweep;
- fail loudly/skip accurately when Docker is unavailable; hermetic gates must not silently count DB tests as passed.

Use Taskfile-first. Read `task --list` before recommending commands. The owner does not run routine CLI or paste logs. Agents perform investigation/build/test/evidence autonomously. When genuinely owner-held credentials, approvals or live Fly/Neon operations are missing, complete all unblocked work first and present exactly one consolidated owner action: preferably one self-capturing Taskfile target, otherwise one no-CLI approval/dashboard action. Never ask for pasted DSNs/tokens/passwords or sequences of manual shell commands.

### 14.1 Evidence and tracker scope

Follow the target repository's own tracker authority; do not blend the Studio and downstream Miniapps conventions:

- For Miniapp Studio, if its `AGENTS_TODO.md` governs, create one live `plans/<track>/todo.md`, a frozen/versioned plan, stable `todo_plan.md`, and append-only versioned evidence. No duplicate trackers; checkboxes require on-disk evidence; statuses remain honest.
- For `PithomLabs/miniapps`, the supplied AGENTS define one card per work unit under `plans/cards/` and `plans/tracker.md` as a derived rollup, not a separately maintained `todo.md`. Preserve that model if downstream tasks are later authorized.

DB-suite green claims need transcript/proof with target SHA, endpoint kind (Docker PG18 or PG19 / Neon), exit code and pass/fail/skip counts. Bare `go test ./...` is hermetic-only and cannot prove DB-backed suite green. Local Docker evidence is distinct from hosted Neon/Fly evidence.

## 15. Phase 10 — produce the v0.2.0 implementation plan

Create one canonical plan at `plans/miniapp-studio-v0.2.0/implementation-plan-v1.md`, unless actual repository conventions require a different single canonical path. Create the tracker files required by §14.1 and the target repository's governing instructions. Do not create duplicate plans or trackers.

The plan must include:

1. executive objective, v0.2.0 scope, non-goals and release boundary;
2. exact repository/version/release baseline and evidence labels;
3. current package/component inventory and legacy disposition (`REMOVE`/`REPLACE`/`RETAIN`/`OWNER-DECISION`);
4. Studio-versus-Miniapps repository boundary and any cross-repo docs/API alignment tasks;
5. the two-role architecture, responsibility/permission matrix, target mapping and public contracts;
6. target package/dependency map and forbidden imports;
7. Dapr applicability matrix;
8. all-twelve-factor matrix;
9. Factor III schema/loader/precedence/validation/secret/reload contract;
10. Fly Machine/Role 2b, persistent Sprite/Role 2a and one-shot Sprite contracts;
11. Neon deployment, role/TLS/migration/branch/pool/credential contract and explicit Fly Managed Postgres exclusion;
12. Fly Connectors, application Connections, grants/broker/secrets and principal × credential × target matrix;
13. Effect/Capability, River/DBOS, identity, dispatch, reconciliation, fencing and outcome contracts;
14. LC-1..LC-10 lifecycle coverage matrix;
15. EX-01..EX-13 enforcement/negative-test matrix;
16. rollouts, scale/suspend, drain/shutdown, rollback, teardown and decommission procedures;
17. local Docker PG18/PG19 test matrix and container lifecycle contract;
18. CI/static/admission/conformance/build provenance strategy;
19. ordered implementation gates, work-unit cards and dependency graph;
20. test/evidence matrix with what each test proves and does not prove;
21. legacy code/docs migration, including removal of obsolete hosted-governance/control-plane assumptions and mapping each retained obligation to framework enforcement or human-owned action;
22. v0.2.0 release checklist, RC/go-no-go, compatibility and rollback;
23. risks and only genuine owner decisions;
24. final adversarial review.

### 15.1 Release scope and implementation gates

Classify work:

- `MUST-v0.2.0` — required for a coherent, secure and durable release;
- `SHOULD-v0.2.0` — valuable but safely deferrable;
- `DEFERRED` — post-release with rationale/dependency.

Use sequential gates:

- **G0 — baseline, current scope and legacy disposition:** repository truth, v0.2.0 release state, two-role boundary, outdated Studio governance/control-plane docs, and current provider/DB contracts.
- **G1 — core public framework contracts:** two-role APIs, package/dependency boundaries, Capability/Effect/durability authority, identity and component model.
- **G2 — configuration, Twelve-Factor and credential model:** typed config, Neon local/deploy split, Fly Connector verification, Role 2a/Role 2b secret boundaries.
- **G3 — enforcement and conformance:** policy registry, EX-01..EX-13, static/admission checks, 12-factor proofs, artifact provenance.
- **G4 — Fly runtime adapters and full lifecycle:** Role 2b Machine, persistent Role 2a Sprite where safe, target binding, first boot, health, rollouts, drain, teardown and decommission.
- **G5 — local DB/test/CI and documentation alignment:** independent Docker PG18/PG19, common lifecycle manager, evidence, release docs and approved downstream AGENTS alignment plan.
- **G6 — v0.2.0 release acceptance:** release candidate, both local DB lanes, Neon deployment acceptance, Fly deployment acceptance for included workload types, release notes and owner go/no-go.

Within a gate, parallelize only work units with independent contracts. Do not start a later gate that depends on a contract not yet frozen. Do not let implementation cards redesign architecture.

## 16. Required test and evidence matrix

Plan positive and negative tests for at least:

- wrong Role 2a/Role 2b/one-shot/UI target, target mutation after admission, unknown target and first-boot mismatch;
- external coding agent is not treated as application Role 2a and no hosted agent route exists;
- Role 2a DB credential, raw business-provider credential or prohibited shell/HTTP/SQL/MCP access is rejected;
- Role 2b unauthorized/cross-tenant/stale-generation/over-budget effect is refused; human takeover/hand-back atomically fences older Role 2a turns; hard-budget pause prevents additional cost-bearing work;
- UI/Edge direct DB or business-effect bypass is rejected; the model/runtime cannot modify tenant policy, consent, permissions, budgets or Connector grants through untrusted content;
- source/build/image/config secret detection, Connector scope, expiry/revocation and direct egress/DNS/IPv4/IPv6 bypass;
- missing/invalid/unknown/conflicting config, precedence collision, unsafe default, schema mismatch, invalid reload and secret rotation race;
- Effect identity collision, loop/fan-out identity, duplicate dispatch, `Unknown` result, lease collision, stale fence, cancellation during wake and late callback;
- persistent Role 2a Sprite tenant/cache/temp isolation, warm/cold wake, restart, duplicate turn and stale process fencing;
- one-shot Sprite residue, clean start, failed cleanup, tainted reuse rejection and orphan reconciliation;
- Machine process-tree kill, graceful drain, worker stop-intake, DB pool close order, crash/restart and orphan process/resource handling;
- rolling update with in-flight work, schema/workflow compatibility, version skew, migration failure, rollback, stale old-version callback and grant rotation/revocation mid-flight;
- Fly resource destruction failure, Neon role/branch retirement and zombie detection;
- all twelve-factor violations and policy/Skill/generated-doc drift;
- Docker PG18 and PG19 independently, plus aggregate local gate requiring both;
- downstream role-boundary and public-contract compatibility tests where downstream checkout is available.

For every test state layer (`unit`, `static`, `admission`, `integration`, `race/concurrency`, `local Docker PG18`, `local Docker PG19`, `provider-doc`, `live hosted`), exact task/fixture, expected result, evidence path and what it cannot prove. No local or fake test proves live Fly/Neon behavior.

## 17. Design ambiguity closure and quality bar

Resolve before implementation cards are authorized:

- exact responsibility of framework public API, Role 2a, Role 2b, UI/Edge and Fly provider adapters;
- how the framework enforces all former hosted-governance obligations through contracts, admission, runtime libraries, operator tooling and human approvals without becoming a hosted service or a third role;
- whether `.miniapps-pin`/cross-repo sync remains only a conformance fixture or is legacy control-plane coupling;
- exact Role 2a Sprite tenancy/cache/process model and Role 2b Machine deployment unit;
- which Fly Connector capabilities apply to each target and credential class;
- Neon credentials, `verify-full`, branch/role/RLS and migration provenance;
- stable Effect identity and upgrade compatibility;
- River/DBOS/durable authority ownership;
- Sprite clean start/cleanup for one-shot tasks and persistent Role 2a state bounds;
- configuration source/precedence/reload/restart/rotation semantics;
- policy registry, artifact provenance, version tightening and deployed compatibility;
- local PG18/PG19 proof, downstream PG18-only discrepancy, container owner/reaping contract;
- full startup/update/scale/suspend/drain/shutdown/decommission/rollback semantics;
- exact obsolete Studio-as-hosted-governance/control-plane statements and successor wording in downstream docs;
- which capabilities are `MUST-v0.2.0` and which may safely be deferred.

For each decision state chosen design, alternatives rejected, rationale, protected invariant, evidence, impacted packages/interfaces, negative test, rollout/rollback and approval status. No bare `TBD`; any blocker must name the exact missing evidence or owner decision.

The final adversarial review must specifically test:

1. framework remains framework-only, with no hosted control plane, runtime authority, or numbered framework role;
2. only Role 2a and Role 2b are numbered Miniapp application roles;
3. Role 2a and Role 2b cannot acquire each other's authority;
4. UI/Edge cannot become a third business authority;
5. Role 2a is the product agent, not the external coding agent;
6. Role 2a Sprite and Role 2b Machine placement is enforced, not convention;
7. Role 2a cannot access Neon or raw business-provider credentials;
8. Neon is the only deployed PostgreSQL; Fly Managed Postgres is absent;
9. both local PG18 and PG19 lanes are required and independently proven;
10. all 12 factors and LC stages have enforcement/test coverage;
11. Connector support is verified, not assumed;
12. no unknown dispatch is blindly retried; rolling updates and decommission are recoverable.

## 18. Agent working rules and prohibited actions

- Planning only; no implementation or runtime behavior changes.
- Do not change source code, tests, migrations, dependencies, Taskfiles, CI, deployment config, global agent instructions, Skills, or downstream repositories.
- Do not create/stop/mutate Docker containers; do not provision or mutate Fly/Neon resources.
- Do not issue/rotate/revoke credentials or expose secrets.
- Do not commit, push, merge, tag or release.
- Do not create a third app role or framework role.
- Do not preserve the legacy Studio control-plane/Builder/Agent Gateway product model.
- Do not treat external coding agents as Role 2a.
- Do not introduce Fly Managed Postgres, other PaaS/DBaaS, Dapr runtime/sidecar, new queue/workflow/scheduler/policy engine, or generic process orchestrator.
- Do not invent package paths, methods, provider guarantees, tests, owners, estimates or live evidence.
- Preserve dirty owner work; no reset/stash/clean/rebase/overwriting.
- Use Taskfile-first and zero-CLI rules. The owner is not the routine command runner or evidence assembler.
- If the Studio repo and downstream Miniapps docs disagree, record exact scope and propose the minimum migration; do not modify the downstream repo.
- Preserve the downstream P4 role-boundary rule: no Role 2a production files in a P4 Core-durability workstream; keep P4 authorization independent from the Studio v0.2.0 plan.

## 19. Completion report

Report:

1. exact path of the canonical v0.2.0 implementation plan;
2. exact tracker, plan version, evidence and adversarial-review paths;
3. repository root, branch, HEAD, version/tag state and worktree status;
4. evidence status for every major architecture claim;
5. legacy disposition counts (`REMOVE`/`REPLACE`/`RETAIN`/`OWNER-DECISION`);
6. final two-role model, public contracts, package boundaries and UI/Edge limitation;
7. Fly Role 2a Sprite / Role 2b Machine mapping and official provider evidence;
8. Neon deployment design and explicit exclusion of Fly Managed Postgres;
9. local Docker PG18 and PG19 lane design, container lifecycle findings and downstream PG18-only discrepancy;
10. Dapr applicability and Twelve-Factor/Factor III coverage;
11. Fly Connector scope, credential matrix and provider gaps;
12. EX-01..EX-13 and LC-1..LC-10 completeness counts;
13. rolling-update, shutdown, rollback, teardown and decommission design status;
14. obsolete Studio-governance/control-plane documentation migration proposal;
15. remaining owner decisions/blockers with recommended defaults;
16. confirmation that no source, tests, migrations, dependencies, Taskfiles, CI, Skills, runtime, downstream repository, credentials, containers or live Fly/Neon resources were changed/mutated;
17. verdict: `ready for implementation cards`, `ready subject to named owner decisions`, or `blocked pending named evidence/design closure`.
