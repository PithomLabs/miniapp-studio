# Miniapp Studio — Ultimate Roadmap v2.1

| Field | Value |
|---|---|
| Document ID | `miniapp-studio-ultimate-roadmap` |
| Version | **2.0** |
| Date | 2026-12-01 |
| Status | Consolidated roadmap draft for Project Owner review |
| Supersedes | `plans/miniapp-studio-ultimate-roadmap.md` (v1; retained as historical record) |
| Baseline repository | `PithomLabs/miniapp-studio`, `main`, commit `8df9d325a4082a21f4b2f741c644d3d9910ebcad` (`prompt52`) |
| Primary inputs | Ultimate Roadmap v1; `plans/roadmap8.md`; `plans/roadmap8_plan.md`; `plans/roadmap8_review_consolidated.md`; owner-provided `roadmap8_review_consolidated_plan(1).md`; Prompt 52 credential work and adversarial review; owner decisions recorded in prior discussions |
| Authority | Newer explicit Project Owner decisions supersede older documents. This roadmap consolidates direction; it does not silently authorize gated implementation or external operations. |

> **Versioning rule:** This is a new immutable version. Do not overwrite v1. Every future plan, roadmap, implementation plan, or design plan in Markdown must have an explicit version in its filename and metadata. See §16.

---

## 0. How to read v2

This document is the umbrella product and engineering roadmap for Miniapp Studio. It reconciles the prior Ultimate Roadmap with the newer Box-driven software-factory roadmap and the attached approved-amendments plan.

It distinguishes four things that must not be conflated:

1. **Product direction:** the enduring product boundary, shared platform, and two separate user experiences.
2. **Delivery roadmaps:** Roadmap A (Engineering Studio, B0–B5), Roadmap B (Automation Operations Studio, R0–R8), and the Roadmap8 work units (W0–W6) that describe the Box/Slack-driven software-factory delivery sequence.
3. **Engineering foundations:** the shared identity, tenancy, authorization, persistence, credentials, execution, evidence, and release capabilities that both experiences consume.
4. **Authorization and evidence:** what is owner-decided, what is implemented, what is merely designed, and what remains gated.

Roadmap A and Roadmap B are distinct experiences over one shared platform. W0–W6 is a delivery workstream, not a replacement numbering system for B0–B5 or R0–R8. The RT runtime-framework track and the 0–9 engineering lifecycle remain dependency tracks; they do not renumber either UI roadmap.

A plan's existence, review approval, or a green local test does not by itself authorize a live operation. Explicit owner authorization and the plan's own gates still apply.

---

## 1. Executive direction

Miniapp Studio is a **multi-tenant software factory and development control plane**. It receives human intent, helps turn that intent into an engineering plan, governs implementation within an approved scope, verifies code through GitHub, deploys the exact human-merged revision, verifies the deployment, and hands the delivered application to its human owner.

Its responsibility for a generated Miniapp ends at verified deployment and human handoff, apart from the bounded checks needed to establish that handoff. Miniapp Studio is not the continuing operator of the customer's business application and does not run the customer's post-handoff business transactions.

The platform has two coordinated product experiences:

- **Roadmap A — Engineering Studio / Focus Console:** the developer and engineering lifecycle, B0–B5.
- **Roadmap B — Automation Operations Studio:** the operations, QA, management, and administration experience, R0–R8. Its experience is design-only until separately authorized; it does not create a second backend or bypass the shared platform contracts.

The shared platform provides tenant-aware identity, delegation, policy, approvals, durable state, task execution, connectors, evidence, audit, environments, release controls, and integration adapters. It is implemented once and consumed by both experiences. Development tracking remains file-first: versioned card/plan files are the durable task intent, while any GitHub Project board is a mirrored planning surface. The default is one active implementation card at a time unless dependencies and isolation justify bounded parallel work.

### Non-negotiable product boundary

- Humans define the outcome and authorize the scope.
- The coding agent determines how to implement the approved engineering objective.
- Studio enforces identity, policy, scope, lifecycle, and evidence.
- GitHub is the source of truth for code, branches, commits, PR review, and merge.
- A human merges protected code.
- Studio deploys only the verified human-merged revision.
- Fly Machines receive the delivered application.
- Humans/customers operate the application after handoff.

The phrase “automation operations” in Roadmap B must not be interpreted as granting Studio responsibility for ongoing business operations of customer Miniapps after handoff.

---

## 2. Product model and architecture boundaries

### 2.1 The three planes

**Control plane — Studio**

Owns user and tenant context, conversations, tasks, plans, approvals, scope envelopes, workflow state, leases, policy decisions, artifacts, receipts, audit, integration configuration, deployment authorization, and handoff records. It is the authority-bearing system.

**Generation and engineering plane — agents and isolated workspaces**

Coding agents investigate repositories, prepare plans, implement approved work, test, and open PRs. They execute in appropriately isolated local or Fly Sprite workspaces. They are not authorities: an agent recommendation is not an approval, a skill is not a permission, and a successful tool call is not proof that a lifecycle transition was authorized.

**Delivered application plane — customer-owned Miniapp**

The generated Miniapp is built in Go using the Miniapp framework and runs through the Miniapp runtime. It is deployed to the authorized target, then handed over. Its continuing business operation belongs to the human/customer and their chosen operating environment.

### 2.2 Two experiences, one platform

| Concern | Roadmap A — Engineering Studio | Roadmap B — Automation Operations Studio | Shared platform rule |
|---|---|---|---|
| Primary users | Developers, engineering leads, project owners | Operations, QA, managers, tenant/org admins | Role- and tenant-scoped authorization |
| Primary job | Create, validate, review, deploy, and hand off software | Understand and govern automation/operations lifecycle information | One domain model and policy system |
| UI | Focus Console and engineering lifecycle scenes | Separate information architecture and role-specific workspaces | Shared design primitives and terminology where useful |
| Backend | Shared control-plane services | Same services; no duplicate backend | One authoritative service layer |
| Status | B0–B5 are the canonical engineering milestones | R0–R8 is a design roadmap; implementation is not authorized by this document | Explicit maturity labels; no fictitious functionality |

Roadmap B must not be implemented as a parallel application with duplicate tenancy, identity, authorization, audit, workflow, or release logic. The final frontend topology (one frontend with separate workspaces versus distinct frontends) remains an evidence-backed ADR; it does not change the shared-backend rule.

### 2.3 Exclusive Miniapp application contract

- Go is the exclusive implementation language for generated Miniapp applications.
- Miniapp is the exclusive application framework.
- The Miniapp framework/runtime is the exclusive execution model for generated Miniapps.
- Framework contracts and application requirements govern the generated application's executable behavior.
- Infrastructure, Gateway, Studio, agent harnesses, and development tooling may use other technologies where justified; that does not create an alternative Miniapp language or runtime.

This application contract is separate from MiniappSpec v4. MiniappSpec is not the application's architecture or execution specification (§4.1).

### 2.4 RPA framework and post-handoff ownership

The Go/Miniapp framework remains the application framework for implementing agent-invokable, API-centric business-process automation. It provides the consistent task structure and execution contracts behind Miniapps. The platform's A–D execution discipline, effect safety, idempotency, approvals, reconciliation, and tenant boundaries must be enforced by framework/control-plane machinery rather than copied into each task.

The distinction is ownership, not whether the generated app can automate business processes: the generated Miniapp may perform the customer's business automation after handoff, but it runs under the customer's chosen runtime/operating ownership. Miniapp Studio creates, verifies, deploys, and hands it over; Studio does not become the continuing business-process operator. Roadmap B's operations-facing experience must respect that boundary.

The current scope is API-centric automation through SaaS/custom APIs, capability boundaries, and durable workflows. Classic UI-RPA (browser automation/screen scraping) remains deferred and requires a separate capability and security ADR; it must not be smuggled into the Miniapp execution model.

### 2.5 UI maturity must be honest

Roadmap A's UI must represent all B0–B5 milestones, including planned and incomplete areas. Each surface must distinguish at least: **Functional**, **Partial**, **Planned**, **Not connected**, and **Blocked**. Example fixtures must be labeled as examples. A screen, button, or status badge must not imply that an unsupported backend operation exists. No fabricated activity, history, successful deployment, or test result is permitted.

---

## 3. Governing decisions and invariants

The following decisions are treated as binding unless a newer explicit owner decision changes them. Older documents that conflict must be revised in a new version; they must not silently override this section.

