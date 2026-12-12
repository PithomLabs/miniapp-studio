# Scoped Adversarial Re-Review — Prompt31 R-1/R-2 Remediation (Prompt32)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt31 bounded remediation (R-2 duplicate `check:` parser bypass; R-1 charter amendment completeness). Prompt30's accepted areas (G5-02/03/05/06, E-1/E-2 first-order protections, G4 publication assessment) stand unless this remediation regresses them — do not repeat Prompt30 broadly. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. `adv_review_prompt25/27/28/29/30.md`, `prompt26.md`, `prompt29.md`, `prompt31.md`, posts, `roadmap4_progress.md`, `CONTAINERS.md`; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `c367796`; remediation range `f9726e3..c367796`: `e0f3d48` (R-2 parser fix + tests), `c367796` (R-1 draft/tracker/evidence). Read `prompt31.md`, `adv_review_prompt30.md` R-1/R-2 verbatim, both diffs, and `plans/evidence/v0-2-0-impl/g5-r1r2-remediation-v1.log` (+ appended correction in `g507-charter-v1.log`).

## 3. Scope (exactly R-1 + R-2)

1. **R-2 parser:** duplicate `check:` definitions are rejected in ALL completeness combinations (first-complete/second-incomplete — the reproduced evasion — first-incomplete/second-complete, duplicate-complete). Probe beyond shipped tests: duplicate where second `check:` appears after a foreign task, duplicate with different indentation flavors, `check:` appearing inside cmds strings/comments (must not count), renamed-task variants. Confirm validator-vs-`task` semantics now cannot disagree (last-wins execution vs explicit rejection). Confirm prior E-1 protections (decoy indents, foreign cmds, flow/anchor forms) still reject.
2. **R-1 charter draft completeness:** independently re-grep the charter with the broad pattern (`PG19|PostgreSQL 19|postgres:19|19-alpine`, case-insensitive) — every hit must be enumerated in the draft with sane amended text (14 expected; refute by finding a 15th or a misquoted clause). Zero-hit criterion in the draft must use the broad pattern. Verify scope discipline: draft amendments cover only PG19-related clauses + the stated Capability/freeze/Growth insertions; no silent scope changes; charter file itself untouched in range (`git diff` on charter empty); approval block still blank; tracker count says 14 and matches draft.
3. **Preservation:** OBS-A/OBS-B/symlink accepted behaviors unchanged (spot-run their tests); G5-02 lane composition (14 checks) intact; manifest still validates (digests current; parser change does not alter taskfile/manifest bytes).

Out of scope: signing charter/TB-v2 (owner), G6 design, hosted ops, reopening accepted G3/G4/G5 areas absent regression from these commits.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./policy/ -run TestFramework -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run at `c367796` claimed EXIT 0, transcript `localgate-20261211T233317Z-p2693297`; reproduce, do not carry).
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt32.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (R-1/R-2 closed; G5 acceptable, G6 may proceed after owner publication/charter decisions) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion or missed clause).
- **Per-finding disposition:** R-1, R-2, preservation each CLOSED or OPEN with `file:line` evidence.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize signing the charter/TB-v2, push/PR/merge, hosted operations, or release.
