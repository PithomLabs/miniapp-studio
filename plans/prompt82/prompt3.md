# Prompt 3 — Coding-agent brief: produce the Miniapp Studio Roadmap 3 implementation plan

## Role and objective

Act as the principal platform architect and implementation-planning engineer for **PithomLabs / Miniapp Studio**. Your task is to translate the approved architecture in `roadmap3_consolidated.md` into a repository-grounded, implementation-ready plan.

This is a **design and planning task only**. Do not implement the roadmap. Do not edit Go source, tests, schemas, migrations, Taskfiles, generated code, deployment configuration, dependencies, global agent-guidance files, or runtime behavior. The only intended repository changes are the versioned implementation-plan document, this track's `todo_plan.md` and single live `todo.md`, append-only evidence artifacts for work actually performed, and (only when genuinely necessary) a small number of clearly identified ADR/design-decision documents. Do not commit or push.

The goal is to resolve architectural and sequencing ambiguity **before** implementation agents begin. A good plan should make the correct implementation obvious, constrain unsafe alternatives, and prevent different agents from making incompatible assumptions. Do not merely restate the roadmap as a list of tasks.

Create no more than **three** ADR/design-decision documents, and only when a Phase 1 decision cannot be closed from an existing user-approved decision, accepted ADR, governing contract, repository evidence, or the roadmap and genuinely needs a durable decision record. Each ADR must correspond to a named decision-register item and state the decision that requires owner ratification. Do not create ADRs for routine implementation choices or use them to expand scope. If more than three appear necessary, list the additional proposals in the plan without creating them and explain why.

## Required inputs and precedence

Read these inputs before planning:

1. `roadmap3_consolidated.md` — the governing architecture and mandatory design-closure criteria.
2. `roadmap3.md` — the original framing and rationale, where useful.
3. `roadmap3_review.md` — the review findings, only where useful for understanding why the consolidated amendments exist.
4. The current repository state: source, tests, module boundaries, Taskfiles, CI, existing plans, ADRs, and any relevant implementation cards.
5. Existing locked architectural decisions and user-approved constraints, including the current Miniapp Studio roadmap, the Effect/Capability and authorization contracts, the explicitly reaffirmed **local-first Docker PG18** development/test baseline, separately authorized hosted Neon/TLS contracts, Taskfile-first workflows, zero-CLI, container lifecycle rules, and the single-tracker/evidence workflow in the attached `AGENTS_*.md` files.

Apply this precedence while keeping **current-state evidence** separate from **target-architecture authority**:

1. Explicit user-approved decisions and current accepted ADRs.
2. Accepted architectural contracts and locked product/security constraints that remain in force.
3. `roadmap3_consolidated.md` as the approved target architecture for this work.
4. Current repository source, tests, Taskfiles, and observed behavior as evidence of what exists today—not, by themselves, authority to replace the target architecture.
5. `roadmap3.md` and review commentary, subject to the consolidated roadmap and higher-precedence decisions.
6. Your own proposal or general convention.

A repository implementation that differs from the approved target is normally an **implementation gap**, not a reason to silently downgrade the target. An existing repository contract can constrain the target only when it is an accepted architectural contract or traces to an explicit owner decision/accepted ADR. Where current behavior and target architecture differ, record both: what is true now, what the target requires, and the planned change. Where two normative sources genuinely conflict, record the exact sources, alternatives, consequences, recommended resolution, and whether owner approval is required. Never turn a conflict into an unmarked assumption.

The full planning pass requires the governing `roadmap3_consolidated.md`, the original `roadmap3.md` (including the initial EX-01–EX-07 policy definitions), and the relevant review/context files, including the applicable `AGENTS_*.md` operating rules. Treat these as dispatch prerequisites: ensure they are available in the repository/workspace before expecting a fully implementation-ready plan. If one is absent, name the missing file and the decisions/policy definitions that cannot be grounded from it. Continue all work supported by available evidence, but do not claim full design closure or implementation readiness where the missing source is material. Do not fabricate its contents or substitute a reviewer's paraphrase for the source.


## Mandatory Miniapp Studio operating rules (apply to this task and future implementation planning)

These rules are binding, not optional recommendations. They incorporate the user's current explicit direction and the attached `AGENTS_CONTAINER.md`, `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`, `AGENTS_TODO.md`, and `AGENTS_ZERO_CLI.md`.

