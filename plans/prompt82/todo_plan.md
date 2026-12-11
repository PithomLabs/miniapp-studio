# Tracking plan — Miniapp Studio v0.2.0 implementation planning (prompt4)

Track: `plans/miniapp-studio-v0.2.0/`. Governing workflow: `AGENTS_TODO.md`
(one live `todo.md`, versioned plan, append-only evidence). Zero-CLI per
`AGENTS_ZERO_CLI.md`. This is a planning-only track: no source, test,
migration, dependency, Taskfile, CI, Skill, container, credential, or
live Fly/Neon change is authorized.

## File roles (this track)

| File | Role | Mutability |
|---|---|---|
| `plans/prompt82/prompt4.md` + `charter-v0.2.0.md` | Frozen mandate + target architecture | Never edit |
| `plans/miniapp-studio-v0.2.0/implementation-plan-vN.md` | Canonical v0.2.0 plan (§15) | v1 frozen on acceptance; revisions are new files |
| `plans/miniapp-studio-v0.2.0/todo_plan.md` | This workflow instantiation | Stable; fix workflow only |
| `plans/miniapp-studio-v0.2.0/todo.md` | THE live checklist | Routinely edited |
| `plans/miniapp-studio-v0.2.0/prompt_adv.md` | Adversarial review prompt | Versioned on revision |
| `plans/evidence/v0-2-0-plan/` | Planning evidence (`*-v1.log`, dated appends) | Append-only |
| `docs/adr/NNNN-*.md` (≤3, only if needed) | Owner-level decisions unclosable otherwise | Per ADR process |

## Checkbox rule

A box checks only with on-disk evidence cited beside it (evidence path
+ target SHA where applicable). Statuses: `PASS`/`FAIL`/`UNPROVEN`/
`NOT-RUN`/`OWNER-ACTION`/`BLOCKED`. Planning claims additionally carry
prompt4 §5.3 evidence labels (`code-verified`, `unit-tested`,
`integration-tested`, `provider-doc-verified`, `live-tested` [never
performed here], `reference-provided`, `inferred`, `not-verified`).

## Stage gates (single-agent sequential)

- Stage A (§5): baseline + governing docs + Studio inventory + downstream
  inspection + provider docs. Exit: inventory tables + evidence logs.
- Stage B (§6–7): legacy disposition + package map + Dapr matrix.
- Stage C (§8–10): 12-factor/Factor III + Fly/Neon + credential matrix.
- Stage D (§11–13): durability + LC-1..LC-10 + EX-01..EX-13.
- Stage E (§14–15 + §17): PG18/19 lanes + canonical plan + adversarial review.
- Stage F (§19): 17-item completion report + verdict.

No stage edits frozen files, dirty worktree entries, or any repo outside
this track's permitted outputs. Owner items: attach nothing further
(accepted); ADR approvals if any; final plan acceptance.
