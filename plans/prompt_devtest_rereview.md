# Independent Re-review — W1 Remediation Verification (P6 round 2)

You are the independent senior security and Go architecture reviewer,
verifying that the P6 v1 findings were correctly remediated. The same
reviewer as round 1 is preferred for continuity; the only hard rule is
that you must not be the implementer of the changes under review.

Read:
- `plans/adv_review_prompt_devtest.md` (round-1 findings W1-P1 through
  W1-P3f — every one below must be re-verdict as CLOSED or OPEN).
- `plans/prompt_devtest.md` (original brief; scope method and boundaries).
- `plans/w1-implementation-plan-v1.md`, `plans/w1-g-matrix-v1.md`,
  `plans/w1-locking-note-v1.md` (design authority for the fixes).
- All remediated code, tests, migrations, and scripts listed below.
- `plans/w1/evidence/` (G15 live runs; a post-fix re-run may land during
  your review — incorporate it if present, else mark live re-proof pending).
- Owner DB batch results only if pasted in-tree; the Neon re-run is
  separately owned and may still be in flight.

## Scope (remediation only — prior verified-sound areas need no re-review
unless a remediation touched them)

1. W1-P1: `scripts/w1/hold-renew.sh` (verified rule: POST 201 AND DELETE
   204-or-404-when-absent AND presence AND non-backwards expiry),
   `scripts/w1_test.go` (409-on-existing stub, stuck-renew exit-1 case).
   Confirm the false-positive cycle from §2/W1-P1 now refuses.
2. W1-P2: `store/migrations/000044_orch_leases_delete.up.sql`/`.down.sql`
   (DELETE grant; 000036–043 untouched), `orch/grant_audit_test.go` (verb→
   grant coverage + studio_app-only grantee check).
3. W1-P3a: `envelope/envelope.go` (duplicate-key walk, 1 MiB cap),
   `envelope/envelope_test.go` (per-envelope dup cases, exact-boundary
   size tests). Also judge: is beyond-draft strictness acceptable here,
   or does it need a contract version?
4. W1-P3b: `orch/orch.go` (`ValidTenantID`, `ErrReservedTenant`,
   `checkTenantID`) + enforcement as the first statement of all 24
   tenant-taking entries; `orch/logic_test.go` reservation table.
   Confirm `AppendSystem` is the sole sanctioned exemption and that no
   entry can reach SQL on a reserved tenant.
5. W1-P3c: `orch/reaper.go` (retention doctrine, positive-window refusal),
   `orch/store_test.go` (genuine backdating instead of the negative-window
   trick). Confirm no production path can pass a destructive window.
6. W1-P3d: `orch/bridge.go` (edge table, atomic predecessor filter,
   retired-terminal, new-identity recommission rule),
   `orch/logic_test.go` (edge table) + `orch/store_test.go` (illegal /
   resurrect / recommission paths). Judge the recommission design.
7. W1-P3e: `store/provision_guard_test.go` (`dbenv` needle + direct-import
   scope note). Confirm the claim now matches the enforcement.
8. W1-P3f: `fly/sprites.go` (in-process qualification + cross-instance
   lease prerequisite on both comments).

Independently verify; do not accept the implementer's report as proof.
Re-run DB-free suites yourself (`go build`/`go vet` to `/tmp`, focused
`go test`, `task w1:check`). Attempt at least one adversarial case per
remediation beyond the added tests (mutate-then-observe is allowed only in
`/tmp` scratch copies — never in the tree).

## Explicit conditions (carry over, verify current state)

- Orch DB suites: still require the owner Neon re-run for execution proof
  (15 tests + reworked reaper/bridge paths). Confirm the DB test code is
  correct by inspection regardless.
- Migration 000044 applies only via owner `task dev:migrate`; confirm the
  up/down pair is sound and ordered correctly.
- G15 live re-proof of the fixed renew scripts may or may not be in-tree;
  verify-against-evidence if present, else record as pending (do not run
  live Sprite operations yourself).
- `store.TestNoProdDbenvImport` still fails identically on pristine HEAD
  (pre-existing, unrelated). Do not misattribute it.

## Operating boundaries

- Read-only review. Do not change source code, tests, documentation, or plans.
- Do not commit, push, migrate, or perform remote operations.
- Do not read, request, expose, or rotate credentials.
- Do not run database tests unless an owner-authorized disposable Neon
  environment is already explicitly available.
- Do not run live Sprite operations (attach/renew/detach); evidence files
  are the only live source.
- Preserve all existing working-tree changes and untracked files.
- No `git reset`, `git restore`, `git clean`, or destructive cleanup.
- All builds must use disposable output paths under `/tmp`; never write a
  binary to the repository root.
- Distinguish code-inspection evidence, executed test evidence, race-tested
  evidence, live verification, skipped, and not-run results.

## Deliverable

Produce a versioned re-review report (user path convention wins, as in round 1):

`plans/adv_review_prompt_devtest_v2.md`

Include:
- Baseline commit and exact working-tree scope reviewed.
- Per finding (W1-P1 through W1-P3f): CLOSED or OPEN, with the evidence
  that justifies the verdict and any residual concern.
- New findings, if the remediation introduced any (same P0–P3 format:
  files, scenario, root cause, invariant, regression test).
- A final verdict: APPROVED, APPROVED WITH CONDITIONS, or CHANGES REQUIRED.
- A precise list of work that remains blocked.

Do not implement fixes. Stop after delivering the report.
