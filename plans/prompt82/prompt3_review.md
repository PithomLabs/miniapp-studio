## Deepseek


**Mostly yes, but not fully.** The prompt covers the execution lifecycle, process supervision, Sprite residue isolation, dispatch/reconciliation, and the policy registry / Skills enforcement model — that is the core of the Rust-like guardrail architecture. But it has four gaps that matter for the exact questions you are asking: credential security via Fly Connectors, enforcing Sprite-not-Machine for AI agents, rolling updates, and naming Connectors in the reuse list. These are gaps in *specificity*, not in architecture — the prompt asks the right broad questions but does not force the right specific answers. Closing them now is cheap; discovering them during implementation is not.

---

## What the prompt covers well

**Lifecycle, start to shutdown.** Phase 1.D covers task-hold acquisition before spawn, every release path, OS identity, environment projection, process-group termination, bounded reaping, descendant cleanup, supervisor crash behavior, and orphan recovery. Phase 1.D.19 covers SIGTERM/drain/shutdown ordering and when the DB pool may close. Phase 1.C covers Sprite clean-start, disposal on success/failure/timeout/cancellation, tainted-environment prevention, and orphan reconciliation after controller crash. Phase 1.G covers the correlated run timeline, stuck/orphan diagnosis, and the historical wake-timeout/self-lease-snooze failure. This is the full lifecycle.

**Enforcement model.** Phase 1.F requires the canonical policy registry, EX-01 through EX-07 record schema, generated Skills vs admission drift checks, CI meta-tests (policy without enforcement binding fails, policy without executable negative proof fails), artifact policy provenance, and semantic tightening behavior for running deployments. That is the Rust-like "hard to miss" mechanism — a policy that cannot be written without a test that proves rejection.

**Authority separation.** Phase 1.A.1 forces explicit division of job delivery, durable workflow state, effect identity, effect outcome, lease/fencing, cancellation, capability authorization, and final business result among River, DBOS, Core, and the Effect protocol. Phase 1.B.11 forbids exactly-once claims and requires at-most-one authoritative effect through dedupe/fencing.

**Go trust boundary honesty.** The prompt explicitly says "Do not describe artifacts as accepted after policy checks, not 'proven safe' or sandboxed by admission." That is the correct posture.

---

## The four gaps

### Gap 1 — Fly Connectors are not named as the approved credential mechanism

The prompt says "Reuse the repository's approved Go/Postgres/Neon, DBOS, River, Effect, authorization/grants, Gateway, admission, deployment, and observation mechanisms." **Connectors are not in that list.** Phase 1.E.23 asks "Define what credentials, if any, may reach a Sprite" and says "Prefer no long-lived business credentials" — but it does not say "Use Fly Connectors as the approved mechanism" or "Admission must reject a Sprite artifact that declares a long-lived provider credential in its environment."

The Fly Connectors model is exactly the pattern you want enforced: the credential is stored once in the organization, never enters the Sprite, and the Sprite calls a gateway URL that attaches the credential on the way out. That is the "hard to miss" credential boundary. But the prompt does not force the planning agent to treat it as the canonical mechanism, define how admission verifies a Sprite uses it, or define the negative test that rejects a Sprite carrying a raw token.

**Amendment:** Add a Phase 1.E sub-question: "Define how Fly Connectors are used as the approved credential mechanism for Sprites. Specify how admission verifies that a Sprite artifact declares Connector usage rather than embedding a long-lived credential, and the negative test that rejects an artifact carrying `OPENROUTER_API_KEY`, `GITHUB_TOKEN`, or equivalent in its environment." Also add Connectors to the "reuse existing mechanisms" sentence.

### Gap 2 — "AI agents deploy to Sprites, not Machines" is implied but not enforced

The prompt describes the topology: Machines are for durable Miniapp runtime / Core authority / River workers / DBOS coordination / database access; Sprites are for isolated, bounded execution of untrusted tool commands, generated-code execution, builds, evaluations, and "other agent-influenced work." It says "The initial target selection to the two approved rows (durable worker on Machine; isolated task on Sprite)."

But **nothing in the prompt says "Role 2a (AI agent runtime) is agent-influenced work and therefore deploys to Sprites, and admission must reject a Role 2a artifact declared for Machine deployment."** Phase 1.A.2 asks about "per-application Machine/runtime boundary" and "what must never be co-located" — that is the right question, but it does not force the answer "AI agents must never be co-located with the durable Core authority."

Fly's own architecture is explicit: the agent (the brain with credentials and tools) belongs on a Machine; the code it executes belongs in a Sprite. But in your Miniapp Studio model, Role 2a is the agent — and Role 2b is the durable Core. If you allow Role 2a on a Machine alongside Role 2b, you collapse the trust boundary that the whole framework exists to protect. The prompt should make that a policy, not an interpretation.

