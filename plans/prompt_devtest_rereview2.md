# Independent Reviewer Confirmation — W1 Round-2 Follow-ups (P6 round 3)

You are the independent senior security and Go architecture reviewer,
confirming closure of the two findings left open by round 2. The same
reviewer as rounds 1–2 is preferred for continuity; the only hard rule
is that you must not be the implementer of the changes under review.

Read:
- `plans/adv_review_prompt_devtest_v2.md` (round-2 verdict: APPROVED WITH
  CONDITIONS; the two blocking items below are its conditions).
- `plans/devtest3.log` (owner Neon re-run: fully green; resume tests,
  twins, and `version=44` all evidenced — verify the claims below
  against it, do not take them on faith).
- `plans/w1/evidence/hold-*-20261201T2230*.json` (G15 live re-proof with
  the fixed scripts — confirm the closure table, do not re-run live ops).

## Scope (two fixes only — everything else stays under prior verdicts)

1. **P3b-miss closure — `CheckCredential` reservation** (`orch/revoke.go`,
   `orch/logic_test.go`): `checkTenantID` as the first statement, so the
   reserved marker refuses before any source consult. Confirm: (a) the
   check precedes all logic including the source call; (b) the ordering
   test (erroring source + reserved tenant → `ErrReservedTenant`) proves
   it; (c) valid-tenant behavior is unchanged (existing tests green);
   (d) with this hunk, every tenant-taking orch entry enforces the
   reservation with `AppendSystem` as the sole documented exemption.
2. **Sub-second truncation fix** (`orch/orch.go` new `intervalSeconds`,
   `orch/outbox.go` claim TTL, `orch/reaper.go` ×4 windows,
   `orch/logic_test.go` conversion table): `float64(d)/float64(time.Second)`
   replaces truncating integer division, so a 500ms window renders 0.5,
   never 0. Confirm: (a) no `int64(*/time.Second)` conversions remain in
   orch production code; (b) the unit table pins sub-second, zero, hour,
   and negative cases; (c) reaper window validation still refuses
   non-positive durations (unchanged behavior); (d) `leases.go` needs no
   change (integer-seconds API, `float64(ttlSecs)` is exact).

Independently verify; do not accept the implementer's report as proof.
Re-run DB-free suites yourself (`go build`/`go vet` to `/tmp`, focused
`go test`, `gofmt` check). Attempt at least one adversarial case per fix
in `/tmp` scratch copies — never in the tree.

## Explicit conditions (verify current state, do not re-litigate)

- Orch DB suites green on Neon per devtest3.log (resume pair, twins with
  names visible, 15/15 orch, `version=44` applied). Confirm by reading
  the log, not by re-running Neon yourself.
- G15 live re-proof evidence (attach/status/renew×2/detach, strict verified
  computation) present and internally consistent.
- `store.TestNoProdDbenvImport` still fails identically on pristine HEAD
  (pre-existing, unrelated). Do not misattribute it.
- Process note from round 2 (mid-review tree growth, concurrent peer run):
  re-snapshot scope at start via `git status`; treat this brief's file
  list as advisory and report any drift found.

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

Produce a versioned confirmation report (user path convention wins, as in
prior rounds):

`plans/adv_review_prompt_devtest_v3.md`

Include:
- Baseline commit and exact working-tree scope reviewed.
- Per fix: CLOSED or OPEN, with the evidence justifying the verdict.
- New findings, if any (same P0–P3 format: files, scenario, root cause,
  invariant, regression test).
- A final verdict: APPROVED, APPROVED WITH CONDITIONS, or CHANGES REQUIRED.
- If APPROVED (or CONDITIONS with none blocking): an explicit statement
  that P6 review requirements are satisfied and the P7 final report may
  proceed. If anything still blocks, name it precisely instead.

Do not implement fixes. Stop after delivering the report.