1. **Local-first, Docker PG18.** Ordinary local Studio development and all routine local DB-backed verification use PostgreSQL 18 on Docker. The approved local DB suite gate is `task dev:test` (or justified `task dev:test:focused PKGS=...`). Verify the actual server major version and endpoint through the repository's approved binding; do not assume an endpoint or invent credentials. Hosted Neon legs are separate owner-terminal/live-hosted verification only, use their existing branch/provenance and `verify-full` contract, and never substitute for local PG18 evidence.
2. **Resolve the stale PG19 text explicitly.** `AGENTS_GUIDELINES.md` §8.3 currently says local PostgreSQL 19 at `127.0.0.1:5434` and explicitly rejects PG18. That conflicts with the user's newer direct instruction and with the PG18 local lane described by `AGENTS_CONTAINER.md` / `AGENTS_TODO.md`. For this task, the explicit user direction controls: PG18 is the local baseline. Do not edit the global guideline during this planning-only task; record the exact conflict and add a documentation-reconciliation item to the plan. Do not leave implementation agents to choose between PG18 and PG19.
3. **Zero-CLI / agent-does-the-work.** The agent reads files, inspects environment/configuration, runs permitted checks, and reads its own transcripts. Never ask the human to run routine commands or paste logs, file contents, database URLs, passwords, tokens, or environment variables. Consume approved file-based bindings where available. Owner-only authority remains human-controlled; when genuinely needed, finish all agent-side work and provide one consolidated action (prefer one self-capturing Taskfile target; otherwise a no-CLI approval/dashboard step).
4. **Taskfile-first.** Inspect `task --list` and repository Taskfiles before suggesting/running repeatable procedures. Reuse the narrowest existing target. Do not invent shell command sequences for the owner. If a repeatable owner procedure is missing, plan the script plus Taskfile target rather than delegating terminal labor.
5. **No container sprawl.** Apply the five-label owner identity and safe-reaping contract from `AGENTS_CONTAINER.md`: managed flag, creator PID, process start time, boot ID, lane; unique names; canonical immutable PG18 image digest from the single source of truth; no blind pre-remove; safe-mode reaping only on positive proof of owner death; keep live/unknown/unverifiable ownership; bounded normal/red-exit cleanup; next-reconciliation cleanup after abrupt death; complete removed/kept/failed accounting; preflight safe sweep; lane-coverage test. Do not claim immediate cleanup after SIGKILL and do not create a parallel cleanup mechanism.
6. **One evidence-backed todo tracker.** Use the `AGENTS_TODO.md` file roles and maintenance protocol. One live `plans/<track>/todo.md`; immutable versioned plan; stable `todo_plan.md`; append-only versioned evidence under `plans/evidence/`; versioned adversarial review prompt when required. Each checkbox names an action, owner (`[agent]` or `[owner]`), and evidence pointer. A box is checked only after its evidence exists on disk. No in-progress checkbox state, no duplicate tracker, no overwritten plan/evidence, and no unsupported PASS/green claim. Update the tracker in the same turn as phase/gate/blocker changes.
7. **Evidence lanes stay distinct.** Bare `go test ./...` is hermetic-only. It does not establish DB-backed suite success. The full local Docker PG18 gate (`task dev:test`) is the evidence source for root DB-suite green claims; focused runs need justification and the same proof linkage. Preserve the root hermetic skip allowlist, nested module pass/skip/pkskip pins, DB lane coverage map, and owner-terminal hosted-leg separation described in `AGENTS_TODO.md`.
8. **Respect authority and protocol boundaries.** The Studio CLI is the canonical operational interface, with MCP, HTTP API, and UI delegating to the same application services and authorization; do not design a bypass. No owner Fly/Neon mutation, provisioning, credential issuance/rotation/revocation, commit, push, deploy, or teardown is authorized by this planning prompt.

When a rule above conflicts with an older repository text, do not silently ignore the conflict: use the user's current explicit direction for this task, record the exact source/path/section, and include the minimal documentation or contract reconciliation as a planned work item. Do not change frozen/global guidance as part of this planning-only task.

## Product and architecture background

Miniapp Studio is a **domain-agnostic platform for creating, governing, and delivering Miniapp software**. Studio owns execution policy, lifecycle, authority, deployment, credential governance, runtime provenance, and conformance. Each Miniapp owns its own business domain, business rules, business records, and business-specific outcomes. Do not introduce Distance-specific booking semantics or other domain-specific concepts into the shared framework.

Preserve the existing product boundary in `AGENTS_GUIDELINES.md` and `AGENTS_PROTOCOL.md`: Studio Postgres rows are authoritative; Sprites hold replaceable execution/workspace state that must reconcile with Studio; users interact with Studio rather than directly with Sprite terminals; Studio-to-Sprite traffic uses authenticated HTTPS commands/callbacks. Distinguish the **long-lived per-application Builder Sprite**, the **separate approved-application Runtime Sprite**, and the **Roadmap 3 bounded task-execution Sprite**. Do not silently collapse these roles. The Builder Sprite is workspace-persistent and dedicated to one application workspace (never shared across tenants); the Runtime Sprite is not a coding environment and must not run the coding agent or Agent Gateway. Roadmap 3's per-task clean-start/residue rule applies to bounded isolated task execution; determine whether that requires a third, ephemeral Sprite role or a carefully bounded lifecycle within an existing role. Do not destroy or reset a persistent Builder workspace to satisfy task isolation.

The execution topology is deliberately small:

- **Fly Machines:** durable Miniapp runtime/Core authority, River queue consumers, DBOS workflow coordination, database access, authorization, leases, retries, provider effects, and authoritative business outcomes. River workers stay on Machines by default and must drain active work before the database pool is closed.
- **Fly Sprites:** isolated, bounded execution for untrusted tool commands, generated-code execution, builds, evaluations, and other agent-influenced work. A Sprite is not the authority for durable business state and must not receive ambient business database or provider credentials.
- **Child processes:** subordinate, short-lived work sharing the parent VM's failure and resource boundary. They require explicit identity, environment projection, bounded lifetime, process-tree termination, and orphan cleanup. The existing Agent Gateway Supervisor is a proven pattern for its current scope, not automatically a universal Miniapp supervisor.

