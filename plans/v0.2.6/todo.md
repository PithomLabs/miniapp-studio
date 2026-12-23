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
- [x] Commit `R` = `16bd59281b67f979dbacb2008ab0f5e8fc59db62`

## Phase 2 — Gates at `R`
- [x] `task framework:check` → exit 0 (`framework-check-v6.log`; root PG18 325/0/3, runtime PG18 440/0/5, kernel 212/54/7, sdk 33, runtime 119/313/5, t1 217/22/0)
- [x] `task release:gates:hermetic` → 15/15 PASS (`release-gates-hermetic-v2.log`)
- [x] `modules-lock:verify --release v0.2.6` → `lock is current`
- [x] Framework manifest check → OK
- [x] Migration compatibility → no migration file changed since v0.2.5; fresh PG18 template at broker v4/framework v6 passes

## Phase 3 — Final combined independent adversarial review of `R`
- [x] GG-25-1 + GG-25-2 together: module-graph admission, identity propagation,
      tenant isolation, authorization boundaries
- [x] Verdict **APPROVED WITH NON-BLOCKING FINDINGS** (F1…F11); no release blocker
- [x] Record-level findings closed in `E`; source-level follow-ups carried (see release report §4)

## Phase 4 — Release record (`E`) and tags
- [x] Gate evidence, final review, manifest regenerated at `R`, release report,
      publication handoff
- [x] Manifest + module lock re-verified against the tag tree
- [x] Five annotated local tags at `E` (`v0.2.6`, `kernel/v0.2.6`,
      `runtime/v0.2.6`, `sdk/v0.2.6`, `t1/v0.2.6`); no push

## Activity log
- 2026-12-23: v0.2.6 release preparation opened from `517bd26`; GG-25-1 and
  GG-25-2 implemented and independently reviewed.
- 2026-12-23: `R` = `16bd592` (release content). Full framework gate exit 0,
  hermetic umbrella 15/15, module lock and manifest current.
- 2026-12-23: final combined independent review = APPROVED WITH NON-BLOCKING
  FINDINGS; record items closed in `E`.
- 2026-12-23: `E` committed with evidence, final review, manifest at `R`, and
  the release report; five local v0.2.6 tags created. No push.
