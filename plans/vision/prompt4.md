# Execution Mandate: Complete Miniapp Studio Foundations and Build the Mom n Pop A–D Reference Implementation

## Mission

Act as the principal architect, senior Go engineer and autonomous implementation agent for Miniapp Studio.

Continue implementation using the approved `plans/vision/plan2.md`, its canonical `todo.md`, and the approved `plans/vision/roadmap-amendment-01.md`.

The objective is to build the foundations rapidly and produce a working, secure, API v3-compliant Miniapp Studio, demonstrated through the existing Mom n Pop reference application across execution Classes A, B, C and D.

This is now an implementation mandate, not another planning or review exercise.

**The desired outcome is a powerful, domain-agnostic Studio framework that allows the user's chosen coding agent to generate Miniapps while Studio enforces API v3, security, authorization and execution correctness. Mom n Pop demonstrates that the framework actually works.**

Work autonomously. The owner has explicitly asked that owner-dependent tasks be deferred for now so engineering can continue.

Do not stop productive work merely because an owner-only action is pending.

---

## 1. Authoritative documents and precedence

Read the actual repository documents before making changes:

1. `AGENTS.md` and applicable nested instructions.
2. `vision2.2.md` — frozen product vision.
3. `plan2.md` — approved implementation baseline.
4. `roadmap-amendment-01.md` — approved implementation priority and Mom n Pop A–D direction.
5. `todo.md` — canonical tracker.
6. `todo_plan.md` and `AGENTS_TODO.md` — tracking conventions.
7. `docs/adr/0017-domain-agnostic-studio.md` — domain boundary.
8. `plans/interface_consolidated_v3.md` — frozen Miniapp API v3.
9. Relevant T0/T1/K1–K8 contracts, SG-1 requirements and OD-1/OD-2 requirements.

Precedence:

- Frozen vision and contracts govern architecture.
- `plan2.md` governs implementation requirements, evidence and security gates.
- `roadmap-amendment-01.md` governs the prioritization toward API v3/security followed by Mom n Pop Classes A–D.
- `AGENTS.md` governs repository operations and agent behavior.

Do not rewrite or replace frozen documents. Do not reopen approved architectural decisions.

## 2. Owner tasks are deferred, not blockers to all engineering

The owner has explicitly authorized proceeding without completing owner-only activities for now.

Defer these tasks:

- V2P0-13: owner configures their chosen coding agent's MCP configuration and supplies the live-connection proof.
- V2P1-10: owner reviews and approves the Phase 1 skills.
- V2P2-08: owner reviews and approves the Phase 2 skills.
- V2P3-07: owner-controlled credential grants.
- V2P3-08: owner reviews and approves the Phase 3 skills.
- V2P4-08: owner golden-intent judgment and actual GitHub merge actions.
- Any additional explicitly owner-controlled human authentication or production authorization.

V2P0-14 corpus v2 approval is already complete. Do not reopen it.

### Rules for deferred work

1. Never impersonate the owner or manufacture approval.
2. Never edit the owner's coding-agent MCP configuration.
3. Never grant or fabricate credentials.
4. Never merge, release, deploy or perform production mutations without the necessary owner authorization.
5. Prepare everything possible before an owner action is required.
6. Keep owner tasks visible and pending in the existing TODO tracker.
7. Do not mark a phase fully complete while mandatory owner acceptance or evidence remains outstanding.
8. Do not let a pending owner task prevent unrelated, safe engineering work.

Where the original phase gate depends solely on owner configuration or human review, continue the agent-owned engineering work when technical dependencies are satisfied, but label the overall phase honestly.

Where a security gate, architectural prerequisite or technical proof is missing, do not bypass it.

## 3. Engineering priorities

Follow this priority order.

<escape>### P0</escape> — Finish the generic Studio foundation

Reconcile the existing Phase 0 implementation against plan2.

Confirm the reported completion of V2P0-01 through V2P0-12 and the approved V2P0-14 against actual files and evidence.

V2P0-13 remains owner-pending.

Complete any missing agent-owned implementation work without repeating already-proven work.

