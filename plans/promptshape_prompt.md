# Architect prompt: prompt-whack-a-mole loop — what could achieve the goal differently

## Latest failure (verbatim)

```
verb generate: dispatched spec invalid: E_SCHEMA: $: schema violation:
json: cannot unmarshal array into Go struct field MiniappSpec.business
of type spec.BusinessSection
```

The model emitted `business` as an array; the contract wants the
`BusinessSection` object. Fixable with one more prompt sentence —
but this is the SIXTH consecutive shape-compliance round
(`schema` → `id` → `inputs` → `transform` → `method` → bare-string
`input` → `business`-as-array), each costing a full owner cycle
(implement → gate → bootstrap → dispatch → diagnose).

## What has been tried (all landed, all correct, none convergent)

- Exact top-level key list + forbidden-key list (grown 3 times).
- Validated skeleton example embedded few-shot
  (`TestSkeletonValidates` proves it passes `spec.Validate`).
- Capabilities/step field matrices + binding rules, verified
  against `checkStep`/`rejectStepFields`, not just comments.
- JSON shape pins (input=object, output=identifier, paths=array,
  trigger=manual).
- Per-round regression tests pinning every instruction.

Each fix works (no failure ever repeated); the model simply finds
the NEXT unconstrained shape. The free-tier model follows
instructions it can see but invents freely where the prompt is
silent — and the schema surface is large (10 top-level sections,
per-type step matrices, binding rules).

## The goal (unchanged)

A dispatched spec that passes `spec.Validate` on the first attempt
as often as possible, WITHOUT weakening strict decoding, WITHOUT
post-hoc clamping/massaging of model output (governance violation:
silent repair hides defects), and WITHOUT moving validation
client-side of the trust boundary.

## Candidate different approaches (for architectural decision)

1. **Validator-feedback repair loop (recommended by the coding
   agent, pending approval):** on `E_SCHEMA`/type errors, feed
   the EXACT validator diagnostic back to the model for a bounded
   number of self-correction turns (e.g. max 3), each turn
   re-validated. Turns and diagnostics are logged as evidence;
   persistent failure returns the full trace, never a clamped
   artifact. This converts each owner cycle into seconds of
   machine loop while keeping strict validation authoritative.
   Questions: where does the loop live (control plane vs CLI)?
   Does a repaired spec need provenance marking the repair
   turns? What bounds prevent spend runaway?

2. **Machine-readable schema in the prompt:** embed the actual
   JSON Schema (or a generated compact schema description) instead
   of prose matrices. Stronger than prose, but large, and weak
   models still drift.

3. **Structured-output / constrained decoding:** if the proxy
   upstream supports response-format/JSON-schema mode, enforce
   the shape at decode time. Strongest guarantee, but couples
   Studio to a provider capability and needs proxy design work
   (schema transport, allowlist, audit).

4. **Narrower generator contract:** split generation (skeleton +
   workflows only) from elaboration, validating incrementally.
   More round trips by design, each cheaper to diagnose.

5. **Continue prose pinning:** accept ~2-4 more owner cycles;
   the failure surface is visibly shrinking (top-level keys
   exhausted, now section internals). Cheapest in code, most
   expensive in owner attention — the exact complaint.

## Questions

1. Which approach (or combination) for breaking the loop?
2. If (1): loop placement, provenance marking, turn/spend
   bounds, and does a repaired spec carry different
   trust/release implications than a first-attempt spec?
3. If (3): is provider coupling acceptable, and who designs
   the proxy extension?
4. Stop condition: what evidence closes this — N consecutive
   first-attempt validations, or a bounded repair loop with a
   measured success rate?

## Constraints (unchanged)

- Strict decoding stays; no silent output clamping; no commits
  without asking; P1-4 fail-closed; live dispatch stays
  owner-terminal per step (unless the loop design explicitly
  moves bounded retries machine-side with owner-approved bounds).
- The `business`-as-array instance fix (one prompt sentence) is
  deliberately NOT applied pending this decision — applying it
  continues the pattern under review.
