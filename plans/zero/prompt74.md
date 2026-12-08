Yes. **Combine WU-MCP2 and the Class B/C runtime work into one autonomous execution prompt.** The testing requirement is a reason to build explicit verification gates into that prompt, not a reason to make you coordinate two separate projects manually.

The important distinction is that this should be **one execution mandate with two independently verifiable workstreams**, not one blended implementation. WU-MCP2 and the B/C runtime have different boundaries and acceptance criteria. The agent can coordinate both, but it must not declare the runtime complete merely because the code compiles or unit tests pass.

The source plans actually support this approach. Prompt68.2 Execution Plan v2 explicitly allows isolated WU-BC work to run alongside WU-MCP2, provided shared files have clear ownership and are not edited concurrently.

There is one important safeguard: **M3 (MCP2) and M5 (B/C runtime) must remain separate acceptance gates.** At the previous B/C verification baseline, the 28-row matrix had 4 complete, 15 partial, 7 missing and 2 N/A. The seven missing capabilities include handler deadlines, durable cancellation, K3 entry checks and class/approval binding. Those cannot be waved through by a successful build. The agent must re-verify everything against the actual starting commit.

I would give the coding agent the following single mandate.

# Unified Autonomous Execution: WU-MCP2 + WU-BC

**Repository:** `PithomLabs/miniapp-studio`\
**Authority:** Prompt68.2 consolidated plan and Prompt68.2 Execution Plan v2\
**Execution mode:** Autonomous implementation, testing, remediation and evidence production\
**Authorized work units:** WU-MCP2 and WU-BC, as one named execution set

## 1. Owner authorization and boundaries

Owner authorizes implementation of **WU-MCP2 and WU-BC together**, within the exact scope and frozen architecture of Prompt68.2.

This authorization covers repository-local implementation, tests, forward migration files, isolated disposable test databases, local agent-client testing, and evidence documentation for these two work units.

It does not authorize:

- Changes to the frozen Roadmap8.3 architecture or Kernel K1–K8 contract.
- A ninth Kernel primitive, DBOS, another workflow engine, or a second persistence adapter.
- Changes to shared/live database data or schemas.
- Credential provisioning, production provider actions, Fly resource creation or deployment.
- Approval, merge, deployment, or autonomous activation of business policy.
- Pushing or merging changes to `main`.

Do not interpret this authorization as permission to expand into WU-GEN, WU-MNP, WU-RTD implementation, WU-SBX, Box integration, or unrelated cleanup.

The governing authority order is:

1. Ratified Roadmap8.3 and frozen architecture.
2. Owner-ratified decisions.
3. `plans/prompt68.2_plan.md`.
4. `plans/prompt68.2_exec_plan2.md`.
5. Source and tests at the actual target commit.
6. Status documents and previous agent reports, as leads rather than proof.

## 2. Mission

Deliver two independently verifiable outcomes:

**Outcome A — M3: Real local coding agent in the Studio loop**

Complete WU-MCP2 so a real local coding agent can claim, execute, report progress, observe cancellation, submit results and complete the canonical Studio lifecycle through MCP.

**Outcome B — M5: Class B/C runtime complete**

Complete WU-BC so every applicable Class B/C runtime, authorization, persistence, admission, class-binding and evidence requirement in Prompt68.2 §10.5 is proven.

These are separate acceptance gates. Completion of either must not be made dependent on the other.

## 3. Autonomous execution instructions

Act as the implementation lead, not as a project-management assistant.

You are expected to:

- Inspect the actual code, contracts and tests before changing anything.
- Determine the smallest correct implementation plan from the verified gaps.
- Implement, test, diagnose failures, correct root causes and rerun affected tests.
- Delegate independent read-only investigation or isolated implementation where useful.
- Coordinate separate worktrees when parallel implementation is safe.
- Maintain file ownership and serialize conflicting changes.
- Produce evidence and a consolidated completion report.
- Continue autonomously through all work that is within this authorization.

Do not ask the Owner to approve ordinary implementation choices already settled by Prompt68.2. Make conservative decisions consistent with the frozen design.

Do not wait for the Owner merely because a non-critical test environment is unavailable. Continue independent work, report the exact blocker, and leave the affected acceptance gate open.

Stop only when an actual authority, security, architectural, credential, live-environment or shared-file boundary requires an Owner decision.

Do not create new GitHub issues, Project cards, task trackers or repetitive status documents. Use the work-unit evidence and one consolidated report as the source of execution status.

## 4. Establish the execution baseline

Before implementation:

1. Reconfirm the current branch, HEAD SHA and complete dirty/untracked worktree inventory.
2. Preserve all existing user work and planning documents. Do not reset, clean, overwrite or discard unrelated changes.
3. Open the frozen roadmap, Prompt68.2 plan, Execution Plan v2, and relevant source/tests at the actual target SHA.
4. Reconfirm WU-MCP1's acceptance evidence and implementation. Do not rely solely on its historical report.
5. Re-derive every applicable WU-BC §10.5 row against the actual target SHA. Previous classifications are not current proof.
6. Record the target SHA, starting worktree state, file ownership and baseline test results in the evidence directory.

