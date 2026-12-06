The key requirement is to make `api/` an independently developed, isolated developer-facing API—not another Studio control-plane API and not a refactor of the existing runtime.

The prompt below asks the agent to produce an implementation plan only. It also requires an explicit compatibility assessment against the existing Kernel, T1, River, `minirun` and Class D implementation, without modifying them.

# Prompt — Design the Isolated Miniapp Application API Implementation Plan

## Mission

Study the attached `interface_consolidated.md` and produce a rigorous, dependency-ordered implementation plan for the new minimal Miniapp Application API.

The design principle is:

**Maximal engine, minimal developer-facing API.**

The developer declares business intent and implements business logic. The engine owns execution mechanics: identity, authorization, transactions, idempotency, delivery, retries, ownership, fencing, effects, reconciliation, durable progress, signals, timers, recovery, versioning, observability and conformance.

The new API must live in a **separate `api/` directory at the repository root**.

This is a planning task only. Do not implement the API or modify the existing Miniapp Studio codebase.

## 1. Primary design authority

Read the complete attached `interface_consolidated.md`.

Treat it as the proposed target design and preserve its central decisions:

### Four execution classes

| Class | Registration          | Semantics                                                                   |
| ----- | --------------------- | --------------------------------------------------------------------------- |
| A     | `Query` and `Command` | Bounded synchronous execution; Query is read-only, Command is transactional |
| B     | `Job`                 | Independently retryable background operation                                |
| C     | `Batch`               | Durable, resumable, per-record processing                                   |
| D     | `Flow`                | Durable multi-step workflow with waits, effects, timers and recovery        |

Class A has two registration forms because read and write capabilities must be distinct. This does not create a fifth execution class.

### Minimal developer-facing declaration

The proposed `Spec[I]` contains only decisions the engine cannot infer:

- `Permission`
- `LogicalKey`
- `KeyedBy`
- `Uses`
- `Version` (Class D)

Do not casually expand this public declaration with execution plumbing.

### Typed capabilities

Preserve class-specific context types and compiler-enforced capability boundaries:

- `Reader`
- `Writer`
- `Task`
- `Item`
- `Run`

An unsafe operation should not be expressible through the context provided to its handler where Go's type system can enforce the distinction.

### Execution operations

Preserve the five execution verbs:

- `Load`
- `Tx`
- `Effect`
- `Wait`
- `Sleep`

Availability depends on the execution class and context.

### Atomic continuation

Preserve the two transaction-bound continuation operations:

- `Start`
- `Deliver`

They must use the current `Writer` so that the business decision and its required continuation cannot become disconnected.

### External capabilities

Preserve typed provider capabilities with:

- `Call`
- `Reconcile`
- `Classify`

The engine, not business code, owns UNKNOWN classification, reconciliation, quarantine, evidence and safe resumption. Do not expose unresolved external-effect uncertainty as an ordinary application result that developers must manage themselves.

### Minimality

Retry configuration, lease mechanics, cursors, fencing, effect journals, timers, workflow persistence, database pool settings, telemetry setup and conformance implementation belong to the engine or deployment configuration, not individual business-operation declarations.

Preserve the final design's explicit limitations: Go cannot sandbox unrestricted code. Static analysis, admission checks, restricted database roles and deployment controls are required for guarantees that Go's type system cannot enforce.

If you identify a genuine design flaw, document it with evidence and a proposed correction. Do not silently replace the approved direction with another API design.

## 2. Absolute isolation requirement: root-level `api/`

The API must be developed in its own directory:

`api/`

This directory is at the repository root, alongside the existing Studio directories.

The Application API is a developer-facing application programming model for generated Miniapps. It is **not**:

- A new HTTP API for the Studio control plane.
- A replacement for the existing Studio server.
- A replacement for the existing CLI.
- A replacement for the current Mom-n-Pop implementation.
- A new Kernel.
- A new T1 catalogue.
- A second execution runtime or authority.

### Isolation rules

The implementation plan must explicitly enforce the following:

1. All new API-specific source, tests, examples, documentation and API-specific build configuration belong under root-level `api/`.
2. Do not put the implementation under `internal/`, `pkg/`, `miniapps/`, `t1/`, `kernel/` or another existing directory.
3. Do not modify existing Studio source files to accommodate the new API.
4. Do not rewrite existing Miniapp applications to use the new API.
5. Do not change existing public interfaces, import paths or runtime behavior.
6. Do not modify frozen Kernel K1–K8 or D1 contracts.
7. Do not add T1 packages or expand the locked 15-package catalogue.
8. Do not create duplicate implementations of existing authorities.
9. Do not introduce import cycles or reverse dependencies from the existing Studio runtime into the new API.
10. Do not make the existing Studio build or test suite depend on the new API merely because the folder exists.

