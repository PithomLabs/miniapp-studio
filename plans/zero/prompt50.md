The revised prompt should make a more fundamental change: **the LLM generates application intent, not MiniappSpec itself.** The existing PromptShape work remains useful, but its full-artifact correction loop should be reconsidered rather than implemented unchanged.

I would give the coding agent this revised architectural directive. It deliberately asks for a revised implementation plan first, before code changes.

# Architectural Reorientation: Intent-Driven Miniapp Generation

## Replace Full-Spec LLM Generation with a Deterministic Go Builder

### 1. Role

Act as the principal software architect and senior Go engineer for Miniapp Studio.

Reevaluate the current PromptShape architecture and generation pipeline.

The objective is not to add another prompt instruction or another layer of validation around the existing full-MiniappSpec generation approach.

The objective is to fundamentally reduce what the LLM is responsible for generating.

**Architectural principle: Let the LLM understand the application. Let Go construct the application contract.**

### 2. Current problem

The existing generation pipeline asks an LLM to generate the complete `miniappspec.json`.

This has produced six consecutive shape-compliance failures:

- `schema`
- `id`
- `inputs`
- `transform`
- `method`
- bare-string `input`
- `business` represented as an array instead of the required `BusinessSection` object

Individual prompt corrections have worked, but each correction reveals another unconstrained part of the contract.

The existing PromptShape proposal introduces:

- Initial generation plus two correction turns.
- Strict validation after every generation.
- Validator-feedback correction.
- Reflection-generated JSON Schema.
- Provenance outside MiniappSpec.
- Optional provider-neutral structured output.

These are useful reliability measures, but they retain the fundamental assumption that the LLM must construct the complete MiniappSpec.

Reevaluate that assumption.

Do not proceed with full-MiniappSpec correction-loop implementation unchanged.

### 3. Proposed architectural direction

Investigate replacing:

`LLM → Complete MiniappSpec → Validation`

with:

`LLM → GenerationInput → Go Builder → MiniappSpec → Strict Validation → Governance`

The LLM supplies the application-specific information that genuinely requires reasoning.

Studio and its Go implementation supply the deterministic structure.

MiniappSpec remains the canonical application artifact contract.

Do not replace or weaken it.

### 4. Define a smaller Generation Input Contract

Investigate a dedicated, typed Go contract representing what Studio actually needs from the LLM.

Candidate information includes:

- Business intent and context.
- Intended application functionality.
- User-facing features.
- Workflow definitions and steps.
- Trigger intentions.
- Data mappings and bindings.
- Required capabilities.
- Relevant application-specific configuration.

These are conceptual categories, not instructions to reproduce all MiniappSpec fields.

The Generation Input Contract must be substantially smaller and easier to satisfy than MiniappSpec.

#### Design requirements

1. Use typed Go structs.
2. Use strict JSON decoding.
3. Reject unknown fields.
4. Explicitly define required fields, enums, constraints, and validation rules.
5. Define the contract's machine-readable schema from the Go source of truth.
6. Do not maintain a competing hand-written schema.
7. Keep model-controlled semantic decisions explicit.
8. Avoid exposing internal MiniappSpec implementation details unnecessarily.

Do not simply rename MiniappSpec and reproduce all ten sections in another structure.

The purpose is to reduce the model's responsibility, not move the entire problem into another JSON document.

### 5. Implement a deterministic Go MiniappSpec Builder

Investigate an architecture based on typed Go structures and `encoding/json`.

The builder should conceptually perform:

`Build(GenerationInput, ApplicationContext) → MiniappSpec`

Its responsibilities include:

- Constructing required MiniappSpec sections.
- Constructing correctly typed nested objects.
- Supplying platform-owned structural defaults.
- Constructing identifiers and references where appropriate.
- Applying canonical contract versions.
- Establishing valid object relationships.
- Producing the canonical artifact.
- Preserving existing digest and provenance semantics.

The builder must be deterministic.

Given identical inputs and application context, it must produce equivalent, reproducible output.

Where timestamps, generated IDs, or other variable values are required, make them explicit inputs rather than hidden sources of nondeterminism.

#### Critical distinction

There is a difference between deterministic construction and silently repairing model output.

The builder may construct structural elements that the model is deliberately not responsible for generating.

It must NOT:

- Change an invalid model-selected business decision.
- Guess missing workflow semantics.
- Silently replace unsupported operations.
- Coerce invalid values into valid ones.
- Remove invalid fields to make validation pass.
- Invent bindings or dependencies to conceal defects.

Platform-owned defaults must be documented and distinguishable from model-controlled decisions.

The builder constructs. It does not creatively repair.

### 6. Preserve MiniappSpec as the canonical artifact

The resulting MiniappSpec remains subject to the existing authoritative validation process.

The complete pipeline must be:

1. Receive the LLM-generated GenerationInput.
2. Strictly decode it.
3. Validate its required fields and structural constraints.
4. Validate its model-controlled semantic decisions.
5. Invoke the deterministic Go builder.
6. Serialize the resulting MiniappSpec.
7. Run the existing authoritative `spec.Validate`.
8. Continue through existing governance and admission.

The final artifact must pass the existing strict contract.

There must be no weaker validation path simply because the artifact was constructed by Go.

The `business`-as-array failure should become an architectural regression test: the model should no longer control the representation of the MiniappSpec `business` field.

### 7. Reevaluate the bounded correction loop

Do not automatically discard the previously proposed bounded correction mechanism.

However, change what it corrects.

The primary correction loop should operate on GenerationInput, not on complete MiniappSpec artifacts.

Proposed behavior:

- Initial GenerationInput generation.
- Strict decoding and validation.
- Up to two correction turns.
- Exact validation diagnostics returned to the model.
- Complete replacement GenerationInput on every correction.
- No patching or mutation of prior output.

Only retry failures attributable to model-controlled GenerationInput.

#### Failure classification

| Failure                                 | Treatment                                                    |
| --------------------------------------- | ------------------------------------------------------------ |
| Invalid GenerationInput JSON            | Bounded correction                                           |
| Missing required GenerationInput field  | Bounded correction                                           |
| Unsupported model-selected operation    | Bounded correction                                           |
| Invalid model-selected binding          | Bounded correction                                           |
| Builder defect                          | Fail immediately                                             |
| Generated MiniappSpec fails validation  | Fail immediately and investigate builder/contract invariants |
| Launcher or infrastructure failure      | Fail immediately                                             |
| Authentication or authorization failure | Fail immediately                                             |
| Governance or policy rejection          | Fail immediately                                             |

An important architectural requirement is that all model-controlled semantic constraints needed by the builder should be validated before construction.

A valid GenerationInput must not routinely produce an invalid MiniappSpec.

If `spec.Validate` fails after a valid GenerationInput has passed its own validation, treat this as evidence of a defect or incomplete invariant in the builder pipeline. Do not automatically ask the model to repair a defect that belongs to Studio.

Preserve the initial-plus-two-corrections ceiling as the starting policy. Preserve byte ceilings, deadlines, artifact-size limits, and immediate failure for non-retryable stages.

### 8. Go templates: investigate their appropriate role

Evaluate Go templates as a supporting mechanism, not as the canonical artifact-generation mechanism.

Potential uses:

- Constructing initial generation prompts.
- Constructing correction prompts.
- Maintaining consistent generation instructions.
- Providing examples and contextual guidance.

Do not make LLM-generated Go templates the new artifact contract.

Do not use text substitution to assemble arbitrary JSON when typed Go structures and `encoding/json` can do the job.

The builder should remain typed, deterministic, and independently testable.

### 9. Machine-readable schema

Reevaluate the existing reflection-generated JSON Schema proposal.

The primary schema supplied to the LLM should describe GenerationInput, not force the model to reconstruct all of MiniappSpec.

Requirements:

- Generated from canonical Go types and explicit contract metadata.
- Explicit required-property semantics; do not infer requiredness solely from the absence of `omitempty`.
- Golden consistency tests.
- Representative valid and invalid GenerationInput fixtures.
- Rejection of unknown fields and invalid types.
- Documentation of structural versus semantic constraints.

Keep Go validation authoritative.

A future constrained-decoding capability may consume this schema through a provider-neutral interface.

For this increment, constrained decoding remains design-only unless implementation is independently justified.

### 10. Provenance and observability

Preserve the proposed generation provenance outside MiniappSpec.

Record:

- Generation ID.
- Application and tenant context.
- Model and provider.
- Generation Input contract version.
- MiniappSpec contract version.
- Initial generation outcome.
- Correction attempt count.
- Input artifact digests.
- Builder version.
- Final MiniappSpec digest.
- Validation results.
- Proxy request and response byte counts.
- Overall outcome and timestamps.

Never persist secrets or unnecessarily retain raw prompts.

Distinguish these outcomes:

- GenerationInput first-pass success.
- GenerationInput recovered success.
- GenerationInput final failure.
- Builder failure.
- MiniappSpec validation failure.
- Governance rejection.

Preserve the existing service-state persistence approach unless investigation identifies a concrete problem.

Use accurate file-format terminology: one JSON document per generation should use `.json`; an actual append-only JSON Lines stream should use `.jsonl`.

### 11. Required comparative tests

Build deterministic tests that compare the old and proposed approaches.

#### Test A: GenerationInput

Demonstrate:

- Valid first-attempt generation.
- Invalid JSON rejection.
- Missing required field rejection.
- Unknown field rejection.
- Invalid workflow operation rejection.
- Invalid binding rejection.
- Bounded correction.
- Exhaustion with full diagnostic history.

