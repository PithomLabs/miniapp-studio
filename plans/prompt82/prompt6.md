Agreed. Those five checks should become explicit requirements of the Capability addendum, particularly the **primitive-to-package-to-card-to-test traceability** and proof that removing the old outbox machinery does not remove the durable Effect authority.

Here is the consolidated replacement prompt. It supersedes the previous addendum prompt; it does not reopen implementation-plan v2.

# Miniapp Studio v0.2.0 — Capability, Reusable Primitives and Developer-First Execution Addendum

## Objective

Incorporate the valid, reusable execution architecture from `roadmap3_consolidated.md` into the ongoing Miniapp Studio v0.2.0 implementation.

The governing product principle is:

**Miniapp developers should concentrate on business logic. Miniapp Studio should provide the reusable machinery that makes their applications execute securely, reliably, and consistently.**

This includes execution plumbing, infrastructure integration, authorization enforcement, lifecycle management, reliability, resource governance, and operational observability.

This is a focused architecture-preservation and implementation-alignment task. Do not reopen the approved implementation plan, restart planning, or repeat its full adversarial review.

## 1. Preserve the approved architecture

The following remain authoritative:

- Miniapp Studio is a Go framework and toolchain, not a hosted control plane.
- Exactly two numbered Miniapp application roles: Role 2a and Role 2b.
- Role 2a is the bounded conversational-agent runtime on a dedicated Fly Sprite.
- Role 2b is the deterministic business authority and durable Core on a Fly Machine.
- UI/Edge remains non-authoritative.
- External coding agents are not Role 2a and are not hosted by Studio.
- Neon remains the hosted database provider.
- PG18 remains the sole required v0.2.0 database compatibility target.
- No new scheduler, workflow engine, generic placement engine, plugin marketplace, or multi-cloud abstraction.
- Existing Effect, River, identity, grants, broker, policy, and lifecycle mechanisms remain the foundations.

Roadmap 3 provides reusable execution contracts and framework abstractions. It does not authorize restoring the former Gateway/Builder product architecture.

Do not introduce the old Machine-worker/Sprite-task topology in a way that conflicts with the approved Role 2a/2b model.

Preserve the distinction between:

- Framework machinery reusable across Miniapps.
- Application-specific business logic.
- Former product-specific Gateway, Builder, or coding-agent machinery that must be removed.

## 2. Establish the Capability abstraction

Capability is a typed, framework-mediated operation that application code can request through a supported public API.

A Capability describes:

- The operation available to the application.
- Typed input and output contracts.
- Required identity and authorized scope.
- Required permissions and capability grants.
- Resource, deadline, and cancellation requirements.
- Applicable execution and isolation constraints.
- Expected outcome and error semantics.

Inspect existing public contracts and package boundaries before deciding its canonical Go package and API. Extend an existing contract where appropriate instead of inventing a parallel API.

The public contract must remain provider-neutral. Fly-specific behavior belongs behind framework adapters.

### Capability is not authorization

Keep these concepts distinct:

- **Capability:** describes an operation that can be requested through a typed framework interface.
- **Grant:** authorizes a particular principal to exercise that operation within a defined scope, lifetime, and revocation policy.
- **Effect:** provides the durable invocation and reconciliation protocol for consequential or asynchronous work.
- **Adapter:** performs an authorized operation using the selected infrastructure or provider implementation.
- **Core:** remains the final authority for consequential business decisions and effects.

Declaring a Capability must never grant permission by itself.

## 3. Make the developer-facing path business-first

The supported developer experience should let developers concentrate on:

1. Business input and output types.
2. Business validation and domain rules.
3. The intended operation and its business outcome.
4. The capabilities the operation requires.
5. Acceptance criteria specific to the business behavior.

The framework should handle, wherever applicable:

- Runtime and provider connection management.
- Identity propagation and tenant/application scope.
- Grant validation and authorization boundaries.
- Credential resolution and secret projection.
- Execution context and resource bounds.
- Deadlines and cancellation propagation.
- Durable dispatch and deduplication.
- Retry classification and dispatch certainty.
- Lease ownership, fencing, and stale callback rejection.
- Provider adapters and transport.
- Process supervision and cleanup.
- Isolation and residue prevention.
- Outcome validation and reconciliation.
- Correlated logs, telemetry, and execution history.

Do not make every Miniapp implement this plumbing independently.

Do not hide business decisions inside generic infrastructure abstractions. The framework owns the mechanics; the Miniapp owns the meaning of its business operations.

## 4. Integrate Capability with Effect and Core authority

For consequential, asynchronous, externally dispatched, or otherwise uncertain operations:

- Capability invocation must use the existing Effect authority.
- Stable identity derives from the business LogicalKey and stable call-site identity.
- Attempt identity remains separate from logical operation identity.
- Dispatch certainty distinguishes `NotDispatched`, `Dispatched`, and `Unknown`.
- Unknown outcomes must never trigger blind redispatch.
- Duplicate requests must deduplicate or attach to the existing logical operation.
- Core validates grants, scope, budgets, fencing, and business authorization.
- Returned execution results must be validated against the declared output contract.
- Old or superseded callbacks must be rejected.

