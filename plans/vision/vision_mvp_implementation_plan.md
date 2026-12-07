> SUPERSEDED — conductor-model implementation plan. The governing
> vision is `vision2.2.md` (agent-driven model), implemented per
> `plan2.md`. Do not cite this file as authority. Content below
> preserved byte-identical.

# Miniapp Studio — Implementation Vision & Phased Plan

**Goal:** *"Intent is the interface. Software is the outcome."* Users state business intent; coding agents act as the brains; Studio-generated Miniapps are the hands; Studio orchestrates the entire SDLC.
**Grounding:** `interface_consolidated_v3.md` (approved API contract, 2026-12-05), `vision.md` (product vision; see companion review `adv_review_vision.md`), frozen K1–K8/T1 authorities.
**Posture:** Deliver the minimal viable product without sacrificing security. Security is a property of the MVP, not a later phase.
**Format:** Markdown only. This is a plan document; it does not authorize implementation by itself.

---

## 1. North star and operating principles

1. **Intent in, working software out.** The user describes business outcomes in ordinary language. Studio determines architecture, execution class, capabilities, and permissions. The user approves business decisions, never infrastructure configurations.
2. **Brains, conductor, hands.** Coding agents (OpenCode first, Codex/Hermes later via adapters) are replaceable reasoning and implementation labor. Studio is the durable authority and coordinator. Generated Miniapps execute business processes independently — no permanent agent session, no MCP dependency, no Studio process inside the runtime.
3. **Local-first, cloud when it earns its place.** Studio Core runs on the user's machine and is the single authority. Fly Sprites provide isolated agent workspaces; Fly Machines host production Miniapps; Neon hosts application data. Optional always-on behavior comes from a narrowly delegated relay, never from a second Studio (resolves vision finding V-2).
4. **The contract is the acceptance authority.** Generated code is not "done" because it compiles. It is done when it satisfies `interface_consolidated_v3` admission (§3.3), derived-contract comparison (§14), and the applicable §20 conformance suite against real PostgreSQL (resolves vision finding V-8).
5. **Frozen boundaries hold.** No new Kernel primitive, no K9, no second journal/scheduler/effect authority (v3 §24). SG-1, OD-1, OD-2 each require a named ADR proven against real T1/Kernel interfaces before Class C step journaling and Class D generation.
6. **Agents are untrusted workers, not authorities.** Agents cannot grant themselves permissions, approve their own work, touch production credentials, or merge. Every consequential action traces to a human-approved envelope; GitHub human merge remains release authorization.

---

## 2. System architecture — vision concepts to concrete components

| Vision concept | Concrete component | Contract/authority anchor |
|---|---|---|
| Studio control plane | **Studio Core** (local-first Go app): five modules — Intent & Planning, Agent Orchestration, Execution Placement, Lifecycle & Authority, Provider Adapters | T0 authority; vision final answer §6 |
| "Understand / freeze intent" | **Intent Compiler**: NL → **Intent IR** (structured: outcome, entities, data touched, integrations, permissions, budget, acceptance criteria) → **Plan + Approval Envelope** | Vision Priority 3; finding V-4 |
| Harness-neutral generation | **Harness Adapter Contract** + OpenCode adapter first; conformance test suite per harness | Vision answer 1 §5 |
| Agent workspaces | **Builder Sprites**: one persistent project workspace + task-isolated worktrees; dev-scoped connectors only | Fly Sprites; vision Fly decision §2 |
| Production runtime | **Miniapp data plane**: v3-conformant Go app on Fly Machine + Neon Postgres | v3 §2–§17 |
| Integration capability | **Capability layer**: typed T1-style contracts (`SlackNotifier`, `Summarizer`, …) over a constrained transport; MVP = engine-resolved credentials; later = Connector Companion Sprite behind proof gates | v3 §11.2, §11.4; vision Fly decision §3 |
| Evidence & audit | **Evidence store**: plan hashes, per-task agent attribution, validator results, artifact digests, deployment records | Vision locked #4; finding V-10 |
| Maintenance (Phase 6) | **Lifecycle maintenance loop** + optional **Managed Studio Relay** (event reception + bounded task dispatch only) | Vision final answer §4, §9 |
| Interop | **MCP** in three roles (client for agents, agent-facing Studio server, future external endpoint) — an adapter over Studio's Go contracts, never the foundation | Vision MCP answers; §6 of this plan |