| Area | Canonical decision |
|---|---|
| Product boundary | Studio is a software factory/control plane through verified deployment and handoff; no post-handoff customer business operations. |
| Product experiences | Roadmap A B0–B5 and Roadmap B R0–R8 are separate UI experiences on one shared platform. Roadmap B remains design-only until separately authorized. |
| Application framework | Go + Miniapp framework/runtime are exclusive for generated Miniapps. |
| MiniappSpec | v4 is a user-intent conversation record only; it is not an application descriptor, manifest, permission model, or authority record. |
| Execution categories | A/B/C/D classification belongs to the applicable task/policy records. Do not put the classification into MiniappSpec v4 or invent a replacement manifest. |
| Framework contracts | Existing external framework contract types such as `contract.ClassA` / `contract.ClassD` are distinct from the MiniappSpec taxonomy decision; do not remove or rename them merely because execution classification moves to task/policy records. |
| PostgreSQL | Neon is the mandatory PostgreSQL provider across environments. PostgreSQL 18 is the current owner-selected major-version baseline. |
| TLS | Database connections require `sslmode=verify-full`; weaker modes and unknown/private/loopback endpoints are refused before dialing under the approved endpoint policy. |
| Go toolchain | Go 1.27 baseline; pin the exact patch/toolchain in repository configuration and CI. |
| Fly placement | Sprites are isolated agent/development/CI workspaces. Machines host Studio services, workers, and authorized delivered applications. They are not interchangeable. |
| Human review | Agents may work within approved scope and open PRs; agents do not self-approve or merge protected branches. A human merges. |
| Durable authority | Studio's Neon-backed records are authoritative for identity, task scope, policy, approval, lifecycle, and evidence. Box and Slack are human interaction surfaces, not authority stores. |
| Skills | Agent Skills can guide reasoning but cannot grant permissions, expand scope, or override platform policy. |
| Taskfile-first DX | Every CLI procedure a human must run is implemented as a repository-owned script and exposed through a Taskfile target. No hand-typed multi-command runbooks as the normal path. |
| Build hygiene | Main-package builds and cross-compiles must write to `/tmp` or another disposable path, never to a repository-root executable. |
| Plan versioning | Every Markdown plan is versioned and immutable after publication/review; changes create a new versioned file (§16). |

### 3.1 Supersessions

The following older assumptions are superseded:

1. “MiniappSpec is the canonical application specification” is superseded by the v4 user-intent-only decision.
2. “Every MiniappSpec or manifest declares class A–D” is superseded by the decision to store execution classification in task/policy records. Do not create another manifest to replace it.
3. PostgreSQL 19 references in earlier roadmap text are superseded by the owner-selected PostgreSQL 18 baseline. Neon remains mandatory; this is not permission to self-host PostgreSQL 18.
4. Any description implying that Studio operates customer business transactions after deployment is superseded by the software-factory handoff boundary.
5. Any claim that Roadmap B is already implemented is false; it is a design-only roadmap until separate authorization.
6. The Roadmap8 consolidated review supersedes conflicting details in the original Roadmap8 implementation plan; its amendments are carried in §8 and in the attached delta plan.

---

## 4. Intent, plans, execution policy, and authority records

These are separate records with separate responsibilities. Do not collapse them into one specification object.

### 4.1 MiniappSpec v4 — user-intent record only

**Purpose:** preserve what humans discussed with the coding agent so that human intent can be traced to its source. Nothing more.

Canonical minimal shape:

```json
{
  "schemaVersion": "miniappspec/v4",
  "messages": [
    {
      "messageId": "...",
      "conversationId": "...",
      "speaker": "human | agent",
      "actorId": "...",
      "createdAt": "...",
      "content": "..."
    }
  ]
}
```

The exact identifiers and timestamps must be sourced from the authoritative conversation system; they must never be invented or guessed. The schema is flat and deliberately simple.

Rules:

- Preserve original human requests, clarifications, constraints, preferences, and decisions.
- Preserve agent messages only as clearly distinguished conversational context; agent content is not human intent.
- Never infer human intent from agent summaries, generated plans, code, or artifacts.
- An agent interpretation becomes accepted intent only when a human explicitly confirms it.
- A human saying “approved” in conversation is not the Studio's formal approval record.
- Redact secrets before persistence. If redaction could alter meaning, flag it for human review.
- Do not persist hidden reasoning, internal prompts, tool output, or secrets as conversation intent.
- A MiniappSpec digest identifies the exact intent snapshot. It does not grant authority or authorize a task, effect, deployment, or release.

MiniappSpec v4 must not contain application identity/configuration, API definitions, OpenAPI pointers, data models, UI definitions, business rules, workflows, capabilities, execution categories, permissions, policies, tenant identity, approvals, deployment settings, or runtime behavior. Those belong in the relevant Studio or framework records.

The owner-approved v4 direction supersedes v1/v2/v3 as the target contract. The v3 artifact is documentation-only and must be annotated as superseded; it is not a v3 code migration target. Existing v1 data must remain recoverable. A v1-to-v4 transition must not silently discard non-empty sections or manufacture provenance. Preserve legacy bytes and enumerate any retired sections before cutover. The migration target is v1-to-v4, not v1-to-v3-to-v4.

Digest/identity separation is mandatory during transition: the MiniappSpec v4 digest identifies the exact conversation/intent snapshot; Studio task and approval records identify the authorized task/scope and its plan revision; the release record binds the approved executable artifact digest. Preserve the owner-decided dual-pin transition and identity separation exactly as specified by the approved v4 implementation plan. Do not cross-use an intent digest as task authority or use a task digest as an executable artifact identity.

The existing external framework `contract.MiniappManifest` remains separate from MiniappSpec v4. Do not merge it into the intent record or delete it merely because MiniappSpec v4 is minimal. Likewise, framework types such as `contract.ClassA` and `contract.ClassD` are separate framework API types, not MiniappSpec execution-class fields.

The v4 plan must preserve the frozen R0/S1 contracts and their dependency boundaries. Any proposed change to a frozen contract requires a separate explicit owner decision; the MiniappSpec migration must not introduce an accidental dependency from frozen contracts back into `spec/`.

**Implementation state:** v4 is an owner-locked design direction, but this roadmap does not grant an implementation GO. The v4 migration plan and repository consumers must be handled under their own approved, versioned implementation plan. The current `AGENTS_GUIDELINES.md §2.3` still contains the old “canonical application specification” wording and is therefore a known documentation contradiction requiring a separate authorized documentation change.

### 4.2 W0P — MiniappSpec planning metadata is deferred

The Roadmap8 proposal to add a `Planning` section to MiniappSpec (W0P) is deferred by the consolidated review. Prompt, plan, task, generator, skill, and bundle provenance belongs in Studio's durable Postgres records and content-addressed artifacts, with GitHub and deployment receipts preserving the delivery trail.

This deferral does not cancel the v4 user-intent record. It means no planning metadata, plan pointers, skill registries, execution state, or approval authority are added to MiniappSpec. Any future proposal to revive W0P must identify a concrete external consumer and provide hash, validation, approval-compatibility, and migration analysis in a new versioned design plan.

### 4.3 Task, policy, approval, and release records

- Task records own the approved engineering objective, repository/base SHA, work unit, execution class where applicable, allowed actions, and lifecycle state.
- Policy records own platform invariants and persistent business/user policy. A task may tighten policy but never weaken it.
- Approval records are durable Studio authority records, bound to the exact target, task/scope, bundle digest, plan revision, and relevant policy version.
- Artifact records own immutable source/build/output identities and digests.
- Release/deployment records bind the approved artifact to the exact human-merged commit and target environment.
- Receipts record actual executed effects after the effect; refusals, cancellations, and voids are also auditable events. Do not claim an effect occurred because an agent proposed or attempted it.

### 4.4 Execution classes A–D

Execution class is assigned to the relevant task/tool operation in task/policy records, not to MiniappSpec or a new universal manifest. Classifications are per operation, not a label for an entire Miniapp.

| Class | Shape | Failure/recovery contract | Candidate substrate |
|---|---|---|---|
| A | One synchronous request/transaction | Retry the whole request only when idempotent; ambiguous external effect becomes UNKNOWN | Go handler + Neon transaction |
| B | One independently retryable background unit | Retry from the beginning; transactional enqueue; explicit terminal/dead-letter state | River backed by Neon |
| C | Bounded batch with record-level progress | Resume without replaying completed records; per-record idempotency and explicit partial-failure policy | River + durable progress; DBOS only if an ADR proves it is needed |
| D | Durable workflow that survives process replacement, waits, approvals, or multi-step external events | Checkpoint/replay, durable waits, idempotent effects, crash-at-transition recovery, version strategy | Postgres-native durable spine by default; DBOS only after ADR-001 gates |

Class, compute placement, and trust mode remain independent dimensions: **execution class × placement (local/Sprite/Machine/hybrid) × trust mode (dry-run/confirm/autonomous)**. The selected classification and rationale must be recorded in the task/policy record. Do not infer permissions from class or placement.

