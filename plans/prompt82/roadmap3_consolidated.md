# Miniapp Studio Roadmap 3 — Governed Execution and Enforced Framework Rules

**Status:** Consolidated architecture and ordered roadmap  
**Purpose:** Define how Miniapp Studio places execution, governs execution authority, and makes security requirements enforceable for both developers and coding agents.  
**Decision posture:** The architectural direction is accepted. The contract amendments in this document are mandatory design closure criteria before implementation is treated as ready.

---

## 0. Executive decision

Miniapp Studio should make execution a first-class, governed capability without making Fly-specific infrastructure part of the public Miniapp programming model.

The standard topology is:

1. **Durable orchestration and business authority on Fly Machines.** The Miniapp runtime/Core owns durable work, authorization, database access, leases, retries, provider effects, and authoritative business outcomes. River workers remain on Machines. DBOS workflow coordination and provider-effect orchestration remain with the durable runtime.
2. **Bounded, isolated execution in Fly Sprites.** Sprites host untrusted code execution, tool commands, builds, evaluations, and other bounded tasks that need a separate VM boundary. A Sprite does not become the authority for durable business state.
3. **Short-lived child processes only for subordinate work.** A child process shares its parent VM's resource and failure boundary. It is useful for helpers and bounded utilities, but it is not a substitute for Sprite isolation.

The public framework contract describes identity, scope, capabilities, lifecycle, resource bounds, and outcomes. Fly Machines and Sprites implement that contract through adapters.

The security philosophy is equally important:

> Teach agents what to do. Make the supported implementation path easy to generate. Make violations difficult to express. Reject artifacts that fail policy checks. Enforce the guarantees that must remain true at runtime and infrastructure boundaries.

This roadmap describes the **hosted topology**. Local development must use the same authority and effect contracts, but its authority is the local runtime—not an implied Fly Machine. Local persistence, restart behavior, and durability guarantees must be stated and tested separately; a local development process must not be described as durable merely because it uses the same interfaces.

## 1. Execution topology

### 1.1 Durable orchestration — Fly Machine

The durable runtime owns:

- Durable job consumption, scheduling, authorization, database connections, leases, retries, and authoritative results.
- River workers and their lifecycle.
- Core/API operations and DBOS workflow coordination.
- Provider effects and the durable dispatch authority.
- The decision to authorize, dispatch, reconcile, cancel, or reject work.

Keep River workers on Machines. River runs worker functions in the client process and uses the application's database pool. Shutdown must stop new work, drain active jobs, and only then close the pool. Dedicated worker process groups or Machines allow independent scaling and resource isolation from web/Core processes. Configure graceful termination and a bounded shutdown window appropriate to draining.

A Sprite is not required merely to isolate the queue consumer: a dedicated worker Machine already provides a separate VM boundary. River inside a Sprite is technically possible, but it is not the default durable-consumption layer. It would require an explicitly designed worker that tolerates suspension, restart, duplicate execution, and wake uncertainty.

### 1.2 Isolated execution — Fly Sprite

Use a Sprite for bounded execution that must not receive ambient business authority. Examples include untrusted tool execution, generated-code execution, builds, evaluations, and resource-intensive isolated tasks.

A Sprite receives only the capabilities and inputs explicitly authorized for one execution. It must not receive ambient database credentials, provider credentials, or broad control-plane secrets. It reports results through an authenticated, scoped callback or Core/API boundary; the durable runtime remains authoritative.

A Sprite's filesystem persists. Warm and cold lifecycle behavior differ, and process continuity is not a durability guarantee. A cold wake must never be treated as proof that the filesystem is clean. Files, caches, build products, checkpoints, and task data can remain unless the execution lifecycle explicitly resets or disposes of them.

### 1.3 Short-lived child process

Use a child process for a helper, converter, or bounded utility that should be supervised by its parent. It shares the parent's VM, kernel, resource constraints, and failure boundary. It must have an explicit OS identity, a projected environment, a bounded lifetime, process-tree termination, and orphan cleanup.