**Placement policy (Execution Placement Engine, v1 = policy table, not ML):**

| Activity | Default placement |
|---|---|
| Intent intake, clarification, planning | Local Studio + hosted model inference |
| Repository analysis, implementation, unit tests | Builder Sprite worktree (isolation) |
| DB-touching integration tests | Sprite + isolated Neon branch |
| Security/adversarial test execution | Isolated CI Sprite |
| Production Miniapp + durable workers | Fly Machine |
| Production database | Neon (least-privilege roles — see P-SEC-5) |
| Real-time voice/media | Fly Machine (until streaming proof gates pass) |

---

## 3. The end-to-end workflow (SDLC, one continuous loop)

**3.1 Build flow (fine-grained intent, the MVP golden path):**

1. **Intent intake** — user states intent; Studio classifies fine- vs coarse-grained (MVP: fine-grained only).
2. **Clarify** — Intent Compiler asks only questions that materially change implementation or authorization; produces the Intent IR. Unknowns are marked, never guessed silently.
3. **Plan + approval** — Studio proposes: execution class per operation (v3 §2), reusable capabilities, integration needs, permission set, budget, acceptance criteria. The **user approves the plan**, not the agent's confidence. The approval envelope is frozen and hashed into evidence.
4. **Decompose & dispatch** — Studio builds the task graph (bounded, dependency-aware) and dispatches tasks to the coding agent in an isolated Sprite worktree. Placement decision is recorded. Budget caps attach to each task.
5. **Generate** — the agent implements business logic against the **v3 surface only**: registration forms (`Query`/`Command`/`Job`/`Batch`/`Flow`), `Spec` with `Permission`/`LogicalKey`/`Version`/`Uses`, five verbs at stable sites, declared signals. Studio supplies spec templates, an admission linter (v3 §18.3 scope), and project context; the agent never invents execution mechanics.
6. **Validate (hard gates, all machine-checked)** —
   a. `miniapp contract --check` derived-contract comparison (v3 §14.2);
   b. admission checks (v3 §3.3 list, fail-closed);
   c. conformance subset against real PostgreSQL (identity/ingress convergence §20.1, B re-entry §20.3, Class A bound §20.11, tenant isolation §20.9 for the generated surface);
   d. security suite (P-SEC list below);
   e. budget/lima checks. A timed-out test is unproven, not passing (v3 §20 preamble).
7. **Evidence + PR** — validator outputs, artifact digest, SBOM, and per-task attribution are bound to the PR. Agents prepare the PR; **only a human merges**.
8. **Deploy exact artifact** — Studio provisions Fly Machine + Neon (least-privilege), deploys the digest-pinned merged artifact, verifies health, records deployment evidence.
9. **Handoff** — the user receives the working Miniapp, operating instructions, and evidence. The Miniapp runs independently of Studio and of any agent.

**3.2 Maintain flow (Phase 6):** production signals → Studio classifies issue → diagnosis task dispatched to an isolated Sprite → agent reproduces and proposes a fix → same validation gates → PR → human merge → deploy. Studio maintains the software; the Miniapp keeps executing the business process. When local Studio is offline, the optional relay receives events and dispatches pre-authorized bounded tasks; it can never merge, deploy, or alter policy (finding V-7: emergency-change policy must be explicitly signed before managed mode activates).

**3.3 Agent authority model (normative):**

| Agents MAY | Agents MAY NOT |
|---|---|
| Read repo, docs, approved context; run tests in their worktree | Touch production credentials or secrets stores |
| Request capabilities/environments through Studio | Grant themselves permissions or alter policy |
| Produce diffs, PRs, evidence | Approve their own or another agent's work |
| Report completion with evidence | Merge, deploy, or bypass any gate |

---

## 4. MVP definition

**MVP = Phase 0–4 exit.** One local-first Studio, one harness (OpenCode), fine-grained intents, Class A/B generation, Fly + Neon automated, full security envelope active.

**In scope**
- Golden-path demo intents (the falsifiable MVP test set; finding V-12):
  1. *"Summarize documents I upload"* → `Command` (ingest) + `Job` (summarize via provider `Load` read + record result). Class A+B, one read capability.
  2. *"Notify me on Slack when X happens"* → `Command` (record trigger rule) + `Job` (`Effect` via typed Slack capability) — or Webhook-triggered `Job` if the trigger exists.
