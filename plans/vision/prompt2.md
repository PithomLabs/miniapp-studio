## prompt

revise plan as complete plan2.md per plan_review.md only where there are structural blocker, inconsistencies or conflicts, consolidate the reviews where net valid, coherent and cohesive, the goal is to resolve ambiguities for coding agents, then give prompt to revise it as plan2.md and the todo plans if needed

## answer

## **Review synthesis**

Both reviews approve `plan.md` v1, `todo.md` and `todo_plan.md` without structural blockers. They agree that the plan faithfully implements v2.2, preserves the frozen contracts, sequences validators before generation, and has a sound Phase 0–4 MVP critical path. **There is no justification for redesigning the architecture or rewriting the roadmap from scratch.**&#x20;

plan_review(7).md



There is, however, one particularly important ambiguity that should be resolved explicitly:

**D2 — Legacy dispatch compatibility versus the agent-driven architecture.** The plan retains existing dispatch-model MCP tools to avoid a disruptive removal, while v2.2 prohibits Studio from invoking or scheduling the user's coding agent. Those statements need a precise compatibility boundary.

The other worthwhile changes are targeted clarifications to phase exit criteria, Neon authority after promotion, approval escalation, agent selection, and human-owned TODO items. I would not incorporate cosmetic suggestions or reopen decisions already approved.

The following prompt instructs the coding agent to produce a complete `plan2.md` and reconcile the trackers only where necessary.

## **Prompt for the coding agent**

# Task: Revise Miniapp Studio Implementation Plan to `plan2.md`

## Mission

Act as the principal architect and implementation planner for the Miniapp Studio repository.

Revise the existing implementation plan (`plan.md` v1) into a **complete, standalone `plan2.md`**, incorporating the supplied reviews of `plan.md`, `todo.md` and `todo_plan.md`.

The objective is to eliminate genuine ambiguities, inconsistencies and conflicting instructions that could cause future coding agents to implement the wrong architecture, violate an approved constraint, miss a required human action or incorrectly declare a phase complete.

This is a targeted revision, not a redesign.

The two reviews unanimously approve the existing plan with no structural blockers. Preserve its architecture, implementation strategy, phase boundaries, dependency ordering, task decomposition and evidence requirements unless a specific correction is necessary.

**Do not invent new architecture, expand MVP scope, reopen frozen decisions or rewrite valid sections merely for stylistic improvement.**

## 1. Read the authoritative sources

Inspect the actual repository files before changing anything:

1. `vision2.2.md` — canonical approved vision.
2. `plan.md` — current implementation plan v1.
3. `todo.md` — current implementation tracker.
4. `todo_plan.md` — TODO workflow and tracking plan.
5. `AGENTS.md` and all applicable nested `AGENTS.md` files.
6. `AGENTS_TODO.md` and any repository-specific TODO conventions.
7. The two supplied reviews of the implementation plan.
8. Relevant ADRs, contracts, implementation code and tests referenced by the plan.

Locate each file in the repository rather than assuming its path.

If the review files are available in the repository, inspect them directly. If not, use the supplied review findings incorporated into this prompt.

### Source authority

- `AGENTS.md` governs repository operations, zero-CLI rules, TODO management and secrets.
- `vision2.2.md` governs product architecture and frozen decisions.
- The existing plan v1 is the implementation baseline.
- The reviews identify which aspects need clarification.
- Existing code and tests establish actual implementation status.

Do not treat a review comment as authority to change an approved vision decision.

## 2. Preserve the approved architecture

These decisions are frozen and must survive unchanged in `plan2.md`:

- The user operates their own chosen coding agent.
- The coding agent owns the reasoning and implementation loop.
- Studio never invokes, schedules or dispatches the user's coding agent.
- Studio is the agent-facing development framework and deterministic authority system.
- MCP is the primary agent-to-Studio interface.
- CLI is an operational convenience, not the primary user interface.
- Local-first Studio uses Docker PostgreSQL.
- Neon is authoritative for production after controlled, verified promotion.
- Studio Orchestration Store and Miniapp business databases remain separate.
- Skills are versioned, governed and fingerprinted. Skill retrieval is not proof of compliance.
- Validators independently establish acceptance.
- T0 owns authorization, approvals, capabilities, lifecycle authority and audit.
- API v3, T1 and K1–K8 remain frozen. No K9.
- No second effect journal, duplicate scheduler or competing workflow authority.
- Human GitHub merge remains the release authorization event.
- Deployment is restricted to the exact approved, human-merged and validated artifact.
- Class C remains gated by SG-1.
- Class D remains gated by OD-1 and OD-2.
- Production credentials and sensitive production data must remain outside untrusted agent access.
- MCP is not an OS sandbox.