The historical WU-BC verification report is a starting point, not permission to skip verification. Do not assume that its previous 4 complete / 15 partial / 7 missing / 2 N/A classifications remain correct.

## 5. Workstream A: WU-MCP2 — local agent pull dispatch

Implement the WU-MCP2 contract in Prompt68.2 §§4.2–4.7.

Required operations:

- `agent.claim_next`
- `agent.heartbeat`
- `agent.report_progress`
- `agent.submit_result`
- `agent.ack_cancel`
- `agent.assignment_status`

All operations must delegate to canonical Studio services. MCP must not become an independent authority or access Neon directly.

Prove the following invariants:

- Atomic single-winner assignment claim.
- Server-derived tenant and agent identity.
- Lease generation and fencing.
- Bounded heartbeat and polling behavior.
- Stale generations cannot report progress, submit new results or advance lifecycle state.
- Exact accepted duplicate result submissions replay the original receipt.
- Conflicting duplicate payloads are rejected and audited.
- Result submission enters existing authenticated intake and verification.
- Cancellation is Owner-requested and agent-acknowledged, not agent-issued.
- Gateway-owned work cannot be claimed by a local MCP agent.
- No agent can impersonate the Owner, answer Owner questions, create/cancel Studio builds, approve, merge or deploy.

Enforce the complete actor × tool matrix:

- `tenant-read`: read-only.
- `owner-control`: explicitly authorized Owner lifecycle operations.
- `agent-worker`: assignment-scoped `agent.*` operations and permitted assignment reads.

Owner-control credentials must never enter the coding-agent environment or workspace.

Before enabling mutation routes, verify the canonical Studio authorization path and its K2/K3 authority and acceptance. If that authority is unresolved, implement and test the fail-closed behavior, but do not activate a write path by bypassing it or inventing an authorization mechanism.

**Required acceptance:**

- T1: auth, state-transition, fencing, idempotency and adversarial denial tests under `-race`.
- T2: disposable database tests for claim, lease renewal, result submission and lifecycle transitions.
- T3: a real local coding-agent client completes the full claim → heartbeat/progress → cancellation observation/acknowledgment → result submission → lifecycle advancement cycle.

Protocol mocks alone do not satisfy T3.

M3 is complete only when all required evidence exists, including the real-client cycle and duplicate replay/conflict proof.

## 6. Workstream B: WU-BC — Class B/C runtime remediation

Implement Prompt68.2 §§8 and 10, using the existing `minirun`, K1–K8, `kernel/pgstore`, `kerneltest`, admission and review contracts.

First re-derive the complete §10.5 coverage matrix. Implement only the gaps that remain after current-source verification.

Required behavior includes:

### Class B

- Positive bounded handler `MaxDuration` and deadline enforcement.
- K3 authorization at tick entry.
- K3 rechecks before required effect boundaries.
- Durable tick cancellation through `minirun.RequestTickCancel`.
- Fencing, quiescence, crash recovery and no stale completion.
- Correct timeout, retry, UNKNOWN and evidence behavior.

### Class C

- Aggregate payload, item-count and time bounds.
- Positive overall and per-item deadlines.
- Sequential v0 processing with `MaxConcurrency=1`.
- K3 at batch entry and before subsequent item/effect boundaries.
- Durable batch cancellation through `minirun.CancelBatch`.
- Versioned cursor cancellation, crash recovery and stale-worker fencing.
- No cursor advancement beyond durably established outcomes.
- Correct partial-success, retry, abort, cancellation and UNKNOWN reconciliation behavior.

### Admission and approval binding

- Cross-check MiniappSpec declarations, manifest, generated Go registration and runtime entry point.
- Class A interpreter must reject non-A execution.
- Bind execution class and placement into the permissions/approval contract and digest.
- Display the required class, risk, trust, placement and effect boundary in the review card.
- Fail closed on class/runtime mismatch, missing registration or digest mismatch.

### Frozen Kernel constraints

- Do not add a ninth primitive.
- Do not add `CANCELED` or `CANCEL_REQUESTED` to K5 or K6 outcomes.
- Keep tick cancellation in the `minirun` execution-lifecycle layer.
- Keep batch cancellation in the existing cursor lifecycle.
- Preserve the existing K5 effect and K6 idempotency semantics.
- Do not implement a generic cancellation framework.
- Do not move B/C gaps into WU-RTD.
- If K3 authorization and cancellation persistence cannot participate in the required atomic transaction, stop that specific implementation and document the exact gap. Do not create a time-of-check/time-of-use workaround.

Studio MCP `build.cancel` and Miniapp-local B/C cancellation are separate authorities and persistence domains. Never conflate them.

**Required acceptance:**

- T1: Memory conformance and adversarial tests under `-race`.
- T2: PostgreSQL 16 and PostgreSQL 18 migration, adapter, isolation, cancellation and recovery tests.
- Run the PostgreSQL test leg with `-race`, or document a technically justified alternative before claiming M5.
- T3: N/A for the runtime boundary. Generated-app integration belongs to WU-MNP.

