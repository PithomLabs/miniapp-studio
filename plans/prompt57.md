# Prompt 57 — W2 Box and Slack Intake: Readiness and Implementation Plan

## Role

Act as the Senior Implementation Architect for `PithomLabs/miniapp-studio`.

The Project Owner has declared W1 COMPLETE. Your next target is W2 — Box and Slack Intake — under `plans/miniapp-studio-ultimate-roadmap-v2.1.md`.

## 1. Authorization

**Authorized:** repository investigation, dependency analysis, design reconciliation, test planning, and creation of one versioned W2 implementation plan.

**Not authorized:** implementation, migrations, credential changes, external provisioning, live Box/Slack operations, spending, deployment, GitHub writes, commits, or pushes.

Do not wait for another clarification. Complete the investigation and produce the plan. W2 implementation requires a separate explicit owner GO.

## 2. Read the governing evidence

Inspect the actual repository and reconcile these sources:

- `plans/miniapp-studio-ultimate-roadmap-v2.1.md` — canonical roadmap.
- `plans/w0/exit-report.md` and all six accepted W0 artifacts.
- `plans/prompt56_completion_report.md`.
- `plans/w1-implementation-plan-v1.md`.
- `plans/w1-g-matrix-v2.md`.
- `plans/w1-locking-note-v1.md`.
- Relevant W1 source packages, migrations, Taskfiles, tests, and evidence logs.
- Existing Box, Slack, gateway, Bridge, Orchestrator, artifact-store, and prompt-delivery implementations.

Verify the files and evidence yourself. Do not assume that a reported PASS means the implementation is wired into the actual runtime.

W1 is an accepted prerequisite. Do not reopen its closed review findings or repeat its three review rounds unless you discover a concrete W2 dependency defect.

Preserve the current working tree. It contains accepted work from multiple tracks and is uncommitted. Do not reset, clean, restore, stash, overwrite, or discard anything.

## 3. W2 objective

Deliver the Box and Slack intake capability on top of the W1 durable orchestration spine.

The W2 design must cover:

**Box intake**
- Durable scheduled polling through the Orchestrator and invoked Bridge jobs.
- Per-connection/folder cursor management and lease ownership.
- Pagination, rate limits, transient failures, restarts, overlapping polls, and duplicate events.
- Transactional cursor/event persistence.
- Bridge access limited to the configured Box folder through the approved gateway.
- No direct or local credential fallback.

**Immutable snapshots**
- Capture source files and attachments into the content-addressed artifact store.
- Preserve exact file IDs, versions/etags, digests, and approved prompt-bundle grouping semantics.
- Produce a manifest ID/digest and expiring authorized fetch reference.
- Verify the digest before the generator consumes the snapshot.
- Keep file contents, snippets, raw prompts, tokens, and secret-bearing paths out of logs and receipts.

**Slack**
- Two-way communication for notifications, clarification, rejection, revision, cancellation, and status within W2's authorized scope.
- Signature verification, replay protection, actor authorization, tenant/task association, rate limits, and durable message deduplication.
- Persist clarification state through the W1 workflow spine.
- Ambiguous file grouping or dependencies must pause for human clarification.

Do not silently implement W3's plan-generation and approval lifecycle as part of W2.

## 4. Reconcile actual W0 decisions

The accepted W0 evidence records:

- Box webhook support was not selected; polling is the current correctness path.
- The provisional Box polling interval is 30 seconds and must be revisited using W2 measurements.
- Slack Events API was OFF and had no Request URL at W0 exit.
- The recorded Slack scopes were `channels:read` and `groups:read`; a signing secret was present.
- Prompt transport expiry was provisionally set to five minutes.

Verify these facts against the repository and available evidence. Identify any owner-controlled Slack configuration, permissions, or Box setup needed. Do not change external configuration.

Do not represent provisional timing values as measured production guarantees.

## 5. Important architecture boundaries

- Neon PostgreSQL remains authoritative for workflow, cursor, tenant, and authorization state.
- Box and Slack are external intent, communication, and evidence surfaces—not authoritative workflow databases.
- W1 leases, fencing, journal, deduplication, and UNKNOWN/reconciliation semantics must be reused rather than reimplemented.
- MiniappSpec v4 remains an intent/provenance record, not an application manifest or workflow authority.
- The separate Miniapp Runtime decision about Fly Sprites and Fly Connectors/Composio does not replace Studio's Box/Slack intake architecture. Do not introduce Composio into W2 without proving a concrete dependency.
- Do not introduce DBOS, a new queue, a new authority store, or another orchestration subsystem.
- Preserve tenant isolation and the existing Neon PG18 / `sslmode=verify-full` contract.

## 6. Required investigation

Determine:

1. What already exists and is genuinely operational.
2. What is incomplete, disconnected, duplicated, or unsafe.
3. Which W1 interfaces W2 should consume.
4. The minimum migrations and source changes actually required.
5. Which work can be tested locally and which requires owner-terminal Neon or external-service evidence.
6. Which owner actions and credentials/scopes are prerequisites.
7. Whether the uncommitted W1 working tree creates any implementation or independent-review baseline risk.

Do not invent missing requirements. Map each proposed change to the roadmap and an observed repository gap.

## 7. Implementation-plan deliverable

Create:

`plans/w2-implementation-plan-v1.md`

Include:

- Scope and explicit exclusions.
- Baseline commit and working-tree status.
- Requirement-to-code-to-test-to-evidence traceability matrix.
- Architecture and data-flow description.
- Ordered implementation slices with dependencies.
- Migration design and safe rollback considerations, if needed.
- Failure, restart, concurrency, rate-limit, replay, and tenant-isolation test cases.
- Secret-absence and digest-integrity tests.
- Taskfile-first developer and owner-operation commands.
- Live verification requirements and owner-only actions.
- PASS / FAIL / SKIP / NOT RUN exit ledger.
- W2 acceptance criteria, risks, and unresolved owner decisions.
- Independent adversarial review scope for the eventual implementation.

Keep the plan bounded. Prefer extending existing packages and contracts over introducing new abstractions.

## 8. Mandatory W2 exit criteria

The plan must translate these roadmap exit requirements into executable evidence:

- Cursor-crash and transactional cursor/event tests.
- Pagination, rate-limit, transient-error, restart, and overlapping-poll tests.
- Duplicate polling/event collapse.
- Generator snapshot digest verification and authorized fetch tests.
- Box and Slack authentication, tenant authorization, and replay tests.
- Durable clarification-state tests.
- Secret-absence evidence across logs, receipts, payloads, and checkpoints.

A mock-only success cannot prove a live integration. Label evidence accurately.

## 9. Final response

Report:

1. W2 readiness verdict: READY FOR OWNER GO, CONDITIONALLY READY, or BLOCKED.
2. The three most important findings.
3. Any genuine blockers requiring owner action.
4. The exact path to the versioned plan.
5. The proposed implementation sequence and independent-review boundary.

Do not implement W2. Do not commit or push. Preserve all existing work.

The goal is to establish the smallest safe, evidence-driven W2 implementation path—not to redesign Miniapp Studio.