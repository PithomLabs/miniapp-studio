# Prompt78 tracking plan — one live checklist, zero ceremony

Follows the repo todo workflow ([AGENTS_TODO.md](../../AGENTS_TODO.md),
worked example at [prompt77](../prompt77/todo_plan.md)). Same
rules, prompt78 paths.

## Layout: each file one job

- `plans/prompt78/prompt.md`: frozen mandate (isolated Application
  API implementation-plan assignment) — never edit.
- `plans/interface_consolidated.md`: frozen design authority (read,
  never edit; lives outside the track).
- `api/IMPLEMENTATION_PLAN.md`: the deliverable (created under
  root `api/` per mandate §6; versioned filename only if `api/`
  already holds an artifact).
- `plans/prompt78/todo_plan.md`: this file — stable; edit only to
  fix the workflow itself.
- `plans/prompt78/todo.md`: THE live checklist — only routinely
  edited file.
- `plans/evidence/api-plan/`: evidence — append-only (new files/
  logs, never rewrites).
- `plans/prompt78/prompt_adv.md`: adversarial review prompt per
  AGENTS_TODO.md §6 — versioned like a plan when revised.

## todo.md format

- One section per phase group plus `Closeout`. Verdict line on top
  of each section, edited only when the verdict flips.
- Items are checkboxes: `- [ ]` open, `- [x]` done. No in-progress
  state.
- Each item: verb + object + owner tag (`[agent]`/`[owner]`) + done
  criterion as an evidence pointer (file path, exact command, or
  recorded URL alongside an on-disk log). No item is checked
  without its pointer.
- Verdicts reference evidence, never prose claims.
- Bottom: append-only dated one-line activity log.
- Forbidden in todo.md: tables, pasted chat, narrative recaps,
  duplicate status. Anything long lives in evidence and gets
  linked.

## Maintenance protocol

- Agent updates `todo.md` in the same turn as: phase boundary,
  gate flip, blocker hit/cleared, owner evidence arrival. No
  batching, no backfill.
- Owner never edits it; owner pastes transcripts/paths in chat,
  agent files and checks.
- A `[ ]`→`[x]` flip requires the cited evidence to exist on disk.

## Track notes

- This track is PLAN-ONLY per the mandate: no Go source, no
  go.mod/go.work changes, no implementation, no Studio/Kernel/T1/
  Mom-n-Pop modifications, no Taskfile/CI/migration changes, no
  Neon operations, no commits/tags/pushes/deploys. Verification
  means inspection commands (`git`, `go list`, `task --list`,
  test inventory greps), never test execution for green claims —
  evidence logs record observed repository state, not runs.
- Non-interference is load-bearing: SB1/SB2 files, prompt77
  tracker/remediation, release evidence, and historical reviews
  are read-only. Untracked evidence and the dirty worktree are
  inventoried, never cleaned.
- Frozen authorities: Kernel K1–K8, D1, locked 15-package T1
  catalogue, ratified ADRs, `plans/prompt77/` closeout state.
  Never reinterpret an Owner decision; conflicts stop the line
  with a named owner item.
- Only sanctioned writes: `api/IMPLEMENTATION_PLAN.md`
  (+ `api/README.md` iff needed), `plans/prompt78/todo.md`,
  `plans/evidence/api-plan/`, `plans/prompt78/prompt_adv.md`.
