# Task: Write the Foundational Implementation Plan — Kernel v4 and Next Critical Tasks

You are the Senior Implementation Planning Engineer for Miniapp Studio.

## Objective

Write one actionable, dependency-ordered implementation plan:

`plans/foundational-implementation-plan-v1.md`

Use these inputs as binding references:

1. `plans/kernel-userland-architecture-plan-v4.md` — authoritative kernel scope and architecture.
2. `plans/prompt_w2_rereview.md` — independent re-review instructions for W2 hardening.
3. `plans/adv_review_prompt_w2.md` — W2 round-one findings and acceptance conditions.
4. Existing W0/W1/W2 completion reports, cards, roadmap, repository contracts, migrations, and implementation evidence.

This is a **planning task only**. Do not implement code, change migrations, perform live infrastructure operations, or commit/push.

## 1. First establish actual repository state

Inspect the working tree and relevant files before proposing work.

Reconcile:
- Current HEAD, working-tree changes, untracked files, and existing attribution/baseline evidence.
- W0 and W1 acceptance status; preserve their closed status unless concrete contradictory evidence exists.
- W2 implementation status against all nine findings and the attached re-review prompt.
- Existing kernel primitives and contracts against v4 §§2–5.
- Existing migrations, RLS, grants, identity/session mechanisms, lifecycle controller, audit emitter, and orchestration spine.

Do not assume a task is complete because a plan or report says it should exist. Distinguish verified implementation, tested implementation, pending verification, and proposed work.

## 2. Workstream A — W2 hardening and closure

Treat W2 as an independent workstream.

The round-one review identified nine findings:
- P2-1: oversized-page handling, bounded UNKNOWN records, retry/backoff, and transaction timeouts.
- P3-1: separator-safe identifiers and collision prevention.
- P3-2: ambiguous multi-tenant Slack actor resolution.
- P3-3: Slack outbox cleanliness and secret-handling claim reconciliation.
- P3-4: transient failures, requeue behavior, and attempt-count error propagation.
- P3-5: bounded HTTP clients.
- P3-6: honest empty-configuration clarification behavior.
- P3-7: convention validation.
- P3-8: removal of `eval` and shell validation gate.

Determine which fixes are already present. The attached `prompt_w2_rereview.md` describes a 23-file hardening patch and defines exact independent verification requirements. Do not blindly assume its described patch is present or complete.

Plan the following gates:
1. Confirm hardening patch attribution and exact changed-file scope.
2. Verify P2-1, P3-3, and P3-7 before production intake.
3. Verify P3-1 and P3-2 before W3 consumes or acts on W2 answers.
4. Schedule the remaining non-blocking findings with explicit rationale.
5. Have an independent reviewer execute `plans/prompt_w2_rereview.md`, producing `plans/adv_review_prompt_w2_v2.md`.

Reviewer must be separate from the implementation author. Preserve the supplied review prompt. No self-approval.

Box live remains an external blocker for live closure only. Do not invent a workaround or classify the connector's 403 as a Studio code failure. Keep live Box status NOT RUN until the external connector issue is resolved and the prescribed probe/live legs pass.

W2 and kernel implementation must not be bundled into one patch or acceptance decision.

## 3. Workstream B — Kernel v4 implementation

Build the implementation plan directly from v4. The kernel owns core platform authority, not connector architecture.

Plan implementation in dependency order:

**K0 — Baseline and contract reconciliation**
- Map v4 contracts to actual repository packages and existing code.
- Mark every item Existing, Reusable, New, or Unresolved.
- Identify authoritative package ownership and avoid parallel implementations.

**K1 — Platform identity and tenant binding**
- Define authoritative actor and workload identities.
- Bind each issued identity to exactly one tenant.
- Identify issuance, persistence, authentication, revocation, and audit paths.
- Ensure tenant scope is derived from authenticated identity, never caller-supplied tenant fields.

