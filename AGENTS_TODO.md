# AGENTS_TODO.md — Todo workflow for multi-phase agent executions

This document defines the todo workflow agents follow on multi-phase work:
how to write the todo plan, maintain the live `todo.md`, version plans and
evidence, divide owner/agent items, and produce review prompts. It
generalizes the workflow proven in `plans/prompt76/` (see
[worked example](#8-worked-example-prompt76)); that folder's
[todo_plan.md](plans/prompt76/todo_plan.md) remains the normative spec for
prompt76 itself. On any conflict between this document and a track's own
`todo_plan.md`, the track file wins for that track.

> **Agents must follow this file together with
> [AGENTS_ZERO_CLI.md](AGENTS_ZERO_CLI.md).** This file covers the
> tracking workflow (plans, checkboxes, evidence, reviews);
> AGENTS_ZERO_CLI.md covers the zero-CLI operating model (autonomous
> execution, credential handling, blocker handoffs, verification
> honesty). Neither stands alone — see §7 for the touchpoints.

## 1. File roles: each file one job

Every tracked execution uses the same layout under `plans/<track>/`:

| File | Role | Mutability |
|---|---|---|
| `plans/<track>.md` or mandate doc | Frozen mandate: objective, authority, non-goals | Never edit |
| `plans/<track>/<name>-plan-vN.md` | Frozen versioned execution plan | Never edit once superseded or executed; new version gets a new file |
| `plans/<track>/todo_plan.md` | Tracking plan: this workflow, instantiated for the track | Stable; edit only to fix the workflow itself |
| `plans/<track>/todo.md` | THE live checklist | Only routinely edited file |
| `plans/evidence/<area>/` | Evidence logs (`*-vN.log`, pasted outputs) | Append-only: new files, dated appended sections; never rewrites |
| `plans/<track>/prompt_adv.md` | Adversarial review prompt (see §6) | Versioned like a plan when revised |

Retired trackers get exactly one closing edit (a pointer to the live file),
then freeze. Superseded plan versions stay on disk untouched.

## 2. Naming and versioning

- Plans and review prompts carry a `-vN` suffix (`decision1-plan-v1.md`,
  `adversarial-review-prompt-v1.md`). A revision is a new file, never an
  edit of a frozen version.
- Evidence logs carry a `-vN` suffix (`rt2-v1.log`). Follow-up runs append
  a dated section to the same log (original bytes preserved) or open a new
  versioned file (`rtd5-live-v1.log`); they never rewrite history.
- Target SHA + UTC date go in the header of every evidence log.

## 2.1 Test-command contract + evidence linkage (normative; Finding B remediation, 2026-12-07)

- `go test ./...` (bare): HERMETIC-ONLY. Valid for packages
  whose tests need no database. MUST NOT support "suite
  green" claims for DB-backed packages; a bare `ok` on a DB
  package proves nothing and must never appear in evidence
  as a pass.
- `task dev:test` (full local Docker gate): the ONLY command
  whose output supports DB-suite green claims. Proof =
  proof.json (counts + endpoint + exit + tasks) linked by
  transcript ID.
- `task dev:test:focused PKGS=…`: same contract, scoped
  packages (affected-only runs need justification; carried
  prior greens cite THEIR transcripts).
- `task dev:test:neon` / `test:release`: owner-terminal
  hosted legs; unchanged authority rules.
- Every "suite green" claim in tracker/logs MUST cite
  transcript ID(s) with pass/fail/skip counts + endpoint
  kind (Docker/Neon) + exit code, OR link a proof.json.
  Unlinked claims are UNPROVEN by default. No backfill of
  old claims; the Finding B reclassifications stand as
  their record.
- Raw `go-test.jsonl` transcripts are archived OUTSIDE Git
  (owner retention decision 2026-12-12,
  `plans/evidence/test-overhaul/evidence-retention-v1.log`):
  `proof.json` + the committed `archive-manifest.json` are the
  in-Git auditable record; full streams live in the external
  archive with SHA-256-verified manifest associations.
  Scoped exception to append-only for raw streams only —
  proof/summary evidence stays append-only in Git.

## 2.2 Lane-coverage map (normative; M4, 2026-12-08)

Every DB-capable suite lives in exactly one lane. No suite
is covered twice; none is covered zero times.

- Root hermetic (`scripts/ci/hermetic-gate.sh`, CI verify
  + `release:gates:hermetic` unit-root): root `./...`
  with forced-unreachable URL. DB suites skip; every
  skip identity + reason enforced by
  `scripts/ci/skip-allowlist.txt` (both directions).
- Root DB lane (`task release:gates:db` → `dev test
  --db-only`, local PG18, never CI): the 5
  `dbTestPackages`; completeness test forbids unlisted
  testdb importers.
- Nested hermetic legs (`task kernel:test`, `t1:test`,
  `mompop:test`, `runtime:test`, `sdk:test`; CI modules
  job + release hermetic umbrella): exact pass/skip/
  pkskip pins via `scripts/ci/countcheck.py` (drift
  either direction fails; curate pins with reason).
- Nested self-provisioning DB legs (`task runtime:test:db`,
  `task mompop:host:test`; CI nested-db job): Docker
  PG, no credentials needed; run automatically.
- Owner-terminal DB legs (NEVER automated, NEVER in CI,
  transcript-per-release required):
  `kernel:test:db`, `t1:test:db`, `mompop:test:db`
  (Neon/owner-held bindings); Neon T2 legs.
  Their PASS may only be claimed from a filed,
  endpoint-attributed transcript of an explicit run —
  never inherited from hermetic green.
- Adding a DB suite means placing it on this map AND
  wiring its enforcement (allowlist identity, pin, or
  owner-terminal transcript rule) in the same change.

## 3. todo.md format

- One section per phase group plus `Closeout`. A `Verdict:` line heads each
  section, edited only when the verdict flips.
- Items are checkboxes: `- [ ]` open, `- [x]` done. No in-progress state.
- Each item: verb + object + owner tag + done criterion as an evidence
  pointer (file path, exact command, or recorded URL alongside an on-disk
  log). Owner tags: `[agent]`, `[owner]`, or track tag (`[RT-track]`).
- A `[ ]`→`[x]` flip requires the cited evidence to exist on disk. No
  pointer, no check. A box checked on intent, memory, or chat claims is a
  defect — uncheck it.
- Verdicts reference evidence, never prose claims.
- Bottom: append-only dated one-line activity log (phase done, gate flip,
  blocker hit/cleared, owner evidence arrival).
- Forbidden in `todo.md`: tables, pasted chat, narrative recaps, duplicate
  status. Anything long lives in evidence and gets linked.

## 4. Maintenance protocol

- Update `todo.md` in the same turn as: phase boundary, gate flip, blocker
  hit/cleared, owner evidence arrival. No batching, no backfill.
- The agent files everything. Owner never edits `todo.md`; owner pastes
  transcripts/paths in chat, agent files them under evidence and checks.
- Checkbox states are tri-state honest: PASS (observed green output),
  BLOCKED (named blocker + runbook/evidence), NOT RUN (never executed).
  Skipped, timed-out, or env-missing tests are never PASS.
- One live tracker per execution (studio-ops skill §4). Never scatter
  status across ad-hoc files; a second tracker is a defect — retire it
  with a pointer to the live one.

## 5. Owner items (zero-CLI rule applied)

Owner items exist only for what is genuinely human-held (credentials,
authorizations, external approvals, unblocking decisions). Each one must:

- State the single consolidated action (one command, one approval, one
  paste) — never a sequence of manual steps.
- Carry the exact command or path so the owner can act without asking.
- Cite the runbook/evidence that consumes the result.

Anti-patterns: "run these commands and paste the output", asking for
variables the agent could derive, asking for file contents the agent can
open. See AGENTS_ZERO_CLI.md §§1–2.

## 6. Adversarial review prompt

After a major delivery (or when asked), produce `prompt_adv.md` in the
track folder: role (hostile senior reviewer), scope (exact files +
evidence), ground rules (`file:line` per finding, severity scale,
re-run requirements, no fixes), an attack checklist naming the
load-bearing guarantees and their suspected weak points, and a
deliverable shape (findings table, full detail per BLOCKER/MAJOR,
APPROVE / NEEDS-REWORK / REJECT verdict, unverifiable list).
`plans/prompt76/prompt_adv.md` is the exemplar.

## 7. Zero-CLI adherence (normative)

Zero-CLI is not aspirational here — it constrains every section above:

- The agent reads logs, runs builds/tests/probes, and assembles context
  itself (AGENTS_ZERO_CLI.md §1). Evidence pointers must resolve to
  files the agent opened, not transcripts the owner pasted.
- Credentials travel in 0600 files or env, never flags/chat/logs/Git
  (AGENTS_ZERO_CLI.md §2). Sanitize evidence (including `-v` test
  output) before writing; verify absence after.
- Verification honesty is the checkbox rule: observed output or it did
  not happen (AGENTS_ZERO_CLI.md §4, studio-ops skill §3).
- Human authority boundaries win over autonomy (AGENTS_ZERO_CLI.md §5):
  stop only for genuine structural blockers, missing owner authority,
  or actions needing owner credentials — and then only via §5 owner
  items, same turn.

## 8. Worked example (prompt76)

Mandate `plans/prompt76/prompt76.md` (frozen) → plan
`plans/technology-boundary-invariant-implementation-plan-v2.md` (frozen)
→ live `plans/prompt76/todo.md` (phase sections TB0–TB11, RT, WU-RTD;
`[agent]`/`[owner]` items with evidence pointers; owner DB legs carry
exact `go test` commands) → evidence
`plans/evidence/tech-boundary/*-v1.log` (red-then-green per unit) →
review `plans/prompt76/prompt_adv.md`. Retired tracker
`plans/tech-boundary_progress.md` holds one closing pointer edit.