**Amendment:** Add to Phase 1.A: "Define the deployment-target policy for each Miniapp role. Specify that Role 2a (agent-influenced runtime) deploys to Sprites, Role 2b (durable Core authority) deploys to Machines, and admission rejects any manifest that declares the wrong target for its role. Define the negative test." This becomes a new EX policy (e.g., EX-08) with its own enforcement binding and rejection proof.

### Gap 3 — Rolling updates are not covered

Phase 1.D covers initial spawn, shutdown, and crash recovery. Phase 1.A.2 asks "how multiple replicas work." But **rolling updates — replacing a running Miniapp without dropping in-flight work — are not explicitly in scope.** The lifecycle from start to shutdown includes update, not just deploy and terminate. For River workers, that means draining active jobs, refusing new work, and only then closing the pool on the old version while the new version takes over. For Sprites, it means disposing old execution environments and proving the new ones start clean.

Without this, the plan can be correct for steady-state and shutdown but wrong for the most common operational event: shipping a new version.

**Amendment:** Add to Phase 1.D: "Define the rolling-update lifecycle for both the durable worker (drain, refuse new work, close pool, hand over) and the isolated execution target (dispose old environments, start new ones, prove no residue carries across versions). Define the test that proves in-flight work completes on the old version while the new version becomes ready."

### Gap 4 — Connectors are not in the "reuse existing mechanisms" list

This is a one-line fix, but it matters because the planning agent will treat the list as exhaustive. If Connectors are the approved credential path for Sprites, they belong alongside `grants`, `broker`, `secrets`, and `Gateway`.

**Amendment:** Change "Reuse the repository's approved Go/Postgres/Neon, DBOS, River, Effect, authorization/grants, Gateway, admission, deployment, and observation mechanisms" to include "Fly Connectors" explicitly.

---

## What this means for the prompt's readiness

The prompt is **ready for the planning agent with these four amendments**. None of them is a structural blocker — the architecture is correct, the enforcement model is correct, and the lifecycle questions are the right questions. But the prompt as written would produce a plan that:

- Does not name Connectors as the credential mechanism, so the planning agent might invent a generic credential-injection scheme that duplicates or contradicts the Fly pattern.
- Does not codify "AI agents go to Sprites" as an admission rule, so the planning agent might describe the topology without enforcing it.
- Does not cover rolling updates, so the plan could be complete for deploy-and-terminate but silent on the most common operational transition.

Those are exactly the kind of "hard to miss" guardrails you are asking for. Adding them now — as explicit Phase 1 sub-questions with negative-test requirements — is the cheapest way to ensure the plan covers the entire lifecycle and the credential boundary you care about.

**Verdict: ready with four amendments. Not blocked.**



## Z

# Coding-agent prompt v2: produce the Miniapp Studio Roadmap 3 implementation plan (full-lifecycle edition)

## Role and objective

Act as the principal platform architect and implementation-planning engineer for **PithomLabs / Miniapp Studio**. Your task is to translate the approved architecture in `roadmap3_consolidated.md` into a repository-grounded, implementation-ready plan.

This is a **design and planning task only**. Do not implement the roadmap. Do not edit Go source, tests, schemas, migrations, Taskfiles, generated code, deployment configuration, dependencies, or runtime behavior. Your only intended repository change is the implementation-plan document (and, only when genuinely necessary, a small number of clearly identified ADR/design-decision documents). Do not commit or push.

The goal is to resolve architectural and sequencing ambiguity **before** implementation agents begin. A good plan should make the correct implementation obvious, constrain unsafe alternatives, and prevent different agents from making incompatible assumptions. Do not merely restate the roadmap as a list of tasks.

**v2 scope requirement:** the plan must cover the **entire execution lifecycle** — authoring, build, admission, deploy, first boot, steady-state runtime, update/upgrade, scale/suspend, drain/shutdown, teardown/decommission, and audit — not only the dispatch/execution/recovery core. Every guardrail must be bound to (a) a lifecycle stage, (b) a named enforcement point, and (c) an executable negative test. A guardrail that exists only in guidance is not a guardrail.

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

Repository behavior is **current** truth; the consolidated roadmap is the **target**. Precedence determines which source wins when they describe the same thing; it does not freeze the status quo against a roadmap-mandated change. Do not silently override a higher-precedence decision. When a genuine conflict exists, record it, show the concrete alternatives and consequences, recommend one resolution, and mark whether owner approval is required. Do not turn a conflict into an implementation assumption.

If a named input is absent from the workspace, state that fact and continue from the available evidence. Do not fabricate its contents.

## Product and architecture background