The public Miniapp contract must remain provider-neutral. Fly Machines and Sprites are adapters behind the contract, not concepts that application code must import. Keep the initial target selection to the two approved rows (durable worker on Machine; isolated task on Sprite). Do not design a general placement engine until a real third target exists.

The security doctrine has four layers: agent guidance; typed APIs and blocking static admission checks; immutable artifact admission/deployment; runtime and infrastructure controls. Skills and `AGENTS.md` are guidance, never the security boundary. Go static analysis is useful and blocking for recognized patterns, but it cannot prove arbitrary Go programs safe. Describe artifacts as **accepted after policy checks**, not “proven safe” or sandboxed by admission.

Existing stack and platform constraints remain in force, with the following **user-confirmed operating baseline**: Miniapp Studio is local-first for ordinary development and DB-backed verification, using **PostgreSQL 18 (PG18) on Docker**. The approved local Docker PG18 lane is the normal source of DB-suite evidence; use the repository Taskfile workflow (normally `task dev:test`, or a justified focused equivalent) and the existing canonical digest-pinned PG18 image/lifecycle contract. Do not route routine local development or testing to hosted Neon. Hosted Neon checks remain a separate, explicitly authorized owner-terminal/live-hosted lane and must use the existing Neon branch/provenance and `sslmode=verify-full` rules. Never describe Neon evidence as local PG18 evidence or vice versa.

The latest explicit user direction selecting local Docker PG18 supersedes the older conflicting `AGENTS_GUIDELINES.md` §8.3 wording that specifies local PostgreSQL 19 at `127.0.0.1:5434` and forbids PG18. **Do not follow that stale PG19 requirement for this task.** Do not silently edit global guidance during this planning-only task; record the exact conflict and include a documentation-reconciliation work item so the repository's canonical guidance is made consistent under a later authorized change. `AGENTS_CONTAINER.md` and `AGENTS_TODO.md` describe the canonical local PG18 image/lane; verify their actual implementation and current Taskfile wiring rather than assuming it is complete.

Do not import a different repository's database posture into Miniapp Studio. In particular, do not infer that local development must use hosted Neon merely because another project uses a Neon-first deployment posture. Verify the target repository's actual database contracts and distinguish: (a) the mandatory local Docker PG18 development/test lane; (b) any explicitly authorized hosted Neon lane and its `verify-full`/branch-provenance requirements; and (c) any proposed local-runtime/remote-Neon combination. Treat the third mode as unsupported unless an accepted contract explicitly defines and tests it. If the current repository contains a conflicting or incomplete contract, record it as a gap and plan the smallest reconciliation; do not silently choose a different database path.

Do not add another queue, workflow engine, policy engine, scheduler, generic agent framework, or public Fly dependency. Do not introduce SQLite, another Postgres major, or a different database for routine local DB verification. Local mode means the local Studio runtime/control plane is the authority for that mode, with durable records in the local Docker PG18 database; it does not mean an in-memory or ephemeral database. State local and hosted durability guarantees separately.

The Distance work supplies reusable infrastructure lessons, not business-domain requirements: separate execution from authority; never inherit ambient credentials; supervise process trees; correlate dispatch, lease, wake, retry, and recovery; distinguish filesystem persistence from process continuity and durable state; and distinguish simulated, local, and live-hosted proof.

## Phase 0 — establish repository truth before proposing changes

Inspect the current branch and worktree first. Record the branch, HEAD commit, whether the worktree is clean, and any pre-existing changes. Do not reset, stash, clean, or otherwise disturb them.

Build an evidence-backed inventory of the actual implementation relevant to this roadmap. At minimum inspect and verify:

- The current Effect protocol, `Capability` conventions, effect identity/`LogicalKey`, call-site identity, replay semantics, reconciliation support, cancellation behavior, fencing, and the boundary between synchronous handlers and durable/background work.
- Existing authorization and grant/broker/secrets paths, including the real scope and revocation semantics of credentials.
- `admit` and deployment validation: artifact identity/provenance, language assumptions, dependency/import checks, target validation, and current failure behavior.
- `gateway/Supervisor`, `agentenv`, environment projection, OS identity, process groups, task holds, shutdown, and orphan cleanup. Confirm exactly which processes it currently supervises.
- River worker registration, start/stop/drain behavior, database-pool ownership, and how DBOS coordinates with it. Identify the actual authority for durable workflow/effect outcomes; do not assume River and DBOS own the same responsibility.
- Exact paths and responsibilities for `t1/lifecycle`, `t1/observe`, or any similarly named packages. Prior reviews did not conclusively verify every path. Do not cite a package as an enforcement point until confirmed.
- Existing Fly Machine and Sprite adapters or interfaces, if any; actual API versions and lifecycle behavior; current networking/egress controls; and how resources are created, identified, reset, destroyed, and reconciled.
- Current database tenancy model, per-application roles, RLS, runtime identities, deployment boundaries, and any existing cross-tenant tests.
- Existing Taskfiles, local/hosted run modes, Neon branch/environment contracts, `verify-full` TLS rules, CI gates, test conventions, and plan/card structure.
- Existing Skills, `AGENTS.md`, framework instructions, generated prompt/documentation workflows, and how agents discover framework-version-specific guidance.
- The complete local Docker PG18 lifecycle: canonical image digest source, Taskfile lane(s), five owner labels, unique naming, preflight sweep, red-exit cleanup, SIGKILL reconciliation, sweep coverage tests, and the exact root/nested/owner-terminal DB lane map.
- Existing `AGENTS_CONTAINER.md`, `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`, `AGENTS_TODO.md`, and `AGENTS_ZERO_CLI.md` contents and their implementation status; identify conflicts rather than assuming documents are mutually consistent.

