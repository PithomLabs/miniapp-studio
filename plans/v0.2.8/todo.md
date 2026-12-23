# Todo Tracker — Miniapp Studio v0.2.8

- **Baseline:** v0.2.7 tag commit `428e7f3` (published; immutable).
  v0.2.7's verified source commit was `526dee0`.
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
  (branch `release/v0.2.6`, carrying post-v0.2.7 work)
- **Evidence:** `plans/evidence/v0-2-8/`

## Owner decisions (binding)

- OV-28-01 Prepare the v0.2.8 release candidate; preserve v0.2.7 immutability
  and backward compatibility.
- OV-28-02 **Stop after `E`**: no local or remote v0.2.8 tags, no GitHub
  Release, no publication without separate owner authorization.
- OV-28-03 Option A identity: `R` is the verified source commit; `E` carries the
  evidence, the final review, and the manifest regenerated with
  `source_commit: R`.
- OV-28-04 R25-01/R25-02 remain mandatory safeguards; hosted Fly/Neon
  acceptance, broker KEK custody and real Sprite fork/isolation remain NOT RUN
  or unverified.
- OV-28-05 The independent reviewer must inspect the complete GG-25-4/F1
  transaction and durable-receipt design, not only documentation. Source
  changes after `R` require affected gates and review to be repeated.

## Phase 0 — GG-25-4
- [x] Domain authorization seam (`5c73d3d`) and review fixes (`5163674`)
- [x] `EvaluateTx` + durable refusal receipts (`41043b9`), test-role RLS fix
      (`300fef0`), refusal provenance (`cc9703f`), doc cleanup (`466a2f8`)
- [x] Independent reviews: APPROVED WITH NON-BLOCKING FINDINGS (final)

## Phase 1 — Release content (`R`)
- [x] Migration delta independently verified: no migration file changed since
      v0.2.7
- [x] Identity bump: `modules.lock` v0.2.8, `frameworkgen` defaults,
      `framework-contract/v0.2.8.json`
- [x] `docs/release-v0.2.8.md`, README/AGENTS pointers
- [x] Commit `R`

## Phase 2 — Gates at `R`
- [x] `task framework:check` → exit 0 (`framework-check-v3.log`; root PG18 325/0/3,
      runtime PG18 442/0/5)
- [x] `task release:gates:hermetic` → 15/15 PASS (`release-gates-hermetic-v2.log`)
- [x] `modules-lock:verify --release v0.2.8` (worktree and archived `R` tree)
- [x] Framework manifest check
- [x] Migration compatibility re-checked at `R` (no migration file differs from v0.2.7)

## Phase 3 — Final independent release review of `R`
- [x] Complete GG-25-4/F1 transaction and durable-receipt design
- [x] Findings fixed → new `R'` → affected gates and review repeated
      (`1e5dfbc` NOT APPROVED → `c7aff3e` → `c219d96`)
- [x] Final verdict: **APPROVED WITH NON-BLOCKING FINDINGS** at `c219d96`
      (`plans/v0.2.8/final-review.md`)

## Phase 4 — Release record (`E`) and STOP
- [x] Gate evidence, final review, manifest regenerated at `R`, release report,
      residual-risk section
- [x] STOP: no tags, no publication (OV-28-02)

## Activity log
- 2026-12-23: v0.2.8 preparation opened from published v0.2.7; GG-25-4 complete
  and independently approved.
