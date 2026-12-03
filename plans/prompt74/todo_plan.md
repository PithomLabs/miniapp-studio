# Prompt74 tracking plan — one live checklist, zero ceremony

## Problem

Prompt74 state is scattered across five files with no checklist semantics:
`prompt74.md` (mandate), `prompt74_plan.md` (plan), `prompt74_imp.md`
(report paste), `prompt74_progress.md` (live tracker), `prompt74/todo.md`
(sample narrative). The sample proves narrative doesn't track: no item
states, no ownership, no done-criteria, and it duplicates the progress file.

## Layout: each file one job

| File | Job | Mutability |
|---|---|---|
| `plans/prompt74.md` | frozen mandate | never edit |
| `plans/prompt74_plan.md` | frozen execution plan | never edit |
| `plans/prompt74_imp.md` | historical implementation snapshot | never edit |
| `plans/prompt74_progress.md` | superseded tracker | one closing edit (pointer to todo.md), then frozen |
| `plans/prompt74/todo.md` | THE live checklist | only routinely edited file |
| `plans/evidence/wu-*/` | evidence | append-only (new files/logs, never rewrites) |

One live file, not two. The standing "one progress tracker per execution"
rule is satisfied by `todo.md` itself for prompt74; the old progress file
is retired to avoid sync drift, not maintained in parallel.

## todo.md format

- One section per gate (`M3`, `M5`) plus `Closeout`. Gate verdict line on
  top of each section, edited only when the verdict flips.
- Items are checkboxes, one line each: `- [ ]` open, `- [x]` done,
  `- [!]` blocked (with blocker id). No in-progress state.
- Each item: verb + object + owner tag (`[agent]`/`[owner]`) + done
  criterion as an evidence pointer (file path or exact command). No item
  is checked without its pointer.
- Verdicts and blockers reference evidence, never prose claims.
- Bottom: append-only dated one-line activity log (migrated once from
  the progress file, then appended per event).
- Forbidden in todo.md: tables, pasted chat, narrative recaps, duplicate
  status. Anything long lives in evidence and gets linked.

## Maintenance protocol

- Agent updates `todo.md` in the same turn as: phase boundary, gate flip,
  blocker hit/cleared, owner evidence arrival. No batching, no backfill.
- Owner never edits it; owner pastes transcripts/paths in chat, agent
  files and checks.
- A `[ ]`→`[x]` flip requires the cited evidence to exist on disk.

## Initial content (migration on approval)

Seed from current truth (progress file + evidence):

- M3: T1 `[x]`, schema fix + regression test `[x]`, FOR UPDATE fix `[x]`,
  O0 seed + JSON parsing `[x]`, T3 run v5 `[x]`, `task mcp:t2` `[ ]`
  [owner], M3 verdict open.
- M5: 22/26 rows `[x]` (report pointer), K3-tx ADR `[!]` [owner decision],
  flake fix `[ ]` [agent], M5 verdict BLOCKED.
- Closeout: file T2 evidence, record final verdicts, confirm roadmap
  appendix, decide worktree retention. All `[ ]`.

## Standing rule interaction

No memory change needed: this implements the existing common-tracker
rule with a task-specific path. Future executions default to
`plans/<task>_progress.md` unless a `plans/<task>/` folder already
exists, in which case the checklist lives at `plans/<task>/todo.md`.

## Does not block mcp:t2

The owner runs `task mcp:t2` whenever ready, independent of this
reorganization. Its transcript gets filed and checked on arrival.
