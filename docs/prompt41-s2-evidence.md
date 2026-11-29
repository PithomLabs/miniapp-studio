# S2 evidence — spec axes + capability/primitive split

## Built

- `spec/types.go`: four axis vocabularies (class A–D, risk
  none→irreversible, trust dry-run|confirm|autonomous, placement
  local|sprite|machine|hybrid); `CapabilityOp` gains the four
  optional fields; `EffectiveAxes()` with restrictive defaults
  (A/read/confirm/local); `AutonomousAllowed()` pure gate (risk
  none|read only); `BusinessSection` + `BusinessCapability`
  (id/title/description/uses); `BusinessView` OPS-safe
  projection + `BusinessViewOf`.
- `spec/primitives.go`: registry (`trigger`,
  `connector-operation`, `transform`, `condition`) +
  `ResolvePrimitive(kind:id)` against the spec. Kinds without
  v1 substrate (scheduling, retries, approvals, effects,
  data-access) are unregistered by design — using them errors.
- `spec/validate.go`: `EBusiness` code; per-op axis checks
  (unknown rejected; draft/reversible/irreversible reserved
  with explicit until-G-01 message; autonomous gate as defense
  in depth); `checkBusiness` (unique DNS-label ids, plain-
  English titles, non-empty/deduped/resolving uses).
- `spec/testdata/valid_invoice_review.json`: extended golden —
  op1 explicit axes (A/read/autonomous/local), op2 bare
  (defaults), 2 business capabilities with resolving mappings.
- Tests: `spec/axes_test.go` (explicit/defaults/gate-table/
  7 rejections/D5-pair), `spec/business_test.go` (valid/10
  rejections/view-leak/hash-participation),
  `runner/admission_business_test.go` (Admit carries axes +
  business + Revalidate).

## D9 naming deviation (deliberate, recorded)

D9's letter says a business `capabilities` section, but v1
already wires `capabilities` = connector operations (primitives
in addendum terms) across validator, interpreter, tools, and
fixtures. Renaming that key would break the v1 contract and
every golden. Resolution: new `business.capabilities[]` section
for user-visible outcomes; existing key untouched. Separation is
enforced structurally as D9 requires; only the key name differs.

## Admission note

No `runner/admission.go` change was required: Admit invokes
spec.Validate, so all S2 rules enforce at admission (and
Revalidate) automatically. Proven by the runner round-trip test.

## Gates (this session)

- `gofmt` clean; `go vet` clean; `go build ./...` green.
- spec, runner, tools, server, cmd/studio suites all PASS
  (fixture extension caused zero regressions).
