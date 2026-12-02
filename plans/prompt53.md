I recommend making the next workstream **MiniappSpec v4 implementation planning**. The coding agent should first map the existing codebase and identify everything that currently treats MiniappSpec as an application or execution specification. It should produce a migration plan, not start deleting fields or changing code immediately.

# Next Workstream: MiniappSpec v4 — User Intent Record

**Repository:** `/home/chaschel/Documents/go/miniapp-studio`\
**Target:** Implement the owner-locked MiniappSpec v4 architecture.\
**Mode:** Investigate, design, and plan only. No implementation yet.

## 1. Governing decision

Read the owner-approved `miniappspec_v4.md` supplied with this task in full.

It is the binding specification.

MiniappSpec has exactly one responsibility:

**Capture what humans discussed with the coding agent so the user's original intent, clarifications, corrections, constraints, and decisions can be traced later.**

It is not an application descriptor, execution manifest, API contract, business-rules language, workflow definition, policy, approval record, or deployment configuration.

The v4 JSON contract is deliberately flat:

- `schemaVersion`
- `messages`

Each message contains:

- `messageId`
- `conversationId`
- `speaker`
- `actorId`
- `createdAt`
- `content`

No additional sections or arbitrary metadata.

Human messages are evidence of human intent. Agent messages preserve conversational context but never become human intent or authorization.

Do not reinterpret or expand this decision.

## 2. Objective

Produce a complete, source-backed implementation plan for migrating the existing MiniappSpec implementation to v4.

The primary engineering challenge is not simply changing JSON structures. It is removing the existing responsibilities incorrectly assigned to MiniappSpec and ensuring those responsibilities remain with their actual authoritative systems.

Solve the ownership problem, not just the schema migration.

## 3. P0 — Establish baseline and read governing architecture

Read:

- Repository agent instructions and project memory.
- `AGENTS_GUIDELINES.md` and `AGENTS_PROTOCOL.md`.
- The existing MiniappSpec documentation and implementation.
- The approved v4 document.
- Frozen R0/S1 contracts and relevant architecture decisions.
- The current ultimate roadmap and applicable implementation plans.

Record Git HEAD, branch, staged changes, unstaged changes, and untracked files before discovery.

Preserve all existing user work.

Important: the previous credential-remediation review recorded an overwritten, unrecoverable `studio` binary. Never run a build that writes an executable into the repository root. Any required build must use an explicit disposable output path.

## 4. P1 — Inventory the actual MiniappSpec implementation

Inspect the complete current implementation and every consumer.

At minimum, investigate:

- `spec/types.go`
- `spec/validate.go`
- `spec/hash.go`
- `spec/path.go`
- `spec/primitives.go`
- `render/`
- `wizard/`
- `genbuild/`
- `geninput/`
- `approve/`
- `runner/`
- `deploy/`
- `contract.MiniappManifest`
- All MiniappSpec readers and writers.
- Generation, approval, bundling, testing, deployment, and runtime entry points.

Do not assume the earlier documentation accurately describes the current tree. Verify every package and call site.

Produce a file-and-line consumer inventory documenting:

1. What each consumer reads from MiniappSpec.
2. Why it reads that information.
3. Whether the information represents user intent or an unrelated responsibility.
4. Who should own that responsibility after v4.
5. Whether the consumer should be modified, redirected, simplified, or removed.

Search for indirect dependencies, not just references to `spec.MiniappSpec`.

## 5. P2 — Establish the correct authority boundaries

Reconcile the v4 decision with the existing platform architecture.

Use this guiding distinction:

| Responsibility                       | Correct authority                           |
| ------------------------------------ | ------------------------------------------- |
| Original human intent                | Human messages in MiniappSpec               |
| Agent conversational context         | Agent messages in MiniappSpec               |
| Conversation identity and authorship | Studio's authenticated conversation records |
| Tenant and project ownership         | Studio control plane and Neon               |
| Task scope and execution state       | Studio durable task records                 |
| Authorization and approvals          | Studio authorization and approval records   |
| API definition                       | Existing API contract mechanism             |
| Runtime execution                    | Miniapp framework                           |
| Background processing                | Riverqueue                                  |
| Deployment                           | Studio deployment infrastructure            |
| Source-code truth                    | GitHub                                      |

These are responsibility boundaries, not permission to create new systems.

Specifically:

- MiniappSpec must not grant authority.
- Human text saying "approved" must not bypass Studio's durable approval record.
- Agent summaries must not silently become human requirements.
- Tenant identity must come from authenticated Studio context, never MiniappSpec.
- Integrity and approval digests must remain in the appropriate Studio records.
- The coding agent must not invent missing message IDs, identities, timestamps, or conversation history.
- Historical conversations that cannot be retrieved must be reported as unavailable, not reconstructed through guesses.

### Important architecture conflict

The existing roadmap describes MiniappSpec as canonical and also expects execution metadata and capability classification.

