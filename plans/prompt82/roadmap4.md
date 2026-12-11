I would implement the freeze as **a closed, versioned framework contract plus a mandatory Framework Growth Gate**.

The objective is not to stop Miniapp Studio from ever improving. It is to prevent it from gradually accumulating primitives, abstractions, dependencies, APIs, and infrastructure that individual Miniapps should own.

There is already a strong foundation for this in the repository. We should extend that philosophy beyond the Kernel to the entire framework.

One qualification about the evidence: I inspected the public GitHub `main` branch at `b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c`. This does not include your in-flight `vision/v02-impl` worktree commits. I distinguish existing code from recommendations and identify places requiring reconciliation before release.

# **1. What should be frozen?**

I would freeze the **public programming model, architectural boundaries, and framework guarantees**, not the internal implementation.

## **Miniapp Studio v0.2.0 — Frozen Framework Contract**

Release baseline

**1. Application contract**

Miniapp API v3, operation registration, execution classes, typed contexts, and the supported Go programming model.

**2. Kernel**

K1–K8, their semantics, the single PostgreSQL adapter, and the conformance contract. No ninth primitive.

**3. Framework capabilities**

The approved capability catalog, grants, authorization boundaries, Effect integration, and provider contracts.

**4. Operating foundation**

Configuration, database lifecycle, Neon integration, Fly targets, workers, health, shutdown, observability, and resource management.

**5. Governance and enforcement**

Policy registry, admission rules, Skills, templates, conformance suites, dependency policy, and artifact contracts.

**6. Technology boundaries**

Go, Fly.io, Neon PostgreSQL, PG18 as the v0.2.0 target, approved engine integrations, and the existing package dependency directions.

This is particularly important for the Kernel.

The repository already defines a closed K1–K8 surface, with identity, tenancy, authorization, audit, journal, idempotency, retry, and receipts. Its README explicitly identifies one canonical PostgreSQL adapter and shared memory/PostgreSQL conformance tests. [Kernel README](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/kernel/README.md?utm_source=chatgpt.com), [Kernel package documentation](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/kernel/doc.go?utm_source=chatgpt.com).

**The framework should have the same degree of architectural discipline.**

# **2. How I would implement the freeze**

I recommend four concrete mechanisms.

## **A. Create one canonical framework contract manifest**

Do not maintain separate, manually updated version lists in Skills, documentation, admission, templates, and runtime.

There is already a useful starting point in the repository: `FrameworkGetResponse` in `mcp/contract.go` exposes:

- Framework contract version.
- API v3 version.
- T1 catalog version.
- Kernel version.
- Execution classes.
- Template versions and digests.
- Policy version.
- Validator versions.

[Framework contract](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/mcp/contract.go?utm_source=chatgpt.com).

I would evolve this into the canonical machine-readable release contract, for example:

`framework/contract/v0.2.0.json`

It should contain the exact approved versions and digests of all public framework contracts.

I would add the Capability catalog version/digest and the applicable runtime and provider compatibility declarations.

The manifest should be the source from which the framework's discovery response, compatibility checks, and relevant agent instructions are generated.

A Miniapp should be able to identify precisely which framework contract it consumes. An agent must not silently substitute another SDK, catalog, policy version, or execution class.

## **B. Freeze the Kernel using its existing growth controls**

The existing Kernel protections are worth preserving.

| Existing mechanism                  | What it protects                           |
| ----------------------------------- | ------------------------------------------ |
| `kernel/doc.go`                     | K1–K8 identity and version                 |
| `kernel/README.md`                  | Canonical primitive and adapter layout     |
| `kernel/kerneltest/`                | Observable primitive semantics             |
| `kernel/kerneltest/surface_test.go` | Sealed runner API and forbidden re-exports |
| `Taskfile.kernel.yml`               | T1, T2 and static checks                   |
| `scripts/kernel_gate_test.go`       | Prevents silent narrowing of test coverage |
| `AGENTS.md`                         | Explicit no-ninth-primitive rule           |

Sources: [Kernel surface tests](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/kernel/kerneltest/surface_test.go?utm_source=chatgpt.com), [Kernel gate tests](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/scripts/kernel_gate_test.go?utm_source=chatgpt.com), [Taskfile.kernel.yml](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/Taskfile.kernel.yml?utm_source=chatgpt.com).

