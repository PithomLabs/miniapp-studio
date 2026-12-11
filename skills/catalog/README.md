# Approved skill catalog

One subdirectory per skill (`<name>/skill.json` + `<name>/SKILL.md`).

## Generation contract (G3-02)

Hand-authored intent (procedure prose, inputs/outputs/stops) lives in
each skill's files. Framework bindings are **generated** from the
canonical sources and must not be hand-edited:

- `skill.json` → `generated` block: EX registry digest, Capability
  catalog digest, cited policy IDs, SKILL.md content digest.
- `SKILL.md` → generated bindings block between
  `<!-- generated:framework-bindings:start -->` and `:end` markers,
  listing the canonical EX policies that cite the skill.

Regenerate with `task skills:gen`; CI drift check is
`task skills:check` (also composed into `task framework:check`).
Skills are guidance for coding agents — never an authorization or
security boundary; enforcement lives in admit/runtime.
