# MiniappSpec v4 Acceptance-Remediation Plan v3

**Version:** v3 (this file: `plans/miniappspec-v4-acceptance-remediation-plan-v3.md`).
**Status:** draft for architect review.
**Prior:** `plans/miniappspec-v4-acceptance-remediation-plan-v2.md` — preserved
byte-identical, sha256
`b82d97762b41d54672e70b897b611b13d948a5b06f14f5e02cfbf97cc335ab86`
(verified before and after this write); v1 likewise preserved (see v2 header).
**Changes from v2:** exactly one addition — two Closed-with-proof §2 rows for
v2.2 framework files using version-neutral text sanitizers only
(`server/intent.go`, `server/plan.go`; §2.3/§2.5 counts updated 29→31, 7→9 Closed). No v1-model
types, no Validate/ContentHash semantics, no other changes. All owner
decisions and security boundaries unchanged.
**Basis:** prompt55-plan-v2 P0–P7; adversarial review v1 (APPROVED WITH
CONDITIONS); prompt8 plan/contract/completion report; owner clarifications
(F5 refuse-only; P0 planning-file allowlist).
**Scope:** this plan SPECIFIES the acceptance work; it implements nothing.
Code, tests, roadmap, and Taskfile changes need a later explicit
authorization. Not authorized here: implementation, Neon execution,
credentials, migrations, production v4 generation, cutover, commits, pushes.

## 1. Finding-to-work-unit traceability

| Finding | Severity | Work unit | Section | Acceptance |
|---|---|---|---|---|
| V4-F1 consumer record wrong/incomplete | P2 | WU-1 record correction + CI guard | §2 | AC-1 |
| V4-F3 tenant-negative test missing | P3 | WU-2 two-tenant test | §3 | AC-2 |
| V4-F2 approval path stores unvalidated bytes | P3 pre-existing | WU-3 boundary validation + review | §4 | AC-3, gates RV-F2a + RV-F2b |
| V4-F4 roadmap `schemaVersion: 4` | P3 | WU-4 roadmap v2.1 revision | §5 | AC-4 |
| V4-F5 reader accepts secret-bearing files | P3 disclosed | WU-5 reader refusal prerequisite | §6 | AC-5 |
| D6 human actorId sourceless | Blocker | DB owner decision brief (no code) | §7 | Owner decision |
| Review §8 conditions 1–4 | — | Mapped 1:1 in the checklist | §10 | AC-C1…AC-C4 |

## 2. WU-1 — V4-F1 consumer-record correction

### 2.1 Root cause

Two defects: (a) sweep mis-transcription — the `wizard/` row was recorded
"Closed: no v1-model dependency" while `wizard/wizard.go` holds a direct
`*spec.MiniappSpec` dependency on the live `studio app new` path; (b) partial
§4 mapping — 7 report rows vs 12 approved-plan §4 rows, leaving nine
production importers undispositioned. Contributing cause: the pipe-filter
sweep (`grep -v _test`) drops ANY path containing `_test`, which also hid the
production importer `server/artifact_testrun.go`.

### 2.2 Corrected sweep (re-run, pasted verbatim)

Command (flag order load-bearing; reversed order silently returns 45
unfiltered lines — verified):

`grep -rln --exclude-dir=vendor --exclude-dir=.git --include='*.go' --exclude='*_test.go' '"github.com/PithomLabs/miniapp-studio/spec"' .`

Output (29 files):

```
./agentlaunch/agentlaunch.go
./approve/approve.go
./approve/review.go
./artifact/identity.go
./cmd/studio/appops.go
./cmd/studio/appreview.go
./cmd/studio/delegate.go
./control/orchestrate.go
./deploy/broker.go
./deploy/bundle.go
./deploy/double.go
./deploy/releaser.go
./deploy/run.go
./genbuild/genbuild.go
./generate/generate.go
./geninput/jsonschema.go
./runner/admission.go
./runner/dryrun.go
./runner/inputs.go
./runner/interpreter.go
./server/artifact_decide.go
./server/artifact_testrun.go
./server/handlers_apps.go
./testrun/render.go
./testrun/testrun.go
./tools/appspecs.go
./tools/artifact_verify.go
./tools/v4snapshot.go
./wizard/wizard.go
```