One important observation: the current `kernel:check` is narrower than the complete growth policy. It checks formatting, vet, and module boundaries. The broader no-ninth-primitive requirement is also documented in architecture guidance. We should ensure CI mechanically protects the actual approved primitive inventory, rather than relying on instructions alone.

After v0.2.0, the rule should be:

- No K9.
- No second PostgreSQL adapter.
- No database, queue, or workflow engine inside Kernel beyond its approved boundary.
- No provider integrations or Miniapp business-domain logic in Kernel.
- No public Kernel surface expansion without the dedicated growth decision.

A future requirement that genuinely needs another Kernel primitive should trigger a separately authorized Kernel architecture/version decision, not a routine framework feature PR.

## **C. Add a framework-level freeze gate**

I would introduce a Taskfile entry such as:

`task framework:check`

It would compose the existing checks rather than reimplement their logic.

**Proposed framework freeze gate**

1. **Contract integrity**

   Check that framework versions, Capability catalog, T1 catalog, execution classes, templates, Skills, and policy registry match the frozen manifest.
2. **API surface integrity**

   Detect unapproved exported API changes, signature changes, removed methods, and changed behavioral contracts.
3. **Kernel integrity**

   Run the existing K1–K8 tests, module-boundary check, adapter conformance, and primitive inventory check.
4. **Architecture integrity**

   Run package dependency, forbidden-import, provider SDK, role-boundary, and approved-technology policy checks.
5. **Capability integrity**

   Verify every registered Capability has its required typed contract, authorization binding, implementation, lifecycle, documentation, and negative tests.
6. **API v3 conformance**

   Run source extraction, admission, derived-contract comparison, runtime enforcement tests, and compatibility checks.
7. **Release integrity**

   Verify the release manifest, pinned dependencies, PG18 test evidence, and compatibility documentation.

The gate should fail closed if an expected contract, enforcement binding, or required test disappears.

The existing `task policy:check` is a useful base. Its implementation already checks dependencies, import boundaries, transitive dependencies, and technology constraints. [Policy checker](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/policy/cmd/check/main.go?utm_source=chatgpt.com).

## **D. Release and freeze the baseline**

The final release sequence should be:

1. Complete all v0.2.0 implementation gates.
2. Run the full framework acceptance suite.
3. Produce the canonical framework manifest.
4. Verify the manifest against the actual source and built artifacts.
5. Run the focused adversarial freeze review.
6. Owner approves the release candidate.
7. Publish and tag v0.2.0.
8. Make subsequent framework work subject to the Framework Growth Gate.

The Git tag and release manifest establish the baseline. Documentation alone does not freeze a framework.

# **3. Framework Growth Gate — when may the framework grow?**

This is the most important part of the proposal.

I would call it the **Framework Growth Gate (FGG)**, modeled on the Kernel growth restriction but covering the entire Studio framework.

It should not become an elaborate approval ceremony. Most proposed changes should be rejected, redirected to an existing mechanism, or accepted as internal implementation fixes without requiring an architectural review.

## **First classify the proposed change**

| Change category                                                      | Default treatment                                      |
| -------------------------------------------------------------------- | ------------------------------------------------------ |
| Bug fix or security fix                                              | Allowed, subject to regression tests                   |
| Internal refactor                                                    | Allowed if frozen behavior remains identical           |
| Miniapp-specific business functionality                              | Must remain in the Miniapp                             |
| New implementation of an existing Capability                         | Allowed within its contract                            |
| New Capability using existing contracts                              | Growth review required                                 |
| New public API or reusable framework abstraction                     | Strict growth review                                   |
| New dependency, database, engine, provider, or infrastructure target | Explicit owner authorization                           |
| New Kernel primitive or additional role                              | Not permitted under the frozen v0.2.0 contract         |
| Breaking public contract change                                      | Requires a separately versioned compatibility decision |

The distinction between a new Capability and a new Kernel primitive is especially important.

A new provider operation might be a perfectly valid new Capability. That does not mean it deserves a new Kernel primitive.

## **The eight growth criteria**

A proposed framework addition must satisfy all applicable criteria.

**1. Generic responsibility**

Does the feature support arbitrary Miniapp development, or is it solving one application's business problem?