- Studio Core lifecycle state machine, Intent Compiler v1 (IR + clarification + plan approval), evidence store, budget gates.
- OpenCode adapter + adapter conformance suite; Builder Sprite with task worktrees; Fly Machine/Neon provisioning automation.
- Generation Acceptance Contract: v3 admission + contract check + conformance subset + security suite.
- Human merge → exact-artifact deploy → health verification → handoff packet.

**Out of MVP (explicitly deferred)**
- Class C (Batch) and Class D (Flow) generation (D additionally blocked on OD-1/OD-2 ADRs).
- Connector Companion Sprite, Fly Connectors in production (MVP uses engine-resolved credentials only), real-time voice/streaming workloads.
- MCP surfaces (Phase 5), second harness, coarse-grained discovery workflows, maintenance relay, remote MCP, multi-user Studio, marketplace/ecosystem.

**Security envelope — non-negotiable from day 1 (the "without sacrificing security" list):**

- **P-SEC-1** No production credentials in Builder Sprites, agent context, prompts, MiniappSpec, logs, or artifacts. MVP integrations resolve credentials at runtime through the engine's constrained transport (v3 §11.2); Fly Connectors are a later optimization, not a dependency.
- **P-SEC-2** Human GitHub merge is the only release authorization; Studio deploys only the digest-pinned merged artifact with provenance (SBOM, signed build, dependency verification).
- **P-SEC-3** T0 authorization for every consequential action; immutable, hashed approval envelope; full audit trail; agents cannot self-authorize (P-SEC covers findings V-6/V-10).
- **P-SEC-4** Tenant isolation by construction: restricted DB roles, RLS, transaction-local tenant context (v3 §5.1); cross-tenant tests through every implemented ingress are part of the conformance subset.
- **P-SEC-5** Neon provisioning enforces least privilege explicitly: roles created via SQL or the non-superuser flag, verified by post-provisioning assertion (`rolname` → membership check); `neon_superuser` default must never be assumed (verified Neon docs; vision caught this — keep it as a hard gate).
- **P-SEC-6** Effect safety without exception: stable EffectID/StepID (v3 §4.2–4.3), K7-governed retries, Unknown reconciled or held, no second journal (SG-1 gate).
- **P-SEC-7** Generated-code admission: v3 §3.3 fail-closed checks + static checker scope (v3 §18.3) run on every generated PR; invalid declarations are never converted to warnings.
- **P-SEC-8** Prompt-injection containment: repository and provider content is untrusted input; agents operate in isolated worktrees with scoped network; capability requests must trace to the approved envelope; adversarial injection tests are part of the security suite.
- **P-SEC-9** Budget gates with kill-on-breach per task and per session; cost is recorded in evidence.

---

## 5. Implementation plan — phases

Each phase has testable exit criteria; no phase ends on assertion.

### Phase 0 — Foundations & gates (start immediately)
**Scope:** v0.1.0 closeout items (existing release gates incl. MCP T2 evidence and BUG-C); canonical vision consolidation (resolves V-1/V-2 — one document, one responsibility statement, one placement table); Intent IR schema v1; evidence-store schema; budget metering design; SG-1/OD-1/OD-2 ADR work *starts* (they gate Class C/D, not the MVP); golden-intent corpus v1 (10–20 intents with expected IR/class/permission outputs).
**Exit criteria:** canonical vision approved; IR schema validated against the corpus by manual annotation; evidence schema round-trips; ADRs drafted with owners.

### Phase 1 — Local-first Studio Core + golden-path skeleton (MVP core)
**Scope:** Studio Core lifecycle state machine (Understand → Design → Plan → Build → Verify → Deliver → Maintain); intent intake + clarification loop backed by the corpus; plan/approval-envelope storage; task graph with bounded parallelism and budget gates; OpenCode harness adapter (start/terminate, structured progress, questions, cancellation, artifacts, session recovery where available) + **adapter conformance suite**; local execution mode; project context store.
**Exit criteria:** a demo intent produces a frozen Intent IR, a human-approved plan, and a completed agent session in a local worktree with evidence recorded end-to-end — no Fly dependency yet.
**Key risk:** adapter protocol gaps (questioning, cancellation, resume) — covered by the conformance suite, not hope (vision answer 1 §5).

