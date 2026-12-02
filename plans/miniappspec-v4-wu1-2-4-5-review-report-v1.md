# Adversarial Review — v4 WU-1, WU-2, WU-4, WU-5 (Report v1)

**Plan:** `plans/miniappspec-v4-acceptance-remediation-plan-v2.md` (v2 draft).
**Mode:** independent, read-only. One new file (this report); no other writes.
Builds/tests used `/tmp` outputs only. No Neon, credentials, or live operations.
**Out of scope (NOT cleared):** WU-3, RV-F2a/RV-F2b, G-F2-1, D6, production v4
consumer authorization. Nothing below implies otherwise.

## 1. Reviewed tree state

- HEAD `8df9d32`, branch `main`. WU delta on top of the v4 six-stage tree:
  - WU-1: `store/provision_guard_test.go` (+61/−1: new test + `vendor` word).
  - WU-2: `tools/v4snapshot_test.go` extended (untracked file; +cross-tenant test).
  - WU-4: `plans/miniapp-studio-ultimate-roadmap-v2.1.md` (new).
  - WU-5: `artifact/secrets.go` + `_test` deleted; `secretspan/secrets.go` +
    `_test` new; `attest/attest.go`, `cmd/studio/appcontract.go`,
    `deploy/bundle.go`, `sandbox/runner.go`, `tools/scrub.go` re-pointed;
    `spec/v4validate.go` + `spec/v4_test.go` extended (untracked files).
- Verified absent: `server/artifact_decide.go` unmodified (WU-3 correctly
  not started); R0/S1, v1 artifacts, D6 paths untouched; no CI/config changes.
- Incidental (not WU): `.agents/memory/.../rv-f2a-clarification.md` exists;
  content is RV-F2a gating only — not reviewed.

## 2. WU-1 — Importer allowlist: VERIFIED

- Allowlist (29 paths, `store/provision_guard_test.go:184-214`) matches my
  independent re-run of the plan §2.2 sweep byte-for-byte (29 files, `diff`
  clean), and matches plan §2.2's pasted list.
- `TestV1ImporterAllowlist` PASS (0.01s), incl. under `-race`.
- False negatives: none — needle is the exact import literal; alias/dot
  imports still contain it; `_test.go` suffix check correctly keeps
  production `server/artifact_testrun.go` (the file the old pipe-filter hid).
- False positives: none observed; a comment containing the full literal
  would fail closed (safe direction).
- Normalization: `filepath.FromSlash` on allowlist vs `filepath.Rel` from
  walk — same form on all platforms.
- Failure output: names each undispositioned file, points at plan §2. Proven
  by a planted importer in a `/tmp` tree copy (real tree untouched): FAIL
  naming `testrun/zz_planted.go`.
- `walkGo` change is exactly the `vendor` word in the `SkipDir` switch
  (single removed line verified); `vendor/` is absent from the tree, so all
  sibling scans are behavior-identical (all other guard tests pass; the one
  failure is the known pre-existing `TestNoProdDbenvImport`, identical
  signature `cmd/studio/configcred.go`).

## 3. WU-2 — Cross-tenant test: VERIFIED (code), NOT PASSING (no DB)

- `TestLoadV4SourceMessagesCrossTenant` (`tools/v4snapshot_test.go:241-285`):
  seeds tenant A + B conversations/messages, asserts A-reading-B yields zero
  rows, positive control asserts A-reading-A yields exactly its row.
- Fixture mapping verified: `toolCredA/B → toolTenantA/B` symmetric bindings
  (`tools/tools_test.go:76-78`); `createConversation` fatals on empty ID;
  `appendMessage` errors fatal; loader errors fatal (never mistaken for zero).
- Non-vacuity: any tenant collapse fails loudly — B-into-A mis-seeding breaks
  the zero-rows assert; A-into-B breaks the positive control; error paths
  `t.Fatal` rather than pass. Name unique repo-wide (no collision).
- Execution: SKIP in this environment (no DB path) — recorded as NOT PASS
  per instructions. AC-2 closure requires the owner-terminal Neon run.
- Evidence limit: with RLS forced, the test proves the zero-rows outcome
  jointly with RLS; predicate-vs-RLS attribution depends on harness role.
  The predicate itself is verified by inspection (simple equality + positive
  control against over-filtering). Not a finding.

## 4. WU-4 — Roadmap v2.1: VERIFIED

- Locked v2 sha256 `2274d503b7c6f8b351a06e060dbcf33e067fc4d1f0a7cf245e6e54a14559953b`
  — matches the required hash exactly; 877 lines / 79114 bytes as recorded.
- v2.1 diff vs v2 is EXACTLY two hunks: line-1 title `v2 → v2.1`, and line-163
  `"schemaVersion": 4,` → `"schemaVersion": "miniappspec/v4",`. Line count
  unchanged (877/877); +17 bytes fully accounted (+2 title, +15 illustration).
  No other content, whitespace, or formatting drift.

