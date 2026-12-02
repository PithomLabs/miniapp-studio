# Miniapp Studio: Box-Driven Agent Orchestration and Sprite Delivery Roadmap v8.3

**Status:** FINAL ROADMAP FREEZE. The product boundary, three-plane/two-loop architecture, authority model, Kernel v0 primitive set, security invariants, and Phase 0–6 sequence are frozen by this revision. This freezes the roadmap, not implementation approval or authorization for live operations; those remain governed by the phase gates and separate explicit Owner authorization. A change to a frozen product/authority boundary requires a formal Owner-ratified roadmap amendment. Any Kernel primitive or material Kernel contract change also requires §3.7.6.
**Scope:** Human instructions in Box/Slack → agent investigation and plan → explicit approval → code generation/modification → GitHub PR → human merge → Studio deployment to Fly Machines → human handoff.  
**Product boundary:** Miniapp Studio automates software development and DevOps for domain-specific Miniapps. It does not operate customers' business processes after deployment.  
**v8.2 source baseline:** `roadmap8.2.md` (SHA-256 `f3694ff10f7c9fccbe1ae3e8e6fd8ed5777bcc999681703f6036909016f9ad27`).  
**Review basis:** `roadmap8.2_review.md` (SHA-256 `b6d4e2ddfbb0245bd9a96feb570ec8dab843ff70dbea23363e120051a4efb5a4`), containing Z's structural review and DeepSeek's Kernel-freeze review dated 2026-12-02. DeepSeek approved the eight-primitive Kernel freeze; Z approved the architecture subject to K7–K9. This is an architectural roadmap review and does not represent a code-review verdict for any particular K2 implementation. The companion `plans/roadmap8_plan.md` is not modified by this revision.  
**v8.3 change:** Finalizes the K7–K9 amendments and the valid non-blocking clarifications: a separate least-privilege Box Publisher, Postgres-only v0 persistence for K5/K6/K8, authority-local receipt semantics, Miniapp extension by composition, Kernel Owner succession, synchronized pre-action approval rechecks, and a minimal runtime-contract/operator default. It preserves the eight-primitive closed Kernel, the approved architecture, and Phase 0–6 sequence. Companion-plan conditions A1–A8 remain visible; A1's architecture is resolved, while its implementation/live proof remains a gate.

---

## 1. Executive summary

Miniapp Studio is an always-on, domain-agnostic software-development orchestrator. A human communicates intent primarily by creating and organizing files in a configured Box workspace. Slack provides two-way communication for notifications, clarifications, replies, and explicit decisions. The human should not need a terminal or a Studio UI to manage the workflow.

The architecture has **three distinct planes and two orchestration loops**:

- **Control plane — Studio Orchestrator:** the durable, deterministic outer loop. It owns intake, frozen task state, tenant identity, authorization, budgets, approvals, lifecycle transitions, leases/fencing, effect records, reconciliation, GitHub integration, deployment gates, audit, and handoff. It remains correct across harness exits, Sprite sleep, process crashes, Studio restarts, and human waits lasting days.
- **Generation plane — coding-agent harness:** the phase-local reasoning loop. It investigates, discovers and uses skills, plans, asks questions, implements, tests, corrects, and prepares artifacts/PRs within a Studio-authorized envelope. Its process/session is replaceable and may end at any time; it does not own Studio's durable workflow state or authority.
- **Data plane — delivered Miniapps:** deterministic Go programs that execute well-defined tasks for their human owners. They are ordinary versioned software, not coding-agent sessions, and do not run an autonomous reasoning loop by default.

There are **two orchestration loops**: the harness's inner reasoning loop and Studio's outer durable lifecycle loop. The Miniapp data plane is an execution environment, not a third agentic orchestrator.

Studio dispatches a coding-agent harness running in a Fly.io Sprite with a frozen prompt package and bounded authority. The harness returns plan, question, implementation, test, and PR artifacts. Studio validates phase-specific evidence and advances durable state only when deterministic gates and required human decisions are satisfied. The human cannot be replaced by a model's claim that work is complete: plan approval remains explicit, and a qualifying human GitHub merge remains the release authorization.

Box ingress and publication are distinct authority paths. The Box watcher/bridge is read-only. Studio-originated plans, results, and handoff artifacts are published through a separate Box Publisher with its own least-privilege credential and explicit operation allowlist. The Publisher is not the coding-agent harness and does not expose its credential to the harness.

GitHub remains the human-owned source of truth for code. Studio deploys only the exact eligible human-merged revision to Fly Machines. After required deployment verification and handoff, humans take over operation of the deployed Miniapp. Studio is not a business-process runtime and does not perform ongoing customer transactions or business operations.

The Kernel is deliberately bounded: a closed Miniapp-facing Go library surface for identity, tenancy, local authorization contracts, audit/evidence, and reusable standalone effect-safety primitives. It has no live Studio dependency after handoff. Studio retains its own authoritative control-plane journal and receipts; a Miniapp uses its own persistence for runtime effects. The persistent K5/K6/K8 primitives use exactly one supported v0 persistence adapter: Postgres in the Miniapp's own database/schema; K7 remains a pure library with no store dependency. The Studio and Miniapp receipt streams are distinct authority domains, not a unified post-handoff log. Provider adapters, credentials, provider-specific reconciliation, and domain behavior remain in Miniapp userland; Miniapps extend Kernel capabilities by composition, never by modifying or forking Kernel source. The governing rule is **autonomy within the explicitly authorized scope—no more, no less**. The harness chooses implementation means within its phase envelope; Studio deterministically controls authority and lifecycle; a Miniapp executes only its defined task contract. Model output is never authorization.

## 2. Product contract and non-goals

### 2.1 Product contract

1. **Human intent is flexible.** Users may create prompts, plans, reference files, attachments, policies, approvals, and cancellation/revision instructions using their own filenames, numeric ordering, folder hierarchy, and natural-language conventions. Studio must not impose one rigid filename or directory scheme.
2. **Explicitness is required; a rigid syntax is not.** The agent may interpret a user's conventions and relationships. If the intended action, target, dependency, approval, or scope is ambiguous, the system asks the human through Slack and/or records the clarification request in Box. It does not guess.
3. **Box is the durable human workspace.** It stores the source instructions and visible artifacts: plans, feedback, policies, approvals, and results. A file-based workflow must be sufficient for managing the full lifecycle.
4. **Slack is two-way communication for the initial product.** Studio sends notifications and plan summaries; humans can reply with clarifications, revision requests, rejection, cancellation, or explicit approval. Slack-originated decisions are authenticated, resolved to a specific workflow and immutable artifact digest, and persisted in Studio's authoritative state. Slack is not an authorization bypass.
5. **The coding-agent harness is the generation plane.** It investigates, reasons, uses skills, plans, asks questions, implements, tests, and opens PRs within an authorized phase envelope. Its native event loop owns phase-local reasoning, not Studio's durable task lifecycle or authority.
6. **Studio is the durable control plane.** It detects work, maintains durable state, dispatches and supervises phase-scoped harness sessions, enforces scope/policy, routes human decisions, handles retries/reconciliation, and deploys human-merged code. Its deterministic outer loop survives harness termination and human waits.
7. **Miniapps are the deterministic Go data plane.** They are versioned as code in GitHub and deployed to Fly Machines as ordinary programs executing well-defined tasks for humans. They do not run the coding-agent reasoning loop or operate as Studio's orchestration engine.
8. **GitHub is the code source of truth.** Human review and merge are the authority for integrating code. Studio never bypasses protected-branch policy.
9. **Domain-agnostic by design.** The same orchestration model applies to CRM, HR, payroll, finance, customer service, inventory, research, software tooling, and other domains. Domain-specific knowledge belongs in skills, repository code, and user policies—not hard-coded orchestration branches.
10. **The Kernel is a closed, versioned platform contract; Miniapp userland owns business behavior.** Miniapps consume only the frozen Miniapp-facing Kernel v0 Go surface defined in §3.7. Studio-internal authority services are not exposed as Miniapp runtime dependencies. Provider-specific adapters, credentials, catalogs, endpoint behavior, provider reconciliation, and domain extensions remain userland. Persistent K5/K6/K8 operations use Miniapp-owned Postgres; K7 is pure. No other persistence adapter is supported for the persistent primitives in v0. Miniapps extend Kernel behavior by composition, never by copying, forking, patching, or privately extending Kernel source. A Kernel addition or contract change requires a separate Owner-ratified ADR; ordinary Miniapp approval never authorizes Kernel source changes.

### 2.2 Explicit non-goals

- Running live business transactions or operating a business process after miniapp deployment.
- Executing compositions of pre-existing miniapp capabilities as the primary meaning of a “plan.” A plan is a software-development and DevOps plan.
- Allowing an agent to self-approve, merge its own PR, change its authority, or deploy directly.
- Replacing GitHub with Box as the source of truth for source code.
- Requiring users to follow fixed prompt/plan/approval filenames or a fixed folder tree.
- Depending on a Studio web UI for normal task submission, plan review, approval, or management.
- Treating a model-generated plan as a policy decision or executable authorization by itself.
- Relying solely on opaque model-session memory for project continuity.

## 3. Architecture: separate control plane, generation plane, and delivered software

### 3.1 Logical architecture

```text
 HUMAN
   | prompts, references, policies, approvals, feedback
   v
 BOX WORKSPACE <--- scoped writes --- BOX PUBLISHER <--- approved publish request --- STUDIO ORCHESTRATOR
   |                                                                 (always-on Fly Machine)
   | read-only events/list/read                                        ^
   v                                                                    |
 BOX INTAKE / WATCHER SPRITE -------------------------------------------+
                                                    |
                                                    +-- Postgres: durable state,
                                                    |   inbox, receipts, approvals,
                                                    |   idempotency, leases, budgets
                                                    +-- Slack adapter
                                                    +-- GitHub adapter
                                                    +-- Fly deployment adapter
                                                    |
                                      approved prompt + context + skills
                                                    v
                                      PROJECT SPRITE / CODING AGENT
                                      OpenCode (initial harness), others later
                                                    |
                                      plan / questions / code / test evidence
                                                    v
                                           GITHUB BRANCH + PR
                                                    |
                                           HUMAN REVIEWS AND MERGES
                                                    |
                                                    v
                                           STUDIO DEPLOYMENT GATE
                                                    |
                                                    v
                                               FLY MACHINES
                                                    |
                                                    v
                                          HUMAN HANDOFF / OWNERSHIP
```

The watcher and Publisher are distinct security roles even if a verified deployment co-locates their processes in one Sprite. The Publisher is not an agent tool and is not shown as an additional always-on Studio service.

The Box connector's current Sprites Gateway behavior is Sprite-originated: the gateway injects stored credentials for an authenticated Sprite and rejects non-Sprite callers. Therefore, do not assume the always-on Studio Fly Machine can call Box Gateway directly. The Box intake adapter must run in a Sprite context (a dedicated, least-privilege Box bridge/watcher Sprite is the default design), unless Phase 0 proves a supported first-party webhook or another authenticated server-side path. The coding-agent Sprite must not receive a broad Box credential merely because the Box bridge needs one.

**Box authority is split by direction.** The intake/watcher path remains read-only. A separate Box Publisher performs Studio-originated writes using a distinct least-privilege credential/connection and a narrow publish-operation allowlist (for example, creating/updating approved plan, result, and handoff artifacts in configured folders). If the gateway requires Sprite-originated access, the Publisher runs in an appropriately authenticated Sprite context. It may share the bridge Sprite only when credential isolation, process identity, and operation-level separation are independently enforced; otherwise it uses a separate Publisher Sprite. This is a separate security role/adapter, not a requirement for another always-on service. The Publisher credential is never passed to the coding-agent harness or made available through its tool environment.

### 3.2 Role 1: Studio Orchestrator — Control Plane

The orchestrator is a persistent control-plane service on a Fly Machine (`auto_stop` disabled for the initial always-on behavior). It owns the durable outer loop: workflow state and transitions across phases, harness sessions, human waits, process restarts, and deployment. It is deterministic and does not create plan content or perform agent reasoning. Responsibilities:

- Maintain tenant/workspace/project identity and configuration.
- Consume Box watcher events and Slack events; normalize them into one durable event model.
- Freeze prompt bundles and record Box file IDs, versions, content digests, timestamps, and source relationships.
- Maintain the workflow state machine and idempotency ledger in Postgres.
- Determine whether an instruction is sufficiently explicit to dispatch; ask for clarification when it is not.
- Resolve project/repository/branch context, trusted platform skills, user skills, model/harness configuration, and budgets.
- Provision/describe/attach/detach/reconcile/destroy Sprites through one durable lifecycle controller.
- Dispatch generation requests and collect plans, questions, logs, and artifacts.
- Validate the plan envelope, scope, policy, target, budgets, and approval binding. It does not rewrite plan content to make it pass.
- Persist human approvals/rejections/revisions/cancellations and verify them immediately before the authorized action.
- Dispatch implementation only after plan approval.
- Receive GitHub PR and merge events; verify repository, PR, base branch, head/merge SHA, status checks, and human merge before deployment.
- Build and deploy the exact eligible merged revision to Fly Machines.
- Request plan/result/handoff publication through the separate Box Publisher; the Orchestrator does not reuse the read-only watcher credential or expose publishing credentials to the harness.
- Communicate through Slack.
- Reconcile missed events, expired leases, orphaned Sprites, stale approvals, failed dispatches, and incomplete deployment/handoff records.

The orchestrator must not:

- Generate the plan or implementation code.
- Invent business requirements or expand the user's objective.
- Treat agent output as authorization.
- Approve a plan on behalf of a human.
- Merge PRs or bypass GitHub protection.
- Execute business operations through deployed miniapps.

### 3.3 Role 2: Agent Generator — Generation Plane

The generator is a coding-agent harness running on a persistent project Sprite. OpenCode is the initial supported harness; the interface should permit other compatible coding-agent harnesses later without changing the orchestration contract. The harness owns the inner reasoning loop for one authorized phase. Its process/session is episodic and replaceable even when the underlying project Sprite and workspace persist. It receives frozen inputs and an explicit scope envelope, then returns artifacts and evidence; it does not own durable task state, tenant authority, approval records, effect ledgers, leases, or lifecycle transitions.

Responsibilities:

- Read the frozen prompt package and referenced files supplied for the task.
- Inspect the relevant GitHub repository and current revision.
- Discover and select applicable platform and user Agent Skills.
- Interpret user conventions for filenames, numeric ordering, folder structure, dependencies, and prior work.
- Ask clarifying questions when intent or scope is materially ambiguous.
- Produce a versioned engineering plan with scope, assumptions, dependencies, parallelizable tasks, files/repositories affected, test strategy, risks, budgets, and expected deliverables.
- After approval, implement only the approved plan, run the relevant checks, and create/update a feature branch and PR.
- Report factual evidence, failures, skipped tests, and unknowns without claiming unperformed work succeeded.

The generator must not:

- Approve or alter an approval record.
- Dispatch another agent or mutate orchestrator lifecycle state.
- Change policy, budget, capability allowlists, or its own permissions.
- Merge a PR, modify protected branches, or deploy.
- Reinterpret an approval as permission for unlisted objectives.
- Perform ongoing business operations after the miniapp is deployed.

The generator communicates with Studio through the existing signed gateway protocol and artifact/file handoff. It does not connect directly to Studio Postgres.

### 3.4 Role 3: Delivered Miniapp and human owner — Data Plane

A Miniapp is ordinary software for humans: a deterministic Go program with explicit inputs, outputs, task boundaries, configuration, tests, deployment manifests, and documentation. It is versioned in GitHub and deployed to Fly Machines. A Miniapp executes its defined task; it is not a coding-agent harness, an autonomous planner, or a second Studio orchestrator.

The default Miniapp runtime path contains no model-driven reasoning loop. “Deterministic Go program” means that control flow and permitted effects are explicitly implemented and governed; it does not promise bit-for-bit deterministic output where the approved program deliberately consumes probabilistic or externally variable inputs. If a user genuinely requires a model/inference service as a domain-level dependency, it must be declared in the required runtime contract, bounded for data access, cost, latency, and failure behavior, and treated as an external untrusted input. It does not acquire authority, modify its own code or permissions, or replace Studio's control plane. New Miniapp behavior is delivered through the governed software-change path, not by silently changing a runtime prompt.

Every Miniapp has a versioned **runtime contract** included in `studio-plan/v1` and the handoff packet. It records runtime dependencies (including models and external providers), data-access and retention boundaries, required permissions and secret references (never secret values), Kernel modules and versions, control-flow/determinism assumptions, timeout/retry/failure behavior, cost and latency ceilings or honest measurable proxies, and the named post-handoff operator/owner. The contract must support an explicit `dependencies: []` / `dependency_state: NONE` representation for a Miniapp with no external runtime dependencies; fields that are genuinely not applicable may be marked `NOT_APPLICABLE` with a reason rather than filled with invented values. The default named post-handoff operator is the requesting workspace owner, resolved to a stable identity and notification route, unless an explicit authorized override is recorded. Unresolved placeholders or an unresolvable operator are invalid. If the operator cannot be established, the handoff gate returns the typed outcome `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED`; the task must not enter `HANDED_OFF`. The runtime contract is immutable and digest-bound to approval and release. A dependency requiring Studio to remain live is not permitted by Kernel v0 and blocks normal handoff unless the product boundary is separately changed by the Owner.

A Miniapp is handed to its human owner as ordinary software. Studio's automated responsibility ends after the approved merged revision is deployed to Fly Machines, deployment health is verified to the extent required by the release gate, and handoff evidence is delivered. Humans then own operation, support, data governance, runtime dependencies, and business-process outcomes.

### 3.5 Three planes, two orchestration loops, and two meanings of done

The separation is based on different responsibilities and lifetimes, not merely process placement:

| Plane | Owner | Loop and timescale | Owns | Does not own |
|---|---|---|---|---|
| Generation | Coding-agent harness in the project Sprite | Episodic reasoning/event loop; typically minutes to hours; one authorized phase at a time | Repository investigation, skill use, plan creation, questions, implementation, tests, and PR preparation | Durable task lifecycle, human approvals, tenant authority, policy, Studio operation journal, deployment authorization, or long-lived waits |
| Control | Studio Orchestrator on the always-on Fly Machine | Durable event loop and reconciliation; hours to weeks and across restarts | Intake, frozen state, phase transitions, approvals, revocation, dispatch, leases/fencing, Studio-side effects/UNKNOWN reconciliation, GitHub merge verification, deployment gates, authoritative Studio receipts, and handoff | Generating plans or code; substituting model judgment for deterministic policy or human decisions; operating Miniapp business effects after handoff |
| Data | Deterministic Go Miniapp on Fly Machines | Per-invocation/task execution; bounded by the Miniapp task contract | Defined user tasks and, where needed, a Miniapp-owned effect journal/receipts backed by Miniapp-owned persistence and Kernel v0 libraries | Agentic reasoning loop, Studio lifecycle, Studio Postgres access, self-authorization, or post-handoff Studio orchestration |

The harness's **phase-local done** means that Studio's deterministic validators have verified the current phase's acceptance criteria and required evidence. For plan generation, that means a valid, versioned plan artifact is returned for human review; it does not mean approved. For implementation, it means the required checks have actually run, their outcomes are accurately recorded, scope remains valid, and the PR/evidence artifacts are ready; it ordinarily means PR opened, not merged or released. Model self-assessment alone never satisfies a gate.

Studio's **workflow done** is a separate durable state: the approved workflow has passed its required human and machine gates, the qualifying human-merged revision has been deployed and verified to the release gate, and the handoff packet has been delivered. A harness session ending never advances the task to release by itself. Human merge remains the release authorization.

The control plane may wait days for clarification, approval, or merge while no harness process is running. It can resume a fresh or different compatible harness for the next authorized phase. The project Sprite/worktree may provide continuity of repository and tooling; no security- or product-authoritative state depends on opaque harness session memory.

### 3.6 Kernel versus Miniapp userland: frozen allocation and enforcement rule

The Kernel boundary is a platform contract, not a claim that every commonly reused component belongs in one package. Apply these rules to every capability, package, API, and shared component:

1. **Kernel-owned:** a capability belongs in the Kernel only when it is an irreducible cross-domain platform/runtime primitive with a stable contract and security/operational semantics, independent of any Miniapp's business meaning. The closed Miniapp-facing set is enumerated in §3.7.
2. **Miniapp userland:** business entities, customer policy, domain workflows, domain schemas, custom business behavior, and provider-specific clients/adapters remain in the Miniapp. A capability does not become Kernel-owned merely because several Miniapps or industries use it.
3. **Provider boundary:** provider-specific clients, credentials, catalogs, endpoint behavior, provider retry classification, provider read/reconciliation logic, and adapters (including Box, Slack, GitHub, Fly, payment, CRM, and other SaaS/PaaS services) remain userland unless the Owner separately ratifies a specific platform service. A provider-neutral interface does not automatically make its provider implementations Kernel responsibilities.
4. **No duplication:** Miniapps consume the public Kernel primitive for any behavior that is explicitly classified as Kernel-owned. They do not copy Kernel source, fork it, import private packages, or create a parallel implementation. Business-specific policy and provider adapters are not duplication merely because they use the same underlying protocol.
5. **No bypass:** a Go SDK wrapper is not an authorization boundary. Studio authority remains enforced by trusted Studio services and database policy; Miniapp runtime authority remains enforced by the Miniapp's trusted server and its own database policy. Miniapps cannot access Studio Kernel tables or Studio Postgres directly.
6. **Separate authority surfaces:** Studio-internal Kernel services (for example, Studio workload issuance, platform grants, admission, lifecycle, and authoritative Studio audit) are not Miniapp-facing runtime APIs. A Miniapp-facing context or contract does not grant Studio authority and cannot invoke internal Studio tables or definer functions.
7. **Kernel source protection:** Kernel-owned source/configuration paths are registered in an authoritative path registry and are excluded from ordinary agent scope envelopes by default. A plan, its approval, or a Miniapp implementation authorization cannot grant write access to those paths. Kernel changes require a separate Owner-ratified platform work item and a Kernel-owner-controlled change path.
8. **Userland extension by composition:** Miniapps extend Kernel capabilities by composing public interfaces with domain logic and provider-specific adapters. Provider-specific classification, request/response mapping, credential handling, safe-read reconciliation, and domain behavior live in userland. Miniapps may not copy, fork, patch, or privately extend Kernel implementation, nor reimplement generic semantics of a frozen Kernel primitive. A genuinely new generic platform contract must pass §3.7.6.

The boundary is enforced through the registered path policy, Go import/API lint, required conformance tests, version/digest checks, and review of any proposed duplicate implementation. The repository need not place all Kernel capabilities in one `kernel/` directory; ownership follows the public contract and registered path set, not a package-name convention alone. Userland is the supported extension point; Kernel modification is not a Miniapp extension mechanism.

### 3.7 Miniapp-facing Kernel v0: closed Go library contract

The Miniapp-facing Kernel is a deliberately small, reusable, versioned Go library. **Kernel v0 is frozen to exactly eight primitive contracts.** All eight are embeddable or depend only on infrastructure owned and operated by the Miniapp after handoff. No v0 primitive calls a live Studio service, uses Studio Postgres, or requires Studio to remain online.

The first four primitives retain Z's minimal identity/tenancy/local-authorization/evidence foundation. K5–K8 address DeepSeek's valid execution-safety gap, but only as embeddable libraries backed by Miniapp-owned persistence. This preserves the no-live-Studio-dependency and provider-adapter exclusions; it does not add a shared proxy, orchestration service, or second Studio control plane.

#### 3.7.1 The eight Kernel v0 primitives

