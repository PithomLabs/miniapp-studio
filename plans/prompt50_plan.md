# Prompt50 plan: intent-driven generation (deterministic Go builder)

## 0. Position

The architectural direction is approved in principle; this plan
reworks PromptShape to reflect it. Per the directive, NO
implementation, live dispatch, or model spend happens until THIS
plan is explicitly approved. The decisive build-vs-keep question is
answered by evidence in §12, with the comparative evaluation (§10)
as the binding decider — not by preference.

## 1. Current architecture (repo evidence)

```
CLI app generate --delegate (cmd/studio/delegate.go:106)
  → control.OpGenerateDispatch {AppID, Intent(raw), Model, Owner}
    → opDispatch (control/ops.go): prompt wrap (generate.BuildPrompt)
      → runGeneration loop (control/orchestrate.go): initial + 2 corrections
        → Launcher.Run → agent → miniappspec.json (COMPLETE spec from LLM)
        → spec.Validate per turn; provenance JSONL-adjacent .json records
  → CLI re-validates → writes workspace miniappspec.json
```

Parallel local path (unchanged by this plan unless stated):
`app generate` direct + `wizard` → `generate.Generate` with gateway
adapter (`cmd/studio/appgenerate.go:104`, `wizard/wizard.go:93,143`).

Proven failure mode: 7 consecutive shape violations across 6 owner
cycles (`schema`, `id`, `inputs`, `transform`, `method`,
bare-string `input`, `business`-as-array). Each fixed correctly;
each revealed the next unconstrained surface. Root cause per the
architectural decision: a strict machine contract reconstructed
from prose is the wrong reliability strategy.

## 2. Proposed architecture

```
CLI app generate --delegate (UNCHANGED surface)
  → control.OpGenerateDispatch {AppID, Intent(raw), Model, Owner} (UNCHANGED wire shape)
    → opDispatch → runGeneration loop (SAME budgets/provenance/stages)
      → per turn: Launcher.Run with GenerationInput-oriented prompt
        → agent writes generationinput.json (SMALL contract)
        → strict-decode + validate GenerationInput (NEW)
        → invalid → correction feedback (SAME loop mechanics, retargeted)
        → valid → Go Builder → MiniappSpec (NEW, deterministic)
          → spec.Validate (UNCHANGED authority)
          → builder-output-invalid ⇒ FAIL IMMEDIATELY + investigate
            (never ask the model to repair Studio's defect)
      → provenance record gains input digests + builder version
  → CLI re-validates MiniappSpec (UNCHANGED) → writes workspace
```

What moves: the LLM's deliverable (full spec → GenerationInput)
and one new deterministic stage (builder). What does not move:
envelope (additive fields only), op surface, launcher/spool/units,
budgets, provenance store, governance, strict decoding.

## 3. GenerationInput contract proposal (draft for Phase 1 review)

Typed Go structs, strict JSON decoding, unknown-field rejection,
explicit required/enum tables mirroring the `spec/required.go`
pattern (table + removal cross-check test, never omitempty
inference). Machine-readable schema generated from the Go source
(same generator pattern as `spec/jsonschema.go`, golden-pinned).

```go
// Package geninput (new; name TBD in Phase 1).
type GenerationInput struct {
    Capabilities []InputCapability `json:"capabilities"` // ≥1
    Workflows    []InputWorkflow   `json:"workflows"`    // ≥1
    Data         []InputEntity     `json:"data,omitempty"`
    UI           []InputPage       `json:"ui,omitempty"`
    Connections  []InputConnection `json:"connections,omitempty"`
}
type InputCapability struct { // business outcome, plain language
    ID    string `json:"id"`    // slug; builder validates shape
    Title string `json:"title"`
    Uses  []string `json:"uses"` // primitive refs; builder resolves+validates
}
type InputWorkflow struct {
    ID    string      `json:"id"`
    Steps []InputStep `json:"steps"` // ≥1
}
type InputStep struct {
    Kind      string            `json:"kind"` // closed enum (7 step types)
    Ref       string            `json:"ref,omitempty"`     // capability/connection/binding target
    Path      string            `json:"path,omitempty"`    // connector-read path template
    Message   string            `json:"message,omitempty"`
    Condition string            `json:"condition,omitempty"`
    Inputs    map[string]string `json:"inputs,omitempty"`  // name→kind for run values
    Output    string            `json:"output,omitempty"`
}
type InputEntity struct { // data mapping
    Name string `json:"name"`; Fields []InputField `json:"fields"`
    SourceCapability string `json:"sourceCapability"`; SourceEntity string `json:"sourceEntity"`
}
type InputPage struct { // UI intent
    Title string `json:"title"`; Path string `json:"path"`
    Components []InputComponent `json:"components"` // {kind,title,binding?}
}
type InputConnection struct { ID string `json:"id"` } // logical only; never secrets/URLs
```

