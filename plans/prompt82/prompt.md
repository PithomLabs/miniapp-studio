# Coding-agent prompt: produce the Miniapp Studio Roadmap 3 implementation plan

## Role and objective

Act as the principal platform architect and implementation-planning engineer for **PithomLabs / Miniapp Studio**. Your task is to translate the approved architecture in `roadmap3_consolidated.md` into a repository-grounded, implementation-ready plan.

This is a **design and planning task only**. Do not implement the roadmap. Do not edit Go source, tests, schemas, migrations, Taskfiles, generated code, deployment configuration, dependencies, or runtime behavior. Your only intended repository change is the implementation-plan document (and, only when genuinely necessary, a small number of clearly identified ADR/design-decision documents). Do not commit or push.

The goal is to resolve architectural and sequencing ambiguity **before** implementation agents begin. A good plan should make the correct implementation obvious, constrain unsafe alternatives, and prevent different agents from making incompatible assumptions. Do not merely restate the roadmap as a list of tasks.

## Required inputs and precedence

Read these inputs before planning:

1. `roadmap3_consolidated.md` — the governing architecture and mandatory design-closure criteria.
2. `roadmap3.md` — the original framing and rationale, where useful.
3. `roadmap3_review.md` — the review findings, only where useful for understanding why the consolidated amendments exist.
4. The current repository state: source, tests, module boundaries, Taskfiles, CI, existing plans, ADRs, and any relevant implementation cards.
5. Existing locked architectural decisions and user-approved constraints, including the current Miniapp Studio roadmap, the Effect/Capability and authorization contracts, the Neon-first database/TLS decisions, and the Taskfile-first development workflow.

Apply this precedence when sources conflict:

1. Explicit user-approved decisions and current accepted ADRs.
2. Current repository contracts and verified implementation behavior.
3. `roadmap3_consolidated.md`.
4. The original roadmap and review commentary.
5. Your own proposal or general convention.

Do not silently override a higher-precedence decision. When a genuine conflict exists, record it, show the concrete alternatives and consequences, recommend one resolution, and mark whether owner approval is required. Do not turn a conflict into an implementation assumption.

If a named input is absent from the workspace, state that fact and continue from the available evidence. Do not fabricate its contents.

## Product and architecture background

Miniapp Studio is a **domain-agnostic platform for creating, governing, and delivering Miniapp software**. Studio owns execution policy, lifecycle, authority, deployment, credential governance, runtime provenance, and conformance. Each Miniapp owns its own business domain, business rules, business records, and business-specific outcomes. Do not introduce Distance-specific booking semantics or other domain-specific concepts into the shared framework.

The execution topology is deliberately small:

- **Fly Machines:** durable Miniapp runtime/Core authority, River queue consumers, DBOS workflow coordination, database access, authorization, leases, retries, provider effects, and authoritative business outcomes. River workers stay on Machines by default and must drain active work before the database pool is closed.
- **Fly Sprites:** isolated, bounded execution for untrusted tool commands, generated-code execution, builds, evaluations, and other agent-influenced work. A Sprite is not the authority for durable business state and must not receive ambient business database or provider credentials.
- **Child processes:** subordinate, short-lived work sharing the parent VM's failure and resource boundary. They require explicit identity, environment projection, bounded lifetime, process-tree termination, and orphan cleanup. The existing Agent Gateway Supervisor is a proven pattern for its current scope, not automatically a universal Miniapp supervisor.

The public Miniapp contract must remain provider-neutral. Fly Machines and Sprites are adapters behind the contract, not concepts that application code must import. Keep the initial target selection to the two approved rows (durable worker on Machine; isolated task on Sprite). Do not design a general placement engine until a real third target exists.

The security doctrine has four layers: agent guidance; typed APIs and blocking static admission checks; immutable artifact admission/deployment; runtime and infrastructure controls. Skills and `AGENTS.md` are guidance, never the security boundary. Go static analysis is useful and blocking for recognized patterns, but it cannot prove arbitrary Go programs safe. Describe artifacts as **accepted after policy checks**, not “proven safe” or sandboxed by admission.

Existing stack and platform constraints remain in force. Reuse the repository's approved Go/Postgres/Neon, DBOS, River, Effect, authorization/grants, Gateway, admission, deployment, and observation mechanisms. Do not add another queue, workflow engine, policy engine, scheduler, generic agent framework, or public Fly dependency. Do not reintroduce local PostgreSQL, a loopback database fallback, weaker TLS, or an alternative database path that conflicts with the current Neon-first / `verify-full` contract. Local mode means the local runtime is the authority; it does **not** automatically mean a local database. State local and hosted durability guarantees separately and verify them against the current repository decisions.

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

For each important claim in the plan, label it **verified in code**, **verified by test**, **verified in official provider documentation**, **inferred**, or **not yet verified**. Include exact repository paths and symbols, test names, and concise evidence references where possible. Never present a previous review's statement as current branch verification.

For external provider behavior—especially Sprite persistence/reset/destruction and Machine/Sprite egress—verify current official Fly documentation and the exact API surface intended for the adapter. Record the date and version/surface checked. A generic “provider supports networking policy” statement is insufficient: identify the concrete control that prevents direct outbound bypass. Do not rely on proxy environment variables alone as proof of egress restriction.

## Phase 1 — close the design questions, not just list them