Miniapp Studio is a **domain-agnostic platform for creating, governing, and delivering Miniapp software**. Studio owns execution policy, lifecycle, authority, deployment, credential governance, runtime provenance, and conformance. Each Miniapp owns its own business domain, business rules, business records, and business-specific outcomes. Do not introduce Distance-specific booking semantics or other domain-specific concepts into the shared framework.

The execution topology is deliberately small:

- **Fly Machines:** durable Miniapp runtime/Core authority, River queue consumers, DBOS workflow coordination, database access, authorization, leases, retries, provider effects, and authoritative business outcomes. River workers stay on Machines by default and must drain active work before the database pool is closed.
- **Fly Sprites:** isolated, bounded execution for untrusted tool commands, generated-code execution, builds, evaluations, and other agent-influenced work. A Sprite is not the authority for durable business state and must not receive ambient business database or provider credentials.
- **Child processes:** subordinate, short-lived work sharing the parent VM's failure and resource boundary. They require explicit identity, environment projection, bounded lifetime, process-tree termination, and orphan cleanup. The existing Agent Gateway Supervisor is a proven pattern for its current scope, not automatically a universal Miniapp supervisor.

The public Miniapp contract must remain provider-neutral. Fly Machines and Sprites are adapters behind the contract, not concepts that application code must import. Keep the initial target selection to the two approved rows (durable worker on Machine; isolated task on Sprite). Do not design a general placement engine until a real third target exists.

The security doctrine has four layers: agent guidance; typed APIs and blocking static admission checks; immutable artifact admission/deployment; runtime and infrastructure controls. Skills and `AGENTS.md` are guidance, never the security boundary. Go static analysis is useful and blocking for recognized patterns, but it cannot prove arbitrary Go programs safe. Describe artifacts as **accepted after policy checks**, not "proven safe" or sandboxed by admission.

**Credentials paradigm (Fly Connectors model).** The reference pattern for credential delivery is Fly Connectors: credentials live in the provider's control plane, are attached to outgoing requests per call, and never land inside the execution environment; the environment authenticates by its platform-issued identity, OAuth tokens refresh automatically, and grants are default-deny with path-level allow/block scoping. Studio's `grants`/`broker`/`secrets` components own the framework-level contract; Connectors (or an equivalent) is a provider adapter behind it. Static, long-lived credentials are prohibited at **every** lifecycle stage: not in source, not in build arguments, not in images, not in deployment configuration, not in environment projection. Where Fly's own primitives differ by target class, that difference is part of the model: Fly's OIDC identity service issues tokens **exclusively to Fly Machines**, and Fly app secrets are injected into Machines as environment variables at boot; neither channel may be treated as available to Sprites. Verify the current official Connectors surface during Gate 0 — including whether explicit revocation exists, which is not documented today. If a required primitive is missing, Studio's broker owns the guarantee and the provider gap is recorded as a blocker, never assumed away.

**Target binding is enforcement, not convention.** Whether work runs on a Machine or a Sprite is a declared property of the admitted execution profile, validated at admission, bound at deploy, and made to fail closed at runtime. Sprites are created and destroyed through the Sprites API by the platform adapter; durable authority runs only on Machines. No coding agent or application code chooses the provider API surface, and no configuration path may redirect placement after admission.

The existing stack and platform constraints remain in force. Reuse the repository's approved Go/Postgres/Neon, DBOS, River, Effect, authorization/grants, Gateway, admission, deployment, and observation mechanisms. Do not add another queue, workflow engine, policy engine, scheduler, generic agent framework, or public Fly dependency. Do not reintroduce local PostgreSQL, a loopback database fallback, weaker TLS, or an alternative database path that conflicts with the current Neon-first / `verify-full` contract. Local mode means the local runtime is the authority; it does **not** automatically mean a local database. State local and hosted durability guarantees separately and verify them against the current repository decisions.

The Distance work supplies reusable infrastructure lessons, not business-domain requirements: separate execution from authority; never inherit ambient credentials; supervise process trees; correlate dispatch, lease, wake, retry, and recovery; distinguish filesystem persistence from process continuity and durable state; and distinguish simulated, local, and live-hosted proof.

## Lifecycle coverage mandate (LC)

The plan must demonstrate coverage of all ten lifecycle stages. For each stage, name the authoritative enforcement point and at least one executable negative test.

