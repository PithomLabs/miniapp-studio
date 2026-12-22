# Todo Tracker — Miniapp Studio v0.2.5

- **Baseline:** v0.2.4 tag commit `248f3b6` (preserved, never retagged); corrective source tip `e34174e`
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.5-impl`
- **Branch:** `release/v0.2.5`
- **Plan:** owner directive 2026-12-23 (v0.2.5 corrective release, Option A two-commit release)
- **Evidence:** `plans/evidence/v0-2-5/<work-unit>/`

## Carried to v0.2.6 — security (must fix before production hosts rely on these paths)

These findings are **OPEN, not fixed**, in v0.2.5. They are documented so the
release is honest; the affected paths must not back a production host until
they are closed.

- **R25-01 (security-correctness, Medium): concurrent/duplicate reservation
  settlement.** `runtime/operator/budget.go` refuses a second hold only after
  one hold is already settled, and the check is not serialized per effect;
  two holds for one confirmed effect can be settled concurrently and
  double-count spend, or an older settled hold can permanently leak cap.
  Follow-up: effect-scoped serialization, hold→attempt correlation and a
  void/abandon verb, with red-then-green concurrent tests.
- **R25-02 (security-correctness, Low/Medium): `BindCredentials` can clear the
  minter while keeping credentialed bindings.** `runtime/fx/credential.go`
  replaces the minter with `nil`; `oneProviderTry` then skips the credential
  gate for capabilities still bound as credentialed. Follow-up: refuse, or
  keep the previous minter, when any credentialed binding survives a nil
  minter.

## Owner decisions (binding)

- OV-25-01 Issue v0.2.5; do not retag v0.2.4. Preserve the v0.2.4 tags at `248f3b6`.
- OV-25-02 Release all five modules: `v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`, `sdk/v0.2.5`, `t1/v0.2.5`.
- OV-25-03 Option A: `R` is the verified source/release-content commit; `E` carries evidence, final review, regenerated manifest with `source_commit: R`, and the report addendum. Tag `E`.
- OV-25-04 Local annotated tags authorized after every mandatory gate passes. No push or publication.
- OV-25-05 Hosted acceptance, deployed broker KEK custody and unsupported real Sprite capabilities stay NOT RUN / unavailable.
- OV-25-06 Oz untouched; its pin bump is owner work after publication.

## Phase 0 — Establish clean release base
- [x] Fresh worktree `studio-v0.2.5-impl` under `/home/chaschel/Documents/go/worktrees`, branch `release/v0.2.5` from `e34174e`
- [x] v0.2.4 tags re-verified at `248f3b6`; v0.2.4 worktree untouched

## Phase 1 — Release content (`R`)
- [x] Release identity: `modules.lock` v0.2.5, `frameworkgen` defaults, `framework-contract/v0.2.5.json`
- [x] `docs/release-v0.2.5.md`, README/AGENTS current-release pointers
- [x] Tracker + release report skeleton; AR dispositions referenced
- [x] Commit `R` = `e55f28110c789cfdb0344c1c34013e0e8ceb1f7f`

## Phase 2 — Gates at `R`
- [x] `task framework:check` → exit 0 (`plans/evidence/v0-2-5/final/framework-check-v1.log`; root PG18 325/0/3, runtime PG18 433/0/5, kernel 212/54/7, runtime 118/307/5, t1 217/22)
- [x] `task release:gates:hermetic` → 15/15 PASS (`plans/evidence/v0-2-5/final/release-gates-hermetic-v1.log`)
- [x] `task runtime:test:db` → 433/0/5 exact pins (inside `framework:check`)
- [x] Root PG18 lane → 325 pass / 0 fail / 3 hosted-only skips (inside `framework:check`; proof `plans/evidence/v0-2-5/root-db/`)
- [x] `task release:modules-lock:verify -- --release v0.2.5` → `lock is current`
- [x] Framework manifest check → `framework:manifest OK`
- [x] Module lock verified against an archived `R` tree (not just the working tree)

## Phase 3 — Final independent adversarial review of `R`
- [x] Fresh reviewer on source, call paths, tests and evidence
      → verdict **APPROVED WITH NON-BLOCKING FINDINGS** (R25-01…R25-10);
      full report `plans/v0.2.5/final-adversarial-review.md`
- [x] No release-blocking finding; the AR-01 release-note overclaim and the
      multi-instance checkpoint caveat were corrected in the release record.
      Source-level residuals are carried with explicit dispositions
      (`plans/v0.2.5/release-report.md` §3); no source changed after `R`.

## Phase 4 — Release record (`E`) and tags
- [x] Gate logs, final review and publication handoff under `plans/v0.2.5/`
      and `plans/evidence/v0-2-5/`
- [x] `framework-contract/v0.2.5.json` regenerated with `source_commit: R`
- [x] Manifest + module lock re-verified against the release-record tree
- [x] Five annotated local tags created at the release-record commit
      (`v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`, `sdk/v0.2.5`, `t1/v0.2.5`);
      no push
- [x] Publication handoff for the owner (`plans/v0.2.5/publication-handoff.md`)

## Activity log
- 2026-12-23: v0.2.5 execution opened from `e34174e`; v0.2.4 tags preserved.
- 2026-12-23: `R` = `e55f281` (release content). Gates at `R`: `framework:check`
  exit 0 (root PG18 325/0/3, runtime PG18 433/0/5, manifest v0.2.5),
  `release:gates:hermetic` 15/15, module lock current, manifest check OK.
- 2026-12-23: independent review of `R` = APPROVED WITH NON-BLOCKING FINDINGS;
  dispositions recorded; release note corrected; manifest regenerated at `R`.
- 2026-12-23: release record `E` committed (evidence, final review, manifest
  with `source_commit: R`, release report, publication handoff).
- 2026-12-23: five annotated local tags created at the release record
  (`v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`, `sdk/v0.2.5`, `t1/v0.2.5`);
  nothing pushed. v0.2.4 tags remain at `248f3b6`.
- 2026-12-23: tracker reconciliation (this entry): Phase 1/`R` and the `E`/
  tagging steps recorded; R25-01 and R25-02 carried OPEN to v0.2.6. The local
  v0.2.5 tags are re-pointed to the reconciled record commit.
- 2026-12-23: owner decision: v0.2.4 stays unpublished (internal candidate);
  v0.2.5 is the first public release after v0.2.3. Release notes and handoff
  updated; tags re-pointed to this documentation-only record commit
  (`source_commit: R` unchanged).
