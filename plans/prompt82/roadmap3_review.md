## Claude


# Adversarial Review — `roadmap3.md` (Execution Topology and Enforcement)

- **Date:** 2026-12-06
- **Subject:** two answers lifted from the Distance POC lessons: (1) keep River workers on Fly Machines and use Sprites for isolated execution, with priorities P0 execution topology and lifecycle contract, P1 execution authority and credential boundary, P1 dispatch observability, and a domain-agnostic boundary; (2) a four-level enforcement model (instructions, static, admission, runtime), a single source of truth for Skills and enforcement (policies EX-01 to EX-07), "Rust-like" developer experience, and a P0 enforcement mapping workstream
- **Rule applied:** approve unless there are structural blockers
- **Limits:** a design review. I had no repository, so statements about `gateway/Supervisor`, `agentenv`, `grants`, `broker`, `admit`, `deploy`, `t1/river` and the Distance evidence are taken from the document and marked unverified. Fly behavior is checked only against the Sprites documentation I read earlier (for example, services restart on wake)

---

## 1. Verdict

**Not approved as written. The direction is sound and I would approve it once three structural gaps are closed.** All three are additions to the contract the document proposes, not changes to its philosophy.

| ID | Structural blocker | Locked invariant it would break |
|---|---|---|
| **B-1** | Isolation granularity and state residue are not defined for Sprite execution | Tenant isolation is mandatory; no ambient data or credentials in execution environments |
| **B-2** | The proposed developer API for isolated execution is a free function, which bypasses the effect protocol | One effect authority; unknown outcomes are reconciled, never blindly retried |
| **B-3** | The trust boundary of generated Go code is not stated, so admission and "reject what cannot be proven safe" read as proof | Security claims must have an actual enforcement point and an honest limit |

**What is approved as written:** the three-way process distinction (durable orchestration on a Machine, isolated execution in a Sprite, short-lived child processes); keeping River workers on Machines; the principle that execution is governed by policy, lifecycle and authority, not by Fly-specific concepts; the run-scoped envelope (identity, scope, deadline, fencing, limits, grants); correlated dispatch observability; the four enforcement levels; the single policy source for Skills and enforcement; and "enforcement mapping first."

---

## 2. Structural blockers

### B-1 — Sprite isolation granularity and residue

**Where:** P0 ("bounded task dispatched to an isolated environment") and P1 (envelope, environment allowlist, egress policy). Nothing says *how isolated* the environment is between tasks.

**Problem.** A Sprite persists its filesystem by design. If a Sprite is reused across tasks, tenants or applications, files, caches, build artifacts, checkpoints and any data an earlier task wrote remain for the next task. The document's controls (no ambient credentials, environment allowlist, egress policy) address **credentials and the network**, not **data left behind**. The Distance POC ran a single-tenant flow, which hides this: the first multi-tenant deployment would share a persistent disk across trust boundaries.

**Why it is structural.** The lifecycle contract the document asks for is exactly where this must be decided. Without it, a provider adapter that happens to reuse a warm Sprite breaks tenant isolation while every stated control passes.

**Required amendment.** Add to the execution request and target contract:

- **Isolation scope**: per task, per application, or per tenant. Default per task. Never shared across tenants or trust levels.
- **Starting state**: a clean image or a verified checkpoint restored per task, not "whatever the Sprite last held."
- **Disposal**: destroy or restore to the clean state on completion, failure and cancellation, with the outcome recorded.
- **Residue test**: a conformance test that writes a marker in task A and asserts it is absent in task B for the same and for a different tenant.

### B-2 — Isolated execution must be an `Effect`, not a function

**Where:** "Better framework experience": `executor.Execute(ctx, ExecutionRequest{...})`, offered as what the application developer calls.

**Problem.** Dispatching work to a Sprite is an operation with an unknowable outcome: the wake may time out, the task may have started, the lease may collide on retry (the 10-minute stall the document itself describes). Called as a free function from arbitrary code, including a synchronous handler, it has no stable identity, no unknown-outcome state, no reconciliation and no receipt. That is a second, informal effect path next to the locked effect protocol.

**Required amendment.**