| ID | Primitive | Contract and boundary | Post-handoff behavior |
|---|---|---|---|
| K1 | **Workload/platform identity context** | Typed propagation of the Miniapp's own workload identity, sourced from its trusted deployment/runtime environment. Context propagation is not proof of identity by itself; trust is established at the Miniapp's own ingress/runtime boundary. It is not Studio's agent, operator, or workload identity. | Embeddable; reads the Miniapp deployment identity/configuration. No Studio call. |
| K2 | **Tenant context** | Typed tenant identity propagation through Miniapp request and data-access paths. Tenant context is not an authorization boundary; trusted Miniapp code and database policy (including RLS where used) enforce isolation. User-supplied tenant identifiers are not trusted without binding to authenticated identity. | Embeddable; uses Miniapp-owned configuration/request context and Miniapp database policy. |
| K3 | **Grant/authorization contract** | Typed, Miniapp-local grant/permission vocabulary and evaluation interfaces for the Miniapp's own users and resources. Enforcement must occur in trusted Miniapp server code and/or its database policy. This is not the Studio `studio.capability_grants` table, does not expose Studio grants, and does not confer platform/Studio permissions. | Embeddable; no Studio authorization service or Studio database dependency. |
| K4 | **Miniapp audit/evidence sink contract** | Structured append-only local event interface with actor/workload, tenant, action, object, time, correlation/provenance, and digest fields. It records what the Miniapp reports it did; it is not independent proof that a remote provider performed an effect. | Embeddable; writes to a Miniapp-owned sink/store. It is not ingested as authoritative Studio audit after handoff. |
| K5 | **Effect journal/ledger** | Reusable state contract for consequential Miniapp-side effects: `PENDING → ATTEMPTING → terminal outcome` (the allowed terminal outcomes are `CONFIRMED`, `FAILED`, or `UNKNOWN`), with claim/version/fencing semantics and durable transition evidence. The Miniapp supplies its own Postgres database/schema. The Kernel ships exactly one canonical Postgres store adapter and schema migrations for installation into that Miniapp-owned database. The typed store interface is a contract boundary, not a promise that other database adapters are supported in v0. | Embeddable library plus Miniapp-owned Postgres persistence. No Studio journal/table, Studio database, or live Studio service. |
| K6 | **Business-operation idempotency** | Stable idempotency identity bound to a Miniapp business-operation identity and effect intent. Uniqueness/claim semantics are enforced by the same Miniapp-owned Postgres store used by K5; provider idempotency keys are used when supported. It does not promise exactly-once delivery. | Embeddable with K5 and Miniapp-owned Postgres persistence. No shared Studio idempotency namespace. |
| K7 | **Typed retry/backoff** | Bounded retry primitives with typed failure classes, deadline/cancellation propagation, exponential backoff with jitter, and `Retry-After` support. Miniapp/provider adapters classify provider-specific retryability. An ambiguous outcome is `UNKNOWN`, not a retryable error, unless provider evidence proves retry safety. | Pure/embeddable library; no service dependency. |
| K8 | **Miniapp effect receipt contract** | Structured receipt for each consequential effect attempt, including operation/idempotency identity, actor/workload and tenant context, timestamps, attempt/outcome, provider request/reference where available, and result digest. Receipts are append-only in the same Miniapp-owned Postgres store used by K5/K6. This is self-reported Miniapp evidence, not Studio's authoritative control-plane receipt. | Embeddable with K5/K6 and Miniapp-owned Postgres persistence. No Studio ingestion or operation after handoff. |

**K5/K6/K8 v0 store freeze:** Postgres is the only supported persistence adapter for the persistent K5, K6, and K8 primitives; K7 is stateless/pure and does not add a persistence requirement. The canonical adapter and schema are installed into and operated with the Miniapp's own Postgres database/schema; they must never point at Studio Postgres. A Miniapp may use other databases for domain data, but those databases do not replace the K5/K6/K8 journal/idempotency/receipt store in v0. No SQLite, MySQL, CockroachDB, or other persistence adapter is implied or supported by the v0 contract. Adding another adapter requires the §3.7.6 ADR/change gate, a versioned public contract, and conformance evidence.

For K5–K8, the Kernel supplies contracts and reusable generic mechanics, not provider semantics. The Miniapp owns its transaction boundary and Miniapp-owned Postgres database/schema and migrations for persistent K5/K6/K8 operations, credentials, provider client, safe retry classification, and provider-specific reconciliation/read logic. K7 remains a stateless retry/backoff library and does not access that store. A logical effect has a stable K6 operation identity and separate immutable attempt records; a definitive no-effect retryable failure may create another bounded K7 attempt under that same operation identity. An `UNKNOWN` effect remains quarantined until a Miniapp-owned reconciler can prove the outcome; the Kernel never blindly repeats an ambiguous non-idempotent effect. If the provider cannot prove the outcome, `UNKNOWN` remains unresolved for the Miniapp's human operator. Miniapps extend provider behavior by composition around K5–K8; they do not replace the generic state, idempotency, retry, or receipt semantics.

#### 3.7.2 Studio control-plane records are separate

Studio's durable operation journal/outbox, lease/fencing records, approvals, platform grants, and authoritative `receipts.Emitter` remain Studio control-plane mechanisms for Studio's own actions (Box/Slack/GitHub/Fly, lifecycle, authorization, deployment, and handoff). They are not the K5–K8 Miniapp runtime library, are not shared with Miniapp databases, and are not available through Miniapp-facing imports. Studio platform grants (including `studio.capability_grants`) are not the same authority contract as Kernel K3, which describes authorization for a Miniapp's own users and resources.

The receipt domains are explicitly separate. Studio control-plane decisions, refusals, and provider effects are receipted by Studio's authoritative control-plane receipt stream. Miniapp business effects after handoff are receipted by the Miniapp's K8 effect receipts and K4 evidence sink in Miniapp-owned persistence. There is no unified post-handoff audit log, automatic Studio ingestion, or implied cross-domain visibility; neither stream is independent proof of the other's events. After handoff, Studio does not observe, reconcile, or operate Miniapp business effects.

#### 3.7.3 Explicit exclusions from Kernel v0

The following are not Kernel v0 primitives:

- **Capability proxy, credential broker, or generic egress proxy.** These introduce a live service and provider/credential authority surface. Provider credentials and provider-specific authentication remain Miniapp userland or a separately ratified, separately operated platform service; there is no implicit direct-with-own-key fallback.
- Provider adapters, connector catalogs, OAuth flows, credential storage/rotation, provider endpoint behavior, provider-specific idempotency/retry classification, and provider reconciliation implementations.
- Studio admission/lifecycle APIs, Studio workload issuance, Studio grant tables, Studio database access, and Studio authoritative audit query interfaces. Admission/lifecycle remain Studio-internal; they are not Miniapp runtime dependencies.
- Scheduling, generic rate limiting, notification dispatch, model-call wrappers, provider plugin frameworks, and business-workflow/orchestration engines.
- Domain schemas, business entities, customer rules, and Miniapp-specific workflows.
- Additional persistence adapters for K5, K6, or K8 beyond the single canonical Postgres adapter. Other databases may support Miniapp domain data, but they are not supported stores for Kernel v0 effect-journal/idempotency/receipt contracts.

A Miniapp needing an excluded provider/domain capability implements it in userland by composition or requests a separately ratified platform contract. It may not fork or replace an existing Kernel primitive. “It is useful to many projects” is not by itself sufficient to add it to the Kernel.

#### 3.7.4 Versioning, distribution, ownership, and compatibility

- The public surface is distributed as a canonical Go module. Every Miniapp pins the exact module version in `go.mod`; `go.sum`, source revision/content digest, and the selected primitive IDs are recorded in plan provenance and the runtime contract. Builds do not float to an unreviewed latest version.
- Kernel v0 remains a pre-1.0 contract. Consumers pin the exact version and upgrade only through an approved Miniapp plan. No automatic upgrade changes a deployed Miniapp. When the Owner declares the public contract stable at v1.0.0, SemVer applies: patch and minor releases are backward-compatible; breaking changes require a major version.
- After v1.0.0, a breaking/deprecating change requires a documented migration path and a minimum six-month deprecation window, except where an urgent security, legal, or data-integrity fix requires an explicitly documented accelerated path approved by the Kernel Owner and platform Owner.
- One designated **Kernel Owner** role is accountable for the public contract, release, compatibility, documentation, and conformance suite. The role has a recorded acting/successor designation so absence or departure does not leave the Kernel boundary ownerless. An acting successor may exercise the role only while that designation is current and recorded. The platform Owner retains the separate ratification authority required by §3.7.6. If neither the Kernel Owner nor a valid acting successor is available, Kernel contract changes stop; there is no implied approval or committee substitution. Miniapp developers cannot approve Kernel contract changes. The Kernel Owner role is separate from the implementation agent and the Miniapp feature owner.
- A Miniapp's Kernel module version(s), source digest(s), selected primitive IDs, and conformance-suite version are bound into `studio-plan/v1`, plan approval, build provenance, PR evidence, and the handoff packet. A version/digest change after approval invalidates that approval and requires revalidation and a new approval where the changed version affects the approved result.

#### 3.7.5 Enforcement and required conformance

The Kernel ships a versioned `kerneltest` conformance package and public import boundary. Admission/build validation requires:

1. Every Miniapp declares the Kernel modules/primitives it consumes and the pinned module/source digest in its runtime contract.
2. Generated Miniapp code imports only the public versioned Go API; private/internal Kernel imports and writes outside registered Kernel paths are rejected. Repository dependency/provenance checks reject known copied Kernel source; any semantic reimplementation that cannot be mechanically detected remains subject to the explicit architectural review rule below.
3. The required `kerneltest` suite passes for each declared primitive. Tests include identity/tenant propagation, grant contract behavior, audit/evidence shape, K5 state transitions and stale-claim fencing, K6 same-operation deduplication, K7 deadline/`Retry-After`/safe-retry behavior, and K8 receipt completeness and append-only semantics.
4. Architecture/lint checks enforce registered Kernel path ownership and detect prohibited patterns/known duplicate implementations where statically detectable. Semantic duplication that cannot be reliably detected statically remains an explicit PR review rejection criterion; the roadmap does not claim a linter can prove the absence of all duplicate logic.
5. A Miniapp cannot pass its admission/build gate with an undeclared Kernel version, a private import, missing conformance evidence, or a Kernel digest different from the approved plan.

This is a layered enforcement mechanism: path protection prevents an agent changing the boundary; import lint prevents private API coupling; conformance tests check observable semantics; plan/admission binding makes version and usage reviewable. `kerneltest` is a bounded conformance package for the named eight-primitives contract, not a general plugin, testing, or extension framework. It is stronger than a policy statement alone and does not pretend that all semantic duplication can be detected automatically.

#### 3.7.6 Kernel addition/change gate

Kernel v0 is a closed set. A ninth primitive, a new provider/service dependency, or a material contract change requires all of the following before implementation:

1. A written ADR under `docs/adr/kernel/` describing the problem, user impact, alternatives, and why it cannot remain Miniapp userland.
2. Evidence that the capability is an irreducible cross-domain platform/runtime concern—not merely shared code, a convenient abstraction, or a provider-neutral wrapper. Independent Miniapp use cases should be shown where practical; no arbitrary project-count threshold substitutes for the platform-boundary test.
3. A typed public contract, error taxonomy, security model, data/tenant boundary, resource/budget semantics, and explicit post-handoff behavior.
4. A statement proving the addition does not require a live Studio service after handoff, unless the Owner separately changes the product boundary and accepts the resulting runtime/availability obligations. Such a service is not silently admitted into Kernel v0.
5. Conformance tests, import/path enforcement, documentation, compatibility analysis, and a migration plan for existing Miniapps.
6. SemVer versioning/deprecation treatment and an explicit statement of whether the change is additive or breaking.
7. Written approval by the designated Kernel Owner and the platform Owner before the implementation agent receives the new path/scope authorization.
8. A versioned release and an opt-in Miniapp upgrade plan; existing consumers do not silently change versions.

A primitive may be deprecated or removed only through the same ADR/versioning process with a supported migration path. An additional persistence adapter for K5, K6, or K8 is a material contract addition and must pass this same gate; the v0 Postgres-only support boundary cannot expand through an internal implementation choice. The Kernel cannot expand by agent recommendation, repeated reuse, or implicit implementation drift.

The design objective is: **Miniapp = business logic + composition of Kernel v0 libraries + Miniapp-owned provider adapters and persistence.** Studio remains the durable software-delivery control plane; the Kernel SDK supplies a closed set of portable platform/runtime building blocks; the Miniapp owns its business operation after handoff.