V4 changes that boundary.

Identify every frozen R0/S1 contract, execution-manifest consumer, and roadmap assumption affected by this decision.

Do not silently break a frozen contract.

Do not recreate the deleted MiniappSpec complexity in a replacement manifest. First establish what already exists and what is genuinely required. Propose the smallest necessary ownership adjustment and explicitly identify anything requiring separate owner approval.

## 6. P3 — Design the migration

Define the transition from existing v1/v3 documents to v4.

Cover:

- Reading and validating v4.
- Generating v4 from authoritative Studio conversation records.
- Preserving chronological message order.
- Preserving original human content.
- Distinguishing human and agent authorship.
- Multiple conversations associated with one miniapp.
- Secret and sensitive-data redaction.
- Missing conversation history.
- Legacy document preservation.
- Compatibility during rollout.
- Approval and artifact digest continuity.
- Rollback.

Never fabricate original user intent from application descriptors, generated source, agent summaries, or old business-rule definitions.

Legacy documents must remain recoverable. Non-empty v1/v3 sections must not simply disappear because they no longer belong in v4.

## 7. P4 — Design the minimal v4 implementation

Keep implementation proportional to the contract.

Expected implementation areas:

- Minimal v4 Go types.
- Strict JSON decoding and validation.
- Bounded secure file reading and writing.
- Serialization and round-trip tests.
- Conversation-to-v4 generation using authoritative source records.
- Consumer migration.
- Explicit rejection of unsupported versions and unknown fields.
- Regression tests proving v4 cannot act as an execution or authorization source.

Do not add:

- New workflow DSLs.
- New business-rules DSLs.
- Application metadata registries.
- Arbitrary extension maps.
- Derived requirement or decision sections.
- New authorization mechanisms.
- Another conversation database.
- Duplicate manifest concepts.

Use the existing platform primitives wherever they already solve the problem.

## 8. Required test strategy

The plan must include tests for:

**Intent fidelity**

- Human wording survives round-trips unchanged.
- Later human corrections do not overwrite earlier messages.
- Agent messages remain distinguishable.
- Agent statements and human silence never become human approval.
- Contradictory human statements remain visible.

**Provenance**

- IDs, timestamps, and authors come from authoritative records.
- Foreign-tenant conversations cannot enter another tenant's MiniappSpec.
- Caller-supplied identity cannot forge authorship.

**Security**

- Secret values are redacted or excluded.
- System instructions, hidden reasoning, and tool output are excluded.
- Approval text does not authorize operations.
- Malformed and oversized files fail closed.

**Consumer boundaries**

- Runner and deployment do not authorize or execute from MiniappSpec.
- Approval uses Studio's authoritative records.
- API contracts remain independent.
- Existing framework contracts remain intact unless explicitly revised.

**Migration**

- Valid historical conversations can produce v4.
- Missing conversation history is reported honestly.
- Legacy files remain recoverable.
- Hash and approval binding continuity is demonstrated.

## 9. P5 — Create the implementation plan

Write the plan under the existing `plans/` naming convention, choosing the next unused appropriate filename.

The plan must contain:

1. Executive architectural verdict.
2. Current repository baseline.
3. Existing schema and consumer inventory.
4. Authority and ownership matrix.
5. Frozen-contract impact assessment.
6. V1/v3-to-v4 migration design.
7. Ordered implementation units.
8. Exact proposed files and responsibilities.
9. Test strategy and acceptance criteria.
10. Security and tenant-isolation requirements.
11. Rollback and legacy compatibility.
12. Risks and unresolved owner decisions.
13. Final implementation acceptance gate.

Split work into independently reviewable units with dependencies and explicit exit criteria.

## 10. Execution principles

- Taskfile-first for any owner-required CLI procedure.
- Preserve all unrelated working-tree changes.
- No credentials in chat or agent prompts.
- No remote mutations.
- No Neon provisioning or migrations.
- No Fly provisioning or deployment.
- No GitHub writes.
- No commits or pushes.
- No code, test, schema, or migration changes during this planning task.
- Do not mix the outstanding credential DB validation gate into MiniappSpec work.

## 11. Completion report and stop

Read the complete saved plan back and verify it.

Report:

- Exact plan path and line count.
- Main architecture decisions.
- Consumer migration findings.
- Frozen-contract conflicts.
- Proposed implementation units.
- Unresolved owner decisions.
- Actual Git status and confirmation that no implementation began.

Stop and await explicit approval.

**Final principle: MiniappSpec preserves the user's intent. Every other platform responsibility stays with its actual owner. Keep the contract flat, the implementation small, and the architecture free of duplicated specification languages.**

**Recommended next gate:** approve the implementation plan only after the agent demonstrates exactly where the old MiniappSpec responsibilities will go. That is the critical architectural safeguard against recreating the complexity you are trying to remove.