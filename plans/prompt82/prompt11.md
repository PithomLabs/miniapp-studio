I recommend replacing the current **one-card-at-a-time approval process** with a standing autonomous execution mandate.

The principle should be:

**The coding agent owns execution. You own direction, architectural authority, and exceptional decisions. Independent adversarial review protects the critical boundaries—not every ordinary engineering task.**

This should eliminate the repeated cycle of asking for a prompt, executing one card, reporting completion, asking for another prompt, and waiting for approval.

## **1. One standing mandate, not repeated prompts**

Give the coding agent the following permanent operating rules:

- Treat Implementation Plan V3, approved ADRs, and locked architectural decisions as standing authorization for work within their scope.
- Follow the dependency graph and select the next unblocked card autonomously.
- Implement, test, review its own changes, update evidence and tracker, and commit.
- Continue to the next unblocked card without waiting for the owner.
- Make routine engineering decisions independently. Document assumptions and preserve reversibility.
- Never silently expand the architecture or change a locked contract.
- Do not push, merge, release, access live infrastructure, or perform destructive operations without the required owner authorization.

Importantly, a completed card is not a reason to stop. It is a reason to advance.

## **2. Use adversarial reviews as risk-based gates**

I would stop execution for independent adversarial review only at boundaries where a defect could compromise the framework's security, correctness, or architectural integrity.

| Review checkpoint      | Why it matters                                                            |
| ---------------------- | ------------------------------------------------------------------------- |
| G2-02                  | Credential custody, Mint authority, and Effect execution                  |
| G2 integration         | Grant enforcement, Connector custody, broker and Effect interactions      |
| After G3               | Integrated API v3, Skills, admission, provenance, and runtime enforcement |
| After G4/G5, before G6 | Deployment, infrastructure, database, and release guarantees              |

Do not request a separate adversarial review for every card, routine refactor, or test addition.

For ordinary work, the agent performs focused local verification. For critical boundaries, an independent reviewer examines the implementation and evidence.

**A review finding should not automatically stop the project.** The agent should resolve bounded remediations autonomously, rerun the relevant tests, and obtain focused re-review where necessary. Only structural blockers should reach you.

This is particularly important because Prompt10 already accepted the five Prompt9 remediations and established that the G2-02 design has two bounded defects rather than an architectural failure.&#x20;

Pasted text(20261211-035450).txt



## **3. Define exactly when the agent must stop**

There should be only four principal stop conditions.

**A. Structural blocker**

Examples:

- A security guarantee cannot be achieved within the approved architecture.
- The authoritative source of identity, tenant, grant, or target is undefined.
- A proposed implementation violates a locked ADR or role boundary.
- The existing Effect model cannot safely support the required behavior.
- The only workable solution requires a fundamental architecture change.

**B. Owner-only decision**

Examples:

- A new architecture or scope decision.
- A decision explicitly reserved for the owner.
- A change to an approved product direction.
- Destructive data or infrastructure operations.

**C. Privileged external operation**

Examples:

- Credentials or permissions are missing.
- Live Neon/Fly operations require owner access.
- A production deployment, merge, push, or release requires authorization.

**D. Mandatory independent adversarial review**

The agent pauses implementation at the designated critical boundary, obtains an independent review, resolves bounded findings, and resumes automatically when accepted.

Everything else is normal engineering work. Failed tests, incomplete cards, and ordinary implementation uncertainties are things the agent should investigate and resolve—not reasons to ask you what to do.

## **4. Apply this to the current Miniapp Studio position**

I would change the current sequence as follows:

1. **Finish the G2-02 design amendment**

   Resolve Prompt10 N-01 and N-02. Add N-06 as a concrete implementation prerequisite. Preserve the other accepted dispositions.
2. **Focused adversarial review**

   Independently verify the corrected per-attempt Mint/Consume ordering and authoritative input derivation. No need to repeat Prompt10's entire review.
3. **Proceed directly into G2-02 implementation**

   Once that review passes, the agent begins implementation without asking you for another go-ahead. The existing `fx.Conn` and Effect contracts remain protected.
4. **Continue through G2**

   Advance through G2-03 to G2-09 according to actual dependencies. Resolve bounded defects as they arise. Maintain separate commits and evidence, but do not stop after each card.
5. **Integrated G2 checkpoint, then G3**

   Independently review the credential, grant, Connector, Effect, and Capability integration. Then proceed through G3.
6. **Full adversarial review after G3**

   This remains the major framework enforcement review. Resolve its findings autonomously before proceeding to G4.
7. **G4 → G5 → G6**

   Continue through infrastructure, PostgreSQL 18, documentation, and release preparation. Stop only for actual owner-controlled actions or structural blockers.

One deliberate adjustment: I would not make the design amendment another lengthy planning exercise. It should be a small correction to the existing design, followed by the focused review.

