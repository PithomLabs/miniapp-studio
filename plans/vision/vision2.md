> SUPERSEDED — provenance only. The governing vision is `vision2.2.md`
> (implemented per `plan2.md`). Do not cite this file as authority.
> Content below preserved byte-identical.

## prompt

let us resolve the complexity once and for all, I want 1) Studio to be local-first, 2) all orchestration state from agent execution result everything that needs to be tracked should be stored in Neon Postgres as part of durable state of the entire system across the entire SDLC, 3) let us decompose implementation as much as possible to agent skills, those are my 3 main requirements, everything else are details, write your implementation plan on how to do this, resolve any conflicts as you see fit per the vision, write in markdown only


## Z


# Miniapp Studio — Local-First + Neon Durable State + Skills Implementation Plan

**Purpose:** Resolve the three governing requirements once, and derive the implementation plan from them:

1. **Studio is local-first** — the control experience and orchestration process run on the user's machine; no always-on cloud brain is required.
2. **All orchestration state is durable in Neon Postgres** — intents, plans, approvals, tasks, agent execution results, evidence, artifacts, deployments, budgets, audit: one durable system of record across the entire SDLC.
3. **Implementation is decomposed into agent skills as far as possible** — the reasoning work of the SDLC (for Studio's own capabilities and for generated Miniapps) lives in versioned skills that coding agents load; Studio Core shrinks to what must be deterministic.

Cross-references: `vision.md` (product vision), `interface_consolidated_v3.md` (approved API contract), `adv_review_vision.md` (findings V-1…V-13), `vision_mvp_implementation_plan.md` (superseded by this document where they differ).
**Format:** Markdown only. This is a plan; it does not authorize implementation by itself.

---

## 1. Decisions made to reconcile the three requirements with the vision

| # | Decision | Resolves |
|---|---|---|
| D-1 | **"Local-first" = local conductor, cloud-durable state.** Local-first governs where the *control process, UX and intelligence dispatch* run and that nothing requires an always-on cloud control *brain*. Neon Postgres is the single durable system of record. During network partitions, the local Studio keeps accepting user input, queues mutations in a local write-ahead outbox, and replays idempotently on reconnect. | Requirement 1 vs 2; vision finding V-2 |
| D-2 | **Studio Core shrinks to the deterministic kernel.** Five modules collapse to four thin responsibilities: (a) lifecycle state machine + Neon writes, (b) policy/authorization (T0 decisions, approval envelopes, budget gates), (c) harness dispatch + task leases, (d) machine validators (contract check, conformance, security suite) and provider adapters. Everything reasoning-shaped moves into skills. | Requirement 3 |
| D-3 | **The intent compiler is a skill, not a bespoke Studio subsystem.** `intent.compile` / `intent.clarify` / `plan.propose` are agent skills whose outputs are structured Intent IR validated and canonicalized by Studio Core into Neon. The golden-intent corpus + mandatory human plan approval remain the acceptance authority (finding V-4). | Vision Priority 3 + finding V-4 |
| D-4 | **Skills teach; validators judge.** Skills encode how to work (v3 templates, procedures, checklists). Machine validators remain the only acceptance authority; agents submit raw validator outputs as evidence and Studio re-verifies. An agent can never report unverified success. | Security; v3 §20, §3.3, §14 |
| D-5 | **Agents never hold Neon credentials.** Agent processes talk to Studio's local task API (localhost, task-scoped short-lived token bound to the attempt and the approval-envelope hash). Studio Core — the only component holding orchestration-DB credentials — performs all writes. Cloud-side workers (relay) hold a restricted role and are bound by signed delegation. | Requirement 2 without weakening P-SEC |
| D-6 | **The optional offline worker is a stateless relay, not a second brain.** With durable state in Neon, "who owns Studio when the computer is off" reduces to: a tiny relay reads pending, pre-authorized tasks from Neon under leases and dispatches bounded agent sessions. It can never approve, merge, deploy, or alter policy. This replaces the earlier "Managed Studio Relay" concept with something an order of magnitude smaller. | Vision final answer §9; finding V-7 |
| D-7 | **The Studio Orchestration Store is not a second business-effect journal.** It records the *factory's* lifecycle (intent → plan → tasks → evidence → release). Business execution state of generated Miniapps stays in each Miniapp's own Neon project/branch under K5–K8. The vision's "no parallel durable workflow authority" rule applies to business execution, not to Studio's own orchestration records. | Vision locked #6/#7 vs requirement 2 |
| D-8 | **Placement table updated:** "Studio orchestrator on an always-on Fly Machine" (from the vision's Fly answer) is dropped. Fly Machines host production Miniapps; Sprites host builder/CI/connector workloads; the relay is the only always-on Studio-side component, optional. | Vision conflict V-2 |

---

## 2. Resolved architecture

```
User (local machine)
  │  intent, approvals, progressive disclosure
  ▼
Studio Core (local-first Go app, thin deterministic kernel)
  ├─ lifecycle state machine ──────── writes ──► Neon Postgres (Studio Orchestration Store, SOS)
  ├─ policy / authz / budget gates                (intents, plans, approvals, tasks, attempts,
  ├─ harness dispatch (OpenCode adapter)           agent_events, evidence, artifacts, PRs,
  ├─ machine validators (contract check,           deployments, budget_ledger, audit_log)
  │   conformance, security suite)
  ├─ placement engine (local | Sprite | Machine)
  └─ local task API (localhost, task-scoped tokens) ◄─ agent sessions read/write through this only
  │
  ├─► Coding agents as brains: OpenCode / Codex / Hermes
  │     └─ load versioned SKILLS (studio-skills/ repo, pinned per dispatch)
  │     └─ execute in Builder Sprite worktrees (or locally for light tasks)
  │
  ├─► Fly Machines (production Miniapps)  ── per-app Neon project/branch (business state, K5–K8)
  └─► Optional relay (stateless Neon worker, signed delegation, dispatch-only)
```

**State ownership (single source of truth):**

| Kind of state | Owner | Store |
|---|---|---|
| Intent, IR, clarifications, plans, approval envelopes | Studio Core | SOS `intents`, `plans` (Neon) |
| Task graph, attempts, leases, structured progress | Studio Core (+ relay dispatch) | SOS `tasks`, `task_attempts`, `agent_events` (Neon) |
| Evidence (validator outputs, digests, SBOM) | Studio Core validators | SOS `evidence`, `artifacts` (Neon) |
| Release records (PR, merge actor, deployment, health) | Studio Core | SOS `prs`, `deployments` (Neon) |
| Budgets and costs | Studio Core | SOS `budget_ledger` (Neon) |
| Audit (who did what, human/agent/studio/relay) | Studio Core | SOS `audit_log` (Neon, append-only) |
| Miniapp business state | Each generated Miniapp | Its own Neon project/branch (K5–K8) — never in SOS |
| Agent reasoning context | Transient in the agent session | Not durable state; only results/events are persisted |

---

## 3. The Studio Orchestration Store (SOS) on Neon

### 3.1 Schema v1 (studio schema, one Neon project: `studio-orchestration`)

- `projects(id, name, owner, created_at)`
- `intents(id, project_id, raw_text, ir jsonb, status[received|clarifying|ready|superseded], created_at)`
- `clarifications(id, intent_id, question, answer, material, answered_by, created_at)`
- `plans(id, intent_id, plan_doc, envelope jsonb, envelope_hash, status[pending|approved|rejected|amended], approved_by, approved_at)`
- `tasks(id, plan_id, seq, type, skill_ref, status[pending|ready|running|blocked|done|failed|cancelled], depends_on[], placement, budget jsonb, lease{worker_id, fencing_token, expires_at})`
- `task_attempts(id, task_id, harness, skill_version, session_ref, started_at, ended_at, result, exit_reason, cost jsonb)`
- `agent_events(attempt_id, seq, ts, kind, payload jsonb)` — append-only structured progress
- `evidence(id, task_id, kind[contract_check|conformance|security|provenance|test], validator_version, verdict, payload jsonb, created_at)`
- `artifacts(id, digest, sbom_ref, signed_by, created_at)`
- `prs(id, task_id, repo, pr_number, head_sha, merge_sha, merged_by, merged_at)`
- `deployments(id, project_id, artifact_digest, target, status, health jsonb, deployed_at, evidence_ref)`
- `maintenance_events(id, project_id, signal, classification, disposition)`
- `budget_ledger(id, scope, metric, limit, used, breached_at)`
- `audit_log(id, actor_type[human|agent|studio|relay], actor_id, action, object, envelope_hash, ts)` — append-only
- `outbox(id, idempotency_key, mutation jsonb, status[pending|replayed], created_at, replayed_at)` — partition-tolerance support

### 3.2 Durable-state semantics

- **Transitions are transactional:** every state change (task ready→running, attempt result, evidence verdict, approval, deployment) commits together with its `agent_events`/`audit_log` rows. No transition exists without an audit row.
- **Leases with fencing tokens** govern concurrency among local Studio, relay, and CI workers: only the lease holder may advance its task; a stale lease write fails on token mismatch. Approvals, deploys, and policy changes are exempt — they are human/Studio-Core-only, never worker-claimable.
- **Outbox for partitions:** local Studio records user-facing mutations to the outbox first when Neon is unreachable, replays with idempotency keys on reconnect; conflicts resolve by envelope/version check, never by blind overwrite. Reads degrade to the last cached project view (clearly marked stale). Durable truth remains Neon — the outbox is transport recovery, not a second database of record.
- **Branching and roles:** SOS lives in a dedicated Neon project. Per generated Miniapp: dev branch for tests, production branch at deploy. Roles: `studio_core` (RW on studio schema), `studio_worker` (claim/lease + evidence insert only; no approvals, no plan writes), `relay` (same as worker + dispatch flags, requires a valid signed delegation row), `auditor` (read-only). Generated Miniapps get their own least-privilege roles — created via SQL or the non-superuser flag with a post-provisioning assertion; `neon_superuser` must never be assumed (verified Neon docs; P-SEC-5 carries over).

---

## 4. Skills architecture

### 4.1 Anatomy

A skill is a versioned directory in the `studio-skills/` repo (SKILL.md convention): frontmatter (name, version, task_types, inputs, outputs, `tools_allowed`, `validators_invoked`, stop conditions, escalation triggers) + procedure body (v3 registration-form templates, verb/identity/LogicalKey checklists, conformance runbook, evidence format). Skills are code: human-reviewed via PR, semver'd, fingerprinted, and **pinned per dispatch** (`task.skill_ref = name@version`, recorded on `task_attempts`).

### 4.2 Initial catalog (SDLC steps → skills)

| Skill | Purpose | Phase |
|---|---|---|
| `intent.compile` | Raw intent + clarification answers → structured Intent IR; unknowns marked, never guessed | 1 |
| `intent.clarify` | Only materially-relevant questions (implementation- or authorization-changing) | 1 |
| `plan.propose` | Execution class per operation (v3 §2), reusable capabilities, permissions, budget, acceptance criteria → plan + envelope | 1 |
| `repo.investigate` | Repository/capability discovery for a bounded task | 1 |
| `miniapp.scaffold` | v3-conformant project skeleton (handlers, Spec, signals, config) | 2 |
| `miniapp.implement.query / .command / .job` | Business logic on the v3 surface only: registration forms, five verbs at stable sites, identity, LogicalKeys, Version discipline | 2 |
| `miniapp.test.conformance` | Run the conformance suite, interpret failures, propose bounded fixes (suite itself is machine-run) | 2 |
| `miniapp.security.prepare` | Assemble artifacts/inputs for the security suite (suite remains Studio-owned) | 2 |
| `pr.prepare` | Diff hygiene, evidence binding, PR description with provenance | 2 |
| `ops.diagnose` | Production diagnosis: reproduce, localize, propose fix → same PR path | 6 |
| `skills.author` | Meta-skill for proposing new skills (proposals only; human review required) | 0 |

### 4.3 Governance rules (normative)

1. Skills **cannot relax the contract**: anything a skill says that contradicts v3 or the security envelope is void; validators win.
2. `tools_allowed` per skill ⊆ the task's granted capabilities; Studio lints this at dispatch. A capability request that does not trace to the approval envelope is denied and audited (prompt-injection containment, P-SEC-8).
3. Skill version is pinned at dispatch; attempts record `skill_version` so evidence is reproducible.
4. Agents may **propose** skill edits through PRs; they can never self-approve a skill, a plan, a task, or a PR.
5. New capability = new skill first, core code only when determinism demands it (validators, dispatch, state machine, adapters).

### 4.4 Division of labor

| Layer | Nature | Examples |
|---|---|---|
| Agent skills | Reasoning (the brains) | intent compilation, clarification, planning, implementation, diagnosis, test interpretation |
| Studio Core | Deterministic authority (the conductor) | state machine, authz/policy, budget gates, leases/dispatch, deployment, audit |
| Machine validators | Acceptance (never skill-executed alone) | `miniapp contract --check` (v3 §14), admission checks (§3.3, §18.3), conformance suite (§20) against real PostgreSQL, security suite |

---

## 5. The workflow, expressed as Neon state transitions + skill invocations

1. **Intent** → `intents(status=received)` → skill `intent.compile` / `intent.clarify` attempts (each an `task_attempts` + `agent_events` stream) → IR written by Studio → `intents(status=ready)`.
2. **Plan & approval** → skill `plan.propose` → `plans(status=pending, envelope_hash)` → **human approves** (`status=approved`, actor=human in audit) → task graph materialized (`tasks(status=ready)`).
3. **Dispatch** → Studio claims tasks per dependencies via leases → dispatches the harness with `skill_ref@version` + task-scoped token → `tasks(status=running)`, `task_attempts` open; agent progress streams to `agent_events`; budget metering to `budget_ledger` (kill-on-breach enforced by Studio).
4. **Validate** → agent runs validators as tools and submits raw outputs → Studio re-verifies and writes `evidence` → all gates green, else `tasks(status=failed)` with diagnosis info.
5. **Release** → skill `pr.prepare` → `prs` row → **human merges** (`merged_by` ≠ agent, audited) → artifact digest + SBOM (`artifacts`) → Studio provisions (Fly Machine + per-app Neon, least-privilege assertion) → deploys the digest-pinned artifact → `deployments` + health evidence.
6. **Handoff** → evidence bundle exported from SOS; the Miniapp runs independently of Studio and of any agent session.
7. **Maintain (Phase 6)** → signals → `maintenance_events` → diagnosis tasks via `ops.diagnose` → same gates → PR → human merge → redeploy. If local Studio is offline, the stateless relay (D-6) claims only pre-authorized dispatch-capable tasks under signed delegation.

---

## 6. Security posture under this architecture

The prior security envelope carries over in full (P-SEC-1…P-SEC-9 from the previous plan: no production credentials in builders or agent context; human merge as sole release authorization; T0 authorization for consequential actions; tenant isolation with RLS and restricted roles; least-privilege Neon provisioning with assertion; effect safety per v3 §4/§19 with no second journal; fail-closed admission on every PR; prompt-injection containment; budget kill-switches). Neon-centralized state adds four specific properties:

- **N-1** Agents hold no SOS credentials; every agent write goes through the local task API with a task-scoped token bound to attempt + envelope hash. Direct DB access from agent processes is denied and audited if attempted.
- **N-2** The SOS stores no secrets — connection credentials live in the local Studio environment; provider credentials are engine-resolved at runtime (v3 §11.2). Evidence/artifacts store digests and outputs, never token material.
- **N-3** Role separation inside Neon (`studio_core` / `studio_worker` / `relay` / `auditor`) means even a compromised worker cannot approve, amend plans, or touch other projects' rows.
- **N-4** Append-only `audit_log` + `agent_events` give a complete, queryable record of who/what did what across the SDLC — the audit trail *is* a Neon query, which also satisfies the vision's evidence requirements.

---

## 7. Phased implementation plan (skills-first)

Each phase ships capabilities as **skills first**, core increments only where determinism requires. Exit criteria are testable; no phase ends on assertion.

### Phase 0 — Foundations: SOS + skill governance
**Scope:** SOS schema v1 + migrations + role separation (§3.1–3.2); outbox and audit; `studio-skills/` repo with authoring governance, linting (`tools_allowed` ⊆ grants), and `skills.author`; golden-intent corpus v1 (10–20 intents with expected IR/class/permissions); canonical vision consolidation (V-1/V-2) noting D-1/D-8.
**Exit:** SOS round-trip test (every transition audited); network-partition test (kill connectivity mid-flow, outbox replays idempotently, zero lost transitions); two skills pass human review with pinned fingerprints.

### Phase 1 — Local-first conductor + intent skills (MVP core)
**Scope:** Studio Core minimal build: Neon connection + lifecycle state machine; task engine with leases/fencing; OpenCode harness adapter + adapter conformance suite; local task API with task-scoped tokens (D-5); placement policy table; local UI (CLI/localhost web) with progressive disclosure; skills `intent.compile`, `intent.clarify`, `plan.propose`, `repo.investigate`; envelope approval flow; budget gates.
**Exit:** one demo intent → IR → human-approved plan → task graph in Neon, all attempts/events/evidence recorded; adapter conformance suite passes (questioning, cancellation, artifacts); offline outbox path exercised end-to-end.
**Risks:** adapter protocol gaps (mitigated by conformance suite, not hope); Neon latency on the interactive path (mitigated by local cache of read views; writes remain authoritative).

### Phase 2 — Generation skills + machine gates (MVP)
**Scope:** skills `miniapp.scaffold`, `miniapp.implement.query/.command/.job`, `miniapp.test.conformance`, `miniapp.security.prepare`, `pr.prepare`; validator integration: admission linter (v3 §3.3 + §18.3), `miniapp contract --check` (§14), conformance subset against real PostgreSQL (§20.1 identity/ingress convergence, §20.3 Job re-entry with kill-and-restart, §20.11 Class A bound, §20.9 tenant isolation, §20.13 site/determinism); per-app Neon dev branches; skill-pinning enforcement; evidence re-verification by Studio.
**Exit:** the two golden-path intents (document summarizer = Command+Job+Load read; Slack notifier = Command+Job+Effect) generate code that passes all gates and produces a PR with bound evidence; deliberately mutated variants (wrong LogicalKey reuse, undeclared capability, `time.Now` in a replay path, missing Version, out-of-scope skill/tool request) are each **rejected** with an audit row.

### Phase 3 — Infrastructure engine: Fly + Neon automation (MVP)
**Scope:** Builder Sprite lifecycle (persistent project workspace + task-isolated worktrees; dev-scoped grants only; no production credentials); Fly Machine provisioning + health verification; exact-artifact deployment (digest-pinned, SBOM, signed build, dependency verification); per-app Neon provisioning with least-privilege role assertion; migrations owned by release tooling (v3 §24.6); `deployments` records + health evidence.
**Exit:** merged PR → healthy Miniapp on Fly Machine with provisioned Neon, fully automated and evidenced; a superuser-role provisioning attempt fails the assertion; Builder Sprite scan shows no production secret material.

### Phase 4 — Adversarial security gate (MVP exit)
**Scope:** adversarial suite over the golden path: cross-tenant isolation through every implemented ingress, object-level authorization tests, secret-leak scanning of SOS rows/artifacts/logs, prompt-injection drills against skill-driven agent workflows, revocation drills (permission revoked mid-effect per v3 §16.3/§20.12), token-scope escalation attempts against the local task API, budget-breach kill tests, kill-and-restart recovery tests (real Postgres, never in-memory fakes). Red-team the full intent→deploy path; fix findings.
**Exit:** all security gates pass adversarially on the demo set; skill-pinning and API-scope enforcement demonstrated under attack; **MVP declared only after this phase.**

### Phase 5 — MCP surface over the SOS
**Scope:** the agent-facing Studio MCP server as a thin view over Neon state and the local task API: `studio.project.context`, `studio.plan.get`, `studio.task.get`, `studio.task.report`, `studio.evidence.submit`, `studio.environment.request`, `studio.approval.request`, `studio.lifecycle.status` — each scoped per project/phase/task, all invocations audited; governed MCP client catalog behind the harness adapter; second-harness portability proof (Codex or Hermes consuming the same capabilities).
**Exit:** a second harness completes a golden-path task through MCP-mediated capabilities with identical permission enforcement; grants outside the approval envelope are denied and audited. (Remote MCP endpoint for external clients and optional Miniapp MCP endpoints remain deferred.)

### Phase 6 — Coarse-grained path, maintenance loop, ecosystem
**Scope (gated in order):** Class C Batch generation (requires SG-1 ADR; per-item re-entry conformance §20.3.2/§20.6); Class D Flow generation (requires OD-1/OD-2 ADRs; signals/approvals/timers, version pinning); `ops.diagnose` skill + maintenance loop with the same gates; **stateless relay** (D-6) enabled only after an explicit signed emergency-change policy (V-7) — dispatch-only, never approving; Connector Companion Sprite only after its proof gates (Fly6PN connectivity/auth, multi-tenant Connector isolation, companion authorization, connector lifecycle, runtime and streaming suitability) — constrained transport remains the integration path until then; capability reuse library measured by reuse rate.

---

## 8. Conflict-resolution register (what changed and why)

- **C-1:** "Local-first vs Neon state" → D-1: local conductor + cloud-durable state + outbox partition tolerance. Local-first now means "no always-on cloud *brain* required," not "local disk is the system of record."
- **C-2:** The earlier "Managed Studio Relay" shrinks to a stateless Neon worker (D-6) — it reads pending tasks and dispatches; there is no second orchestration brain anywhere.
- **C-3:** "Skills as far as possible vs machine authority" → D-4: all reasoning is skill-shaped; acceptance is exclusively machine validators; agent-reported success is never accepted without stored validator output.
- **C-4:** Intent Compiler as a Studio subsystem → now skills (D-3) with corpus-based evaluation and the human plan gate — resolving review finding V-4 at lower core cost.
- **C-5:** "Studio control plane on an always-on Fly Machine" (vision Fly answer) → dropped per D-8; only the optional relay is cloud-hosted, and it is dispatch-only.
- **C-6:** SOS vs "no parallel durable workflow authority" → D-7: the frozen rule governs business execution; Studio's factory lifecycle records are a separate domain with their own safety contracts (leases, fencing, audit).
- **C-7:** Evidence store ambiguity → resolved as SOS tables with role separation and append-only audit (N-3/N-4), replacing the vaguely-placed "evidence store" of the prior plan.
- **C-8:** MCP positioning → simplified: the MCP server is a thin adapter over Neon state and the task API rather than a separate integration layer; timing unchanged (Phase 5, post-golden-path).

## 9. Top risks

| Risk | Mitigation |
|---|---|
| Neon on the interactive path feels slow | Local read cache for UX; writes authoritative; SOS access is bounded and indexed |
| Outbox replay conflicts after partitions | Idempotency keys + envelope/version checks; conflicts surface for human resolution, never silent overwrite |
| Skills drift from the v3 contract | Skills are versioned code under human review; validators win on any conflict; conformance gates catch drift on every PR |
| Agent over-reach via skills | Skill pinning + `tools_allowed` linting + task-scoped tokens + audited denials |
| Lease/token bugs under concurrent workers | Fencing tokens, lease expiry, dedicated conformance tests for concurrent claim/steal scenarios |
| SOS becomes a secret sprawl point | N-2 prohibition + periodic secret-leak scans of all SOS rows and artifacts |

## 10. Deltas vs `vision_mvp_implementation_plan.md`

This document supersedes the prior plan where they differ: Studio Core five modules → four thin kernel responsibilities (D-2); evidence store → SOS tables on Neon; intent compiler → skills; relay → stateless Neon worker; MVP definition, phases 0–4 sequencing, security envelope (P-SEC-1…9), v3 acceptance wiring, MCP phasing, and the golden-path demo intents are **carried over unchanged in substance**, re-expressed through the Neon state model and the skill catalog.



## DeepSeek

# Miniapp Studio: Implementation Plan for Local-First, Neon-Durable, Skill-Decomposed Architecture

## Part 1 — The Three Requirements, Restated and Conflicts Resolved

### 1.1 Requirement 1: Studio is local-first

**What this means:** Studio is a Go binary running on the user's laptop. The primary interaction model does not require provisioning any cloud control plane. Users run `studio` commands locally and interact through a local interface.

**Conflict resolved:** The vision proposed an optional "Managed Relay" for always-on maintenance. This is unnecessary. If state is in Neon (Requirement 2), then:

- The local Studio binary is the primary orchestration surface.
- The same binary, deployed to a Fly Machine, becomes the always-on maintenance orchestrator.
- Both instances share Neon state. No special "Relay" component is needed.
- The user gets always-on capability by running the *same* Studio in a different place, not by adopting a new subsystem.

The "local-first" default means: **Studio does not require cloud compute to function.** State durability is provided by Neon; orchestration compute is wherever the user runs Studio.

### 1.2 Requirement 2: All orchestration state in Neon Postgres

**What this means:** Every durable fact about the SDLC — intent packets, plans, skill invocations, agent sessions, validation results, deployments, costs, approvals, audit events — lives in Neon Postgres. Neon is the single source of truth.

**Conflict resolved:** Roadmap8.3 specified "Postgres" for Studio's durable state without naming a provider. Neon is Postgres. This is not a change; it is a clarification of what was already specified.

**Conflict resolved (roadmap8.3 vs vision):** Roadmap8.3 specified Studio runs on Fly Machines with `auto_stop` disabled. Vision.md argued for local-first. **Resolution:** Studio is a stateless binary that can run anywhere. The default deployment is local. Always-on maintenance is opt-in via deploying the same binary to Fly Machines. Both instances read/write Neon as the authority. The Fly Machine deployment is not a different Studio — it is the same binary, on different compute.

**Conflict resolved (Managed Relay):** No Managed Relay is needed. Any Studio instance (local laptop, cloud Fly Machine, a CI runner) can resume work because state is in Neon.

### 1.3 Requirement 3: Decompose implementation into agent skills

**What this means:** The SDLC is not a monolithic "implement Miniapp" task. It is a composition of small, focused, versioned agent skills. Each skill has one responsibility, defined input/output, and is independently invokable.

**Conflict resolved (phases vs skills):** The vision proposed six phases (INTENT → DESIGN → BUILD → VERIFY → DELIVER → MAINTAIN). The user asked for skills as the primary unit. **Resolution:** Skills are the only execution unit. "Phases" become *logical groupings of skills* in the DAG — organizational shorthand, not a first-class engine concept.

**Conflict resolved (agent composes vs Studio composes):** Skills can compose freely, but Studio validates the composition. For MVP, the skill DAG is predetermined per Miniapp class. Post-MVP, an agent drafts the skill DAG and the user approves it before Studio executes it.

### 1.4 Resolved architecture in one sentence

> **Studio is a stateless Go binary that reads and writes Neon as the single source of truth for the entire SDLC, and executes the SDLC by sequentially invoking versioned agent skills whose invocation state, outputs, costs, and audit trails are all persisted to Neon.**

That is the whole design.

---

## Part 2 — Architecture Overview

```
┌──────────────────────────────────────────────────────────────┐
│  USER (laptop)                                               │
│    Runs `studio intent "..."` and `studio approve ...`       │
└──────────────────────────┬───────────────────────────────────┘
                           │
                           ▼
┌──────────────────────────────────────────────────────────────┐
│  LOCAL STUDIO (Go binary, stateless)                         │
│    • Reads/writes Neon for all state                         │
│    • Invokes agent harness (OpenCode) via MCP                │
│    • Invokes Fly/Neon APIs via typed adapters                │
│    • Executes skill DAG sequentially                         │
│    • Renders progress and approvals to user                  │
└──────────┬──────────────────────────────────────┬────────────┘
           │                                      │
           │ SQL                                  │ MCP + API calls
           ▼                                      ▼
┌────────────────────────┐         ┌────────────────────────────┐
│ NEON POSTGRES          │         │ EXTERNAL SYSTEMS           │
│ (single source of      │         │  • OpenCode (agent)        │
│  truth)                │         │  • Fly Machines (deploy)   │
│                        │         │  • Fly Sprites (isolated)  │
│  Tables:               │         │  • GitHub (source)         │
│  • intents             │         │  • Neon API (provision)    │
│  • skill_dags          │         └────────────────────────────┘
│  • skill_definitions   │
│  • skill_invocations   │         (No cloud control plane.
│  • agent_sessions      │          No relay. No always-on
│  • plans               │          Studio required.)
│  • approvals           │
│  • validations         │
│  • deployments         │
│  • costs               │
│  • audit_events        │
│  • handoffs            │
│                        │
│  Also:                 │
│  • Miniapp DBs         │
│    (per-Miniapp)       │
└────────────────────────┘
```

**Key properties:**

- **Local Studio is stateless.** All durable state is in Neon. Any Studio instance can pick up where another left off.
- **Skills are the execution unit.** Each skill invocation is one row in Neon.
- **Skills are versioned and stored in Neon.** The skill catalog itself is durable state.
- **Agent invocation is per-skill.** No persistent agent session across skills. Continuity comes from Neon state.
- **No cloud control plane required.** Only Neon (state) and Fly (deployed Miniapps) are in the cloud.

---

## Part 3 — The Three Subsystems

### 3.1 Subsystem 1 — The Neon Schema (SDLC State Model)

All durable state lives in one Neon project with one database (or a small number of databases for separation). The schema is the contract for what "the SDLC state" means.

```sql
-- ====================================================================
-- Intent and planning
-- ====================================================================

CREATE TABLE intents (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         text NOT NULL,
    tenant_id       text NOT NULL,
    intent_text     text NOT NULL,
    class_hint      text,              -- nullable: A/B/C/D or NULL (agent decides)
    budget_cents    int NOT NULL,      -- hard ceiling
    created_at      timestamptz NOT NULL DEFAULT now(),
    frozen_at       timestamptz NOT NULL DEFAULT now(),  -- immutable after this
    state           text NOT NULL,     -- INTENT_FROZEN | RUNNING | COMPLETED | FAILED | ABANDONED
    UNIQUE (tenant_id, id)
);

CREATE TABLE skill_dags (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    dag_json        jsonb NOT NULL,    -- ordered skill list with dependencies
    created_at      timestamptz NOT NULL DEFAULT now(),
    approved_at     timestamptz,       -- null until user approves
    approved_by     text,
    UNIQUE (intent_id)
);

CREATE TABLE plans (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    plan_hash       text NOT NULL,
    plan_json       jsonb NOT NULL,
    summary_text    text NOT NULL,     -- plain-English rendering
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (intent_id, plan_hash)
);

CREATE TABLE approvals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    plan_id         uuid REFERENCES plans(id),
    approval_type   text NOT NULL,     -- PLAN_APPROVAL | DEPLOY_APPROVAL | ...
    approved_at     timestamptz NOT NULL DEFAULT now(),
    approved_by     text NOT NULL,
    subject_digest  text NOT NULL,     -- hash of what was approved
    UNIQUE (intent_id, approval_type, subject_digest)
);

-- ====================================================================
-- Skill catalog (versioned)
-- ====================================================================

CREATE TABLE skill_definitions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name            text NOT NULL,     -- e.g., "code.handler"
    version         text NOT NULL,     -- semver
    spec_json       jsonb NOT NULL,    -- input/output schema, prompt template,
                                       -- placement, permissions, validation rules
    created_at      timestamptz NOT NULL DEFAULT now(),
    deprecated_at   timestamptz,
    UNIQUE (name, version)
);

-- ====================================================================
-- Skill execution (the heart of the system)
-- ====================================================================

CREATE TABLE skill_invocations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    skill_name      text NOT NULL,
    skill_version   text NOT NULL,
    sequence_num    int NOT NULL,      -- position in DAG
    state           text NOT NULL,     -- PENDING | RUNNING | SUCCEEDED | FAILED | HELD
    input_json      jsonb NOT NULL,
    output_json     jsonb,             -- null until success
    failure_reason  text,
    agent_session_id uuid,             -- references agent_sessions
    started_at      timestamptz,
    completed_at    timestamptz,
    cost_cents      int DEFAULT 0,
    UNIQUE (intent_id, sequence_num)
);

CREATE TABLE agent_sessions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    skill_invocation_id uuid NOT NULL REFERENCES skill_invocations(id),
    harness         text NOT NULL,     -- "opencode" for MVP
    external_id     text,              -- harness-assigned session ID
    started_at      timestamptz NOT NULL DEFAULT now(),
    ended_at        timestamptz,
    state           text NOT NULL      -- RUNNING | ENDED | CRASHED
);

-- ====================================================================
-- Validation
-- ====================================================================

CREATE TABLE validations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    skill_invocation_id uuid NOT NULL REFERENCES skill_invocations(id),
    validator_name  text NOT NULL,     -- "go-build" | "kerneltest" | "tenant-isolation" | ...
    passed          boolean NOT NULL,
    evidence_json   jsonb,             -- captured output, logs, exit codes
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- ====================================================================
-- Deployment and handoff
-- ====================================================================

CREATE TABLE deployments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    miniapp_name    text NOT NULL,
    neon_branch_id  text,
    fly_machine_id  text,
    commit_sha      text NOT NULL,
    deployed_at     timestamptz NOT NULL DEFAULT now(),
    health_status   text NOT NULL,     -- HEALTHY | UNHEALTHY | UNKNOWN
    url             text
);

CREATE TABLE handoffs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    deployment_id   uuid NOT NULL REFERENCES deployments(id),
    packet_json     jsonb NOT NULL,    -- URL, source, README, cost, operator
    handed_off_at   timestamptz NOT NULL DEFAULT now()
);

-- ====================================================================
-- Cost and audit
-- ====================================================================

CREATE TABLE costs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       uuid NOT NULL REFERENCES intents(id),
    category        text NOT NULL,     -- AGENT_TOKENS | FLY_COMPUTE | NEON_COMPUTE
    amount_cents    int NOT NULL,
    recorded_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_events (
    id              bigserial PRIMARY KEY,
    intent_id       uuid REFERENCES intents(id),
    event_type      text NOT NULL,     -- SKILL_STARTED | SKILL_FAILED | APPROVAL_GRANTED | ...
    actor           text NOT NULL,     -- user_id or "system"
    details_json    jsonb,
    created_at      timestamptz NOT NULL DEFAULT now()
);
```

**Design properties:**

- Every SDLC action leaves a durable trace.
- Any Studio instance can resume by reading these tables.
- Multi-tenant safety via `tenant_id` on intents and downstream tables.
- Cost is tracked per intent, per category.
- Audit log is append-only.

### 3.2 Subsystem 2 — The Skill System

A skill is a declarative spec plus an agent prompt. It is versioned and stored in Neon (`skill_definitions.spec_json`).

**Skill spec format:**

```yaml
# skill_definitions.spec_json shape
name: code.handler
version: 1.0.0
description: Implement the main handler for a Miniapp

placement: sprite          # local | sprite | machine (used in Phase 5)
budget_cents_max: 200      # per-invocation cap

inputs:
  plan_hash:     { type: string, required: true }
  template:      { type: string, required: true }
  target_files:  { type: "[]string", required: true }
  class:         { type: string, required: true }   # "A" | "B" | "C" | "D"

outputs:
  files_changed:   { type: "[]string" }
  code_hash:       { type: string }
  tests_added:     { type: bool }
  admission_pass:  { type: bool }

permissions:
  file_read:  ["miniapp/**"]
  file_write: ["miniapp/**"]

validation_rules:
  - name: go-build
    kind: command
    command: "cd miniapp && go build ./..."
  - name: go-test
    kind: command
    command: "cd miniapp && go test ./..."
  - name: admission
    kind: studio-check
    check: v3-admission
  - name: no-effect-in-query
    kind: studio-check
    check: forbid-verb
    verb: Effect
    class: A

prompt_template: |
  You are implementing the main handler for a Miniapp.

  Context:
    - Plan: {plan_hash}
    - Class: {class}
    - Template:
      {template}
    - Target files: {target_files}

  Constraints:
    - Use the v3 API registration form for class {class}
    - Do NOT use verbs that are forbidden for class {class}
    - Do NOT write outside miniapp/
    - Write tests
    - Run go build and go test before declaring done

  Return JSON:
    {
      "files_changed": [...],
      "code_hash": "...",
      "tests_added": true|false,
      "admission_pass": true|false,
      "notes": "..."
    }
```

**The skill catalog (MVP):**

| Skill name | Purpose | Placement |
|---|---|---|
| `intent.extract` | Parse free-text intent into structured `Intent` object (class, entities, verbs, integrations) | local |
| `intent.clarify` | Ask up to 3 clarifying questions if intent is ambiguous | local |
| `plan.draft` | Produce an implementation plan + skill DAG | local |
| `plan.validate` | Validate plan against v3 API (class valid, required skills present, no forbidden combinations) | local |
| `code.scaffold` | Generate Miniapp skeleton from template | sprite |
| `code.handler` | Implement handler logic | sprite |
| `code.test` | Write tests | sprite |
| `code.lint` | Run go vet, gofmt, import analysis | local |
| `validate.build` | Run go build | local |
| `validate.conformance` | Run kerneltest | local |
| `validate.isolation` | Cross-tenant probe | local |
| `deploy.neon` | Create dev branch, run migrations | local |
| `deploy.fly` | Deploy merged commit to Fly Machine, health check | local |
| `deploy.handoff` | Emit handoff packet | local |
| `maintain.diagnose` | Detect issue, produce diagnosis | sprite |
| `maintain.fix` | Propose fix, open PR | sprite |

For MVP, only `intent.extract`, `plan.draft`, `code.scaffold`, `code.handler`, `code.test`, `validate.build`, `validate.conformance`, `validate.isolation`, `deploy.neon`, `deploy.fly`, `deploy.handoff` are implemented.

**Skill DAG for Class A Miniapp (MVP):**

```
intent.extract
  → plan.draft
  → [USER APPROVES PLAN]
  → code.scaffold
  → code.handler
  → code.test
  → validate.build
  → validate.conformance
  → validate.isolation
  → [USER MERGES PR]
  → deploy.neon
  → deploy.fly
  → deploy.handoff
```

Fixed DAG for MVP. Post-MVP, `plan.draft` can produce a custom DAG that the user approves.

### 3.3 Subsystem 3 — The Local Studio Binary

A single Go binary with these commands:

```
studio intent "<text>"           # create a new intent
studio list                      # show intents and their state
studio status <intent-id>        # detailed SDLC state
studio approve <intent-id>       # approve plan or pending decision
studio resume <intent-id>        # resume interrupted work
studio logs <intent-id>          # stream audit events
studio cost <intent-id>          # cost breakdown
```

**The orchestration loop (the entire engine, ~50 lines of Go):**

```go
func RunSDLC(ctx context.Context, store *Store, agent *AgentClient, intentID uuid.UUID) error {
    for {
        // Find the next skill to run (highest sequence_num that is PENDING)
        next, err := store.NextPendingSkill(ctx, intentID)
        if errors.Is(err, ErrNoPendingSkills) {
            return store.MarkIntentCompleted(ctx, intentID)
        }

        // Assemble input from Neon state
        input, err := store.AssembleSkillInput(ctx, next)
        if err != nil { return err }

        // Persist that we're starting
        if err := store.MarkSkillRunning(ctx, next.ID, input); err != nil {
            return err
        }

        // Invoke the agent for this one skill
        output, cost, err := agent.InvokeSkill(ctx, next.SkillName, next.SkillVersion, input)

        // Persist the outcome
        if err != nil {
            _ = store.MarkSkillFailed(ctx, next.ID, err.Error())
            _ = store.RecordAudit(ctx, intentID, "SKILL_FAILED", "system", map[string]any{"skill": next.SkillName})
            return err
        }

        // Validate the output
        if err := RunValidation(ctx, next, output); err != nil {
            _ = store.MarkSkillFailed(ctx, next.ID, "validation: "+err.Error())
            return err
        }

        // Commit success
        _ = store.MarkSkillSucceeded(ctx, next.ID, output, cost)
        _ = store.RecordCost(ctx, intentID, "AGENT_TOKENS", cost)

        // Check budget
        if store.BudgetExhausted(ctx, intentID) {
            return ErrBudgetExhausted
        }
    }
}
```

That is the entire orchestration. It is a loop over a sequence of skill invocations, with validation and state persistence. It is not a workflow engine. It is a for-loop over Neon rows.

---

## Part 4 — The Workflow, End to End

### 4.1 The full flow for a Class A Miniapp

```
1. USER:     studio intent "customer lookup by email"
2. STUDIO:   Insert intents row (state=INTENT_FROZEN).
             Insert skill_invocations row for intent.extract.
3. STUDIO:   agent.InvokeSkill("intent.extract", input=intent_text)
4. AGENT:    Returns { class: "A", entities: ["customer"], verbs: ["lookup"], ... }
5. STUDIO:   Persist skill_invocations row SUCCEEDED.
             Insert skill_invocations row for plan.draft.
6. STUDIO:   agent.InvokeSkill("plan.draft", input=structured_intent)
7. AGENT:    Returns { plan: {...}, dag: [...skills...] }
8. STUDIO:   Persist plan row, dag row.
             Render plain-English summary to user.
             Insert approvals row with state=PENDING.
9. USER:     studio approve <intent-id>
10. STUDIO:  Mark approvals row APPROVED.
             Insert skill_invocations row for code.scaffold.
11. STUDIO:  agent.InvokeSkill("code.scaffold", ...)  [in Sprite]
12. AGENT:   Returns { files: [...] }
13. STUDIO:  Persist success. Insert code.handler.
14. ... (code.handler, code.test similar)
15. STUDIO:  Insert validate.build. Runs go build (deterministic).
16. STUDIO:  Insert validate.conformance. Runs kerneltest.
17. STUDIO:  Insert validate.isolation. Runs cross-tenant probe.
18. STUDIO:  All validations passed. 
             Agent opened PR (via code.test's output).
             User merges PR on GitHub.
19. STUDIO:  Detects merge (or user runs studio resume).
             Insert deploy.neon. Calls Neon API.
20. STUDIO:  Insert deploy.fly. Calls Fly API.
21. STUDIO:  Insert deploy.handoff. Writes handoff packet.
22. STUDIO:  Mark intent COMPLETED.
23. USER:    Gets URL, source, README, cost.
```

At any point, if the user's laptop dies or Studio crashes:

```
$ studio resume <intent-id>
[Studio] Reading state from Neon...
[Studio] Last completed skill: validate.conformance (sequence 8)
[Studio] Resuming from validate.isolation (sequence 9)
```

Because state is in Neon, resumption is trivial.

### 4.2 The maintenance loop (Phase 7)

Because state is in Neon and Studio is a stateless binary, the maintenance loop is just another skill DAG:

```
maintain.diagnose  →  maintain.fix  →  validate.*  →  [USER MERGES]  →  deploy.*
```

Maintenance is triggered by:
- A scheduled Studio invocation (cron on user's laptop, or Fly Machine)
- A webhook from Fly health checks
- A user running `studio maintain <miniapp-id>`

The same Studio binary does maintenance. No special "relay." No "cloud Studio." The binary runs wherever the user wants it to run.

---

## Part 5 — Implementation Phases

### Phase 0 — Schema and skill catalog foundation

**Goal:** The Neon schema is deployed. The skill catalog exists. Studio can read/write Neon.

**Deliverables:**

- Neon project provisioned; schema migrated
- `skill_definitions` seeded with the full catalog (even if not all skills are implemented)
- Local Studio binary with `studio intent`, `studio status`, `studio list`
- Store package (Go) with typed CRUD for all Neon tables
- ADRs recorded for the three resolved conflicts:
  - ADR-LOCAL-FIRST: Studio is stateless; state is Neon; any instance can run it
  - ADR-MAINTENANCE-BOUNDARY: Studio maintains software, not business processes
  - ADR-MCP-CONTROL-PLANE: MCP is an adapter; K1–K8 remain untouched
- Cost tracking per intent with hard budget enforcement

**Exit criteria:**

- Schema migrated and verified on a fresh Neon branch
- `studio intent "test"` writes an `intents` row and exits cleanly
- `studio status <id>` reads state from Neon
- All skill definitions are queryable
- No agent invocation yet — just the state layer

**Dependencies:** v0.1.0 closeout complete

**Risk:** Schema design must be right. Migration after Phase 1 is a schema change, which is expensive in Neon (branching helps but does not eliminate cost). Take time here.

---

### Phase 1 — Agent invocation loop + first skill

**Goal:** Studio can invoke OpenCode for a single skill. Skill state is persisted to Neon. Cost is tracked.

**Deliverables:**

- MCP client in Studio (stdio transport to OpenCode)
- `agent.InvokeSkill(skillName, version, input) → (output, cost, error)`
- Skill `intent.extract` implemented:
  - Prompt template in `skill_definitions.spec_json`
  - Input/output schema
  - Validation of output shape
- `studio intent` now runs `intent.extract` and persists the result
- Cost recorded per invocation
- Budget enforced *before* invocation (not after)

**Exit criteria:**

- `studio intent "customer lookup by email"` invokes OpenCode
- OpenCode returns structured intent; validation passes
- Neon has the `skill_invocations` row with SUCCEEDED
- Cost is recorded
- Same intent run twice produces semantically identical output (modulo LLM noise)

**Dependencies:** Phase 0

**Risk:** OpenCode's MCP support may have transport quirks. Budget enforcement must be a pre-check, not a post-check.

---

### Phase 2 — Golden path for Class A Miniapp (the MVP)

**Goal:** Full end-to-end. Intent → plan → implement → validate → deploy → handoff.

**Deliverables:**

- All remaining MVP skills implemented: `plan.draft`, `code.scaffold`, `code.handler`, `code.test`, `validate.build`, `validate.conformance`, `validate.isolation`, `deploy.neon`, `deploy.fly`, `deploy.handoff`
- Fixed skill DAG for Class A Miniapps
- Human approval gate: plan shown to user, user runs `studio approve`, plan is durable
- GitHub integration: agent opens PR, user merges, Studio detects merge
- Neon provisioning: create dev branch, run migrations
- Fly deployment: deploy merged commit, health check
- Handoff packet written to filesystem and to Neon
- `studio resume` works if Studio crashes mid-DAG

**Exit criteria:**

- The full 10 acceptance criteria from the earlier MVP plan pass
- A Class A Miniapp is deployed and returns valid responses
- Cross-tenant access returns 403 (proven, not promised)
- Cost stays under the intent's budget
- `studio resume` from any interrupted state works

**Dependencies:** Phase 1

**Risk:** This is the largest phase. Multiple external systems (OpenCode, GitHub, Neon, Fly) must integrate. The team must have working credentials for all of them before Phase 2 starts.

---

### Phase 3 — Class D support (dependent on OD-1/OD-2)

**Goal:** Support a durable workflow Miniapp.

**Pre-requisite (blocking):** OD-1 (Flow replay history) and OD-2 (durable transaction atomicity) must be resolved against the actual Kernel/T1 implementations. If they cannot be resolved within frozen boundaries, Phase 3 does not start.

**Deliverables:**

- Extended skill catalog for Class D: `code.flow`, `code.signal`, `validate.crash-recovery`, `validate.signal-dedup`
- OD-1: a named decision for how Flow replay state persists
- OD-2: a named decision for how `Tx` step markers commit atomically
- Class D skill DAG (includes crash-recovery validation skills)
- `validate.crash-recovery` actually kills the Miniapp mid-wait and verifies resumption

**Exit criteria:**

- A Class D Miniapp (approval workflow) survives a crash mid-wait
- Effect is executed exactly once (proven by the effect ledger)
- Signal is consumed exactly once (proven by the dedup test)
- Tenant isolation holds for D

**Dependencies:** Phase 2, OD-1, OD-2

**Risk:** OD-1 and OD-2 are the two hardest unresolved questions. If they require new Kernel primitives, Phase 3 stops for an architecture decision.

---

### Phase 4 — Class B, C, and multi-tenancy

**Goal:** Complete class coverage. Support two tenants.

**Deliverables:**

- `code.job`, `code.batch`, `code.batch-source` skills
- Class B/C validation skills
- Multi-tenant Studio UX (tenant switcher in CLI, `studio --tenant <id>`)
- Cross-tenant isolation proven at HTTP, DB, and effect boundaries
- Skill catalog filtered per tenant (a tenant can enable/disable skills)

**Exit criteria:**

- All four classes pass their conformance suites
- Two tenants cannot read each other's data through any path
- Studio can manage multiple tenants from one laptop

**Dependencies:** Phase 3

**Risk:** Class B/C require Effect (K5–K8) integration. That is more mature than OD-1/OD-2 but still untested end-to-end.

---

### Phase 5 — Placement policy and Sprite isolation

**Goal:** Skills declare placement (local / sprite / machine). Studio respects it.

**Deliverables:**

- `skill_definitions.spec_json.placement` field becomes enforced
- Skill invocations for `code.*` skills run in Sprites
- `validate.*` skills run locally (deterministic)
- `deploy.*` skills run locally (API calls)
- Studio provisions Sprites on demand; destroys them on completion
- Skills can request a specific placement; Studio validates the request against policy

**Exit criteria:**

- A compromised agent cannot contaminate the local Studio environment
- Agent output is validated only after it has been produced in isolation
- Sprite lifecycle is managed entirely by Studio (no manual Sprite management by user)

**Dependencies:** Phase 4

**Risk:** Sprite provisioning is slow (~30s). Skill invocations now have network latency. Budgets must account for this.

---

### Phase 6 — MCP server and second harness

**Goal:** Studio becomes an MCP server. A second harness (Codex or Hermes) is supported.

**Deliverables:**

- Studio MCP server: `studio.intent.submit`, `studio.intent.status`, `studio.miniapp.list`
- Harness adapter contract: same skill invocation interface for OpenCode, Codex, Hermes
- Harness-selection policy (which harness for which skill)
- Adapter conformance suite

**Exit criteria:**

- External MCP client (Claude Desktop) can submit an intent
- A second harness can implement `code.handler` with equal quality
- Studio core is not modified to support the second harness (proven by the adapter test)

**Dependencies:** Phase 5

**Risk:** MCP elicitation and OAuth for remote clients. Local MCP (stdio) is easier than remote MCP (Streamable HTTP).

---

### Phase 7 — SDLC maintenance loop

**Goal:** Studio maintains deployed Miniapps across their lifecycle.

**Deliverables:**

- `maintain.diagnose` skill: detect issue, produce diagnosis
- `maintain.fix` skill: propose fix, open PR
- Scheduled maintenance: `studio maintain` runs on cron (user's laptop or Fly Machine)
- Webhook-triggered maintenance from Fly health checks
- Rollback skill: `deploy.rollback`

**Exit criteria:**

- A deliberately broken Miniapp is diagnosed and fixed within 24 hours
- No fix is deployed without human merge (per frozen rules)
- Rollback works

**Dependencies:** Phase 5, Phase 6

**Risk:** ADR-MAINTENANCE-BOUNDARY must be resolved in Phase 0. If it's not, Phase 7 is blocked.

---

### Phase 8 — Agent-drafted skill DAGs

**Goal:** Instead of fixed DAGs per class, an agent drafts the DAG and the user approves.

**Deliverables:**

- `plan.draft-dag` skill: given intent, propose a DAG of skills
- Studio validates the DAG (all skills exist, no cycles, no forbidden combinations)
- User approves the DAG before it runs
- Custom DAGs are persisted to Neon alongside the intent

**Exit criteria:**

- A novel intent produces a valid, non-fixed DAG
- The user can review and edit the DAG
- Studio executes the approved DAG

**Dependencies:** Phase 6

**Risk:** Agent-drafted DAGs may be unreliable. This is a Phase-8 luxury; fixed DAGs are sufficient for MVP.

---

## Part 6 — What Is In MVP vs Deferred

| Capability | MVP | Phase |
|---|---|---|
| Local Studio binary | ✅ | 0 |
| Neon schema for SDLC state | ✅ | 0 |
| Skill catalog in Neon | ✅ | 0 |
| Agent invocation (OpenCode) | ✅ | 1 |
| `intent.extract` | ✅ | 1 |
| `plan.draft` | ✅ | 2 |
| `code.scaffold`, `code.handler`, `code.test` | ✅ | 2 |
| `validate.*` (build, conformance, isolation) | ✅ | 2 |
| `deploy.neon`, `deploy.fly`, `deploy.handoff` | ✅ | 2 |
| Class A Miniapp support | ✅ | 2 |
| `studio resume` | ✅ | 2 |
| Class D Miniapp support | ❌ | 3 |
| Class B/C Miniapp support | ❌ | 4 |
| Multi-tenancy | ❌ | 4 |
| Placement policy (local/sprite/machine) | ❌ | 5 |
| Fly Sprites | ❌ | 5 |
| MCP server | ❌ | 6 |
| Second agent harness | ❌ | 6 |
| Maintenance loop | ❌ | 7 |
| Agent-drafted DAGs | ❌ | 8 |
| Managed Relay | ❌ | Never (not needed) |
| Always-on cloud Studio | ❌ | Optional (user deploys binary) |
| UI beyond CLI | ❌ | Post-8 |
| Intent Clarification Loop | ❌ | Post-2 (partial in 2) |

---

## Part 7 — Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Neon connection latency makes Studio sluggish | Medium | Medium | Co-locate Neon with frequent users; Neon is 5-10ms RTT within region |
| OpenCode MCP stdio is fragile | Medium | High | Phase 1 tests stdio before Phase 2 starts |
| Skill granularity is too fine (overhead per skill) | Medium | Medium | Start with coarse skills; split only when a skill fails repeatedly |
| Skill granularity is too coarse (monolithic) | Medium | Medium | The catalog defines small skills; scope is enforced by spec |
| Class D OD-1/OD-2 block Phase 3 | High | High | Phase 3 is a hard gate; do not ship D if OD-1/OD-2 unresolved |
| Cost cap fails silently | Low | High | Budget check before invocation; assert after |
| Neon becomes a bottleneck for many intents | Low | Medium | Neon scales to thousands of connections; per-user Studio is fine |
| Two Studio instances run concurrently | Medium | Medium | Neon row-level locking on intents prevents double execution |
| Skill catalog diverges from spec | Medium | Medium | Skill spec is versioned; admission checks fail on unknown versions |
| User's laptop is offline during a long DAG | High | Low | Resumable by design; state is in Neon |

---

## Part 8 — The Decision That Must Be Made in Phase 0

Three ADRs must be recorded before Phase 1:

**ADR-LOCAL-FIRST.** Studio is a stateless Go binary. All state is in Neon. Any Studio instance (local laptop, Fly Machine, CI runner) can run the SDLC. No cloud control plane is required. The default deployment is the user's laptop.

**ADR-MAINTENANCE-BOUNDARY.** Studio maintains *software* (health, security, updates, fixes), not *business processes*. The Miniapp executes the customer's business process. Studio's responsibility does not end at handoff; it continues through the SDLC.

**ADR-MCP-CONTROL-PLANE.** MCP is an *adapter*, not a foundation. Studio consumes agent harnesses via MCP. Studio may expose an MCP server in Phase 6. K1–K8 remain untouched: no Miniapp runtime depends on MCP.

Once these three ADRs are recorded, Phase 0 begins. Until then, implementation is provisional.

---

## Part 9 — The One-Sentence Summary

**Studio is a stateless local binary that reads and writes Neon as the single source of truth, executes the SDLC by sequentially invoking versioned agent skills stored in Neon, and can be run by any user on any laptop (or on a Fly Machine for always-on maintenance) without requiring a cloud control plane — delivering "intent in, working software out" with full audit, cost, and state durability across every skill invocation.**

The three requirements collapse into one architectural principle: **Neon is the system; Studio is a client to it; skills are the units of agent work.**