The framework types/interfaces named `contract.ClassA`, `contract.ClassD`, and related framework contracts are a separate type-system/API concern. Preserve them unless a separate architecture decision demonstrates a required change.

---

## 5. Shared platform foundation

### 5.1 Tenancy and delegation

Canonical conceptual hierarchy:

- **Organization:** company, agency, or account owner; top-level administration and commercial relationship.
- **Tenant scope:** security and data-ownership boundary. A department or client business is a tenant scope.
- **Workspace:** collaboration/project area inside a tenant scope; a workspace is not itself a tenant.
- **Membership and role:** explicit user or agent relationship to organization and/or tenant scope.
- **Delegation:** explicit, scoped, expiring, revocable, auditable authority across organizations. An agency operator must never receive ambient access to every client.

Consequences:

- Tenant context comes from authenticated control-plane identity and authorization, never from MiniappSpec or untrusted task content.
- Every tenant-owned task, artifact, connector, credential, run, log, approval, and receipt is tenant-scoped.
- RLS and fail-closed tenant context enforce isolation. Cross-tenant access must be tested negatively.
- Shared templates carry no tenant data or credentials.
- Neon project/branch topology by tenant tier remains an ADR decision; do not silently assume shared or dedicated topology.

### 5.2 Shared domain services

The shared platform owns identity and membership, delegation, tenant context, conversations/messages, task records, plans and revisions, scope envelopes, approvals, policy evaluation, agent dispatch, durable workflow state, event intake, artifacts and content-addressed storage, effect/operation journals, connector credential brokering, receipts/audit, environment inventory, deployment authorization, and handoff records.

Roadmap A and Roadmap B consume these services through authorized APIs. They do not create duplicate sources of truth.

### 5.3 Infrastructure roles

| Infrastructure | Canonical role | Boundary |
|---|---|---|
| Neon PostgreSQL | Mandatory durable control-plane database, task/workflow state, policy, approvals, audit, and environment-specific application databases where applicable | PostgreSQL is Neon-only; PostgreSQL 18 baseline; verify-full TLS |
| Fly Machines | Hosted Studio services, orchestrator, workers, and authorized delivered application runtimes | Long-running service/application placement; not an untrusted coding sandbox |
| Fly Sprites | Isolated agent, development, CI, and dedicated connector-bridge execution | Treat as untrusted execution boundaries; no broad production connector secrets |
| GitHub | Source code, branches, commits, PRs, reviews, human merge, CI checks | Human merge boundary; Studio verifies exact merge lineage |
| Box | Primary human file workspace for prompts, plans, and handoff artifacts | Flexible presentation/workspace, not authority database; connector access gateway-only and least privilege |
| Slack | Two-way communication: notification, clarification, approval/rejection/revision/cancel/status | Authenticated commands normalized into Studio records; messages alone do not mutate authority |
| OpenCode | Initial coding-agent harness | Agent-provider abstraction only when justified; no agent grants itself authority |

### 5.4 Neon and database doctrine

- Neon is mandatory for PostgreSQL in local development, Sprite development, CI, PR previews, staging, production, and authorized application environments.
- PostgreSQL 18 is the owner-selected major-version baseline. Verify the actual Neon project/branch version before using it; never silently fall back to another major.
- No self-hosted PostgreSQL, Docker PostgreSQL, Testcontainers PostgreSQL, or PostgreSQL inside a Sprite/Machine.
- Environment isolation is achieved through Neon projects/branches and credentials, not by weakening the provider rule.
- Every database connection uses `sslmode=verify-full` and the approved code-pinned TLS verification path. Weaker TLS modes, endpoint mismatches, loopback/private endpoints, and unrecognized hosts are refused before dialing.
- Separate production and non-production Neon projects remain the baseline. Branches isolate developer, agent, CI, PR, and staging work. Exact tenant topology remains an ADR.
- Migrations must be bounded end-to-end, use context deadlines, preserve dirty-state protocol, refuse unsafe retries, and report uncertainty explicitly.

### 5.5 Fly placement

- The always-on Studio orchestrator runs on a managed Fly Machine and owns durable scheduling, cursors, leases, deduplication, retries, and reconciliation.
- The coding-agent project workspace uses a persistent Sprite with task-isolated worktrees and thread-scoped sessions, subject to bounded concurrency and single-writer rules.
- The Box intake Bridge is separate from the coding-agent workspace and uses a dedicated least-privilege identity/Sprite per tenant/workspace or Box-connection security boundary. It is not one broad cross-tenant bridge and not one bridge per task.
- CI uses isolated CI Sprites. Application Preview and authorized app runtimes use Fly Machines according to the environment contract.
- Sprites and Machines are not interchangeable; Workspace Preview is not Application Preview.

---

## 6. Durable orchestration, policy, and security contracts

### 6.1 Policy precedence and bounded autonomy

Autonomy is allowed **within explicitly approved scope—no more, no less**.

Precedence:

1. Platform security invariants (non-overridable).
2. Persistent user/business policy.
3. Task-specific instructions and approval expectations.
4. Agent-recommended policy changes (proposals only; inactive until human authorization).

Task instructions may add restrictions; they may not widen scope or weaken policy. Conflicts, ambiguous authority, or attempted scope expansion pause and route to a human. Approved engineering work may proceed autonomously inside the approved envelope; not every implementation step needs a separate approval when a plan-wide approval explicitly covers it.

### 6.2 Scope envelope

W0 must freeze a machine-verifiable envelope that binds at least:

- tenant/workspace/project/repository and approved base SHA;
- task and immutable prompt-bundle identifiers/digests;
- allowed paths, tools, and development operations;
- branch/worktree boundaries and permitted GitHub actions;
- network and dependency-access rules;
- skill IDs, versions, digests, and trust labels;
- budgets and expiry (canonical integer/fixed-point units, not floating-point gate comparisons);
- approval granularity, required approver, and target.

The agent may branch, commit, push an authorized feature branch, and create/update a PR within the approved envelope. It may not merge a protected branch. The owner/human performs the merge.

### 6.3 Deterministic verdicts

Use deterministic code for authorization. Model output is explanation or recommendation only.

- `ALLOW`: all required checks pass.
- `REVIEW`: the decision is routed to a human and the effect remains held. This is equivalent to the earlier plan's `WARN` concept; it is not permission to proceed.
- `BLOCK`: fail closed.

Aggregation is worst-wins. A routed `REVIEW` remains pending until the required human decision is recorded. Digest comparisons are string-exact; budgets and thresholds use integer/fixed-point canonical units. No floating-point comparison may decide an authorization gate.

### 6.4 Immutable prompt and plan bundles

A task consumes an immutable, content-addressed bundle: exact Box file IDs, versions/etags, content digests, attachments, and relevant policy/skill references.

- Studio records the exact snapshot supplied to the agent.
- The agent fetches by manifest/artifact ID and digest through a narrow, authenticated, expiring transport and verifies the digest before use.
- Do not put prompt contents in dispatch commands, logs, long-lived session memory, or receipts as the only source of truth.
- If an approved bundle member changes, the task authorization becomes stale: pause the agent, prevent further authorized steps, record partial work, replan, and obtain approval for the new revision.
- A newly arriving file is a new intake candidate; it does not silently mutate an active task.
- Rename, move, or deletion is not an approval, cancellation, or revocation command unless that exact authenticated convention has been explicitly configured.
- A settling window may group nearby events but never determines intent. Ambiguous grouping is routed to a human.

### 6.5 Box and Slack boundary

- Box is the primary human file workspace. Its flexible organization is interpreted as human intent, but file names and paths are not stable idempotency keys.
- Box intake remains gateway-only and fail-closed, read-only to the configured folder scope. No direct-key/local fallback is allowed if the gateway is unavailable.
- The Bridge is not the coding agent and does not execute arbitrary prompt code or make approvals.
- Slack is two-way. Verify signatures, replay protection, actor identity/authorization, rate limits, and target-task/revision binding. An ambiguous “looks good” is not an approval.
- Box and Slack commands are normalized into durable append-only Studio records. Editing/deleting a mirrored file or message does not rewrite an accepted decision; revocation/cancellation is a distinct authenticated event.
- Do not apply honeytoken/canary credential substitution as an access-control mechanism. Do not treat serialization or a process-local mutex as tenant isolation or cross-instance correctness.

### 6.6 Durable state, leases, and external effects

