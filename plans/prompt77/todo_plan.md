# Prompt77 tracking plan — one live checklist, zero ceremony

Follows the repo todo workflow ([AGENTS_TODO.md](../../AGENTS_TODO.md),
worked example at [prompt76](../prompt76/todo_plan.md)). Same
rules, prompt77 paths.

## Layout: each file one job

- `plans/prompt77/prompt.md`: frozen mandate (v0.1.0 planning
  assignment) — never edit.
- `plans/prompt77/v0-1-plan-vN.md`: frozen versioned deliverable
  (the canonical v0.1.0 implementation plan) — never edit once
  superseded or delivered; revisions get a new file.
- `plans/prompt77/todo_plan.md`: this file — stable; edit only to
  fix the workflow itself.
- `plans/prompt77/todo.md`: THE live checklist — only routinely
  edited file.
- `plans/evidence/v0-plan/`: evidence — append-only (new files/
  logs, never rewrites).
- `plans/prompt77/prompt_adv.md`: adversarial review prompt per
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

- This track is PLAN-ONLY per the mandate: no application code,
  defect fixes, commits, tags, or deploys. Verification means
  inspection commands (`git`, `go list`, `task --list`, test
  inventory greps), never test execution for green claims —
  evidence logs record observed repository state, not runs.
- Frozen authorities: `plans/patterns_plan2.md` (LOCKED T1, §9),
  ratified ADRs, `plans/prompt76/` closeout. Never reinterpret an
  Owner decision; conflicts stop the line with a named owner item.
