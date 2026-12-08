# Prompt50 Phase 2 checkpoint: conditional-rule classification

Mandatory review checkpoint: every kind-conditional GenerationInput
rule classified as business semantics, structural (move to builder),
or input integrity. Method: enumerated all 14 kind-conditional
`add()` sites in `geninput/geninput.go` (`checkInputStep`,
`checkInputComponent`) plus the already-moved inventory.

## 1. Business semantics — RETAIN (all 14 conditional rules)

These VALUES determine application behavior. No default exists that
isn't guessing; moving any of them to the builder would violate the
no-guessing prohibition.

| # | Rule | Why the model must decide it |
|---|---|---|
| S1 | connector-read requires ref | Which capability to call — the integration design itself |
| S2 | connector-read requires path | Which endpoint/shape — defaults would invent API surface |
| S3 | transform requires inputs | Data-flow wiring — auto-wiring invents dependencies |
| S4 | transform requires output | Downstream refs name it — invented names break the model's own references |
| S5 | branch requires condition | Control-flow logic — no meaningful default |
| S6 | bounded-loop requires inputs | What to iterate — guessing invents data flow |
| S7 | bounded-loop requires output | Same as S4 |
| S8 | notify/finish/confirm require message | User-facing content — must be authored, never defaulted |
| C1 | table/record/metric/chart/permissions require binding | What data the UI shows — the presentation design |
| C2 | table requires columns ≥1 | Which fields render — subsetting is a content decision |
| C3 | form/action-button require action | Which workflow fires — inventing it rewires the app |

Verification for each: the negative test names the rule; removing
the rule from validation would let a meaningless input pass (e.g. a
message-less finish, a binding-less table). No rule here reproduces
a MiniappSpec REPRESENTATION requirement — all constrain model
CHOICES. None moved.

## 2. Structural — ALREADY in the builder (evidence the split is real)

These were never put in GenerationInput. Each is decided by
deterministic construction, documented defaults, or CLI context:

| Concern | Owner | Mechanism |
|---|---|---|
| Step ids | Builder | Positional s1/s2/... (no model decision) |
| maxIterations bound | Builder | Platform default constant (safety bound, not business) |
| schemaVersion | Builder | `spec.SchemaVersion` const |
| appVersion | CLI context → builder stamps | `BuildContext.AppVersion`, default "1.0.0" |
| App slug | Builder | Deterministic slugify of AppID |
| Trigger | Builder | Always `{type:manual}` (only admitted value) |
| Section nesting/assembly | Builder | Go struct construction |
| Fixture scaffolding | Builder | Minimal smoke fixture when model adds none |
| Policies | Builder | Deny-all-writes default |
| Presentation | Builder | Light-theme default |
| Metadata/provenance | Builder + orchestrator | Stamped, never model-written |

## 3. Input integrity — RETAIN in GenerationInput

Unconditional shape rules that prevent ambiguous/invalid model
decisions: strict decode, unknown-field rejection, identifier/slug/
path shapes, enum membership (7 step kinds, 10 component kinds, 7
field types, 8 filter ops, 3 input kinds), non-emptiness
(capabilities/workflows/steps/fields/components), duplicates,
size bounds. These cost the model nothing when it decides well
and fail fast with paths when it doesn't.

## 4. Metric caution (per the approval)

Validator `add()`-site counts (126 spec vs 40 geninput) measure
ENFORCEMENT SURFACE, not model reasoning load. The honest
comparison: representation decisions (nesting, versions, ids,
defaults — 100% builder-owned now) vs semantic decisions
(preserved above — the model still chooses WHAT the app does).
Reasoning load is intentionally PRESERVED; transcription burden
is what fell (~31% structural dimensions). No claim is made that
the model thinks 68% less — only that it can no longer fail on
plumbing.

## 5. Checkpoint verdict

Classification complete: 14/14 conditional rules are business
semantics (retain), 0 movable without guessing, 11 structural
concerns already builder-owned, integrity rules retained.
Proceeding to builder implementation under the authorized Phase 2
conditions. If review disagrees with any row above, that row —
not the architecture — is the unit of rework.