- Postgres-backed leases and monotonically increasing fencing epochs are authoritative across orchestrator instances.
- A per-Sprite process mutex may reduce local contention; it is not the correctness boundary. No global mutex that serializes unrelated Sprites.
- Every journal/state transition verifies current lease owner and fencing epoch.
- Use provider idempotency keys where the external API supports them. Do not claim a Postgres lease fences an external provider call unless that provider enforces the token.
- If an external call may have succeeded but its result/receipt is lost, record `UNKNOWN`, quarantine the effect, and reconcile using provider evidence. Never blindly retry a potentially non-idempotent operation.
- Exactly-once claims apply only to internal journal transitions where database constraints enforce them. External effects are effectively-once only where provider idempotency and reconciliation prove it; otherwise quarantine protects against unsafe duplication.
- Receipts record executed effects after execution. Refusals, cancellations, and voids also receive durable receipts. “Decided” is not “executed.”

### 6.7 Credentials and filesystem safety

- No secret material in command-line flags, URLs, logs, prompts, plans, PR comments, Box/Slack content, or chat.
- Flags may name secure files, not carry secret values.
- Secret reads use the audited secure-file primitives: no-follow opens, regular-file and ownership/mode checks on the opened descriptor, bounded size, and safe diagnostics.
- New secret files are created exclusively (`O_EXCL`, owner-only permissions); safe replacement uses same-directory temporary files and atomic rename.
- Multi-source credential ambiguity must fail closed; unknown secret names must not fall through to generic environment lookup.
- Auth request bodies are bounded before form parsing; query-string credentials are rejected.
- Operator-file read/modify/write is protected by cross-process locking. A non-Unix platform without a real cross-process lock must fail closed.
- Credential diagnostics expose keys, status, fingerprints, and instructions—not values.
- Rotation procedures are classified automated, manual, or gap. A gap is named and must not be described as automated.

---

## 7. Roadmap A — Engineering Studio (B0–B5)

Roadmap A is the engineering lifecycle users interact with to create, verify, release, and hand off Miniapps. The UI must represent every milestone even when capability is planned or incomplete.

| Milestone | Scope | Required experience and evidence |
|---|---|---|
| **B0 — Task and conversation management** | Projects, conversations, original user intent, questions, decisions, plan review, approvals, task state | Traceable human/agent messages; formal Studio approvals distinct from chat; honest task lifecycle |
| **B1 — Local development loop** | Local iteration, checkpoints, Git awareness, environment contract, validation | Clear dev/test/build status, safe checkpoints, no false-green; local uses Neon branches |
| **B2 — Remote Builder Sprite** | Resident coding agent, handoff, checkpoint/restore, recovery, connectors, session hold | Real Sprite lifecycle evidence; secure Bridge separation; single-writer enforcement; Workspace Preview clearly labeled |
| **B3 — Application Preview** | Per-PR Fly application/Machine preview plus Neon PR branch | Isolated PR data; SHA fencing; update-on-push; destroy-on-close and reconciliation GC; health and evidence |
| **B4 — Logs and troubleshooting** | Structured logs, failure investigation, diagnostics, recovery, incident/RCA loop | Evidence-based diagnosis; UNKNOWN and degraded states visible; redacted outputs; no fabricated history |
| **B5 — Staging and Production release controls** | Persistent staging, protected production, approvals, migrations, promotion, health, rollback | Same-digest promotion; human approval bound to artifact/migration; release history and rollback evidence |

### B-series dependency rule

B0–B5 remain canonical and are not renumbered B1–B6. B2 is the remote Builder Sprite milestone; B3 is Application Preview; B4 is troubleshooting; B5 is staging/production. The UI can show later milestones before their backend is complete, but must label them Planned/Partial/Blocked as appropriate.

### Latest verified UI status baseline

The v1 roadmap's Part II capability/UI matrix is a **2026-11-27 baseline**, not a fresh December 1 re-audit. It recorded B0 accepted/functional; B1 accepted/functional; B2 UI implemented but partial with live proof pending; B3 UI partial with backend planned; B4 and B5 planned. The Prompt 52 commit does not modify the Ultimate Roadmap status matrix. Until the relevant handlers, tests, and live evidence are freshly reviewed, preserve these as historical baseline statements rather than promoting a capability to Functional.

---

## 8. Roadmap B — Automation Operations Studio (R0–R8)

Roadmap B has a separate information architecture for operations, QA, management, and administration personas. **Design-only** at this point. It shares the platform services with Roadmap A, and its implementation is gated by the relevant domain/runtime/tenancy contracts.

| Phase | Scope | Dependency / exit condition |
|---|---|---|
| **R0 — Domain architecture and contracts** | Automation domain, tenant model, lifecycle, category rules, operating model | F0/domain contracts and ADRs accepted; no single-tenant shortcuts |
| **R1 — Hierarchical multi-tenancy** | Organization, tenant scope, workspace, memberships, delegation, onboarding/offboarding | R0 plus Neon topology ADR; negative tenant/delegation tests |
| **R2 — Automation catalog** | Catalog, definitions, ownership, versioning, dependencies, lifecycle | R1; immutable versions and tenant-scoped catalog access |
| **R3 — Scheduling and orchestration** | Schedules, triggers, workflow/run lifecycle, retry/recovery, execution status | R2; durable engine decision and contract tests |
| **R4 — Operations/QA/management workspace** | Run monitoring, QA/test results, approvals/exceptions, SLA/health, audit, cost/usage | R3 and shared observability contracts |
| **R5 — Preview/staging/promotion/rollback** | Per-automation preview, stage, promote, rollback, version lineage | R2 plus Roadmap A environment/release gates |
| **R6 — Tenant onboarding and administration** | Tenant lifecycle, admin surfaces, connectors and scoped access | R1 and R5; delegation and offboarding evidence |
| **R7 — Metering and quotas** | Usage accounting, quota controls, billing-readiness model | R6; quota enforcement in scope; invoicing/billing product deferred |
| **R8 — Enterprise resilience and governance** | Capacity, resilience, retention, governance, compliance evidence, scale | R7 and production release management |

### Roadmap B guardrails

- No Roadmap B implementation is authorized by the creation of this v2.
- Its UI and domain design must remain separate from Roadmap A's engineering information architecture.
- Shared identity, tenancy, policy, authorization, persistence, connectors, audit, and deployment services are implemented once.
- Tenant scope is a data/security boundary; workspace is a collaboration area, not a tenant.
- Do not treat Roadmap B as a way to continue operating customer Miniapp business workflows after handoff.
- Billing itself remains deferred; quotas and metering readiness may be designed/enforced before an invoicing product exists.

---

## 9. Roadmap8 — Box-driven software-factory delivery (W0–W6)

Roadmap8 defines the newer product delivery path: Box-based human prompt workspace, two-way Slack interaction, an always-on Studio orchestrator, isolated agent execution, GitHub PR/human merge, Fly deployment, verification, and handoff. It is integrated into this umbrella roadmap as a delivery program; it does not replace B0–B5 or R0–R8.

### 9.1 Confirmed product and workflow decisions

- MVP is the complete software-factory product with production bars, not a mock-backed demo shortcut.
- Box is the primary human file workspace; users can express intent through flexible file organization and multiple files.
- Slack is two-way for notification, clarification, approval, rejection, revision, cancellation, and status.
- Studio's Neon-backed Postgres records are authoritative for workflow and approval state; Box/Slack are command and presentation surfaces and evidence mirrors.
- OpenCode is the initial coding-agent harness. A provider-neutral adapter boundary is introduced only where justified; no premature agent-framework rewrite.
- Platform and user-managed Agent Skills are supported with trust labels. Skills guide reasoning but do not grant permissions or expand scope.
- Use a persistent project Sprite, task-isolated worktrees, thread-scoped sessions, and bounded dependency-aware parallelism.
- A human merges the PR. Studio verifies the exact human-merged revision, deploys it to Fly Machines, verifies health, and hands off.
- Studio performs no ongoing business operations after handoff.

### 9.2 W0 — authorized read-only probes and design

<badge>Owner authorization: W0 only</badge>

W0 is authorized for read-only integration probes, contract/design work, and redacted evidence collection. The attached approved-amendments plan adds the following **six W0 exit artifacts** (the five design records plus the frozen integrated acceptance scenario):