The Agent Gateway Supervisor is a useful existing pattern, but it is scoped to agent child processes. It is not automatically a general Miniapp process supervisor. Generalization must be implemented deliberately—through a role-aware extension or a shared supervision helper—rather than assumed to be a drop-in reuse.

### 1.4 Why the three boundaries matter

| Boundary | Primary responsibility | Must not be confused with |
|---|---|---|
| Machine runtime | Durable authority and orchestration | An untrusted execution sandbox |
| Sprite | Isolated, bounded execution | The durable business authority or queue owner |
| Child process | Supervised subordinate work | A separate VM or tenant-isolation boundary |

## 2. Reusable lessons from the Distance work

| Observed issue or proof | General framework lesson |
|---|---|
| Agent work ran in a Sprite and called back through Core | Separate execution from authority with an authenticated, scoped protocol. |
| Isolated execution must not access the database directly | Give execution capabilities, not ambient credentials. |
| A child process inherited the wake-service environment | Every process launch needs explicit identity and environment projection. |
| Agent work needed task holds and process-group cleanup | Process supervision must have bounded lifecycle and reliable cleanup. |
| A wake timeout led to an unexpectedly long queue delay | Dispatch, leases, retries, wake outcomes, and reconciliation need one correlated model. |
| An empty Neon database did not prove safe branch ancestry | Provisioning needs authoritative resource identity and provenance checks. |
| Warm Sprite execution worked, but cold-boot proof was incomplete | Filesystem persistence, process continuity, and durable application state are separate properties. |
| Local proof and hosted proof had different coverage | Acceptance must distinguish simulated, local, and live guarantees. |

The reported ten-minute dispatch stall is especially important: a transient wake failure was followed by a retry that collided with its own still-live lease and then snoozed for the full TTL. That is a dispatch and reconciliation correctness problem, not an agent-reasoning problem. The contract and tests must make this scenario explicit.

## 3. Execution contract

### 3.1 Keep target selection deliberately small

For the initial implementation, use a static target table. Do not introduce a general placement engine or dynamic capability-selection system before a real third target exists.

| Work type | Initial target | Contract |
|---|---|---|
| Durable worker | Fly Machine | Long-running queue consumer with drain, retry, lease, health, and shutdown semantics |
| Isolated task | Fly Sprite | Bounded execution with explicit identity, capabilities, clean starting state, cancellation, disposal, and result reporting |

The application describes what it needs. Studio selects only among the approved target rows and validates compatibility. Provider-specific details remain behind adapters.

### 3.2 Typed, run-scoped execution envelope

Every isolated execution request must carry a validated, versioned envelope. At minimum it binds:

- **Application and tenant identity**, plus the execution's authorized scope.
- **Stable logical execution identity**, derived from the business `LogicalKey` and call site.
- **Attempt identity**, separate from the stable logical identity and used for telemetry and individual target attempts.
- **Target/profile requirements**, including resource limits and lifecycle requirements.
- **Deadline and cancellation context.**
- **Fencing information** used to reject stale or duplicate callbacks.
- **Explicit capability grants**, with their scope, expiry, and revocation behavior.
- **Environment and secret allowlists**; credentials themselves must not be copied into an unrestricted execution context.
- **Network-egress requirements** that can be checked against the selected target's actual enforcement capabilities.
- **Input and output schema/version information.**
- **Isolation scope, starting-state policy, and disposal policy** for the execution environment.

Missing identity, scope, deadline, required grants, or required isolation guarantees must fail closed before dispatch. The envelope is a contract, not a bag of optional hints.

### 3.3 Sprite isolation, starting state, and residue

The execution contract must define isolation granularity explicitly. Supported scope labels are per-task, per-application, or per-tenant; the default is **per-task**. A broader scope is an explicit trust-domain decision, not a performance optimization that an adapter may choose implicitly.

Rules:

- A Sprite must never be reused across tenant or trust boundaries.
- Cross-application reuse is prohibited by default. A per-tenant Sprite shared by multiple applications is permitted only when those applications are explicitly assigned to the same trust domain, the policy allows that scope, and isolation/reset tests prove the boundary. Otherwise, keep Sprite state per application or per task.
- Each task starts from a clean image or a verified checkpoint restored for that task—not from whatever state a previous task left behind.
- On completion, failure, and cancellation, the adapter must destroy the execution environment or restore it to the approved clean state.
- Cleanup outcome must be recorded. If cleanup or reset cannot be established, the environment must not return to a reusable pool.

