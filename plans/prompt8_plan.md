# MiniappSpec v4 Implementation Plan

Source directive: [plans/prompt53.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt53.md).
Binding contract: [plans/miniappspec_v4.md](/home/chaschel/Documents/go/miniapp-studio/plans/miniappspec_v4.md)
(479 lines, read in full). Status: proposed — no implementation
authorized; stop for owner approval.

## 1. Executive architectural verdict

MiniappSpec v4 is implementable without new systems, but the work
is 80% ownership reassignment and 20% schema. The current `spec/`
implementation is an 11-section execution manifest (identity, data,
UI, workflows, capabilities, business, policies, fixtures,
presentation, metadata) consumed by ~30 files across generation,
admission, execution, approval, bundling, deployment, testing, UI,
and server surfaces — plus versioned PG storage (`SaveSpecVersion`)
and hash-pinned approval/deploy/run bindings. v4 deletes all of
that from MiniappSpec and keeps only a flat conversation record.

Three structural findings shape everything below. First, no frozen
R0/S1 contract depends on MiniappSpec code (`r0/` imports nothing
local; its only consumers are `automation/` and `availability/`),
so the freeze holds untouched — the impact is conceptual
vocabulary alignment, not code. Second, the execution-class
question is a naming collision with a real core: `spec.ClassA–D`
(per-operation axes inside MiniappSpec) must go, while framework
`contract.ClassA/ClassD` (tool/manifest execution classes,
consumed by `runner/register.go`, `tools/register.go`, `w1pilot/`)
is a separate, unaffected concept; roadmap8's workflow
classifications survive independently of where any label lives,
but the label's post-v4 home needs an owner decision. Third,
`AGENTS_GUIDELINES.md` §2.3 ("MiniappSpec is the canonical
application specification") directly contradicts v4 and must be
revised by the owner, or no implementation can pass sign-off.

## 2. Current repository baseline

- HEAD `8df9d32 prompt52`, branch `main`; tree clean except the
  prompt53 input files and this plan (verified at write time).
- `spec/`: 11 non-test files (`types`, `validate`, `hash`,
  `path`, `primitives`, `display`, `inputs`, `jsonschema`,
  `read`, `required`, `doc`); `validate.go` ~990 lines is the
  largest single enforcement surface.
- ~30 consumer files import `spec/` (full list in §3);
  `miniappspec.json` is read/written by wizard, genbuild,
  generate, appops/appreview, deploy bundle/run, and artifact
  identity; no `miniappspec/v3` shapes exist anywhere in
  code — v3 is documentation only.
- `contract.MiniappManifest` lives in the external miniapp
  framework (`miniapp/contract/manifest.go`), consumed by
  `runner/register.go`, `tools/register.go`,
  `tools/artifact_verify.go`, `w1pilot/`, and
  `sandbox/conformance.go`.
- Conversation authority exists: `studio.conversations` /
  `studio.messages` tables (`store/migrations/000011_*`),
  `studio.conversation_stream` (`000014`), `tools/conversation.go`.
- Go toolchain per `go.mod`; gate set per AGENTS_GUIDELINES
  §8.4 (`gofmt`, `go vet`, `go build`, `go test -p 1`,
  race subset). DB baseline has a pre-existing conflict
  (memory: PG18 mandate; guidelines §8.3: PG19) — flagged
  in §12, not resolved here.

## 3. Existing schema and consumer inventory

v1 sections (`miniappspec.md` + `spec/types.go`): app, data, ui,
workflows, capabilities (+4-axis classification incl.
ExecutionClass), business, policies, fixtures, presentation,
metadata. All enums closed, strict decode, 1 MiB read cap,
canonical SHA-256 with approval/deploy/run binding.

| Consumer area | Files (evidence) | Reads | Disposition |
|---|---|---|---|
| Generation (write) | `wizard/wizard.go:254` (marshal+write), `genbuild/genbuild.go:113,395` (constructs docs), `generate/generate.go` (validate+provenance) | Full doc | Rewrite: generate v4 from conversation records only |
| Admission | `runner/admission.go:27` (`Admit`→`ValidatedSpec`) | Full doc + tenant | Rewrite: admit from task/approved-scope records, not spec |
| Execution | `runner/interpreter.go` (workflows/steps/queries), `runner/inputs.go`, `runner/dryrun.go` | Workflows, data, fixtures | Remove spec-driven execution; execution follows task records + app code |
| Approval | `approve/approve.go:50` (hash binding), `approve/review.go:27` (card render, trust modes) | Whole doc, capabilities, business view | Rebind digests to Studio records; card renders task state, not spec |
| Bundling/deploy/run | `deploy/bundle.go:63`, `deploy/run.go:59` (read+hash), `artifact/identity.go` (canonicalize) | File bytes + hash | Ship v4 as provenance artifact; digests from Studio records |
| Testing | `testrun/` (Fixture eval via `ValidatedSpec`) | Fixtures, workflows | Fixtures move with test harness; no spec fixture section |
| UI render | `render/` (Page/Component/Data) | UI + data sections | Remove; Studio UI reads conversation service + task state |
| Wizard input | `wizard/` (scaffold), `geninput/` (contract schemas) | Structure for prompts | Sanitized conversation context instead (human/agent distinguished) |
| Server/CLI/tools | `server/handlers_apps.go` (via `spec.*` tools), `tools/appspecs.go` (validate/get/save + `SaveSpecVersion`), `cmd/*` (read/validate CLIs), `control/orchestrate.go` (schema/validate) | Full doc lifecycle | New v4 tool verbs; versioned storage re-anchored to snapshots |
| Framework manifest | `runner/register.go`, `tools/register.go`, `tools/artifact_verify.go`, `w1pilot/`, `sandbox/conformance.go` + external `contract.MiniappManifest` | Manifest (separate concept) | Audit only: confirm no silent merge with v4; manifest stays owned by framework |
| Capability registry | `capability/` (framework class constants) | `contract.Class*` (not spec axes) | Untouched; document the naming distinction |

Indirect dependencies found by field-name sweep: `ExecutionClass`
constants outside `spec/` live only in framework-manifest
contexts (`runner/register.go:67`,
`tools/register.go:96`, `w1pilot/w1pilot.go:49`,
`capability/capability.go:107`); no other package branches on
spec's per-operation axes. `miniappspec.json` filename is
referenced by artifact, deploy, generate, and CLI paths above —
the v4 file keeps the canonical path per v4 §6.2.

## 4. Authority and ownership matrix

Each v1 responsibility moves to exactly one owner. No row may
answer "TBD" — unknowns become explicit owner decisions in §12.

| v1 responsibility | Post-v4 owner | Consumer disposition |
|---|---|---|
| App identity (id/slug/name/version) | Miniapp record in Studio DB + GitHub source (by DB relationship, not file) | `wizard/`, `generate/` stop writing identity sections; discovery reads Studio records |
| Owner/tenant anchor | Authenticated Studio context + Neon records (already the compare side) | All `app.owner` compares deleted; tenant from auth only |
| Data entities/queries | Miniapp application code + OpenAPI/test harness (per v3 direction, unchanged by v4) | `runner/interpreter.go`, `render/` query paths removed |
| UI pages/components | Outside MiniappSpec entirely (Studio conversation service for any transcript display) | `render/` UI rendering removed; `wizard/` stops authoring pages |
| Workflows/steps/triggers | Studio task/workflow records (orchestration) + app code (behavior) | `runner/` execution rewritten against task records; `spec.Workflow` input types deleted after migration |
| Capability operations + 4-axis classification | Capability registry (operations) + task/policy records (scope); framework `contract.*` classes stay separate | `approve/PermissionsOf` recomputed from task scope; `genbuild/` stops emitting ops; class constants audited for the naming collision |
| Business capabilities/views | Miniapp implementation + tests | `BusinessViewOf` + OPS/DEV split deleted with the section |
| Policies/roles/limits/confirm | Studio policy/authorization + app server code | Policy checks re-anchored; `confirm` step semantics move to durable approval records |
| Fixtures | Test harness + app tests | `testrun/` fixture eval re-anchored to harness-owned fixtures |
| Presentation tokens | Deleted outright (no owner needed) | Remove |
| Metadata/provenance/hash | Studio artifact/provenance records (external digests) | `ContentHash` callers migrate to record digests; self-hash field deleted |
| Conversation evidence (new) | v4 file (snapshot) of `studio.conversations/messages` | New v4 reader/writer; `geninput/` consumes sanitized context |

## 5. Frozen-contract impact assessment

- **R0 (`r0/doc.go`, `r0/core.go`, `r0/policy.go`): NO CODE
  IMPACT.** Verified: `r0/` imports nothing local; its only
  in-repo consumers are `automation/` and `availability/`.
  No MiniappSpec type, field, or behavior flows into or out
  of frozen contracts. Conceptual alignment only: R0
  `IdentityHuman`/`IdentityAgent` vs v4 `speaker`
  `human`/`agent` use compatible vocabularies — no change
  required on either side. No unfreeze request.
- **Roadmap8 + workflow classifications: REAL CONFLICT,
  OWNER DECISION REQUIRED.** `roadmap8_plan.md` classifies
  workflows A–D, and `spec.CapabilityOp` carries those axes
  in MiniappSpec today; v4 §8 explicitly excludes execution
  classes from the file. The workflow classifications
  survive (they describe operations, not the spec), but the
  label's post-v4 home (task records? capability registry?)
  must be chosen explicitly — see §12.
- **`contract.MiniappManifest` (external framework): NO
  CHANGE.** Audited as a separate execution contract per
  v4 §11.2; consumers (`runner/register.go`,
  `tools/register.go`, `tools/artifact_verify.go`,
  `w1pilot/`, `sandbox/conformance.go`) keep working
  against it. Explicitly forbidden: merging manifest
  fields into v4 or vice versa.
- **AGENTS_GUIDELINES.md §2.3: DIRECT CONTRADICTION.**
  "MiniappSpec is the canonical application specification"
  cannot stand alongside v4. The guideline must be revised
  by the owner before implementation sign-off; until then
  no implementation can satisfy §11's "locked architecture
  intact" checkbox. Recorded as owner decision §12.
- **AMDP-001 (AGENTS_PROTOCOL.md): COMPATIBLE.** No
  MiniappSpec-field dependence; its CLI-canonical, evidence,
  and auth rules support the v4 shape. No change needed.
- **R4 frozen architecture:** v4 touches none of the
  R4-frozen subjects (issue-driven workflow plan); note it
  in the decision log, no unfreeze request.

## 6. V1/v3-to-v4 migration design

- **Sources:** v1 = implemented `spec/` + `miniappspec.md`;
  v3 = `miniappspec_v3.md` design doc only (verified: no
  `miniappspec/v3` shapes or `apiContract` fields exist in
  code). There is no v3 implementation to migrate — only
  v1 files plus the v3 design doc to retire/annotate.
- **Generation:** v4 snapshots generate exclusively from
  `studio.conversations` / `studio.messages` (+ stream),
  copying IDs, actor IDs, timestamps verbatim; multi-
  conversation packaging per v4 §6.3 with deterministic
  order; association from Studio project/task records.
- **Redaction:** platform secret detection before write,
  `[REDACTED]` marker preserving message ID + surrounding
  intent; meaning-altering cases flagged for authorized
  review, never guessed.
- **Missing history:** honest `unavailable` in the external
  migration record; legacy file preserved; nothing
  fabricated from descriptors, code, or summaries.
- **Legacy preservation:** v1 files stay byte-identical and
  recoverable; non-empty removed sections are enumerated
  per file in the migration report; no lossy "conversion".
- **Rollout:** v4 reader + full test suite lands first;
  generator switches per-app only after its snapshot
  validates and associates correctly; v1 readers stay
  until cutover is approved; never interpret v1 bytes
  as v4 (version gate fails closed).
- **Digest continuity:** v1 `ContentHash` bindings in
  approve/deploy/run migrate to Studio-record digests of
  v4 bytes; transition plan (dual-pin window vs cutover)
  is an owner decision in §12. Binding constraint (D3
  amendment): the v4 digest identifies the exact
  conversation snapshot, nothing more — approval binds to
  Studio's approved task and scope, deployment binds to
  the approved executable artifact, and execution is never
  authorized by any MiniappSpec digest. Dual-pin is
  permitted for historical traceability only; the three
  identities stay distinct even during migration.
- **Rollback:** re-point consumers to v1 readers (retained
  until cutover approval); v4 files ignored; migration
  report records the revert point.

## 7. Ordered implementation units

Dependencies flow strictly downward; no unit starts until its
predecessors' exit criteria hold.

- **Stage 1 — v4 read/validate core.** New `spec/v4*`
  files: flat types, strict decode (unknown fields, wrong
  versions, duplicates where detectable, empties, oversize
  refuse), bounded secure I/O, round-trip serialization.
  Depends on: §12 owner decisions 1–2 (guideline revision
  may gate sign-off, not code). Exit: v4 §15 reader +
  serialization suites green.
- **Stage 2 — Generator + provenance.** Conversation-record
  reader, verbatim field copying, chronological + packaging
  order, redaction pipeline, external migration record
  writer. Depends on: Stage 1. Exit: intent-fidelity and
  provenance suites green on real conversation fixtures.
- **Stage 3 — Consumer migration wave 1 (read-only).**
  `render/`, `wizard/`, `geninput/`, discovery paths move
  to conversation service / approved task context; v1
  read paths deprecated but retained. Depends on: Stage 2.
  Exit: no wave-1 consumer imports v1-only `spec/` types
  (grep audit).
- **Stage 4 — Consumer migration wave 2 (authority-bearing).**
  `runner/` admission + execution, `approve/` bindings,
  `deploy/`/`run` digests, `tools/` spec-version storage
  re-anchored per §4; boundary tests prove v4 authorizes
  and executes nothing. Depends on: Stage 3 + digest
  decision (§12). Exit: authority test suite green.
- **Stage 5 — Manifest + contract reconciliation.**
  `contract.MiniappManifest` relationship audit finalized;
  R0 confirmation re-run; guideline revision proposal
  drafted for owner; v3 design doc retired/annotated per
  owner choice. Depends on: Stage 4. Exit: §5 items all
  closed or owner-deferred with dates.
- **Stage 6 — Rollout, legacy, docs.** Migration tooling
  run per §6; legacy readers placed in deprecated-but-
  retained state; docs/memory/runbooks updated; rollback
  rehearsed on a scratch copy. Depends on: Stage 5.
  Exit: §13 gate below.

## 8. Exact proposed files and responsibilities

- New: `spec/v4.go` (flat v4 types), `spec/v4validate.go`
  (strict validation), `spec/v4io.go` (bounded secure
  read/write + canonical serialization), plus matching
  `*_test.go` — mirroring the small-file precedent
  (`hash.go`, `path.go`, `primitives.go`).
- New: generator module (location decided in Stage 2 from
  the conversation-access layer actually used — candidate:
  `tools/` alongside `SaveSpecVersion`, not `spec/`, since
  generation is orchestration, not schema).
- Modified, per consumer: `render/`, `wizard/`, `geninput/`,
  `genbuild/`, `generate/`, `runner/*`, `approve/*`,
  `deploy/bundle.go`, `deploy/run.go`, `artifact/`,
  `testrun/`, `tools/appspecs.go`, `tools/artifact_verify.go`,
  `server/handlers_apps.go`, `cmd/*` CLI surfaces,
  `control/orchestrate.go` — each change section-scoped to
  its §4 row, no drive-by refactors.
- Untouchable without separate approval: `r0/*`, frozen
  migration history, `AGENTS_GUIDELINES.md` (owner revises),
  the external miniapp framework module, production data.

## 9. Test strategy and acceptance criteria

Organized by prompt53 §8's five required categories, cases
drawn from v4 §15 (no invented requirements):

- **Intent fidelity:** verbatim human/agent content incl.
  whitespace/attribution; order preservation incl.
  duplicates; multi-conversation association; failure on
  spec-shaped files masquerading as v4.
- **Provenance:** generated-only-from-records proof
  (synthetic conversation → byte-expected snapshot);
  redaction marker + meaning-flag behavior; missing
  history → honest `unavailable`.
- **Security:** strict-decode matrix (unknown fields,
  wrong versions, duplicates, empty, oversize,
  control-char, overlong IDs); no command parsing of
  content; file-permission + redaction + no-log-content
  checks; tenant-confusion negatives.
- **Consumer boundaries:** per-migrated-consumer tests
  proving the v4 file authorizes/executes nothing (approval
  without Studio record fails; execution without task
  fails); old entry points reject v4-shaped input.
- **Migration:** legacy files byte-identical post-run;
  non-empty-section enumeration matches independent
  recount; rollback re-point works on scratch copy;
  digest continuity end-to-end (v1 binding → Studio
  record → v4 snapshot, all three linked).
- Proof standard: AGENTS_GUIDELINES §8 gates
  (`gofmt`, `go vet`, `go build`, `go test -p 1`,
  race subset); DB-backed cases need an approved
  disposable environment or stay honestly outstanding.

## 10. Security and tenant-isolation requirements

- Threat model: hostile or malformed v4 file (copied,
  edited, supplied by third parties); oversized/poisoned
  content; confused-deputy actor IDs; cross-tenant
  conversation injection; redaction bypass via encoding.
- Every generator/reader path gets the AGENTS_GUIDELINES
  §3.2 identity/permissions treatment: authenticated
  tenant context at snapshot creation AND at each use;
  no trust in file-resident identity claims.
- Permission matrix required for: generate, read,
  associate, migrate, rollback operations × owner /
  service / agent actors.
- Fail-closed everywhere: unknown versions refuse,
  oversize refuses, ambiguous authorship refuses,
  missing records report unavailable.

## 11. Rollback and legacy compatibility

- v1 readers and `spec/` v1 types stay until cutover
  approval; removal is its own later proposal, never part
  of migration stages.
- Rollback procedure: re-point migrated consumers to v1
  readers (single revert commit over the Stage 3–4 range),
  ignore v4 files, confirm via the pre-cutover test suite.
- Compatibility: v1 files remain valid v1 (reader
  retained); v4 files are only produced from real
  conversations; mixed estates supported during rollout
  by explicit version dispatch, never sniffing.

## 12. Risks and owner decisions (all resolved 2026-12-01)

- **D1 (was blocking sign-off): RESOLVED — owner approved
  the §2.3 replacement draft as-is.** AGENTS_GUIDELINES.md
  itself is still unmodified (owner applies the edit);
  implementation sign-off unblocked once applied.
- **D2: RESOLVED — task/policy records.** Execution-class
  labels live with task and policy records, which already
  describe operations; explicitly not a new manifest and
  not the capability registry.
- **D3: RESOLVED — dual-pin window approved** (v1 hash +
  v4 record digest for one release, then cutover),
  under the binding constraint: v4 digest = snapshot
  identity only; approval binds task+scope, deployment
  binds executable artifact, execution never derives
  authority from a spec digest — even mid-migration.
- **D4: RESOLVED — annotate v3 doc as superseded-by-v4**
  with pointer; file kept for history.
- **D5: RESOLVED — PG18 per mandate.** DB-backed test
  claims use the provisioned project default; framework
  compatibility re-proof on a scratch branch stays
  required; guidelines §8.3 noted as stale on this point.
- **D6 (added during implementation 2026-12-01): human
  actorId has no source record — UNRESOLVED, owner
  decision required.** Agent actorIds resolve via
  stream→builds `agent_kind`; human messages carry no
  recorded author anywhere in the tree. The generator
  fails closed naming the record. Options: (a) add actor
  tracking migration (schema change, separate approval);
  (b) amend v4 to allow explicitly-unavailable actorIds
  with provenance notes; (c) owner names an existing
  source if one was missed. Production v4 generation
  is blocked until D6 resolves; all fixture-based work
  is unaffected.

### Execution notes (added during implementation)

- **Stage 3 adjusted scope (structural finding):** the
  v1 consumers cannot migrate to systems that do not
  exist yet (no conversation-service UI, no task-record
  execution, no v4-native generation target while D6 is
  open). Executed instead: delete verified-dead `render/`,
  verify `geninput/` already clean, and record the
  remaining consumer migrations as pending on D6 plus
  landing-zone designs. The wave-1 grep audit below
  reflects this boundary rather than the original
  import-severing exit.
- **Stage 4 adjusted scope:** authority paths (`runner/`,
  `approve/`, `deploy/`, `tools/` storage) keep their v1
  bindings until D6 + landing zones resolve; this stage
  hardens every authority gate to reject v4-shaped input
  (fail closed at version dispatch) with boundary tests
  proving v4 authorizes/executes nothing anywhere, plus
  the no-regression proof that v1 authority behavior is
  byte-identical. Dual-pin field work is deferred past
  D6: without generatable v4 data its paths would be
  untestable dead code. Full rebinding awaits the same
  unblock.
- **RISK:** missed consumer (mitigated: dual sweep +
  sample re-verification in §3 methodology).
- **RISK:** conversation-record gaps (IDs/authorship/
  timestamps) discovered mid-migration — fail the
  affected app's migration honestly, never synthesize.
- **RISK:** scope creep into replacement manifests or
  registry redesigns — rejected by §4 dispositions;
  any new-manifest proposal needs its own approval.

## 13. Final implementation acceptance gate

All of: v4 §16's eleven bullets hold (file valid per
§2/§5, consumers correct, authority intact, legacy
recoverable, report complete); every §4 row implemented
or owner-deferred with a date; full gate suite green
incl. race subset; grep audits (no v1-type imports in
migrated consumers, no secret echoes, no sniffing)
clean; diff review confirms only listed files changed;
DB-backed suites green on the approved environment or
honestly outstanding with exact rerun commands;
completion report delivered (path + line count,
decisions, evidence, blockers, live-vs-stubbed split)
— then stop for approval. No commit or publish without
a separate explicit instruction.