| Stage | Scope | Coverage before v2 |
| --- | --- | --- |
| LC-1 Authoring & codegen | agent identity, skill/policy version delivery, scaffold guarantees | partial |
| LC-2 Build & supply chain | artifact provenance, dependency pinning, build-time secret hygiene | not covered in v1 |
| LC-3 Admission | immutable artifact validation, policy digest | covered |
| LC-4 Deploy & first boot | target binding, boot-time self-verification, old-version drain | partial |
| LC-5 Steady-state runtime | leases, fencing, egress, supervision, credential projection | covered |
| LC-6 Update & upgrade | in-flight workflow compatibility, policy tightening, rollback | partial |
| LC-7 Scale & suspend | auto-stop/autostart, warm pause, cold wake | partial |
| LC-8 Drain & shutdown | SIGTERM ordering, pool close, deploy-triggered shutdown | partial |
| LC-9 Teardown & decommission | grant revocation, verified destruction, zombie sweep | task-level only in v1 |
| LC-10 Audit & provenance | actor identity for every lifecycle event | thin in v1 |

Rules:

- Every EX policy states which LC stages it binds.
- Any stage with no enforcement binding is a gap the plan must either close or explicitly accept with owner approval. Empty cells are findings, not omissions to ignore silently.
- Lifecycle completeness is a plan-level acceptance criterion, checked in the final adversarial review.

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
- **The build and deploy pipeline as it actually exists:** where artifacts/images are produced, what identity binds an artifact to its admission record, whether any build-time secrets exist today, and what the deploy path injects (env vars, secrets, configuration).
- **The credential lifecycle end to end:** issuance, scoping, expiry, renewal, rotation, revocation, and audit of grants/broker/secrets today — including what in-flight work experiences when a grant is revoked mid-execution.
- **Teardown and destruction paths:** what happens to Machines, Sprites, task resources, DB roles, and Neon branches today when a task, application, or tenant is removed; whether destruction is verified or assumed.
- **First-boot behavior:** what a newly deployed runtime does today, if anything, to verify its own profile, grants, and target before accepting work.
- **DBOS application-version configuration in the repo:** explicit `ApplicationVersion` vs auto-upgrade, and observed River/DBOS behavior across deploys with in-flight workflows.
- Current database tenancy model, per-application roles, RLS, runtime identities, deployment boundaries, and any existing cross-tenant tests.
- Existing Taskfiles, local/hosted run modes, Neon branch/environment contracts, `verify-full` TLS rules, CI gates, test conventions, and plan/card structure.
- Existing Skills, `AGENTS.md`, framework instructions, generated prompt/documentation workflows, and how agents discover framework-version-specific guidance.

For each important claim in the plan, label it **verified in code**, **verified by test**, **verified in official provider documentation**, **inferred**, or **not yet verified**. Include exact repository paths and symbols, test names, and concise evidence references where possible. Never present a previous review's statement as current branch verification.

For external provider behavior — especially Sprite persistence/reset/destruction, Machine/Sprite egress, Connectors grant/revocation semantics, and the Machine-only OIDC channel — verify current official Fly documentation and the exact API surface intended for the adapter. Record the date and version/surface checked. A generic "provider supports networking policy" statement is insufficient: identify the concrete control that prevents direct outbound bypass. Do not rely on proxy environment variables alone as proof of egress restriction.

## Phase 1 — close the design questions, not just list them

For every question below, inspect the repository and provider evidence, then make a concrete recommendation. Prefer the smallest extension of existing contracts. For each decision include: chosen design, alternatives rejected, rationale, invariant protected, affected packages/interfaces, proof required, and whether owner approval is needed. Mark unresolved provider capability as a blocker rather than inventing an API.

### A. Authority and topology boundaries

1. Define exactly which component is authoritative for each of: job delivery, durable workflow state, effect identity, effect outcome, execution lease/fencing, cancellation, capability authorization, and final business result. Explain the division between River, DBOS, Core, and the existing Effect protocol. Do not create overlapping sources of truth.
2. Define the hosted boundary precisely: what "per-application Machine/runtime boundary" means operationally (Fly app, Machine, process, or another isolation unit), how multiple replicas work, and what must never be co-located. Keep the roadmap's per-application blast-radius requirement; if the current topology cannot satisfy it, show the gap and make it an explicit prerequisite rather than silently weakening it.
3. Define local mode separately. State which process owns authority, where durable records live, what survives process/device restart, and which guarantees are weaker than hosted mode. Reconcile this with the current Neon-first and TLS contract; do not equate "local runtime" with "local Postgres."
4. State which processes are trusted control-plane components, which are trusted-after-verification Miniapp runtime code, and which are untrusted/agent-influenced code. Provide a principal/process/host/credential/network matrix. In particular, distinguish the agent's build/tool execution from the deployed Miniapp process.

### B. Stable identity, Effect semantics, and recovery

