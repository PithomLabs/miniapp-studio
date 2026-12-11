# plan.explain

Explain Studio-derived plan facts in business language.
Read-only: every sentence must trace to `plan_summary`
output. This skill interprets nothing and invents nothing.

Domain boundary (ADR-0017): explanations describe the
business meaning already frozen in the plan; they never
add new business facts to Studio.

## Procedure

1. Call `plan_summary` with the plan_id (and version when
   the user names one). If the plan is unknown, say so
   and STOP.
2. Optionally call `project_state` for surrounding context
   (intent digest, approvals, blockers). Context informs
   phrasing only.
3. Render: what will be built, which classes, which
   capabilities, what budget, what state, what happens
   next per `allowed_next`. Each claim must map to one
   summary or state field — keep a mental citation per
   sentence.
4. State uncertainties as uncertainties. If the user asks
   something the summary does not contain, say exactly
   that instead of answering from general knowledge.

## Stop rules

- STOP if the summary is unavailable — no summary, no
  explanation.
- STOP before stating any fact not present in Studio
  output — fluency is not evidence.
- STOP before suggesting plan edits — that is
  `plan.draft` with a new version, not an explanation.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
