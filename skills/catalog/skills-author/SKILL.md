# Skills Author

Write versioned Studio skills that agents can trust and Studio
can gate. A skill is a directory under `skills/catalog/<name>/`
with exactly two files: `skill.json` (schema below) and
`SKILL.md` (the procedure).

## Procedure

1. Name the task type in one verb phrase (e.g.
   `assignment-execution`, `scaffold`, `diagnose`). The skill
   name matches `^[a-z0-9][a-z0-9-]{0,63}$` and equals its
   directory name.
2. Write `skill.json`: name, semver version, one-paragraph
   description, inputs, outputs, permissions (least privilege,
   explicit tool classes), acceptance (observable behaviors),
   risk, trust, placement (`repo` or `machine`), task_type,
   framework_min (legacy field, retained as-is — generation
   never rewrites hand-authored fields), api_v3,
   classes (subset of A/B/C/D or empty), capabilities,
   validators, budget/time limits (0 = unset), stops (every
   condition that must halt the skill).
3. Write `SKILL.md`: numbered procedure an agent follows
   verbatim. Name exact repo commands that exist today
   (`task` targets, `studio` CLI verbs) — never reference
   retired MCP/agent-product tools. State stop conditions
   first. Never instruct credential handling, approval
   recording, or policy override — those are Studio-owned.
   Include the domain-boundary rule in every skill:
   business entities, rules, workflows, and business
   approvals belong in the Miniapp (ADR-0017); Studio
   governance approvals stay Studio/T0. A skill that
   needs a Studio-side domain concept is misscoped —
   rewrite the skill, never the boundary.
4. Run `task skills:gen` (framework bindings + digests are
   generated from the canonical EX registry and Capability
   catalog — never hand-edit the generated block or the
   `generated` field in `skill.json`), then
   `task skills:check`. Zero drift required. Record the
   generated content digest in your review evidence.
5. Submit via pull request with human review. The generated
   bindings block is part of the reviewed diff — regenerate
   deliberately in the same change, never after merge.

## Stop rules

- STOP if any required field is unknown — ask, do not invent.
- STOP if the procedure needs a tool outside the declared
  permissions — declare it and re-lint.
- STOP if the skill would record approvals, verdicts, or
  credentials — that is never skill behavior.
- STOP if the skill encodes business-domain concepts for
  Studio core — domain logic belongs in Miniapps
  (ADR-0017).

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
