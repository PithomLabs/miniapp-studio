# Todo Tracker — Miniapp Studio v0.2.9

- **Baseline:** v0.2.8 tag commit `ed4115f` (published; immutable)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.9-impl`
- **Evidence:** `plans/evidence/v0-2-9/`

## Owner decisions (binding)

- OV-29-01 Close R25-01 and R25-02 with executable red-then-green evidence.
- OV-29-02 Independent adversarial review of both fixes before release.
- OV-29-03 Prepare v0.2.9 `R`/`E` and full gates; **no tags or publication without separate authorization**.
- OV-29-04 Hosted Fly/Neon acceptance, broker KEK custody and real Sprite isolation remain NOT RUN/unproven.
- OV-29-05 v0.2.8 stays immutable; Oz stays on v0.2.8.

## Phase 0 — Safeguard fixes
- [x] R25-01 red reproduced (`settled=2 spent=80`) at the owning component
- [x] R25-01: effect identity + partial unique index, `SettleResultForEffect`,
      operator settle-through-identity, `BudgetVoid`, cap-race evidence
- [x] R25-02: effective-registry minter invariant, validate-before-mutate
- [x] Full broker package `38/0`; full `runtime/fx` PG18 suite passes; hermetic
      allowlist curated (`71` skips)
- [x] Independent adversarial review of both fixes → **APPROVED WITH
      NON-BLOCKING FINDINGS** (`plans/v0.2.9/r25-review.md`); F1 (fx settler
      identity), F6/F7/F8/F10/F11 remediated in `3246fc8`

## Phase 1 — Release content (`R`)
- [x] Identity bump: `modules.lock` v0.2.9, `frameworkgen` defaults,
      `framework-contract/v0.2.9.json`
- [x] `docs/release-v0.2.9.md`
- [x] README/AGENTS pointers
- [x] Commit `R` = `bdcaa01` (superseded runs retained; the legacy-data preflight and upgrade-path test landed after the first acceptance)

## Phase 2 — Gates at `R`
- [x] `task framework:check` → exit 0 (`framework-check-v5.log`)
- [x] `task release:gates:hermetic` → 15/15 PASS (`release-gates-hermetic-v2.log`)
- [x] Module lock and manifest verified at `R` and `E`

## Phase 3 — Release record (`E`)
- [x] Evidence, review record, manifest at `R`, release report, handoff

## Phase 4 — Tags (owner-gated)
- [ ] NOT AUTHORIZED YET

## Activity log
- 2026-12-23: v0.2.9 opened from v0.2.8; R25-01/R25-02 fixed and evidenced.
