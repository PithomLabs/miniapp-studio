# Todo Tracker — Miniapp Studio v0.2.7

- **Baseline:** v0.2.6 tag commit `925c753` (published; immutable)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
  (branch `release/v0.2.6`, carrying post-v0.2.6 work)
- **Evidence:** `plans/evidence/v0-2-7/`

## Owner decisions (binding)

- OV-27-01 Prepare v0.2.7; keep v0.2.6 published and immutable.
- OV-27-02 `sdk.Spec.RequiredStrength` is approved: exact token, carried into
  `Registration`, enforced by the executor before the handler, denied through
  the authorization-refusal path, no ordering inferred, supplements grants.
- OV-27-03 No local tags or publication of v0.2.7 without separate owner
  authorization.
- OV-27-04 R25-01/R25-02 remain mandatory safeguards; hosted acceptance,
  broker KEK custody and real Sprite fork/isolation remain NOT RUN/unavailable.

## Phase 0 — GG-25-3
- [x] Assurance context (`37e7926`): Kind/Strength on InvocationIdentity,
      ingress v2 resolver, internal carrier, execa projection
- [x] Declared strength enforcement (`6101e0e`): `Spec.RequiredStrength` →
      `Registration`, `checkOp` registry authority, `requireStrength`
- [x] SDK/runtime export goldens regenerated deliberately
- [x] Gates: sdk suite, runtime hermetic `119/313/5`, runtime PG18 `440/0/5`,
      `dev:check`, `policy:check`
- [x] Independent adversarial review of GG-25-3 → APPROVED WITH
      NON-BLOCKING FINDINGS (`plans/v0.2.7/gg-25-3-review.md`); F1/F3/F4/F5/
      F7/F8 remediated, F2 records corrected, F6 amended (owner-approved: required_strength in the canonical contract + frozen §3.1) and independently verified

## Phase 1 — Release content (`R`)
- [ ] Identity bump: `modules.lock` v0.2.7, `frameworkgen` defaults,
      `framework-contract/v0.2.7.json`
- [ ] `docs/release-v0.2.7.md`, README/AGENTS pointers
- [x] Commit `R` = `526dee0` (successive runs were superseded as the stale lock, the F6 amendment, its verification findings and the frozen-diff approval were closed)

## Phase 2 — Gates at `R`
- [x] `task framework:check` → exit 0 (`framework-check-v5.log`)
- [x] `task release:gates:hermetic` → 15/15 PASS (`release-gates-hermetic-v4.log`)
- [x] Module lock + manifest (worktree and archived `R` tree)
- [x] Migration compatibility (no migration change since v0.2.6)
- [x] Frozen-diff owner-approved v3 amendment recorded in
      `scripts/release/frozen-allow.txt`

## Phase 3 — Release record (`E`)
- [x] Gate evidence, final review, manifest regenerated at `R`, release report,
      publication handoff

## Phase 4 — Tags (owner-gated)
- [ ] NOT AUTHORIZED YET: five local v0.2.7 tags require separate owner
      authorization; no push

## Activity log
- 2026-12-23: v0.2.7 preparation opened after v0.2.6 publication; GG-25-3
  implemented and reviewed.
