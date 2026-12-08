# Implementation Plan: Execute prompt51.1 (Tracker Taskfile-First DX)

Target: [plans/prompt51.1.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt51.1.md)
(171 lines). Pivot context: this supersedes prompt51 (Miniapp
Studio zero-CLI) as the active focus; [plans/prompt51_plan.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt51_plan.md)
stays parked, not cancelled. Nothing is implemented by this plan.

Saved at `plans/prompt51.1_plan.md`, following the session
`<name>_plan.md` convention under `plans/`.

## Goal

Execute prompt51.1 end to end: work in
`/home/chaschel/Documents/go/tracker`, complete its Phase 0
(understand Tracker), Phase 1 (design the Tracker DX), and
Phase 2 (write the Tracker implementation plan, implement
nothing), then deliver its Completion Report and stop for
approval.

## Success Criteria

- Tracker is inventoried from evidence (docs, code, CLIs,
  tests, conventions) with facts separated from assumptions;
  no Miniapp Studio integration, script, or name is copied
  without tracker-side evidence.
- The Tracker plan exists at the correct conventional path,
  covers all 12 required Phase-2 sections, and organizes work
  into reviewable units adapted to Tracker's architecture.
- The completion report states the exact plan path + line
  count, key decisions/units, blockers, and that no
  implementation started.
- Tracker's git tree is untouched except the single new plan
  file; no code, config, or state modified anywhere.

## Approach

### Key decisions

- D1. Tracker checkout is the working directory for all reads
  (prompt51.1 mandate); this plan file is the only artifact
  written in miniapp-studio.
- D2. Tracker's rules bind during execution: full read of
  `AGENTS.md` first (normative; code wins on conflict), plus
  any memory/instructions found; `.tracker/` (mode 700,
  owner-private) is out of scope unless the owner grants
  access; clean-tree baseline recorded up front
  (currently clean at `c1a5064`).
- D3. No-studio-copy enforced structurally: every proposed
  Taskfile/script pattern traces to a tracker-observed
  workflow in a mapping table (miniapp-pattern →
  tracker-evidence-or-rejected). Tracker's CLI-canonical
  convention (`cmd/tracker/` + shared `internal/service/`)
  shapes the design the way `studio dev` verbs shaped W0.
- D4. Phase-2 filename decided at execution from live
  inventory (default: next-free `promptN_plan.md` following
  the `promptN.md` + `promptN_plan.md` + `promptN_plan_review.md`
  convention; latest seen is prompt7 — verify before writing).
- D5. Boundaries: read-only in tracker (no code/config/state
  edits, no dependency or infrastructure changes, no remote
  mutations, no credential requests, no commit/push); stop
  after the completion report and await approval.
- D6. prompt51 vs 51.1 coexistence (assumption): the pivot
  parks prompt51's miniapp-studio implementation; nothing in
  this plan modifies or invalidates `prompt51_plan.md`.

### Reuse map (what the plan draws on)

Reuse as navigation: prompt51.1 text (binding), prompt51_plan
(structure precedent: doctor/setup/evidence patterns as
*questions to re-derive*, never as answers to paste),
miniapp-studio `Taskfile.w0.yml` + `scripts/w0/` (pattern
reference only). Verify everything against tracker sources;
prior-plan claims are not evidence about tracker.

## Steps

### P0 — Setup + baseline (before any discovery)

- Set working directory to the tracker checkout; record `git
  status --porcelain` (expect clean) and `git log --oneline -3`
  as the untouched baseline.
- Read `AGENTS.md` in full plus `DEV.md`, `BASELINE.md`,
  `README.md`; locate and read any agent memory/instructions
  (`AGENTS*`, `.agents/`); note the owner-checkpoint governance
  model and the read-only-observation trust boundary.
- Confirm scope boundaries aloud in the working notes:
  `.tracker/` off-limits, no edits outside the one plan file,
  no credentials, no remote mutations.
- Validation: baseline record exists (status + HEAD + files
  read); proceeding without it is forbidden.

### P1 — Phase-0 inventory (understand Tracker)

Cover prompt51.1's six inventory items with file:line evidence:
docs/architecture (`DEV.md`, `BASELINE.md`, `manifest.json`,
`miniapp.json`, `tracker-release.json`), `go.mod`, `cmd/`
surface (CLI verbs), `internal/` package map (subsystem roles,
one line each), `webui/` role, `plans/` convention (naming,
reviews, subdirs), tests (`*_test.go` inventory + how to run),
CI (none found — record as finding), Taskfiles/scripts (none
found — record as finding), runbooks (derive from DEV.md and
README or record as finding).
- Workflows actually performed manually today (build, test,
  serve, release, dashboard ops) derived from docs + CLI help
  output, not assumed.