**Required residue conformance test:** task A writes a unique marker to the filesystem and task B must not observe it. Run the test for reuse within the same tenant/application boundary and across different tenants. The test must also cover failure and cancellation cleanup. A warm or cold wake is not an acceptable substitute for this proof.

### 3.4 Isolated execution is an effectful capability

The illustrative free-function API in the earlier draft (`executor.Execute(ctx, request)`) is not the approved application-facing model. Dispatching to a Sprite has an uncertain outcome: a wake may time out after the task has started, a callback may be delayed, and a retry may collide with an existing lease. A free function callable from arbitrary code would create a second effect path outside the framework's durable effect protocol.

Instead:

1. Expose isolated execution as a **Capability** invoked through the existing **Effect** protocol.
2. Permit it only in contexts where effects are allowed, such as durable flows and background work. Do not permit dispatch from synchronous request handlers as an untracked side effect.
3. Derive the stable effect identity from the business `LogicalKey` and call site, never from the execution attempt. A redispatch of the same logical operation must resolve to the same effect identity.
4. Keep attempt IDs separate. Attempts may change; the logical effect identity must not.
5. Distinguish dispatch certainty:
   - `NotDispatched`: there is reliable evidence that the target did not receive the request.
   - `Dispatched`: the target accepted the request under the stable identity.
   - `Unknown`: dispatch may or may not have occurred.
6. Reconcile by stable identity. An `Unknown` dispatch must never be blindly redispatched. The runtime must query/attach to the existing execution, prove that no execution exists, or follow a separately defined idempotent same-identity recovery rule.
7. A duplicate request with the same logical identity must attach to or deduplicate against the existing execution; it must not create a second business effect.
8. The callback to Core must present the fencing token. Core rejects stale or superseded executions, even if the Sprite later resumes from a warm pause.
9. Treat every returned result as untrusted input. Validate it against the declared output schema before business logic consumes it.

The lease model must explicitly account for a process frozen mid-job. A suspended process may resume after a newer attempt has acquired authority; the old process must be fenced and must not report an authoritative result. A wake timeout, lease collision, or cancellation during wake must resolve to a bounded attach, reconcile, fence, or terminal outcome—not an unbounded snooze.

### 3.5 Honest trust boundary for generated Go code

Miniapp admission is not a proof that arbitrary Go code is safe or sandboxed. Go types and framework APIs can make supported safe operations easier and can make some prohibited operations unavailable through the supported interface, but arbitrary Go code can still open sockets, read its process environment, use `unsafe`, reflection or cgo, or call libraries that do so. Static analysis detects selected patterns; it cannot prove the absence of all unsafe behavior in an arbitrary program.

Use precise language:

- A Miniapp artifact is **trusted after verification against policy checks**, not sandboxed merely because it passed admission.
- The Miniapp process has the authority of its own runtime identity and credentials. Code in that process can exercise the authority legitimately granted to it.
- A trusted, least-privileged agent-control process may run on a Machine under explicit supervision. Untrusted tool commands, generated-code execution, builds, and other agent-influenced arbitrary code run in a Sprite or an equivalently isolated boundary, without ambient business credentials.
- Level 4 controls prevent code from minting or expanding **Studio-mediated** grants, bypassing the broker, or overriding fencing. They do not prevent code from misusing credentials already available to its own process. That risk is bounded by least privilege and infrastructure isolation.

Mandatory blast-radius controls:

- A dedicated Machine/runtime boundary per Miniapp application; do not co-locate mutually untrusted applications in one unrestricted process.
- A database role per application, with least privilege and row-level security where applicable.
- No shared application secrets across applications.
- Scoped, revocable credentials brokered through the grants/broker path; no ambient database or provider credentials in Sprites.
- Explicit environment projection and secret allowlists for every child process and isolated task.
- Target-specific network-egress controls. The implementation must name the actual enforcement point for each target. If a required egress restriction cannot be enforced for that target, the request must be denied or run with networking disabled; policy text alone is not enforcement.