For each important claim in the plan, label it **verified in code**, **verified by test**, **verified in official provider documentation**, **inferred**, or **not yet verified**. Include exact repository paths and symbols, test names, and concise evidence references where possible. Never present a previous review's statement as current branch verification.

For external provider behavior—especially Sprite persistence/reset/destruction and Machine/Sprite egress—verify current official Fly documentation and the exact API surface intended for the adapter. Record the date and version/surface checked. A generic “provider supports networking policy” statement is insufficient: identify the concrete control that prevents direct outbound bypass. Do not rely on proxy environment variables alone as proof of egress restriction.

## Phase 1 — close the design questions, not just list them

For every question below, inspect the repository and provider evidence, then make a concrete recommendation. Prefer the smallest extension of existing contracts. For each decision include: chosen design, alternatives rejected, rationale, invariant protected, affected packages/interfaces, proof required, and whether owner approval is needed. Mark unresolved provider capability as a blocker rather than inventing an API.

### A. Authority and topology boundaries

1. Define exactly which component is authoritative for each of: job delivery, durable workflow state, effect identity, effect outcome, execution lease/fencing, cancellation, capability authorization, and final business result. Explain the division between River, DBOS, Core, and the existing Effect protocol. Do not create overlapping sources of truth.
2. Define the hosted boundary precisely: what “per-application Machine/runtime boundary” means operationally (Fly app, Machine, process, or another isolation unit), how multiple replicas work, and what must never be co-located. Keep the roadmap's per-application blast-radius requirement; if the current topology cannot satisfy it, show the gap and make it an explicit prerequisite rather than silently weakening it.
3. Define local mode separately. State which process owns authority, where durable records live, what survives process/device restart, and which guarantees are weaker than hosted mode. The ordinary local mode must use the user-confirmed Docker PG18 baseline. Identify whether local runtime + remote Neon is explicitly supported by an accepted contract; do not assume it is. Unless such a contract exists, treat it as unsupported/out of scope rather than a default alternative. Keep separately authorized hosted Neon and its branch-provenance/`verify-full` contract distinct from local authority and local evidence.
4. State which processes are trusted control-plane components, which are trusted-after-verification Miniapp runtime code, and which are untrusted/agent-influenced code. Provide a principal/process/host/credential/network matrix. In particular, distinguish the agent's build/tool execution from the deployed Miniapp process.

### B. Stable identity, Effect semantics, and recovery

5. Specify how the stable logical execution/effect identity is derived from the business `LogicalKey` and call site. Do not use attempt IDs, timestamps, random IDs, stack traces, or source line numbers as stable identity. Resolve call-site stability across refactors, loops/fan-out, repeated calls, version changes, and intentional re-execution. Prefer explicit stable call-site identifiers if needed. Define collision handling and what changing an identity means for already-running or replayed work.
6. Show the exact application-facing API shape as an Effect-invoked Capability using existing repository conventions. Define where that API is legal and how use from synchronous request handlers or bypass paths is rejected. Do not retain a free-standing `executor.Execute(...)` path or create a second effect authority.
7. Define the dispatch/reconciliation state machine, including at least `NotDispatched`, `Dispatched`, and `Unknown` dispatch certainty, and distinguish these from execution/terminal outcomes such as completed, failed, timed out, cancelled, or fenced. For every state, define which component may transition it, what durable evidence is recorded, and which next actions are legal.
8. Define duplicate behavior: same logical identity must attach/deduplicate rather than create a second business effect. Define how the system proves “not dispatched,” how it finds or attaches to a possibly live execution, and the bounded recovery path when certainty cannot be established. No blind redispatch after `Unknown`.
9. Define fencing across retries, lease renewal/expiry, warm pause, cold wake, cancellation during wake, delayed callbacks, and result-after-cancel. The durable authority—not a Sprite's local clock—must decide whether a callback is current. Specify monotonic generation/token semantics and how stale work is prevented from reporting an authoritative result.
10. Define result validation: versioned input/output schemas, maximum sizes/resource limits, authentication of callback, treatment of all Sprite output as untrusted, and behavior for malformed or oversized results.
11. State explicitly whether the guarantee is at-most-one authoritative business effect through dedupe/fencing rather than claiming impossible exactly-once execution. Separate “execution may run more than once” from “only a current, authorized result is accepted.”

### C. Sprite lifecycle and residue isolation