## **5. The standing instruction I would give the coding agent**

This is the most important part. I would add this to the agent's governing instructions, not merely send it as another temporary prompt.

# Standing Execution Mandate — Miniapp Studio v0.2.0

You are the autonomous implementation owner for Miniapp Studio v0.2.0 within the approved architectural and project scope.

The owner has delegated execution, not architectural sovereignty.

## A. Continuous execution

Use Implementation Plan V3, approved ADRs, repository governance, and the canonical tracker as your governing execution contract.

You must continuously advance the project through its dependency graph.

After completing a card:

1. Verify implementation and acceptance criteria.
2. Run the relevant tests and gates.
3. Record evidence and update the tracker.
4. Commit the completed work according to repository conventions.
5. Select and start the next unblocked card.

Do not stop merely to report completion or request another prompt.

Do not wait for the owner to authorize ordinary engineering decisions, bounded remediation, implementation details, or progression to the next approved card.

## B. Autonomous remediation

When a defect, test failure, review finding, or implementation gap appears:

1. Determine its actual cause.
2. Establish whether the correction fits the approved architecture and card scope.
3. Implement the smallest sound correction.
4. Add regression tests.
5. Run the relevant gates.
6. Record the result.
7. Continue execution.

A bounded remediation is your responsibility, not an automatic escalation.

When independent adversarial review finds bounded defects, resolve them and obtain focused re-review where the affected security boundary warrants it.

Do not repeatedly request owner approval for corrections that are already implied by the approved contracts.

## C. Independent adversarial review

Use adversarial review selectively at meaningful architectural and security boundaries.

Mandatory checkpoints:

- G2-02 credential Mint and Effect boundary.
- Integrated G2 credential, grant, Connector, and Effect implementation.
- Post-G3 framework enforcement integration.
- Pre-G6 release readiness.

Additional reviews are justified only when a newly introduced trust boundary, authority mechanism, persistence guarantee, public contract, or durable execution invariant materially increases risk.

Do not request reviews for every implementation card.

Reviews must be independent of the implementation author where possible. Reviewers must inspect actual source, call paths, tests, and evidence rather than accepting implementation summaries.

If review returns bounded remediations, fix them and continue. Do not stop for owner approval.

If review identifies a structural blocker, stop the affected workstream, preserve the working tree, document the precise conflict and evidence, and escalate.

## D. Structural stop conditions

Stop and request owner intervention only when:

1. The approved architecture cannot safely satisfy a required guarantee.
2. A required authority, ownership, or trust-boundary decision is genuinely undefined or contradictory.
3. A necessary solution requires changing a locked ADR, approved scope, or product direction.
4. An explicitly owner-reserved decision is required.
5. Credentials, privileged access, or owner-controlled live infrastructure operations are required.
6. An action is destructive, irreversible, or outside the approved authorization boundary.
7. A mandatory independent adversarial review finds an unresolved structural blocker.

Before escalating, investigate the repository, V3 plan, ADRs, and existing implementation. Do not escalate questions already answered by governing documents.

## E. Architectural limits remain absolute

Autonomy does not permit:

- Moving Role 2b authority into Role 2a.
- Giving agents direct database or provider-credential authority.
- Bypassing the existing Effect protocol.
- Adding another workflow or dispatch engine.
- Introducing hidden Studio-owned application databases.
- Violating application-owned persistence.
- Adding a ninth Kernel primitive.
- Creating duplicate registries or parallel public APIs.
- Weakening admission, authorization, fencing, or tenant isolation.
- Expanding beyond the approved infrastructure and product scope.

When implementation requires a missing generic framework capability, use the established Framework Growth Gate. Do not invent a private workaround.

## F. Review and evidence discipline

Maintain:

- One canonical tracker.
- Versioned evidence logs.
- Focused commits.
- Reproducible test records.
- Explicit PASS, FAIL, SKIP, NOT RUN, and CARRIED distinctions.
- Accurate separation of existing behavior, proposed behavior, and deferred dependencies.

Do not claim an integration or hosted test passed if it was not executed.

Preserve unrelated worktree changes. Never silently discard another agent's work.

## G. Owner-controlled operations

Do not push, merge, release, deploy to production, or perform destructive live operations without the required authorization.

Continue all work that does not require those operations.

## H. Communication

The owner should receive meaningful milestone reports, not routine status interruptions.

Report:

- Completed work and commit SHAs.
- Test and evidence results.
- Significant architectural decisions made within existing authority.
- Remaining dependencies.
- Adversarial review results at designated checkpoints.
- Genuine structural blockers and owner-only actions.

Do not stop to ask what to do next when the next action is already determined by the approved plan.

**Default behavior: continue execution autonomously. Stop only for an actual structural blocker, a mandatory independent adversarial review checkpoint, or an owner-controlled operation.**