### 2.3 Dispositions (all 31; 1 Implemented + 2 compound + 9 Closed + 19 Deferred)

**Implemented (1).** `tools/v4snapshot.go` — new v4 generator/loader; v4
symbols only (`V4Doc` :60, `SchemaV4` :107, `MarshalV4` :108, `ParseV4` :112).

**Implemented boundary + Deferred usage (2).**
- `deploy/run.go` — gate Implemented (`SchemaVersion` equality :71, before
  hashing); v1 execution usage (`MiniappSpec` :64, `ContentHash` :74)
  Deferred: pending D6 + task-record execution landing zone + D3 digest
  rebinding (§4 R5/R11).
- `tools/appspecs.go` — v4 refusal Implemented (`specValidate` :46,
  `specSave` validation :310 via `spec.Validate`); v1 validate/save/store
  Deferred: v1 storage kept per plan §11 until cutover approval (§4 R11).

**Closed-with-proof (9).** Proof standard: no v1-model types, no
`Validate`/`ContentHash` semantics; version-neutral utilities only.
- `geninput/jsonschema.go` — `GenerateForContract` :39 only.
- `agentlaunch/agentlaunch.go` — `MaxSpecBytes` :183 only (artifact bound).
- `artifact/identity.go` — `CanonicalJSON` :152 only (digest canonicalization).
- `deploy/double.go` — `MaxSpecBytes` :92, `TooLargeError` :93 (bound parity).
- `deploy/releaser.go` — `MaxSpecBytes` :155, `TooLargeError` :160 (bounds).
- `server/handlers_apps.go` — `MaxSpecBytes` :15 only.
- `testrun/render.go` — `SanitizeLine` :46, `SanitizeText` :47 (text helpers).
- `server/intent.go` — `SanitizeLine` :53, `SanitizeText` :54 (v2.2 intent
  title/narrative mapping per approved plan2 V2P1-02; text helpers only).
- `server/plan.go` — `SanitizeText` :74 (v2.2 plan markdown mapping per
  approved plan2 V2P1-03; text helper only).
- Residual note: if the §11 later removal proposal deletes `spec/` v1 types,
  these utilities are the generic core that stays or moves — decided there,
  not in migration.

**Deferred-with-reason (19).** All use v1-model types or v1 validation/identity
semantics; none can migrate before D6 resolves and its §4 landing zone exists.
- `approve/approve.go` (:50, :51, :88) — R6. Reason: approval bindings
  recompute from task scope pending D6 + D3 dual-pin.
- `approve/review.go` (:27, :28, :75) — R6+R7. Reason: same as above.
- `cmd/studio/appops.go` (:155, :158, :164) — R1+R11. Reason: CLI app
  workflows; no landing zone.
- `cmd/studio/appreview.go` (:40, :44, :48) — R1+R11. Reason: same.
- `cmd/studio/delegate.go` (:124) — R1. Reason: same.
- `control/orchestrate.go` (:87, :137, :157) — R5+R8. Reason: orchestration
  re-anchor pending task records.
- `deploy/broker.go` (:25) — R11. Reason: broker release flow pending D6 +
  Studio-record digests.
- `deploy/bundle.go` (:63, :65) — R11. Reason: bundle ships v1 bytes; same.
- `genbuild/genbuild.go` (:74, :114, :417) — R6. Reason: stops emitting ops
  pending capability-registry/task-record landing zone.
- `generate/generate.go` (:94, :137, :157, :161, :306) — R1+R11. Reason: v1
  generation pipeline pending v4-native target.
- `runner/admission.go` (:31, :38, :47) — authority admission. Reason: pending
  D6 + task-record execution.
