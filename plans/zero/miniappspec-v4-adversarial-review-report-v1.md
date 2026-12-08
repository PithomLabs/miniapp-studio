# MiniappSpec v4 Implementation — Adversarial Review Report v1

**Review task:** `plans/prompt54.md` (this review's brief; same text as owner instruction).
**Completion report reviewed:** `plans/prompt8_completion_report.md` (127 lines).
**Approved plan:** `plans/prompt8_plan.md` (400 lines).
**Binding contract:** `plans/miniappspec_v4.md` (479 lines).
**Roadmap:** `plans/miniapp-studio-ultimate-roadmap-v2.md` (877 lines, v2 draft).
**Guidelines:** `AGENTS_GUIDELINES.md` + `AGENTS_PROTOCOL.md` (AMDP-001).
**Mode:** independent, adversarial, read-only. Nothing was modified; verification
builds used `/tmp/` outputs only.

## 1. Baseline and working-tree scope

- HEAD: `8df9d325a4082a21f4b2f741c644d3d9910ebcad` (`prompt52`), branch `main`.
- Tracked delta (10 entries): `AGENTS_GUIDELINES.md` (§2.3 hunk),
  `deploy/run.go` (+6 gate), `deploy/run_test.go` (+14),
  `plans/miniappspec_v3.md` (superseded banner), `spec/validate.go`
  (+7 comments), `tools/registry_test.go` (+43), `render/` ×4 deleted.
- Untracked new source: `spec/v4.go`, `spec/v4validate.go`, `spec/v4io.go`,
  `spec/v4_test.go`, `tools/v4snapshot.go`, `tools/v4snapshot_test.go`.
- Untracked new docs: `plans/miniappspec_v4.md`, `plans/prompt8_plan.md`,
  `plans/prompt8_completion_report.md` (+ pre-existing `prompt53*`,
  `prompt54.md`, roadmap v2, pipeline doc — untouched).
- Matches the report's §6 inventory exactly. No other file differs from HEAD.

## 2. Stage verification (independent, per stage)

**Stage 1 — v4 core: SOUND.** `ParseV4` enforces the §10 matrix:
strict decode with unknown-field/trailing-data refusal, hand-rolled
duplicate-key walk (json.Decoder's 10K depth cap bounds the walk),
exact `miniappspec/v4`, non-empty messages, all six fields, speaker
enum, 32-lowercase-hex platform IDs (verified against `randomID()` at
`tools/tools.go:190` and all message/conversation insert paths),
RFC 3339 timestamps, unique messageIds, UTF-8 gate, and
`DisplayOK` control/bidi refusal with multiline preserved. `ReadV4File`
uses the audited opener plus a streaming `MaxSpecBytes+1` cap that
errors before decoding. `MarshalV4` is deterministic (byte-pinned by
test). Refusal suite covers 21 shapes; v1↔v4 mutual rejection verified
both directions. Minor notes: non-UTC RFC 3339 offsets accepted
(contract says "UTC"; harmless — readers never sort); empty-actorId
and whitespace-content cases untested; `TestSpecValidateRefusesV4`
uses an empty-messages doc (weaker than a fully valid v4 doc).

**Stage 2 — generator/provenance/redaction: SOUND, D6-blocked as designed.**
`BuildV4Snapshot` copies IDs/timestamps/bodies verbatim, orders
deterministically by (conversation, seq) with SQL-tiebreak stability,
maps user→human/assistant→agent, skips+counts system rows, errors on
unknown roles (unreachable — DB CHECK constrains roles) and empty
actorIds naming the record, redacts via the shared span table with
per-message review flags, emits UTC timestamps, and round-trips through
`ParseV4` as a self-check. `LoadV4SourceMessages` SQL verified column by
column against migrations 000011/000012/000014 (IDs, roles, seq, kinds,
agent join all exist with matching types); tenant predicate on every
table; deterministic order. Report writer is O_EXCL 0600, no-overwrite.
`dbErr` maps by SQLSTATE with a generic default — no body leakage.
Redaction inherits the platform table's documented non-exhaustiveness
(e.g. `sk-or-v1-` shapes, `password=` DSNs pass through) — a platform
limitation, not a v4 wiring defect, with zero blast radius while D6
blocks production generation. No production caller wires the generator
yet (verified by full-tree search); project-level conversation
association is therefore deferred to the future caller (loader enforces
tenant, not project).

**Stage 3 — wave-1: CODE CORRECT, EVIDENCE WRONG (see V4-F1).**
`render/` deletion verified safe: zero code importers repo-wide (only
`plans/*.md` prose mentions); deleted code was the template-based UI
renderer as described. `geninput/` verified clean (only
`spec.GenerateForContract` + one comment). `wizard/`, however, HAS a
direct v1-model dependency (`*spec.MiniappSpec` at
`wizard/wizard.go:54`, `spec.BusinessViewOf` at :122/:152, v1 file
writer at :254) on the LIVE `studio app new` path (`appnew.go:151`
→ `wizard.Run` → `writeWorkspace`) — contradicting the report's
"no v1-model dependency found in sweep" and the "Closed" row.

**Stage 4 — authority hardening: SOUND.** `deploy/run.go` gate is exact
version equality after lenient unmarshal, before hashing — cannot
regress valid releases (v1 `Validate` requires `Metadata.SchemaVersion`,
`validate.go:160`; happy-path suite green). Full authority-entry
inventory: `runner.Admit`, `admittedSpec`, `specValidate`, `specSave`,
`control/orchestrate`, `testrun`, `tools/artifact_verify.checkSpec`,
server preview/dry-run — all funnel through v1-strict `spec.Validate`;
`approve/*` and broker inputs are v1-structs from validated paths only;
no lenient-unmarshal-then-trust path reaches authority. `bundle.Build`
ships unvalidated bytes (pre-existing), but every authority consumer
re-validates or re-gates downstream. One pre-existing soft spot:
`server/artifact_decide.go:222` stores envelope spec bytes via
`SaveSpecVersion` after only an app.id check — pure v4 refused
incidentally (no `app.id`), hybrids storable (see V4-F2).

**Stage 5 — manifest/R0: SOUND.** `r0/` untouched (zero diff);
`contract.MiniappManifest` external and untouched (`go.mod` clean, all
five consumer files unmodified, no v4↔manifest merge — v4 never
references it); v3 annotated superseded-by-v4 with pointer, body intact
(D4); §2.3 contradiction closed by the single authorized hunk (one hunk
verified; the owner-draft verbatim match is unverifiable — no draft
artifact in tree).

**Stage 6 — rehearsal/rollback: SOUND as far as checkable.**
v1 readers byte-identical behavior (comment-only diff); no workspace
migration ran (correct — nothing generatable under D6); legacy
preservation holds trivially. Scratch-clone rehearsals cited in the
report are not reproducible from tree state (taken as process claims,
not evidence). Memory/runbook updates named by plan Stage 6 did not
happen (memory dir untouched) — noted, not graded.

## 3. Findings

### V4-F1 (P2) — Consumer-migration record is factually wrong and incomplete

- **Files:** `plans/prompt8_completion_report.md:24-30,72-82`
  (vs code at `wizard/wizard.go:54,122,152,254`,
  `cmd/studio/appnew.go:151`, plus undispositioned `genbuild/`,
  `generate/`, `testrun/`, `server/artifact_*`, `cmd/*`,
  `control/orchestrate.go`, `tools/artifact_verify.go`).
- **Severity:** P2 — migration-evidence integrity failure.
- **Scenario:** owner relies on "Closed: no v1-model dependency" rows
  to plan cutover; v1 removal per plan §11 would break live `studio app
  new` scaffolding and the undispositioned writers/pipelines, which were
  never recorded as pending. The "dual-sweep grep audit" claim is
  undermined — the sweep missed a direct `*spec.MiniappSpec` field.
- **Root cause:** sweep output mis-transcribed (wizard/) and §4-row
  mapping left partial (seven report rows vs twelve plan rows; nine
  production `spec/` importers without explicit disposition).
- **Evidence:** `grep` results above, reproduced in §2-Stage 3; report
  quotes cited verbatim. Reproduction: run the importer sweep — no DB needed.
- **Required invariant:** every production `spec/` importer is dispositioned
  Implemented/Deferred(recorded reason)/Closed-with-proof.
- **Regression test:** N/A (record fix); require a re-run sweep whose
  output is pasted into the corrected report section, plus a CI grep
  test asserting the importer allowlist.

### V4-F2 (P3, pre-existing) — Approval path stores spec bytes without v1 validation

- **Files:** `server/artifact_decide.go:188-224` (unmodified by this change).
- **Scenario:** envelope bytes with a matching `app.id` but non-v1 shape
  are hash-bound and stored as a spec version. Pure v4 is refused
  incidentally (no `app.id`); hybrid/garbage is not. No v4-specific
  bypass exists today, but digest/identity separation (§7 focus) rests
  on an incidental check rather than explicit validation.
- **Root cause:** `SaveSpecVersion` trusts callers to pre-validate;
  `specSave` does, this path does not.
- **Evidence:** code inspection; full exploit chain depends on
  artifact-ingress paths not fully traced — recorded honestly as such.
- **Required invariant + test:** `spec.Validate` (or explicit version
  equality) before `SaveSpecVersion` on every path; test storing
  app.id-bearing non-v1 bytes refuses.

### V4-F3 (P3) — Loader tenant-confusion negative test missing (DB-blocked)

- **Files:** `tools/v4snapshot.go:131-143`, `tools/v4snapshot_test.go:205-235`.
- **Scenario:** none live (predicate verified by inspection; no callers).
  The contract §15.3 cross-tenant negative has no test: tenant A
  querying tenant B's conversation IDs must return zero rows.
- **Evidence:** `TestLoadV4SourceMessages` asserts own-tenant rows only.
- **Required:** add the two-tenant test to the Neon-gated suite (blocked
  with the DB gate below).

### V4-F4 (P3) — Roadmap `schemaVersion: 4` contradicts the binding contract

- **Files:** `plans/miniapp-studio-ultimate-roadmap-v2.md:163` vs
  `plans/miniappspec_v4.md:72` + `spec/v4.go:10`.
- **Scenario:** a future consumer built from the roadmap illustration
  (numeric `4`) produces files the strict reader refuses. Implementation
  correctly follows the contract (`miniappspec/v4`); no code impact.
- **Evidence:** `ParseV4` type-errors on numeric versions (verified by
  decode logic; same path as the tested nested wrong-type case).
- **Required:** correct the roadmap illustration to `"miniappspec/v4"`
  in a versioned roadmap revision (owner docs process; not this change).

### V4-F5 (P3, disclosed deviation) — Reader does not refuse secret-bearing files

- **Files:** `spec/v4validate.go:32-36` (documented), contract §10.2.
- **Scenario:** hostile v4 file containing secret shapes outside the
  platform table validates cleanly. Blast radius today is zero: the
  generator redacts table shapes, D6 blocks production snapshots, and
  no consumer renders v4 content.
- **Evidence:** code comment + follow-up note; redaction suites green.
- **Required:** the noted follow-up (move span table to a leaf package;
  reader refuses-or-flags) before any v4 display/persistence consumer
  lands; add a secret-bearing-file refusal test then.

## 4. D6 review (explicit)

Human `actorId` has no source: `studio.messages` and
`studio.conversations` carry no author/binding columns (verified in
`000011_conversation.up.sql`); the loader's `CASE ... ELSE ''` returns
empty for every human row; `BuildV4Snapshot` refuses naming the record
(`v4snapshot.go:88-90`); `TestBuildV4ActorRequired` proves it DB-free.
No defaulting, no invented identity, no missed source found in schema
or insert paths (all IDs via `randomID`). Production generation is
blocked at two independent layers (no production caller exists; any
loader-fed human row hard-fails). Fail-closed VERIFIED. No weakening
introduced or recommended. Blocked until owner selects plan §12 option
(a), (b), or (c).

## 5. Database-test conditions (explicit)

- `TestSpecSaveRefusesV4`, `TestLoadV4SourceMessages` (and
  `TestSpecSaveGet`): re-run here → all SKIP (no DB path in sandbox).
  UNVERIFIED, not passing. Their logic was instead verified by
  inspection: save-path refusal flows through v1-strict `spec.Validate`
  (DB-free twin `TestSpecValidateRefusesV4` green); loader SQL verified
  column-by-column against migrations.
- `store.TestNoProdDbenvImport`: fails here (`cmd/studio/configcred.go`
  imports `dbenv`) AND fails identically on a pristine-HEAD `git archive`
  copy in `/tmp` (same file, same message). Independently established
  as PRE-EXISTING and unrelated. Archival method touched neither tree
  nor index.
- PG baseline: `dbenv.WantPGMajor = 18` (report's D5 claim accepted as
  read; guidelines §8.3 PG19 text confirmed stale by inspection).
- No DB test was executed against any database in this review.

## 6. Residual wording (recorded, unedited)

Present as reported: `README.md:19` + `:266`, `SKILLS.md:74`,
`tools/provisiondata/builder.md:41` still carry "canonical application
specification" claims contradicting revised §2.3. Outside implementation
authorization; owner wording call. Untouched.

## 7. Evidence classification

- **Code inspection:** all new/changed files line-read; authority-entry
  inventory (28-file `spec/` importer sweep); loader SQL vs migrations;
  D6 schema proof; diff-hunk scope audit; binary-free build check.
- **Executed (offline, fake fixtures):** full `go test ./...` (one
  pre-existing failure only); `spec`, `deploy`, `tools`, `scripts`
  suites green; all v4/refusal/boundary tests green by name; `go vet`
  + `gofmt` clean; `go build -o /tmp/...` clean; §13 grep audits clean.
- **Race-tested:** `-race -p 1` on `spec`, `deploy`, `tools`: green.
- **Skipped (honest):** all DB-backed tests incl. the two named twins.
- **Not run:** Neon PG18 gate (no authorized environment); scratch-clone
  rehearsals (process claims, not tree evidence).
- **Live verification:** none (no live systems touched, per boundaries).

## 8. Verdict

**APPROVED WITH CONDITIONS.**

The six stages' code is sound: strict parsing/validation, bounded I/O,
verbatim provenance, fail-closed D6, v1-only execution gating, complete
authority inventory with no v4-accepting hole, legacy byte-preservation,
and untouched R0/S1/manifest contracts. No finding requires a code change
to the implementation itself.

Conditions (acceptance, not code repair):

1. Correct the §3 consumer record: fix the wizard/ row to its true
   disposition with file:line evidence, and disposition every remaining
   production `spec/` importer (genbuild, generate, testrun, server
   artifact paths, cmd/*, control/orchestrate, artifact_verify) as
   Implemented/Deferred-with-reason, with a pasted re-run sweep.
2. Neon PG18 gate: `TestSpecSaveRefusesV4`, `TestLoadV4SourceMessages`
   (plus the V4-F3 tenant-negative test) explicitly PASS via the
   approved disposable workflow. SKIP is not PASS.
3. D6 owner decision before any production v4 generation, workspace
   migration, or cutover activity.
4. V4-F2/V4-F4/V4-F5 dispositioned (fix, schedule, or owner-accept with
   rationale recorded).

## 9. Work that remains blocked

- Production v4 generation, workspace migration, v1→v4 cutover: blocked
  on D6 (+ landing zones: conversation-service UI, task-record
  execution, v4-native generation target — all nonexistent per plan).
- Deferred consumer rebinding (runner/approve/deploy/tools digests,
  dual-pin fields): blocked on D6 + landing zones.
- DB-gated tests: blocked on owner-authorized disposable Neon PG18 run.
- Undispositioned consumers (genbuild/generate/testrun/server/CLI):
  blocked on the corrected record (condition 1), then on D6/landing zones.
- Rotation-doc/D6-adjacent P3s and memory/runbook updates: unblocked
  paperwork, owner-scheduled.