Existing code may be inspected and referenced as an implementation dependency, but it must not be modified during the planned isolated API work.

If a required capability cannot be implemented without modifying existing code outside `api/`, identify that as an explicit dependency or structural blocker. Do not work around it by silently changing the existing codebase.

### Go module boundary

Investigate the existing Go module structure and recommend the correct isolation strategy.

Explicitly compare:

- `api/` as a package within the root Go module.
- `api/` as a separate Go module with its own `go.mod`.

Assess:

- Dependency direction.
- Internal package access.
- Import-cycle risk.
- Versioning and release boundaries.
- Local development and replace directives.
- Whether root `go test ./...` discovers or excludes the new API module.
- How API-specific tests run independently.
- How Studio can eventually consume or generate applications using this API without becoming coupled to its implementation.
- Whether the API can be imported by an independently exported Miniapp without requiring the Studio checkout.

Recommend one approach and justify it.

Do not create a `go.mod`, alter the root `go.mod`, change root workspace configuration or modify root build files during this planning task.

The plan must make the folder and module boundary unambiguous.

## 3. Existing architecture is authoritative

The new API is a facade over existing approved mechanisms. It must not become a second source of truth.

Inspect the current repository and map each proposed API capability to its actual existing implementation and authority.

At minimum, examine:

- Kernel K1–K8.
- D1 and the authorization boundary.
- The locked T1 catalogue.
- `minirun` and its B/C execution responsibilities.
- River delivery and scheduling.
- K5–K8 external-effect safety, idempotency, retry and receipt responsibilities.
- The existing PostgreSQL-native Class D implementation path and WU-RTD.
- `evalkit`.
- `observe` and lifecycle contracts.
- The Miniapp application and Studio handoff boundary.

Preserve the existing technology boundary:

- Go application framework.
- PostgreSQL as the database.
- Neon as the approved hosted/production PostgreSQL provider.
- River and DBOS only within their existing approved execution-class decisions.
- Class D remains on its PostgreSQL-native implementation path.
- `sslmode=verify-full` and endpoint verification remain production requirements.

Do not introduce Restate or a second durable execution engine.

Do not create a second effect authority, idempotency authority, receipt authority, audit authority or retry authority.

### Important distinction: facade versus mechanics

The API may introduce new developer-facing types and registrations under `api/`.

That does not authorize new underlying Kernel primitives or T1 packages.

Every proposed API feature must identify:

1. The public API expression.
2. The existing mechanism that implements it.
3. The existing authority that owns its truth.
4. Whether that mechanism is already implemented, incomplete, planned or blocked.
5. The adapter or composition required inside `api/`.
6. The conformance test that proves the promised behavior.

If the proposed API promises behavior that the current engine cannot actually supply, mark it as unavailable or dependent on a prerequisite. Never create a fake facade that appears to guarantee functionality without an enforcement mechanism.

## 4. Compatibility audit of the proposed API

Do not assume the illustrative Go signatures compile or map directly to the current repository.

Audit the complete proposal and resolve the following questions in the plan.

### Registration

- `Query`, `Command`, `Job`, `Batch` and `Flow`.
- The generic `Spec[I]`.
- Typed operation references and registration results.
- Operation identity and duplicate registration behavior.
- How registrations become the derived Application Contract.
- How runtime dispatch resolves a registered operation.

Ensure naming collisions do not occur. In particular, distinguish Class D `Flow` registration from the process entry point `miniapp.Run(app)`.

### Context and compile-time safety

Define the capability matrix for `Reader`, `Writer`, `Task`, `Item` and `Run`.

Identify which restrictions Go can enforce at compile time and which require runtime checks or admission analysis.

Do not claim dynamic registration options can change a Go function's static parameter type.

### Transaction and continuation safety

Determine how `Start` and `Deliver` use the active transaction and how they map to existing outbox, approval, durable-signal and checkpoint mechanisms.

Prove the intended atomicity rather than assuming that an API signature provides it.

### External effects

Define how `Capability`, `Effect`, `EffectID`, classification, reconciliation, receipts and quarantine map to K5–K8.

Do not let the public API introduce competing effect lifecycle state.

