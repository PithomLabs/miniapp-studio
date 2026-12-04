---
name: todo
description: Run the repo todo workflow — write the todo plan, maintain the one live todo.md tracker, version plans and evidence, and produce review prompts per AGENTS_TODO.md.
---

# Todo Workflow

Use whenever starting, executing, or closing multi-phase tracked work in
this repo. Pure single-step edits with no tracking need not trigger it.
Normative source: [AGENTS_TODO.md](../../AGENTS_TODO.md) — follow it
together with [AGENTS_ZERO_CLI.md](../../AGENTS_ZERO_CLI.md); neither
stands alone.

## 1. Setup: one tracker per execution

Each tracked execution gets `plans/<track>/` containing a frozen mandate,
versioned plans (`-vN`, never edit frozen versions), exactly one live
`todo.md`, and append-only evidence under `plans/evidence/<area>/`
(`*-vN.log`, red-then-green per unit). If a second tracker exists, retire
it with a single closing pointer edit. Never scatter status.

## 2. Live tracker format

Sections per phase group plus Closeout, each with a `Verdict:` line edited
only on flips. Items are `- [ ]`/`- [x]` checkboxes — no in-progress
state — with verb + object + owner tag (`[agent]`/`[owner]`/track) and a
done criterion as an evidence pointer (path, exact command, recorded URL
plus on-disk log). Bottom: append-only dated one-line activity log. No
tables, pasted chat, recaps, or duplicate status in `todo.md`.

## 3. Maintenance protocol

Update `todo.md` in the same turn as every phase boundary, gate flip,
blocker change, or owner evidence arrival — no batching, no backfill.
A `[ ]`→`[x]` flip requires the cited evidence on disk; states are
honest tri-state (PASS observed, BLOCKED with runbook, NOT RUN never
PASS). The agent files everything; the owner never edits the tracker.

## 4. Owner items and reviews

Owner items exist only for genuinely human-held actions, each carrying
one consolidated action with its exact command. After a major delivery
(or when asked), write `prompt_adv.md`: hostile reviewer role, exact
scope, `file:line` ground rules, attack checklist over load-bearing
guarantees, and an APPROVE / NEEDS-REWORK / REJECT verdict.