Deliberately ABSENT (builder-owned): versions, slugs derived from
ids, nesting/section assembly, defaults (timeouts, limits,
placements), identifier canonicalization, cross-reference indexes,
provenance stamping. Model-controlled semantics stay explicit:
capability selection, step kinds/order, bindings, messages,
conditions, UI composition, data mappings.

Size check (stop-condition gate): the contract MUST demonstrate itself as
substantially smaller across ALL of these dimensions vs MiniappSpec
(struct count alone is insufficient — broad structs could game it):
struct count, total nested properties, enum variant count,
conditional field-combination count, and semantic-validation-rule
count (each enumerated from code, not estimated). If Phase 1 cannot
get below ~40% on every dimension, STOP per §15.

## 4. Exact MiniappSpec field ownership

| MiniappSpec area | Owner | Notes |
|---|---|---|
| app.id/slug/name/appVersion/owner | CLI request + builder stamps | Never model-chosen ids |
| metadata.schemaVersion, contentHash | Builder (const + computed) | Model never sees versioning |
| business (OBJECT `BusinessSection{capabilities[]}`, never an array) | Builder constructs the section object always; model supplies capability semantics via InputCapability{id,title,uses[]} → `BusinessCapability` elements; builder validates `uses[]` resolution | The `business`-as-array class dies structurally: the model has no representation decision here. Regression test asserts serialized `business` is always an object (plus a negative: model input cannot express the array shape at all) |
| workflows[].id/trigger/inputs/steps | Structure: builder; semantics: model via InputWorkflow | Kind enum enforced at GenerationInput decode |
| capabilities[].* | Builder constructs from Connections + workflow refs; method/effect consts | Model names refs only |
| data/entities/queries | Model mappings via InputEntity; builder assembles + validates | |
| ui/pages/components | Model composition via InputPage; builder assembles + validates matrix | |
| policies | Builder defaults (deny-all writes) unless model selects from an explicit allowlist (TBD Phase 1) | |
| fixtures | Builder minimal smoke fixture; model may add named cases (TBD) | |
| presentation | Builder default | |
| provenance (record, not schema) | Orchestrator (existing JSON records + input digests + builder version) | |

Full per-field table is a Phase 1 deliverable; anything ambiguous
defaults to BUILDER-owned with a documented default (model must
never guess structure).

## 5. Builder interface and dependency map

```go
// Package genbuild (new): deterministic MiniappSpec construction.
func Build(in geninput.GenerationInput, ctx BuildContext) (*spec.MiniappSpec, []BuildError)
type BuildContext struct {
    AppID, Owner, ContractVersion string
    GeneratedAt time.Time // explicit: no hidden clock reads
    IDSalt string         // explicit: no hidden randomness
}
```

- Pure function of (input, context): byte-identical output for
  identical inputs (determinism test with fixed clock/salt).
- The builder does NOT self-validate: one authoritative
  `spec.Validate` call lives in the orchestrator after building.
  Builder constructs; orchestrator validates; a failure there is
  classified `builder_error` (builder defect, investigate, never
  model-retry).
- Returns typed errors naming the offending input path; NEVER
  coerces, drops, or invents (each prohibition from §5 of the
  directive gets a negative test: invalid op → error not
  substitution; unresolvable binding → error not invention).
- Depends on: `geninput` (validated input), `spec` (types +
  `spec.Validate` for self-check before return — builder output
  that fails validation is a BUILDER DEFECT error, distinct
  code), nothing else. No imports from control/gateway/server
  (no cycles by construction; verified by `go list` test).
- Callers: `control` orchestrator only. `wizard` and direct
  `generate.Generate` keep the current path until the
  evaluation decides (migration §8).

## 6. Validation and failure boundaries

1. GenerationInput strict-decode + validate (new
   `geninput.Validate`: required/enums/constraints + semantic
   checks the builder needs: refs resolve, kinds closed).
2. Correction loop operates HERE (initial + 2, complete
   replacement inputs, exact diagnostics back).
3. Builder constructs (pure; defect ⇒ fail immediately, code
   `builder_error`, investigate — never model-retry).
4. `spec.Validate` on builder output (unchanged authority;
   failure ⇒ builder defect, same handling).
5. Existing CLI re-validate + governance/admission/review/
   approval/release (UNCHANGED; repaired-or-built artifacts
   get identical treatment — explicit test).

Failure table = directive §7 table, implemented as envelope
codes: existing `validation` reused for GenerationInput
exhaustion? NO — distinguish: `input_validation` (new,
additive) for GenerationInput failures vs `validation` for
MiniappSpec failures. Builder defects: `builder_error` (new).
All other mappings unchanged.

## 7. Correction-loop changes (surgical)

Retarget, don't rebuild: `control/orchestrate.go` loop mechanics
(turns, budgets, timeouts, provenance, stage errors) stay;
per-turn-validate switches from `spec.Validate(artifact)` to
`geninput.Validate(input)`; `BuildCorrectionPrompt` gains an
input-mode (diagnostics + prior INPUT + generated INPUT schema);
success path runs builder → `spec.Validate` → governance as §6.
Launcher prompt switches to the GenerationInput instruction +
skeleton (skeleton = minimal valid GenerationInput, validated by
its own test, mirroring `TestSkeletonValidates`).