This follows ADR-0017, which establishes Studio's domain-agnostic responsibility. [ADR-0017](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/docs/adr/0017-domain-agnostic-studio.md?utm_source=chatgpt.com).

**2. Demonstrated cross-Miniapp need**

Require evidence from at least two genuinely independent Miniapps or distinct workload classes before promoting a one-off solution into a framework-wide abstraction.

A feature needed by only one Miniapp should normally stay in that Miniapp.

This gives concrete effect to ADR-0017's rule that a one-demonstration abstraction must not become Studio-wide.

**3. Existing mechanisms are insufficient**

The proposal must explain why existing Kernel, T1, SDK, Capability, Effect, adapter, or lifecycle mechanisms cannot adequately solve the problem.

Prefer composing existing mechanisms over introducing another subsystem.

**4. Minimal public interface**

The addition must make the developer experience simpler, not create another set of concepts that agents must learn.

The objective remains maximal reusable machinery behind the smallest useful interface.

**5. Explicit authority and enforcement**

Every security-sensitive capability must identify:

- Who can invoke it.
- What grant is required.
- What application/tenant scope applies.
- Where authorization is enforced.
- Whether it requires a durable Effect.
- How cancellation, revocation, retries, and recovery work.
- Which negative tests prove unauthorized behavior is refused.

**6. Correct architectural ownership**

Provider-specific implementations belong behind adapters. Business-domain semantics belong to Miniapps. Kernel receives only responsibilities that genuinely belong to its closed authority model.

**7. Compatibility and migration**

A new public contract must define its version, migration behavior, deprecation policy, compatibility tests, and rollback implications.

**8. Complete implementation evidence**

No Capability or framework abstraction is accepted merely because its interface exists.

It needs working implementation, test coverage, agent documentation/Skills, admission or runtime enforcement where applicable, and clear limitations.

A missing enforcement guarantee means the feature is not ready to be advertised as governed by Studio.

# **4. How coding agents will be bound to API v3**

This is where I would be particularly strict.

**Coding agents must not be trusted to remember the API v3 rules. The supported programming path must make compliance natural, while independent admission and runtime controls reject important violations.**

The public GitHub codebase already has several useful mechanisms.

## **The enforcement chain**

**Framework contract discovery**

Versions, execution classes, policies, validators, approved Skills and Capabilities

**SDK and approved scaffolds**

Typed API v3 registration and supported programming patterns

**Static admission**

AST inspection, imports, permissions, keys, Uses, execution class

**Derived-contract verification**

Compare the declared Miniapp contract with the contract derived from actual Go source

**Runtime authorization and enforcement**

Identity, grants, budgets, target boundaries, Effects and lifecycle

**Conformance and release verification**

Positive tests, negative tests, compatibility and evidence

### **A. Discover the approved API and Skills**

The framework's discovery contract already exposes API v3, Kernel, T1 catalog, classes, policies, validators, and template digests.

The Skill catalog uses strict metadata containing API version, framework minimum version, permissions, capabilities, validators, execution classes, and acceptance criteria. [Skill catalog implementation](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/mcp/skills.go?utm_source=chatgpt.com).

Agents should first discover the supported contract and load only the relevant Skills.

However, Skills are instructions, not security controls. A malicious or mistaken agent can ignore them.

### **B. Make the SDK the natural programming interface**

The existing `sdk/sdk.go` exposes:

- `Query`
- `Command`
- `Job`
- `Batch`
- `Flow`

It uses a typed `Spec` with `Permission`, `LogicalKey`, `Uses`, and `Version`. Operation references also distinguish synchronous from asynchronous registrations.

The SDK performs fail-fast checks for missing permissions, invalid operation placement, missing logical keys, invalid async versions, and unsupported Class A provider access. [SDK implementation](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/sdk/sdk.go?utm_source=chatgpt.com).

This is the right philosophy: developers express business behavior through API v3 rather than inventing independent dispatch, persistence, and authorization paths.

### **C. Static admission independently checks agent code**

`admit/v3register.go` extracts registrations from actual Go ASTs. It recognizes the real SDK import path rather than trusting function names that happen to look similar.

`admit/v3rules.go` implements the static part of the API v3 rules, including:

- Permission presence and format.
- LogicalKey declaration and selected determinism checks.
- `Unkeyed` restricted to read-only Queries.
- Required versions for asynchronous operations.
- Capability reference declaration and resolution.
- Effect call-site membership in `Uses`.
- Class A provider restrictions.
- Batch source presence.
- Flow handler requirements.
- Execution-class and manifest consistency.

See [v3 registration extraction](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/admit/v3register.go?utm_source=chatgpt.com) and [v3 static rules](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/admit/v3rules.go?utm_source=chatgpt.com).

The important detail is that the code itself distinguishes static from runtime enforcement. For example, dynamic Capability references require runtime refusal, and Capability declaration content requires further admission/runtime validation.

We must not advertise a static check as a guarantee that only runtime can establish.

### **D. Compare source against the declared contract**

`admit/derived.go` derives a contract from source registrations, logical keys, declared capabilities, versions, and call sites. It compares that result with the declared Miniapp contract and rejects divergence.

This is essential because an agent must not be able to declare one set of permissions or operations and quietly implement another.

[Derived-contract implementation](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/admit/derived.go?utm_source=chatgpt.com), [ADR-0014](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/docs/adr/0014-derived-contract-check.md?utm_source=chatgpt.com).

### **E. Enforce at runtime**

This is the final authority.

An agent passing static checks does not prove arbitrary Go code is harmless. The actual runtime must still enforce:

- Capability grants and scope.
- Tenant and application identity.
- Authorization at consequential operation boundaries.
- Effect identities and deduplication.
- Fencing and stale callback rejection.
- Resource bounds and budgets.
- Credential isolation.
- Provider and network boundaries.
- Input/output validation.

This is consistent with the repository's own Kernel architecture: authority is enforced only for actions passing through the trusted enforcement boundary. [Kernel architecture plan v4](https://github.com/PithomLabs/miniapp-studio/blob/b50ae1650fd5989e7ea39fe2fbf1263d934e8b7c/plans/zero/kernel-userland-architecture-plan-v4.md?utm_source=chatgpt.com).

## **My proposed non-negotiable agent rule**

A coding agent must never implement business logic by independently recreating a framework-owned concern when an approved API v3 primitive or Capability already exists.

The enforcement should be:

- Skill explains the supported implementation.
- SDK makes the intended implementation straightforward.
- Static admission detects prohibited patterns.
- Derived-contract comparison catches declaration/source drift.
- Runtime enforces authority and lifecycle.
- Conformance tests prove the allowed and forbidden cases.

That is the correct combination for AI-native framework development.

# **5. What must be resolved before we call v0.2.0 frozen?**

My repository inspection found several things that should be explicitly reconciled before the final freeze.

| Finding in public `main` at b50ae16                                             | Required treatment                                                                                    |
| ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `AGENTS_GUIDELINES.md` retains older Builder/control-plane architecture         | Reconcile with the framework-only architecture and current two-role model                             |
| `AGENTS_GUIDELINES.md` §8.3 still specifies PG19 Docker                         | Replace with PG18-only release policy; PG19 deferred                                                  |
| `Taskfile.kernel.yml` describes Neon-only T2 and a retired Docker path          | Reconcile test procedures with the latest owner-approved PG18 Docker default and Neon hosted boundary |
| Kernel no-ninth rule is partly prose-based                                      | Add an automated primitive inventory/frozen-surface check                                             |
| Existing policy checks do not constitute a complete framework growth gate       | Add the overarching `framework:check`                                                                 |
| API v3 implementation plan contains historical baseline/status claims           | Reconcile its status against the actual v0.2 implementation branch                                    |
| Capability static rules do not prove all dynamic/runtime authorization behavior | Require the complete end-to-end Capability acceptance thread                                          |

The PG18 issues are particularly important: the public repository has conflicting database instructions even though your latest v0.2.0 decision is unambiguous. That must be fixed before the freeze manifest is generated.

Also, the API v3 plan records an earlier authoring-versus-execution distinction. The freeze review must validate the actual implementation branch, not blindly inherit older status claims.

# **6. My recommended post-v0.2.0 operating policy**

I would make this the standing rule:

## **Miniapp Studio Framework Growth Policy**

**Default: preserve the frozen framework.**

New business requirements belong in Miniapps. New infrastructure requirements first use existing framework Capabilities and adapters.