- `runner/dryrun.go` (:33, :36, :40) — R5. Reason: same.
- `runner/inputs.go` (:24, :40) — R5. Reason: same.
- `runner/interpreter.go` (:126, :244) — R3+R5. Reason: same.
- `server/artifact_decide.go` (:194, Save site :222) — R11 + WU-3. Reason:
  decide-path boundary fixed by WU-3; v1 bindings otherwise pending D6.
- `server/artifact_testrun.go` (:161) — R9. Reason: v1 test-runner flow
  pending harness-fixture re-anchor. (Found by the corrected sweep.)
- `testrun/testrun.go` (:123, :127, :179) — R9. Reason: same.
- `tools/artifact_verify.go` (:220, :357, :371) — R8+R11. Reason: verify
  paths pending re-anchor.
- `wizard/wizard.go` (:54, :122/:152, :254; live path `cmd/studio/appnew.go:151`
  → `wizard.Run`) — R1+R4+R7. CORRECTION: was "Closed"; true disposition is
  Deferred. Reason: `studio app new` scaffolding pending v4-native generation
  target + D6.

### 2.4 Approved-plan §4 reconciliation (12 rows)

R1 identity: wizard/generate/cmd Deferred. R2 tenant: cmd compares Deferred;
auth side already the compare side. R3 data: interpreter Deferred; `render/`
query paths removed (Implemented). R4 UI: `render/` removed (Implemented);
wizard authoring Deferred. R5 workflows: runner ×4 + orchestrate Deferred.
R6 cap-ops: approve ×2 + genbuild Deferred. R7 views: approve/review, wizard,
generate Deferred. R8 policy: orchestrate, artifact_verify, artifact_decide
Deferred (+WU-3). R9 fixtures: testrun.go, artifact_testrun Deferred;
testrun/render.go Closed (sanitize helpers only, no fixture types). R10
presentation tokens: consumer deleted with `render/` (Implemented);
`PresentationSection` type retained per §11 (removal = later proposal).
R11 provenance/hash: ContentHash callers Deferred to record digests (D3);
deploy gate Implemented. R12 conversation evidence: v4 reader/writer
Implemented; geninput Closed (generic helper only — the "sanitized context"
clause awaits the conversation-service landing zone).

### 2.5 CI guard specification

New test `TestV1ImporterAllowlist` in `store/provision_guard_test.go`,
reusing its `repoRoot`/`walkGo` helpers (same mechanism as the
`TestNoProdDbenvImport` precedent; single guard-test home, zero new helpers).
Allowlist = the 31 dispositioned relative paths above (prefix-normalized:
walk yields `x/y.go`, sweep prints `./x/y.go`). Failure names the
undispositioned file and points at this plan section. The `walkGo` scan must
exclude `vendor`, matching the §2.2 grep audit: add `"vendor"` to the existing
`SkipDir` switch (`store/provision_guard_test.go:199`, currently `.git`,
`.hg`, `node_modules`, `testdata`) — a one-word change to the shared helper,
zero new helpers. (`vendor/` is absent from the tree today, so this is
defensive parity; it hardens the existing guard identically.) DB-free tree
walk; runs in existing CI (`go test -p 1 ./...`); does not touch the ci.yml
R302 notice.
(The §2.2 shell sweep is the one-off human audit; the Go test is the durable
guard — no Taskfile target needed for either.)

### 2.6 Required invariant + AC-1

Invariant: every production `spec/` importer is dispositioned
Implemented/Deferred-with-reason/Closed-with-proof, and the disposition set
is enforced by the allowlist test.
**AC-1:** this §2 ships IN this plan as the corrected record (review condition
1, record half); the guard test is green in CI (record-enforcement half).

## 3. WU-2 — V4-F3 two-tenant negative test

Root cause: the loader's tenant predicate (`m.tenant_id = $1`,
`tools/v4snapshot.go:131-143`) was verified by inspection only;
`TestLoadV4SourceMessages` (`tools/v4snapshot_test.go:205-235`) asserts
own-tenant rows, never the contract §15.3 cross-tenant negative.

Required invariant: loading another tenant's conversation IDs returns zero
rows (predicate enforced, not merely present).

