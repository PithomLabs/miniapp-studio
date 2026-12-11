## Deepseek

**Approval — no structural blockers.**

The two documents are internally consistent and mutually reinforcing. The charter defines a coherent target architecture (framework-only, exactly two numbered app roles, Fly-only compute, Neon-only deployed PostgreSQL, Docker PG18+PG19 local, Dapr-inspired primitives, Twelve-Factor contracts, Fly Connectors in scope, Rust-inspired enforcement with honest `typed`/`detected`/`bounded` guarantee classes). The prompt translates that into an executable planning task with correct precedence rules, evidence labeling, Phase 0 repository verification before any claim, sequential gates G0–G6, EX-01..EX-13 policy registry, LC-1..LC-10 lifecycle coverage, and a completion report with a three-state verdict.

**What the documents get right that prior versions missed:**

- **Fly Connectors are explicitly in scope** (§8.1, §10 of both). The prior gap — "Connectors not named as approved mechanism" — is closed.
- **"AI agents deploy to Sprites, not Machines" is enforced as EX-08 with negative tests** (§9.1, §13). The prior gap — "implied but not codified" — is closed.
- **Rolling updates are covered as LC-6** (§11.1, §12), including in-flight work, drain ordering, schema/workflow/config/policy compatibility, and rollback.
- **Role 1 removal is explicit and consistent** (§1, §2.2 of both). The old control-plane/Builder/Agent Gateway model is inventoried for `REMOVE`/`REPLACE`/`RETAIN`/`OWNER-DECISION` rather than silently preserved.
- **Coding agents are explicitly not Role 2a** (§2.4, §3.1). The category error the earlier discussion warned about is prevented by charter text.
- **Fly Managed Postgres is prohibited by name** (§4.5, §3.4), removing the ambiguity that would have invited a fallback.
- **PG18 and PG19 are both mandatory local lanes** with a common container lifecycle contract (§4.6, §14), matching the repo's `AGENTS_CONTAINER.md`.
- **The policy registry is one versioned source consumed by admission and Skill generation** (§9.3, §13), preventing the drift failure mode where agents follow a Skill that admission doesn't enforce.

**Non-blocking notes (not blockers, but worth a one-line clarification when the plan is written):**

1. **§13's wording "Retain EX-01 through EX-12 from the existing roadmap" is loose.** The prior roadmap only defined EX-01 through EX-07. The prompt itself defines EX-01 through EX-13 inline, so the planning agent has all definitions — but the phrase should read "Define EX-01 through EX-13 as follows" rather than "retain," to avoid a planning agent searching for EX-08..EX-12 in documents that don't contain them.

2. **PG19 availability should be confirmed in Phase 0.** The date is December 2026, so PG19 should be released; the prompt §14 already requires verifying current minor versions and image digests. No action needed beyond what's already specified, but if PG19 turns out to be unavailable, this becomes a MUST-v0.2.0 blocker rather than a SHOULD.

3. **The P4 ruling preserved in §3.3 is from a document that predates the charter's Role 1 removal.** Preserving it is the owner's call and the prompt explicitly does so, but the planning agent should note the tension and confirm P4 remains a Role 2b-only application workstream after the framework's scope change. This is a note, not a change.

4. **"At most three ADRs"** is the right guard, but the prompt should tell the agent to explicitly justify why each ADR is necessary (which it does) and to prefer inline decision-register entries when an ADR isn't strictly required. The current wording is adequate; a one-line clarification would sharpen it.

None of these are structural. **The prompt is ready to hand to a coding agent.**


## Z

# Adversarial review — `charter-v0.2.0.md` + `prompt4.md`

## Verdict: **Approval** — no structural blockers

This is a deliberate owner-directed pivot: Studio goes from "hosted platform governing execution" (roadmap3/prompt lineage) to a **framework-only Go library + toolchain**, with the Role 1 control plane removed, exactly two application runtime roles (2a bounded conversational agent on a dedicated persistent Sprite; 2b deterministic durable Core on a Machine + Neon), external coding agents no longer hosted, and Fly Managed Postgres explicitly prohibited. The pivot is coherent, and the pair of documents is consistent with each other and correctly supersedes the prior lineage.

## What I checked, adversarially

