# Miniapp Studio v0.2.4 — Definitive Implementation Planning Prompt

Produce an evidence-based, implementation-ready plan for **Miniapp Studio v0.2.4**, incorporating the necessary unresolved gaps from v0.2.3 and the reusable engineering patterns identified through the QM and Oz design reviews.

## 1. Objectives

Strengthen Miniapp Studio as a secure, developer-first Go application framework while preserving its identity: **maximal engine, minimal interface; reusable framework primitives, not bundled products.**

Plan the following QM-inspired extraction candidates as potential framework capabilities:

- **Scope/context abstraction:** tenant-bound resource and execution context, explicitly separate from identity, roles and authorization. `grants` remains the sole authorization authority.
- **Channel adapter contract:** reusable contracts for Slack, API, CLI and MCP, including authentication, principal mapping, tenant resolution, audience, provenance, idempotency, authentication strength and approval delivery.
- **Sprite lifecycle:** reusable Fly Sprites 2 checkpoint/fork and lifecycle contracts, with verified isolation of credentials, labels, networking and inherited permissions.
- **Watch triggers:** condition monitoring integrated with existing durable Class D Flows, signals and lifecycle—not a second scheduler, queue or workflow engine.
- **Memory revision abstraction:** append-only revisions and compare-and-swap semantics for assistant-shaped Miniapps; memory policy and meaning remain application-specific.
- **Approval-card convention:** reusable presentation contracts/components exposing action digest, risk, policy, expiry and satisfied controls; never a second approval mechanism.

These are candidates, not automatic authorization to add six primitives. Require demonstrated cross-Miniapp reuse, minimal contracts, security analysis, tests and Growth Gate approval. Reject premature abstractions.

## 2. Close v0.2.3 gaps

Inspect and verify the actual current framework source, host wiring, tests and release evidence. Explicitly assess and plan closure or justified deferral of:

- `fx.Budgets` production host binding and enforcement.
- Class A approval activation, while preserving durable Class D Flow support.
- Broker production integration, credential custody and RG-1.
- Honest audit/receipt integrity limitations and whether tamper-evident chaining is a justified generic capability.
- Authenticated ingress attribution versus asserted `created_by`.
- Grant expiry enforcement and authorization revalidation.
- Recovery, settlement and reconciliation of reservations after crashes or `UNKNOWN` Effects.
- Complete production Role 2a agent loop and authenticated Sprite-to-Core transport.
- Live Fly/Neon hosted acceptance and operational verification.

Do not assume any gap is still open or already resolved. Establish its actual status and supporting evidence. Do not claim guarantees that have not been demonstrated.

## 3. Architecture and governance constraints

Preserve exactly two Miniapp runtime roles: Role 2a untrusted agent execution on Fly Sprites and Role 2b trusted business Core on Fly Machines.

Preserve API v3, `grants`, `fx`, durable runtime, broker and receipts as the canonical mechanisms. Do not introduce competing authorization, approval, Effect, workflow, credential or persistence systems.

Distinguish framework infrastructure from application-domain behavior. Oz owns GRC, organizational roles and policies; Studio owns only genuinely reusable capabilities. Never build QM as a Miniapp or absorb its product-specific UX and business semantics.

## 4. Concurrent Oz development

Inspect the current Oz repository and its approved plans. Produce an explicit Studio–Oz dependency matrix identifying:

- Released and verified capabilities.
- v0.2.4 capabilities in development.
- Oz application responsibilities.
- Contract/version dependencies and integration gates.
- Features requiring Growth Gate and owner authorization.

Keep both repositories independently coherent. Use contract-first integration and prevent Oz from depending silently on unmerged Studio code. Identify which work can proceed concurrently and which requires a v0.2.4 release.

## 5. Required plan deliverables

Produce one cohesive plan containing:

1. Verified v0.2.3 baseline and evidence-backed gap register.
2. v0.2.4 objectives, scope and explicit non-goals.
3. Proposed framework contracts and package boundaries.
4. Growth Gate candidates with cross-Miniapp reuse justification.
5. Security, lifecycle, compatibility and migration analysis.
6. Taskfile-first implementation and verification inventory.
7. Unit, integration, adversarial, concurrency and hosted acceptance matrices.
8. Phased implementation roadmap with dependencies, exit criteria and evidence.
9. Oz integration and release sequencing.
10. Risks, genuine structural blockers and owner decisions.

Follow the established zero-CLI and Taskfile-first principles. PostgreSQL 18 remains the sole compatibility target; Fly.io and Neon remain the deployment targets. Preserve MIT licensing and release discipline.

Inspect repository evidence and authoritative external contracts where necessary. Record exact commits, versions and verified host behavior. Do not modify code or infrastructure.

**Deliverable: an implementation-ready v0.2.4 plan—not implementation. Escalate only genuine structural blockers or framework changes requiring owner authorization.**


# Miniapp Studio v0.2.4 — Definitive Implementation Planning Prompt

