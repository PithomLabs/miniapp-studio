# Review Confirmation — W1 Round-2 Follow-ups (P6 round 3) — Report v1

**Round-2 report:** `plans/adv_review_prompt_devtest_v2.md` (APPROVED WITH
CONDITIONS). **Brief:** `plans/prompt_devtest_rereview2.md`. Mode:
independent, read-only; builds/tests to `/tmp` only. No fixes implemented.

## 1. Baseline and scope reviewed

- HEAD `8df9d32` (`main`). Tracked diff UNCHANGED since round 2 (43 files,
  +451/−969, identical totals). Fix delta lives in untracked `orch/`:
  `revoke.go`, `orch.go`, `outbox.go`, `reaper.go`, `logic_test.go` —
  all five epoch-verified as landing ~80s after the v2 report and ~56 min
  before this brief. Stable across this review (re-checked at end).
- Also new since round 2: completed `plans/devtest3.log`,
  `plans/w1/evidence/hold-*-20261201T2230*.json` (5 files), this brief.
- Drift audit: brief file list is EXACT (no more, no fewer). No live
  writers observed; the round-1/2 concurrent-edit pattern did not recur.
- Out of scope and NOT cleared: WU-3, RV-F2a/RV-F2b, G-F2-1, D6,
  production v4 consumers/authorization. Unchanged.

## 2. Fix verdicts

### P3b-miss (CheckCredential reservation): CLOSED

- `checkTenantID` is the first statement (`orch/revoke.go:18-20`),
  before the source consult. Ordering test uses an erroring source +
  reserved tenant and asserts `ErrReservedTenant` (not the source error),
  proving precedence; existing valid-tenant sub-cases intact and green.
- With this hunk, every tenant-taking orch entry enforces the reservation
  (26 direct sites + transitive `CheckFrozen`), `AppendSystem` the sole
  documented exemption. `Done`/`Fail` remain id-only by signature (RLS-
  scoped; pre-existing design, unchanged).
- Adversarial proof (`/tmp` copy): spy source records ZERO consults on
  reserved tenant; panicking source never reached — both PASS.
- Form note: coverage landed as an ordering sub-case in
  `TestCheckCredential` rather than reservation-table rows as my C1
  suggested. Accepted on substance (equivalent property, better home);
  a `CheckFrozen` table row remains an unrequired nit.

### Sub-second truncation (intervalSeconds): CLOSED

- `intervalSeconds` (`orch/orch.go:54-56`: `float64(d)/float64(time.Second)`)
  replaces all truncating conversions: outbox claim TTL + reaper ×4
  verified by grep; no `int64(*/time.Second)` remains in orch production
  code. `leases.go` correctly untouched (integer-seconds API, exact).
- Conversion table pins 500ms→0.5, hour, zero, negative — green, exact
  float equality, deterministic.
- Reaper window validation still refuses non-positive durations (unchanged,
  green); backdating DB test shape unchanged.
- Adversarial proof (`/tmp`): 1ns→1e-9, −500ms→−0.5, maxDuration finite —
  all PASS.
- Residual note (not a finding): `Claim` still lacks sign validation
  (negative TTL mass-reclaims); helper comment says "callers validate
  sign". No callers exist. Carried as follow-up for first scheduler.

## 3. New findings

None. No P0–P3 raised. (Round-2 nits — P3a header list/drift-pin,
`CheckFrozen` table row, `Claim` sign check — remain open as recorded
follow-ups, all non-blocking with no callers.)

## 4. Carried conditions (re-verified current)

- **devtest3.log fully green**, read end-to-end (1009 lines): zero FAIL/
  SKIP; run completes (`ok orch 249s`). Resume suite incl. previously-
  timing-out canary PASS (64s); orch **15/15** PASS by name (incl.
  reworked reaper-backdating + bridge edge/recommission paths);
  `version=44` applied (dirty/run/clean, all ok); `TestCrossTenant-
  ReferenceRejected`, v4 `TestSpecSaveGet` + `TestSpecSaveRefusesV4`,
  and `TestLoadV4SourceMessagesCrossTenant` PASS with names visible.
  Batch-behavior note: sub-second fixes postdate-or-coincide the run,
  but all DB windows are whole-second (identical values either way);
  fractional behavior is covered DB-free. "Twins" reading: the v4 spec
  twins are evidenced; the server auth twins
  (`TestLoginIgnoresQueryToken`, `TestConnectorIgnoresQueryCredential`)
  are NOT in this batch's `-run` pattern (count 0) — that separate
  v4-track gate stays open and is unaffected by W1.
- **G15 re-proof set** (223021 attach → 223023 status → 223026 renew →
  223027 status → 223029 detach): internally perfect — 30m default,
  del-204 + post-201 renew with true +5s advance correctly
  `verified_renewed` under the fixed rule, clean detach. "Renew×2"
  spans generations (211545 pre-fix + 223026 post-fix, both genuine).
  Live refusal leg remains stub-covered by design (no safe live
  fault-injection); accepted per plan evidence model.
- **`TestNoProdDbenvImport`**: still fails identically (same offender
  `cmd/studio/configcred.go`). Pre-existing, unrelated, unchanged.
- **Executed here:** focused orch suites + new tests green; `go vet
  ./...`-scoped clean; `gofmt` clean; `/tmp` builds clean; `-race`
  on new tests green; full DB suites SKIP offline as designed (no Neon
  path in this session; no DB test executed here).

## 5. Verdict

**APPROVED.** No blocking conditions remain from the P6 W1 review
sequence. Non-blocking follow-ups ride with rationale: round-2 nits
(P3a header list + drift-pin test, `CheckFrozen` table row), `Claim`
sign validation, server auth twins (v4 track, separate gate), and the
pre-existing dbenv test + server-suite slowness items.

**P6 review requirements are satisfied and the P7 final report may
proceed.** No P6 item blocks it. Not authorized by this verdict:
commits, merges, WU-3, production operations, cutover, D6, or any live
operation beyond the already-owned Neon/renew procedures.