12. Preserve per-task isolation as the default. Define the precise meaning and allowed use of per-task, per-application, and per-tenant scopes. Cross-tenant reuse is prohibited. Cross-application sharing is prohibited by default; any same-trust-domain exception must be explicit, justified, and proven by tests—not inferred from a common tenant ID.
13. Choose a real clean-start strategy supported by the verified Sprite API: new isolated Sprite, verified clean image/checkpoint restore, or another demonstrated mechanism. A cold wake is not a clean-state guarantee. If the provider cannot prove reset semantics, prohibit reuse and create a fresh execution environment per task.
14. Define disposal on success, failure, timeout, and cancellation; what happens if cleanup times out or its outcome is unknown; and how a tainted environment is prevented from returning to a pool. Record cleanup outcome durably. Define orphan/resource reconciliation after the controller crashes.
15. Specify residue tests that cover filesystem markers, workspace/cache/temp paths, checkpoint or volume behavior, same-app/task reuse where permitted, different tenants, and failure/cancellation paths. Tests must prove the next task cannot observe prior task state. Include a test where cleanup fails and reuse is denied.
16. Define the complete capability input to a Sprite: identity, task scope, short-lived grants, input references, environment allowlist, network profile, deadlines/resource limits, callback authority, and no ambient database/provider credentials. Explicitly state what a Sprite can and cannot reach.

### D. Process supervision and lifecycle

17. Decide whether to extend the Gateway Supervisor with an explicit role or extract a narrowly scoped shared helper. Verify the current code before choosing. Do not generalize by assertion. Keep the abstraction small and avoid a new process-orchestration framework.
18. Specify task-hold/ownership acquisition before spawn, every release path, explicit OS identity, environment projection, process-group termination, bounded reaping, descendant cleanup, supervisor crash behavior, and orphan recovery. Include behavior when the parent is cancelled or killed.
19. Separate the durable River worker lifecycle from short-lived process supervision. Specify SIGTERM/drain/shutdown ordering, maximum graceful-shutdown window, active-job behavior, and when the DB pool may close. Do not let Sprite wake/suspension semantics leak into the durable worker contract.

### E. Trust boundary, blast radius, and network egress

20. Define what admission can actually guarantee for Go: typed API constraints, blocking checks for known patterns, and what remains undetectable. Explicitly fail closed for non-Go artifacts until a supported analyzer and conformance suite exist.
21. Turn the mandatory blast-radius controls into deployable requirements: per-application runtime isolation, per-application least-privilege database role, RLS where applicable, no cross-app shared secrets, brokered/revocable provider grants, and explicit process environment projection. State how tenant isolation is enforced when one application serves multiple tenants.
22. For **each target separately** (Machine and Sprite), name the actual egress enforcement mechanism, enforcement owner, bypass resistance, DNS/IPv4/IPv6 behavior, and negative connectivity test. Distinguish “network disabled,” “allowlisted through an enforcing proxy/gateway/firewall,” and “unrestricted.” If a required policy cannot be enforced for a target, admission must reject that request or networking must be disabled. Do not describe a policy field or adapter option as enforcement without proof.
23. Define what credentials, if any, may reach a Sprite. Prefer no long-lived business credentials; define the minimum scoped callback capability and how it expires/revokes. Define what the runtime can still do with its own legitimately granted credentials, since admission cannot prevent all misuse inside arbitrary Go code.

### F. Policy registry, Skills, and drift prevention

The initial EX-01–EX-07 policy identities and substantive requirements are defined in the original `roadmap3.md` policy table. Read that table directly; do not reconstruct policy meanings from review summaries or invent missing requirements. Use `roadmap3_consolidated.md` for any accepted amendments to those policies. Preserve stable policy IDs unless an explicit decision register entry justifies a versioned migration/rename. If `roadmap3.md` is unavailable, identify the exact missing source and leave policy-content closure blocked rather than fabricating the seven definitions.

24. Choose the canonical machine-readable policy registry location and schema by inspecting repository conventions. It must remain a small versioned data source consumed by existing `admit`/generation mechanisms, not a new policy engine or service.
25. Define the exact EX-01 through EX-07 record schema. Each policy needs: stable ID/version, invariant/scope/severity, target/artifact applicability, guarantee class (`typed`, `detected`, or `bounded`), authoritative enforcement binding, negative/conformance test references, Skill/docs references, remediation text, and rollout compatibility metadata.
26. Decide which files are generated from the registry and which remain concise human-authored entry points. Prevent independent duplicated policy text. If generated output is committed, define a deterministic regeneration and CI drift check; if generated at runtime/build time, define its version pinning and availability. Ensure agents receive the policy/Skill version appropriate to the framework/artifact version.
27. Define CI meta-tests that fail for: policy without enforcement binding; policy without executable negative proof; stale/unknown package or policy references; Skill referencing nonexistent policy; generated Skill/docs drift; and a deliberate divergence fixture. Do not count a test name or comment as proof that the negative behavior is actually exercised.
28. Define artifact policy provenance: registry version and preferably content digest recorded with artifact/admission evidence. Define semantic policy tightening behavior for new deployments and already-running deployments. No implicit grandfathering. Recommend explicit actions by severity (warn, block new deploy, require rebuild/migration, bounded grandfather period, revoke/stop for critical issues), including sunset/expiry and operator visibility.
29. Define how a coding agent discovers applicable Skills and how the agent's plan/check output points to policy IDs. Agent self-attestation must never be the compliance authority; `admit` and deployment independently evaluate the immutable artifact.

### G. Observability and operational recovery