5. Specify how the stable logical execution/effect identity is derived from the business `LogicalKey` and call site. Do not use attempt IDs, timestamps, random IDs, stack traces, or source line numbers as stable identity. Resolve call-site stability across refactors, loops/fan-out, repeated calls, version changes, and intentional re-execution. Prefer explicit stable call-site identifiers if needed. Define collision handling and what changing an identity means for already-running or replayed work.
6. Show the exact application-facing API shape as an Effect-invoked Capability using existing repository conventions. Define where that API is legal and how use from synchronous request handlers or bypass paths is rejected. Do not retain a free-standing `executor.Execute(...)` path or create a second effect authority.
7. Define the dispatch/reconciliation state machine, including at least `NotDispatched`, `Dispatched`, and `Unknown` dispatch certainty, and distinguish these from execution/terminal outcomes such as completed, failed, timed out, cancelled, or fenced. For every state, define which component may transition it, what durable evidence is recorded, and which next actions are legal.
8. Define duplicate behavior: same logical identity must attach/deduplicate rather than create a second business effect. Define how the system proves "not dispatched," how it finds or attaches to a possibly live execution, and the bounded recovery path when certainty cannot be established. No blind redispatch after `Unknown`.
9. Define fencing across retries, lease renewal/expiry, warm pause, cold wake, cancellation during wake, delayed callbacks, and result-after-cancel. The durable authority — not a Sprite's local clock — must decide whether a callback is current. Specify monotonic generation/token semantics and how stale work is prevented from reporting an authoritative result.
10. Define result validation: versioned input/output schemas, maximum sizes/resource limits, authentication of callback, treatment of all Sprite output as untrusted, and behavior for malformed or oversized results.
11. State explicitly whether the guarantee is at-most-one authoritative business effect through dedupe/fencing rather than claiming impossible exactly-once execution. Separate "execution may run more than once" from "only a current, authorized result is accepted."

### C. Sprite lifecycle and residue isolation

12. Preserve per-task isolation as the default. Define the precise meaning and allowed use of per-task, per-application, and per-tenant scopes. Cross-tenant reuse is prohibited. Cross-application sharing is prohibited by default; any same-trust-domain exception must be explicit, justified, and proven by tests — not inferred from a common tenant ID.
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
22. For **each target separately** (Machine and Sprite), name the actual egress enforcement mechanism, enforcement owner, bypass resistance, DNS/IPv4/IPv6 behavior, and negative connectivity test. Distinguish "network disabled," "allowlisted through an enforcing proxy/gateway/firewall," and "unrestricted." If a required policy cannot be enforced for a target, admission must reject that request or networking must be disabled. Do not describe a policy field or adapter option as enforcement without proof.
23. Define what credentials, if any, may reach a Sprite. Prefer no long-lived business credentials; define the minimum scoped callback capability and how it expires/revokes. Define what the runtime can still do with its own legitimately granted credentials, since admission cannot prevent all misuse inside arbitrary Go code.

### F. Policy registry, Skills, and drift prevention

24. Choose the canonical machine-readable policy registry location and schema by inspecting repository conventions. It must remain a small versioned data source consumed by existing `admit`/generation mechanisms, not a new policy engine or service.
25. Define the exact EX-01 through EX-12 record schema. Each policy needs: stable ID/version, invariant/scope/severity, target/artifact applicability, guarantee class (`typed`, `detected`, or `bounded`), authoritative enforcement binding, negative/conformance test references, Skill/docs references, remediation text, and rollout compatibility metadata.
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
34. Define actionable admission errors: policy ID, violated invariant, evidence/location, why rejected, safe remediation, and relevant Skill/docs. Avoid vague "unsafe" failures.
35. Separate non-negotiable platform invariants from permitted configuration (bounded concurrency/resources/deadlines/retry limits) and application-owned business decisions. No application config may weaken tenant isolation, credential boundaries, authorization, fencing, revocation, or required egress enforcement.
36. Explicitly preserve domain agnosticism and non-goals: no new queue, workflow engine, scheduler, policy engine, generic process orchestrator, multi-cloud placement system, K1–K8 primitive, or T1 package unless a separate, evidence-backed ADR justifies it.

### I. Build, deploy, and first boot (LC-2, LC-4)

37. Define what binds a built artifact to its admission record: artifact identity/digest, build provenance, reproducibility expectations, and the failure behavior when the artifact that reaches deploy differs from the artifact admitted. Admission must validate the artifact that will actually run, not a description of it.
38. Define build-time and artifact secret hygiene: admission-level static-secret scanning (database URLs, provider keys, connector tokens, long-lived OAuth refresh tokens), reject-on-detect behavior, and how generated scaffolding makes embedded credentials unnatural to produce in the first place.
39. Define first-boot self-verification: before accepting work, a deployed runtime verifies its own execution profile, target class, grant set, and policy version against the authoritative record; on mismatch it refuses service with a diagnosable error. Define what "refuse" means for each component (web, worker, gateway) and how the operator recovers.
40. Define deploy-time target binding (EX-08): the declared target class is part of the admitted profile; admission rejects a workload-class/target mismatch (isolated/agent work → Sprite-class only; durable authority → Machine-class only); the deployment path physically calls the correct provider API (Machines API vs Sprites API) and contains no code path where an agent or application choice can redirect placement after admission.
41. Define deploy sequencing: drain of the old version, behavior of queued jobs and in-flight leases across a deploy, the maximum tolerated version skew, and the observable signal that a deploy completed safely.