Test design — `TestLoadV4SourceMessagesCrossTenant` in
`tools/v4snapshot_test.go` (naming follows the in-repo `TestDeploy`,
`TestIngest`, `TestConversation` `CrossTenant` precedent; no collision):
fixtures `toolTenantA/B`, `toolCredA/B` (`tools/tools_test.go:25-28`),
`createConversation` (`tools/conversation_build_test.go:8`), `appendMessage`
(`tools/build.go:213`, production helper reused by tests). Steps: seed
conversations + messages under both tenants; as tenant A load tenant B's
conversation IDs → assert zero rows; positive control: as tenant A load own
IDs → own rows in order. Executor confirms the cred→tenant mapping inside
`createConversation` before writing assertions.

Exact gate commands (owner terminal, repo root, persistent Neon PG18 branch
`miniapp-studio-dev/dev`):

`task dev:bind`
`task dev:test -- -run 'TestLoadV4SourceMessagesCrossTenant' -count=1 -v`

DB/live boundary: owner-terminal execution only; no agent DB operation;
SKIP is not PASS (review condition 2).

**AC-2:** the test PASSES (not skips) at the Neon gate: zero cross-tenant
rows + positive control green.

## 4. WU-3 — V4-F2 persistence-boundary validation (security-sensitive)

Root cause: `SaveSpecVersion` trusts callers to pre-validate; the
`spec.save` tool does, the approval decide path does not. Pure v4 is refused
there only incidentally (no `app.id`); app.id-bearing hybrids are storable.

Persistence-boundary inventory (exactly 2 `SaveSpecVersion` sites):

| Site | Pre-validation today | Required |
|---|---|---|
| `tools/appspecs.go:317` (`specSave`) | `spec.Validate` :310 | None (already explicit) |
| `server/artifact_decide.go:222` (decide) | app.id match only (:188-224) | Add `spec.Validate` (below) |

Required invariant: `spec.Validate` passes before EVERY `SaveSpecVersion`
persist; stored spec versions are always v1-valid.

Change specification: in `server/artifact_decide.go`, after the envelope
app.id match and before `FindSpecVersion`/`SaveSpecVersion`, run
`spec.Validate(specRaw)`; on errors refuse with the existing corrupt-bytes
class (`DecideError`, HTTP 500, "spec invalid" message — matching the
adjacent "spec bytes no longer parse" arm, since the bytes come from the
stored envelope, not fresh user input). No change to the `specSave` path.

Regression-test design (DB-backed) — `TestArtifactDecideRefusesInvalidSpecBytes`
in `server/artifact_decide_test.go` (name free, no collision): seed an app;
attempt decide with (a) hybrid bytes (`app.id` match +
`schemaVersion: miniappspec/v4` + messages) and (b) garbage bytes with
matching `app.id`; assert refusal AND stored-version count unchanged. No
DB-free unit is possible — the decide path requires tx + app rows; state that
in the test comment. Exact gate commands (owner terminal, repo root):

`task dev:bind`
`task dev:test -- -run 'TestArtifactDecideRefusesInvalidSpecBytes' -count=1 -v`

(`./server/...` is covered by `--db-only`: `cmd/studio/dev.go:772` lists it in
`dbTestPackages`.)

Honest gap G-F2-1: the full artifact-ingress exploit chain is not traced
(review §V4-F2). The adversarial review below must trace or bound it; the
gap stays open until then.

**AC-3:** invariant holds on both sites; `TestArtifactDecideRefusesInvalidSpecBytes`
PASSES at the Neon gate; G-F2-1 closed or owner-accepted with rationale;
gates RV-F2a + RV-F2b both satisfied.

### 4.1 Explicit adversarial-review scope for V4-F2 (gates RV-F2a + RV-F2b)

Modeled on prompt54. Independent reviewer (not the WU-3 implementer);
read-only; no credentials; builds to `/tmp` only. Evidence classes:
inspection / executed / race / skipped / not-run / live(none). Findings
P0–P3 with files, scenario, root cause, invariant, regression test. Verdict
scale: APPROVED / APPROVED WITH CONDITIONS / CHANGES REQUIRED. Out of scope:
unrelated server paths.