1. **Scheduler/Bridge design:** the always-on orchestrator owns schedules, per-connection/folder cursors, leases, deduplication, retry state, and reconciliation. Poll ticks are dispatched Bridge jobs; a Sprite is not the durable scheduler. Box webhooks accelerate detection only where W0 proves support; polling/reconciliation remains the correctness path. A poll result and cursor update commit transactionally.
2. **Policy/scope-envelope contract:** freeze the eight bindings in §6.2, the policy precedence in §6.1, coarse/fine approval granularity, and deterministic ALLOW/REVIEW/BLOCK behavior. REVIEW means routed to a human with the effect held.
3. **Bundle/grouping/invalidation semantics:** exact file IDs, versions/etags, attachments, digests, policy/skill references, grouping interpretation, settling-window limits, and post-approval invalidation/replan behavior.
4. **W0P deferral record:** record why MiniappSpec planning metadata is deferred and the evidence required to revive it. Keep provenance in Postgres and content-addressed artifacts.
5. **Prompt-delivery transport decision:** verify existing `fetch_artifact` direction. It is Sprite-to-Studio egress and must not be assumed to deliver prompts Studio-to-Sprite. Design a new authenticated, expiring Studio-to-Sprite delivery command or equivalent secure fetch, with digest verification before use.
6. **Frozen J integrated acceptance scenario:** preserve the 10-step end-to-end MVP scenario from human Box intent through verified deployment/handoff, plus the chaos set (restart, duplicate/overlapping events, interrupted agent, prompt mutation, ambiguous deployment).

W0 must also satisfy the original Roadmap8 Phase 0 gate and preserve the threat model. **W1 must not start until all six W0 exit artifacts and the original Phase 0 gate are complete and accepted.** W0 authorization does not authorize migration, provisioning, spend, credential rotation, GitHub writes, deployment, commit, or push.

### 9.3 W1 — durable orchestrator spine (gated)

- Create the G1–G16 coverage matrix before implementation. Each gap maps to work item/package, regression or fault-injection test, live-verification requirement, evidence artifact, and exit criterion.
- Implement durable journal/outbox, deduplication, revocation, freeze switches, budgets, reaper, leases, and recovery.
- Postgres leases and monotonically increasing fencing epochs are authoritative. Local mutexes are contention optimizations only.
- Every state/journal transition verifies lease owner and fencing epoch. Document which Fly operations support provider idempotency keys and which do not.
- Treat ambiguous provider results as UNKNOWN and reconcile; do not blindly retry.
- Prove G15 explicitly: real owner-authorized Sprite Attach/Tasks-hold behavior, renewal before expiry, restart-safe ownership, renewal failure, detach, cancel, restart, and long-session outcomes. An expired hold is observable and never implies process health.
- Bridge provisioning and lifecycle are per tenant/workspace/connection security boundary, with a distinct identity and isolated Sprite. Bridge access is gateway-only and read-only; no cross-tenant shared Bridge.

**W1 exit:** original Phase 1 gate plus complete/evidenced G1–G16 matrix, live G15 renewal proof, lock/fencing design and crash tests, Bridge lifecycle, restart/replay and UNKNOWN behavior. “Covered by leases” is not sufficient for G15.

### 9.4 W2 — Box and Slack intake (gated)

- Implement durable scheduled polling through the Orchestrator and invoked Bridge jobs; prove pagination, rate limits, transient errors, restart, overlap, and cursor/event transactionality.
- Use webhooks only when W0 verifies exact support; polling and reconciliation remain correctness path.
- Bridge reads only the configured Box folder through the approved gateway. No direct or local credential fallback.
- Capture immutable snapshots into Studio's content-addressed artifact store. Generator receives only a manifest ID/digest and expiring authorized fetch reference; it verifies the digest before use.
- Keep snippets, raw prompts, tokens, and secret-bearing paths out of logs, receipts, and generator dispatch payloads.
- Implement two-way Slack with signature verification, replay protection, actor authorization, rate limits, and durable clarification state.
- Ambiguous grouping/dependencies route to a human; a clarification wait lives on the durable workflow spine.

**W2 exit:** cursor-crash tests; duplicate polling/webhook collapse; generator digest verification; Box/Slack auth and replay tests; secret-absence evidence.

### 9.5 W3 — plan generation and approval (gated)

- Agent investigates repository, applicable skills, and immutable prompt bundle; creates a versioned engineering plan and questions.
- Publish plan to Box and notify through Slack. Human may clarify or decide through either surface.
- Validate scope and policy deterministically. Agent recommendations remain proposals.
- Approval binds exact prompt bundle digest, plan revision/digest, repository/base SHA, task scope, skills, budgets, policy version, approval granularity, and target.
- Approval requires authenticated authorized actor, non-expired state, exact target/revision match, and no invalidating mutation.
- Skills have provenance and trust labels, but cannot grant tools or permissions.

**W3 exit:** valid approval flows pass; forged/replayed/wrong-revision approval fails; ambiguity routes to REVIEW/human; coarse and fine approval granularity are tested; drift on prompt/plan/target/permission/policy voids stale authorization.

### 9.6 W4 — implementation and PR (gated)

- Execute autonomously inside the approved scope envelope, on isolated worktrees with dependency-aware bounded parallelism.
- Enforce allowed paths/tools/targets/budgets at each material execution boundary, not only at initial dispatch.
- If prompt, policy, base SHA, or target drifts, pause the agent, record partial work, prevent further authorized steps, return to planning, and require a new approval when material.
- New files do not silently mutate an active task.
- Run required checks and collect evidence. Agent may open/update a PR; it never merges.

**W4 exit:** no worktree contamination, order/race tests, per-step scope enforcement, mutation-during-active-run proof, required CI evidence, protected-branch merge refusal.

### 9.7 W5 — human merge, deployment, and handoff (gated)

- Independently verify GitHub repository, PR lineage, base/head/merge SHA, human merger, required checks, and branch protection.
- Deploy only the exact verified human-merged revision to the authorized Fly Machine target.
- Bind deployment to the approved artifact digest, target, and migration set.
- Use provider idempotency keys where supported. Ambiguous build/deploy/health outcomes become UNKNOWN and are reconciled with provider evidence; never blindly retried.
- Verify runtime health and produce a handoff packet: source/PR/merge identity, artifact digest, target, deployment result, health evidence, configuration/secret requirements, limitations, and operator documentation.
- Studio stops operating the delivered application's business workflows after handoff.

**W5 exit:** forged/unmerged/wrong-SHA deployment is refused; deploy idempotency/UNKNOWN drill passes; health is verified; handoff is complete; no post-handoff business operations.

### 9.8 W6 — hardening and rollout (gated)

- Complete full adversarial, chaos, restart, duplicate, race, lease, prompt-drift, tenant-isolation, credential, and lifecycle tests.
- Run the frozen J scenario end-to-end on real authorized surfaces. It must prove a valid human path and the attack/chaos set; blocking everything is not success.
- Stage rollout: internal workspace → one pilot tenant/workspace → broader rollout, only after observed evidence and separate authorization for each live boundary.
- Maintain global/per-tenant freeze, incident response, credential rotation, runbooks, retention/deletion/offboarding, cost and latency controls.

**W6 exit:** six hard-zero outcomes—unauthorized approvals, unauthorized merges, unapproved deployments, cross-tenant reads/writes, secret leakage, and unsafe UNKNOWN retry—are all zero, while valid intended flows pass. The J scenario must be green as one connected journey; phase gates alone are insufficient.

### 9.9 Authorization matrix for W0–W6

| Work unit | Status from the approved review | Permitted now under that authorization | Not implied |
|---|---|---|---|
| W0 | **Authorized** | Read-only probes, contract/design work, redacted evidence | Provisioning, migrations, spend, GitHub writes, deployment, commit, push, credential mutation |
| W1 | Gated | Design may be prepared as a W0 artifact | Implementation/live Sprite Attach until W0 exits and owner authorizes W1 |
| W2 | Gated | Design only as dependency requires | Live Box/Slack integration changes or credential-bearing dispatch |
| W3 | Gated | Design only | Persisted approval/agent dispatch behavior |
| W4 | Gated | Design only | Coding-agent execution or GitHub mutation |
| W5 | Gated | Design only | Merge, Fly deployment, migrations, release |
| W6 | Gated | Test design only | Rollout or live end-to-end execution |

The attached delta plan is an implementation-plan overlay, not implementation evidence. Its six design artifacts and gates are normative for Roadmap8. It explicitly says nothing is implemented by that plan. Preserve this distinction in all status reporting.

---

## 10. Runtime framework and shared execution track (RT)

The runtime track provides the machinery behind automation/task execution, but it is not the same as the software-factory W0–W6 work units or the two UI roadmaps.

| Track | Scope | Main dependency/acceptance |
|---|---|---|
| **RT0 — Contracts** | Sync envelope, task/policy classification, effect ledger contract, approvals, idempotency/entity keys, trust modes, blast-radius limits, immutable artifacts | Owner-accepted ADRs and contract tests |
| **RT1 — Class A/B substrate** | Synchronous handler+transaction; transactional background enqueue; retry/terminal/dead-letter semantics; Catalog v0 | Authorization-before-dispatch, audit, idempotency, enqueue atomicity |
| **RT2 — Effects and capability boundary** | Capability proxy, token broker, effect ledger, UNKNOWN quarantine, reconciliation, kill switch, per-tenant/principal caps | Crash-after-send and cross-tenant negatives; no secrets in payloads/logs/checkpoints |
| **RT3 — Class C** | Bounded batches, durable progress, per-record identity, partial failure, bounded concurrency | Kill/resume and no replay of completed records |
| **RT4 — Class D and Runs** | Durable waits/workflows, replay/determinism, signals/cancel, version strategy, workflow monitoring | ADR-001 acceptance; crash-at-transition, worker-kill replay, version compatibility |