## 5. WU-5 — Leaf move + reader refusal: VERIFIED (one P3)

- Move is byte-exact: `secretspan/secrets.go` and `secrets_test.go` bodies
  identical to deleted `artifact/` originals modulo the `package` clause
  (diff-verified). Leaf is stdlib-only (`regexp`; test adds `strings`,
  `testing`) — no local imports, no cycle possible. No re-export shim in
  `artifact/` (zero code references remain; only immutable plans/docs prose
  mentions, correctly left alone).
- All 7 call-site locations across 5 files updated and behavior-identical
  (diffs purely mechanical): `attest.go:85` (span check + explicit
  `postgres://` precedent intact), `bundle.go:77`, `appcontract.go:168`
  (comment path updated), `scrub.go:15,22,28`, `runner.go:332-333`
  (stdout/stderr choke pair). `secretspan` importers = exactly those five
  files plus `spec/v4validate.go` (the new reader use).
- `ParseV4` refuses secret-bearing content on every entry path (file reads
  and in-memory bytes both funnel through it): independent `if` (reported
  alongside other issues, never masked), static message (no content echo),
  existing `ESecret` code as briefed (plan's proposed new code not needed).
- 13 refusal shapes (all table families incl. `ghp`/`gho`/`github_pat`
  separately) each assert refusal WITH `ESecret`; fixtures are structural
  fakes. 6 negative controls validate, including `password=s3kret`
  pinning the documented libpq exclusion and ordinary prose. All green.
- Generator redaction suites intact and green; round-trip/valid fixtures
  unaffected (green); `tools.RedactSecretSpans` API unchanged so the
  generator needed no edit.
- Non-exhaustiveness restated at the reader (`v4validate.go:36-38`):
  pattern detection is not proof of absence. D6/production state unchanged.

## 6. Full-tree verification

- `go build` (main pkgs to `/tmp`), `go vet ./...`, `gofmt`: all clean.
- `go test ./...`: only two failures —
  (a) `TestNoProdDbenvImport`: IDENTICAL pre-existing signature
  (`cmd/studio/configcred.go`), established on pristine HEAD in the v4
  review; the `walkGo` change did not alter it.
  (b) `TestCheckAgentSpawnIdentity` (cmd/gateway, pipe error): ZERO
  dependency path to any WU-touched file; passes in isolation `-count=3`
  and at package level `-count=2`; failed once under full-suite load.
  Classified pre-existing flake, not introduced (root cause inconclusive,
  non-attribution conclusive).
- `-race` on spec/secretspan/store targeted runs: green.
- WU-5 blasts radius confirmed zero: no v4 display/persistence consumer
  exists; D6 still blocks production snapshots.

## 7. Findings

### WU5-GATE (P3) — Six-item consumer gate not recorded at the code boundary

- **Files:** plan §6/§10 (recorded) vs `spec/v4validate.go`,
  `tools/v4snapshot.go` (absent).
- **Violated invariant:** AC-5 "gate checklist recorded as binding."
- **Scenario:** a future consumer author working from code never sees the
  six-item gate (leaf/refusal/tests/redaction/D6/design-review); only
  draft-plan readers do. Process gates still apply, so breakage requires
  review failure too — hence P3, not higher.
- **Root cause:** implementation recorded the gate in plan text only.
- **Regression evidence:** add a comment block restating the six items at
  `ParseV4` (the enforcement point); no test needed (record fix).
- No P0/P1/P2. No other findings. Risks/evidence gaps (RLS attribution,
  libpq/table bounds, gateway flake root cause) are stated above, not findings.

## 8. Verdict

**APPROVED WITH CONDITIONS.**

- WU-1: implementation approved, no condition (guard green + negative-proven).
- WU-4: implementation approved, no condition (bytes exact).
- WU-5: implementation approved; non-blocking condition C1: record the
  six-item consumer gate as a comment at the `ParseV4` boundary (closure:
  comment present; no re-review needed).
- WU-2: BLOCKING condition C2: `TestLoadV4SourceMessagesCrossTenant` must
  explicitly PASS (not SKIP) at the owner-terminal Neon gate per plan §9
  commands. Closure evidence: PASS transcript. No code re-review needed
  unless the test changes.
- Explicitly NOT authorized or cleared: commits, merges, WU-3 code/start
  (awaits RV-F2a), RV-F2b, G-F2-1, D6, production generation, cutover,
  or any live operation.

## 9. Evidence limitations

DB-backed execution unavailable (no authorized Neon path in this session);
WU-2 verified by inspection + SKIP confirmation only. Scratch/forward-clone
rehearsals not re-run. Pristine-HEAD comparison reused the v4-review
archive method only where cited. Report ends here; no fixes implemented.
