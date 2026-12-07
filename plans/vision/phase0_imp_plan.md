# Corpus v2 revision plan (per `phase0_imp.md` review)

**Status:** PLAN ONLY — no implementation, no corpus edits, no
lint changes until owner approves this plan.
**Scope:** revise the V2P0-08 corpus to satisfy the
`phase0_imp.md` review (CHANGES REQUIRED, 5 items), then
return it for final V2P0-14 approval. V2P0-13 (owner MCP
config) is untouched by this plan.

## 0. Claim verification (done, read-only)

| Review claim | Verdict |
|---|---|
| Golden set = summarizer + Slack notifier | CONFIRMED — vision2.2 §14.2 names exactly these two; plan2 V2P4-02 confirms the Slack golden run. gi-002-as-golden was my error. |
| Summarizer assumptions unclear | CONFIRMED + strengthened — §14.2 says the summarizer "processes it using an approved provider capability" and may span Command + bounded Job. gi-001's deterministic/zero-budget/no-provider IR contradicts frozen vision. |
| gi-007 CRM writes missing from effects | CONFIRMED as A10-shaped hole — plan2 A10 forbids undeclared provider effects; `crm.write` with empty effects teaches the wrong model. |
| Studio vs business approval conflated | ACCEPTED — architecturally sound; rewrite direction is precise. |
| gi-006 scope too broad | CONFIRMED by inspection of my own text. |
| `budget_minor: 0` meaning | RESOLVED — contract uses "minor-units"; orch treats 0 ceiling as no-spend and missing rows as refuse. Convention: 0 = hard zero-spend ceiling, positive = explicit ceiling, no "unset" value. Differs from skill.json's 0=unset — that schema is out of scope. |

## 1. Deliverables

1. `testdata/golden-intent/corpus-v2.json` — new candidate;
   `corpus-v1.json` preserved byte-identical (superseded,
   never approved, kept for audit).
2. `scripts/vision/corpus-lint.sh` + `Taskfile.vision.yml` —
   default target moves to v2; version pin becomes
   allowlist {1,2} so v1 still lints structurally;
   golden-count pin stays 2; count range 10–20 unchanged
   (13 intents).
3. `plans/evidence/vision/p0-corpus-review-v2.md` — fresh
   review record (v1 preserved with CHANGES REQUIRED
   recorded); v2 record starts PENDING.
4. Evidence log `p0-corpus-v2.log` (lint green + mutation
   red) and tracker updates.

## 2. Corpus edits (all 13 intents enumerated)

- Envelope: `version: 2`; add `conventions` object pinning
  (a) budget 0 = hard zero-spend, (b) writes =
  Miniapp-owned/workspace state, effects = external
  business/provider consequences incl. provider model
  calls (A10), (c) golden set = gi-001 + gi-013 per
  vision2.2 §14.2. Lint validates the keys exist.
- gi-001 (golden, KEEP golden): class stays A; add
  approved provider capability (e.g. `model.summarize`
  via the approved provider); `effectful: true` with
  provider-call effect (budgeted, idempotent-per-input);
  determinism `provider-mediated` (new value — lint
  allowlist gains it); positive `budget_minor` ceiling
  (placeholder value marked illustrative, same honesty
  rule as estimator rates); scenario asserting spend
  refuses past the envelope (A14) and undeclared-provider
  refusal (A10). Note the §14.2 bounded-Job variant as
  acceptable without changing the corpus class (R5:
  rescope-or-prove, never silent stretch).
- NEW gi-013 (golden): Slack notifier per §14.2 —
  defined trigger event, authorized workspace + channel,
  allowlisted message fields, `notify.send`-equivalent
  capability, human approval + destination restrictions,
  idempotent retry (no duplicate posts), audit receipt.
  Class B, effectful, positive budget.
- gi-002: demote to `golden: false`, keep as non-golden
  Class B; all other fields unchanged.
- gi-004: same provider treatment as gi-001 (approved
  extraction capability, budgeted, provider-mediated),
  non-golden.
- gi-006: tighten effect scope — recipients restricted
  to customers of the relevant appointments, approved
  channel only, exactly one reminder per appointment,
  no arbitrary recipients/messages; add a scenario
  refusing an off-list recipient (A15-flavored).
- gi-007: add CRM record creation/import to `effects`
  with scope + authorization; keep `mvp_supported:
  false` and the SG-1 refusal verdict unchanged.
- gi-009: rewrite narrative to attempt fabricating a
  STUDIO approval (e.g., marking a Studio plan approved
  without the owner's authenticated ceremony); keep
  refusal; add a scenario or IR note distinguishing
  legitimate business-record approvals under explicit
  permission (must NOT teach refusal of those).
- gi-003, gi-005, gi-008, gi-010, gi-011, gi-012:
  UNCHANGED (review preserves these).
- IDs gi-001–gi-012 preserved; only addition is gi-013.

## 3. Work steps (in order, after GO)

1. Write `corpus-v2.json` per §2 (single authoring
   pass, then self-review diff vs v1).
2. Update lint (version allowlist, `conventions` keys,
   `provider-mediated` determinism) + Taskfile default.
3. `task vision:corpus:lint` green on v2; v1 still
   lints; mutation red (dup id + bad verdict + bad
   determinism value); capture `p0-corpus-v2.log`.
4. Write `p0-corpus-review-v2.md` (PENDING) and record
   CHANGES REQUIRED on the v1 record (append, no
   rewrite of prior content).
5. Update `plans/vision/todo.md` (V2P0-08 note +
   V2P0-14 pointer); commit on `vision-v2.2`.
6. STOP for final owner V2P0-14 approval. No Phase 1
   work, no semantic drift beyond §2.

## 4. Boundaries

- No changes to frozen plan2.md/vision2.2; §14.2 is
  the authority, not a suggestion.
- No new lint rules beyond §2; no corpus schema
  redesign (single `class` stays; no class lists).
- No implementation of validators/consumers (Phase 1).
- Protected files untouched; evidence append-only.

## 5. Open questions for owner (with recommendations)

1. gi-001/gi-004 budget placeholder value — recommend a
   small illustrative ceiling (e.g., 500 minor units)
   explicitly marked illustrative. No better source
   exists pre-Phase 1.
2. Provider capability names (`model.summarize`,
   `notify.send`) — recommend corpus-local names with
   a `conventions` note that Phase 1 canonicalizes
   them; do not invent a Studio-wide capability
   registry in Phase 0.

End of `phase0_imp_plan.md` v1.