- **RV-F2a (pre-implementation):** trace or bound the artifact-ingress chain
  (G-F2-1) and review the proposed decide-path change plus the
  `TestArtifactDecideRefusesInvalidSpecBytes` design. WU-3 code starts only
  after RV-F2a reaches APPROVED or APPROVED WITH CONDITIONS.
- **RV-F2b (post-implementation):** independently review the actual code, the
  regression test, and its Neon-gate execution evidence before merge.

Merge rule: APPROVED WITH CONDITIONS authorizes merge only when every
blocking condition is closed with recorded evidence; any unresolved blocking
condition, or any material change after the review, requires re-review (new
report version, `-vN` convention). Non-blocking notes ride with rationale.
Deliverable per phase: versioned report, e.g.
`plans/miniappspec-v4-f2-review-report-v1.md` for RV-F2a and `-v2.md` (or a
separate post-implementation report) for RV-F2b.

## 5. WU-4 — V4-F4 roadmap revision

Root cause: roadmap illustration drifted from the binding contract (numeric
`4` vs exact `miniappspec/v4`).

Provenance preflight (blocking): the source MUST be the exact locked
`plans/miniapp-studio-ultimate-roadmap-v2.md` (owner-supplied canonical v2
artifact). Steps: (1) assert the file exists at that exact path; (2) record
its sha256, line count, and byte size (observed 2026-12-02: sha256
`2274d503b7c6f8b351a06e060dbcf33e067fc4d1f0a7cf245e6e54a14559953b`,
877 lines, 79114 bytes); (3) the owner confirms the observed hash matches
their canonical v2 copy before any revision work starts. If the file is
missing, differs, or cannot be verified against the owner canonical: STOP —
do not reconstruct it from memory or from another draft.

Change specification: new file `plans/miniapp-studio-ultimate-roadmap-v2.1.md`
(`v2.1` precedent: `roadmap-v2.1_pipeline.md`): byte-copy of the
preflight-verified locked v2, then exactly one hunk — `:163`
`"schemaVersion": 4,` → `"schemaVersion": "miniappspec/v4",`. Title declares
v2.1. Pre/post sha256 of `miniapp-studio-ultimate-roadmap-v2.md` recorded in
the implementation report (proves byte-identical). Publication via the owner
docs process.

**AC-4:** provenance preflight passed with owner-confirmed hash; v2.1 diff
shows exactly the illustration hunk; v2 hash unchanged; the illustrated shape
is reader-acceptable by construction.

## 6. WU-5 — V4-F5 reader-side refusal (clarification A: REFUSE-ONLY)

Root cause: the secret-span table lives in `artifact/` while
`artifact/identity.go` imports `spec/` — `spec/` cannot import the table back
(cycle). The reader gap is documented (`spec/v4validate.go:32-36`) with a
leaf-move follow-up. Per owner clarification A, flagging is NOT an acceptable
security boundary: the reader must REJECT.

Leaf-move specification: move `secretPattern`, `secretSpanPatterns`,
`MatchSecretSpan`, `RedactSpans` from `artifact/secrets.go` (76 lines,
stdlib-`regexp`-only — a clean leaf) into a new local-import-free package
(proposed name `secretspan`; single-word lowercase convention). Move
`artifact/secrets_test.go` with it. Update all 7 call-site locations across 5
files, no re-export shims: `attest/attest.go:85`, `deploy/bundle.go:77`,
`cmd/studio/appcontract.go:168`, `tools/scrub.go:15,22,28`,
`sandbox/runner.go:332-333` (one choke-point location — the adjacent
stdout/stderr pair under the "Single redaction choke point" comment).
(A new leaf package is code organization with
demonstrated need — the proven cycle — not a new system.)

Reader behavior: `ParseV4` (covering every entry path, including in-memory
bytes) rejects any message content matching `MatchSecretSpan`, with a new
`Code` following the `validate.go:15-25` pattern (proposed
`ESecretContent Code = "E_SECRET_CONTENT"`). No flag, no override, no
per-consumer bypass: a display or persistence consumer cannot ignore a
refusal it never receives as valid.