Preserve the approved Phase 0–4 MVP scope and post-MVP exclusions.

## 3. Required targeted corrections

Incorporate the following findings only to the extent they resolve actual ambiguity or conflict in the current plan. Check whether each requirement is already sufficiently explicit before adding it. Avoid duplicate tasks and duplicate prose.

### R1 — Resolve D2: legacy dispatch compatibility versus agent-driven Studio

This is the most important clarification.

The existing dispatch-model MCP tools are already implemented and proven. The reviewed plan correctly prefers additive migration over a disruptive flag-day removal:

- Introduce the v2.2 framework MCP tools alongside the existing tools.
- Keep the existing T2 suite green throughout migration.
- Avoid unrelated removal or rewrites of proven functionality.
- Defer compatibility cleanup/removal until a deliberate post-MVP decision.

However, v2.2 prohibits Studio from invoking, scheduling, selecting or dispatching the user's coding agent.

Make the distinction explicit:

1. Legacy dispatch compatibility does not become part of the new framework workflow.
2. No new framework MCP tool or Studio lifecycle path may invoke or schedule the user's coding agent.
3. Retained legacy interfaces must be isolated or otherwise fenced so their existence does not invalidate the no-agent-invocation invariant.
4. The Phase 0 ADR must explicitly record the compatibility disposition, scope, limitations and removal/deprecation decision.
5. The no-agent-invocation static and runtime probe must test the actual enforceable boundary, not merely the new tool names.
6. If existing dispatch behavior cannot be retained without violating the frozen architecture, identify the precise conflict and escalate it to the owner. Do not silently choose an interpretation.

Do not interpret backward compatibility as permission to restore the conductor model.

### R2 — Make the no-agent-invocation probe a hard Phase 0 gate

The Phase 0 item V2P0-12 already calls for static and runtime proof that Studio does not spawn or invoke agent processes.

State the failure consequence explicitly:

- If the probe fails, Phase 0 cannot exit.
- Remediate the offending code path or isolate the legacy compatibility path.
- Re-run the proof.
- Record the evidence before declaring the phase complete.

Do not classify a failed probe as merely informational.

### R3 — Close the Neon authority boundary after promotion

Preserve the existing promotion design and strengthen its authority transition.

- Local Docker PostgreSQL is authoritative for the local development lifecycle.
- Production promotion is explicit, idempotent and verified.
- Before the first golden-path production cutover, rehearse the complete cutover on a disposable Neon branch, including interruption and recovery.
- Verify checksums, stable identities, conflict behavior and idempotency.
- Freeze or otherwise prevent concurrent local writes that would undermine cutover consistency.
- After successful production cutover, Neon becomes the authoritative production SOS.
- `deploy.request` and other production lifecycle gates must read approval, plan, validation and required project state from Neon, not stale local Docker state.
- Local Docker state must not remain a competing production authority.
- Miniapp business-data migration remains separate from SOS promotion.

If the existing Phase 1 dry-run explicitly excludes cutover, do not describe it as proof of cutover correctness. Add the full rehearsal at the appropriate Phase 3 gate.

### R4 — Make O1 approval failure and escalation unambiguous

The present OS-UID owner check is insufficient if any same-user coding-agent process can satisfy it.

Preserve the requirement for a genuine owner-authenticated presence mechanism that resists agent automation.

The plan must make clear:

- Agent tools can request approval and query approval status.
- Agent assertions or tool calls cannot create human approval.
- Approval is bound to the exact Studio-derived facts and digest presented to the human.
- An ordinary local Approve button is insufficient unless its resistance to agent automation is demonstrated.
- The Phase 0/1 spike must choose and prove the mechanism and credible fallback.

If O1 cannot be proven:

- Phase 1 remains blocked.
- Escalate to the owner under the existing escalation convention (E3).
- The owner decides whether to pursue another mechanism or halt/defer the affected work.
- Do not downgrade to an ordinary button-only approval flow or claim the security gate has passed.

Do not invent a mechanism before the evidence-based spike has evaluated it.

### R5 — Resolve the initial agent target