**K2 — Provider-agnostic grant model**
- Specify subject, opaque object reference, opaque operation names, expiry, and lifecycle state.
- Implement the state machine: `pending → active → revoking → revoked`.
- Only `active` authorizes; unknown, expired, and non-active states deny.
- Define transaction and concurrency semantics for grant changes.
- Preserve the absence of provider-specific meaning in the kernel contract.

**K3 — Authorization and admission**
- Implement deny-by-default authorization.
- Verify committed grant state on every decision; no cache may authorize beyond request scope.
- Implement deploy/provision-time admission checks.
- Ensure tenant isolation and fail-closed behavior across every entry point.

**K4 — Revocation and lifecycle governance**
- Revocation must durably deny subsequent kernel-authorized actions at record-commit time, independent of provider availability.
- Verify that `revoking` denies immediately and `revoked` is terminal.
- Use the existing single-controller lifecycle precedent where appropriate.
- Enforce authorized lifecycle transitions and irreversible terminal states.

**K5 — Authoritative kernel audit**
- Use trusted server-side audit paths, reusing the existing emitter/journal where appropriate.
- Record grant changes, admission verdicts, and lifecycle transitions.
- Include decision, subject, object, policy version, and time; never credentials.
- Make audit completeness a tested invariant.

**K6 — Isolation, security, and acceptance**
- RLS and tenant-scoped transaction tests.
- Least-privilege roles and privilege-parity tests.
- Cross-tenant and identity-spoofing negatives.
- Grant-state, expiry, revocation, admission, and lifecycle negatives.
- Audit completeness tests.
- No-cache/stale-snapshot tests.
- Integration-free tests proving kernel validity when zero userland integrations exist.

For each phase, specify actual files/packages to create or modify, dependencies, migration requirements, tests, evidence, risks, and an explicit exit gate. Do not invent file paths or existing capabilities without repository evidence.

## 4. Preserve the kernel/userland boundary

The plan must not introduce into the kernel:
- Fly Connector policy or configuration.
- Composio architecture or account isolation.
- Provider catalogs or credentials.
- Generic `Discover`/`Invoke` clients.
- Endpoint and egress restrictions.
- Integration canaries, provider test calls, or provider quotas.
- Miniapp receipts or provider-specific runtime-refresh mechanisms.

These remain userland implementation responsibilities under v4 §7. Record them as deferred obligations with required proofs, not kernel tasks.

Do not authorize W3, agent dispatch, automatic delivery, or new userland connector work through this plan.

## 5. Required plan format

Include:
1. Executive decision and current foundational-stage status.
2. Verified baseline and outstanding blockers.
3. Separate W2 and Kernel workstreams.
4. Dependency graph and ordered milestones.
5. Detailed task cards with prerequisites, scope, files, tests, evidence, and exit criteria.
6. Acceptance gates separating code acceptance, production-intake readiness, and external live closure.
7. Risks, unresolved design decisions, and explicit stop conditions.
8. Recommended next single active task.

Identify critical-path work and distinguish blockers from scheduled cleanup. Avoid unnecessary parallelism, duplicated tests, and repeated review cycles.

## 6. Operating constraints

- Preserve existing work and all accepted plan versions.
- No destructive Git commands.
- No commits, pushes, migrations, credentials, or live operations.
- No source-code changes.
- No broad redesign of v4.
- Do not reopen accepted W0/W1 work without concrete evidence.
- Do not claim unverified behavior is implemented or tested.
- No new approval gates unless a genuine authority, security, or architectural decision requires the Owner.

## 7. Completion report

Create only:

`plans/foundational-implementation-plan-v1.md`

Report its line count, the repository baseline used, the next critical task, and any genuine unresolved blockers. Confirm that no code, migrations, infrastructure, or existing plans were modified.

**Definition of done:** the Owner can select the next task and authorize implementation without another broad planning cycle. The plan must be executable, evidence-based, dependency-aware, and faithful to Kernel Architecture v4.