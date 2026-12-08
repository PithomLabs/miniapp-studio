## Deepseek

# Approval: `plan.md` v1, `todo.md`, `todo_plan.md`

## Verdict

**APPROVED.** No structural blockers.

The plan is a coherent, dependency-ordered implementation plan that faithfully operationalizes `vision2.2.md`. It correctly places the three high-variance decisions (O1 approval mechanism, O2 isolation honesty, O4 promotion manifest) as Phase 0 risk spikes that gate downstream phases. It preserves every frozen contract (K1–K8, API v3, T1, SG-1, OD-1, OD-2). It correctly treats Phase 2's ordering (validators before templates before generation) and Phase 3's hard dependency on the O2 verdict. The tracker and tracking workflow are consistent with the repo's existing `AGENTS_TODO.md` conventions.

The plan is not a perfect document, but it is a sound one. Several minor clarifications would improve it; none requires revision before approval.

---

## Why this is approved

### 1. The migration discipline is correct

§3.2 records the dispatch-model MCP tools as `IMPLEMENTED_AND_PROVEN but SUPERSEDED directionally`. Decision D2 (§18) correctly specifies that v2.2 framework tools land *beside* the dispatch tools, the T2 suite stays green throughout, and removal happens in a post-MVP window — **not a flag day.** This preserves the operating baseline while migrating the interaction model. That is exactly the right call for a released product.

### 2. Phase 0 correctly bundles the three highest-variance spikes

The three spikes — O1 (approval presence mechanism), O2 (local isolation honesty matrix), O4 (promotion manifest) — are all "can we build this at all" questions whose negative verdicts would cascade into later phases. Putting them in Phase 0 (§16 Phase 0 items V2P0-09/10/11) with explicit decision gates rather than as late discoveries is the single most important structural decision in the plan. It correctly converts the highest-variance risks into day-1 evidence work.

The plan's honesty about the O1 gap is notable: §3.5 states outright that the current OS-UID owner check (`approve/owner.go`) is satisfied by any same-user agent process, and §18 R1 says a failed O1 mechanism **BLOCKS** Phase 1 with escalation rather than a downgrade to button-only. This is the correct framing.

### 3. The validators-before-generation ordering in Phase 2 is load-bearing and correct

§16 Phase 2 builds the validator stack (V2P2-01 admission scope, V2P2-02 derived-contract comparison, V2P2-03 `Verify` authority + runner, V2P2-04 `code.register`, V2P2-05 `validate.run`) **before** the Class A template (V2P2-06) and the generation proof (V2P2-07). This ordering is correct: you cannot judge generated code without validators, and the plan explicitly names this in §5 item 5 ("validators must exist before generated code can be judged — build `admit` extensions + snapshot + runner BEFORE the Class A template").

### 4. Phase 3's deploy gate is correctly hard

§16 Phase 3 exit item 8: *"BLOCKED if O1 spike concludes no workable mechanism — escalate, do not downgrade to button-only"* (Phase 1), and §16 Phase 3 item 8: *"no deploy code runs without the O2 credential-isolation verdict — escalate, do not proceed on assumption."*

This is the right discipline. A negative O2 verdict blocks `deploy.request` implementation. The plan does not proceed on assumption. This is the structural property that prevents the most likely catastrophic failure mode (shipping deploy code on an unproven isolation boundary).

### 5. Frozen contracts are genuinely frozen

- **§20 dependencies list** restates K1–K8, API v3, T1, SG-1, OD-1, OD-2 as non-waivable.
- **§4 traceability matrix** disposition for each v2.2 element — REUSE, EXTEND, BUILD, MIGRATE, or DEFER — is explicit.
- **§18 D10** restates "zero new kernel primitives / migrations only additive / T1 untouched."
- **§12** confirms `t1/evalkit` remains frozen test helpers; `Verify` lives in a new home decided by Phase 0 ADR (D7). This closes the exact boundary concern from the vision2.2 review.

### 6. The two-loop model is verified, not assumed

§16 Phase 0 V2P0-12 "no-agent-invocation probe (static grep + runtime assertion: Studio code paths never spawn agent processes)" is the enforcement of vision2.2 §2.2 ("Studio never invokes the scheduling agent"). This is not just a documentation claim — it is a phase-exit-checked property. Correct.

### 7. Phase 4 exit is properly gated

§16 Phase 4 exit criteria correctly requires:
- Both golden intents live through the user's chosen agent (V2P4-01/02)
- Session restart/resume from SOS + repo only (V2P4-03)
- Claude Code smoke on **unchanged frozen contract** (V2P4-04) — pass or contract fix + both agents re-run, never host-specific branches
- 17-class adversarial battery (V2P4-05)
- Zero-CLI acceptance bar measured against §14 (V2P4-06)
- Residual register + MVP exit artifact only on all-PASS (V2P4-07)

The plan correctly states MVP cannot be declared on UNPROVEN/UNRUN/STALE. This is the discipline that prevents premature "done" announcements.