1. Expose isolated execution as a **`Capability`** invoked through the same `Effect` step as any provider call, allowed only where effects are allowed (background work and durable flows), never in synchronous handlers.
2. Identity is derived from the business identity (`LogicalKey`) and the call site, **not** from the execution attempt, so a redispatch is the same effect.
3. Outcome semantics: *not dispatched*, *dispatched*, *completed*, or *unknown* (dispatch may or may not have happened). `Reconcile` queries the execution target by that identity. An unknown dispatch is never blindly redispatched.
4. Fencing: the envelope's fencing token is checked by the callback to Core, so a stale or duplicate execution cannot report a result.
5. The returned result is **untrusted input** to the business logic, validated against a schema before use.

This keeps one effect authority and makes the Distance stall a conformance scenario (a retry meeting its own live lease must attach or fence, never snooze unboundedly).

### B-3 — State the trust boundary of generated Go code

**Where:** Level 2 and 3 ("make unsafe implementations difficult or impossible to admit," "Reject what cannot be proven safe"), and Level 4 ("even incorrectly generated code cannot grant itself additional authority").

**Problem.** The Rust analogy is the document's strength and its risk. Rust's guarantees come from a compiler enforcing a language. Here the framework's types constrain only operations that go through framework APIs. A Go program in a Miniapp process can still open its own sockets, read its process environment, use `unsafe`, reflection or cgo, or depend on a library that does so. Static analysis can find common patterns; it cannot prove arbitrary Go safe, and "impossible to admit" is not achievable. Level 4's last sentence holds for **Studio-mediated authority** (grants, brokered credentials, fencing), not for what an in-process Miniapp can do with the credentials it legitimately holds (its own database role, its own network).

**Why it is structural.** If the roadmap says admission *proves* safety, Studio will deploy generated code believing it is confined, and the compensating controls that actually bound the damage will be under-built.

**Required amendment.** State the boundary and bind the compensating controls to it:

- **Trusted-after-verification, not sandboxed.** Verified Miniapp code runs with the authority of its own process; untrusted code (agents, tool execution, anything an agent can influence at runtime) runs only in Sprites.
- **Blast-radius controls are mandatory, not optional:** one database role per application with least privilege and row-level security, no shared secrets between applications, per-application Machines, secrets brokered through the grants path, and network egress controls where the platform can enforce them (document where it can and cannot).
- **Language of claims:** "rejected unless it meets the policy checks" instead of "proven safe." Each policy states whether it is *impossible to express* (typed API), *detected* (analysis, best effort), or *bounded* (runtime or infrastructure).

---

## 3. Non-blocking amendments (required before the policy set is called complete)

| ID | Amendment | Why |
|---|---|---|
| N-1 | Add a **meta-test**: CI fails if any policy (EX-nn) lacks an enforcement binding and a negative test, and if a Skill references a policy that does not exist | The single-source-of-truth idea only holds if the registry cannot drift from the code |
| N-2 | Policy versioning and grandfathering: how a deployed Miniapp is treated when a policy tightens (warn, block redeploy, require migration) | Avoid breaking running applications or silently skipping new rules |
| N-3 | Name the **egress enforcement point** per target. Sprites expose egress policy; for Machines, state what is enforceable today and what is not | Level 4 lists network restrictions without saying where they are enforced |
| N-4 | Dispatch semantics as **contract tests**, not only observability: duplicate dispatch, stale fence, lease collision after a wake failure, cancellation during wake | The 10-minute stall was a correctness defect with an observability symptom |
| N-5 | Order the work: **enforcement mapping first** (cheap, and it fixes the shape of the envelope and contract), then the envelope, then the topology contract, then observability. The document asks for four items in a sprint it describes as three | Prevents the largest item from starving the cheapest, most clarifying one |
| N-6 | Keep the "selection by capabilities" in P0 to a **static table** of two targets (durable worker on a Machine, isolated task on a Sprite) until a real third case exists | Selection logic is a placement engine by another name |
| N-7 | Confirm consistency with the local-first decision: the document assumes a Machine-hosted Core as the durable authority; that corresponds to the hosted mode, and the MVP's local mode needs its own statement | Avoid two answers to "where does authority live" |
| N-8 | Mark every repository claim (`Supervisor` behavior, package names, tests) as verified or unverified in the next draft | I could not verify them |