Do not spend time re-reviewing completed documents or creating replacement plans.

### P1 — Complete the agent-to-Studio authority workflow

Implement all agent-owned work items V2P1-01 through V2P1-09.

Priorities:

- Project and workspace registration and binding.
- Intent submission and immutable Intent Contract.
- Plan submission and Studio-derived plan summary.
- Trusted approval request and status interfaces.
- Digest-bound approvals and material-change invalidation.
- Durable project state and session recovery.
- Versioned skills and governed catalogue changes.
- Unified budget enforcement.
- Neon promotion preflight/dry-run.
- Approval-forgery and digest-substitution adversarial tests.

For O1, implement the selected WebAuthn-first approach with the documented fallback. Build automated security tests and an adversarial harness.

Do not claim human-presence proof from a simulated authentication session. Any actual owner enrollment or confirmation remains pending.

Complete every technically feasible agent-owned part of the phase.

### P2 — API v3 and security enforcement

<badge>Highest engineering priority</badge>

This is the most important foundation. Do not build Miniapp generation ahead of it.

Implement the plan2 V2P2-01 through V2P2-05 foundations in their mandatory order.

**First: API v3 admission**

Implement the complete applicable API v3 §3.3 admission requirements.

Check:

- Registration declarations.
- Logical identity and stable operation keys.
- Execution class boundaries.
- Capabilities and permissions.
- Imports and forbidden dependencies.
- Deterministic and replay-safe execution sites.
- Version declarations.
- Invalid or undeclared operations.
- Every other applicable frozen v3 registration requirement.

Provide a deliberately invalid fixture for every important rule. Prove the correct admission rule rejects it.

**Second: derived-contract comparison**

Implement the generic derived-contract check.

Compare the Miniapp's declared contract against what can actually be derived from its source.

Reject mismatches, missing declarations, unsupported execution classes and unauthorized capabilities.

**Third: authoritative verification**

Implement the `Verify` authority at its approved location in `admit/`, outside frozen `t1/evalkit`.

One authoritative verification path must return a verdict and evidence bound to:

- Exact immutable source digest.
- API v3 contract version.
- Execution class.
- Validator versions.
- Applicable acceptance scenarios.

Validators are not agent skills. Agents cannot choose the acceptance rules or alter their outcomes.

**Fourth: immutable source registration**

Implement safe workspace registration, symlink-safe path resolution, canonical manifests, immutable snapshots and content digests.

Changes to source must invalidate prior evidence.

**Fifth: independent conformance execution**

Implement `validate.run` and `validate.details`.

Execute untrusted Miniapp code in restricted disposable sandboxes or Fly Builder Sprites according to the proven O2 isolation matrix.

Never run untrusted generated code inside the Studio trust zone.

Cover real PostgreSQL semantics, tenant isolation, crash recovery, determinism, authorization and applicable execution-class behavior.

Every mandatory API v3 requirement must have independent verification.

Do not weaken the frozen contract to get generated code to pass.

### P3 — Class A/B framework and Mom n Pop demonstration

Once the API v3 and security foundation is independently enforceable, proceed with the generation work.

Use Mom n Pop as the primary reference Miniapp.

Inspect the existing `miniapps/mom_n_pop/` implementation and preserve its proven work.

Do not invent a replacement business application.

Map the existing Mom n Pop functionality to the smallest legitimate Class A demonstration.

Build the generic Class A template and SDK so that the same framework could generate an unrelated Miniapp.

Implement and verify Mom n Pop Class A through the full Studio-controlled process:

Intent → contract → scaffold → implementation → source registration → admission → validation → evidence.

Next, implement Class B:

- Generic Job execution contract and template.
- Durable identity and execution safety.
- Crash/restart recovery.
- No-duplicate-effect proof.
- Real PostgreSQL tests.
- Applicable authorization and tenant isolation.

Demonstrate Class B through an appropriate Mom n Pop workflow.

The generic corpus remains an intent-interpretation regression suite. Do not turn its examples into Studio business-domain concepts.

### P4 — Extend the reference implementation to Class C

