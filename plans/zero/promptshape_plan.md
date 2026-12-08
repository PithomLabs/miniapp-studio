# PromptShape plan: bounded contract-driven generation (reply §4)

## 0. Recon findings (constrain the design)

- `spec` is a dependency leaf (stdlib only): `control` can import
  it for orchestration-side validation with zero cycle risk.
  `control` already imports `generate` (prompt builder).
- Receipts (`receipts/`) require a pgx pool the control plane
  does not have. Generation provenance therefore persists as
  local append-only JSONL under service state
  (`/var/lib/miniapp-studio/generations/<gen-id>.json`), written
  by the orchestrator — durable, no new infra, doctor-verifiable.
  No MiniappSpec schema change (forbidden).
- The proxy audits per-call `req_bytes`/`resp_bytes` but has no
  token/pricing model. Spend ceilings are therefore BYTE
  ceilings, honestly labeled (no dollar fiction without a
  pricing table).
- The live `business`-as-array artifact bytes were never
  persisted (CLI-side validation failed before writing). The
  agent's copy survives in its workdir — retrieve the exact
  bytes owner-side for the regression fixture (step in §3);
  fall back to a reconstructed equivalent only if unrecoverable.

## 1. Orchestrator (control plane, adjacent to the validator)

Location: `control/ops.go` `opDispatch` (the trusted Studio-side
generation boundary — NOT the CLI, NOT the agent session).

Loop (initial + max 2 corrections):

1. Build prompt (initial: `generate.BuildPrompt`; corrections:
   `generate.BuildCorrectionPrompt` — full prior artifact +
   exact `spec.Error` diagnostics + generated schema excerpt;
   see §2).
2. Dispatch via the existing `Launcher` (new job id per turn;
   existing timeout/cancel/digest semantics unchanged).
3. Launcher/execution/collect failures: return classified
   STAGE error immediately — NEVER retried (infrastructure,
   auth, and policy failures are non-retryable by rule).
4. `spec.Validate` the collected bytes server-side.
   - Valid → return artifact + provenance record id.
   - Invalid + turns remain → next correction turn.
   - Invalid + budget exhausted → `validation` failure with
     the COMPLETE diagnostic trace (every attempt's errors).
5. Enforce the budget BEFORE each turn: attempts ≤ 3 total,
   cumulative proxy bytes ≤ configured ceiling, overall
   deadline, artifact size bound. Exhaustion fails closed
   with the trace (a distinct `budget_exhausted` marker, not
   `internal`).

Provenance record per generation (JSONL, outside MiniappSpec):
generation id, app/owner, model/provider, contract version
(`spec.SchemaVersion`), attempts[] {job id, artifact digest,
diagnostics, byte counts}, outcome (first-pass / recovered /
failed), timestamps. Never prompts, never secrets, never the
artifact bytes themselves (digests only).

Envelope (additive, backward compatible): `attempts`,
`repaired` (bool) alongside the existing validated result —
the explicit generation-vs-validation distinction. First-pass,
recovered, and final-failure are separately observable.

## 2. Machine-readable schema (generated, never hand-written)

- `spec/jsonschema.go`: reflection-based JSON Schema (draft
  2020-12 subset) generated from the canonical Go structs +
  json tags. Single source of truth = Go code.
- Consistency tests: (a) schema regenerates byte-identically
  (checked-in golden), (b) every valid corpus fixture validates
  against the schema (needs a JSON-Schema evaluator in tests —
  stdlib-only: implement the DRAFT SUBSET the generator emits,
  not a full evaluator; ~200 lines for type/enum/required/
  properties/items), (c) known shape violations (top-level
  extras, `business`-as-array, bare-string input) are rejected
  by the schema.
- Documented boundary: JSON Schema expresses SHAPE only.
  Semantic rules (bindings resolve, identifiers unique, secret
  scan, hash binding) stay Go-only; `spec.Validate` remains
  the sole authority and runs on every attempt regardless.
- Usage: skeleton stays on the initial turn (working, cheap);
  the full generated schema ships ONLY on correction turns
  (bounded ~15KB; measured in eval). Rationale: corrections
  are where shape precision pays; initial-turn bloat is not
  yet justified by evidence.

## 3. Provider-neutral structured output (DESIGN ONLY this increment)

- Define the capability interface (`StructuredOutput`:
  negotiate per model → transport response-format/schema →
  audit the negotiation + outcome). Core pipeline MUST work
  identically when unsupported (bounded feedback is the
  guarantee; constrained decoding is acceleration).
- Proxy extension design (transport, allowlist, audit) written
  as a follow-up plan, NOT implemented here.
- No provider-proprietary API becomes mandatory; no MiniappSpec
  change; governance (strict decode + semantic validation)
  unchanged and still authoritative.

## 4. Regression tests (repo-side, no live calls)

- First-attempt valid (fake launcher, valid bytes → 1 attempt,
  `repaired:false`).
- `business`-as-array correction (RETRIEVED live bytes as the
  fixture: turn 1 invalid → correction prompt contains the
  exact diagnostic → turn 2 valid; assert attempts=2,
  repaired=true, both digests in provenance).
- Nested violations (bare-string input, unknown step field)
  corrected within budget.
- Multiple simultaneous diagnostics all returned to the
  model (assert every `spec.Error` appears in the correction
  prompt — no silent dropping).
- Exhaustion: always-invalid double → failure with complete
  trace, no governance admission, provenance records failure.
- Non-retryable: launcher stage errors (each of the 4 stages)
  return immediately with attempts=1 and their stage code.
- Budget: byte ceiling + deadline enforced mid-loop (fake
  launcher + tiny ceilings); artifact oversize refused.
- Provenance: record schema asserted field-by-field; no
  prompts/secrets/bytes (sentinel scan); JSONL parseable.
- Envelope: attempts/repaired present and accurate; old
  readers ignore new fields (unmarshal-compat test).
- Schema: golden byte-identical, corpus accepts, violation
  fixtures reject, skeleton example validates against it.
- Invariants: tenant isolation untouched (orchestrator is
  tenant-agnostic plumbing; owner anchor threaded as today),
  approval/release gates untouched (correction never skips
  them — repaired artifacts face identical governance).

## 5. Live evaluation (owner-terminal, SEPARATELY authorized)

- Harness: owner-run script dispatching N scripted intents
  (stratified: all 10 top-level sections exercised + each
  step type at least once; intent list checked in as a
  fixture file), recording per trial: first-attempt pass,
  final pass, turns used, proxy bytes, failure category.
- Minimum 30 trials before any reliability claim; larger
  eval before production language.
- Report: first-attempt rate, final rate, turn distribution
  (avg/max), byte expenditure, persistent failure categories,
  and the non-negotiable zero-admitted-invalid count.
- NEVER authorize as blanket approval: the owner reviews the
  harness + intent list first, then authorizes the batch
  (bounded model spend, stated ceiling).

## 6. Boundaries

- MiniappSpec + strict decoding retained; no competing
  contract; no public envelope break (additive fields only).
- Complete replacement artifacts only — no patch/clamp/coerce
  anywhere in the pipeline (assert in tests: turn N+1 bytes
  bear no byte-level derivation from turn N beyond the model
  having read them — i.e. no code path transforms prior
  output into new output).
- No commits without asking; no live dispatch/model spend
  without per-step owner authorization; P1-4 and all Phase 3
  boundaries stand.
- Stop-and-replan triggers: schema generation proves
  intractable for any section (fall back to skeleton-only +
  report); byte ceilings prove unworkable (report, do not
  silently uncap); any evidence that correction degrades
  semantic quality (measure, don't assume).