`generate.BuildPrompt` (full-spec) is RETAINED for the direct/
wizard path during evaluation (both paths must exist for the
comparative study), marked legacy-pending-evaluation.

## 8. Provenance changes (additive JSON fields)

Record gains: `inputContract` (version), `inputAttempts[]`
(per-turn input digests + diagnostics), `builderVersion`
(content hash of builder inputs? NO — builder code version
constant, explicit), `miniappspecDigest`, outcome vocabulary
extended: `input_first_pass`, `input_recovered`,
`input_failed`, `builder_failed`, `spec_invalid` (builder
defect signal), `admitted`(=governance handoff, outcome of the
dispatch is success; governance verdict stays in governance
records). Old readers ignore new fields. No MiniappSpec change.

## 9. Regression and comparative testing strategy

- Test A (GenerationInput): valid first-attempt; invalid JSON;
  missing required; unknown field; bad op/binding; bounded
  correction incl. multi-diagnostic feedback completeness;
  exhaustion with full trace; byte/timeout/artifact ceilings;
  provenance field assertions incl. no-prompt/no-secret scan.
- Test B (builder): minimal→complete construction incl.
  `business`-object regression (the retained live failure as a
  fixture: model can no longer even express the bad shape);
  nested structures; required sections; identifier/reference
  validity; determinism (fixed clock/salt ⇒ byte-identical);
  digest behavior; all seven no-repair prohibitions as
  negative tests.
- Test C (authority preserved): builder output through
  UNCHANGED `spec.Validate`; invalid input never reaches
  builder (assert constructor uncalled — spy or coverage);
  injected builder defect surfaces as `builder_error` with
  zero model retries; invalid spec never reaches governance
  (admission spy).
- Test D (governance unchanged): existing ~35-test suite
  untouched + one end-to-end: built artifact through
  admit→review→approve→release-eligibility identical to a
  legacy artifact.
- Comparative eval harness (owner-run, separately
  authorized): stratified intents (existing 30-trial design),
  dual-path capable (legacy full-spec vs intent-driven) for
  the §12 metric table + semantic-correctness human review.

## 10. Migration and backward compatibility

- Wire/API: `OpGenerateDispatch` payload UNCHANGED (intent
  still crosses; the server decides the generation strategy).
  Strategy selection: server-side flag/config (default TBD in
  Phase 1 — legacy until evaluation passes), NOT a client
  parameter (prevents split-brain callers).
- Envelope: additive fields only (`attempts`/`repaired` exist;
  add `strategy` + input-attempt counters).
- `wizard`/direct path: untouched during evaluation; migrates
  only on a positive decision with its own plan.
- Rollback: strategy flag back to legacy; no data migration
  (provenance records are versioned JSON; readers tolerate
  both shapes).
- No DB migration. No new dependencies (stdlib only).

## 11. Implementation phases, gates, risks

- Phase 1 (repo-only): `geninput` contract + validation +
  schema + golden + removal cross-check (mirroring the
  `spec/required.go` pattern that already works) + contract
  review gate. STOP-GATE: size/complexity check (~40% rule),
  circular-import check, stop-condition review (§15 items
  1–6). Estimated largest phase.
- Phase 2 (repo-only): builder + per-field ownership table as
  code + Test B + no-repair negatives. STOP-GATE: any
  guessing detected ⇒ redesign, not patch.
- Phase 3 (repo-only): orchestrator retarget + provenance
  extension + envelope additions + Tests A/C/D + full gates.
- Phase 4 (owner-terminal, separately authorized): eval
  harness + 30-trial dual-path study + semantic review +
  decision record. STOP-GATE: §15 item 7 (no material
  improvement ⇒ keep legacy, retire the branch).

Risks: (1) GenerationInput creeps toward MiniappSpec size —
  mitigated by the 40% gate + per-field ownership defaulting
  to builder. (2) Builder silently encoding business guesses —
  mitigated by no-repair negatives + review of every default.
  (3) Eval cost/time — bounded intents, stated spend ceiling,
  owner-approved batch. (4) Two-path maintenance during eval —
  time-boxed; decision record retires one path.

## 12. Decisive recommendation (evidence-based, decision gated on eval)

On repository evidence alone, RECOMMEND the intent-driven
direction: 7 independent shape failures in the full-spec path
demonstrate that prose-reconstructed strict contracts do not
converge, while every deterministic Go surface (validation,
spool, dispatch, digests) has proven exactly testable. The
`business`-as-array class becomes structurally impossible
rather than merely instructed-against — the strongest form of
fix available.

The recommendation is CONDITIONAL on the Phase 4 eval: if
GenerationInput-first-pass + recovered rates do not materially
beat legacy final-pass rate at comparable-or-lower spend, or
semantic review finds builder-blunted applications, the honest
outcome is to keep the PromptShape loop and retire this branch.
The eval — not this plan — makes the final call.