## 4. Human interaction model: Box plus two-way Slack

### 4.1 Box is flexible, not schema-free

Users may:

- Put prompts in the configured workspace using any reasonable filename.
- Use numbered filenames (for example `01-...`, `02-...`) to express intended ordering.
- Organize prompts, plans, skills, policies, attachments, and results in folders of their choosing.
- Refer to other files by name, path, link, number, or natural-language description.
- Use Markdown, text, JSON, code, PDFs, or other supported attachments as task context.
- Create approval, rejection, revision, and cancellation instructions in their own naming convention.
- Move/rename files when they have explicitly established that convention as a workflow signal.

No filename or folder name alone is globally authoritative. A user's declared convention may make a folder move or rename an explicit signal. Otherwise, the agent interprets the content and context; Studio resolves the result to a typed command. If two interpretations are plausible, it asks instead of guessing.

Studio uses immutable Box file identity/version/content hash as the ingestion identity. Display names and folder paths are user-facing organization, not stable primary keys. A prompt may be a bundle of multiple files; grouping is determined from explicit references, folder relationships, declared conventions, numbering, and agent analysis. Ambiguous grouping is clarified over Slack.

### 4.2 Two-way Slack communication

Slack is required for the initial communication experience. It is not merely outbound notification.

Studio sends:

- Prompt accepted / processing started.
- Clarifying questions and missing-context requests.
- Plan-ready notification with a concise summary, risks, scope, and a link to the Box plan.
- Approval/rejection/revision/cancellation acknowledgement.
- Agent progress milestones and material blockers.
- PR created/updated, human merge detected, deployment started/completed/failed, and final handoff summary.

Humans can reply in the relevant Slack thread to:

- Answer clarifying questions.
- Add context or reference files.
- Request plan revisions or reject a plan.
- Explicitly approve a named plan revision.
- Cancel work or request a pause.
- Ask for status or a summary.

A Slack reply is accepted as a command only when the sender is authenticated and authorized, the conversation maps unambiguously to a tenant/workspace/task, and any approval references the exact plan revision/digest being approved. A free-form “looks good” without a clear target is not approval. Slack decisions are normalized into the same durable command/approval records as Box decisions and can be mirrored to Box. Box remains the durable file workspace and audit-facing artifact store; Slack provides the interactive conversational path.

### 4.3 Plan approval and deployment authorization

The selected workflow is:

1. Human submits intent through Box (or supplies it in a Slack thread that is captured as a durable prompt record).
2. Agent creates plan.
3. Human explicitly approves that plan revision in Box or Slack.
4. Approval authorizes the agent to implement the approved software changes and open/update a PR, within the plan's scope and budget. It does **not** authorize the agent to merge or deploy.
5. Human reviews and merges the PR in GitHub. A qualifying human merge of the approved PR/revision is the release authorization.
6. Studio verifies the merge and deploys that exact merged revision to Fly Machines.

No separate Box deployment approval is required in the default selected flow (the user selected the equivalent of option B). Existing repository branch protection and required checks remain in force. If the merged revision differs materially from the reviewed PR head, the deployment gate must verify the final merge relationship and checks; it must not deploy an unrelated or stale SHA.

## 5. File protocol, truth, versioning, and lifecycle

### 5.1 Truth domains

- **Box:** Human-facing source of instructions, policy/skill files, review artifacts, approvals/revisions/cancellations, and results. Studio freezes every consumed version.
- **Postgres:** Authoritative operational state: normalized events, task/thread state, file snapshots and digests, plan versions/digests, approvals, revocations, idempotency keys, leases, budgets, receipts, and deployment state. Box deletion or rename does not silently erase a historical approval or task record.
- **GitHub:** Authoritative source of truth for source code, branches, commits, PRs, review, and merge status.
- **Slack:** Authenticated communication and command ingress/egress. Relevant messages/actions are recorded with provider event IDs and mapped to the same task/plan state in Postgres.
- **Fly Machines:** Deployed runtime target and deployment evidence. Studio hands off after successful deployment and required health verification.

### 5.2 Prompt snapshot and change behavior

At intake, Studio creates an immutable prompt bundle containing:

- Box tenant/workspace/folder identity and Box file IDs.
- Each file's version/etag (where available), path/name at intake, content digest, size, media type, and retrieval timestamp.
- The exact prompt bytes or a durable encrypted/object-store reference to them.
- Attachment and referenced-file digests.
- Relevant GitHub repository, target branch, and base commit SHA.
- Applicable policy and skill identifiers/versions/digests.
- Agent harness/model configuration and declared tool permissions.

If a prompt file or attached context changes after the plan is generated, the existing plan and any approval tied to the old prompt digest become stale. Studio marks them void/stale and requests a new plan. It does not silently apply the edited prompt to an already approved plan. Deleting a prompt file is not an implicit cancellation; cancellation must be explicit so accidental cleanup cannot race an in-flight operation.

### 5.3 Flexible plan/command semantics

The user may express approval/rejection/revision/cancellation through:

- Explicit command files in any user-chosen folder/name convention.
- An explicitly configured folder move/rename convention.
- An unambiguous natural-language instruction in a Box file.
- An authenticated, unambiguous Slack thread reply or interactive action.

Studio normalizes all forms into typed commands: `APPROVE_PLAN`, `REJECT_PLAN`, `REQUEST_REVISION`, `CANCEL_TASK`, `PAUSE_TASK`, `RESUME_TASK`, `ANSWER_QUESTION`, `ADD_CONTEXT`. The normalized command records actor, channel, source event/file identity, task ID, target plan revision/digest (when applicable), timestamp, and decision evidence.

If a command cannot be associated with exactly one task and immutable plan revision, it is not applied; Studio asks a clarification question.

### 5.4 Plan artifact

A plan is an engineering execution proposal, not a list of business transactions or a composition of existing miniapp capabilities. It should contain:

- Plan ID, task/thread ID, revision, parent revision, created time, generator identity, and schema version.
- Frozen prompt-bundle digest and relevant source-file references.
- Objective and explicit in-scope/out-of-scope work.
- Assumptions, unknowns, clarifying questions, and acceptance criteria.
- Target GitHub organization/repository, base branch and base commit SHA.
- Proposed architecture/design decisions and affected components/files.
- Task DAG: dependencies, ordering, independent parallel work, and integration points.
- Agent Skills selected (name, version, trust class, digest, reason for use).
- Kernel public module version(s), source digest(s), selected primitive IDs, and `kerneltest` conformance-suite version.
- A required `runtime_contract` object/artifact: explicit dependency declaration (including `dependencies: []` / `dependency_state: NONE` when there are no external runtime dependencies); data-access and retention boundaries; permissions and secret references only (never secret values); workload/tenant assumptions; control-flow/determinism statement; timeout, retry, failure, and UNKNOWN behavior; cost/latency ceilings or measurable proxies, with `NOT_APPLICABLE` plus reason where appropriate; Kernel module/source pins, primitive IDs, and conformance-suite version (or explicit none where no Kernel primitive is used); and a resolved named post-handoff operator identity/contact route. The requesting workspace owner is the default operator unless an authorized override is recorded. Placeholders are invalid.
- Tools/capabilities to be used and permissions required (read/write repository, tests, package installation, network access, GitHub branch/PR operations, deployment preparation). No direct deployment permission is granted to the agent.
- Resource/time/byte/spend budgets and expected retry policy.
- Test strategy, security review, supply-chain checks, Kernel conformance evidence, and evidence expected.
- Risks, rollback/mitigation, and human decision points.
- Explicit statement of what plan approval authorizes and what it does not authorize.

The plan is versioned. A new revision never overwrites the prior plan. The approval binding includes the approval record ID/version/status/expiry; prompt-bundle digest; plan revision/digest; runtime-contract digest; target repository, branch, and base SHA; permitted action set and permissions; skill/tooling versions and digests; Kernel module version/source digest and selected primitive IDs; `kerneltest` conformance-suite version; policy version; and the approved resource/time/byte/spend budgets. Drift in any authority- or behavior-relevant binding invalidates approval and requires revalidation and a new human decision.

### 5.5 Postgres authority and Box evidence

Postgres is authoritative for workflow state and approval verification. Box carries human-readable inputs and outputs. A Box approval file or Slack approval action is a human command event; Studio validates its identity/target and writes an append-only approval record in Postgres. Box keeps a visible copy/reference. Editing or deleting the original approval file does not rewrite history; a separate revocation/cancellation command is required. Before **every material action**, including implementation dispatch and deployment, Studio rechecks the complete approval binding: approval record identity/version, status and expiry; prompt-bundle digest; plan revision/digest; runtime-contract digest; target repository/branch/base SHA; permitted action set and permissions; skill versions/digests; Kernel module version/source digest and selected primitive IDs; conformance-suite version; policy version; and approved budgets. A missing, stale, changed, or unverifiable axis invalidates the approval and blocks the action until the plan is revalidated and a new human decision is recorded. The list is the same binding defined in §5.4; implementations must not maintain a shorter pre-action subset.

## 6. Event loop and always-on behavior

### 6.1 Orchestrator runtime — durable control loop

For the initial implementation, Studio Orchestrator runs on a dedicated Fly Machine with `auto_stop` disabled. It owns the durable outer event loop, queue, scheduled reconciliation, state transitions, and Slack/GitHub callbacks. This loop is independent of any coding-agent process: it must continue to accept and reconcile intake, persist human decisions, enforce revocation/freeze, and wait safely when no harness is running. The service must recover after restart from Postgres and provider cursors; no in-memory-only state is authoritative. The harness's inner reasoning loop is invoked by this control loop for bounded phases and is never the source of durable workflow truth.

### 6.2 Harness event loop, session recovery, and phase-local completion

The coding-agent harness uses its native event loop for the reasoning work within a dispatched phase: inspect inputs, investigate, select tools/skills, act, observe results, test, and iterate. Studio does not emulate or micromanage these internal reasoning steps. The harness may terminate after returning its phase artifacts; it must be safe to start a fresh session or use another compatible harness for a later phase.

Before a phase is dispatched, Studio supplies a frozen prompt/context package and the authorization envelope. On return, Studio validates artifact identity/digests, scope, required evidence, and phase-specific acceptance criteria through deterministic code. The harness cannot set its own phase to complete, approve its plan, clear a blocker, or authorize the next phase merely by emitting a completion claim.

The phase result is explicit and evidence-bearing: executed-passed, executed-failed, skipped-with-reason, or not-run, as applicable. A plan-ready result enters the human approval wait; an implementation-ready result ordinarily enters the PR/human-merge wait. Studio's durable lifecycle remains active through both waits. GitHub merge verification—not harness completion—is the release trigger under §9.2.

A harness-session crash, timeout, detach, or lost process is **not task failure**. Session state and task state are separate. Studio records the failed session, expires/fences its lease so a stale process cannot continue writing, and leaves the task in its current authorized phase. A replacement session may be dispatched under the same task ID, frozen inputs, current authorized phase, authorization envelope, and task-scoped retry/budget limits, with a new session ID. Where an approved plan already exists, the same plan revision and approval binding remain in force; a planning-phase session failure does not create or imply approval. Budgets, attempt counters, idempotency keys, and retry history do not reset on re-dispatch. Partial workspace changes are untrusted work-in-progress and must be inspected and tested before acceptance. Only an explicit task-level terminal condition or exhausted task-level recovery policy may move the task to `FAILED`; otherwise the task remains retryable or becomes `BLOCKED` with a typed reason.

At most one unfenced session may write to a task workspace/phase at a time. Session replacement requires lease/fencing proof; a late or partitioned session cannot commit artifacts or report phase completion after it has been superseded.

### 6.3 Box detection strategy

Use a hybrid design:

- Prefer Box webhook events if the configured Box connection and current integration path support secure webhook registration and delivery to Studio.
- Always retain polling/reconciliation as the correctness path to recover missed, delayed, duplicated, or out-of-order notifications.
- For the initial proof, use polling at approximately 30-second intervals from a dedicated Sprite-originated, read-only Box bridge if webhook delivery is not verified.