Do not claim universal provider-level exactly-once delivery.

### Class D durability

Determine exactly how `Load`, `Tx`, `Effect`, `Wait` and `Sleep` compose with the existing PostgreSQL-native Class D engine.

Analyze replay determinism, transaction/checkpoint atomicity, signals, timers, cancellation, version compatibility and recovery.

Do not substitute ordinary uncoordinated database writes for durable transaction boundaries.

If WU-RTD or another required implementation is not complete, make the corresponding API work dependent on it.

### Batch

Determine how `Batch` maps to `minirun` and existing durable batch cursor/claim mechanisms.

Document source identity, deterministic re-derivation, input digest, record identity, progress, partial failure and resume semantics.

Do not implement a second batch engine.

## 5. No interference with current Miniapp Studio work

The current codebase has active release-remediation work, including SB1 serving lifecycle and SB2 probe JSON fixes.

The API plan must not interfere with that work.

Required protections:

- Inspect HEAD, branch and the entire worktree before planning.
- Identify concurrent modifications and untracked evidence.
- Do not assume the old baseline is still current.
- Do not overwrite files, delete evidence or reset the worktree.
- Do not modify SB1/SB2 files or tests.
- Do not modify `plans/prompt77/todo.md` or its current remediation plan.
- Do not modify release evidence or historical adversarial reviews.
- Do not make current release verification depend on `api/`.
- Do not add API dependencies to the existing root build or CI.
- Do not introduce API changes into the current Mom-n-Pop reference application.

The plan should make the Application API a new, independently reviewable development track.

**The current v0.1.0 remediation must reach its own approved completion state before API implementation begins.** Designing the plan now is permitted; starting API implementation or integrating it into the current application is not.

## 6. Implementation plan deliverable

Create the plan inside the root-level `api/` directory:

`api/IMPLEMENTATION_PLAN.md`

If `api/` already exists, inspect all of its contents first. Preserve existing work. Do not overwrite an existing artifact; use a clearly versioned filename and explain why.

The plan must be implementation-ready, not a conceptual essay.

Include these sections:

### A. Executive design decision

State the selected minimal API and its design laws.

Show the complete proposed API in one compact Go listing, clearly marked illustrative until implementation and compatibility are proven.

### B. Isolation architecture

Show the root-level directory structure proposed for `api/`, including:

- Public API.
- Internal adapters/composition.
- Tests and conformance fixtures.
- Examples.
- Documentation.
- Module/build configuration.
- API-specific evidence.

Make clear which parts are public and which are private.

Explain the Go module boundary decision and dependency direction.

### C. Current-to-target architecture map

For every API capability, map:

`Public API → api/ adapter → existing T1/Kernel mechanism → authority → proof`

Identify implementation gaps and prerequisites.

### D. Public API contract

Specify:

- Registration semantics.
- `Spec` fields.
- Operation references.
- Context capabilities.
- Step verbs.
- Atomic continuation operations.
- Capability interface.
- Errors and outcomes.
- Application entry point.
- Contract generation and compatibility rules.

Define the guarantees and explicit non-guarantees.

### E. Four-class implementation design

Provide detailed implementation semantics and work units for A, B, C and D.

For each class specify:

- Registration.
- Execution.
- Identity.
- Authorization.
- Transaction boundaries.
- Concurrency behavior.
- External effect rules.
- Recovery behavior.
- Cancellation behavior.
- Version semantics, where relevant.
- Conformance requirements.
- Known dependencies and blockers.

### F. Dependency-ordered implementation phases

Create phases with concrete work units, not vague activities.

At minimum consider:

1. API isolation and module boundary.
2. Contract types and registration.
3. Class A Query/Command.
4. Typed effect capability and safety boundary.
5. Class B Job.
6. Class C Batch.
7. Class D Flow and WU-RTD composition.
8. Transaction-bound Start/Deliver.
9. Application Contract generation and compatibility checks.
10. Conformance and admission.
11. Independent Miniapp example and export proof.
12. Documentation, versioning and release readiness.

Reorder phases according to actual technical dependencies. Do not assume all proposed work can start independently.

For each work unit state:

- Unique ID.
- Objective.
- Exact files/directories expected to be created under `api/`.
- Existing contracts it depends on.
- Implementation details.
- Acceptance criteria.
- Positive and negative regression tests.
- Conformance evidence.
- Dependencies and blockers.
- Explicit out-of-scope items.

### G. Conformance and verification

Plan tests that establish actual guarantees rather than merely compiling registrations.

