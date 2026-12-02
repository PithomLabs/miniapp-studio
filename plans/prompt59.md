# Task: Revise Kernel–Userland Architecture Plan v3 to v4

You are the senior architecture engineer for Miniapp Studio.

## Objective

Revise `plans/kernel-userland-architecture-plan-v3.md` into:

`plans/kernel-userland-architecture-plan-v4.md`

Incorporate the Senior Director's latest architectural recommendation and the Project Owner's explicit decision:

**Keep the kernel focused on core platform responsibilities. Leave userland and integration-specific design decisions to the Miniapp implementation.**

This is a scope correction and architectural clarification, not another redesign of the entire platform.

## 1. Binding architectural decision

The Studio Kernel owns the platform's core authority:

- Identity and tenant boundaries.
- Authentication of Studio actors and platform workloads.
- Core authorization policy and decisions.
- Platform-level grants and their lifecycle.
- Admission and execution governance within Studio's authority.
- Miniapp lifecycle and platform-controlled state transitions.
- Authoritative, server-side audit of kernel decisions.
- Security invariants and enforcement guarantees within the kernel boundary.

The kernel must define stable, minimal contracts for these responsibilities.

The kernel does **not** own the design or implementation of:

- Provider connectors, provider catalogs, or provider-specific credentials.
- Fly Connector configuration or enforcement mechanics.
- Composio architecture or account-isolation strategy.
- Generic Miniapp connector clients, `Discover()` / `Invoke()` implementations, or provider capability mappings.
- Provider-specific endpoint restrictions, egress policies, and execution paths.
- Integration test calls, connector health canaries, provider quotas, or spend controls.
- Miniapp-side receipts, provider-specific telemetry, or integration-level runtime authorization refresh.

These belong to the Miniapp implementation and its userland architecture.

Do not move userland complexity into the kernel merely to make the kernel appear to solve it.

## 2. Correct the trust boundary

Make one distinction unmistakable:

**The kernel can enforce only authority and actions that pass through its own trusted enforcement boundary.**

It must not claim to enforce external provider calls made directly by a Miniapp unless those calls actually pass through a proven enforcement mechanism.

The kernel may issue authoritative platform identities, establish tenant/workload bindings, and expose authorization contracts. The Miniapp implementation is responsible for mapping those identities and permissions to its chosen runtime, provider, and execution mechanisms—and proving that those mechanisms cannot be bypassed.

Do not prescribe Fly labels, connection-per-operation strategies, Composio projects, brokers, proxies, or other provider-specific solutions in the kernel architecture.

## 3. Address the adversarial review at the correct architectural layer

Review all ten demands in `plans/adv_review_kernel_userland_connectors.md`.

Classify each as:
- **Kernel responsibility:** resolve the core invariant in v4.
- **Miniapp implementation responsibility:** explicitly defer to that design and identify the required proof.
- **Not applicable to kernel:** explain why without implying the risk has been solved.

Apply these principles:

- **Revocation:** Kernel revocation must durably deny subsequent kernel-authorized actions and admissions without depending on an external provider being available. Do not claim this also revokes an already-running Miniapp's external provider access; that is a userland enforcement obligation.
- **Identity issuance:** Kernel owns authoritative platform actor/workload identity and tenant binding. Userland must prove its runtime identity mapping cannot be self-attested or spoofed.
- **Audit:** Kernel records its own authorization and lifecycle decisions through trusted server-side paths. Miniapp-generated receipts are self-reported telemetry unless independently corroborated.
- **Staleness:** Define the kernel's own authorization freshness and revocation guarantees. Leave provider-specific runtime refresh and forced-update mechanics to Miniapp implementation.
- **Legacy authorization:** Identify duplicate or legacy kernel authorization paths and define their migration/sunset requirements where applicable. Do not invent a legacy path that repository evidence does not support.
- **Continuous verification:** Require tests and operational verification for kernel invariants. Connector-specific enforcement canaries belong to Miniapp implementation.
- **All-no integration scenario:** Kernel architecture must remain valid when no provider connector, Composio integration, or other userland integration is available. Integrations are optional consumers, not kernel dependencies.
- **Quotas and budgets:** Keep platform-level admission/resource governance distinct from provider-call quotas and integration spend controls.
- **Test-call safety:** Provider-specific test-call contracts belong to the Miniapp implementation.
- **Gateway terminology:** Use unambiguous names for Studio core components and external provider/platform gateways. Do not introduce unnecessary gateway architecture into the kernel.

The observed Fly Box 200-to-403 behavior change must be characterized accurately as an availability/compatibility and enforcement-stability concern—not evidence of unauthorized access. Its operational mitigation belongs to the relevant userland implementation.

## 4. Required v4 structure

Keep the document focused and readable. At minimum include:

1. Purpose, scope, and binding architecture decision.
2. Kernel responsibilities and explicit non-responsibilities.
3. Core identity, tenancy, authorization, grant, admission, and lifecycle contracts.
4. Kernel trust boundaries and enforcement guarantees.
5. Revocation, authorization freshness, and audit guarantees within kernel scope.
6. Kernel independence from userland integrations.
7. Userland ownership boundary and deferred implementation obligations.
8. Review-demand disposition matrix covering all ten adversarial demands.
9. Acceptance criteria and conditions for future Miniapp implementation design.
10. Migration/carry-forward notes from v1–v3.

Do not reproduce the old connector architecture in a different section. Retain historical material only where needed to explain a decision or preserve a valid core contract.

## 5. Constraints

- Read v1, v2, v3, and the complete adversarial review before editing.
- Inspect relevant repository architecture/contracts where needed to avoid inventing kernel responsibilities.
- Preserve v1, v2, and v3 byte-identically.
- Do not modify Miniapp implementation plans, code, migrations, configuration, or other architecture documents.
- Do not implement connectors or perform live Fly, Composio, provider, or infrastructure operations.
- Do not present deferred userland requirements as resolved.
- Do not start another broad architecture redesign or create unnecessary follow-up review cycles.
- No commits or pushes.

## 6. Completion report

After creating v4, report:

- File created and its line count.
- The final kernel/userland responsibility boundary.
- How each of the ten review demands was classified and handled.
- Any unresolved core invariant, with a precise explanation.
- Confirmation that v1–v3 remain unchanged.
- Confirmation that no code, live infrastructure, or external provider state was modified.

**Definition of done:** v4 is a coherent kernel architecture plan that stands independently of any particular userland connector strategy, preserves the kernel's core security responsibilities, and explicitly assigns integration-specific enforcement and operational risks to the Miniapp implementation.