### Phase 2 — Generation Acceptance Contract wired to v3 (MVP)
**Scope:** v3 spec templates for `Query`/`Command`/`Job` (Class A/B only in MVP); admission linter (v3 §3.3 + §18.3 scope: forbidden `time.Now`/randomness in replay-relevant paths, undeclared capabilities, unkeyed mutations, missing Version); `miniapp contract --check` integration; conformance subset runner against real PostgreSQL (§20.1 identity/ingress convergence, §20.3 Job re-entry with kill-and-restart, §20.11 Class A bound, §20.9 tenant isolation for the generated surface, §20.13 site/determinism checks); derived-contract fingerprint recorded in evidence.
**Exit criteria:** the two golden-path intents generate code that passes all gates; an intentionally mutated (broken) variant — wrong LogicalKey reuse, undeclared capability, `time.Now` in a replay path, missing Version — is **rejected** by the corresponding gate.
**Key risk:** conformance suite build-out cost; mitigate by scoping to the v3 §20 rows applicable to A/B and reusing existing evalkit authorities.

### Phase 3 — Infrastructure engine: Fly + Neon as one automated substrate (MVP)
**Scope:** Execution Placement Engine v1 (policy table from §2); Builder Sprite lifecycle (persistent project workspace + task worktrees, dev-scoped connector grants only, no production credentials — P-SEC-1); Fly Machine provisioning + health verification; exact-artifact deployment (digest-pinned, provenance: SBOM + signed build + dependency verification — P-SEC-2); Neon project/branch lifecycle, environment separation, least-privilege role provisioning with post-provisioning verification (P-SEC-5), migrations owned by release tooling (v3 §24.6); runtime credential resolution via constrained transport; deployment evidence.
**Exit criteria:** from merged PR to healthy Miniapp on a Fly Machine with a provisioned Neon database, fully automated and evidenced; a deliberate superuser-role attempt fails the provisioning assertion; Builder Sprite contains no production secret material (verified by scan).
**Key risk:** Fly API/CLI drift; mitigate with a thin versioned provider adapter and contract tests.

### Phase 4 — Security hardening & adversarial gate (MVP exit)
**Scope:** adversarial suite over the golden path: cross-tenant isolation through every implemented ingress (§20.9 scope), object-level authorization tests, secret-leak scanning of artifacts/logs/evidence, prompt-injection drills against agent workflows (P-SEC-8), revocation drills (permission revoke mid-effect per v3 §16.3/§20.12), artifact provenance verification, budget-breach kill tests, recovery tests that kill and restart processes (never in-memory fakes, v3 §20 preamble). Red-team the full intent→deploy path; fix findings.
**Exit criteria:** all security gates pass adversarially on the demo intent set; a third party can follow the written handoff and operate the Miniapp without Studio expertise; MVP is declared only after this phase.
**Key risk:** finding a real architectural flaw late; mitigate by running the suite continuously from Phase 2, not once at the end.