A new framework abstraction requires demonstrated cross-Miniapp necessity, a minimal contract, a named enforcement boundary, compatibility guarantees, and conformance evidence.

New Kernel primitives, new roles, alternate databases, queues, workflow engines, and infrastructure providers require an explicit architecture decision and owner authorization.

Security fixes and internal improvements may proceed without changing the frozen public contract, provided conformance remains intact.

Breaking public-contract changes require a separately versioned release and migration decision.

The practical result is that developers and coding agents can continue building new kinds of Miniapps without Studio becoming a different framework every time a new application is created.

**My strongest recommendation:** make `task framework:check` the permanent release and CI gate, use the existing `FrameworkGetResponse` as the foundation of the frozen contract manifest, and make the Framework Growth Gate an explicit extension of ADR-0017 and the existing Kernel growth discipline—not a competing governance system.

That gives Miniapp Studio a stable foundation while still allowing carefully justified evolution.



I would fold these decisions into **the existing v0.2.0 implementation plan**, not create a separate governance plan or another implementation track.

I located `implementation-plan-v2.md`, dated December 10, 2026. It is still marked Proposed, has 24 sections, and already organizes delivery into sequential gates G0–G6 and implementation cards. It also explicitly says cards must implement the architecture, not reinterpret it.&#x20;

implementation-plan-v2.md



My recommendation is to produce **Implementation Plan v3**, preserving v2 unchanged as history. V3 would carry forward all accepted decisions—including PG18 as the sole required PostgreSQL target—and integrate the framework freeze, growth criteria, and API v3 enforcement as actual implementation and release requirements.

## **1. Where the decisions go**

| Existing plan section                    | Integration                                                                                                                                                                                                                                                                                          |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **§1 — Scope and release boundary**      | Define exactly what becomes frozen at v0.2.0: public APIs, role boundaries, package contracts, capabilities, policies, Skills, templates, configuration contracts, supported targets, and conformance expectations. Clarify that internal refactoring and compatible security fixes remain possible. |
| **§4 — Repository boundary**             | Extend ADR-0017's domain-agnostic decision filter into the permanent Framework Growth Gate. Business-specific requirements remain in Miniapps.                                                                                                                                                       |
| **§5–6 — Architecture and dependencies** | Make Role 2a, Role 2b, and UI/Edge ownership enforceable. Freeze public package/export boundaries. Explicitly preserve Kernel K1–K8 as closed: no K9, no second persistence adapter, and no provider-specific behavior in Kernel.                                                                    |
| **§14 — Operating discipline**           | Add a mandatory API v3 workflow for coding agents. Skills guide agents; typed APIs, admission, runtime checks, and conformance tests determine acceptance.                                                                                                                                           |
| **§15 and §18 — Policies and CI**        | Add API v3 enforcement, the canonical framework contract manifest, public-surface drift checks, and the Framework Growth Gate.                                                                                                                                                                       |
| **§19 — Implementation gates**           | Add concrete work cards, dependencies, and acceptance criteria for the new requirements.                                                                                                                                                                                                             |
| **§20 — Test matrix**                    | Add positive and negative tests proving agents cannot bypass API v3 or silently expand framework contracts.                                                                                                                                                                                          |
| **§21 — Migration and documentation**    | Reconcile legacy instructions so agents cannot receive contradictory architecture, role, database, or deployment guidance.                                                                                                                                                                           |
| **§22–24 — Release and review**          | Make successful freeze verification and growth-policy acceptance mandatory before the v0.2.0 release decision.                                                                                                                                                                                       |

## **2. API v3 becomes an implementation requirement, not merely guidance**

The existing plan already mentions v3 contract tests and admission. I would make that requirement much more explicit.

Every coding-agent implementation of Miniapp business logic must follow this path:

1. Discover the versioned framework contract, API v3 documentation, Skills, and declared capabilities.
2. Author business operations using the typed API v3 SDK: Query, Command, Job, Batch, or Flow.
3. Run static admission against registrations, permissions, logical keys, capability references, site usage, versions, and other applicable rules.
4. Derive the application contract from source and compare it with the declared `miniapp.json` contract.
5. Verify the immutable source/artifact snapshot against the applicable policy and capability versions.
6. Run runtime and conformance checks for conditions static analysis cannot establish.
7. Reject undeclared capabilities, invalid dynamic references, unauthorized effects, and attempts to bypass the supported API.