### J. Update, upgrade, and rollback (LC-6)

42. Define durable-workflow compatibility across deploys using the verified DBOS mechanism (explicit `ApplicationVersion` vs auto-upgrade; patching vs versioning strategy). Prohibit breaking changes to stable identity derivation or durable state schemas without a migration contract and owner approval (EX-11). Verify what the repository actually configures today before recommending.
43. Define rollback semantics: what rollback means for durable state, for grants issued under the newer version, for policy versions already attached to artifacts, and for in-flight executions started under the old version. A deploy without a rollback story is not shippable.
44. Define policy tightening across versions end to end (extends item 28): a compatibility matrix for already-running deployments, explicit expiry, and the operator actions per severity level.

### K. Shutdown, teardown, and decommission (LC-8, LC-9)

45. Define the full shutdown contract per component (web, durable worker, gateway): drain ordering, maximum graceful window, active-job behavior, pool close, process-group termination, and orphan sweep — each with a verification test. Include deploy-triggered shutdown, not only operator-initiated shutdown.
46. Define task-level disposal end to end (extends item 14): cleanup on all terminal paths, durable cleanup records, reconciliation after a controller crash, and proof that a tainted environment cannot re-enter circulation.
47. Define application/tenant-level decommission: revoke all grants, destroy Machines, Sprites, DB roles, and Neon branches, **prove** destruction rather than assume it, run a zombie-resource detection sweep, and retain audit records per the retention policy. Define what an operator sees and does when destruction partially fails.
48. Define the credential lifecycle: expiry, renewal, rotation, emergency revocation, and the behavior of in-flight work when a grant is revoked mid-execution (fail closed, bounded cleanup). No credential may outlive the task or deployment that justified it (EX-09).

### L. Credentials via the Connectors paradigm (LC-2, LC-5, LC-9, LC-10)

49. Verify the current official Fly Connectors surface (date and surface recorded): what it brokers, its grant/allow/block model, whether explicit revocation exists, and its release status. Map Connectors as an adapter behind Studio's `grants`/`broker`/`secrets` contract — never as a second authority. If a required primitive is missing (revocation is not documented today), Studio's broker owns the guarantee and the gap is recorded as a provider blocker.
50. Define the enforcement chain for EX-09 across stages: admission scanning (LC-3), deploy-configuration validation with no long-lived secret injection path (LC-4), runtime projection only via the broker at execution time with expiry and fencing (LC-5), and audit of issuance/usage/revocation (LC-10).
51. Define what a Sprite may hold: no raw provider credentials; a minimum scoped callback capability; platform-identity-based access through the Connectors model where the provider supports it; expiry windows bounded well below exfiltration-relevant timescales; and the documented distinction from Machine-only channels (Fly OIDC tokens issued exclusively to Machines; boot-time secret injection into Machines).
52. Define the negative tests: an artifact with an embedded secret fails admission; a runtime with an expired or revoked grant fails closed; leaked-environment detection extends to broker-issued credentials; a Sprite attempting a direct, non-gateway provider call fails under the verified egress policy.

## Phase 2 — produce the implementation plan

Create `plans/roadmap3_implementation_plan.md`, unless repository conventions clearly require another location. If you choose another path, explain why and use one canonical plan rather than duplicate plans.

The plan must be sufficiently precise that implementation cards can be created without re-deciding architecture. Include these sections:

