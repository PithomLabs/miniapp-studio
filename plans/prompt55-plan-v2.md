# Prompt55 Plan v2 — MiniappSpec v4 Acceptance-Closure Planning (P0–P7)

**Version:** v2 (this file: `plans/prompt55-plan-v2.md`).
**Status:** draft for architect review.
**Prior:** `plans/prompt55_plan.md` (v1) — preserved byte-identical, sha256
`da529cac2a1406b72f0d67b36137fc3c2a42c203c5439f11037021014dfdc348`
(verified before and after this write).
**Changes from v1:** exactly the 4 architect-ordered corrections (§2 decision 3,
§4 P1 sweep, §4 P2 gate/commands, this version block). All other decisions,
phases, gates, and authorization boundaries unchanged.
**Convention:** versioned plans carry a `-vN` filename suffix and declare the
version in the title (precedent:
`miniappspec-v4-adversarial-review-report-v1.md`,
`miniappspec-v4-acceptance-remediation-plan-v1.md`); never edit an accepted
version in place — revise by new version.

**Request:** implement `plans/prompt55.md` — produce the bounded acceptance-remediation
plan for the v4 adversarial review's APPROVED WITH CONDITIONS verdict.
**Deliverable:** `plans/miniappspec-v4-acceptance-remediation-plan-v1.md` (path fixed by
prompt55). **This turn:** planning only; no implementation until `go`.

## 1. Inputs (verified present, read-only)

- Review: `plans/miniappspec-v4-adversarial-review-report-v1.md` (271 lines).
  Verdict APPROVED WITH CONDITIONS; findings V4-F1 (P2), V4-F2–V4-F5 (P3);
  D6 fail-closed verified; 4 acceptance conditions (§8); blocked-work list (§9).
- Completion report: `plans/prompt8_completion_report.md` (127 lines); §3 has
  7 consumer rows vs 12 data rows in approved-plan §4 (14 table lines verified).
- Approved plan: `plans/prompt8_plan.md` (400 lines); §4 consumer rows, §11 v1
  retention ("removal is its own later proposal"), §12 D1–D6, §13 gate.