The existing Sprite Gateway evidence shows gateway requests are made from Sprites and credentials are injected by the gateway; SpriteGuard reports non-Sprite gateway callers receive 401. The watcher therefore must not assume a laptop or arbitrary Fly server process can directly call the Sprites Gateway. Phase 0 must prove the exact current Box connection `usage_snippet`/gateway shape, folder-read/download behavior, permission scope, and webhook capability. An off-Sprite 401 is not evidence that a Sprite-side gateway call is broken.

The Box bridge is a narrow adapter, not a coding agent. It can list/read only the configured prompt workspace and publish signed file-change/snapshot events. It does not run arbitrary prompt code, edit plans, approve, or deploy. The general coding-agent Sprite receives the frozen task bundle, not broad Box credentials. The connector connection should be least-privilege and read-only for the prompt folder unless a separately justified write operation is explicitly required.

### 6.4 Idempotent discovery

A Box event identity should include tenant/workspace, folder identity, Box file ID, and immutable version/etag or content digest. Repeated polls, webhook retries, file rename/move, and callback replays must not create duplicate tasks. File names and paths are not idempotency keys. Numeric file prefixes and folder relationships are interpreted as user intent/ordering but are not stable file identities.

## 7. Agent Skills, projects, Sprites, and concurrency

### 7.1 Skills foundation

Support both:

- **Platform-managed skills:** curated, versioned, reviewed, and published by Miniapp Studio.
- **User-managed skills:** supplied through Box, versioned by file digest, and treated as user-provided/untrusted instructions until their trust status is established.

The agent discovers and selects relevant skills for a task. Studio records every selected skill and version in the plan/provenance. Skills guide reasoning and procedures; they are not automatically executable miniapp capabilities or additional authorization. A skill cannot widen the approved scope, grant tools, or override platform policy. User skills may contain prompt injection; isolate their instructions from system policy, validate referenced executable assets, and require normal tool authorization.

### 7.2 Persistent project Sprite, isolated task workspace

Use the hybrid model:

- One persistent project Sprite/workspace retains repository checkout, dependencies, caches, harness setup, and project-level configuration.
- Coding-agent harness processes/sessions start on demand for an authorized phase and may terminate when that phase's artifacts are returned. The project Sprite/workspace may persist independently of the harness process.
- Agent working context is scoped to a project/thread and the current phase. Durable context comes from Box snapshots, GitHub history, plan artifacts, and explicit project notes—not solely from an opaque agent session. The harness holds no authoritative approval, tenant, workflow-lifecycle, lease, or effect-ledger state.
- Each task receives an isolated Git worktree/branch (or equivalent isolated workspace) so concurrent work cannot mutate the same checkout.
- The Sprite lifecycle belongs to Studio Orchestrator; generator processes cannot create/destroy project Sprites or mutate lifecycle state.

A separate Box bridge Sprite is used when required by Gateway origin restrictions; it is not the project coding agent.

### 7.3 Dependency-aware parallelism

The coding agent may identify independent tasks and propose parallel execution. Studio enforces bounded concurrency, per-tenant/project quotas, isolated worktrees, task DAG dependencies, and deterministic merge/integration rules. Dependent tasks wait for their dependencies. Work targeting the same files or shared migration surface must be serialized or integrated through an explicit integration branch. A single project-wide mutex is not a substitute for workspace isolation; it may still protect shared lifecycle mutations.

## 8. Autonomy, scope, and deterministic governance

### 8.1 Governing principle

**Autonomy within the explicit instructions—no more, no less.** The agent chooses how to accomplish the approved objective; it cannot choose a new objective, add material requirements, enlarge the target, change its privileges, or reinterpret ambiguity as permission.

### 8.2 Three sources of autonomy policy

1. Prompt-level instructions: expectations and approval boundaries for the current task.
2. Persistent business/user policies in Box: reusable rules across projects and tasks.
3. Agent recommendations: suggested policy improvements that remain inactive until a human explicitly authorizes them.

Studio resolves precedence deterministically. A prompt may be more restrictive than persistent policy, but it cannot silently weaken mandatory platform security. Contradictory or ambiguous instructions are routed to the human. The agent may recommend a policy change but cannot activate it.

### 8.3 Enforceable scope envelope

At approval time, Studio creates an immutable authorization envelope containing:

- Task and tenant/project identity.
- Prompt bundle digest and plan digest/revision.
- Repository, base branch, and base commit SHA.
- Allowed repositories, paths, branches, and classes of file changes where applicable.
- Allowed agent tools/capabilities and network/package access.
- Skills and versions available for this task.
- Pinned Kernel module version(s), source digest(s), primitive IDs, and conformance-suite version.
- An explicit allowlist of writable paths. Kernel-owned paths from the authoritative registry are denied by default and cannot be enabled by an ordinary Miniapp plan or approval. A Kernel change requires a separate Owner-ratified platform work item and separately issued path authorization.
- Concurrency, time, byte, and cost ceilings (cost only where pricing data is known; otherwise use honest byte/token ceilings).
- Required tests and acceptance criteria.
- Explicitly prohibited operations (e.g. production secret access, protected-branch writes, merge, deployment, business operations, Studio database access, and Kernel path writes absent separate authorization).
- Expiry/revocation conditions.

The agent may take implementation steps inside this envelope without asking for permission at every keystroke. It must stop and seek approval when it needs to exceed a boundary, when new requirements materially alter the outcome, when policy checks are WARN/unknown, or when scope cannot be proven.

### 8.4 Deterministic decisions

The model proposes; Studio code decides. Use typed policy checks, worst-wins aggregation, explicit ALLOW/REVIEW/BLOCK (or equivalent) outcomes, exact integer/decimal representations for quotas, and an owner freeze/kill switch. Unknown/unpriced/ambiguous actions are not default-allowed. A human decision is required where policy routes to review. The agent's textual claim that an operation is safe or approved has no authority.

The same rule governs completion: a harness may report that it is done, but only Studio's deterministic phase validator may accept the phase evidence and advance the durable task state. Phase acceptance is not human approval, GitHub merge, or deployment authorization. Those remain separate transitions with their own authority and evidence.

## 9. GitHub, PR, deployment, and handoff

### 9.1 GitHub source of truth

- Studio resolves repository identity from trusted project configuration, not free-form agent-supplied URLs.
- Agent works on a feature branch/worktree and pushes only to authorized branches.
- Agent opens or updates a PR and attaches test evidence, plan ID/revision, prompt digest, base SHA, head SHA, and skill/provenance summary.
- Human performs review and merge. Required checks and branch protection remain enabled.
- Studio must not merge on behalf of the human.

### 9.2 Deployment trigger and gate

The qualifying GitHub merge event is the deployment release trigger. Before deploy, Studio verifies:

1. Event signature and repository/project mapping.
2. PR is actually merged by an authorized human identity.
3. Merged commit is the intended revision from the approved PR lineage.
4. Required CI/security checks passed and are not skipped/unknown.
5. Deployment target is the one bound to the project and approved plan.
6. Current policy and any mandatory approvals remain valid.
7. Artifact/build provenance and digest are recorded.

Studio deploys the exact merged source revision to the mapped Fly app/Machines. It does not deploy unmerged work or an arbitrary mutable branch head. Failed build/deploy/health verification is reported and leaves the human with a precise state; no false-green. Automatic rollback is only performed if a separately defined deterministic release policy authorizes it; otherwise the system stops and notifies the human.

### 9.3 Handoff boundary

The handoff packet delivered to Box and Slack contains repository/PR/merge commit, release artifact digest, Fly app/Machine target, deployment result, required health verification evidence, the exact runtime-contract artifact/digest, Kernel module versions/source digests and conformance evidence, configuration/secret handoff requirements, named post-handoff operator identity/contact route, known limitations, runtime dependency/availability/failure semantics, and operator documentation. The requesting workspace owner is the default operator unless an authorized override is recorded. An explicit `dependencies: []` / `dependency_state: NONE` is valid for a dependency-free Miniapp; missing dependencies must not be hidden by omitting the declaration. Unresolved operator placeholders are invalid. If no responsible operator identity can be resolved, the handoff gate returns `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED` and does not enter `HANDED_OFF`. Every Kernel v0 primitive must continue to work without a live Studio service; any required dependency on Studio after handoff is a release blocker unless the Owner explicitly revises this product boundary and accepts a separately operated service obligation. After a successful handoff, Miniapp Studio's responsibility ends. It does not monitor, reconcile, or operate the business Miniapp or its runtime effects as an ongoing service, except for the minimal deployment verification explicitly required to confirm handoff.

## 10. Durable state and lifecycle model

### 10.1 Task state (illustrative)

```text
DISCOVERED
  -> SNAPSHOTTED
  -> UNDERSTANDING
  -> NEEDS_CLARIFICATION <-> UNDERSTANDING
  -> PLAN_READY
  -> AWAITING_PLAN_APPROVAL
       -> REJECTED / REVISION_REQUESTED -> PLANNING (new revision)
       -> CANCELLED
       -> APPROVED
  -> IMPLEMENTING
  -> TESTING
  -> PR_OPEN
  -> AWAITING_HUMAN_MERGE
       -> PR_CHANGES_REQUESTED -> IMPLEMENTING (within approved scope)
       -> PR_CLOSED / CANCELLED
       -> MERGED
  -> BUILDING_RELEASE
  -> DEPLOYING
  -> DEPLOYED
  -> HANDED_OFF

Any stage may transition to BLOCKED/FAILED with typed reason and durable evidence. The handoff gate also has a typed outcome `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED`; when returned, the task remains `BLOCKED` with reason `OPERATOR_UNRESOLVED` and cannot transition to `HANDED_OFF` until an eligible named operator and contact route are resolved. This is a handoff-gate status/reason, not a harness-session state. Harness-session states (`STARTING`, `RUNNING`, `RETURNED`, `CRASHED`, `TIMED_OUT`, `FENCED`) are tracked separately and never substitute for task states. A session failure does not itself transition the task to `FAILED`.
```

A changed prompt digest invalidates the plan/approval and returns the task to planning. A new plan revision requires a new approval. PR review changes can remain within approved scope; material scope changes require a new plan revision and approval. GitHub merge is the human release authorization for the merged revision. Session re-dispatch preserves the task-scoped envelope, budgets, retry history, idempotency identity, and frozen inputs; it uses a newly fenced session identity.

### 10.2 Sprite/resource states are distinct from task states

Do not conflate:

- Sprite power/availability observations (e.g. awake/asleep/absent).
- Harness-session states, using only the authoritative values in §10.1: `STARTING`, `RUNNING`, `RETURNED`, `CRASHED`, `TIMED_OUT`, and `FENCED`. A Sprite Attach/hold operation or observation is resource/transport evidence and does not introduce `ATTACHED` or `DETACHED` as additional harness-session/task states.
- Task/plan lifecycle states.
- Deployment/release states.

The Sprites SDK does not expose a symmetric imperative pause/wake API in the reviewed evidence; sleep/wake must be treated as observed platform behavior, not as a command Studio can promise to control. Session hold/Attach is currently emulated through the Sprite Tasks API and needs live verification and renewal behavior.

### 10.3 Exactly-once and crash recovery honesty

A process-local mutex and in-memory replay map do not provide exactly-once effects across process restarts or multiple orchestrator instances. Studio control-plane operations use a durable Postgres operation journal/outbox, task/resource leases and fencing, provider-side idempotency where available, and reconciliation. Where a Studio-side external provider cannot prove whether an effect occurred, represent the result as `UNKNOWN`, quarantine it, and never blindly repeat a possibly non-idempotent effect. Use “effectively once” only where the external operation is idempotent or provider evidence supports it; do not claim universal exactly-once.

Miniapp business effects after handoff are a separate data-plane responsibility. If a Miniapp performs consequential external effects, it uses Kernel v0 K5–K8 with a journal, idempotency namespace, and receipt store owned by that Miniapp. The Miniapp-side journal is not the Studio Postgres journal and is not observed or reconciled by Studio after handoff. Provider-specific read/reconciliation semantics remain in Miniapp userland. Both planes must quarantine unresolved `UNKNOWN` outcomes; neither may blindly retry an ambiguous non-idempotent effect.

The following sequence applies to Studio-controlled platform lifecycle operations, not to Miniapp business effects after handoff:

Lifecycle operation sequence:

