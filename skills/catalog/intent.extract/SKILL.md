# intent.extract

Convert the user's natural-language intent into a structured
Intent IR and freeze it with `intent_submit`. Retain
uncertainty — never invent outcomes, actors, data, or
acceptance criteria the user did not state.

Domain boundary (ADR-0017): business meaning belongs in the
Miniapp and the intent record. Business-domain approvals
live in the Miniapp; Studio governance approvals stay
Studio/T0. If the task seems to need a Studio-side domain
concept, STOP.

## Procedure

1. Call `project_state` with the project_id. Confirm the
   workspace binding exists and note `allowed_next`. If
   the project is unknown, STOP.
2. If material facts are missing (outcomes, actors, data
   sources, acceptance), STOP and run `intent.clarify`
   first. Do not submit a guess.
3. Structure the IR: outcomes, actors, business entities,
   trigger conditions, assumptions (each marked
   needs-confirmation or confirmed), unknowns, acceptance
   scenarios, non-goals. Unknowns stay explicitly unknown.
4. Call `intent_submit` with project_id, a fresh UUID
   idempotency_key, title (≤200 chars), narrative_markdown
   (user's words, ≤32KiB), and business_context holding
   the structured IR.
5. Record the returned intent id, version, digest, and
   state. On redelivery, reuse the SAME key and
   byte-identical input; a `duplicate` receipt is success,
   not an error.

## Stop rules

- STOP if the user's words are ambiguous on outcomes or
  acceptance — clarify, do not interpret.
- STOP if `intent.submit` is not in `allowed_next` — read
  `blockers` and follow them instead.
- STOP before recording anything resembling an approval —
  agents request approvals; only the human ceremony grants
  them.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