For every question below, inspect the repository and provider evidence, then make a concrete recommendation. Prefer the smallest extension of existing contracts. For each decision include: chosen design, alternatives rejected, rationale, invariant protected, affected packages/interfaces, proof required, and whether owner approval is needed. Mark unresolved provider capability as a blocker rather than inventing an API.

### A. Authority and topology boundaries

1. Define exactly which component is authoritative for each of: job delivery, durable workflow state, effect identity, effect outcome, execution lease/fencing, cancellation, capability authorization, and final business result. Explain the division between River, DBOS, Core, and the existing Effect protocol. Do not create overlapping sources of truth.
2. Define the hosted boundary precisely: what “per-application Machine/runtime boundary” means operationally (Fly app, Machine, process, or another isolation unit), how multiple replicas work, and what must never be co-located. Keep the roadmap's per-application blast-radius requirement; if the current topology cannot satisfy it, show the gap and make it an explicit prerequisite rather than silently weakening it.
3. Define local mode separately. State which process owns authority, where durable records live, what survives process/device restart, and which guarantees are weaker than hosted mode. Reconcile this with the current Neon-first and TLS contract; do not equate “local runtime” with “local Postgres.”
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

Create `plans/roadmap3_implementation_plan.md`, unless repository conventions clearly require another location. If you choose another path, explain why and use one canonical plan rather than duplicate plans.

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
9. **Test and evidence matrix:** unit, static/admission, contract, integration, race/concurrency, local, simulated, and live-hosted tests. Cover duplicate dispatch, unknown outcome, wake failure/lease collision, warm pause/resume, stale fence, cancellation during wake, late result, residue, cleanup failure, process-tree kill/orphan, environment leakage, cross-tenant/application access, egress bypass, policy/Skill drift, and non-Go fail-closed behavior. For each say what it proves and what it does not prove.
10. **Local vs hosted acceptance:** distinct guarantees, data persistence, authority, test prerequisites, Neon branch provenance/TLS conditions, and which checks require live Fly/Sprite resources. No local simulation may be reported as proof of a hosted network/isolation property.
11. **Policy version rollout and operations:** artifact metadata, compatibility, grandfathering/expiry/revocation, operator visibility, and recovery procedure.
12. **Risks and failure modes:** include design risks, provider limitations, operational cost, cleanup leakage, egress bypass, policy drift, stale callbacks, and unclear ownership. Pair each with prevention, detection, and recovery.
13. **Open owner decisions:** only genuinely owner-controlled decisions. Provide a recommended default, alternatives, consequences, and exact decision needed. Keep this list short; resolve everything that can be resolved from repository evidence or the roadmap.
14. **Final adversarial review:** test the proposed plan against the three original structural blockers (residue, Effect authority, Go trust boundary) and every consolidated acceptance criterion. Identify any remaining blocker honestly.

## Required implementation sequence and scope discipline

Use the consolidated roadmap's gates as hard ordering constraints:

- **Gate 0 first:** verify the real enforcement map; select the canonical policy source; pin per-target egress; verify package paths; define policy-to-test and Skill generation/drift contracts.
- **Gate 1 second:** settle envelope, stable identity, Effect/Capability integration, dispatch/reconciliation state machine, fencing, result validation, and Sprite clean-start/disposal semantics.
- **Gate 2 third:** implement the two target adapters and required process/worker lifecycle behavior against the already-settled contracts.
- **Gate 3 fourth:** implement correlated timeline, stuck/orphan diagnosis, and operational recovery against the correctness state machine.

Do not turn these into four parallel feature tracks. Gate 0 determines the real enforcement points and informs the envelope. Gate 1 settles correctness before adapters. Gate 3 observes and explains the agreed semantics rather than defining them after the fact.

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

For each risk, close the design now with a specific contract, a named owner/enforcement point, a test, and a fail-closed behavior where applicable. If the repository or official provider surface cannot substantiate a design, do not guess: mark the exact evidence needed and make it a Gate 0/1 blocker.

## Agent working rules

- Planning only. No implementation code or behavior changes.
- Do not commit, push, deploy, create live infrastructure, rotate secrets, or run destructive commands.
- Do not ask the user to repeat decisions already recorded in repository plans/ADRs or the supplied context.
- Do not use agent self-attestation as evidence of policy compliance.
- Do not invent API methods, package paths, provider guarantees, test results, ownership, or estimates.
- Prefer repository evidence and official provider documentation over assumptions or older review statements.
- Keep existing user changes intact. Record pre-existing dirty files and avoid modifying them.
- Use Taskfile-first conventions in any proposed developer/CI workflow; do not make owner-side manual CLI steps the default if the repository already has a Taskfile path.
- If credentials or owner-only actions are required later, represent them as explicit prerequisites and a safe handoff—not as an instruction for this planning agent to request or obtain secrets.

## Completion report

When finished, report:

1. The exact plan path created.
2. The branch/commit and worktree state observed.
3. The major design choices closed and the evidence supporting them.
4. Any remaining owner decisions or hard blockers, with recommended defaults.
5. Confirmation that no implementation code, tests, migrations, dependencies, Taskfiles, deployment configuration, or runtime behavior were changed.
6. A concise verdict: **ready for implementation cards**, **ready subject to named owner decisions**, or **blocked pending named evidence/design closure**.
