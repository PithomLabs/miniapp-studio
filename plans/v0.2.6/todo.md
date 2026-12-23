# Todo Tracker — Miniapp Studio v0.2.6

- **Baseline:** v0.2.5 tag commit `517bd26` (published)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
- **Branch:** `release/v0.2.6`
- **Evidence:** `plans/evidence/v0-2-6/`

## Owner decisions (binding)

- OV-26-01 Finish v0.2.6 before Oz consumes it; Oz stays on v0.2.5.
- OV-26-02 Do not tag or publish v0.2.6 until the final combined review and entire
  release gate pass.
- OV-26-03 Hosted Fly/Neon acceptance, deployed broker KEK custody and real Sprite
  isolation/fork remain NOT RUN / unavailable.
- OV-26-04 R25-01 and R25-02 remain mandatory safeguards on affected production
  Effect/credential paths.
- OV-26-05 Option A identity: `R` is the verified source/release-content commit;
  `E` carries evidence, the regenerated manifest with `source_commit: R`, and the
  release report; tags point at `E`.

## Phase 0 — Growth Gate implementation and review
- [x] GG-25-1 module-graph release admission (`a17146e`), independent review
      APPROVED WITH NON-BLOCKING FINDINGS, fixes `c67112b`, record `fc4c326`
- [x] GG-25-2 Class A invocation identity (`20af03e`), independent review
      NOT APPROVED → fixes `4a9b12c`/`9f1ccea` → APPROVED, record `bfe8bbe`
- [x] Full framework gate at `9f1ccea`: exit 0 (root PG18 325/0/3, runtime PG18
      440/0/5); hermetic umbrella 15/15

## Phase 1 — Release content (`R`)
- [x] Release identity: `modules.lock` v0.2.6, `frameworkgen` defaults,
      `framework-contract/v0.2.6.json`
- [x] `docs/release-v0.2.6.md`, README/AGENTS current-release pointers
- [x] Tracker created
- [ ] Commit `R`

## Phase 2 — Gates at `R`
- [ ] `task framework:check` (root + runtime PG18, kernel, sdk, t1)
- [ ] `task release:gates:hermetic`
- [ ] `modules-lock:verify --release v0.2.6` (worktree + archived `R` tree)
- [ ] Framework manifest check
- [ ] Migration compatibility: fresh install and v0.2.5 → v0.2.6 (no new schema)

## Phase 3 — Final combined independent adversarial review of `R`
- [ ] GG-25-1 + GG-25-2 together: module-graph admission, identity propagation,
      tenant isolation, authorization boundaries
- [ ] Findings fixed → new `R'` → gates + review repeated
- [ ] Final verdict recorded in `E`

## Phase 4 — Release record (`E`) and tags
- [ ] Gate evidence, final review, manifest regenerated at `R`, release report,
      publication handoff
- [ ] Re-verify manifest + module lock at the tag tree
- [ ] Five annotated local tags at `E` (`v0.2.6`, `kernel/v0.2.6`,
      `runtime/v0.2.6`, `sdk/v0.2.6`, `t1/v0.2.6`); no push

## Activity log
- 2026-12-23: v0.2.6 release preparation opened from `517bd26`; GG-25-1 and
  GG-25-2 implemented and independently reviewed.