---

## 4. Evaluation on your criteria

| Criterion | Assessment |
|---|---|
| **Functionality** | Right abstractions: durable worker versus isolated execution, with Fly as adapters. Gaps: effect semantics (B-2), residue (B-1) |
| **Usability: developer** | Strong. "The secure path is the shortest path" and a generated policy-to-Skill pipeline are the right ideas; the API example needs the `Effect` form |
| **Usability: operations** | Good: correlated events, stuck-execution detection. Add the dispatch contract tests (N-4) so operators see explainable states |
| **Speed** | A Machine-hosted worker avoids Sprite wake latency on the queue path; isolated tasks pay a wake cost, bounded by the lifecycle contract. A prepared clean checkpoint per task (B-1) keeps that cost low |
| **Security** | Strong direction; three gaps above. Everything else (environment allowlist, process-tree supervision, scoped credentials, no ambient database access) is the right control set |

---

## 5. Approval conditions

Approved for the next sprint when:

1. **B-1:** isolation scope, starting state, disposal and the residue test are in the P0 contract.
2. **B-2:** isolated execution is specified as a `Capability` with the outcome semantics above, and the example API is rewritten accordingly.
3. **B-3:** the trust-boundary statement and the mandatory blast-radius controls are added, and the policy table classifies each rule as impossible, detected or bounded.
4. N-1 to N-8 are recorded with owners; N-1, N-3 and N-5 should be done in the sprint.



## Deepseek

**Approval.** No structural blockers. The document is factually grounded against the actual repositories, its architecture is consistent with the repo's own stated invariant, and its enforcement philosophy matches what the codebase already claims to do. Two non-blocking precision notes follow the verdict.

---

## What I verified against the repo

The document's load-bearing claims are accurate:

- **`gateway/supervisor.go` exists and does what the document says.** It imports `github.com/PithomLabs/miniapp-studio/agentenv`; `AgentCredential` has a zero value that is invalid — "spawning without explicit identity refuses"; same-uid spawns are forbidden unless `AllowSameUID` is set, and "serve() never sets it"; `BaseEnv agentenv.Vars` is mandatory; "Children never inherit the gateway's environment".
- **The three named tests exist and pin the invariants.** `supervisor_env_test.go` plants `OPENROUTER_API_KEY`, `STUDIO_DATABASE_URL`, and `SOME_TOKEN` as sentinels, then asserts none reach the child; only `PATH`, `HOME`, `TMPDIR`, `LANG`, `PWD` are allowed; a secret extra refuses the spawn outright. `supervisor_identity_test.go` and `supervisor_security_test.go` are present in the tree.
- **The mechanisms the document maps to exist.** `t1/river` (River adapter), `t1/lifecycle`, `t1/observe`, `admit/`, `grants/`, `broker/`, `secrets/`, `deploy/` with Tier-2 credential injector (W7/NSP-07).
- **The Fly claims match official docs.** Machines send `kill_signal` (default SIGTERM), wait `kill_timeout` (default 5s, max 300s), then SIGKILL; workers can run as a separate process group with `autostop: "off"`. Sprites go warm (VM suspended, process state preserved, 100–500ms wake) then cold (VM stopped, in-memory state dropped, services restart). The document's "warm pause vs cold wake" distinction is exactly right.
- **The four-level model is the repo's own doctrine.** The README states the binding invariant is "enforced programmatically at validation, admission, build, test, and deployment boundaries — **agent instructions alone are insufficient**". The document is not proposing something exotic; it is formalizing what the repo already asserts.

---

## Non-blocking note 1: this is doctrine, not an executable plan

The document is a roadmap/architecture position, not a set of work units with acceptance criteria and sequencing. That is appropriate for its stated purpose, but approval of the *architecture* does not authorize implementation. The implementation must arrive as a delta to `plan3.md` — specifically:

- A P0 workstream that maps each of EX-01 through EX-07 to an existing enforcement point (`admit/` static check, `gateway/` spawn policy, `grants/`/`broker/` runtime check, `deploy/` target validation) and a **negative test that proves rejection**.
- A decision on the "single source of truth" for policies: where the versioned policy set lives (repo file? generated artifact? Studio record?), how Skills are generated from it, and how `admit/` reads it so a skill cannot drift from an admission rule.
- Sequencing relative to `plan3.md`'s P0 (authority/repo discovery), P3 (contracts), P4 (Core durability), and P5 (Role 2a runtime). The enforcement mapping is cross-cutting and should fold into those phases, not run as a parallel sprint.

This is a coordination gap, not a structural flaw.

---

## Non-blocking note 2: "compile-time" is aspirational for Go

Go has no Rust-style compile-time enforcement for "no ambient credentials." The document's enforcement table is honest — EX-01 maps to "Environment builder and tests" (runtime + test), EX-06 to "Admission and dependency guards" (static AST/admission) — but the level labels ("Level 2 — Compile-time and static enforcement") oversell what Go can do. The implementation plan should use precise labels: **typed API surface** (makes the safe path shortest), **static admission analysis** (blocks forbidden imports/patterns in the artifact), and **runtime allowlist** (the Supervisor's env projection and `grants/` check). That avoids promising a guarantee the language cannot deliver.

Related nuance: `gateway/supervisor.go` is the **Agent Gateway** supervisor, scoped to agent child processes. Generalizing its policy to all Miniapp process boundaries is an *extension* (add a role parameter, or extract a shared package), not a drop-in reuse. The document says "This is the pattern I would generalize," which is honest, but the implementation plan must pin whether that means extending the existing supervisor, extracting a shared package, or wrapping it in a new envelope.

---

## Primitives that should be built in (answer to the explicit question)