Include:

- Tenant isolation.
- Authorization across ingress paths.
- Duplicate and concurrent invocation.
- Logical identity stability.
- Transaction rollback and atomic continuation.
- Stale-worker fencing.
- Unknown outcome quarantine and reconciliation.
- Batch crash/resume and input integrity.
- Flow replay determinism.
- Durable waits, signals and timers.
- Cancellation and expiry races.
- Workflow version compatibility.
- Real process replacement and fresh database connection recovery.
- Exported artifact independence from Studio.
- No API dependency from the existing Studio build.

Clearly distinguish compile-time, runtime, static-analysis, conformance and deployment-level enforcement.

### H. Docker-first verification strategy

Preserve the owner's standing order:

**All feasible local PostgreSQL testing must pass against Docker Postgres before any Neon interaction.**

For the future API implementation, the plan must:

- Determine required PostgreSQL versions from the actual repository CI/test matrix.
- Use disposable local Docker Postgres for all applicable API integration and conformance tests first.
- Prove test connections target Docker, not Neon.
- Complete API-specific local tests and relevant root compatibility checks before Neon.
- Stop on any local failure or unavailable Docker environment.
- Use Neon only for the later authorized hosted integration proof.
- Retain production `sslmode=verify-full` and endpoint verification.

Do not touch Neon in this planning task.

### I. Studio integration boundary

Explain how Studio can eventually discover, generate, validate, package and hand off applications using the new API without becoming coupled to its implementation.

Distinguish:

- The developer-facing application API.
- The Miniapp runtime engine.
- The Studio control plane.
- The generated Miniapp data plane.

Do not change Studio code or integration files now.

List any future integration points outside `api/` as separate, owner-authorized work. They must not be silently included in the isolated API implementation.

### J. Risks, structural blockers and go/no-go gates

Identify technical risks, missing capabilities, assumptions and design decisions requiring owner approval.

Do not hide structural incompatibilities to make the plan look complete.

### K. Completion criteria

Define measurable criteria for considering the isolated API implementation complete and independently usable.

## 7. Plan quality requirements

The plan must:

- Be grounded in actual repository files and contracts.
- Use exact existing package names, interfaces and Taskfile commands where verified.
- Distinguish implemented, partial, planned and missing capabilities.
- Avoid invented commands, package paths or implementation guarantees.
- Prefer reusing existing authorities over creating new abstractions below the API.
- Keep the developer-facing API minimal.
- Put every implementation-specific detail behind `api/`.
- Include a dependency graph or clear phase ordering.
- Include a risk and structural-blocker register.
- Avoid cosmetic refactoring and scope expansion.

If an API feature cannot be delivered without modifying an existing frozen contract, mark it as blocked and explain why. Do not silently expand the scope.

## 8. Planning-only execution rules

This task authorizes **planning only**.

You may create the `api/` directory if it does not exist and write the plan artifact inside it.

You may create an `api/README.md` only if needed to explain that this is the isolated Application API track and point to the implementation plan.

You must not:

- Create Go source files.
- Create or modify `go.mod` or `go.work`.
- Implement any API type, registrar, adapter or engine.
- Modify existing Studio packages.
- Modify Kernel or T1.
- Modify Mom-n-Pop.
- Modify root Taskfiles or CI workflows.
- Modify migrations or database schemas.
- Add dependencies.
- Run Neon operations.
- Commit, tag, push or deploy.
- Begin implementation automatically after writing the plan.

Do not change the canonical Prompt77 tracker. This API plan is a separate future workstream.

## 9. Final report

After writing `api/IMPLEMENTATION_PLAN.md`, report:

1. Repository HEAD, branch and initial worktree state.
2. Whether `api/` existed and what was preserved.
3. The chosen module-boundary recommendation and its rationale.
4. The proposed API structure and dependency direction.
5. The four-class implementation sequence.
6. Mapping to existing Kernel/T1/`minirun`/River/WU-RTD authorities.
7. Structural blockers and required owner decisions.
8. Confirmation that no existing code, tests, build files, current remediation work or runtime behavior was changed.
9. Exact plan path.

The result must be a plan that a coding agent can implement phase by phase without guessing, while the existing Miniapp Studio codebase continues to build and operate independently.

**The separation is a hard architectural boundary, not merely an organizational preference.**

This keeps the new API work isolated under root `api/`, while requiring the agent to prove how it can use existing engine mechanisms without changing their contracts or creating duplicate authorities.