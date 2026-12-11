# Scoped Adversarial Re-Review — Prompt21 OBS-1/OBS-2 Remediation (Prompt22)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt21 OBS-1/OBS-2 remediation (commit `c3208df`): the `framework:check` composition validator hardening in `policy/frameworkmanifest.go`. Prompt21's APPROVE for G3 stands unless this fix regresses it; do not repeat the full Prompt21 review. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md` for containers. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md` modified; `CONTAINERS.md`, `prompt19_post.md`, `prompt20.md`, `roadmap4_progress.md` untracked; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local only).
- Reported HEAD `c3208df`; remediation range `6525f88..c3208df` (single commit). Read `adv_review_prompt21.md` OBS-1/OBS-2 verbatim, the `c3208df` diff, `plans/evidence/v0-2-0-impl/g309-composition-hardening-v1.log`, and the canonical tracker line recording this remediation.
- Note: `adv_review_prompt21.md` and `milestone6.md` in `plans/prompt82/` are owner-preserved artifacts; treat them as inputs, not as tree state to "fix".

## 3. Scope (exactly OBS-1/OBS-2)

1. **Parser correctness:** `ValidateFrameworkComposition` in `policy/frameworkmanifest.go` must parse only actual `cmds:` list items (comments/descriptions/other tasks never count), normalize the frameworkgen invocation to `framework:manifest` and `task X` / `- task: X` forms to `X`, and fail closed on missing, duplicate, or unknown entries (strict set equality with `FrameworkManifestChecks`). Hunt for parser evasions: entries at unexpected indentation, flow-style cmds, block scalars, anchors, entries after dedent, Windows line endings, `task:` mapping form misuse. Report any evasion you can construct against temp taskfile bytes (do not modify the real tree).
2. **Executed mutations (OBS-1):** confirm the shipped tests actually execute the taskfile-level mutations (removed composition line; comment-masked token; duplicate; unknown extra; missing cmds) rather than only asserting manifest-list removal. Run them fresh.
3. **No gate weakening:** all 12 mandated checks still composed in the real `Taskfile.framework.yml` (unchanged file — verify via `git diff 6525f88..c3208df` name list: only validator/test/evidence/tracker files changed; manifest unchanged and still valid, digest intact).
4. **Evidence honesty:** `g309-composition-hardening-v1.log` claims match reproduced behavior (gate run, counts, transcript `localgate-20261211T141203Z-p2295536`).

Out of scope: re-opening Prompt21 areas, O-01/O-02/O-04/O-05/O-07 carry-forwards, G4 design.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./policy/ -run 'TestFramework' -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's post-fix run claimed EXIT 0; reproduce, do not carry).
- Container inventory afterward (`label=studio.devtest.managed=true`): empty or accounted.
- Anything not run is NOT RUN with reason, never PASS.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt22.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (OBS-1/OBS-2 closed; G3 stands accepted pending owner publication decision) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN`.
- **Per-check disposition:** §3 items 1–4 CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion/mutation reproduced.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior. APPROVE does not authorize push/merge — those remain separate owner actions after the exact-range publication assessment.