Yes — four, all as **additions to existing packages**, not net-new engines (consistent with the document's own "no new T1 package, no new kernel primitive" rule):

1. **Enforcement-policy registry.** Today, `AGENTS.md`, Agent Skills, `admit/` checks, and runtime allowlists are maintained separately; the repo asserts they align but has no single versioned artifact that generates the Skill and the admission check from the same rule. This is the highest-leverage gap because it is the only way to guarantee "security survives an agent that ignores or misreads a skill." Home: a small versioned policy file consumed by `admit/` and the Skill generator. Proof: a deliberate divergence test fails admission.

2. **Typed execution envelope.** The Gateway Supervisor has `AgentCredential` + `BaseEnv` for agent spawns, but there is no general `ExecutionRequest` that binds identity, scope, deadline, cancellation/fencing token, resource limits, and capability grants for *worker dispatch to a Sprite* or *arbitrary child execution*. Without it, every new execution target reinvents the policy. Home: extend `gateway/` or a thin `t1/` addition (owner-approved). Proof: a request missing identity or carrying an unapproved capability refuses before spawn.

3. **Dispatch run-timeline.** The Distance POC's 10-minute stall (wake timeout → retry hit its own live lease → full-TTL snooze) is the proof this is missing. The repo has `t1/observe`, but no standard correlated record of queue wait, wake outcome, lease owner/expiry, retry/snooze reason, target identity, and stuck/orphan detection. Home: `t1/observe` + Studio operational records. Proof: reproduce the self-snooze scenario and diagnose it from records alone, without database inspection.

4. **Generalized process-group supervision and orphan reaping.** The Gateway Supervisor already does process-group signaling and bounded wait for agent children. It should be reusable for any spawned work (converters, builds, adapters), with a task-hold acquired before spawn and released on every exit path. Home: extract from `gateway/` into a shared package, or add a role-parameterized path. Proof: kill-tree and orphan tests pass for a non-agent child.

What should **not** be built: a new scheduler, a new queue, a new workflow engine, a generic agent framework, a multi-cloud abstraction, or a Fly-specific dependency in the public SDK. The document is right to defer all of those.

---

**Verdict: approval, no structural blockers.** The architecture is sound, the claims are verifiable, and the enforcement philosophy matches the repo's own invariant. The implementation plan must pin the four primitives above as extensions to existing packages, resolve the policy single-source-of-truth schema, correct the "compile-time" labeling, and sequence the enforcement mapping into `plan3.md`'s existing phases rather than a parallel sprint.



## Z

I'll verify the load-bearing external claims (Fly Sprite isolation model, warm/cold behavior, and the cited repo) before giving a verdict.
Repo and Sprite claims verify. Let me confirm the four specific files cited as the central evidence, since the roadmap hangs its argument on them.
Verification complete. Here is the adversarial review.

# Adversarial review — `roadmap3.md`

## Verdict: **Approval** — no structural blockers

The core thesis (durable authority on Fly Machines, isolated execution in Sprites, skills-are-not-enforcement, fail-closed admission) is sound, internally coherent, and survives fact-checking.

## Factual claims — verified, not taken on faith

- **Sprite isolation model**: confirmed. Fly's own docs describe Sprites as hardware-isolated Firecracker microVMs with their own kernel (fly.io/learn/firecracker-vs-gvisor, fly.io/sprites, docs.fly.io/sprites/concepts/lifecycle). The doc's opening claim — "not an OS child process, a separate microVM" — is accurate, not hallucinated.
- **Warm/cold lifecycle**: confirmed. Warm = suspended with processes resumed in place; cold = filesystem persists, services restart. The doc's argument only needs "process continuity is not guaranteed," which is the conservative direction — the community thread ("reported-cold Sprite woke with its original process running") actually makes the doc's caution *more* justified, since "cold" is fuzzier than its text implies.
- **River lifecycle claim** (drain-then-close-pool, runs in client process, app's DB pool): consistent with riverqueue docs.
- **Repo citations**: all four cited files exist in `PithomLabs/miniapp-studio` (`gateway/supervisor.go`, `supervisor_env_test.go`, `supervisor_identity_test.go`, `supervisor_security_test.go`), and the referenced components (`agentenv`, `grants`, `broker`, `secrets`, `admit`, `deploy`, `t1/` locked module with a River adapter) all match the actual repo. The evidence base is real, not invented.

## Non-blocking findings (fix before agents consume this)

1. **Sprint scope self-contradiction.** Section 4: "I would deliberately limit the sprint to three priorities." The answer then adds a fourth workstream, another P0. Four P0/P1 workstreams in one sprint contradicts the stated discipline. Trivial fix: make enforcement mapping *the* P0 and explicitly demote or defer one P1 — but it should be resolved, because scope discipline is the doc's own selling point.
2. **EX-05 (no unauthorized egress) is the weakest row in the policy table.** Its claimed enforcement point is "provider adapter and runtime policy," but Fly's own comparison page says a Sprite's outbound network is open until you apply a firewall — per-target egress policy is *not* an adapter switch; it implies an egress proxy/gateway with identity-aware filtering. That is real build work, and it's the one policy whose cost the doc underestimates. Cost it honestly or cut EX-05 from the sprint.
3. **Fencing must explicitly cover the warm-pause case.** The doc diagnoses the 10-minute stall correctly (stale live lease + retry after wake), but the P1 "execution envelope" spec never states that fencing/lease semantics must account for a process frozen mid-job (no clock advancement while suspended, retry colliding with the pre-freeze lease). One sentence in the envelope spec closes the loop on its own war story.
4. **Level 2 enforcement silently assumes Go-only.** AST analysis and import guards work because Miniapps are Go-only (the repo confirms this). If any non-Go artifact ever enters the pipeline, there is no Level 2 — the doc should state that such artifacts fail closed at Level 3 admission rather than leaving the gap implicit.
5. **Citation hygiene / provenance artifacts.** The document is a raw ChatGPT export: favicon `<image>` links, "fly.io+1"/"GitHub+1" citation junk, `utm_source=chatgpt.com` on all four sources, and the `prompt`/`answer` transcripts appended verbatim. Since this doc is explicitly meant to be read and implemented by coding agents, strip the artifacts — an agent will otherwise ingest the junk as content.
6. **Minor**: `t1/lifecycle` and `t1/observe` weren't individually confirmed from the repo landing page (only that `t1/` is a locked 15-package module). Verify the exact paths before the enforcement table is treated as authoritative.

## Why approval despite the above

None of the findings invalidate the architecture or make the plan unactionable: no load-bearing factual error, no contradiction between the two halves' security model, and every flagged item has a one-line or one-sprint-scope fix. The doc's strongest property — that every hard requirement is mapped to a named enforcement component with a negative test, using mechanisms that verifiably exist in the repo — is exactly what makes it safe to approve.