M5 is complete only when every applicable §10.5 runtime row is independently source-verified and passes its required tests across Memory, PG16, PG18 and race-enabled execution.

The generated-app demonstration row remains a separate WU-MNP deliverable. It must not be used to inflate or block the WU-BC runtime verdict.

## 7. Parallel execution and integration

The two workstreams may proceed concurrently where file ownership allows.

Preferred isolation:

- WU-MCP2 owns its MCP implementation and explicitly declared Studio service/interface changes.
- WU-BC owns isolated Kernel/runtime changes under `kernel/minirun/`, `kernel/pgstore/`, `kernel/kerneltest/` and forward migrations.

If concurrent implementation is used, use separate worktrees.

Shared-contract files — including `spec/`, manifest schemas, `admit/`, `approve/`, runner dispatch and review rendering — require one declared owner and one writer at a time.

Never let two workstreams edit the same file concurrently. Serialize shared-contract changes, rebase at integration and rerun all affected suites after merging the worktrees locally.

Prefer genuine parallelism over artificial serialization, but never trade correctness for concurrency.

## 8. Testing and remediation discipline

Testing is part of implementation, not a final ceremonial step.

For every discovered gap:

1. Identify the underlying invariant.
2. Add a regression test that fails without the fix.
3. Implement the smallest durable correction.
4. Run the focused test.
5. Run the relevant package and integration suites.
6. Run the full affected acceptance matrix.
7. Inspect race, migration, isolation, fencing and failure behavior.
8. Record the evidence.

Do not patch a symptom merely to make a test green. Investigate the system-level failure mode.

Use the repository's Taskfile-first commands for repeatable operations. Use disposable isolated test databases only. Never silently substitute skipped tests for successful evidence.

Every test skip must include its exact reason. A test that cannot run is NOT RUN or BLOCKED, not PASS.

## 9. Stop conditions

Stop only the affected workstream or implementation slice when:

- A frozen Kernel or Roadmap8.3 boundary would need to change.
- K3 authorization cannot be enforced atomically with the required operation.
- A shared-contract file has conflicting ownership.
- A required credential or live environment is unavailable.
- A change would require a new primitive, persistence adapter, workflow engine or unauthorized public contract change.
- A test failure cannot be explained or safely resolved within the authorized scope.

Do not abandon the other workstream because one encounters a blocker.

For each blocker, document the exact source location, invariant, attempted resolution, evidence and smallest Owner decision required.

## 10. Completion artifacts

Maintain separate evidence bundles:

- `plans/evidence/wu-mcp2/`
- `plans/evidence/wu-bc/`

Produce one roll-up report:

- `plans/evidence/wu-mcp2-wu-bc/report.md`

The roll-up must contain:

- Starting and final commit SHAs.
- Worktree and file ownership record.
- Files changed per workstream.
- Implementation summary.
- Test commands and actual exit statuses.
- Pass / fail / skip / not-run counts.
- T1 / T2 / T3 outcomes.
- Named adversarial tests and the invariants they prove.
- Migration and PostgreSQL evidence.
- Remaining gaps, blockers and Owner decisions.
- Exact independent verdicts for M3 and M5.

Use only these completion terms:

- `M3 — REAL LOCAL AGENT LOOP COMPLETE`
- `M5 — B/C RUNTIME COMPLETE`
- `BLOCKED`
- `PARTIAL`

Never report an overall success when either gate lacks its required evidence.

After both workstreams finish, append a source-verified dated reconciliation to `plans/roadmap8.3_status.md` without rewriting historical entries or treating unverified old statements as current facts.

## 11. Final operating instruction

Work autonomously until both workstreams have either met their acceptance gates or reached a concrete boundary that requires the Owner.

Do not stop after writing a plan. Do not stop after implementing the happy path. Do not stop after a green unit suite. Run the real acceptance tests, correct the failures and produce the evidence.

The desired result is not two completed project-management checklists. It is a working, tested local-agent execution path and a proven safe Class B/C runtime, with reproducible evidence and no weakening of the architecture or authority boundaries.

## **Why this is the better execution model**

It gives the agent room to do the actual engineering instead of repeatedly asking you to prioritize individual tasks. But it doesn't make testing optional.

The most important protection is the independent gates:

| Result      | What it proves                                                           | What it unlocks                                                                |
| ----------- | ------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| M3 passed   | Studio can run a real local agent through its durable work lifecycle     | WU-GEN can begin                                                               |
| M5 passed   | Class B/C runtime contracts are actually safe and proven                 | WU-RTD implementation may be considered, subject to its separate authorization |
| Both passed | Agent orchestration and B/C runtime foundations are independently proven | Stronger foundation for WU-MNP                                                 |

**My recommendation:** use this consolidated prompt rather than two separate prompts. It reduces coordination overhead while preserving the exact technical testing discipline that Class B/C requires. The agent should be able to work on both, deliver either completed outcome independently, and leave you with one consolidated report rather than a stream of project-management requests.