### Substrate doctrine

- Class A is Go handler + Neon transaction, no queue by default.
- Class B uses River backed by Neon for independently retryable jobs and transactional enqueue.
- Class C starts with River plus durable progress; DBOS is a pilot candidate only when the workload demonstrates workflow-engine needs.
- Class D is default-reject for DBOS. A Postgres-native durable spine is the baseline until ADR-001 gates and a demonstrated forcing workload justify DBOS Transact Go.
- River and DBOS are not substitutes for Studio's authoritative task, approval, identity, policy, or effect records.
- Customer Miniapps do not share Studio queue/admin credentials or Studio operational state.

### 10.1 Engineering delivery phases 0–9

The following sequence remains the cross-cutting engineering delivery track. It is separate from B0–B5 UI milestone numbering, R0–R8 productization, and Roadmap8 W0–W6 work-unit numbering.

| Phase | Scope | Principal exit evidence |
|---|---|---|
| **0 — Foundations** | Governance, shared architecture, Neon-first development contract, secure credentials, repo/agent policy, environment inventory, evidence conventions | Accepted foundation contracts; safe clean-bootstrap path; no unsupported environment assumptions |
| **1 — Contracts and tenancy design** | Task/policy contracts, tenant context, delegation, approval, idempotency, effects, data ownership, Neon topology ADRs | Owner-accepted ADRs; tenant isolation and contract tests; no frozen-contract drift |
| **2 — Class A/B and Catalog v0** | Synchronous handler/transaction, background job enqueue/retry, admission validation, initial catalog/records | Authorization-before-dispatch; transactional enqueue; idempotency; truthful catalog state |
| **3 — Effects and capability boundary** | Capability proxy, tenant-scoped token broker, effect ledger, quarantine/reconciliation, kill switch, quotas | Crash-after-send becomes UNKNOWN and reconciles; no cross-tenant effects; secrets absent from payload/log/checkpoint |
| **4 — CI as third proof** | Fly-hosted CI controller, isolated CI Sprites, Neon branch per run, webhook deduplication, required GitHub checks | Same SHA validated in a clean Sprite and fresh Neon branch; restart/dedup parity evidence; failed or skipped never green |
| **5 — Resident agent and handoff (B2)** | Persistent Builder Sprite, Attach/hold renewal, checkpoints, restore, single-writer leases, handoff receipts | Real authorized task dispatched and returned; checkpoint/recovery and G15 hold renewal proven |
| **6 — Per-PR Application Preview (B3)** | Preview controller, temporary Fly app/Machine, Neon PR branch, serialized deploys, SHA fencing, destroy/reconcile GC | Two PRs do not share mutable DB state; stale deploy cannot win; closed PR resources are reconciled |
| **7 — Class C/D and Runs UI** | Bounded batches, durable progress, durable waits/workflows, replay/determinism, signals/cancel, run monitoring | Kill/resume and crash/replay proof; DBOS only after ADR-001 gates and workload evidence |
| **8 — Staging** | Persistent Fly staging app and Neon staging branch, same-digest promotion, migration rehearsal, restart/recovery and rollback drills | Preview-passed candidate promoted with identical digest; release and rollback rehearsed |
| **9 — Production and operating loop** | Protected Fly Machines and Neon production branch, owner approval, deploy/health/release history/rollback, incident evidence loop | One production release with full provenance chain and human authorization; no unapproved deployment |

Phase 0 is not proof that all future product features exist. Each phase has its own evidence gate; environment provisioning, migrations, GitHub mutations, and deployment remain separately authorized.

---

## 11. Engineering lifecycle and environment contract

One source revision moves through distinct, isolated environments. These environments are not interchangeable and do not share mutable data or secrets.

| Environment | Compute | Database | Purpose and gate |
|---|---|---|---|
| Local development | Developer machine; local tooling | Neon developer branch | Fast edit/test loop; no local PostgreSQL service |
| Agent workspace | Fly Sprite | Dedicated Neon agent/development branch | Untrusted agent code, isolated worktree, bounded scope |
| Clean CI | Isolated CI Sprite | Fresh Neon CI branch from synthetic-data parent | Reproducible clean bootstrap, migrations, full checks, evidence |
| Engineering PR preview / Application Preview | Temporary Fly app/Machine | Neon PR branch | Per-PR app preview; isolated DB; SHA-fenced update and destroy/reconcile |
| Staging | Persistent Fly app/Machine | Persistent Neon staging branch | Release rehearsal, migration compatibility, rollback drill |
| Production | Protected Fly Machines | Protected Neon production branch/project | Explicit human approval, exact digest, health, rollback |

A developer/agent workspace preview is not a customer Application Preview. A passed CI run is not a passed preview. A staging pass is not production authorization. Promotion must preserve the same approved artifact digest; mutable rebuilds between stages are not acceptable unless a separately approved reproducibility contract explains and verifies the mapping.

Clean-bootstrap contract is required across local, Sprite, and CI: port/environment maps, canonical Studio dev subcommands, Go 1.27 toolchain pin, Neon branch binding, verified TLS, and a parity report. Taskfiles remain the declarative orchestration layer; `studio dev` remains the canonical developer interface; Neon CLI/API performs provider provisioning through approved scripts/targets.

### 11.1 Build and CLI experience

- Every human-required CLI procedure is a repository-owned script exposed through a Taskfile target.
- Prefer one guided Taskfile command for the complete workflow, with granular targets for diagnosis.
- Scripts provide safe preflight, masked TTY prompts only when a required credential cannot be safely discovered, secret redaction, bounded timeouts, meaningful exit codes, and machine-readable evidence.
- In non-TTY mode, perform safe discovery and return a precise missing-prerequisite report; never echo secrets.
- Do not ask the human to copy/paste multi-step shell sequences when a Taskfile target can own them.
- `go build` of a main package must always use `-o /tmp/...` or another disposable output path. Never write a main binary into the repository root.

---

## 12. Prompt 52 — credential and CLI security foundation

Prompt 52's pushed changes are a shared engineering/security foundation. They are not evidence that Roadmap8 W0–W6 or B0–B5 are complete.

### 12.1 Delivered baseline

At the `prompt52` commit on `main`, the repository contains the credential CLI and related hardening work, including:

- Uniform credential resolution through shared CLI loading while preserving the Studio registry, tenant-scoped sealed broker, short-lived lease, revocation, and delegation architecture.
- Secure-file reader consolidation and audited file handling.
- `cred:doctor`, `cred:issue`, `cred:rotate`, and `cred:check` Taskfile workflows.
- Secret values are not accepted on flags; flags may identify files only.
- Query-string credentials are rejected; login and connector request bodies are bounded before form parsing.
- Exclusive secret-file creation, safe replacement, and cross-process operators-file serialization.
- Rotation inventory and operator guidance.

### 12.2 Adversarial review status

The scoped review `plans/adv_review_prompt52.2.md` reported **APPROVED WITH CONDITIONS**:

- F-01 through F-07 were verified fixed by code inspection and regression tests.
- Cross-process locking was separately probed with eight processes; the locked probe preserved all eight updates, while the no-lock control lost updates.
- Affected package tests, vet, formatting, Taskfile checks, and a safe `/tmp` build were reported green in the review.
- `TestLoginIgnoresQueryToken` and `TestConnectorIgnoresQueryCredential` remained **SKIPPED**, not passed, pending the approved disposable Neon test workflow (`task dev:test` or `task dev:test-full`).
- Broader DB-backed `RunDSN` suites likewise remain unverified until executed against the approved Neon branch.

A skipped test is not a pass. The condition closes only when the owner-side Neon gate explicitly passes and evidence is recorded.

### 12.3 Credential rotation gaps

The December 1 rotation inventory identifies two explicit gaps:

1. `STUDIO_OWNER_DATABASE_URL`: owner/DBA rotation is manual and the exact runbook steps still need documentation.
2. `STUDIO_GATEWAY_ORG_SECRET`: no rotation verb exists; its HMAC-root role means rotation must be designed with an overlap window before production use.

Do not silently mark either as automated. Treat the HMAC-root rotation design as a production-readiness item. Other entries retain the exact automated/manual/partial classifications in `docs/credential-rotation.md` until a new versioned inventory is published.

### 12.4 Repository artifact incident and prevention