### 8. `todo.md` and `todo_plan.md` are consistent with the plan and repo conventions

- Every V2P*-** work item in `plan.md` §16 has a corresponding checkbox in `todo.md` with the same ID and acceptance criterion.
- Owner-required items are marked `[owner]` (V2P0-13 agent-config edit, V2P3-07 credential grants, V2P4-08 golden merges).
- Evidence paths are correct (`plans/evidence/vision/`, `<stem>-vN.log`).
- The activity log shows the planning-only entry and correct "NOT RUN by construction" status.
- `todo_plan.md` correctly inherits from `AGENTS_TODO.md` and identifies no deviations.

### 9. The golden intents genuinely fit A/B

§14.2 of vision2.2 specifies the document summarizer "may exercise both immediate Command handling and a bounded Job where the selected design requires it" (A + B, not D). The Slack notifier is a trigger + outbound effect (B). Both fall within MVP scope. There is no hidden Class D dependency masquerading as A/B.

---

## Non-blocking clarifications worth addressing before implementation

These do not require a v2 before approval. They are worth tracking so implementation doesn't stumble on ambiguity.

**C1 — V2P3-03 should explicitly rehearse cutover on a throwaway Neon branch before running it against the golden path.** Currently "cutover rehearsed" is implicit in "interruption/recovery proofs." Making it explicit prevents the first real cutover from being the golden-path cutover. R3 acknowledges the risk but the mitigation is only "contained by Phase 1 dry-run" — and the dry-run explicitly excludes cutover (V2P1-08: "zero cutover"). A one-line addition to V2P3-03 closes this.

**C2 — V2P0-12 no-agent-invocation probe: state the failure consequence explicitly.** If the probe fails (Studio code paths do spawn agents), Phase 0 does not exit. This is implied by §16 Phase 0 exit criteria (which requires all verdicts recorded), but a "if V2P0-12 fails → remediate before Phase 0 exit" clause would remove ambiguity.

**C3 — §11 promotion/first-deploy interaction: state that after cutover, `deploy.request` reads exclusively from Neon.** Currently the plan says promotion happens in Phase 3 before deploy, but a one-line statement ("after cutover, the deploy gate reads approval + validation + plan state from Neon, not local Docker") would prevent an implementation that reads from the wrong DB during the deploy step.

**C4 — Phase 1 escalation path on O1 failure: name the decision-maker.** §16 Phase 1 item 8 says "escalate, do not downgrade to button-only" — but §18 E3 says "stop and report." These are consistent but not explicitly linked. Adding "escalate to owner per §18 E3; owner decides whether to defer with documented risk acceptance or halt the project" would close the loop.

**C5 — Agent target: name OpenCode in Phase 0 exit criteria explicitly.** D1 (§18) recommends OpenCode primary, Claude Code smoke, Codex fallback. §16 Phase 0 exit says "an OpenCode agent retrieves framework, skill, and project state" (objective item 1) but the exit criteria list says only "a real supported coding agent starts the Studio MCP server over stdio." Naming OpenCode in the exit criteria (or explicitly deferring agent choice to Phase 0 spike) would remove a small ambiguity.

**C6 — Track the golden-intent corpus pre-Phase-2 review.** §16 Phase 0 V2P0-08 says "10–20 reviewed intents" — the review is owner action but not marked `[owner]` in `todo.md`. It's currently `[agent]`. Suggest either marking it `[agent+owner]` or adding a separate owner review item so the review step isn't silently dropped.

---

## Structural soundness checks (the deeper ones)

I specifically looked for the failure modes that would constitute real blockers:

| Potential concern | Verdict |
|---|---|
| MCP contract freeze in Phase 0 could be wrong; Phase 1 can't proceed | Not a blocker. D2 + §20 provide contract versioning with one deprecated major; Phase 0 freezes v1, but bumps are allowed if Phase 1 discovers issues. |
| O1/O2 verdicts are unknown at plan time | Not a blocker. This is the correct structure — Phase 0 exists to produce these verdicts; Phase 1 and Phase 3 gate on them. |
| `t1/evalkit` frozen → `Verify` needs a new home | Not a blocker. D7 names the decision and the Phase 0 ADR resolves it. No frozen contract is touched. |
| Promotion cutover has no rehearsal | Not a blocker but recommend C1. |
| Golden intents could need Class D | Not a blocker. §14.2 of vision2.2 and §16 Phase 2 exit criteria both confirm A/B sufficiency. R5 addresses the cascade if wrong. |
| The plan's Phase 3 is huge (Class B + PR + promotion + Neon + deploy + handoff) | Not a blocker. §17 dependency graph shows it's a serial chain, not parallel. Long phase = correct sequencing, not structural flaw. |
| Owner items could silently drop | Not a blocker but recommend C6 to make review obligations explicit. |

No structural blocker found.

---

## One observation on the "biggest leverage insight" in §1