30. Define one correlated run timeline across dispatcher, durable worker, and target. Reuse the existing observation package only after confirming its actual location and responsibilities. Do not create a second durable effect ledger; correctness state belongs to the existing durable effect authority, while logs/telemetry are diagnostic projections.
31. Specify event fields: stable logical effect ID, attempt ID, job/run, tenant/application, target, queue wait, wake/dispatch result, lease owner/expiry/renewal, fencing generation, dispatch certainty, reconciliation, retry/attach/dedupe/snooze/cancellation/cleanup reasons, terminal result, and stuck/orphan signals. Define retention, redaction, access control, and cardinality limits; never log secrets or raw sensitive payloads.
32. Define how an operator diagnoses the historical wake-timeout/self-lease-snooze failure from records alone. Include alert/threshold logic only where grounded in actual lifecycle bounds; avoid arbitrary magic timeouts.

### H. Developer experience and framework boundary

33. Provide the recommended public API and one end-to-end developer example that follows the existing Effect/Capability patterns. The happy path should be short; security-sensitive defaults should be mandatory or have safe defaults. The API should hide Fly details without hiding lifecycle or failure semantics.
34. Define actionable admission errors: policy ID, violated invariant, evidence/location, why rejected, safe remediation, and relevant Skill/docs. Avoid vague “unsafe” failures.
35. Separate non-negotiable platform invariants from permitted configuration (bounded concurrency/resources/deadlines/retry limits) and application-owned business decisions. No application config may weaken tenant isolation, credential boundaries, authorization, fencing, revocation, or required egress enforcement.
36. Explicitly preserve domain agnosticism and non-goals: no new queue, workflow engine, scheduler, policy engine, generic process orchestrator, multi-cloud placement system, K1–K8 primitive, or T1 package unless a separate, evidence-backed ADR justifies it.

## Phase 2 — produce the implementation plan

Use one track directory, `plans/roadmap3/`, unless an existing roadmap3 track already establishes a different canonical location. Create the frozen versioned plan as `plans/roadmap3/implementation-plan-v1.md`; never overwrite it after it is superseded or executed. Create the stable `plans/roadmap3/todo_plan.md` and the **one live checklist** `plans/roadmap3/todo.md`. Put versioned, append-only evidence under `plans/evidence/roadmap3/`. Do not create a second status tracker elsewhere. If an existing roadmap3 tracker is already live, preserve it and continue it rather than creating a competing tracker.

The plan must be sufficiently precise that implementation cards can be created without re-deciding architecture. Include these sections:

1. **Executive decision and scope:** architecture being implemented, what is explicitly out of scope, and what approval the plan does/does not grant.
2. **Repository baseline:** branch/commit/worktree; verified package map; relevant current behavior; evidence limitations.
3. **Architecture and authority map:** component responsibility table plus a concise sequence/flow for durable dispatch, isolated execution, callback, reconciliation, and result acceptance.
4. **Decision register:** every design decision from Phase 1 with chosen answer, alternatives rejected, rationale, impact, evidence, status (`decided from existing contract`, `recommended—owner approval`, or `blocked pending provider/repository proof`). No bare “TBD.”
5. **Contracts to define:** exact proposed Go API/type shapes (illustrative but idiomatic and aligned with actual repository conventions), identity rules, state machine, cancellation/fencing semantics, isolation lifecycle, target contract, and policy registry schema. Do not invent nonexistent current symbols; distinguish proposed types from existing ones.
6. **EX-01–EX-07 traceability matrix:** requirement → authoritative enforcement binding → current gap → planned change/package → negative/conformance test → CI/admission gate → agent remediation.
7. **Implementation gates and dependency graph:** follow the consolidated roadmap's order:
   - Gate 0 — enforcement mapping and policy source.
   - Gate 1 — execution authority and isolation contract.
   - Gate 2 — topology and lifecycle adapters.
   - Gate 3 — dispatch observability and recovery.
   Show prerequisites, parallelizable tasks, hard dependencies, and exit criteria. Do not force unrelated work into one sprint.