Do not force pure calculations or safe synchronous operations through a durable Effect when there is no side effect or uncertain execution to reconcile.

Never expose an arbitrary free-standing execution function that bypasses the approved authority path.

## 5. Preserve reusable execution machinery, not old product architecture

Perform a focused Roadmap 3 preservation check against the actual implementation branch.

The objective is to identify which useful machinery from the Distance experience should survive as framework primitives, which should be replaced or relocated, and which should be removed because it is specific to the former product architecture.

At minimum, inspect and classify these concerns:

- Typed Capability contracts and invocation.
- Effect integration and durable dispatch authority.
- Logical execution identity and attempt identity.
- Dispatch certainty and reconciliation.
- Fencing and stale callback rejection.
- Grants, credential brokering, and scope enforcement.
- Execution envelopes and input/output schema validation.
- Process supervision, environment projection, cancellation, and cleanup.
- Isolation scope, clean starting state, disposal, and residue prevention.
- Target adapters and provider-neutral contracts.
- Resource bounds and deadlines.
- Correlated execution observability and recovery.
- Policy registry, admission, and conformance enforcement.

For every primitive, explicitly distinguish:

1. The reusable framework responsibility.
2. The existing implementation or source of the mechanism.
3. Whether it is RETAINED, REPLACED, EXTRACTED, or REMOVED.
4. Its canonical surviving package/API, or the exact approved replacement location.
5. Its implementation gate/card.
6. Its required acceptance and negative/conformance tests.
7. Any dependency on another primitive or implementation step.

Produce one concise traceability matrix inside:

`plans/miniapp-studio-v0.2.0/capability-contract-addendum-v1.md`

The matrix must make it possible to follow each reusable primitive from its architectural responsibility to its surviving implementation, implementation card, and evidence.

Do not retain a package merely because its name resembles a framework concept. Equally, do not remove a reusable contract merely because it was originally implemented inside Gateway or Builder code.

### Distance-specific logic

Keep Distance-specific booking semantics, business authorization rules, domain records, customer workflows, and application-specific behavior in the downstream Miniapp.

Do not promote those concepts into framework-wide abstractions.

A framework primitive must demonstrate a genuine cross-Miniapp execution, reliability, security, lifecycle, or infrastructure responsibility.

Where no approved v0.2.0 workload requires a Roadmap 3 feature, document it as deferred rather than implementing unused infrastructure.

## 6. Resolve the `capability/` package disposition

The current G0 inventory proposed removing `capability/` together with `tools/`.

Revalidate this against the desired framework Capability abstraction.

Determine:

- What the current package actually implements.
- Its importers, callers, tests, and transitive dependencies.
- Which elements are Gateway-specific or obsolete.
- Which elements are reusable public contracts or framework primitives.
- Whether those primitives already have a correct canonical home.
- Whether migration is required before package removal.

A directory name is not an architectural decision.

It is acceptable to remove the old package if its reusable contracts have been deliberately relocated or are demonstrably unnecessary for the approved v0.2.0 scope.

It is not acceptable to remove a reusable Capability contract simply because its original implementation lived inside Gateway or Builder code.

Before a destructive cut:

- Identify all retained callers.
- Identify their replacement APIs.
- Verify dependency direction.
- Verify imports and tests.
- Verify that the new contract is usable by Miniapp application code without private Studio imports.

If the package is removed, the addendum must name the canonical replacement or explain why no replacement is needed.

## 7. Resolve the outbox removal against Effect-over-Postgres authority

The current implementation investigation classifies the old Gateway outbox-family as file-backed, build-scoped command machinery with no retained callers, and recommends removing it with Gateway.

That removal is acceptable only if the durable dispatch authority required by the approved architecture survives independently.

Before or during the destructive removal, explicitly verify:

- The old outbox-family's actual responsibilities, callers, and persistence semantics.
- Which responsibilities are Gateway/build-specific and can be removed.
- Where the existing Effect-over-Postgres dispatch authority resides.
- How Effect records, stable identity, dispatch certainty, deduplication, retries, and reconciliation remain operational after removal.
- How River consumes durable work without depending on the removed Gateway command machinery.
- How transaction boundaries preserve atomicity between business state and durable dispatch records.
- How the failure and duplicate-dispatch tests prove that removing the old outbox does not create a second effect path or lose the existing one.

**The required invariant is that removing Gateway's old outbox machinery must not remove, weaken, or bypass the approved Effect-over-Postgres authority.**

Do not preserve the old outbox implementation merely because it is called an outbox. Do not remove durable Effect semantics merely because the old implementation used outbox terminology.

Update V0-G1-07 to a verification/acceptance item reflecting the already selected REMOVE decision. It must not silently reopen the extract-versus-remove architecture decision.

If the Effect-over-Postgres authority cannot be demonstrated in the current code, report the exact missing mechanism and evidence. Do not invent a replacement engine or silently proceed with destructive removal.

## 8. Preserve lifecycle, isolation, and observability machinery

Inspect Roadmap 3's execution envelope and lifecycle requirements.

Where applicable to the approved v0.2.0 product, preserve:

- Validated execution identity and scope.
- Explicit capability grants.
- Deadline and cancellation context.
- Resource limits and execution profiles.
- Environment and secret allowlists.
- Target compatibility and actual egress requirements.
- Isolation scope and clean starting-state requirements.
- Cleanup/disposal outcomes and residue prevention.
- Process supervision, process-group termination, bounded reaping, and orphan detection.
- Fencing and schema-validated callbacks.
- Correlated run timelines and explainable recovery outcomes.

The correlated execution timeline should be able to relate stable logical identity, attempt identity, target, tenant/application, dispatch certainty, leases, fencing, retries, wake results, cancellation, cleanup, and terminal outcome.

Do not claim that generic logging is equivalent to this correlated execution contract.

Do not reintroduce general hosted coding-agent, Builder, or arbitrary generated-code execution as a product feature. An isolated-execution Capability belongs in v0.2.0 only when a concrete approved Miniapp workload requires it and the current role/target model supports it.

## 9. Fold the work into existing implementation gates

Do not create a competing roadmap or duplicate implementation plan.

Keep `implementation-plan-v2.md` byte-identical. Create the focused addendum:

`plans/miniapp-studio-v0.2.0/capability-contract-addendum-v1.md`

Update the single live `todo.md` with a pointer to the addendum and amend existing card acceptance criteria only where required.

Map the work to existing gates:

- **G0:** Reconcile package dispositions, preserve or migrate reusable primitives, verify importer graphs, and prove destructive removals do not delete required contracts. Complete the outbox removal verification before treating its removal as safe.
- **G1:** Typed Capability contract, Effect integration, stable identity, dispatch certainty, fencing, supervision, River seam proof, and Effect-over-Postgres dispatch-authority verification.
- **G2:** Grants, credentials, broker checks, runtime authorization, and execution scope.
- **G3:** Policy registry, admission, negative tests, and conformance.
- **G4:** Target adapters, lifecycle, resource limits, cleanup, isolation, and infrastructure enforcement.
- **G5:** Developer documentation, Skills, examples, and framework-consumer experience.
- **G6:** Final evidence that the framework contract works across approved local and hosted boundaries.

Reuse existing cards when they already cover the responsibility. Amend their acceptance criteria rather than building a parallel tracker. Add a card only for a genuine uncovered MUST requirement.

Do not delay unrelated green work. A1 grants/broker extraction may continue if it does not destroy or preclude the Capability contract.

Do not let an unresolved future isolated-execution feature block unrelated framework work.

## 10. Required developer-experience proof

Demonstrate the intended abstraction with at least one small representative Miniapp flow.

The example should make clear what the developer writes and what the framework supplies.

The developer-facing code should not manually implement Fly API calls, wake behavior, credentials, dispatch retries, leases, fencing, process cleanup, or infrastructure-specific transport.

The framework should test the operation through fake adapters and apply the same public contract to approved runtime adapters.

Do not claim fake-provider tests prove live infrastructure behavior.

The example must preserve the distinction between domain logic and framework-owned mechanics.

## 11. Focused verification only

Perform a focused preservation and integration check:

1. Every reusable Roadmap 3 primitive has an explicit disposition.
2. Every retained or replaced primitive maps to a surviving package/API.
3. Every required primitive maps to an implementation card and acceptance tests.
4. Distance-specific business logic is not promoted into the framework.
5. The Capability contract is public, typed, and provider-neutral.
6. Capability declaration remains separate from grants and authorization.
7. Consequential operations cannot bypass the approved Effect authority.
8. `capability/` removal does not discard reusable contracts or leave retained callers broken.
9. Outbox-family removal leaves Effect-over-Postgres dispatch authority, atomicity, and reconciliation intact.
10. Role 2a, Role 2b, and UI/Edge boundaries remain intact.
11. Lifecycle, isolation, fencing, cleanup, and correlated observability have explicit owners and tests.
12. No former hosted Builder, Gateway, or coding-agent product path is reintroduced.
13. Developers have a coherent business-first programming path.

Do not repeat the full v1 adversarial review. Do not create another review framework or another planning cycle.

If the focused check passes, continue the approved implementation autonomously.

If a genuine structural conflict exists—for example, a required Capability has no viable authority boundary, or preserving it requires a third role or a second effect engine—stop and report the exact conflict and evidence.

Do not stop for routine implementation decisions, package naming choices that preserve the architecture, or minor wording observations.

## 12. Completion report

Return a concise report containing:

- Addendum path.
- Primitive-to-package/API-to-card-to-test traceability result.
- Capability contract and canonical package/API location.
- Framework responsibilities kept out of Miniapp application code.
- `capability/` disposition and migration evidence.
- Outbox removal and Effect-over-Postgres authority proof.
- Existing cards amended or new cards justified.
- Focused verification verdict.
- Any genuine structural blocker.

The objective is a coherent framework in which Miniapp developers implement business behavior while Studio supplies reusable, secure, reliable execution machinery.

**One important sequencing rule:** A1 may continue, but the agent must complete the `capability/` and outbox preservation checks before their respective destructive removals. This protects the architecture without forcing already-green work to stop.