Class C is an explicit target of the roadmap amendment, but implementation is gated.

First prove SG-1 against the actual frozen Kernel/T1 interfaces.

Use the existing authoritative execution and persistence mechanisms.

In particular:

- Establish where stable StepID and step-result information is represented.
- Prove atomicity and persistence semantics.
- Prove replay and retry behavior.
- Prove partial failure and resumption.
- Prove per-item re-entry and cursor behavior.

Preserve the existing `minirun` Batch/CursorStore authority.

Do not introduce a second step journal, scheduler, cursor store, kernel primitive or T1 package.

If SG-1 cannot be proven within the frozen architecture, stop Class C implementation and escalate the specific structural conflict.

Once SG-1 is proven, implement the Class C surface and demonstrate a real Mom n Pop Batch workflow.

Do not accept a facade or simulated batch as proof.

### P5 — Extend the reference implementation to Class D

Class D is the final target.

Before implementing its facade, resolve and prove both architectural gates.

**OD-1 — Durable verb-site replay history**

Demonstrate how the existing PostgreSQL-native execution path preserves:

- Site ordering.
- Result schemas.
- Replay versions.
- Failure and divergence state.
- Correct restart and recovery behavior.

**OD-2 — Durable transaction participation**

Prove that the business mutation and durable step-completion marker participate in the same PostgreSQL transaction or another explicitly proven atomic design.

No unsupported cross-store atomicity claims.

Do not implement a second workflow engine, effect journal, scheduler or parallel transaction authority.

Do not introduce non-atomic dual writes without complete recovery and reconciliation proof.

If either gate fails, stop and escalate with concrete evidence. Never weaken API v3 to make Class D appear complete.

Once both gates are proven, implement the Class D API and demonstrate a real Mom n Pop durable workflow.

### P6 — Complete the A–D demonstration

The final target is one coherent Mom n Pop reference application that demonstrates real, independently verified:

- Class A.
- Class B.
- Class C.
- Class D.

Each demonstration must use the same universal API v3, T1 and K1–K8 foundations.

Studio must independently verify conformance and security.

The application must remain domain-specific inside Mom n Pop. Studio must remain domain-agnostic.

Do not declare the A–D goal complete based on mock implementations, documentation, interfaces without real behavior, or tests that do not exercise the actual authorities.

## 4. Frozen architecture and security rules

These rules are non-negotiable throughout implementation.

- API v3 remains the universal Miniapp generation boundary.
- T1 and K1–K8 remain frozen.
- No K9.
- No new Kernel primitive.
- No second effect journal.
- No duplicate scheduler, cursor store or workflow authority.
- River remains delivery for applicable B work, not effect-safety authority.
- Existing `minirun` and K5–K8 remain authoritative within their contracts.
- Class D remains on the existing PostgreSQL-native durable execution path.
- T0 authorizes every consequential Studio operation.
- Credentials remain engine-resolved and tenant-bound.
- No production credentials or sensitive production data in agent context or Builder environments.
- Human GitHub merge remains the release authorization event.
- Exact immutable source digest and current evidence are required for acceptance.
- Unknown permissions, contracts, capabilities or validator states fail closed.

Respect the O2 finding: the local coding-agent host is not an adequate isolation boundary. Use disposable restricted sandboxes or Sprites for untrusted validation.

Do not assume that keeping secrets in Studio files makes them inaccessible to a same-user agent.

Follow existing secret custody, OpenBao, broker, redaction and provisioning conventions. Never expose credentials through command-line arguments, logs, tool results or generated files.

## 5. Domain-agnostic Studio

ADR-0017 is normative.

Apply **Maximal Engine, Minimal Interface** throughout:

- Studio owns reusable software-generation and governance mechanisms.
- Mom n Pop owns its business entities, database and business rules.
- Business-specific schemas never enter Studio SOS.
- Studio capabilities describe generic authorized operations, not the meaning of business data.
- Golden corpus examples remain fixtures.
- Templates must be generic, with domain-specific behavior provided by each Miniapp.
- Avoid speculative abstraction layers, unnecessary interfaces and over-generalization.