1. **Executive decision and scope:** architecture being implemented, what is explicitly out of scope, and what approval the plan does/does not grant.
2. **Repository baseline:** branch/commit/worktree; verified package map; relevant current behavior including build/deploy/credential/teardown inventories; evidence limitations.
3. **Architecture and authority map:** component responsibility table plus concise sequence/flow for durable dispatch, isolated execution, callback, reconciliation, result acceptance, and (new) deploy, upgrade, rollback, and decommission flows.
4. **Decision register:** every design decision from Phase 1 (items 1–52) with chosen answer, alternatives rejected, rationale, impact, evidence, status (`decided from existing contract`, `recommended—owner approval`, or `blocked pending provider/repository proof`). No bare "TBD."
5. **Contracts to define:** exact proposed Go API/type shapes (illustrative but idiomatic and aligned with actual repository conventions), identity rules, state machine, cancellation/fencing semantics, isolation lifecycle, target contract, policy registry schema, plus the new lifecycle contracts: boot-verification record, grant lifecycle states (issued → active → expired/revoked), deploy-sequencing contract, and decommission plan schema. Do not invent nonexistent current symbols; distinguish proposed types from existing ones.
6. **EX-01–EX-12 traceability matrix:** requirement → authoritative enforcement binding → current gap → planned change/package → negative/conformance test → CI/admission gate → agent remediation. The extended policy set:
   - EX-01 … EX-07 as defined in the consolidated roadmap (ambient credentials, identity/scope envelope, resource requirements, child-process lifetime, egress, delivery authority, correlated outcomes).
   - **EX-08 target binding:** workload class and target class are declared, validated at admission, bound at deploy, and fail closed at runtime; isolated/agent work only on Sprite-class targets, durable authority only on Machine-class targets.
   - **EX-09 credential lifecycle:** no static credentials anywhere in the lifecycle; credentials are brokered, scoped, auto-refreshed where the provider supports it, revocable, and never outlive their task or deployment.
   - **EX-10 verifiable teardown:** destruction of resources and revocation of grants are proven with durable records; zombie-resource sweep exists; cleanup is never assumed.
   - **EX-11 upgrade compatibility:** stable identity derivation and durable state schemas are protected across deploys; breaking changes require a migration contract and owner approval.
   - **EX-12 lifecycle provenance:** every deploy, rollback, policy change, grant change, and teardown event records the acting principal (human or agent) and is independently auditable.
7. **Implementation gates and dependency graph:** follow the consolidated roadmap's order:
   - Gate 0 — enforcement mapping, policy source, and lifecycle inventory (build/deploy pipeline, credential lifecycle, teardown paths, first-boot behavior, DBOS version configuration, Connectors surface).
   - Gate 1 — execution authority and isolation contract (envelope, stable identity, Effect/Capability integration, dispatch/reconciliation state machine, fencing, result validation, Sprite clean-start/disposal).
   - Gate 2 — topology and lifecycle adapters (the two target adapters, deploy binding, first-boot verification, worker lifecycle).
   - Gate 3 — dispatch observability and recovery (correlated timeline, stuck/orphan diagnosis, operational recovery).
   Show prerequisites, parallelizable tasks, hard dependencies, and exit criteria. Do not force unrelated work into one sprint.
8. **Implementation cards/work units:** small, ordered units. For each provide ID, outcome, scope, exact likely packages/paths, dependencies, design decisions already closed, acceptance criteria, positive and negative tests, evidence artifact, rollback/disable strategy, and whether live credentials/provider access are required. Group cards so one agent can implement a coherent vertical slice without crossing ownership boundaries. Do not fabricate owners or estimates; identify the role/skill needed, and estimate only if the repository/process requires it.
9. **Test and evidence matrix:** unit, static/admission, contract, integration, race/concurrency, local, simulated, and live-hosted tests. Cover duplicate dispatch, unknown outcome, wake failure/lease collision, warm pause/resume, stale fence, cancellation during wake, late result, residue, cleanup failure, process-tree kill/orphan, environment leakage, cross-tenant/application access, egress bypass, policy/Skill drift, and non-Go fail-closed behavior — plus the lifecycle additions: embedded-secret rejection, boot-profile mismatch refusal, deploy version-skew behavior, revoked-grant mid-flight, decommission destruction proof, zombie detection, and rollback with in-flight workflows. For each test say what it proves and what it does not prove.
10. **Local vs hosted acceptance:** distinct guarantees, data persistence, authority, test prerequisites, Neon branch provenance/TLS conditions, and which checks require live Fly/Sprite resources. No local simulation may be reported as proof of a hosted network/isolation/credential property.
11. **Policy version rollout and operations:** artifact metadata, compatibility, grandfathering/expiry/revocation, operator visibility, and recovery procedure.
12. **Risks and failure modes:** include design risks, provider limitations, operational cost, cleanup leakage, egress bypass, policy drift, stale callbacks, unclear ownership, and the lifecycle risks (misbound target, credential outliving grant, upgrade orphaning in-flight workflows, unverified teardown, rollback corruption). Pair each with prevention, detection, and recovery.
13. **Open owner decisions:** only genuinely owner-controlled decisions. Provide a recommended default, alternatives, consequences, and the exact decision needed. Keep this list short; resolve everything that can be resolved from repository evidence or the roadmap.
14. **Lifecycle coverage matrix:** stages LC-1 through LC-10 × policies EX-01 through EX-12, with the authoritative enforcement point and the executable negative test in each non-empty cell. Every stage must have at least one binding and one negative test, or an explicitly owner-approved gap with a rationale. This matrix is the completeness proof demanded by the lifecycle mandate.
15. **Final adversarial review:** test the proposed plan against the three original structural blockers (residue, Effect authority, Go trust boundary), every consolidated acceptance criterion, and the lifecycle blockers (target misbinding, credential outliving its grant, upgrade orphaning in-flight workflows, teardown assumed rather than proven). Identify any remaining blocker honestly.