### Phase 5 — MCP integration (post-MVP; enabler, not product)
**Scope (in the vision's priority order):**
1. **Agent-facing Studio MCP server** — exposes the internal Go capability contracts to coding agents: `studio.project.context`, `studio.plan.get`, `studio.task.get`, `studio.task.report`, `studio.evidence.submit`, `studio.environment.request`, `studio.approval.request`, `studio.lifecycle.status`. Every tool is scoped per project/phase/task; requesting a capability is not exercising it — Studio's authorization decides (vision: "an agent must not gain GitHub merge authority merely because an MCP server exposes a tool").
2. **Governed MCP client** behind the harness adapter — approved tool catalog (GitHub, Box, Slack-dev, Fly, Neon, testing) with per-project/per-phase permissions; MCP transports approved interactions; T0 still decides (vision MCP answer §4).
3. **Harness portability proof** — a second harness (Codex or Hermes adapter) consumes the same governed capabilities.
**Deferred within MCP:** Studio as remote MCP endpoint for external clients; generated-Miniapp MCP endpoints (optional, only when a business use case warrants; still behind the Miniapp's own auth/tenant/effect contracts — vision MCP answer §3).
**Exit criteria:** a second harness completes a golden-path task using only MCP-mediated Studio capabilities, with permissions enforced identically; tool-catalog grants are denied for anything outside the approval envelope.
**Key risk:** MCP servers under-scoping tools; mitigate by deriving every tool grant from the approval envelope and logging all invocations to evidence.

### Phase 6 — Coarse-grained path, lifecycle maintenance, ecosystem
**Scope (ordered by its own gates):**
1. **Class C (Batch) generation** — source/record/cursor templates (v3 §12), stable snapshot source patterns, per-item re-entry conformance (§20.3.2, §20.6); requires SG-1 ADR resolution.
2. **Class D (Flow) generation** — Flow templates, signals/approvals/timers, version pinning; requires OD-1/OD-2 ADR resolutions (v3 §24.3–24.4). Coarse-grained golden paths (e.g., customer-onboarding automation) land here.
3. **Maintenance loop** — production signal ingestion, diagnosis dispatch, fix validation, PR/merge/deploy; **Managed Studio Relay** only after the emergency-change policy is explicitly signed (V-7).
4. **Connector Companion Sprite** — only after its proof gates pass: Fly6PN Machine→Sprite connectivity/auth/lifecycle, multi-tenant Connector isolation, companion authorization (tenant/app/operation/destination/expiry/replay), connector lifecycle (refresh/revocation), runtime suitability (latency/availability/wake), streaming suitability. Until then the constrained transport remains the integration path.
5. **Capability ecosystem** — reuse library from solved intents; planner retrieval over approved packages; measure reuse rate.
**Exit criteria:** one coarse-grained intent (multi-operation, approval-containing) delivered end-to-end; a production Miniapp is diagnosed and fixed through the maintenance loop with a human-merged PR; Companion gates each have recorded evidence or the Companion stays off.

---

## 6. MCP architecture summary (binding rules)

| Role | Direction | Status | Rule |
|---|---|---|---|
| MCP client | Agents/Studio consume approved external servers | Phase 5 | Governed catalog; per-project/phase grants; discovery ≠ authorization |
| Agent-facing Studio server | Agents consume Studio capabilities | Phase 5 | Adapter over internal Go contracts; scoped per task; all calls audited |
| External remote MCP | World consumes Studio | Deferred | Only after the internal surface is stable; business-level operations only |
| Miniapp MCP endpoints | Miniapps expose business capabilities | Optional, deferred | Behind the Miniapp's own authz/tenant/effect contracts; never a required dependency |

MCP never becomes the control plane, a workflow authority, or an authorization system; Fly's own MCP is beta and explicitly excludes deployment workflows — provisioning stays on Studio's deterministic provider adapters (vision Priority 5).

## 7. Top risks & mitigations

| Risk | Mitigation |
|---|---|
| Intent Compiler misclassifies class/permissions | Golden-intent corpus + plan-approval gate + planner telemetry (V-4); unknowns surfaced, never guessed |
| Harness adapter gaps break orchestration assumptions | Adapter conformance suite before any Fly dependence (Phase 1) |
| Young Fly primitives (Fly6PN, Connector isolation, MCP beta) | None are MVP dependencies; proof gates with recorded evidence before adoption (V-3) |
| Neon superuser default silently over-privileges | SQL/flag-only role creation + post-provisioning assertion (P-SEC-5) |
| Generated code subtly violates the contract | Machine-enforced admission + contract check + conformance gates on every PR (P-SEC-7) |
| Prompt injection via repo/provider content into agents | Isolated worktrees, envelope-traceable capability requests, injection drills (P-SEC-8) |
| Studio bloat | One core, five modules, adapters for everything else; the anti-bloat rule list from the vision final answer §6 stays normative |
| Scope creep in MVP | MVP = the two demo intents end-to-end through Phase 4; everything else waits |

## 8. Measurement (baselines from day 1, targets only from data)

Intent-to-working-app time; technical decisions required from users; successful generation/deployment rate; independent validation pass rate; security conformance rate; recovery-without-intervention rate; cost per delivered Miniapp; capability reuse rate; post-handoff independence. All instrumented from Phase 1 through the evidence store; baselines published at MVP exit before any target is set.

---

**Sequencing rule that governs everything above:** prove one reliable factory for two intents with the full security envelope (Phases 0–4), then make it extensible (Phase 5), then make it general (Phase 6). **The user owns the business intent and consequential approvals. Studio owns the complexity of turning intent into software — build, verify, provision, deploy, and maintain — while coding agents do the reasoning and implementation inside authorized boundaries.**