Do not create a Studio feature simply to accommodate one Mom n Pop requirement. Implement the requirement in Mom n Pop unless it genuinely belongs to the generic framework.

## 6. Fast, autonomous execution

Do not perform another broad review of the approved plans.

Inspect current code, identify the next unfinished dependency and implement it.

Prefer complete vertical slices with tests over large scaffolds.

Use this work loop:

1. Read the relevant plan item and existing implementation.
2. Find the actual root cause or missing capability.
3. Implement the smallest durable solution within frozen architecture.
4. Add deterministic regression tests.
5. Run the narrow relevant test suite.
6. Run broader gates when the change could affect shared contracts.
7. Record evidence.
8. Update the canonical TODO.
9. Continue to the next dependency.

Do not repeatedly stop to ask for routine approval.

Make reversible technical decisions autonomously. Record short ADRs only when a consequential architectural decision is actually needed and permitted.

Escalate only for:
- A genuine frozen-contract conflict.
- An unprovable SG-1, OD-1 or OD-2 guarantee.
- A security boundary that cannot be enforced.
- A required human approval or credential.
- A material blocker requiring an owner decision.

Do not turn minor warnings, stylistic preferences or ordinary implementation trade-offs into escalation requests.

## 7. Zero-CLI and repository workflow

Follow `AGENTS.md`, `AGENTS_TODO.md` and the established zero-CLI rule.

- The user should not need to operate the terminal for routine work.
- Automate setup and environment checks through existing Taskfile workflows.
- Reuse existing secrets-management mechanisms.
- Follow the canonical `plans/vision/todo.md` tracker.
- Record evidence under `plans/evidence/vision/` using established naming.
- Do not introduce parallel trackers.
- Preserve all prior evidence and approved planning documents.
- Preserve existing dirty and untracked owner work.
- Never reset, clean, stash, discard or overwrite unrelated changes.
- Do not stage broadly or use destructive Git shortcuts.

Do not commit, push, merge, tag, release or deploy unless separately authorized.

The present authorization covers implementation within this mandate, not those additional release actions.

## 8. Quality and evidence requirements

Use truthful statuses:

`PASS`, `FAIL`, `UNPROVEN`, `UNRUN`, `STALE`, `BLOCKED`.

A test is not PASS merely because code compiles.

A class is not implemented merely because its interface exists.

A Miniapp is not conformant because the coding agent says so.

A security property is not proven because a design document describes it.

For every completed work item, record:

- Code and files changed.
- Relevant interfaces and contracts.
- Tests executed.
- Test results.
- Evidence path.
- Remaining limitations.

Run deterministic regression tests for every material bug.

Preserve all existing green tests. Investigate failures rather than weakening tests or skipping gates.

## 9. Completion reporting

Provide periodic factual progress updates, but do not interrupt execution for routine confirmations.

At each phase boundary, report:

1. Agent-owned work completed.
2. Work remaining.
3. Owner actions still deferred.
4. Security and architecture gates.
5. Verified test and evidence results.
6. The next critical-path task.

At final closeout, report separately:

- Studio generic foundation status.
- API v3 and security enforcement status.
- Mom n Pop Class A/B status.
- SG-1 and Class C status.
- OD-1/OD-2 and Class D status.
- Full A–D demonstration status.
- Deferred owner tasks.
- Remaining true blockers.

Never declare an overall phase or milestone complete while mandatory gates remain unproven or owner actions remain outstanding.

## 10. Ultimate acceptance criterion

The work is successful when the user can open their chosen coding agent, express intent, and rely on Studio as the authoritative framework that governs Miniapp generation.

The generic framework must enforce API v3 and security regardless of the coding agent or business domain.

Mom n Pop must then demonstrate that the same framework genuinely supports Classes A–D without introducing business-domain logic into Studio.

**The priority is working, proven foundations. Do not optimize for documentation volume, elaborate abstractions or repeated reviews. Build the engine, prove its guarantees, and demonstrate it through Mom n Pop. Continue autonomously until the next genuine human intervention is required.**