8. **Implementation cards/work units:** small, ordered units. For each provide ID, outcome, scope, exact likely packages/paths, dependencies, design decisions already closed, acceptance criteria, positive and negative tests, evidence artifact, rollback/disable strategy, and whether live credentials/provider access are required. Group cards so one agent can implement a coherent vertical slice without crossing ownership boundaries. Do not fabricate owners or estimates; identify the role/skill needed, and estimate only if the repository/process requires it.
9. **Test and evidence matrix:** unit, static/admission, contract, integration, race/concurrency, local Docker PG18, simulated, and live-hosted tests. Cover duplicate dispatch, unknown outcome, wake failure/lease collision, warm pause/resume, stale fence, cancellation during wake, late result, residue, cleanup failure, process-tree kill/orphan, environment leakage, cross-tenant/application access, egress bypass, policy/Skill drift, and non-Go fail-closed behavior. Map every DB-capable suite to exactly one authorized lane and preserve skip/count pins. For each say what it proves and what it does not prove.
10. **Local vs hosted acceptance:** define the local-first control-plane/runtime mode and its durable records using Docker PG18; specify the exact approved PG18 Taskfile lane, disposable-database/schema strategy, canonical image digest, endpoint/version evidence, and what survives restart. Keep hosted Neon branch provenance and `verify-full` TLS checks separate as owner-terminal/live-hosted legs. Identify checks requiring live Fly/Sprite resources. No local simulation may be reported as proof of a hosted network/isolation property.
11. **Policy version rollout and operations:** artifact metadata, compatibility, grandfathering/expiry/revocation, operator visibility, and recovery procedure.
12. **Risks and failure modes:** include design risks, provider limitations, operational cost, cleanup leakage, egress bypass, policy drift, stale callbacks, and unclear ownership. Pair each with prevention, detection, and recovery.
13. **Open owner decisions:** only genuinely owner-controlled decisions. Provide a recommended default, alternatives, consequences, and exact decision needed. Keep this list short; resolve everything that can be resolved from repository evidence or the roadmap.
14. **Final adversarial review:** test the proposed plan against the three original structural blockers (residue, Effect authority, Go trust boundary) and every consolidated acceptance criterion. Identify any remaining blocker honestly.
15. **Design-question coverage audit:** provide a compact matrix mapping each numbered Phase 1 question (1–36) to a decision-register ID, evidence reference, and status. Use only `closed from approved contract`, `recommended—owner approval`, `blocked pending evidence`, or `not applicable with rationale`. No question may disappear into narrative prose. Any `inferred` conclusion must be labeled as such and cannot count as closed without supporting evidence.
16. **Local-first PG18 and container-lifecycle contract:** name the canonical PG18 Docker lane and Taskfile target, image-digest source, endpoint discovery/binding, disposable DB/schema isolation, cleanup owner/labels, safe-reaper semantics, sweep coverage, and failure/skip behavior. Make clear that local PG18 and hosted Neon are different evidence lanes.
17. **Zero-CLI and todo governance:** specify autonomous agent responsibilities, the single owner-action handoff rule, secret-safe evidence capture, and the exact `todo_plan.md`/`todo.md`/versioned-plan/evidence layout this track will use. Include the documentation reconciliation for the stale PG19 statement.

## Required implementation sequence and scope discipline

Use the consolidated roadmap's gates as hard ordering constraints:

- **Gate 0 first:** verify the real enforcement map; select the canonical policy source; pin per-target egress; verify package paths; define policy-to-test and Skill generation/drift contracts.
- **Gate 1 second:** settle envelope, stable identity, Effect/Capability integration, dispatch/reconciliation state machine, fencing, result validation, and Sprite clean-start/disposal semantics.
- **Gate 2 third:** implement the two target adapters and required process/worker lifecycle behavior against the already-settled contracts.
- **Gate 3 fourth:** implement correlated timeline, stuck/orphan diagnosis, and operational recovery against the correctness state machine.

Do not turn these into four parallel feature tracks. Gate 0 determines the real enforcement points and informs the envelope. Gate 1 settles correctness before adapters. Gate 3 observes and explains the agreed semantics rather than defining them after the fact. Parallel work is permitted only **within** a gate after its shared contracts and prerequisites are fixed; never parallelize dependent gates or let separate agents independently decide the same cross-cutting contract.

Keep the plan additive to current architecture. Prefer extensions to existing packages. If you believe a new package, kernel primitive, T1 module, schema, migration, or provider capability is necessary, justify it with a specific cross-Miniapp responsibility, explain why existing mechanisms cannot own it, identify the smallest alternative, and mark any required architecture approval. Do not introduce one just to make the plan look cleaner.

## Planning quality bar — ambiguities must be resolved now

The most expensive mistakes would be discovering during implementation that:

- River, DBOS, Core, and the Effect protocol have overlapping or unclear authority.
- A stable execution ID changes on retry/refactor or is accidentally shared by separate loop items.
- A retry after `Unknown` can run the same business effect twice.
- A warm-paused Sprite resumes with stale authority or retains another task's files.
- “Clean Sprite” means only cold wake, not a provably clean filesystem.
- The platform claims egress control but only sets proxy variables or a policy label.
- The existing Agent Gateway Supervisor is assumed to supervise unrelated process classes without a tested generalization.
- “Per-application isolation” is left as a slogan without a concrete deployment unit and database-role boundary.
- Go static analysis is represented as a proof of arbitrary code safety.
- Agent Skills are generated from a different rule set than admission actually enforces.
- A policy is tightened and existing deployed artifacts have no explicit compatibility/expiry behavior.
- Local tests are mistaken for proof of hosted Fly isolation, egress, or durability.
- Observability is implemented as a second state ledger instead of a view over authoritative effect records.
- A supposedly provider-neutral public API leaks Fly-specific types or lifecycle assumptions.

For each risk, close the design now with a specific contract, a named owner/enforcement point, a test, and a fail-closed behavior where applicable. If the repository or official provider surface cannot substantiate a design, do not guess: mark the exact evidence needed and make it a Gate 0/1 blocker. The plan is not implementation-ready merely because it contains a recommendation; every material recommendation must be backed by repository/provider evidence or explicitly marked owner-dependent. Keep the decision register auditable so an owner can inspect inferred and unverified decisions without trusting a summary verdict.

## Planning output discipline

Produce a decision-focused plan, not a rewritten copy of the roadmap. Target **12,000 words or fewer** for the main plan, excluding linked evidence artifacts. Exceed that target only when a concrete design issue requires it; explain the reason in the plan. Put raw command output, long provider excerpts, and detailed test transcripts in append-only evidence files and link them. Prefer compact decision tables, dependency diagrams, and exact file/symbol references over repeating background. Do not omit a required section merely to meet the length target.