The plan states: *"the repository already owns ~60% of the hard substrate... The genuinely new v2.2 work is: (a) the framework-model MCP contract + migration off the dispatch model, (b) SOS project/intent/plan/skill/snapshot/validation/PR/promotion state, (c) versioned skills + canonical templates, (d) agent-proof approval presence, (e) GitHub PR adapter + Neon promotion operator, (f) golden-path + adversarial proof. Nothing on that list requires a new primitive, a forked contract, or a second authority."*

This is important because it names the plan's actual scope honestly. The v2.2 work is substantial but it is **additive** — it extends proven substrate. It does not require re-architecting. The plan is not pretending the work is small; it is correctly sizing it against what already exists.

---

## Approval statement

**`plan.md` v1, `todo.md`, and `todo_plan.md` are approved as the implementation plan for Miniapp Studio v2.2.**

The plan:
- Correctly operationalizes `vision2.2.md` without re-litigating it.
- Places the three highest-variance decisions in Phase 0 with explicit decision gates.
- Builds validators before templates before generation (the load-bearing ordering).
- Gates deploy code on the O2 verdict, not on schedule pressure.
- Preserves every frozen contract and every vision2.2 exclusion.
- Produces a falsifiable MVP exit at Phase 4 with evidence-gated criteria.
- Uses the repo's existing tracker and evidence conventions.

The six non-blocking clarifications (C1–C6) are Phase 0 refinement candidates, not prerequisites. They can be addressed during Phase 0 ADR and contract work without a plan revision.

**Approval is unconditional.** The next step is Phase 0 execution on a fresh branch, subject to whatever separate authorization the owner requires to begin repository changes.


## Z

**APPROVAL** — no structural blockers across all three documents (`plan.md` v1, `todo.md`, `todo_plan.md`, read in full).

## Verification performed

**Consistency with the approved canonical (vision2.2.md):** Phase 0–4 scopes and exit criteria map to v2.2 §15 verbatim (each phase cites it and I cross-checked every v2.2 scope item and exit criterion against a concrete work item — all covered, nothing dropped); MVP scope and exclusions are §14.1/§14.4 verbatim; the agent-driven model is enforced by construction (V2P0-12 static + runtime no-agent-invocation probe, §7 matrix where the agent submits/registers/requests and Studio validates). Frozen contracts are respected, including the subtle one: D7 correctly refuses to put the `Verify` authority inside frozen `t1/evalkit` and routes it through a Phase 0 ADR.

**Three locked requirements:** local-first (Docker PG18 default, stdio MCP, zero-CLI setup) ✓; durable state across the SDLC (SOS core migrations Phase 0, promotion manifest ADR → Phase 1 dry-run → Phase 3 cutover, Miniapp business data kept separate) ✓; skills-first (catalogue built per phase through governance with fingerprints, pins, activation flips, validators-as-sole-acceptance) ✓.

**Tracker integrity:** work-item IDs in `todo.md` match `plan.md` §16 exactly; owner items (V2P0-13, V2P3-07, V2P4-08) carry exact actions; every checkbox names its evidence file; all boxes NOT RUN by construction; post-MVP items visible and deferred. My three non-blocking notes from the v2.2 review are all incorporated: O1 approval mechanism becomes a Phase 0 spike with a red-team decision gate (with fallback documented), the second-agent smoke lands pre-Phase-4-exit (V2P4-04, contract-untouched-or-both-rerun), and the read/write matrix implements the narrowed journaling correctly (reads write nothing; no chain-of-thought, ever). The baseline's most valuable catch — the O1 gap where the current OS-UID owner check is satisfied by any same-user agent process — is correctly identified as structural new-mechanism work, not tuning.

## Non-blocking notes

1. **D2 is the one judgment call to be aware of:** keeping the legacy dispatch-model MCP tools alive (T2-pinned green) beside the new framework tools, with removal deferred to a post-MVP window, stretches v2.2 §14.4's "no dispatch in MVP" from *no new dispatch work* rather than *delete on day one*. Approved as documented — no flag day is the right engineering call, no Studio path spawns agents either way — but the owner should consciously ratify it in the Phase 0 ADR.
2. **Authority chain completeness:** `prompt.md` and `vision2.2_review.md` sit above this plan but weren't among the reviewed uploads; their operative constraints (locked decisions, O1–O6) are restated in the plan and are consistent with v2.2, so nothing hinges on unseen content — just confirming the frozen mandate is the one v2.2 was reviewed against.
3. **Tracker granularity:** skill-catalogue PR reviews (V2P1-06, V2P2-06) require human review per governance, but no [owner] checkbox itemizes those merge actions, unlike the three itemized owner items. Either itemize them or the items' evidence should name the expected owner action.
4. **Cosmetic:** V2P4-05 says "17 attack classes"; §15's list enumerates ~16 depending on how substitution/replay are bundled. Make the list itself the source of truth for the battery, not the count.

Per its own terms, approving `plan.md` v1 freezes it, brings `todo.md` live, and Phase 0 starts on a fresh branch — with E1 honored (the owner's uncommitted work stays undisturbed).