Use the agent-selection decision already recorded in D1:

- **Initial primary agent: OpenCode.**
- **Second-agent compatibility smoke: Claude Code.**
- **Codex: documented fallback**, not an additional MVP dependency.

Make the primary agent explicit in Phase 0 exit criteria.

Phase 4 must prove both golden paths with the primary agent and smoke-test the second agent against the unchanged frozen MCP contract.

If the second agent exposes a genuine protocol or contract defect, fix the shared contract and rerun the relevant proofs. Do not introduce agent-specific framework contracts or conditional behavior merely to make one host pass.

### R6 — Make owner review of the golden-intent corpus explicit

The reviewed plan includes a 10–20 example golden-intent corpus.

Distinguish agent preparation from owner review:

- The agent may assemble and document the corpus.
- The owner must review and approve the corpus used as the authoritative intent/contract evaluation baseline.
- The review action must be represented explicitly in the canonical TODO tracker.
- Its acceptance evidence must identify the reviewed corpus version or digest.

Do not leave an owner-dependent approval hidden inside an agent-owned checkbox.

### R7 — Explicitly track mandatory human skill-catalogue reviews

The skill-governance model requires human review of skill catalogue changes.

For existing items such as V2P1-06 and V2P2-06:

- Make the required owner review/approval visible in the TODO workflow.
- Either add a distinct owner action or make the owner action explicit in the existing task's acceptance evidence.
- Preserve the existing stable task IDs where possible.
- Do not mark the skill change complete merely because an agent prepared it or tests passed.

Apply the same distinction consistently to other human-controlled actions already identified by the plan, including V2P0-13, V2P3-07 and V2P4-08.

### R8 — Make the adversarial battery self-consistent

The review identifies a possible mismatch between the stated number of attack classes and the enumerated test cases.

Make the itemized adversarial test matrix the source of truth.

- Enumerate each attack scenario independently.
- Give each scenario an identifier, threat, expected rejection or containment behavior, and evidence requirement.
- Reconcile the displayed total with the actual enumeration or remove the numeric total.
- Do not merge distinct threats merely to preserve a stated number.
- Preserve all mandatory v2.2 security scenarios.

### R9 — Preserve the Verify authority boundary

The reviewed plan correctly identifies that `t1/evalkit` is frozen test-helper infrastructure.

Preserve the Phase 0 ADR decision for the new home of the `Verify` authority and its runner.

Do not put new authority logic into frozen `t1/evalkit`, modify T1 or introduce a kernel primitive.

Keep the existing rule: zero new kernel primitives, additive migrations only, frozen T1 untouched.

### R10 — Preserve validator-before-generation ordering

Do not reorder Phase 2.

The required order remains:

1. Admission scope and rules.
2. Derived-contract comparison.
3. `Verify` authority and trusted runner.
4. Immutable source registration and digest.
5. Independent `validate.run` implementation.
6. Class A template.
7. Class A generation proof.

The system must be able to judge generated code independently before treating generation as a supported capability.

Do not weaken this sequence to deliver a faster visual demo.

## 4. Preserve the existing plan's strengths

The reviews explicitly approve the following. Preserve them rather than rewriting them:

- Phase 0 bundles O1 approval, O2 isolation and O4 promotion as early risk spikes.
- Phase 1 is gated by a proven O1 mechanism.
- Phase 3 deployment is gated by a proven O2 credential-isolation boundary.
- Phase 2 builds independent validators before templates and code generation.
- Existing proven functionality is reused rather than re-architected.
- The T2 suite remains green during additive MCP migration.
- `t1/evalkit` remains frozen.
- API v3, T1 and K1–K8 remain unchanged.
- No new kernel primitive or second authority.
- Both golden intents remain within Class A/B MVP scope.
- Phase 4 remains the MVP exit and requires full adversarial evidence.
- UNPROVEN, UNRUN or STALE mandatory evidence cannot be represented as PASS.
- Existing evidence naming and storage conventions remain in force.

Do not expand Phase 3 or Phase 4 with unrelated infrastructure work.

## 5. Produce a complete standalone `plan2.md`

Create `plan2.md` as a complete replacement implementation plan, not a review response, patch list, delta document or addendum.

It must preserve the useful substance of plan v1, including:

- Executive summary and implementation strategy.
- Verified baseline and current-state classification.
- Vision-to-implementation traceability.
- Frozen architecture and contract boundaries.
- MVP scope and exclusions.
- Phase 0–4 objectives, tasks, dependencies and exit criteria.
- Work-item identifiers and evidence expectations.
- Risk and decision registers.
- Critical path and dependency graph.
- MCP contract and read/write semantics.
- Skills governance and versioning.
- Approval and isolation designs.
- SOS and Neon promotion.
- Miniapp generation and validation.
- PR, human merge, deployment and handoff.
- Zero-CLI user workflow.
- Security, adversarial and recovery proofs.
- Post-MVP gates for Class C, Class D and deferred capabilities.

Incorporate the R1–R10 amendments in the appropriate sections. Keep the plan internally consistent: a decision made in one section must not be contradicted by a phase task, TODO entry or exit criterion elsewhere.

The main plan must be sufficiently precise that a coding agent can follow it without inferring architectural authority from prose or making up missing acceptance criteria.

Do not create a second implementation strategy or parallel task taxonomy.

## 6. Reconcile `todo.md` only where necessary

The current tracker was reviewed as consistent with plan v1.

Preserve its conventions and existing task identifiers wherever possible.

Update it only where plan2 introduces a real change or makes an existing human action explicit.

Requirements:

- Every implementation work item in plan2 must map to one canonical TODO item.
- Every TODO item must map back to a valid plan2 work item.
- Work-item IDs must match exactly.
- Acceptance criteria must agree.
- Dependencies must not contradict phase ordering.
- Add or clarify owner actions for the golden-intent corpus and skill catalogue reviews.
- Preserve existing `[owner]` labels and the repository's agent/owner conventions.
- Distinguish agent execution from owner approval.
- Keep all planned implementation tasks NOT RUN unless actual implementation evidence exists.
- Preserve the planning-only activity-log entry and evidence-file naming conventions.
- Do not claim a review, merge, deployment, test or approval happened merely because it is included in the plan.

Do not churn stable IDs, reorder the tracker unnecessarily or turn minor documentation changes into a new work-item hierarchy.

## 7. Reconcile `todo_plan.md` only if needed

`todo_plan.md` already follows the repository's `AGENTS_TODO.md` conventions according to both reviews.

Inspect it and change it only if plan2 or the updated tracker genuinely requires a workflow correction.

Do not rewrite a correct TODO process document for cosmetic consistency. Do not introduce a parallel tracker, competing status model or alternative evidence location.

## 8. File location and repository discipline

Use the established planning location under `plans/vision/`, preserving the repository's actual naming and structure.

The intended result is:

- `plans/vision/plan2.md`
- Updated canonical `plans/vision/todo.md`, if needed.
- Updated `plans/vision/todo_plan.md`, only if needed.

If the real repository paths differ, preserve the established path and explain the difference rather than creating duplicate files.

Do not overwrite or delete `plan.md` v1. Preserve it as historical approved baseline unless repository convention explicitly requires otherwise.

Follow all applicable `AGENTS.md` rules exactly:

- Respect the zero-CLI rule.
- Follow the existing TODO pattern.
- Follow the established secrets-management workflow.
- Do not ask for secrets or include secret values in documentation.
- Preserve dirty and uncommitted work.
- Never reset, clean, stash, discard or overwrite unrelated files.
- Do not use broad Git staging or destructive commands.

This task authorizes planning-document revision only. Do not implement source code, alter frozen contracts, change production infrastructure, modify credentials or execute deployment operations. Do not commit, push, merge or release.

## 9. Autonomous execution and escalation

Work autonomously on the plan revision.

Do not ask the owner routine questions that repository inspection and the approved architecture can resolve.

Make reversible documentation and tracking decisions based on repository conventions.

Escalate only when:

- A genuine conflict cannot be resolved without changing a frozen architectural decision.
- The legacy dispatch compatibility disposition cannot satisfy the no-agent-invocation invariant.
- A mandatory owner decision is required by the existing process.
- A source or repository condition makes the plan materially unsafe or impossible to reconcile.

When escalating, provide the exact conflict, evidence, recommended resolution and work that can continue independently.

Do not turn non-blocking observations into unnecessary approval requests.

## 10. Final verification

Before reporting completion, verify:

1. `plan2.md` is complete and standalone.
2. No v2.2 architectural invariant has been changed.
3. No structural contradiction remains between legacy compatibility and the agent-driven model.
4. All Phase 0–4 task IDs remain consistent with the TODO tracker.
5. Owner-controlled actions are explicitly visible.
6. All relevant phase dependencies and exit criteria are consistent.
7. Neon is the sole production SOS authority after cutover.
8. The approval and isolation gates cannot be silently bypassed.
9. The adversarial matrix is internally consistent.
10. The Verify authority does not modify frozen `t1/evalkit`.
11. Validator-before-generation order is preserved.
12. The TODO process continues to comply with `AGENTS_TODO.md`.
13. No source code or production state was changed as part of this task.

Report each verification as PASS, FAIL, UNPROVEN, UNRUN, STALE or BLOCKED as appropriate.

## 11. Completion report

Report:

- Exact paths created or updated.
- A concise list of substantive changes from plan v1 to plan2.
- Confirmation that no approved architectural decision was reopened.
- Any TODO changes and why they were necessary.
- Confirmation that `todo_plan.md` was either preserved or amended with a specific reason.
- Any remaining genuine ambiguity or owner intervention.
- Confirmation that the task revised planning documents only, not the implementation.

**The desired result is one complete, authoritative `plan2.md` and a synchronized TODO system that future coding agents can execute without guessing, contradicting v2.2 or silently bypassing human authority.**

## **My recommendation**

Treat `plan2.md` as the next implementation-plan baseline, but retain `plan.md` v1 for traceability. The main thing to watch in the agent's result is **R1**: it must not claim that the legacy dispatch tools are harmlessly retained while also claiming that no Studio path can invoke an agent, unless the actual compatibility boundary proves both statements can coexist.

The other corrections should mostly be precise changes to exit criteria and TODO ownership, not new architecture or expanded implementation scope.


## prompt

clarify below in layman language, 3. Required targeted corrections

Incorporate the following findings only to the extent they resolve actual ambiguity or conflict in the current plan. Check whether each requirement is already sufficiently explicit before adding it. Avoid duplicate tasks and duplicate prose.

### R1 — Resolve D2: legacy dispatch compatibility versus agent-driven Studio

This is the most important clarification.

The existing dispatch-model MCP tools are already implemented and proven. The reviewed plan correctly prefers additive migration over a disruptive flag-day removal:

- Introduce the v2.2 framework MCP tools alongside the existing tools.
- Keep the existing T2 suite green throughout migration.
- Avoid unrelated removal or rewrites of proven functionality.
- Defer compatibility cleanup/removal until a deliberate post-MVP decision.

However, v2.2 prohibits Studio from invoking, scheduling, selecting or dispatching the user's coding agent.

Make the distinction explicit:

1. Legacy dispatch compatibility does not become part of the new framework workflow.
2. No new framework MCP tool or Studio lifecycle path may invoke or schedule the user's coding agent.
3. Retained legacy interfaces must be isolated or otherwise fenced so their existence does not invalidate the no-agent-invocation invariant.
4. The Phase 0 ADR must explicitly record the compatibility disposition, scope, limitations and removal/deprecation decision.
5. The no-agent-invocation static and runtime probe must test the actual enforceable boundary, not merely the new tool names.
6. If existing dispatch behavior cannot be retained without violating the frozen architecture, identify the precise conflict and escalate it to the owner. Do not silently choose an interpretation.

Do not interpret backward compatibility as permission to restore the conductor model.

### R2 — Make the no-agent-invocation probe a hard Phase 0 gate

The Phase 0 item V2P0-12 already calls for static and runtime proof that Studio does not spawn or invoke agent processes.

State the failure consequence explicitly:

- If the probe fails, Phase 0 cannot exit.
- Remediate the offending code path or isolate the legacy compatibility path.
- Re-run the proof.
- Record the evidence before declaring the phase complete.

Do not classify a failed probe as merely informational.


## answer

The simplest way to understand R1 and R2 is:

**We have an older way of making Studio work with coding agents. We are introducing a new way. We must preserve what is useful from the old system without accidentally bringing back the old architecture.**

## **R1 — Keep the old system from interfering with the new one**

Imagine Studio already has an old control panel that can tell an agent to execute work.

But your new vision is different:

- You open Claude Code, OpenCode or another coding agent.
- You tell the agent what you want.
- The agent decides what to do next.
- The agent asks Studio for instructions, skills, project information and permission through MCP.
- Studio checks the request and enforces its rules.
- Studio does not start or control the coding agent.

The existing old control panel has already been built and tested. We don't necessarily want to rip it out immediately because doing so might break existing functionality.