### 3.6 Process lifecycle and supervision

For every child or bounded execution process, the lifecycle contract must cover:

- Identity and environment projection before spawn.
- A task hold or equivalent ownership record acquired before spawn and released on every exit path.
- Deadline and cancellation propagation.
- Process-group termination and bounded wait/reaping.
- Cleanup of descendants and orphan detection.
- Explicit outcomes for normal exit, failure, timeout, cancellation, and supervisor failure.

The existing Gateway Supervisor demonstrates useful mechanisms for agent child processes. Reuse or generalize those mechanisms deliberately; do not claim its current scope covers all Miniapp processes without adding and testing that behavior.

## 4. Four levels of enforcement

Agent Skills are guidance, not the security boundary. The same hard rule must be represented in the policy source and enforced independently of an agent's ability or willingness to follow instructions.

### Level 1 — Agent instructions

Agent Skills, `AGENTS.md`, framework guidelines, generated task instructions, and examples tell the agent which supported pattern to use. Skills must be versioned and selected for the task and framework version. They reduce mistakes but do not establish compliance.

### Level 2 — Typed API and static admission analysis

Use typed capabilities, constrained constructors, dependency boundaries, Go AST analysis, import guards, and static checks. Prefer APIs that make the safe path the shortest path and make unsupported operations unavailable through normal framework interfaces.

Do not label this level simply “compile-time enforcement.” Go does not provide Rust-style guarantees for arbitrary program behavior. Static analysis is blocking for the patterns it recognizes, but it is not a proof that arbitrary Go code is safe.

### Level 3 — Artifact admission and deployment

Validate the immutable artifact and its provenance, framework/policy version, execution profile, declared resources, grants, credentials, dependency constraints, target compatibility, isolation requirements, and required network policy. An agent cannot declare its own artifact compliant or deploy around a failed policy check.

The initial policy analysis is Go-specific. Any non-Go artifact must fail closed at admission until an equivalent analyzer and conformance suite are explicitly supported.

### Level 4 — Runtime and infrastructure enforcement

Enforce identity, capability scope, credential access, deadlines, cancellation, fencing, resource bounds, process supervision, tenant/application isolation, and network controls at the actual runtime or infrastructure boundary.

Be exact about the guarantee: runtime controls bound the authority that Studio grants and exposes. They do not make arbitrary code harmless after it receives a process identity, database role, or network access. Per-application isolation and least-privilege credentials are therefore mandatory compensating controls, not optional hardening.

### 4.1 Classify every policy claim

Every policy must state which kind of guarantee it provides:

- **Typed / unavailable through the supported API:** a prohibited operation cannot be expressed through the supported framework interface.
- **Detected / blocking static check:** a known pattern is identified and rejected; the check is best-effort with respect to arbitrary Go behavior.
- **Bounded / runtime or infrastructure control:** behavior is constrained at execution time or by the deployment boundary.

Do not use “proven safe” as a generic admission outcome. Use “accepted because it passed the declared policy checks,” and name the limits of those checks.

## 5. One versioned source of truth for policies and Skills

Maintain one small, versioned, machine-readable execution-policy registry. It is a source file and generation input—not a new policy engine or service. The implementation plan must choose its repository location and schema, then make `admit`, Skills, documentation, generated prompts, and deployment/runtime policy bindings consume or derive from that canonical definition.

The initial policy set remains EX-01 through EX-07:

| Policy | Hard requirement | Authoritative enforcement binding | Required negative/conformance proof |
|---|---|---|---|
| **EX-01** | No ambient credential or environment inheritance | `agentenv`/Supervisor environment projection; scoped secret delivery for isolated execution | Plant sentinel secrets in the parent and prove they do not reach the child/Sprite; missing or unapproved environment entries fail closed. |
| **EX-02** | Every execution has explicit identity, application/tenant scope, and authorized capabilities | Typed execution envelope; grants/broker checks; per-application runtime identity and database role/RLS | Missing identity/scope/grant is rejected; cross-application or cross-tenant access is denied. |
| **EX-03** | Target and isolation requirements must be satisfied | Deployment admission and target adapter; clean starting-state and disposal contract | Incompatible target is rejected; residue marker is absent in the next task; failed cleanup prevents reuse. |
| **EX-04** | No unbounded child-process lifetime or orphaned work | Supervisor, cancellation/deadline propagation, process-group termination and reaping | Kill-tree, timeout, cancellation, supervisor-failure, and orphan tests pass. |
| **EX-05** | No unauthorized network egress | Named, target-specific firewall/proxy/gateway or disabled-network boundary; target admission | A negative outbound-connectivity test proves the requested restriction on each supported target. If no enforceable point exists, admission fails closed. |
| **EX-06** | Durable work and isolated dispatch use the approved effect/delivery authority | Effect/Capability protocol; admission and dependency guards against bypass paths | Direct untracked dispatch or unauthorized queue/workflow construction is rejected; same logical effect identity deduplicates. |
| **EX-07** | Execution outcomes are correlated, reconcilable, and recoverable | Durable effect records and the shared dispatch run-timeline/observation path | Unknown dispatch, duplicate dispatch, stale callback, lease collision, wake failure, and cancellation are reconciled without blind retry or silent stall. |

Each registry entry must contain:

1. Stable policy ID and version.
2. Invariant, scope, severity, and the artifacts/targets to which it applies.
3. Guarantee class: typed, detected, or bounded.
4. Authoritative enforcement binding(s), including the responsible package or infrastructure boundary.
5. At least one negative test proving rejection, plus positive conformance cases where applicable.
6. The Skill/documentation references and concise remediation guidance shown to the coding agent.
7. Policy compatibility and rollout behavior when the rule changes.

### 5.1 Registry integrity meta-tests

CI must fail when:

- A policy has no authoritative enforcement binding.
- A policy has no negative test.
- A Skill or generated instruction references a policy ID that does not exist.
- A policy binding points to an unknown or removed enforcement component.
- Generated Skills/documentation drift from the canonical policy definition.

Include a deliberate-divergence test: mutate or remove one policy binding in a test fixture and prove that CI/admission detects the mismatch. The policy source, admission behavior, and Skill output must not be independently maintained copies.

### 5.2 Policy versioning and deployed artifacts

Every admitted artifact must record the policy-registry version against which it was checked. A policy tightening must not be silently ignored or silently applied to an already-running artifact.

The implementation plan must define explicit rollout behavior: warn, block new deployment, require migration/rebuild, grandfather for a bounded period, or revoke/stop execution for a critical issue. There is no implicit grandfathering. The decision and any sunset must be recorded against the artifact so operators can explain why it remains deployable or running.

## 6. Developer and coding-agent experience

The secure path should be the shortest path. Application developers should declare the task's inputs, output schema, requirements, and permitted capabilities—not implement Fly wake logic, secret projection, process supervision, lease handling, or retry reconciliation themselves.

The supported conceptual path is:

```text
Miniapp code
    -> declared isolated-execution Capability
    -> existing Effect protocol + stable LogicalKey
    -> authorized dispatcher
    -> approved target adapter (Machine worker or Sprite task)
    -> fenced callback / reconciliation
    -> schema-validated result
```

A raw `executor.Execute(...)` function that can be called from arbitrary synchronous code is not the approved API. The exact public method names and types belong in the implementation plan and must reuse the existing effect authority rather than create another engine.

Coding-agent workflow:

1. **Discover:** Studio supplies the policy set and Skills relevant to the task and framework version.
2. **Plan:** the agent identifies applicable policies, capability requirements, target constraints, and acceptance tests. The plan is checked against framework rules.
3. **Implement:** scaffolding and templates use the supported APIs and safe defaults. The agent does not invent process, credential, or lifecycle plumbing.
4. **Validate:** `studio check` and admission run static, dependency, artifact, and contract checks. Failures identify the violated policy and the remediation.
5. **Test:** conformance tests exercise both allowed and forbidden behavior, including failure, cancellation, duplicate, stale-fence, residue, and egress cases.
6. **Deploy:** Studio independently checks artifact identity, policy version, execution profile, grants, credentials, and target compatibility. Runtime checks remain authoritative.