#### Test B: Deterministic builder

Demonstrate:

- Complete MiniappSpec construction.
- Correct `BusinessSection` object representation.
- Correct nested object and array structures.
- Required section construction.
- Valid identifiers and references.
- Stable output for identical inputs.
- Correct digest behavior.
- No hidden semantic repair.

#### Test C: Authoritative validation

Demonstrate:

- Generated artifacts pass existing `spec.Validate`.
- Invalid GenerationInput never reaches the builder.
- A builder defect cannot be hidden by model retries.
- Invalid MiniappSpec never reaches governance.

#### Test D: Governance

Demonstrate that the existing governance pipeline remains unchanged.

Test admission, policy enforcement, review, approval, and release eligibility independently.

No repaired or deterministically constructed artifact receives weaker governance treatment.

### 12. Comparative evaluation

Do not declare the new architecture superior merely because the builder produces structurally valid JSON.

Conduct a representative evaluation of at least 30 generation trials before making reliability claims.

Cover:

- All ten existing MiniappSpec top-level sections.
- Every supported workflow step type.
- Representative bindings and data mappings.
- Multiple application categories and business requirements.
- Valid and invalid model-selected operations.

Measure:

| Metric                             | Purpose                    |
| ---------------------------------- | -------------------------- |
| GenerationInput first-pass success | Model compliance           |
| GenerationInput recovered success  | Correction effectiveness   |
| Builder success                    | Implementation reliability |
| MiniappSpec validation success     | Contract integrity         |
| Semantic correctness               | Actual application quality |
| Average correction turns           | Operational efficiency     |
| Proxy bytes per generation         | Model expenditure          |
| Governance rejection rate          | Admission quality          |
| Admitted invalid artifacts         | Must remain zero           |

The semantic evaluation must check whether the resulting application actually reflects the requested business intent.

A structurally valid artifact is not necessarily a useful application.

Compare against the existing full-MiniappSpec generation approach wherever historical evidence permits.

### 13. Preserve existing architecture and security boundaries

All previous constraints remain:

- MiniappSpec stays canonical.
- No competing artifact schemas.
- Strict decoding remains.
- No silent clamping or post-hoc repair.
- P1–P4 fail-closed guarantees remain.
- Tenant isolation remains unchanged.
- Governance and release gates remain authoritative.
- No weakening of secret or filesystem boundaries.
- No unnecessary dependencies.
- No database migration without justification.
- No commits without owner approval.
- No live model calls or dispatches without per-step owner authorization.

Preserve the existing developer workspace and Automation Operations Studio distinction.

Do not turn this exercise into a general platform rewrite.

### 14. Required architectural deliverables

Before implementation, produce a revised plan under `plans/`.

Include:

1. Current full-MiniappSpec generation architecture.
2. Proposed GenerationInput architecture.
3. Proposed typed Go builder design.
4. Exact ownership of every relevant MiniappSpec field.
5. GenerationInput contract proposal with representative examples.
6. Builder interface and dependency map.
7. Validation and failure boundaries.
8. Correction-loop changes.
9. Provenance changes.
10. Regression and comparative testing strategy.
11. Migration and backward-compatibility assessment.
12. Implementation phases, verification gates, and risks.

Include concrete file paths and existing interface references wherever repository evidence supports them.

Do not invent repository structures or assume the proposed architecture is already present.

### 15. Stop conditions

Stop and re-plan if:

- GenerationInput becomes nearly as complex as MiniappSpec.
- The builder needs to guess business semantics.
- Existing workflows cannot be represented without duplicating the canonical contract.
- Deterministic construction cannot preserve current MiniappSpec invariants.
- The architecture introduces circular dependencies.
- Existing consumers require an incompatible public contract change.
- The new approach does not materially improve generation reliability or semantic quality.

### Final architectural question

Provide a decisive recommendation:

**Should Miniapp Studio continue asking an LLM to generate a complete MiniappSpec, or should Studio own the contract and let the LLM generate only the application intent and workflow information needed by a deterministic Go builder?**

Base the answer on repository evidence, complexity, testability, security, semantic correctness, and measurable reliability.

Do not implement merely to validate a preconceived architectural preference.

**Immediate instruction: Rework the existing PromptShape plan to reflect this architecture and present the revised plan for owner review. Do not begin implementation, live dispatch, or model expenditure until the revised plan is explicitly approved.**

## **My final architectural recommendation**

The most important decision is not whether to use Go templates or JSON.

It is to establish a proper separation:

- **LLM:** understands what the user wants.
- **GenerationInput:** expresses the application's intent.
- **Go:** constructs a valid canonical MiniappSpec.
- **Validator:** enforces the contract.
- **Governance:** decides whether the artifact can be admitted and released.

This changes Miniapp Studio from a system that asks an LLM to manufacture its own application contract into a system where the LLM operates within a contract owned by Studio.