- Contract: `plans/miniappspec_v4.md` (479 lines); §2.2 exact `miniappspec/v4`,
  §7 privacy, §10.2 content validation ("Reject or redact detected secret
  material"), §15.3 tenant-safety tests.
- Roadmap: `plans/miniapp-studio-ultimate-roadmap-v2.md` (877 lines); `:163`
  shows numeric `"schemaVersion": 4` contradicting contract §2.2 and
  `spec/v4.go:10` (`SchemaV4 = "miniappspec/v4"`).
- Guidelines: `AGENTS_GUIDELINES.md` §2.3 (single authorized hunk).
- Review-brief precedent: `plans/prompt54.md` (63 lines) — model for the V4-F2
  adversarial-review scope (read-only, no credentials, evidence classes,
  P0–P3 findings, verdict scale, blocked-work list).

## 2. Key decisions

1. **Plan-to-plan scoping.** Prompt55's "Add"/"Correct" verbs mean
   *specified in the remediation plan*, not implemented: its guardrails forbid
   code, test, doc, roadmap, and Taskfile changes and order a stop for
   architect review. The remediation plan carries exact designs; a later
   authorized phase implements them. This is the only consistent reading.
2. **F1 guard = Go allowlist test, not a shell grep.** Precedent:
   `TestNoProdDbenvImport` (`store/provision_guard_test.go:80`) walks the tree
   and asserts an import allowlist. It runs inside existing CI
   (`.github/workflows/ci.yml`: gofmt, vet, build, `go test -p 1 ./...`) with
   no DB, so it does not touch the ci.yml R302 notice ("do not extend its
   database provisioning").
3. **F3 gate = `task dev:bind` + `task dev:test`.** `Taskfile.dev.yml:17-18`
   pins Neon project `miniapp-studio-dev`, branch `dev`; `dev:bind` writes
   binding + DSN files, `dev:test --db-only` runs DB suites serially through
   the bound branch. Reconciliation (v2 correction): the branch is the
   PERSISTENT unit; the disposable units are per-process run databases (see
   P2). Owner-terminal execution; no agent DB operation.
4. **F2 review precedes any F2 code.** Adversarial-review scope is modeled on
   prompt54 (independence, read-only, evidence classes, verdict scale) and is
   a gate before implementation, per prompt55's security-sensitive marking.
5. **F4 revision = `miniapp-studio-ultimate-roadmap-v2.1.md`.** Precedent:
   `plans/roadmap-v2.1_pipeline.md` establishes `v2.1` versioned-revision
   naming. Locked v2 stays byte-identical (hash-verified in the plan).
6. **D6 brief is choiceless.** Options (a)/(b)/(c) reproduced verbatim from
   plan §12 with four-axis consequence analysis; no recommendation, no
   default. Owner decides.

## 3. Guardrails (from prompt55 + standing boundaries)

- No implementation in the prompt55 assignment: one new Markdown file only.
- Preserve the six-stage tree changes and all unrelated working-tree state;
  never revert unrelated hunks — stop and report unexpected deltas (prompt52
  precedent).
- No production v4 generation, workspace migration, or cutover; no inferred
  human identity; no live DB operation or credential access.
- Taskfile-first for owner CLI procedures; keep all security boundaries.
- Version every new plan; never overwrite an accepted plan or report
  (`plans/prompt55_plan.md` v1 preserved byte-identical per the version block).

## 4. Phases

### P0 — Baseline and input lock

- Capture `git status --porcelain`, `HEAD`, and the tracked/untracked inventory;
  stop-and-report if it differs from the review's §1 baseline (10 tracked
  entries + 6 new source files + plan docs).
- Confirm the §1 inputs present with the cited line counts; confirm the exact
  F1–F5 finding text and the §8 conditions.
- Exit: baseline record in working notes; any unexpected delta reported, nothing
  reverted.

### P1 — V4-F1 consumer-record correction spec

- Re-run the production importer sweep (no DB) with explicit exclusions:
  `grep -rln --exclude-dir=vendor --exclude-dir=.git --include='*.go' --exclude='*_test.go' '"github.com/PithomLabs/miniapp-studio/spec"' .`
  (29 files verified with this exact form; paste full output).
  Flag order is load-bearing: `--include` must precede `--exclude` — reversed
  order was verified to silently return unfiltered results (45 lines).
  `vendor/` (absent from the tree) and `.git` are excluded defensively.
  Note: v1's pipe-filter method (`grep -v _test`) undercounted at 28 — it
  drops ANY path containing `_test`, including the production importer
  `server/artifact_testrun.go` (`package server`, `:161`
  `var doc spec.MiniappSpec`).
- Disposition every importer Implemented / Deferred-with-reason /
  Closed-with-proof with file:line evidence. Must-correct items: `wizard/`
  row (`wizard/wizard.go:54` `*spec.MiniappSpec` field, `:122`/`:152`
  `spec.BusinessViewOf`, `:254` v1 writer, live path `cmd/studio/appnew.go:151`
  → `wizard.Run`); undispositioned `genbuild/`, `generate/`, `testrun/`,
  `server/artifact_*`, `cmd/*`, `control/orchestrate.go`,
  `tools/artifact_verify.go`; reconcile 12 plan rows vs 7 report rows.
- Specify the CI guard: new Go allowlist test (decision 2 import-allowlist precedent),
  allowlist = dispositioned importer set, failure message naming the
  undispositioned file. Runs in existing CI, DB-free.
- Exit: disposition table complete, sweep pasted, guard specified.

### P2 — V4-F3 two-tenant negative test spec

- Design: tenants A/B via existing fixtures (`toolTenantA/B`, `toolCredA/B`,
  `createConversation`, `appendMessage`); tenant A loads tenant B's
  conversation IDs through `LoadV4SourceMessages`
  (`tools/v4snapshot.go:131-143`, predicate `m.tenant_id = $1`); assert zero
  rows. Positive control: own-tenant rows (existing test
  `tools/v4snapshot_test.go:205-235` pattern).
- Proposed test: `TestLoadV4SourceMessagesCrossTenant` in
  `tools/v4snapshot_test.go` (naming follows
  `TestDeploy/Ingest/ConversationCrossTenant`; no collision verified). Exact
  gate commands (owner terminal, repo root, persistent Neon PG18 branch
  `miniapp-studio-dev/dev`):
  `task dev:bind`
  `task dev:test -- -run 'TestLoadV4SourceMessagesCrossTenant' -count=1 -v`
  (`dev:test` runs `--db-only` serially with `-p 1` over `dbTestPackages`,
  which includes `./tools/...` (`cmd/studio/dev.go:770-775`); `-run`,
  `-count`, `-v` are first-class `dev test` flags (`:788-804`).)
  SKIP is not PASS (review condition 2). `dbenv.WantPGMajor = 18` verified.
- Disposability reconciliation (v1 said "disposable Neon branch" — corrected):
  the bound branch is PERSISTENT (shared dev branch; also hosts the shared dev
  database via `dev:init`). The disposable units are per-test-process run
  databases `studio_test_run_<pid>_<unixts>_<rand>` (`testdb/testdb.go:19-22`,
  invariant 4; one per process via `RunDSN`). Proven isolation only: unique
  run DB per process + serial truncate discipline + test role
  `studio_app_test` with grants confined to run-pattern DBs (invariants 5, 7)
  + URL database component ignored (invariant 7, `testdb.go:14-18`) +
  production-branch refusal (`dbenv/production.go:36`). Proven cleanup only:
  provision-time reaping of idle run DBs older than 30 min
  (`testdb.go:240-264`, best-effort, never self), scratch-DB force-drop on
  test cleanup (`ScratchDSN`, `testdb.go:126-172`, the only `t.Cleanup` in the
  file at `:162`), and operator-run `task dev:reset -- --yes` (preview with
  `-- --dry-run`). NOT claimed: branch deletion, per-run DROP of the main run
  database (no such cleanup exists), or anything beyond the cited code.
- Exit: test design + assertions + exact commands + DB/live boundary statement.

### P3 — V4-F2 persistence-boundary validation spec (security-sensitive)

- Inventory (exactly 2 `SaveSpecVersion` sites): `tools/appspecs.go:317`
  (pre-validated via `spec.Validate`) and `server/artifact_decide.go:222`
  (app.id check only, `:188-224` inspected). Required invariant: `spec.Validate`
  or explicit version equality before every persist.
- Regression-test design: app.id-bearing non-v1 bytes (hybrid/garbage with
  matching `app.id`) refused at the decide path; DB-backed → Neon gate (P2
  commands adapted). Record honestly: full artifact-ingress exploit chain not
  fully traced (review §V4-F2) — carried as an explicit gap, not hand-waved.
- Adversarial-review scope (prompt54-modeled): independent reviewer, read-only,
  exact code paths, invariant under test, evidence classes, P0–P3 findings,
  verdict scale; review must PASS before F2 implementation.
- Exit: boundary spec + test design + review brief; no code.

### P4 — V4-F4 roadmap revision spec

- New file `miniapp-studio-ultimate-roadmap-v2.1.md` (decision 5 precedent);
  single-illustration diff (`:163` numeric `4` → `"miniappspec/v4"`);
  locked v2 byte-identical (pre/post sha256 in the remediation plan);
  owner docs process owns publication.
- Exit: revision spec with exact diff and verification steps.

### P5 — V4-F5 reader-redaction prerequisite spec

- Constraint: span table lives in `artifact/`; `spec/` cannot import it
  (cycle — `artifact/identity.go` imports `spec/` per sweep). Specify the
  leaf-package move + reader refuse-or-flag semantics per contract §10.2 and
  the `spec/v4validate.go:32-36` follow-up note.
- Required tests: secret-bearing-file refusal test (table shapes refused or
  flagged); generator-redaction suites stay green (already green).
- Exact preconditions checklist gating ANY v4 display/persistence consumer:
  table moved, reader enforces, refusal test green, D6 resolved (no consumer
  without generatable snapshots), adversarial note on platform-table
  non-exhaustiveness (`sk-or-v1-`, `password=` DSNs pass through — review §2).
- Exit: prerequisite spec + gate checklist; blast radius today zero (no
  consumer, D6 blocks generation) stated explicitly.

### P6 — D6 owner decision brief

- Reproduce plan §12 options verbatim: (a) actor-tracking migration (schema
  change, separate approval); (b) amend v4 for explicitly-unavailable actorIds
  with provenance notes; (c) owner names an existing source if one was missed.
- Four-axis analysis per option: compatibility (contract/reader/loader),
  migration (schema/data/backfill), identity-provenance (author binding
  strength, auditability), security (spoofing/inference/defaulting risks).
  Note D2 (task/policy records home) where it interacts. No choice, no
  weighting that smuggles one.
- Exit: choiceless brief; generation/migration/cutover stay blocked in the
  acceptance checklist regardless.

### P7 — Assemble remediation plan v1 + acceptance checklist

- Write `plans/miniappspec-v4-acceptance-remediation-plan-v1.md` covering
  prompt55's 9 must-include items: finding→work-unit traceability, files/code
  paths, root causes + invariants, tests + acceptance criteria, DB/live
  boundaries, D6 brief, sequencing/dependencies/rollback/risk, F2 review
  scope, consolidated checklist (review §8 conditions 1–4 mapped 1:1).
- Sequencing: P1 record first (unblocks honest cutover planning); P3 review
  before P3 code; P2 tests at the Neon gate; P4/P5 paperwork owner-scheduled;
  everything implementation-side gated on architect review of the plan.
  Rollback: plan-only phase — rollback is N/A beyond discarding the draft;
  implementation rollback specified per work unit inside the plan.
- Exit: file written; self-audit against the 9-item list; stop for architect
  review.

## 5. Validation gates (document-level; this phase writes no code)

- G1 Traceability: every finding F1–F5 + D6 maps to exactly one spec section
  with acceptance criteria; review §8 conditions 1–4 mapped 1:1.
- G2 Evidence: every disposition cites file:line; every command is exact and
  Taskfile-first; importer sweep output pasted verbatim.
- G3 D6: options verbatim from plan §12; brief contains no choice or default.
- G4 Completeness: all 9 must-include items present; F2 review scope gates F2
  code; DB/live boundaries explicit with SKIP≠PASS.
- G5 Tree hygiene: `git status` versus the P0 baseline shows exactly one new file
  (`miniappspec-v4-acceptance-remediation-plan-v1.md`); zero other modifications.

## 6. Risks

- Scope creep into implementation (writing the test/roadmap "while here"):
  mitigated by the no-changes guardrail + P0 baseline + G5.
- F2 exploit-chain gap: mitigated by recording it explicitly and making the
  adversarial review the gate, not an afterthought.
- Neon gate unavailable: tests are fully specified; execution is owner-scheduled
  with exact commands — plan does not stall on it.
- D6 pressure to pick an option during analysis: P6 choiceless rule; any
  accidental recommendation is a defect against G3.

## 7. Open questions

None — all grounding facts were verified in-tree (sweep, call sites, loader
SQL, Taskfile gates, CI workflow, contract sections, §12 options, roadmap
line, precedent files). Roadmap `v2.1` naming is a reversible default from the
`roadmap-v2.1_pipeline.md` precedent; the owner may rename at review.