The agent may propose that a rule is satisfied; it cannot be the authority that certifies compliance. Studio derives the decision from the artifact, policy registry, admission results, and runtime controls.

## 7. Dispatch observability and recovery

The dispatcher, durable worker, and execution target must emit a correlated run timeline. At minimum record:

- Stable logical effect identity and distinct attempt identity.
- Job/run identity, tenant/application identity, and target identity.
- Queue wait, dispatch request, wake outcome, and execution duration.
- Lease owner, expiry, renewal, and fencing generation/token reference.
- Dispatch certainty (`NotDispatched`, `Dispatched`, or `Unknown`) and subsequent reconciliation result.
- Retry, attach, deduplication, snooze, cancellation, cleanup, and recovery reasons.
- Terminal result or failure classification.
- Stuck execution and orphaned-process indicators.

The timeline must let an operator diagnose a self-lease collision or stuck wake without manually inspecting the database or stitching together unrelated machine logs. Observability supplements, but does not replace, the dispatch and effect correctness contract.

Required contract scenarios include duplicate dispatch, stale fencing token, retry colliding with a live lease after wake failure, a warm-paused process resuming after a newer attempt, cancellation during wake, unknown dispatch, result arriving after cancellation, and failed environment disposal.

## 8. Enforcement mapping and implementation sequence

The original priorities are retained, but they are ordered as gates rather than presented as four unrelated workstreams in one sprint. Enforcement mapping comes first because it determines the envelope, API, and target contract. Observability follows the correctness semantics it must explain.

### Gate 0 — Enforcement mapping and policy source (first)

- Inventory EX-01 through EX-07 against the actual repository and infrastructure.
- For each policy, record current enforcement, missing enforcement, negative test, and responsible owner/package.
- Choose the canonical policy registry location/schema and make `admit` and Skill generation consume it.
- Pin the actual egress enforcement point—or the lack of one—for each target.
- Confirm which existing packages and paths are present before treating the mapping as authoritative.

**Exit:** every hard rule has a classified guarantee, enforcement binding, negative test, and remediation path; CI can detect registry/Skill drift.

### Gate 1 — Execution authority and isolation contract

- Specify the typed execution envelope.
- Make isolated execution a Capability through the existing Effect protocol.
- Define stable logical identity, attempt identity, dispatch certainty, reconciliation, fencing, and schema-validated results.
- Define per-task default isolation, starting state, disposal, and residue tests.
- Define process authority and the mandatory per-application blast-radius controls.

**Exit:** no direct untracked dispatch path remains in the supported model; all unknown outcomes reconcile by stable identity; cross-tenant/application residue and stale callbacks are rejected.

### Gate 2 — Topology and lifecycle adapters

- Implement only the two initial target rows: durable worker on Machine and isolated task on Sprite.
- Keep River worker drain/shutdown and the existing durable-effect authority on Machines.
- Add the execution envelope and isolation lifecycle to the Sprite adapter.
- Generalize process supervision only where the existing Gateway Supervisor is insufficient; include holds, process-group termination, bounded reaping, and orphan tests.
- Keep provider-specific details out of the public Miniapp SDK.

**Exit:** both adapters satisfy the same provider-neutral contract and the full lifecycle/isolation conformance suite.

### Gate 3 — Dispatch observability and recovery

- Add the correlated run timeline to the dispatcher, worker, and target adapter.
- Add stuck/orphan detection and explainable retry/reconciliation outcomes.
- Reproduce and close the Distance wake-timeout/self-lease-snooze scenario from records and tests alone.

**Exit:** operators can diagnose and recover every required dispatch scenario without manual database reconstruction.

These gates are a sequence, not a promise that all work fits in one sprint. Break implementation into owner-approved cards with acceptance evidence. Architecture approval does not by itself authorize unbounded implementation scope.

## 9. Domain-agnostic boundary

Miniapp Studio owns how software is executed and governed. Individual Miniapps own what their software means.