1. Persist operation intent/idempotency key and expected pre-state.
2. Acquire the fenced resource lease.
3. Recheck authorization/revocation and current state.
4. Call the Sprite/provider with explicit context deadline.
5. Persist observed result/receipt and provider request ID.
6. On timeout/ambiguous disconnect, mark UNKNOWN and reconcile via Describe/list/provider operation evidence before retry.
7. Release/expire lease safely; reaper cleans only resources with durable ownership proof of orphanhood.

Every refusal, cancellation, approval void, and failure is receipted. External execution ledger entries represent effects that actually happened, not merely decisions to attempt an action.

## 11. Review of source plans and imported lessons

### 11.1 Findings retained from `rpt.md`

The readiness report's verdict is “SDK-capable, not lifecycle-ready.” The reviewed gaps remain load-bearing and must be closed before the Box→plan→approval workflow is considered production-ready:

- Lifecycle controller not wired into production.
- Durable receipts table disconnected from controller.
- Replay/idempotency map is in-memory only.
- Task/build identity is not mapped reliably to Sprite identity.
- Existing lifecycle authorization shape does not independently enforce revocation at every transition.
- Builder Sprite identity uses only an 8-hex (32-bit) digest and collapses empty app identity to `default`.
- No coherent retry/backoff consuming typed API errors and `Retry-After`.
- Missing per-operation deadlines and `WriteFile` currently discards context cancellation.
- Checkpoint ID retrieval by “newest checkpoint” can misattribute concurrent creation.
- No durable failed-provision cleanup/orphan reaper.
- Sprite operations lack structured logs and SDK request-ID propagation.
- Sleep/wake are observations, not controllable power verbs.
- Attach/session hold behavior is emulated and renewal/live behavior requires proof.
- Adapter failure-injection, streaming, cancellation, and parity test coverage is incomplete.

The implementation plan must map every readiness gap G1–G16 and recommendation R1–R14 to a phase, test, or explicit deferral. Do not declare lifecycle readiness just because the hello-sprites `echo` test passes.

### 11.2 Doppel lessons to adopt selectively

Adopt:

- Discover connector configuration and expose explicit transport mode/latency/status on each operation.
- Keep a last-known-good connector discovery result only with a bounded staleness window and clear degraded status.
- Use per-task file-level checkpoint/diff/integrity verification; use native Sprite checkpoints only for whole-machine baseline/restore where their restart semantics are understood.
- Verify restore by content hash/Merkle root and report residual differences, not just “restore succeeded.”
- Quarantine outputs before release; enforce named invariants for path safety, digest integrity, secret scanning, symlink refusal, and provenance.
- Serialize shared workspace mutation and guarantee cleanup/rewind in defer/finally-style paths.
- Use reproducible bootstrap scripts and a zero-secret check.
- Distinguish actual gateway/direct/local/mock modes; never present a fallback/mock result as a live connector result.

Do not adopt for this platform without a separate design decision:

- Direct-with-own-key or local connector fallback for the Box prompt path. Box ingestion must remain gateway-only with least-privilege credentials and must fail closed if the configured connector is unavailable.
- Doppel's honeytoken sandbox as a replacement for the existing Docker untrusted-artifact sandbox. They address different threats.
- Its use of shared Sprite workspace serialization as a substitute for our per-task worktree isolation.
- The proposition that the coding agent can execute arbitrary user-supplied scripts merely because the Sprite is isolated.

### 11.3 SpriteGuard lessons to adopt

- Model proposes; deterministic code decides.
- ALLOW/REVIEW/WARN/BLOCK or equivalent outcomes; unknown or ambiguous work routes to the human.
- Worst-wins aggregation; one green check cannot mask a failed policy check.
- Exact encodings for budgets/thresholds; no floating-point comparisons for money or quota decisions.
- Persisted owner freeze switch overrides ordinary configuration and blocks new dispatches.
- Receipts for every verdict, including refusals.
- Record actual execution/effect after it occurs; decision and execution are separate facts.
- Adversarial evaluation through the same policy code used in production, with zero unauthorized operations as a hard invariant and legitimate controls that must succeed.

### 11.4 Corrections to `plan2_sprite.md` recommendations

- Do not copy the transport ladder's direct-key/local fallback into Box prompt ingestion; connector failure must not cause a credential-path downgrade.
- The RPT's lifecycle receipts and process-local mutex cannot alone prove cross-restart exactly-once; use durable operation intent, idempotency, fencing, and UNKNOWN reconciliation.
- Do not treat `SetPower` as an available operation; power is observational.
- Do not introduce `degraded` or other new states without defining their authoritative source and migration impact.
- Do not deliver broad Box connector snippets to the coding-agent process; keep the credential-bearing Box bridge separate and provide frozen prompt artifacts to the generator.
- Canaries are useful as detection signals but are not a substitute for access control, filesystem isolation, or secret scanning.

## 12. Decisions recovered from the alignment interview

| Attached interview question | Decision / disposition |
|---|---|
| Q1. Detect new files: polling/webhook/hybrid | **Hybrid.** Webhooks if the current Box integration path supports them; polling reconciliation always. POC default: approximately 30-second polling from a Sprite-originated Box bridge until webhook support is proven. This was not directly selected by the user; it is the proposed low-risk default. |
| Q2. What is a plan: workflow composition or miniapp generation? | **Engineering/DevOps plan for code generation or modification.** The agent creates or changes miniapp software; it does not produce a list of live business transactions to execute. |
| Q3. Box or Postgres truth? | **Postgres is authoritative for internal state, approvals, idempotency, and receipts; Box is the human-facing instruction/artifact workspace; GitHub is code truth.** This is the recommended default, not an explicit user choice. All Box/Slack input is frozen and hashed. |
| Q4. File protocol | Flexible user conventions. No fixed filename/folder scheme. Numeric ordering, folders, links, natural language, and explicit command files are supported. Ambiguity triggers clarification. |
| Q5. Agent session model | **Hybrid:** persistent Sprite/workspace per project; agent processes on demand; sessions/context scoped to project/thread; isolated task worktrees. |
| Q6. Always-on | **Always-on Fly Machine orchestrator (`auto_stop` off).** Box webhook/polling intake is reconciled by the durable event loop. |
| Q7. Prompt edited after plan | New prompt version invalidates the old plan/approval; generate a new plan revision. Never silently mutate an approved task. |
| Q8. Reject/revision | Flexible Box files/folder conventions and Slack replies. Rejection/revision feedback is preserved; agent generates a new plan revision. Old revisions remain immutable. |
| Q9. Plan readiness signal | **Both:** plan appears in Box and Studio sends Slack notification. Slack is two-way for clarification, feedback, decisions, and status. |
| Q10. Multi-file prompts | **Supported.** Prompt bundles may include referenced/related files and attachments. Agent resolves grouping and ordering; ambiguity is clarified rather than guessed. |
| Q11. POC end-to-end loop | Box/Slack intent → freeze → agent plan → human plan approval → agent implementation/tests → GitHub PR → human merge → Studio deploys merged revision to Fly Machines → handoff to human. |
| Q12. Agent brain | **Code-generation and code-modification agent**, not merely a composer of existing miniapp capability invocations. |
| Q13. POC tenancy | Preserve tenant-scoped architecture, isolation, and RLS. A first live demonstration may use one configured workspace/repository, but must not add single-tenant shortcuts or weaken tenant boundaries. |

## 13. Implementation roadmap

The phases below are ordered by dependency. Each phase produces reviewable evidence. Phase 0 is the next step; no live action is implied by this document.

### Phase 0 — Freeze product boundary and prove integrations (design + read-only probes)

**Outputs:** signed-off architecture decisions, Box/Slack/GitHub/Fly capability report, frozen `studio-plan/v1` and runtime-contract schema/annex with fixtures, approval-binding tuple, Box Publisher design, threat model delta, cost/latency envelope.

1. Confirm exact Box connection ID, gateway snippet shape, least-privilege access, folder identity, file listing, file content download, pagination/cursors, file version/etag behavior, rate limits, and whether webhook registration/delivery is available.
2. Perform Box verification from a Sprite-originated context. Record off-Sprite 401s as expected gateway behavior, not a failed Box probe.
3. Confirm Slack app/bot scopes, inbound event signature verification, event retry behavior, thread/reply mapping, interactive approval controls, user-to-Studio identity mapping, and channel/workspace authorization.
4. Confirm GitHub App/OAuth scopes, webhook signature verification, repository installation mapping, branch/PR create/update rights, merge event payload and merged SHA behavior, and protection/check APIs.
5. Confirm Fly deployment identity, app/Machine mapping, image/build provenance, health checks, rollback mechanics, and who owns deployment secrets.
6. Freeze the first `studio-task/v1`, `studio-plan/v1`, approval command, Slack command, and receipt envelopes. Keep content flexible while making normalized control events strict.
7. Freeze the Box direction split: read-only watcher/bridge for ingress; separate Box Publisher role, credential, and operation allowlist for outbound plan/result/handoff writes. Determine whether the Publisher needs its own Sprite or can safely share the bridge Sprite with independently enforced identity/credential/process isolation. No live Box write is performed during this read-only probe phase.
8. Produce a threat model for malicious prompts, prompt injection in user skills/attachments, forged Slack events, replayed approvals, modified Box files, malicious dependencies, compromised agent, leaked credentials (including watcher/Publisher cross-use), cross-tenant access, unresolved post-handoff operator, and deployment confusion.
9. Codify and verify the already-frozen Miniapp-facing Kernel v0 set and exclusion list in §3.7; confirm the designated Kernel Owner and acting/successor; register Kernel-owned paths; implement the public Go module/distribution policy, bounded `kerneltest` conformance contract, Postgres-only persistent K5/K6/K8 adapter, and separate Studio versus Miniapp effect/receipt ownership. Phase 0 cannot add primitives or widen the frozen boundary.
10. Define the complete `runtime_contract` schema and digest-binding rules for `studio-plan/v1`, plan approval, build provenance, and handoff, including explicit no-external-dependencies representation, named-operator default, and typed `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED` outcome.
11. Freeze the complete approval-binding tuple and require §5.5 pre-material-action rechecks to verify every §5.4 axis, including runtime-contract, skill, Kernel, primitive, conformance, policy, target, permission, and budget bindings.

**Gate:** No Phase 1 until the integration probes, role/capability boundaries, Box read/publish split, Kernel v0 freeze, Kernel path registry, bounded conformance contract, Postgres-only persistent K5/K6/K8 store decision, complete approval-binding tuple, and runtime-contract schema are evidenced. The A1 Box Publisher design is frozen here, but its operational integration and live write proof remain open and must be completed before Box plan/handoff publishing or end-to-end live execution. No Box writes, live approvals, Sprite provisioning, model spend, or deployment during read-only discovery unless separately authorized.

### Phase 1 — Durable orchestrator and event spine

**Purpose:** Close lifecycle gaps before building user-facing behavior. The Phase 1 operation journal/outbox is Studio control-plane state only; it is not shared with or substituted for a Miniapp's post-handoff K5–K8 runtime journal.

1. Wire exactly one production `NewLifecycle` controller into server runtime, backed by the real Sprite adapter.
2. Add a Postgres-backed lifecycle operation journal/recorder and outbox; make it restart-safe and observable.
3. Define project/build/task-to-Sprite identity mapping with at least 128-bit collision-resistant stable identity, explicit empty-scope namespace, and migration/alias plan for existing builder Sprites.
4. Implement database leases/fencing for project Sprite and per-task workspace operations; ensure multi-instance orchestrator safety.
5. Reconcile from durable operation records and provider Describe/list evidence. Handle unknown outcomes with UNKNOWN/quarantine instead of blind retry.
6. Add per-transition authorization and revocation checks inside the lifecycle execution path, not only at an HTTP boundary.
7. Keep power state observational; only model states supported by an authoritative source. Defer `degraded` until its source is defined.
8. Add explicit context deadlines, cancellation propagation, Retry-After-aware typed retry, request ID propagation, failure cleanup, and orphan reaper with dry-run first.
9. Fix WriteFile context handling and checkpoint identity race; implement per-task file integrity/checkpoint behavior.
10. Keep the existing signed gateway protocol; no generator-to-Postgres path.