**What should happen?**

Keep the useful old code and compatibility tests where possible, but make sure the new Studio workflow does not use the old agent-dispatch mechanism.

Think of it as keeping an old door in a building but permanently disconnecting the mechanism that automatically opens it. The new entrance works differently.

There is one important condition: if the old mechanism can still actually start or schedule a coding agent through Studio, it must be disabled or isolated from the active Studio interface.

The coding agent must remain the one driving the work.

The development team should document exactly what old functionality remains, what is disabled, and whether it will eventually be removed.

If keeping the old functionality means violating your new architecture, the coding agent must raise that conflict rather than silently choosing.

## **R2 — Prove Studio cannot start coding agents**

This is the actual test of R1.

Imagine someone accidentally leaves an old function in Studio that launches OpenCode automatically.

Even if the new MCP tools are correctly designed, that old function could still violate your architecture.

So we require two kinds of tests:

**1. Code inspection**

Inspect Studio's code to find whether any active code path can start, invoke, schedule or dispatch a coding agent.

**2. Actual runtime testing**

Run Studio and attempt to exercise the relevant interfaces. Verify that Studio cannot start or invoke a coding agent through those paths.

The test must cover the real boundary, including retained legacy interfaces—not just the new MCP tools.

**What happens when the test runs?**

PASS

Studio cannot invoke the coding agent. Phase 0 can satisfy this requirement.

FAIL

Studio can still invoke an agent. Fix or isolate the offending mechanism and test again.

BLOCKED

The conflict cannot be resolved safely without an owner decision. Escalate it.

**A failed test means Phase 0 cannot be declared complete.** It is not a minor warning that can be ignored.

## **Why both requirements matter**

R1 tells the coding agent how to handle the old and new systems.

R2 demands evidence that the resulting architecture actually works as intended.

The distinction is:

| Requirement | Plain-language meaning                                                  |
| ----------- | ----------------------------------------------------------------------- |
| R1          | Don't let the old way of controlling agents interfere with the new way. |
| R2          | Prove Studio cannot accidentally take control of the coding agent.      |

**My interpretation of your intended architecture:** Studio should be powerful enough to govern everything it is responsible for—framework, skills, permissions, project state, validation and deployment—without becoming the coding agent itself.

The coding agent is the driver. Studio provides the rules of the road and controls access to protected operations.



## prompt

**My interpretation of your intended architecture:** Studio should be powerful enough to govern everything it is responsible for—framework, skills, permissions, project state, validation and deployment—without becoming the coding agent itself.

The coding agent is the driver. Studio provides the rules of the road and controls access to protected operations. -Yes that is right including enforcing to coding agent that it follows the API v3 when generating miniapps


## answer

Exactly. **API v3 compliance is a mandatory Studio-enforced requirement, not a recommendation given to the coding agent.**

Studio must ensure that every Miniapp it accepts as conformant is built against the approved API v3 contract.

This should be enforced at several layers:

1. **Framework discovery:** The agent retrieves the authoritative API v3 specification from Studio.
2. **Skills and templates:** Studio-provided skills and scaffolding guide the agent to use API v3 correctly.
3. **Admission checks:** Studio rejects Miniapps that use incompatible APIs, violate class rules or deviate from required contracts.
4. **Independent validation:** Studio runs its own build, API conformance, kernel, security and applicable isolation tests. The agent cannot declare itself compliant.
5. **Evidence-bound acceptance:** Validation results are tied to the exact source snapshot. Changes invalidate the previous evidence.
6. **Release enforcement:** Studio refuses to prepare or deploy a Miniapp that does not satisfy the mandatory API v3 requirements.

There is one important technical distinction: an unrestricted local coding agent might still write arbitrary code or ignore Studio's instructions. Studio cannot physically prevent every local edit through MCP alone. However, it can refuse to recognize, approve or release nonconformant code as a valid Studio Miniapp. Actual restrictions on local execution require OS or container isolation.

**The governing principle should be:**

> The coding agent has freedom to reason about implementation, but no freedom to redefine Studio's framework, bypass its contracts or declare nonconformant output acceptable.

That includes API v3, T1, K1–K8, the approved Miniapp execution class and all applicable security and lifecycle requirements.

This is central to Studio's value: **different coding agents should be able to generate Miniapps, but every accepted Miniapp must satisfy the same authoritative Studio standards.**