**Cross-file consistency (charter ↔ prompt4).** I traced every normative element and found no divergence: the role/target matrix (charter §4.1/§4.4 = prompt4 §9.1), the ten-stage LC table (charter §11 = prompt4 §12, identical stage list), the policy set (charter §9.3: EX-01…EX-12 retained + EX-13 added = prompt4 §13's full list, with definitions matching the EX-08–EX-12 semantics established in prompt_v2), the Distance placement map (charter §3.4 = prompt4 §3.3, including the P4 ruling and `distance/core/runtime/v1/` contract-purity check), the PG18+PG19 dual-lane requirement and `AGENTS_CONTAINER.md` contract (charter §4.6/§14 = prompt4 §3.5/§14), Connectors-where-supported hedging (charter §8.1 = prompt4 §10), and tracker discipline (charter §14 = prompt4 §14.1). Gates G0–G6 are sequential and match charter §13's release checklist.

**Supersession handling.** The riskiest part of any pivot is silent carryover of the old model. Both documents confront it head-on: prompt4 §2.1–2.2 explicitly kills the Role 1/control-plane reading, §4 contains a finding-by-finding reconciliation table that **retains** the valid lifecycle/Connectors/egress findings from the prior review while **rewriting** the "agents run on Sprites" framing and **rejecting** the Builder/Gateway orchestration model, and plan section 21 mandates a documentation-migration proposal. Nothing forces the plan to preserve obsolete scope by precedence inertia.

**Internal contradictions.** None found. The two subtle tensions I hunted for are both explicitly resolved in the documents themselves:
- *Remove Agent Gateway vs. Role 2a needing dispatch/callback machinery* — charter §2.2 and prompt4 §3.1/§6.1 require prove-no-framework-or-2a/2b-use before removing any supervision, Effect, secret, or lifecycle primitive. The disposition process covers it.
- *Persistent Role 2a Sprite vs. roadmap3's "Sprites are for bounded tasks"* — charter §3.1/§4.2 keep Role 2a per-turn stateless with durable dispatch authority remaining in Role 2b on the Machine, which is still roadmap3's architecture (Machine dispatches to Sprite); the persistent-vs-one-shot Sprite distinction is made a named contract, not hand-waved.
- *Precedence ambiguity I flagged in the prompt.md review* ("repo beats roadmap?") — prompt4 §2.1 now states it exactly right: current repo behavior is current-state truth; the charter is target-state authority.

**Factual grounding.** The Connectors language matches what I verified live earlier: Connectors are a Sprites-oriented credential broker (per-call attachment, raw token never lands in the VM, auto-refresh, default-deny path scoping), and **revocation is undocumented** — both documents now demand verification of exactly that ("Do not assume a Sprite-supported Connector is usable by a Machine or vice versa"; "If a provider primitive lacks expiry/revocation… record the gap and disable or broker the unsafe path"). That is precisely the fail-closed posture the verified reality requires. No invented provider claims detected.

## Non-blocking findings

1. **Four named inputs are absent from this workspace** — `AGENTS(20261210-121141).md`, `AGENTS_ROLE_BOUNDARIES(1).md`, `prompt3_review.md`, and `roadmap3_consolidated.md`. Prompt4 degrades correctly (reference-provided labels, "when present" reading rule), but the Distance placement map and P4 ruling derive from the downstream attachments — attach them at dispatch, or expect those rows to be labeled not-independently-verified.
2. **Gateway disposition is the highest-risk work unit.** The existing `gateway/` package (supervisor, outbox, deliver, recover — all real files I verified earlier) sits exactly on the REMOVE/RETAIN fault line. The prove-use-first rule is present, but I'd expect the plan to spend disproportionate care there; the one failure mode to watch is classifying supervision primitives as Builder-scoped when Role 2a dispatch actually needs them.
3. **Expect Connectors to come back Machine-negative.** Verification to date shows a Sprite-centric surface. Role 2b's credential path will likely resolve to grants/broker/secrets rather than Fly Connectors — the documents allow this outcome, but the plan's G2 should treat "Connectors don't cover Machines" as the expected result, not a failed hypothesis.
4. **Role numbering is deliberately 2a/2b with no Role 1.** Reasonable (avoids renumbering downstream references), but the doc-migration proposal should add a one-line naming note so nobody "helpfully" reintroduces a 1a/1b scheme.
5. **Deployment-executor question is thin.** Charter §4.4/§4.7 and prompt4 §10 cover binding and Fly-token scope, but one explicit design question — *which component executes deploy, under which credential principal, in which environment* — would close the loop fully. Minor; §9.1 and the credential matrix mostly imply the answer.
6. **Scale of the ask.** 24 plan sections, 7 gates, 13 policies, 10 LC stages, 16 test families, a 17-item completion report — heavier than prompt_v2, same single-agent risk. The escape valves (evidence labels, blocker status, at-most-three ADRs, "no bare TBD") prevent silent failure; audit the decision register rather than trusting the completion summary.

## Why approval

The pivot is internally consistent, cross-consistent, and honest about its own uncertainty (guarantee classes `typed`/`detected`/`bounded`, "accepted after policy checks, never proven safe", provider gaps recorded not assumed). Every prior review finding — precedence ambiguity, Connectors revocation, lifecycle coverage, target binding, decommission proof — is either incorporated or explicitly superseded with rationale. Both documents handle absent inputs fail-closed. Nothing here is unimplementable or self-contradictory; findings 1–6 are dispatch-time prerequisites and watch-items, not blockers.