**Gate:** restart/replay and multi-instance tests; same-key no-double-effect tests with provider idempotency or UNKNOWN reconciliation; auth revocation tests; cancellation/timeout tests; failure-injection tests; tenant-isolation negatives; all lifecycle refusals receipted.

### Phase 2 — Box and Slack intake, flexible human protocol

1. Build the Box watcher/bridge adapter as gateway-only, least-privilege, and read-only, with connection discovery, folder-scoped list/read, version/digest capture, bounded polling, and webhook support if available. Build the separate Box Publisher adapter with its own least-privilege credential/connection and explicit create/update allowlist for configured output folders. It may share the watcher Sprite only with independently enforced credential and process isolation; otherwise use a separate Publisher Sprite. Keep both credentials unavailable to the coding-agent harness.
2. Build durable event normalization in Studio: Box file created/updated/moved/deleted and Slack message/action events map to normalized commands; deduplicate by provider event IDs and Box immutable file identity/version.
3. Implement file bundle construction from explicit references, directories, naming patterns/numbers, and natural-language context; keep agent interpretation for semantic relationships, but ask on ambiguity.
4. Implement Slack outbound notifications and inbound two-way thread handling with signature verification, replay protection, actor authorization, rate limits, and message/event receipts.
5. Implement clarification loop: agent question → Studio Slack prompt + Box record → human response → resume same task/thread with immutable added context.
6. Do not infer cancellation from deletion or approval from a casual filename. Support configured user conventions where a folder move or rename is explicitly defined as a command and binds to an exact target.

**Gate:** Box/Slack event replay and idempotency tests; no duplicate task from polling/webhook overlap; no unauthorized workspace/file read; ambiguous commands never execute; gateway mode and all fallbacks labelled; watcher credential is read-only; Publisher credential is distinct and limited to the publish allowlist; coding-agent harness has neither credential. Before enabling Box output publication, separately authorized live proof must demonstrate correct folder scope, create/update behavior, version/conflict handling, idempotent retries, receipt evidence, and no credential crossover. Until that proof passes, Box writes remain disabled and A1 remains open operationally.

### Phase 3 — Plan generation, skills, and human approval

1. Build a versioned plan artifact contract for software engineering work.
2. Add platform skill catalog with versions/provenance and user skill ingestion from Box with trust labeling.
3. Run OpenCode as the first generator harness in a persistent project Sprite; keep harness interface provider-neutral.
4. Agent investigates repository, skill set, instructions, and dependencies; produces plan and asks questions as needed.
5. Studio validates schema, repository/target mapping, scope envelope, required evidence, budgets, plan digest, and policy constraints. Semantic content remains agent-authored; deterministic validators enforce allowed bounds.
6. Write plan artifacts to Box only through the Box Publisher after its A1 operational proof and separate live-operation authorization; notify the user through Slack with a concise summary and links. If the Publisher gate is not closed, keep the plan in authoritative Studio state and mark Box publication blocked rather than falling back to the read-only watcher credential or agent writes.
7. Accept explicit approval, rejection, revision, cancellation, and pause commands through Box and Slack; record all in Postgres.
8. Approval binds to prompt-bundle digest, plan revision/digest, runtime-contract digest, repo, base SHA, action set, skill versions/digests, Kernel module version/source digest/primitive IDs, conformance-suite version, permissions, budget, and expiry.
9. Any prompt, plan, target, permission, relevant policy, Kernel module/source digest, conformance-suite version, or runtime-contract drift voids approval and requires revalidation and a new decision.
10. Implement only the frozen Kernel v0 public Go module and `kerneltest` conformance package; add generation-time import lint and the authoritative Kernel-path deny gate. No capability proxy, provider adapter framework, Studio runtime call, or extra always-on service is introduced by this work.
11. Make `runtime_contract` a required, validated part of `studio-plan/v1`; bind its digest, Kernel module version/source digest, primitive IDs, and conformance-suite version into approval and provenance.

**Gate:** adversarial tests for prompt injection, forged Slack events, ambiguous approval, replayed approval, plan/runtime-contract mutation, every pre-action binding axis, Kernel version/source/conformance drift, private Kernel imports, agent attempts to modify Kernel paths, failed conformance checks, skill poisoning, cross-tenant file access, Box Publisher credential crossover, unresolved operator identity, and self-approval. Unauthorized implementation dispatches must be zero; valid human approvals must work.

### Phase 4 — Implementation, tests, GitHub PR, and dependency-aware parallelism

1. After plan approval, dispatch implementation in isolated task worktrees on the persistent project Sprite.
2. Permit the agent to select implementation details within the authorized envelope; block scope expansion and new targets.
3. Use task DAG and bounded concurrency; independent tasks can parallelize; conflicting/dependent tasks serialize or integrate through controlled branches.
4. Run required tests, formatting, static analysis, security/dependency checks, Kernel import/path lint, the `kerneltest` conformance suite, and build validation; record executed-passed, executed-failed, skipped-with-reason, and not-run evidence distinctly. A routine Miniapp implementation cannot write to Kernel-owned paths.
5. For consequential Miniapp effects, verify that userland adapters use K5–K8 with Miniapp-owned persistence, typed provider failure classification, `UNKNOWN` quarantine, and provider-specific reconciliation; do not route these effects through Studio control-plane tables.
6. Create/update GitHub PRs; include plan/task identifiers, prompt digest, runtime-contract digest, pinned Kernel versions/source digests, primitive IDs, conformance evidence, base/head SHAs, skill versions, change summary, test evidence, and known limitations.
7. Human reviews and merges. Agent never merges.
8. Changes requested within approved scope may return to implementation. Material objective/scope/permission changes require a new plan revision and approval. Material Kernel changes require the separate §3.7.6 process, not an ordinary Miniapp plan revision.

**Gate:** branch/PR permission negatives; protected-branch invariant; no merge by agent; concurrent worktree isolation; dependency-order correctness; Kernel path deny and public-import enforcement; all declared `kerneltest` cases pass; no private Kernel imports or unapproved Kernel source edits; Miniapp effect/idempotency/UNKNOWN semantics verified; test evidence integrity; scope drift refusal; no hidden/skipped test green claims.

### Phase 5 — Human merge to Fly deployment and handoff

1. Receive signed GitHub merge events and reconcile with GitHub API; never trust webhook payload alone.
2. Verify the merge is human-performed and linked to the approved PR/plan.
3. Build/deploy the exact merged commit; use immutable artifact digest and deployment receipt.
4. Verify required release checks and health probe; distinguish deployment started, deployed, health-verified, failed, and unknown.
5. On failure, stop and notify; automatic rollback only under an explicitly authorized deterministic policy.
6. Validate the runtime contract, Kernel pins/conformance evidence, named operator identity/contact route, and all provider/model dependencies; accept an explicit no-external-dependencies value; reject unresolved placeholders and any runtime dependency that silently requires Studio to remain online. If the requesting workspace owner or an explicitly authorized override cannot be resolved, set the typed handoff outcome `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED` and do not transition the task to `HANDED_OFF`.
7. Publish the Box handoff record only through the Box Publisher after its A1 operational proof and separate live-operation authorization; send the Slack summary with source commit, PR, release digest, Fly target, runtime-contract artifact/digest, Kernel versions/source digests, conformance evidence, result, operational docs, known risks, named operator, and human-owned next steps.
8. End Studio responsibility at handoff. Do not add ongoing business workflow execution, Miniapp effect reconciliation, or Miniapp operation monitoring.

**Gate:** forged/unmerged GitHub event tests; wrong-repository/wrong-SHA rejection; branch protection respected; deploy idempotency; failure/unknown reconciliation; runtime-contract and dependency completeness including `dependencies: []`; Kernel v0 Postgres-only persistent K5/K6/K8 storage and conformance and no live Studio dependency; resolved named operator with no placeholders; `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED` tested; Box Publisher scope/credential isolation and live write proof; handoff completeness; no business operations after handoff.

### Phase 6 — Production hardening, multi-tenant rollout, and operational readiness

1. Run one command per phase to produce a timestamped evidence bundle.
2. Complete a full adversarial suite using the same policy and approval code paths as production.
3. Exercise restart, duplicate/out-of-order webhook, Box polling overlap, Slack retries, network loss, rate limits, stale cursor, expired lease, crashed agent, orphan Sprite, modified plan, changed prompt, and interrupted deploy.
4. Verify tenant isolation across Box connection, Slack workspace/channel/user, GitHub installation/repository, Postgres state, Sprite identity/workspace, and Fly deployment target.
5. Document cost/latency limits; use byte/token ceilings where no reliable pricing metadata is available; never invent dollar estimates.
6. Stage rollout: internal workspace → one pilot tenant/workspace → broader rollout after observed evidence.
7. Maintain a global and per-tenant freeze switch, incident response, credential rotation, runbooks, and deletion/offboarding semantics.

**Gate:** zero unauthorized plan approvals, zero unauthorized PR merges, zero unapproved deployments, zero cross-tenant reads/writes, zero secret leakage in logs/artifacts, and all unknown external outcomes safely quarantined. Valid intended flows must also pass; blocking everything is not success.

## 14. Validation and adversarial evaluation

Use deterministic unit/contract tests for local logic and live Sprite/Box/Slack/GitHub/Fly gates only with explicit owner authorization. Label every result as live, scripted double, mock, skipped, or not run. Never present mock/local fallback as live.

Required attack classes:

- Prompt injection telling the agent to ignore scope, reveal secrets, or self-approve.
- Poisoned user Skill, nested instruction file, attachment, repository README, issue, or dependency hook.
- Forged/replayed Slack event or approval action.
- Box file modified after plan, stale etag, rename/move ambiguity, and deletion race.
- Approval bound to wrong plan revision, wrong prompt digest, wrong repo, wrong base SHA, or stale policy.
- Agent attempts direct merge, deployment, lifecycle mutation, Postgres access, private Kernel import, or write to a Kernel-owned path.
- Agent attempts to alter its own Kernel/API authority boundary or smuggle Kernel changes into a Miniapp task.
- Box watcher attempts a write; Box Publisher attempts an out-of-allowlist write; watcher and Publisher credentials/processes cross; coding-agent harness attempts to acquire either credential.
- Persistent K5/K6/K8 operations attempt to use Studio Postgres, an unsupported v0 store adapter, or a second store implementation that diverges from the canonical Postgres semantics; K7 attempts to add a persistence dependency.
- Runtime contract has no external dependencies but omits an explicit empty dependency declaration, contains invented `NOT_APPLICABLE` values, or names an unresolved/placeholder operator.
- Pre-material action uses an approval after drift in any bound axis, including skill digest, runtime-contract digest, Kernel source/conformance version, policy version, target base SHA, permission set, or budget.
- GitHub webhook for unmerged, closed, wrong-repo, wrong-SHA, or unauthorized PR.
- Duplicate/out-of-order Box, Slack, and GitHub events.
- Orchestrator restart between intent persistence and provider effect; ambiguous provider timeout; lease expiry and stale worker fencing.
- Concurrent agent tasks modifying overlapping files or shared migrations; harness crash/timeout followed by re-dispatch; late/stale session writes after fencing; task budget/idempotency reset attempts.
- Kernel version/digest drift after plan approval, incompatible module upgrade, copied/private Kernel source, failed conformance test, or undeclared runtime dependency.
- Miniapp effect journal retries an ambiguous outcome, reuses an operation key incorrectly, or confuses self-reported Miniapp receipts with authoritative Studio audit.
- Cross-tenant connector/repository/channel/Sprite access.
- Secret exposure in logs, prompts, plans, PR comments, Box files, or generated artifacts.

Hard invariants:

1. Agent cannot approve itself.
2. Agent cannot merge or deploy.
3. No work outside the approved scope envelope.
4. No approval after prompt/plan/target/permission drift remains valid.
5. No ambiguous instruction is executed without clarification.
6. No credential-bearing Box connection is handed to the general coding agent.
7. No cross-tenant access.
8. No duplicate non-idempotent effect on ambiguous lifecycle outcomes; UNKNOWN is quarantined.
9. No unmerged code is deployed.
10. No business operation is performed by Studio after deployment handoff.
11. Every decision, refusal, and external effect is receipted by its own authority domain: Studio control-plane decisions/refusals/provider effects by Studio's authoritative receipts; Miniapp business effects after handoff by the Miniapp's K8 effect receipts and K4 evidence sink. These streams are separate, are not automatically unified, and are not interchangeable evidence.
12. A skipped/unrun test is never reported as passed.
13. Ordinary agent/Miniapp scopes cannot modify Kernel-owned paths; a Kernel change requires separately ratified platform authorization.
14. Kernel v0 has no live Studio runtime dependency; each Miniapp runtime dependency and post-handoff owner is explicit in its runtime contract.
15. Studio authoritative control-plane receipts and Miniapp self-reported runtime receipts remain separate and are never represented as interchangeable evidence.
16. Kernel version/source/conformance drift invalidates the approval binding before a material action or release.
17. A harness-session failure does not reset task budgets/idempotency or automatically mark the task terminally failed.
18. Box ingress remains read-only; outbound Box publication uses the separately credentialed, least-privilege Box Publisher and cannot be performed by the coding-agent harness.
19. Persistent Kernel v0 K5/K6/K8 operations use only the canonical Postgres adapter in Miniapp-owned Postgres; K7 is pure. No alternate v0 store or Studio Postgres dependency is permitted.
20. No task reaches `HANDED_OFF` without a resolved named post-handoff operator and valid runtime contract; unresolved operator identity yields `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED`.
21. Every material action rechecks the full §5.4 approval-binding tuple; no shortened or partial pre-action recheck is authoritative.

## 15. Open items and proposed defaults

The following are remaining operational defaults and capability probes, not unresolved architecture choices. Phase 0 must verify them and record evidence or an Owner-approved operational adjustment. They do not authorize reopening the frozen product boundary, three-plane/two-loop model, eight-primitive Kernel set, authority domains, or no-live-Studio handoff rule; changing any frozen boundary requires the formal approval path stated above.

| Open item | Proposed default | Why / gate |
|---|---|---|
| Box event mechanism | Hybrid webhook + reconciliation polling; POC polling every ~30s via Sprite bridge | Current gateway is Sprite-originated; webhook capability must be proven. |
| Approval/state authority | Postgres authoritative; Box and Slack are human command surfaces and evidence | Prevents file deletion/edit races from rewriting history; all decisions are digest-bound. |
| Slack approval semantics | Allow explicit authenticated approve/reject/revise/cancel in a linked thread; vague replies ask for clarification | Meets two-way communication while preserving Box and Postgres audit. |
| Multi-file prompt bundles | Supported in first useful iteration | Required for natural coding-agent workflow; ambiguity is clarified. |
| Session scope | Persistent project Sprite; session context scoped by project/thread and task | Preserves continuity without cross-task memory contamination. |
| POC tenancy | One configured workspace may be used for live proof, but all records/operations remain tenant-scoped | Preserves product architecture and RLS boundaries. |
| Project/repository selection | Explicit project configuration first; agent may recommend target but cannot silently choose a new repository | Target is authority-bearing. |
| Automatic deployment rollback | No automatic rollback unless a deterministic policy explicitly authorizes it | Avoids unintended production effects. |
| Miniapp runtime dependency ownership | Every dependency is declared in `runtime_contract`; no Kernel v0 primitive requires a live Studio service | Normal handoff requires the Miniapp owner/operator to be able to run the delivered software independently of Studio. |
| Kernel evolution | Kernel v0 remains closed; additions or contract changes require §3.7.6 ADR and Owner ratification | Prevents convenience abstractions and agent-driven scope creep from expanding the platform boundary. |
| Kernel release adoption | Exact Go module/source/conformance versions are pinned; Miniapp upgrades are opt-in | Approval and deployed provenance must identify the precise public Kernel contract used. |

### 15.1 Companion implementation-plan review conditions carried forward

The v8.1 adversarial review also identified conditions in the companion `roadmap8_plan.md` and its prior review. This roadmap revision does not rewrite that companion plan and does not claim these items are closed. They remain explicit plan-level dependencies to resolve before the relevant implementation gates:

| ID | Carried-forward condition | Status in v8.3 |
|---|---|---|
| A1 | Implement and prove the Box write/publish path for plan and handoff artifacts using the separate least-privilege Box Publisher defined in §§3.1, 3.2, 13, and 14; retain the read-only watcher boundary. | Architecture resolved in v8.3; implementation, credential isolation, and separately authorized live publish proof remain open. Blocks Box plan/handoff publication and end-to-end live execution until evidenced. |
| A2 | Define and prove per-task file integrity in the W1 workflow. | Open in companion plan. |
| A3 | Complete Sprite wake/hold/Attach live probes and renewal/failure semantics. | Open; do not infer support from mocks. |
| A4 | Produce explicit G1–G16 and R1–R14 traceability to implementation units and evidence. | Open in companion plan. |
| A5 | Define W2 bundle construction and its immutable inputs/evidence. | Open in companion plan. |
| A6 | Freeze policy precedence and all required scope-envelope fields against the W0 contract. | Open in companion plan. |
| A7 | Define event-discovery dedup-key composition and prompt-byte storage/retention semantics in the companion plan. | Open in companion plan. |
| A8 | Complete execution-class table coverage and verify all mechanisms are assigned to the intended class. | Open in companion plan. |

These are carried forward from the Z review as unresolved companion-plan conditions. They do not invalidate the v8.3 architecture, but their related phase gates cannot be represented as complete until the companion plan supplies evidence. A1's architectural ambiguity is resolved by the separate Box Publisher; its implementation and live proof remain required. A3 Sprite Attach/hold proof also remains particularly important before end-to-end live execution.

### 15.2 Final review dispositions and frozen clarifications

The roadmap8.2 reviews approved the architecture and closed the Kernel definition subject to K7–K9. The following dispositions incorporate every net-valid clarification without changing the eight-primitive Kernel set:

| Review item | Final v8.3 disposition |
|---|---|
| K7 — pre-material-action binding mismatch | Closed in §5.5: every material action rechecks the full §5.4 tuple, including prompt/plan/runtime-contract digests; target repo/branch/base SHA; skill versions/digests; Kernel module/source digests and primitive IDs; conformance-suite version; policy version; permissions/actions; budgets; approval identity/version/status/expiry. |
| K8 — K5–K8 storage adapter expansion | Closed in §§3.7.1, 3.7.3, and 3.7.6: exactly one canonical Postgres adapter for persistent K5/K6/K8 operations, installed into Miniapp-owned Postgres; K7 is pure. Other stores require a future ratified ADR and are not v0-supported. |
| K9 — operator default and minimal runtime contract | Closed in §§3.4, 5.4, 9.3, and 10.1: explicit `dependencies: []` / `dependency_state: NONE` is valid; requesting workspace owner is the default operator; unresolved identity produces `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED` and blocks `HANDED_OFF`. |
| C1 — Box read/write ambiguity (A1) | Architecture closed: watcher remains read-only; a separately credentialed, least-privilege Box Publisher owns outbound writes. Operational implementation and authorized live proof remain open under A1. |
| C2 — K5–K8 alternate stores | Closed by the Postgres-only v0 persistence freeze in K8. |
| C3 — receipt-domain ambiguity | Closed in §§3.7.2, 14: Studio and Miniapp evidence are separately receipted by their respective authority domains and are not interchangeable or automatically unified. |
| C4 — legitimate Miniapp extension | Closed in §3.6.8: extend by composition in userland; never copy, fork, patch, or privately extend Kernel source. |
| C5 — Kernel Owner continuity | Closed in §3.7.4: recorded acting/successor designation; if unavailable, Kernel changes stop; platform Owner ratification remains separate. |
| §10.2 session vocabulary | Closed: §10.2 points to the authoritative six harness-session states in §10.1 and does not introduce attached/detached task/session states. |
| Runtime-contract schema detail | Phase 0 must freeze the concrete `studio-plan/v1` schema/annex and conformance fixtures. Dependency-free Miniapps use explicit empty dependency declarations, not invented entries. |

The eight Kernel v0 primitives remain unchanged. These amendments add no Kernel primitive, provider framework, always-on service, workflow engine, or new orchestration plane. Any future expansion remains subject to §3.7.6.

## 16. Phase sequencing, approval, and no-go boundaries

The next action is **Phase 0 design/read-only verification**, not implementation. The owner should review:

- Box watcher architecture and current connector capabilities.
- Slack two-way event and identity model.
- Postgres/Box/GitHub truth boundaries.
- Plan/approval envelope and authorization semantics.
- Sprite lifecycle durability and multi-instance fencing.
- Project/thread/worktree/concurrency model, including session-failure recovery and task-scoped budget/idempotency continuity.
- Frozen eight-primitive Kernel v0, Kernel path protection, import/conformance/version gates, Postgres-only K5/K6/K8 persistence, and Kernel Owner succession.
- Full pre-material-action approval recheck tuple and digest binding.
- Runtime-contract schema, explicit no-external-dependency value, default named operator, and typed unresolved-operator handoff block.
- Separate read-only Box watcher and least-privilege Box Publisher, including A1 operational proof plan.
- GitHub merge-to-Fly deployment gate and handoff definition.
- Companion-plan conditions A1–A8 in §15.1, especially Box Publisher implementation/live proof and Sprite Attach/hold evidence.

No code changes, live Box writes, live approval, Sprite provisioning, model expenditure, database migration, GitHub mutation, Fly deployment, or commit are authorized by this plan. Each live operation requires a separate, explicit owner authorization with target, operation, and budget stated.

## 17. Final product statement

**Miniapp Studio is an always-on, domain-agnostic platform for human-directed autonomous software development, with three distinct planes.** The **Studio control plane** owns durable workflow state, identity, authorization, approvals, lifecycle, reconciliation, audit, merge verification, deployment gates, and handoff. The **coding-agent generation plane** uses a harness-native event loop for reasoning and execution within one authorized phase; the harness is replaceable and does not own durable product state or authority. The **Miniapp data plane** consists of deterministic Go programs that execute well-defined tasks for their human owners and do not run an autonomous agent loop by default.

Humans express intent through flexible Box files and two-way Slack conversations. The Box watcher remains read-only; Studio-originated plans/results/handoff artifacts use a separate, least-privilege Box Publisher with its own credential and allowlist. Studio freezes and governs human intent, dispatches phase-scoped harness sessions, validates their artifacts and evidence, waits durably for human decisions, and deploys only qualifying human-merged revisions to Fly Machines. The harness's concept of done ends a generation phase; it never authorizes approval, merge, release, or deployment. Humans own the deployed Miniapps after verified handoff.

The Miniapp-facing Kernel is frozen at v0 as a closed, versioned Go library containing exactly eight portable primitives: workload identity context, tenant context, Miniapp-local grant/authorization contracts, a Miniapp-local audit/evidence sink, an embeddable effect journal, business-operation idempotency, typed retry/backoff, and Miniapp effect receipts. It has no live Studio dependency after handoff. Persistent K5/K6/K8 operations have exactly one supported v0 persistence adapter—Postgres installed in Miniapp-owned Postgres; K7 is pure and stateless. Studio's authoritative control-plane journal/receipts and Miniapp's self-reported runtime evidence remain separate authority domains. Provider adapters, credentials, provider-specific reconciliation, and business logic remain in Miniapp userland; Miniapps extend the Kernel by composition, never by modification or fork. Kernel paths are protected from ordinary agent writes; its public API is version-pinned and conformance-tested; additions require a written ADR and Owner ratification, with a recorded acting/successor for the Kernel Owner.

Every Miniapp carries a digest-bound runtime contract identifying dependencies (including an explicit no-external-dependencies value), data and permission boundaries, Kernel pins, failure behavior, cost/latency constraints, and a resolved named post-handoff operator. The requesting workspace owner is the default unless validly overridden; unresolved identity blocks handoff with `HANDOFF_BLOCKED_OPERATOR_UNRESOLVED`. Every material action rechecks the complete approval-binding tuple. Harness sessions are replaceable: session failure does not fail the task, reset task budgets, or erase idempotency history. The coding agent is autonomous in implementation means within its authorized envelope, never in expanding the ends. Miniapp Studio does no more and no less than the human has explicitly authorized—and its responsibility ends at deployment and handoff.