Required tests: refusal shapes, one per table family (`sk-live`,
`sk_`, `sk-proj`, `AKIA`, `xox`, `ghp`/`gho`/`github_pat`, `gsk_`, bearer,
JWT, URL-embedded password, PEM private key) → `ParseV4` refuses; negative
controls still validate (short fragments `sk-abc`/`AKIA7`, PUBLIC keys,
task-ids, `flask-session`); generator redaction suites stay green;
round-trip/valid fixtures unaffected (assert no secret shapes in them).

Documentation: the table's non-exhaustiveness (`secrets.go:15-21`: unknown
shapes pass; libpq keyword DSNs deliberately uncovered; review notes
`sk-or-v1-` shapes pass) is restated at the reader: pattern detection is not
proof that arbitrary secrets are absent. Boundaries needing other shapes
follow the `attest.go:85` precedent (explicit additional checks, never silent
trust).

Consumer gate checklist — ALL must hold before ANY v4 display/persistence
consumer lands: (1) table moved to the leaf package; (2) reader refuses per
above; (3) refusal + control tests green; (4) generator redaction suites
green; (5) D6 resolved (no consumer without generatable snapshots); (6) the
consumer's own design reviewed. Blast radius today is zero: no consumer
exists and D6 blocks production snapshots.

**AC-5:** leaf move complete with all call sites updated; reader refuses all
table families with controls green; gate checklist recorded as binding.

## 7. D6 owner decision brief (CHOICELESS — owner decides)

Evidence recap: `studio.messages`/`studio.conversations` carry no
author/binding columns (review-verified in `000011_conversation.up.sql`); the
loader's `CASE ... ELSE ''` returns empty for every human row; the builder
fails closed naming the record; `TestBuildV4ActorRequired` proves it DB-free;
no missed source in schema or insert paths (all IDs via `randomID`);
production generation blocked at two independent layers (no production caller
exists; any loader-fed human row hard-fails).

Options, verbatim from approved-plan §12: "(a) add actor tracking migration
(schema change, separate approval); (b) amend v4 to allow
explicitly-unavailable actorIds with provenance notes; (c) owner names an
existing source if one was missed."

- **(a) Actor-tracking migration.** Compatibility: loader gains a human branch;
  builder/generator unchanged (empty→refuse becomes filled→accept); contract
  unchanged. Migration: new migration under separate approval; history has no
  authors to backfill — past messages stay honestly ungeneratable. Provenance:
  strongest — author recorded at insert from the authenticated context.
  Security: spoofing analysis belongs at the insert path; no inference, no
  defaults.
- **(b) Amend v4 for explicitly-unavailable actorIds.** Compatibility: contract
  + reader + generator change; `ParseV4` deliberately accepts a
  marked-unavailable form (strictness weakened on purpose). Migration: no
  schema change; generation unblocks immediately with marked gaps. Provenance:
  weakest — gaps explicit but unauthored; per-message provenance notes
  required. Security: consumers must never treat unavailable as
  anonymous-authorized; actorId must stay authorization-inert (already the
  case per contract §10.3 — restate normatively).
- **(c) Owner names an existing source.** Compatibility: loader-only change if
  a source exists. Migration: none if the source exists; backfill depends on
  the source's own history. Provenance/security: depend entirely on the named
  source's binding strength — must be verified, not assumed. Note: the review
  searched schema and insert paths and found none; that is evidence, not proof
  of absence.

Common to all: production v4 generation, workspace migration, and cutover stay
blocked until the owner decides; fixture-based work is unaffected. This brief
makes NO recommendation and encodes NO default.

## 8. Sequencing, dependencies, rollback, risk

Sequencing (implementation phase, after architect review of THIS plan):
WU-1 record ships in this plan (§2); WU-1 guard test + WU-4 revision + WU-5
leaf/refusal proceed in parallel (independent surfaces); WU-3 code only after
gate RV-F2a and WU-3 merge only after gate RV-F2b (§4.1); WU-2/WU-3 tests
execute at the owner-terminal Neon gate; everything else is paperwork the
owner schedules.