The adversarial report records that an untracked repository-root `studio` binary was overwritten during a prior cross-compile. The original bytes were unrecoverable; the replacement Linux executable's source provenance was not verifiable from the binary. This is an acknowledged artifact-integrity incident, not a claim that the tree remained byte-identical.

Prevention is binding: all future main-package builds and cross-compiles write to `/tmp` or another disposable output path. Rebuild a trusted binary deliberately from a known source commit before relying on the replacement artifact. Do not use a binary of unverified provenance as release evidence.

---

## 13. Delivery sequencing and dependencies

The roadmap tracks are related but not interchangeable. The following dependency order prevents premature work and avoids reopening settled decisions.

1. **Shared foundations (F0):** identity, tenant context, policy, secure credentials, Neon PG18/verify-full contract, audit/evidence, canonical Taskfile DX, and immutable artifact rules.
2. **W0 (authorized read-only):** complete all six Roadmap8 design artifacts and original Phase 0 evidence. Do not start W1 before the complete W0 gate.
3. **RT0 / contract freeze:** align task/policy class records, effect semantics, approvals, idempotency, limits, and admission contracts. Do not invent a manifest or put these fields into MiniappSpec.
4. **B0/B1 and W1 foundations:** preserve the usable Engineering Studio lifecycle while implementing the gated durable orchestrator spine only after W0 exit and owner GO.
5. **W2–W4:** intake and immutable snapshots → planning/approval → scoped implementation and PR. Each work unit consumes its predecessor's accepted records and gate evidence.
6. **RT1/RT2:** Class A/B and effect/capability enforcement, in dependency order. Do not let catalog UI imply unimplemented enforcement.
7. **B2/B3 and W5:** remote agent/handoff → Application Preview → human merge → exact deployment → handoff. These lifecycle actions remain gated by live authorization and evidence.
8. **RT3/RT4 and Roadmap B design-to-implementation transition:** Class C/D and Runs/Operations only after the forcing workload, contracts, and ADRs justify them. Roadmap B remains design-only until separately authorized.
9. **B4/B5, W6, R5/R8:** observability, staging/production, integrated acceptance, resilience, and scale. Production and rollout gates remain owner-controlled.

The B-series UI may be designed/rendered early with explicit maturity labels. That does not move the backend gates or authorize the corresponding operation.

### 13.1 Crosswalk between delivery tracks

| Roadmap8 work unit | Engineering phase(s) primarily served | UI/product relationship |
|---|---|---|
| W0 — probes and contracts | Phase 0–1 | Shared platform foundation; establishes prerequisites for A and B |
| W1 — durable orchestrator spine | Phase 1–3 | Shared workflow/lease/evidence foundation |
| W2 — Box and Slack intake | Phase 0–2 | B0 conversations and intake experience |
| W3 — plan generation and approval | Phase 1–2 | B0 planning/approval and shared policy contracts |
| W4 — implementation and PR | Phase 4–6 | B1/B2/B3 engineering lifecycle |
| W5 — human merge, deployment, handoff | Phase 6, 8–9 | B3/B5 release lifecycle; customer handoff boundary |
| W6 — hardening and rollout | All phases; especially 7–9 | B4/B5 evidence and later R8 readiness; Roadmap B remains separately gated |

This is a mapping of dependencies, not a new numbering scheme. The work-unit gate is still the controlling authorization boundary for Roadmap8 execution.

---

## 14. Current status and evidence ledger

This is a status snapshot based on the repository state and evidence available on December 1, 2026. It deliberately distinguishes code present from behavior verified live.

| Area | Status | Evidence / qualification |
|---|---|---|
| Ultimate Roadmap v1 | Historical / superseded by this v2 draft | Current `main` file was dated 2026-11-27 and was not changed by `prompt52` |
| Prompt 52 credential CLI | Implemented in pushed `prompt52` commit | `Taskfile.cred.yml`, credential scripts, CLI/server changes, rotation inventory |
| P2 F-01–F-07 | Approved with conditions | Scoped adversarial review verified fixes; DB-backed auth tests are still skipped |
| Neon auth DB gate | **Open / unverified** | Two named auth tests and broader DB-backed suites require approved disposable Neon run |
| `STUDIO_OWNER_DATABASE_URL` rotation | Gap | Manual owner/DBA process; exact runbook absent |
| `STUDIO_GATEWAY_ORG_SECRET` rotation | Gap | No rotation verb; overlap-window design required |
| Root `studio` binary provenance | Unverified | Prior binary overwritten; rebuild from a known source commit to `/tmp` before trust |
| Roadmap8 W0 tooling | Present in repository | Taskfile/scripts exist; their presence does not prove all W0 design artifacts or Phase 0 gate are complete |
| Roadmap8 W0 design exit | Authorized, completion not established by attached plan | Six design artifacts + original Phase 0 gate must be evidenced |
| Roadmap8 W1–W6 | Gated, not blanket-authorized | Requires predecessor gate and appropriate owner authorization |
| MiniappSpec v4 | Owner-locked design direction | Implementation GO not established by the known prior discussion; v1→v4 migration and consumer cutover need the versioned plan/gates |
| `AGENTS_GUIDELINES.md §2.3` | Known contradiction | Current repository text still calls MiniappSpec the canonical application specification |
| Roadmap A B0–B5 | Continues as canonical engineering roadmap | Last UI maturity matrix was a November 27 snapshot; refresh evidence before changing status labels |
| Roadmap B R0–R8 | Design-only | No Roadmap B implementation authorization |
| Neon PG18 baseline | Owner-selected | Verify actual Neon branch/project baseline before database bootstrap; old PG19 text must be reconciled |

---

## 15. Open decisions, risks, and required ADRs

Only the following items remain open or evidence-dependent. Do not reopen locked decisions merely because an older file says “open.”

| Item | Status | Required disposition |
|---|---|---|
| Neon project topology by tenant tier | Open ADR | Compare dedicated project vs shared project/RLS/branch options by isolation, cost, lifecycle, and operations; no silent default |
| Frontend topology for Roadmap A/B | Open ADR | One frontend with separate workspaces vs separate frontend applications; shared backend is fixed |
| API-centric RPA vs classic UI-RPA | API-centric is current scope; UI-RPA deferred | Any browser/screen automation capability requires a separate security and isolation ADR; do not smuggle it into Miniapps |
| Durable engine for Class D | Evidence-dependent | Postgres-native first; DBOS only after ADR-001 gates and a forcing workload |
| MiniappSpec v4 consumer migration | Design direction locked; implementation gated | Preserve v1 data; no lossy conversion; migrate generation/admission/execution/approval/deploy consumers under a new approved implementation plan |
| Guideline §2.3 correction | Wording direction approved; repository not yet updated | Apply the approved intent-only wording in a separate docs-only change; change only §2.3 |
| W0 design records | Authorized, not proven complete | Complete the six artifacts and original Phase 0 gate |
| Neon DB-backed credential tests | Open validation gate | Run the approved Taskfile workflow on disposable Neon PG18 branch; record PASS, FAIL, SKIP, and NOT RUN distinctly |
| Credential rotation gaps | Open security work | Design/document owner DSN rotation and Gateway HMAC-root overlap rotation before production use |
| Roadmap B implementation | Not authorized | Keep design-only pending domain/runtime/tenancy gates and separate owner GO |

### 15.1 Required ADR set

1. Tenant topology and Neon project/branch strategy by tier.
2. Two-UI deployment topology with shared backend.
3. Class D substrate decision under ADR-001.
4. Delegation token format, scope, expiry, revocation, and audit lifecycle.
5. Quota/metering event schema and billing-readiness model.
6. Automation/catalog lifecycle and version semantics for Roadmap B.
7. Full threat model by surface and actor/resource/operation matrix.
8. Credential rotation protocol for `STUDIO_GATEWAY_ORG_SECRET` and owner DSN.
9. MiniappSpec v1-to-v4 migration and consumer cutover, preserving identity and digest separation.

---

## 16. Plan-file versioning — standing project principle

This rule applies to every Markdown file that is a plan, roadmap, implementation plan, design plan, or plan amendment under `plans/`, regardless of which agent or human creates it. It is an owner-level working rule effective immediately and must be carried into `AGENTS_GUIDELINES.md` / agent protocol during the next authorized documentation-only update.

### 16.1 Filename rule

New and revised plans use an explicit version suffix:

```text
plans/<descriptive-slug>-v1.md
plans/<descriptive-slug>-v2.md
plans/<descriptive-slug>-v3.md
```

For prompt-linked plans, preserve the prompt identity and add the plan version:

```text
plans/prompt53-implementation-plan-v1.md
plans/prompt53-implementation-plan-v2.md
```

The version must also appear in the document metadata. A prompt number alone is not a plan revision number.

