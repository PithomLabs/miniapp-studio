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
   framework_min (`mcp-framework/1` or later), api_v3,
   classes (subset of A/B/C/D or empty), capabilities,
   validators, budget/time limits (0 = unset), stops (every
   condition that must halt the skill).
3. Write `SKILL.md`: numbered procedure an agent follows
   verbatim. Name exact MCP tools. State stop conditions
   first. Never instruct credential handling, approval
   recording, or policy override — those are Studio-owned.
   Include the domain-boundary rule in every skill:
   business entities, rules, workflows, and business
   approvals belong in the Miniapp (ADR-0017); Studio
   governance approvals stay Studio/T0. A skill that
   needs a Studio-side domain concept is misscoped —
   rewrite the skill, never the boundary.
4. Run `task vision:skills:lint`. Zero findings required.
   Record the skill fingerprint (`sha256:` digest from the
   lint output) in your review evidence.
5. Submit via pull request with human review. Activation is a
   separate explicit flip after merge — never automatic.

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