- Integrations/CLIs/credentials/env/config/permissions
  inventory; secret-management mechanisms found (if none,
  record explicitly — do not propose one here).
- Safety boundaries: what is read-only vs mutating today;
  existing authorization checkpoints.
- Output: facts-vs-assumptions ledger; every assumption tagged
  with the check that would resolve it.
- Validation: all six prompt51.1 items addressed with cited
  sources; ledger has zero untagged claims; `git status`
  still clean.

### P2 — Phase-1 design (Tracker DX, adapted)

- Draft the doctor/setup/taskfile/evidence design against the
  P1 inventory: check list from real prerequisites, setup
  resolution paths from real auth/config mechanisms, targets
  composed from real workflows, evidence states over real
  operations.
- Maintain the D3 mapping table throughout; any row without
  tracker evidence is cut or marked assumption-with-check.
- Record open design questions with options (no silent
  defaults on security/credential questions).
- Validation: every design element traces to a P1 fact;
  mapping table complete; no miniapp-studio names/paths leak
  into tracker-side proposals (grep audit).

### P3 — Phase-2 plan writing (plan only, no implementation)

- Select the output filename from live `plans/` inventory
  (default per D4; verify unused immediately before writing).
- Write all 12 required sections (§1 findings → §12 final
  gate) plus adapted U1–U5 units with precise files,
  responsibilities, dependencies, acceptance criteria.
- Re-verify each factual claim against its tracker source
  while writing; keep the facts/assumptions split visible.
- Validation: 12-section checklist ticked against the file;
  filenames/paths inside it exist (spot-check by `ls`);
  `bash -n`-style sanity n/a (no scripts); word-count sanity
  (decision-complete, not padded).

### P4 — Completion report + stop

- Full readback of the saved tracker plan until stable;
  correct and re-read on any change.
- Verify: exact path + line count recorded; decisions/units
  summary written from the file (not memory); blockers listed
  honestly; "no implementation started" stated explicitly.
- Final `git status` in tracker proves only the new plan file
  changed; record the status output in the report.
- Deliver the report and stop. No `go`, no follow-on work
  without a new explicit instruction.

## Validation Plan

- P0: baseline record complete (status output, HEAD, files-read
  list); any `AGENTS.md`/memory rule contradicting this plan is
  surfaced before P1, not discovered mid-inventory.
- P1: six-item coverage checklist with file:line citations;
  facts/assumptions ledger reviewed (zero untagged claims);
  `git status` in tracker still clean.
- P2: traceability spot-check (3+ design elements → P1 facts);
  mapping table has no evidence-free rows kept as fact; grep
  audit finds no miniapp-studio leakage.
- P3: 12-section checklist against the saved file; output path
  matches convention and was verified unused pre-write; cited
  paths spot-checked to exist.
- P4: readback audit stable; report contains path + line count,
  decisions/units, blockers, no-implementation statement; final
  `git status` shows exactly one new file.
- Highest-risk validation: **P1 inventory completeness** — a
  missed tracker workflow or credential surface invalidates the
  design; mitigated by the CLI-help sweep (every verb's help
  output inspected) plus the ledger's tagged assumptions.

## Risks / Open Questions

- RISK: Tracker CLI surface is larger than reconnaissance
  suggests (many `internal/` dirs, unknown verb count).
  Mitigation: P1 budgets a full verb-help sweep; findings feed
  P2 scope, not vice versa.
- RISK: `.tracker/` (mode 700) holds needed context.
  Mitigation: treat as off-limits; if P1 stalls for lack of
  it, raise as a blocker with the exact question, not a guess.
- RISK: No-Taskfile greenfield invites over-design.
  Mitigation: D3 mapping table + CLI-canonical composition;
  smallest target set that covers observed workflows.
- OPEN: None requiring the owner. All unknowns resolve via
  P0–P1 discovery at execution time.
- Non-goals: any tracker implementation (code/scripts/config);
  running tracker CLIs beyond read-only `--help`/inspect
  equivalents; touching `.tracker/`; W1 or prompt51 follow-on
  work; committing or publishing anything.

If publish is later requested, the only artifact is P3's tracker
plan file (single unit); P0–P2 produce working notes at most,
and P4's report is the delivery message, not a file.