| Miniapp Studio owns | Individual Miniapp owns |
|---|---|
| Deployment and execution placement | Business domain and rules |
| Worker, process, and execution lifecycle | Domain-specific jobs and workflows |
| Execution identity, scope, and capability grants | Business authorization policy |
| Credential brokering and resource governance | Business records and truth |
| Dispatch, reconciliation, and runtime observability | Domain-specific outcomes |
| Runtime provenance and framework conformance evidence | Business-specific acceptance criteria |

Studio may understand an execution request, its target, deadline, capabilities, resource profile, and outcome. It must not need to understand whether the task represents a booking, invoice, contact import, payroll rule, or document analysis.

## 10. Explicit non-goals and constraints

Do not build:

- A new scheduler, queue, or workflow engine.
- A generic agent framework or universal process orchestrator.
- A complicated multi-cloud placement abstraction before there is a real third target.
- A Fly-specific dependency in the public Miniapp SDK.
- A new policy engine; the registry is a canonical data source consumed by existing enforcement components.
- A new K1–K8 kernel primitive or T1 package without a separately justified cross-Miniapp need and explicit architecture approval.

Reuse River, DBOS, the existing effect authority, `admit`, authorization/grants, Gateway supervision, deployment validation, and runtime contracts. Add to or extend existing packages where they fit. If a genuinely shared primitive is required, justify it independently rather than smuggling it into this roadmap.

Do not promote Distance-specific booking semantics, Neon branch lineage, or Sprite-specific task APIs into framework-wide concepts. Use provider adapters and a common resource-verification contract where those concerns genuinely recur.

## 11. Repository evidence and verification boundaries

The reviews independently corroborated the existence and behavior of the central Agent Gateway Supervisor evidence:

- `gateway/supervisor.go` exists and requires explicit child identity; unsafe same-UID execution is rejected unless explicitly allowed.
- The Supervisor builds a child environment from an allowlist rather than inheriting the Gateway environment.
- `supervisor_env_test.go`, `supervisor_identity_test.go`, and `supervisor_security_test.go` exist and cover environment leakage, identity, and security behavior.
- `agentenv`, `grants`, `broker`, `secrets`, `admit`, and `deploy` are existing mechanisms to map before adding new infrastructure.

Important limits:

- The Gateway Supervisor is currently scoped to Agent Gateway child processes. Generalizing it to every Miniapp process boundary is new work and requires explicit design and tests.
- The exact `t1/lifecycle` and `t1/observe` paths were not individually confirmed by every review. Verify exact package paths and responsibilities against the working repository before making them authoritative enforcement bindings.
- The repository mapping must be refreshed against the implementation branch at Gate 0. Review evidence is not a substitute for current branch verification.
- Fly target egress enforcement must be pinned per target. Do not infer that a generic adapter setting or runtime policy string blocks outbound traffic.

The final roadmap must remain clean implementation input: no copied chat transcript, favicon markup, tracking parameters, or scraped citation artifacts.

## 12. Acceptance standard

This roadmap is ready to be translated into implementation cards only when:

1. EX-01 through EX-07 each have a canonical definition, guarantee classification, enforcement binding, negative test, and agent remediation.
2. Sprite isolation scope, clean starting state, disposal, and residue tests are explicit.
3. Isolated execution uses the existing Effect authority with stable logical identity, reconciliation, fencing, and schema-validated results.
4. The trust boundary of Go artifacts and the mandatory blast-radius controls are explicit and honestly described.
5. Egress enforcement is named per target; unsupported restrictions fail closed.
6. Policy/Skill drift is blocked by CI meta-tests, and policy-version rollout is explicit.
7. Machine and Sprite adapters satisfy the same provider-neutral contract, with no additional scheduler or workflow engine.
8. Required dispatch, cancellation, stale-fence, lease, residue, cleanup, and process-supervision tests pass.
9. Local and hosted authority modes have distinct, documented durability guarantees.

**Central principle:** Miniapp Studio should abstract execution policy, lifecycle, and authority—not every infrastructure detail. The safe path should be the easiest path for developers and agents, while admission and runtime controls independently enforce the rules that cannot be left to instructions.