The 36 design questions are intentionally comprehensive. Work through them systematically, but do not claim every question is closed if repository/provider evidence is unavailable. A partial but honest plan with exact blockers is preferable to a superficially complete plan containing invented contracts.

## Agent working rules

- Planning only. No implementation code or behavior changes.
- Do not commit, push, deploy, create live infrastructure, rotate secrets, or run destructive commands.
- Do not ask the user to repeat decisions already recorded in repository plans/ADRs or the supplied context.
- Do not use agent self-attestation as evidence of policy compliance.
- Do not invent API methods, package paths, provider guarantees, test results, ownership, or estimates.
- Prefer repository evidence and official provider documentation over assumptions or older review statements.
- Keep existing user changes intact. Record pre-existing dirty files and avoid modifying them.
- Follow **zero-CLI**: the agent performs investigation, file reads, builds, tests, probes, and evidence capture itself. Never ask the user to run routine terminal commands, paste logs, construct environment variables, or provide file contents that the agent can read. Discover existing bindings/credential files and repository mechanisms; do not request secrets in chat. Do not issue, rotate, revoke, widen, or export credentials.
- Follow **Taskfile-first**: inspect `task --list` first; use the narrowest existing Taskfile target for repeatable work. Shell commands are for one-off diagnosis, not owner procedures. If a future owner-held operation is genuinely required, complete all agent-side work first and present exactly one consolidated owner action—prefer one self-capturing `task <target>` invocation, otherwise a no-CLI dashboard/approval instruction. Never provide a command sequence, `tee`, redirection, or hand-assembled evidence path.
- For any DB-backed local verification, use the Docker PG18 lane only. `task dev:test` is the approved full local Docker DB gate; `task dev:test:focused PKGS=...` is the focused equivalent when justified. Bare `go test ./...` is hermetic-only and cannot substantiate a DB-suite-green claim. Do not use Neon, PG19, PG17, PG16, SQLite, or mocks as substitute evidence for local PG18. If PG18 is unavailable, continue only valid non-DB work and mark DB gates BLOCKED/NOT RUN with the exact cause; do not silently provision another major version.
- Preserve the attached `AGENTS_TODO.md` workflow: one live `todo.md` per execution; plan versions immutable; `todo_plan.md` stable; evidence logs versioned and append-only with target SHA and UTC date; tracker items use `[agent]`/`[owner]` ownership and point to on-disk evidence; check a box only after the evidence exists; keep PASS/BLOCKED/NOT RUN honest; update the tracker in the same turn as each gate/blocker/phase change; append a dated one-line activity log. No tables, copied chat, narrative recap, or duplicate status in `todo.md`.
- Prevent **container sprawl** by following `AGENTS_CONTAINER.md` and `internal/testlifecycle` exactly. Do not add ad-hoc Docker commands, fixed container names, mutable tags, orphan-prone lanes, or containers outside the common lifecycle contract. Every managed container must have a unique name and all five owner labels (`managed`, creator PID, process start time, boot ID, lane), use the single canonical digest-pinned PG18 image, and register bounded cleanup plus common-sweep discoverability. Run safe preflight reconciliation before creating. Never blindly remove by name; only a positively verified dead owner may be reaped in safe mode. Live or unverifiable owners are preserved. `--rm` alone is insufficient; SIGKILL/abrupt-death residue is reconciled on the next preflight/manual safe sweep. Account for every candidate as removed/kept/failed and continue the sweep after individual removal failures. Do not create a new test lane unless justified and covered by lifecycle/sweep tests.
- Do not manually provision Docker resources, run ad-hoc `docker run`/`docker rm` commands, create test containers outside the approved lifecycle, run database migrations, perform live Neon/Fly operations, or execute destructive cleanup for this planning-only task. Read-only discovery (including `task --list`) and source/Taskfile/test inspection are permitted. Do not run a test target if it would create/start/stop a container during this planning-only pass; mark that verification NOT RUN with the exact reason. For later authorized implementation work, the canonical local DB proof remains the existing Taskfile-managed PG18 lane (`task dev:test`, or justified focused equivalent) under the owner-label, safe-reconciliation, and cleanup contract.
- If credentials or owner-only actions are required later, represent them as explicit prerequisites and a safe handoff—not as an instruction for this planning agent to request or obtain secrets.

## Completion report

When finished, report:

1. The exact versioned plan path, `todo_plan.md`, live `todo.md`, and evidence paths created.
2. The branch/commit and worktree state observed.
3. The major design choices closed and the evidence supporting them.
4. Confirmation that the local-first Docker PG18 baseline, zero-CLI, container lifecycle, and todo/evidence workflow were incorporated.
5. The PG19-vs-PG18 documentation conflict and the exact planned reconciliation item.
6. Any remaining owner decisions or hard blockers, with recommended defaults.
7. Confirmation that no implementation code, tests, migrations, dependencies, Taskfiles, deployment configuration, global agent guidance, or runtime behavior were changed, and that no new containers/live infrastructure were created.
8. A concise verdict: **ready for implementation cards**, **ready subject to named owner decisions**, or **blocked pending named evidence/design closure**.
9. A Phase 1 coverage audit showing all questions 1–36 mapped to a decision/status/evidence reference, with inferred and unverified items surfaced explicitly.
10. The count and rationale for any ADRs created; confirm that each corresponds to a named Phase 1 decision and that no more than three were created.
