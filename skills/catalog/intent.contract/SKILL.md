# intent.contract

Draft the Intent Contract — outcomes, assumptions,
acceptance scenarios, non-goals — and freeze it with
`intent_submit`. The contract is the root of truth for
"working"; write it so a stranger could judge completion
from it alone.

Domain boundary (ADR-0017): business meaning belongs in the
Miniapp and the intent record. Business-domain approvals
live in the Miniapp; Studio governance approvals stay
Studio/T0. If the task seems to need a Studio-side domain
concept, STOP.

## Procedure

1. Call `project_state` with the project_id. Confirm
   `intent.submit` is allowed; otherwise follow
   `blockers`.
2. Draft outcomes (observable business results), actors,
   business entities, trigger conditions, data classes
   with sources/destinations/retention, and required
   integrations with capability requests.
3. Mark every assumption needs-confirmation or confirmed.
   Write acceptance scenarios in business language, each
   falsifiable. State non-goals explicitly — silence on
   scope is a defect.
4. Call `intent_submit` with the structured draft in
   business_context. Record id, version, digest, state.
5. Report the digest to the user: it is the frozen
   identity of what was agreed. Any later change needs a
   new submission, never an edit.

## Stop rules

- STOP if acceptance scenarios are missing or
  unfalsifiable — a contract without verdicts is not a
  contract.
- STOP if non-goals are unstated — ask, then write them.
- STOP before recording anything resembling an approval.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