Dependencies: RV-F2a → WU-3 code → RV-F2b → WU-3 merge. D6 → production generation/migration/cutover
only (WU-1–WU-5 need no D6 decision). Architect review of this plan → any WU
implementation. Nothing here depends on landing zones (all WU work is
specified against current surfaces).

Rollback (implementation phase; this planning phase rolls back by discarding
the draft): WU-1 guard test — revert the test file. WU-2 — revert (test-only).
WU-3 — single revert commit over the decide-path change; pre-change suite is
the rollback target. WU-4 — delete the v2.1 file (v2 never touched). WU-5 —
single revert commit over leaf move + reader change. No migrations in WU-1–5
(D6-a would be the first, under separate approval).

Risk assessment:

| Risk | Mitigation |
|---|---|
| F2 exploit gap G-F2-1 hides a reachable chain | RV-F2a must trace/bound it before WU-3 code starts |
| Guard allowlist rots (new importer, no disposition) | Test fails closed naming the file; disposition required to extend |
| Neon gate unavailable | Tests fully specified; execution owner-scheduled; plan never stalls |
| WU-5 leaf move breaks a span call site | All 7 locations enumerated; suites (incl. generator redaction) must stay green |
| Scope creep into D6/landing-zone redesign | WU specs name current surfaces only; D6 stays a decision, not work |
| v2.1 accidentally edits v2 | Byte-copy + one-hunk rule with pre/post sha256 |

## 9. DB-backed and live verification boundaries

DB tests run ONLY at the owner-terminal Neon gate (`task dev:bind`, then
`task dev:test -- -run '<name>' -count=1 -v`); the agent runs DB-free suites
only and never touches credentials. The branch `miniapp-studio-dev/dev` is
persistent; isolation comes from per-process run databases, with
provision-time reaping of idle run DBs plus operator `task dev:reset`
(v2-plan reconciliation; no branch deletion claimed). SKIP is not PASS for
every DB test below. The production guard (`RefuseProductionBranch`) engages
on every `dev test` invocation via the binding files.

| DB test | Work unit | Gate |
|---|---|---|
| `TestLoadV4SourceMessagesCrossTenant` (new) | WU-2 | AC-2 PASS |
| `TestArtifactDecideRefusesInvalidSpecBytes` (new) | WU-3 | AC-3 PASS |
| `TestSpecSaveRefusesV4`, `TestLoadV4SourceMessages` (existing twins) | Review condition 2 | PASS, not SKIP |

Live verification: none — no live systems are touched by WU-1–WU-5. No
production v4 generation, migration, or cutover occurs under this plan.

## 10. Consolidated acceptance checklist

Review §8 conditions, mapped 1:1:
- [ ] AC-C1 (condition 1): §2 corrected record ships in this plan; pasted
  re-run sweep present; all 29 importers dispositioned; guard test green.
- [ ] AC-C2 (condition 2): WU-2 test + existing twins PASS at the Neon gate.
- [ ] AC-C3 (condition 3): D6 decided by owner before any generation,
  migration, or cutover (§7 brief delivered; decision recorded separately).
- [ ] AC-C4 (condition 4): F2/F4/F5 dispositioned — AC-3 + RV-F2a/RV-F2b,
  AC-4 (preflight passed), AC-5.
- [ ] RV-F2a: pre-implementation review passed; G-F2-1 traced/bounded.
- [ ] RV-F2b: post-implementation review passed on actual code + test +
  execution evidence; blocking conditions closed with evidence (re-review if
  not).
- [ ] G-F2-1 closed or owner-accepted with rationale.
- [ ] WU-5 consumer gate checklist recorded as binding; no consumer lands
  before all six items hold.
- [ ] Architect review of THIS plan passed before any WU implementation.
- [ ] Tree hygiene: remediation implementation changes only its specified
  files; frozen R0/S1, v1 artifacts, and unrelated working-tree state intact.