Importantly, static inspection cannot prove arbitrary Go code safe. The plan must distinguish what is **typed**, what is **detected**, and what is **bounded** by runtime or infrastructure controls. The existing API v3 admission implementation provides the starting point, but its static/runtime gaps must become explicit acceptance criteria.

A missing capability must produce a Growth Gate proposal—not permission for an agent to invent a private integration or circumvent admission.

## **3. Add the Framework Growth Gate**

I would integrate this with ADR-0017 and the existing Kernel growth discipline, rather than introduce another policy engine.

Every proposed framework addition must pass eight tests:

1. It solves a genuinely generic responsibility shared across Miniapps.
2. It has evidence from at least two independent Miniapps or workload classes, unless it addresses a demonstrably cross-cutting invariant.
3. Existing APIs, capabilities, or primitives cannot reasonably solve it.
4. It introduces the smallest sufficient public surface.
5. Its authority boundaries and negative tests are explicit.
6. It belongs in the correct architectural layer.
7. Its compatibility, migration, and deprecation implications are documented.
8. Its implementation, tests, Skills, admission rules, and runtime enforcement are complete.

The decision categories would be:

- Bug and security fixes: allowed when they preserve the frozen contract.
- Business-specific features: remain in the Miniapp.
- Implementations of existing capabilities: allowed within their existing contracts.
- New capabilities or abstractions: require Growth Gate approval.
- New dependencies, database technologies, providers, targets, or architectural roles: require explicit owner approval.
- New Kernel primitives: prohibited under the frozen K1–K8 contract.
- Breaking public changes: require a separately versioned contract and migration decision.

## **4. Add these implementation cards to the existing G0–G6 sequence**

I would add the following cards without restructuring the existing gates:

| Gate | New card   | Required outcome                                                                                      |
| ---- | ---------- | ----------------------------------------------------------------------------------------------------- |
| G0   | `V0-G0-08` | Canonicalize agent instructions and remove contradictory legacy guidance.                             |
| G1   | `V0-G1-11` | Inventory and freeze the intended public SDK, Kernel, runtime, and contract surfaces.                 |
| G3   | `V0-G3-07` | Complete API v3 static, derived-contract, snapshot-verification, and runtime-conformance enforcement. |
| G3   | `V0-G3-08` | Establish the canonical v0.2.0 framework contract manifest and automated drift checks.                |
| G3   | `V0-G3-09` | Implement the Framework Growth Gate and its negative tests.                                           |
| G5   | `V0-G5-06` | Publish the framework freeze, growth policy, and API v3 agent-authoring guidance.                     |
| G6   | `V0-G6-05` | Verify the freeze manifest, contract digests, compatibility evidence, and release restrictions.       |

The framework contract manifest should reuse the surviving framework-discovery and contract machinery as its source of truth, rather than introducing competing version registries. It should record the release identity, API and module versions, Kernel contract, capabilities, policies, Skills/templates, validators, supported targets, and PostgreSQL commitments.

## **5. Make the freeze a release gate**

The freeze should happen at the v0.2.0 release boundary, not halfway through implementation.

Before release, G6 must demonstrate that the actual released artifact matches the approved contract manifest, all required gates pass, no unauthorized public-surface changes exist, and all agent-facing instructions agree.

After release:

- **v0.2.x:** compatible bug fixes, security fixes, and corrections that preserve the contract.
- **New framework functionality:** must pass the Growth Gate and enter a separately versioned release.
- **Breaking changes:** require explicit contract versioning and migration planning.

There is one existing-plan consistency issue I would also correct in v3: although §17 says PG19 is deferred, §20 still contains PG18/19 test requirements and §22 calls for both PostgreSQL lanes. Those must be reconciled so the freeze cannot accidentally reintroduce PG19 work.&#x20;

implementation-plan-v2.md



**The result:** v0.2.0 implementation builds the framework, its enforcement machinery, and the evidence proving they work. The release then freezes the supported contract. After that, framework growth is deliberate, evidence-driven, versioned, and enforceable—not something a coding agent can introduce simply because it seems useful.

I would make these changes as a single integrated v3 plan revision, preserving v2 and its evidence history. No repository files have been changed yet.