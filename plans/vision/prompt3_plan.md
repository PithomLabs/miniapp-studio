# Implementation plan for `plans/vision/prompt3.md`

**Status:** PLAN ONLY — no implementation until owner approves
this plan. Covers BOTH parts of prompt3: (§1–9) cement the
domain-agnostic principle + audit, and (appendix) fold in the
Mom n Pop A–D north star via a roadmap amendment.
**Not authorized by this plan:** API v3/security
implementation, Mom n Pop class work, SG-1/OD-1/OD-2 work —
those get their own implementation authorizations after the
amendment is approved.

## 0. Pre-verification (done, read-only)

| Fact | Result |
|---|---|
| Next ADR identity | 0017 (0016 latest committed; the deleted 0017 draft never landed, number is clean) |
| AGENTS.md insertion point | §1 "Architectural invariants" — the prominent, agent-facing list |
| Existing skills | 2 only (`studio-agent-worker`, `skills-author`); the intent/planning/scaffolding/implementation/validation skills named in §4.5 do not exist yet |
| MCP discovery channel | `FrameworkGetResponse.Policies` free-form string (`mcp/framework.go:109`); value unpinned by tests and absent from the frozen contract doc — appending a clause is a value change, not a schema change (contract harness re-run still required to prove it) |
| Mom n Pop state | M2 estimator slice only (`miniapps/mom_n_pop/`); no A–D class structure yet |
| Appendix discrepancy | The answer says "the corpus is approved" — actually corpus v1 got CHANGES REQUIRED and v2 is PENDING V2P0-14. The amendment (§4 below) records the true state; nothing proceeds on a false approval |

## 1. Deliverables

1. `docs/adr/0017-domain-agnostic-studio.md` — normative ADR:
   principle, Studio/Miniapp boundary lists (from §2),
   generic-capability nuance, and the A–E decision filter
   (§5) as the lightweight future-work test.
2. Root `AGENTS.md` §1 — one concise invariant bullet
   (proposed text in §5); no other AGENTS.md changes.
3. Doc links — ADR linked from `README.md` architecture
   section + the single most relevant
   `docs/architecture/` doc selected by inspection at
   implementation time (smallest coherent set; no
   duplicate restatement).
4. MCP discovery — domain-agnostic clause appended to the
   `Policies` string; contract harness (7/7) + `mcp`
   suite re-run green to prove no contract break.
5. Skills — one compact rule block added to both existing
   `SKILL.md` files + a standing rule in the
   `skills-author` meta-skill so every future skill
   inherits it; `task vision:skills:lint` green. No new
   skills created.
6. Domain-boundary audit report
   (`plans/evidence/vision/p0-domain-audit-v1.md`) —
   SOS store (000055), Studio core, skills, templates,
   MCP tools, validators inspected; findings classified
   VIOLATION / ACCEPTABLE_FIXTURE / GENERIC_INTEGRATION
   / OPPORTUNITY. Corpus explicitly treated as fixture
   per §6. Genuine VIOLATIONs remediated ONLY if
   docs/config-level or trivially safe + test-covered;
   otherwise filed as classified findings for owner
   decision (no broad refactoring, no destabilizing
   proven code).
7. `plans/vision/roadmap-amendment-01.md` — focused
   amendment preserving frozen `plan2.md` as baseline:
   Phase 0 finish (V2P0-13 + V2P0-14 on true state) →
   API v3/security enforcement first → Mom n Pop A/B →
   SG-1/C → OD-1·OD-2/D → A–D evidence; the 4
   prohibitions (§appendix-4); A/B as first milestone,
   golden corpus retained as generic-intent tests.
   Planning doc only — authorizes no implementation.
8. Tracker sync — progress-log entries in
   `plans/vision/todo.md`; no new tracker.

## 2. Work steps (in order, after GO)

1. Write ADR-0017; add AGENTS.md bullet; add doc links.
2. Append Policies clause; run contract harness + mcp
   suite; record transcript.
3. Update both skills + meta-skill rule; run skill lint;
   record transcript.
4. Run the domain-boundary audit; file report; remediate
   ONLY per §1.6 bounds (stop-and-ask on any code
   change beyond trivially safe).
5. Write `roadmap-amendment-01.md`.
6. Update `todo.md` progress log; file §9 completion
   report as `plans/evidence/vision/p0-prompt3-report-v1.md`.
7. STOP. No commit (prompt §8 forbids without explicit
   authorization — leave changes uncommitted for
   review), no Phase 1, no Mom n Pop code.

## 3. Boundaries

- Frozen `vision2.2.md`, approved `plan2.md`, API v3, T1,
  K1–K8 untouched (additive ADR + references only).
- No new skills, packages, schemas, MCP tools, or
  registries.
- Protected files and all unrelated dirty work preserved.
- Evidence append-only under `plans/evidence/vision/`.

## 4. Open questions (with recommendations)

1. Amendment filename — recommend
   `plans/vision/roadmap-amendment-01.md` (numbered for
   future amendments; plan2 stays the frozen baseline).
2. Audit code-remediation latitude — recommend report +
   docs/config fixes only; any production-code change
   beyond trivially safe stops for owner decision.
3. Proposed normative texts (approval of this plan
   approves these wordings):
   - AGENTS.md bullet: "**Domain-agnostic Studio:**
     Studio owns generic development infrastructure
     only (intent/contracts, API v3/classes, skills,
     capabilities/authorization, lifecycle/isolation,
     validation/evidence/audit, budgets, provider
     mechanisms, deploy). Business entities, rules,
     schemas, workflows, and approvals belong in each
     Miniapp. Never add domain concepts (`Invoice`,
     `PayrollRun`, …) to Studio core; see
     `docs/adr/0017-domain-agnostic-studio.md`. Apply
     its A–E filter before adding any abstraction."
   - Policies clause append: "; Studio is
     domain-agnostic: it governs Miniapp development
     and never models business domains
     (ADR-0017)".
   - Skill rule block: "Domain boundary (ADR-0017):
     implement business entities, rules, and workflows
     in the Miniapp, never in Studio. Use only generic
     Studio capabilities; if a task seems to need a
     Studio-side domain concept, STOP — that is an
     architectural violation, not a missing feature."

End of `prompt3_plan.md` v1.