## Required implementation sequence and scope discipline

Use the consolidated roadmap's gates as hard ordering constraints:

- **Gate 0 first:** verify the real enforcement map; select the canonical policy source; pin per-target egress; verify package paths; verify the build/deploy pipeline, credential lifecycle, teardown paths, first-boot behavior, DBOS version configuration, and the official Connectors surface; define policy-to-test and Skill generation/drift contracts.
- **Gate 1 second:** settle envelope, stable identity, Effect/Capability integration, dispatch/reconciliation state machine, fencing, result validation, and Sprite clean-start/disposal semantics.
- **Gate 2 third:** implement the two target adapters, deploy-time binding, first-boot verification, and required process/worker lifecycle behavior against the already-settled contracts.
- **Gate 3 fourth:** implement the correlated timeline, stuck/orphan diagnosis, and operational recovery against the correctness state machine.

Do not turn these into four parallel feature tracks. Gate 0 determines the real enforcement points and informs the envelope. Gate 1 settles correctness before adapters. Gate 2 makes placement and boot fail closed before any workload ships. Gate 3 observes and explains the agreed semantics rather than defining them after the fact.

Keep the plan additive to current architecture. Prefer extensions to existing packages. If you believe a new package, kernel primitive, T1 module, schema, migration, or provider capability is necessary, justify it with a specific cross-Miniapp responsibility, explain why existing mechanisms cannot own it, identify the smallest alternative, and mark any required architecture approval. Do not introduce one just to make the plan look cleaner.

## Planning quality bar — ambiguities must be resolved now

The most expensive mistakes would be discovering during implementation that:

- River, DBOS, Core, and the Effect protocol have overlapping or unclear authority.
- A stable execution ID changes on retry/refactor or is accidentally shared by separate loop items.
- A retry after `Unknown` can run the same business effect twice.
- A warm-paused Sprite resumes with stale authority or retains another task's files.
- "Clean Sprite" means only cold wake, not a provably clean filesystem.
- The platform claims egress control but only sets proxy variables or a policy label.
- The existing Agent Gateway Supervisor is assumed to supervise unrelated process classes without a tested generalization.
- "Per-application isolation" is left as a slogan without a concrete deployment unit and database-role boundary.
- Go static analysis is represented as a proof of arbitrary code safety.
- Agent Skills are generated from a different rule set than admission actually enforces.
- A policy is tightened and existing deployed artifacts have no explicit compatibility/expiry behavior.
- Local tests are mistaken for proof of hosted Fly isolation, egress, or durability.
- Observability is implemented as a second state ledger instead of a view over authoritative effect records.
- A supposedly provider-neutral public API leaks Fly-specific types or lifecycle assumptions.
- A static secret is embedded at build time and survives admission because nobody scans the artifact that will actually run.
- An agent workload is admitted with a Machine-class target because the profile was never checked against the workload class (EX-08).
- A credential outlives its grant because revocation was assumed from the provider and never verified (EX-09).
- A deploy orphans in-flight workflows because application-version behavior was never inspected (EX-11).
- Teardown means "destroy and hope" — destruction is never proven and zombie resources accumulate (EX-10).
- A deployed runtime accepts work with a mismatched profile because no first-boot self-verification exists.
- A rollback silently invalidates durable state or in-flight executions.
- Lifecycle events (deploy, revoke, destroy) carry no actor identity, so nobody can answer "who did this" (EX-12).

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
- If credentials or owner-only actions are required later, represent them as explicit prerequisites and a safe handoff — not as an instruction for this planning agent to request or obtain secrets.

## Completion report

When finished, report:

1. The exact plan path created.
2. The branch/commit and worktree state observed.
3. The major design choices closed and the evidence supporting them.
4. Any remaining owner decisions or hard blockers, with recommended defaults.
5. Confirmation that no implementation code, tests, migrations, dependencies, Taskfiles, deployment configuration, or runtime behavior were changed.
6. Confirmation that the lifecycle coverage matrix is complete: every LC stage has at least one authoritative enforcement binding and one executable negative test, or an explicitly owner-approved gap.
7. A concise verdict: **ready for implementation cards**, **ready subject to named owner decisions**, or **blocked pending named evidence/design closure**.