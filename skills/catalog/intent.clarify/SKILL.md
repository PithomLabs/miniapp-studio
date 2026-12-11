# intent.clarify

Identify material unknowns blocking intent submission and
ask the user exactly those questions — no more, no less.

Domain boundary (ADR-0017): business meaning belongs in the
Miniapp and the intent record. Business-domain approvals
live in the Miniapp; Studio governance approvals stay
Studio/T0.

## Procedure

1. Call `project_state` with the project_id. Absorb
   workspace, intent/plan facts, budget envelope, and
   granted capabilities. Never ask anything answerable
   from this state.
2. List candidate unknowns, then keep only MATERIAL ones:
   a different answer must change outcomes, actors, data
   handling, capabilities, budget, or acceptance. Drop
   everything else.
3. Ask the kept questions in one round, each with the
   reason it blocks submission. Accept "I don't know" as
   a valid answer — record it as unknown, do not re-ask
   in circles.
4. Hand the answered set back to `intent.extract` or
   `intent.contract`. This skill submits nothing itself.

## Stop rules

- STOP if the user declines to answer — submit with
  explicit unknowns or stop, never pester.
- STOP if no remaining unknown is material — the intent
  is submittable as-is.
- STOP before inventing answers the user did not give.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