Produce an evidence-based, implementation-ready plan for **Miniapp Studio v0.2.4**, incorporating unresolved v0.2.3 gaps and reusable engineering patterns identified through the QM and Oz design reviews.

## 0. Working environment — mandatory

- Perform all Miniapp Studio worktree operations under `/home/chaschel/Documents/go/worktrees`.
- Read and analyze the local QM codebase at `/home/chaschel/Documents/go/qm-main` as the source for architectural patterns and lessons. Treat QM as read-only; do not modify it.
- Inspect applicable `AGENTS.md`, repository instructions, branches, commits and existing Taskfiles before planning.

## 1. Objectives

Strengthen Miniapp Studio as a secure, developer-first Go application framework while preserving its identity: **maximal engine, minimal interface; reusable framework primitives, not bundled products.**

Assess these QM-inspired extraction candidates:

- **Scope/context abstraction:** tenant-bound resource and execution context, separate from identity, roles and authorization. `grants` remains the sole authorization authority.
- **Channel adapter contract:** reusable Slack, API, CLI and MCP contracts covering authentication, principal mapping, tenant resolution, audience, provenance, idempotency, authentication strength and approval delivery.
- **Sprite lifecycle:** reusable Fly Sprites 2 checkpoint/fork and lifecycle contracts, including isolation of credentials, labels, networking and inherited permissions.
- **Watch triggers:** condition monitoring integrated with existing durable Class D Flows and signals—not a second scheduler, queue or workflow engine.
- **Memory revision abstraction:** append-only revisions and compare-and-swap semantics for assistant-shaped Miniapps; memory policy and meaning remain application-specific.
- **Approval-card convention:** reusable presentation contracts/components exposing action digest, risk, policy, expiry and satisfied controls—not a second approval mechanism.

These are candidates, not automatic authorization to add six primitives. Require demonstrated cross-Miniapp reuse, minimal contracts, security analysis, tests and Growth Gate approval. Reject premature abstractions.

## 2. Close v0.2.3 gaps

Inspect actual framework source, host wiring, tests and release evidence. Assess closure or justified deferral of:

- `fx.Budgets` production host binding and enforcement.
- Class A approval activation, preserving durable Class D Flow support.
- Broker production integration, credential custody and RG-1.
- Audit/receipt integrity limitations and whether tamper-evident chaining is a justified generic capability.
- Authenticated ingress attribution versus asserted `created_by`.
- Grant expiry enforcement and authorization revalidation.
- Reservation settlement and reconciliation after crashes or `UNKNOWN` Effects.
- Complete production Role 2a agent loop and authenticated Sprite-to-Core transport.
- Live Fly/Neon hosted acceptance and operational verification.

Do not assume a gap is still open or already resolved. Establish its actual status and supporting evidence. Never claim guarantees that have not been demonstrated.

## 3. Architecture and governance constraints

Preserve exactly two Miniapp runtime roles: Role 2a untrusted agent execution on Fly Sprites and Role 2b trusted business Core on Fly Machines.

Preserve API v3, `grants`, `fx`, durable runtime, broker and receipts as canonical mechanisms. Do not introduce competing authorization, approval, Effect, workflow, credential or persistence systems.

Distinguish framework infrastructure from application-domain behavior. Oz owns GRC, organizational roles and policies; Studio owns only genuinely reusable capabilities. Never build QM as a Miniapp or absorb its product-specific UX and business semantics.

## 4. Concurrent Oz development

Inspect the current Oz repository and approved plans. Produce an explicit Studio–Oz dependency matrix identifying:

- Released and verified capabilities.
- v0.2.4 capabilities in development.
- Oz application responsibilities.
- Contract/version dependencies and integration gates.
- Features requiring Growth Gate and owner authorization.

Keep both repositories independently coherent. Use contract-first integration and prevent Oz from depending silently on unmerged Studio code. Identify work that can proceed concurrently and work requiring a v0.2.4 release.

## 5. Required plan deliverables

Produce one cohesive plan containing:

1. Verified v0.2.3 baseline and evidence-backed gap register.
2. v0.2.4 objectives, scope and explicit non-goals.
3. Proposed framework contracts and package boundaries.
4. Growth Gate candidates with cross-Miniapp reuse justification.
5. Security, lifecycle, compatibility and migration analysis.
6. Taskfile-first implementation and verification inventory.
7. Unit, integration, adversarial, concurrency and hosted acceptance matrices.
8. Phased implementation roadmap with dependencies, exit criteria and evidence.
9. Oz integration and release sequencing.
10. Risks, genuine structural blockers and owner decisions.

Follow zero-CLI and Taskfile-first principles. PostgreSQL 18 remains the sole compatibility target; Fly.io and Neon remain deployment targets. Preserve MIT licensing and release discipline.

Inspect repository evidence and authoritative external contracts where necessary. Record exact commits, versions and verified host behavior. Do not modify code or infrastructure.

**Deliverable:** an implementation-ready v0.2.4 plan, not implementation. Escalate only genuine structural blockers or framework changes requiring owner authorization.