# Prompt76 tracking plan — one live checklist, zero ceremony

Follows `plans/prompt74/todo_plan.md`. Same rules, prompt76 paths.

## Layout: each file one job

- `plans/prompt76.md`: frozen mandate — never edit.
- `plans/technology-boundary-invariant-implementation-plan-v2.md`: frozen
  execution plan — never edit (v1 likewise frozen).
- `plans/tech-boundary_progress.md`: superseded tracker — one closing edit
  (pointer to `todo.md`), then frozen.
- `plans/prompt76/todo.md`: THE live checklist — only routinely edited file.
- `plans/evidence/tech-boundary/`: evidence — append-only (new files/logs,
  never rewrites).

## todo.md format

- One section per phase group plus `Closeout`. Verdict line on top of each
  section, edited only when the verdict flips.
- Items are checkboxes: `- [ ]` open, `- [x]` done. No in-progress state.
- Each item: verb + object + owner tag (`[agent]`/`[owner]`/track) + done
  criterion as an evidence pointer (file path, exact command, or recorded
  URL alongside an on-disk log). No item is checked without its pointer.
- Verdicts reference evidence, never prose claims.
- Bottom: append-only dated one-line activity log.
- Forbidden in todo.md: tables, pasted chat, narrative recaps, duplicate
  status. Anything long lives in evidence and gets linked.

## Maintenance protocol

- Agent updates `todo.md` in the same turn as: phase boundary, gate flip,
  blocker hit/cleared, owner evidence arrival. No batching, no backfill.
- Owner never edits it; owner pastes transcripts/paths in chat, agent
  files and checks.
- A `[ ]`→`[x]` flip requires the cited evidence to exist on disk.