### 16.2 Immutability and supersession

- Never overwrite a previously published/reviewed/approved/executed plan.
- Any content change to a plan creates a new versioned file, including changes to scope, assumptions, dependencies, authorization, acceptance criteria, gates, or corrected facts.
- The new version states `Supersedes: <exact prior path>` and explains what changed.
- The prior version remains in Git history and in the repository unless a separate retention decision is made; do not silently delete or rename historical versions.
- Existing unversioned plan files are legacy v1 records. Preserve their paths for historical references; all new revisions must use the explicit versioned naming convention.
- A plan index may point to the current version, but it must not mutate or replace the historical plan content.

### 16.3 Required metadata

Every plan version must state:

- Document ID and version.
- Date and status (`DRAFT`, `READY FOR REVIEW`, `APPROVED`, `AUTHORIZED`, `IN PROGRESS`, `COMPLETED`, `SUPERSEDED`, or `BLOCKED`).
- Supersedes/superseded-by relationship.
- Repository baseline commit or source artifact revision.
- Goal, scope, non-goals, assumptions, dependencies, and owner decisions required.
- Explicit authorization boundaries and forbidden operations.
- Ordered work units, acceptance criteria, validation/evidence plan, stop conditions, and rollback/recovery where applicable.
- Change summary from the previous version.

### 16.4 Version bump guidance

- **Major:** changes product scope, architecture, authority model, data contract, phase sequence, or acceptance criteria.
- **Minor:** adds a bounded work unit, detail, dependency, or gate without changing the plan's fundamental identity.
- **Patch:** corrects a factual or editorial defect without changing intent. It still creates a new file version; no in-place edits.

### 16.5 Agent obligations

Every coding agent must:

1. Read the latest version by exact path before acting.
2. Cite the exact version in its task report and commits/PR description where relevant.
3. Create a new version rather than edit an existing plan.
4. Never infer owner authorization from a plan's status or from an agent-generated summary.
5. Preserve the older versions and unrelated working-tree changes.
6. Use Taskfile targets for every human-required CLI procedure and disposable `/tmp` output for binaries.

---

### 16.6 File-first task-card discipline

- Keep task cards and implementation plans as versioned repository files. GitHub Projects may mirror the current state, but a board card is not a substitute for the file's scope, evidence, and authorization record.
- Preserve the single-active-card default. Parallel work is permitted only when dependencies, ownership, and file/worktree isolation are explicit.
- Do not assume the coding agent has GitHub Project write authority. Use the authorized owner-mirrored workflow unless a scoped integration explicitly grants that capability.
- A card can organize work; it does not grant deployment, merge, credential, or other external authority.

---

## 17. Immediate next actions

These actions are ordered to reduce rework and avoid premature implementation.

1. **Review and ratify this roadmap v2.** Once accepted, designate it as the umbrella roadmap and retain v1 unchanged.
2. **Apply the versioning standard to agent governance.** Add §16's requirements to `AGENTS_GUIDELINES.md` (documentation-only, versioned plan/policy change); until landed, this owner instruction remains effective in the working context.
3. **Reconcile `AGENTS_GUIDELINES.md §2.3`.** Replace the obsolete application-spec statement with the approved Go/Miniapp application contract plus MiniappSpec v4's intent-only purpose. Change only §2.3; preserve all other guidance.
4. **Complete W0.** Produce and review the six design artifacts and original Phase 0 gate evidence. Keep all W0 evidence redacted and read-only.
5. **Close the Prompt 52 Neon validation condition.** Use the existing Taskfile workflow against an approved disposable Neon PostgreSQL 18 branch; do not report skipped tests as passing.
6. **Design credential rotation gaps.** Produce versioned plans for owner DSN rotation and Gateway HMAC-root overlap rotation before production reliance.
7. **Keep MiniappSpec v4 implementation separate.** Use its versioned implementation plan, protect v1 artifacts, and do not begin consumer cutover until the owner issues the implementation GO.
8. **Do not begin W1–W6 or Roadmap B implementation on the authority of this roadmap alone.** Complete each predecessor gate and secure the appropriate owner authorization.
9. **Refresh the B0–B5 maturity matrix only with evidence.** Validate current routes, handlers, tests, and live behavior before promoting any item from Partial/Planned to Functional.

---

## 18. Source and decision traceability

### Repository artifacts reviewed

- `plans/miniapp-studio-ultimate-roadmap.md` — prior umbrella roadmap v1 (blob SHA `98bae552a498896224a5ece66753e23c980e2478`).
- `plans/roadmap8.md` — Box-driven agent orchestration and Sprite delivery roadmap.
- `plans/roadmap8_plan.md` — W0–W6 implementation plan and original W0P proposal.
- `plans/roadmap8_review_consolidated.md` — consolidated adversarial review; verdict approved with amendments; W0 authorized, W1–W6 gated.
- Owner-provided `roadmap8_review_consolidated_plan(1).md` — 399-line delta overlay adding amendments A–J, Doppel/SpriteGuard evidence applications, six W0 exit artifacts, G1–G16/G15 requirements, fencing/UNKNOWN semantics, and the J acceptance scenario. The overlay states that it implements nothing.
- `AGENTS_GUIDELINES.md` §2.3 — current contradictory MiniappSpec wording; verified at baseline commit.
- `plans/credential_cli_plan.md` and `plans/prompt52.1_plan.md` — credential CLI and P2 remediation designs.
- `plans/adv_review_prompt52.2.md` — F-01–F-07 adversarial review, approved with conditions.
- `docs/credential-rotation.md` — December 1 rotation inventory and two named gaps.
- `Taskfile.cred.yml`, `Taskfile.w0.yml` — Taskfile-first credential and W0 probe surfaces.

### Owner decisions from prior discussions carried into v2

- Roadmap A/B separation, shared platform foundation, B0–B5 canonical numbering, R0–R8 design-only status.
- MiniappSpec v4 is solely a user-intent record; agent messages remain distinct and cannot establish human intent or authority.
- Execution categories belong in task/policy records; no new universal manifest; preserve the separate external `contract.MiniappManifest` and framework contract types.
- v3 is documentation-only/superseded; v1 artifacts remain recoverable; v1-to-v4 migration must be non-lossy and provenance-correct.
- PostgreSQL 18 baseline; Neon-only PostgreSQL; `sslmode=verify-full` mandatory.
- Taskfile-first user workflow and disposable build outputs.
- Roadmap8 software-factory boundary, W0-only authorization, W1–W6 gates, and the attached amendments A–J.
- Prompt 52 credential remediation and its remaining DB-validation and rotation conditions.

### Change summary from v1 to v2

1. Reconciles the Ultimate Roadmap with Roadmap8 and the attached approved-amendments overlay without replacing B0–B5 or R0–R8 numbering.
2. Makes the software-factory and post-handoff responsibility boundary explicit.
3. Restates the two distinct UI experiences over one shared platform and keeps Roadmap B design-only.
4. Replaces the old MiniappSpec-as-application-spec assumption with the v4 intent-only contract.
5. Moves execution categories into task/policy records and explicitly preserves unrelated framework contract types.
6. Defers W0P MiniappSpec planning metadata.
7. Incorporates W0–W6 and amendments A–J, including the six W0 exit artifacts, G1–G16/G15, secure prompt delivery, leases/fencing, UNKNOWN quarantine, and J acceptance.
8. Reconciles the PostgreSQL major baseline to owner-selected PG18 while retaining Neon-only and verify-full requirements.
9. Records Prompt 52's actual status, skipped Neon tests, credential rotation gaps, and the binary-integrity incident without overstating completion.
10. Establishes versioned, immutable Markdown plans as a standing project principle.

---

## 19. Final governing statement

Miniapp Studio is one shared, multi-tenant, Go-based software-factory platform with two distinct product experiences: Engineering Studio (B0–B5) and the design-only Automation Operations Studio roadmap (R0–R8). It captures and preserves human intent, governs autonomous engineering within explicit authorization, verifies human-owned code changes, deploys the exact approved merged artifact, and hands the application to its owner. It does not become the operator of the customer's post-handoff business application.

Neon PostgreSQL 18 with verified TLS is the only PostgreSQL foundation. Fly Sprites isolate agent and development execution; Fly Machines host control-plane services and authorized application runtimes. GitHub remains code truth; Box and Slack are human interaction surfaces; Studio's database remains authority truth. MiniappSpec v4 records user intent only. Task/policy records own execution classification and scope. Deterministic controls enforce authority; agent reasoning never grants it.

Every plan is versioned and immutable. Every claim is backed by evidence. Every external action is gated. No skipped test is green, no proposed operation is executed by implication, and no handoff silently becomes an ongoing operations obligation.