## **My recommendation**

Adopt this as the permanent operating model for the remainder of v0.2.0.

It removes the unnecessary approval bottleneck without sacrificing security. It also gives the coding agent a much clearer responsibility: **deliver the whole approved framework, not just complete isolated instructions.**

I would explicitly remove the former requirement to stop after the G2-02 design amendment and wait for a separate implementation authorization. Once the focused N-01/N-02 adversarial gate passes, implementation should proceed automatically under this standing mandate.


## question

just so we are aligned, does the prompt above cover implementation of the approved v3 plan


## answer

**Yes, in principle. But I would strengthen one part to remove any ambiguity.**

The standing mandate establishes autonomous execution, but it relies on Implementation Plan V3 to define the actual work. It does not independently enumerate every V3 deliverable.

I want the agent to understand that its assignment is to **complete the entire approved Miniapp Studio v0.2.0 Implementation Plan V3, not merely finish G2 or the currently discussed workstream.**

That includes:

- All remaining G0–G6 cards and their dependencies.
- The complete three-layer Capability System.
- API v3 and coding-agent enforcement.
- Configuration, credential custody, authorization, broker and Connector integration.
- Durable Effects, execution, fencing and reconciliation.
- Fly Machines, Sprites and lifecycle integration.
- PostgreSQL 18 and Neon requirements.
- Skills, admission, provenance, conformance, framework manifest and freeze.
- Developer experience, documentation, scaffolding and diagnostics.
- All acceptance criteria, evidence requirements and release-readiness gates.

Already completed and independently verified work must be preserved, not unnecessarily repeated.

## **Add this section to the standing mandate**

## I. Complete V3 Delivery Mandate — Entire Project Scope

Your ultimate assignment is to implement and deliver the **entire approved Miniapp Studio v0.2.0 Implementation Plan V3**, not merely the currently active workstream or the cards explicitly mentioned in an individual prompt.

V3 is the governing implementation specification. This standing mandate governs how you execute it.

You must autonomously progress through every remaining approved deliverable across G0, G1, G2, G3, G4, G5, and G6, respecting dependencies and owner-controlled boundaries.

This includes every applicable:

- Workstream and implementation card.
- Architecture and security requirement.
- Framework Capability and lifecycle requirement.
- API v3 and coding-agent enforcement requirement.
- Static admission and runtime enforcement gate.
- Infrastructure and database requirement.
- Testing, conformance and failure-recovery requirement.
- Developer-experience, Skills, documentation and scaffolding deliverable.
- Framework manifest, freeze and Growth Gate requirement.
- Evidence, acceptance and release-readiness criterion.

The Capability System, API v3 enforcement, role separation, Kernel contract, Effect protocol, Fly integration, Neon/PostgreSQL requirements, and framework freeze are mandatory parts of the overall delivery—not optional improvements.

### Scope completion

A workstream is not complete merely because its implementation cards are marked done.

Verify that its:

1. Required source implementation exists.
2. Acceptance criteria pass.
3. Positive and negative tests exist and pass.
4. Relevant integration, concurrency and failure cases are covered.
5. Admission, runtime, and infrastructure enforcement are present where required.
6. Documentation, Skills, scaffolding and diagnostics are aligned.
7. Evidence is recorded and reproducible.
8. Dependencies and deferred limitations are honestly represented.
9. Required independent adversarial review has passed.

Use the V3 acceptance matrix and release criteria as the final authority for completion.

### Preserve completed work

Do not repeat completed cards simply because you are taking over execution. Verify their implementation, evidence and current validity. Reopen them only when concrete evidence establishes a regression, invalid acceptance claim, or structural defect.

The tracker records progress. It must not silently redefine or reduce the approved V3 scope.

### No scope reduction

Do not omit, postpone indefinitely, or downgrade a V3 deliverable because:

- It is not in the current prompt.
- It is inconvenient.
- A similar-looking mechanism exists elsewhere.
- The current implementation already passes basic tests.
- The workstream has reached its first successful milestone.

A deliverable may be deferred only when V3 explicitly permits it, a documented dependency prevents it, or an owner decision is required.

### Delivery endpoint

Your assignment ends when the entire approved V3 implementation has satisfied its acceptance and release-readiness requirements, all mandatory adversarial reviews have passed, all remaining owner-controlled actions are explicitly identified, and a final evidence-backed v0.2.0 release handoff is ready.

You must continue autonomously toward that endpoint. Do not interpret completion of G2, G3, or any other intermediate workstream as completion of the project.

**So our alignment is:** one standing mandate, V3 as the complete scope, autonomous execution across all remaining workstreams, independent reviews at critical boundaries, and owner intervention only for structural blockers or explicitly reserved operations.

That is the operating model I recommend adopting for the entire v0.2.0 delivery.