# Prompt79 tracking plan (todo_plan.md)

Track: next-sprint implementation plan (planning only).
Mandate: `plans/prompt79/prompt.md` (frozen — never edit).
Execution plan: `plans/prompt79/prompt_plan.md` (revised v1 draft;
once executed, further changes become `prompt_plan-v2.md`).

## Workflow (per AGENTS_TODO.md + todo skill)

- ONE live tracker: `plans/prompt79/todo.md` (this track's only
  routinely edited file). Sections per phase + Closeout, each with
  a `Verdict:` line edited only on flips.
- Items: `- [ ]`/`- [x]` only, verb + object + owner tag
  (`[agent]`/`[owner]`) + done criterion as evidence pointer.
- A flip requires cited evidence on disk. Tri-state honesty:
  PASS (observed) / BLOCKED (+runbook) / NOT RUN (never PASS).
- Bottom: append-only dated one-line activity log. No tables,
  pasted chat, recaps, or duplicate status in `todo.md`.
- Update `todo.md` in the same turn as every phase boundary,
  gate flip, or blocker change. No batching, no backfill.
- Owner items only for genuinely human-held actions, each with
  one consolidated action + exact command/path (zero-CLI rule).
- No `prompt_adv.md` (not requested; deliverable goes to owner
  review instead).

## Evidence convention for this planning track

Per prompt §9 the DELIVERABLE is the single plan document — no
separate `*-vN.log` evidence files. `todo.md` evidence pointers
resolve to: (a) sections of
`plans/vision/next-sprint-implementation-plan.md once written,
(b) inspected repo paths with `file:line` citations, (c) exact
commands + quoted results for the Phase 3 verification pass
(recorded inline in the plan). Stability: edit this file only to
fix the workflow itself.
