## Deepseek

**Approval — no structural blockers.**

The prompt is well-constructed: precedence rules are explicit, Phase 0 mandates repository verification before any planning claim, Phase 1 closes every design question (A–H) before Phase 2 produces the plan, Gates 0–3 are hard-ordered with an explicit "do not parallelize" instruction, and the quality bar enumerates the 14 failure modes the plan must prevent. The agent working rules forbid commits, pushes, live infrastructure, secrets, self-attestation, and fabricated evidence. The completion report is defined and honest.

**Non-blocking notes (not blockers, but worth pinning):**

1. **"Current Neon-first / verify-full contract" is asserted, not demonstrated.** The prompt should ideally say *"verify the current database contract in Phase 0; if it is Neon-first, do not introduce local PostgreSQL; if it is Docker-local, do not introduce Neon-mandatory."* As written, the constraint is conditional on "the current contract," but the sentence structure implies Neon-first is the fact. The agent will verify in Phase 0 (the prompt requires it elsewhere), so this is a wording precision issue — but the studio repo and the Distance Miniapps repo have different database postures, and a plan that conflates them would be wrong. Worth a one-line clarification.

2. **EX-01 through EX-07 are referenced but not defined inline.** The prompt says "Define the exact EX-01 through EX-07 record schema" — good — but the policy *content* lives in `roadmap3.md`, not `roadmap3_consolidated.md`. If the consolidated file omits the policy list, the agent will need to read both. The prompt's input list includes both, so this is handled, but the Phase 1.F section should cross-reference where the canonical policy definitions live.

3. **The "gateway/Supervisor is a proven pattern for its current scope, not automatically a universal Miniapp supervisor"** correction is exactly right — it prevents the most likely overreach. No change needed.

4. **The "local mode" section is correctly cautious** ("Local mode means the local runtime is the authority; it does not automatically mean a local database") — but the agent should be told to resolve whether "local runtime + remote Neon" is actually a supported mode or a constraint to be flagged, not assumed. Phase 1.A.3 covers this.

5. **The prompt correctly preserves the distinction between "accepted after policy checks" and "proven safe"** for Go artifacts, and correctly identifies the three original structural blockers (residue, Effect authority, Go trust boundary) as the adversarial test for the resulting plan. No change needed.

6. **One genuine scope note:** the prompt allows "a small number of clearly identified ADR/design-decision documents" as additional repository changes. That is justified (some decisions may need ADRs before cards can be created), but the agent should be told to create ADRs *only* when a Phase 1 decision cannot be closed from existing contracts and requires a durable record — not as a way to expand planning into documentation. The "genuinely necessary" phrasing covers this, but a one-line constraint ("no more than N ADRs; each must correspond to a blocked Phase 1 decision") would make it harder to over-produce.

None of these are structural blockers. The prompt is ready to hand to a coding agent.


## Z

# Adversarial review — `prompt.md`

## Verdict: **Approval** — no structural blockers

This is the dispatch prompt that turns the approved `roadmap3.md` into an implementation plan via a planning agent. It survives adversarial reading, and it visibly incorporates the fixes from the roadmap review.

## What checks out

- **Internal consistency.** I looked for contradictions and found none that block execution: "define contracts" (Phase 2 §5) vs "no code edits" (line 7) is resolved by "illustrative… distinguish proposed types from existing ones"; "parallelizable tasks" (§7) vs "not four parallel feature tracks" (line 171) is parallelism *within* gates, not across them; the planning-only working rules are consistent with Phase 0's don't-disturb-the-worktree rule and the no-secrets rule.
- **Gate ordering is coherent.** Gates 0–3 appear twice (Phase 2 §7 and the required sequence) with the same order and the same rationale (Gate 0 informs the envelope; Gate 3 observes agreed semantics, doesn't define them).
- **Prior review findings are all closed in this prompt.** Egress must name the real control, proxy env vars explicitly don't count (item 22); fencing must cover warm pause, cold wake, cancel-during-wake (item 9); non-Go artifacts fail closed (item 20); no package cited as enforcement point until paths are verified (Phase 0, `t1/lifecycle`/`t1/observe` — matching what I found unverifiable earlier); self-attestation banned as compliance authority (item 29); local tests never reported as hosted-isolation proof (item 10); artifacts "accepted after policy checks," never "proven safe" (line 45).
- **It resolves a roadmap3.md tension in the right direction.** Roadmap 3 showed an illustrative free-standing `executor.Execute(...)`; item 6 forbids retaining it and forces the Effect-invoked Capability path — closing the "second effect authority" hole the illustration would otherwise invite.
- **Fail-closed everywhere it matters.** Unresolved provider capability → blocker, not invented API (item 13, line 74); missing input → state and continue, never fabricate (line 31); `Unknown` certainty → no blind redispatch (item 8); conflicts → recorded with alternatives and owner-approval flag, never converted to assumptions (line 29).

## Non-blocking findings

1. **Two named inputs are absent from this workspace.** `roadmap3_consolidated.md` (the governing architecture, precedence rank #3) and `roadmap3_review.md` (source of the "three original structural blockers" in item 14) are not in `upload/`. The prompt handles absence correctly, but item 14 only glosses the blockers in six words, and the gates' exit criteria live in the consolidated doc. Operational prerequisite, not a blocker: attach both when dispatching, or expect a plan with more "not yet verified" rows exactly where the prompt says the hardest decisions are.
2. **Precedence rank #2 vs #3 can be misread.** "Current repository contracts and verified implementation behavior" outranks the consolidated roadmap. The intent is right (a plan must describe reality and mark gaps), but an agent could parse it as "status quo beats target." Line 29's conflict-recording rule mostly covers this; one clarifying sentence — repository behavior is *current* truth, the roadmap is the *target*, conflicts are recorded — would remove the ambiguity.
3. **Scope realism for a single agent.** 36 Phase-1 questions × full Phase-0 verification × a 14-section plan is a very large single pass. The escape valves (evidence labels, blocker status, short owner-decision list) prevent failure, but the owner should audit the decision register for silent `inferred` labels rather than trusting the completion report's summary.
4. **Cosmetic:** no length bound on the plan output — risk of a bloated, restated-roadmap document, which is the exact failure mode line 9 warns against.

## Why approval

Every hard requirement in the prompt is paired with either an enforcement mechanism, an evidence rule, or an explicit blocker path — the same discipline the roadmap itself mandates. Nothing in the prompt is impossible to satisfy, nothing is internally contradictory, and its anti-hallucination rules are stronger than the artifacts it governs. The only real gap (missing input documents) is one the prompt already anticipates and degrades gracefully on.