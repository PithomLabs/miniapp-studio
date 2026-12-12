# Scoped Adversarial Re-Review — Prompt27 Symlink Hardening (Prompt28)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the final Prompt27 symlink hardening (commit `c766eb6`). OBS-A and OBS-B were closed by Prompt27 and accepted by the owner — do not reopen them unless this commit regresses them (check preservation, §3.3). Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md` modified; `CONTAINERS.md`, `prompt19_post.md`, `prompt22_post.md`, `prompt23.md`, `roadmap4_progress.md`, `adv_review_prompt25.md`, `adv_review_prompt27.md`, `milestone6.md`, `prompt26.md` untracked owner artifacts; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `c766eb6`; range `1d806c5..c766eb6` (single fix commit + evidence/tracker). Read `adv_review_prompt27.md` symlink finding verbatim, the `c766eb6` diff, and `plans/evidence/v0-2-0-impl/g4-remediation-symlink-v1.log`.

## 3. Scope (exactly three checks)

1. **Relative/malformed resolver rejection:** `validResolvedPath` contract (non-empty + absolute + clean) must hold for every successful resolver result in the residue path; relative (`../../tmp/studio-cache/z`, plain relative), empty, and unclean (`/./`, `//`) outputs must fail closed as residue with fencing/replacement — never normalized into validity. Probe beyond the shipped cases: resolver returning `/tmp/studio-cache` itself, trailing-slash forms, `.`/`..` as full output, absolute-but-unclean escapes (`/tmp/studio-cache/../evil` — clean form differs; must reject on contract AND/OR cache grounds), symlink chains ending inside vs outside.
2. **Nil-resolver documentation + callsites:** `NewSpriteRuntime`/`LinkResolver` docs must explicitly state nil = weaker lexical-only checking, not symlink confinement, and that production must supply a resolver. Verify the evidence claim independently: enumerate ALL `NewSpriteRuntime` callsites (production vs test) by grep/AST and confirm zero production callsites pass nil (or report any that do). Check no doc/comment elsewhere overclaims confinement for lexical-only mode.
3. **OBS-A/OBS-B preservation:** the hardening diff must not alter OBS-B always-inspect behavior or OBS-A marker-gated sweep. Re-run/spot-check the Prompt27 closed probes' equivalents (failed-turn residue, marker-gated sweep) at this HEAD; ExecFileLister changes (header parsing, cache-root listing) must not break pre/post diff semantics (duplicate basenames in different dirs, root listing failures).
4. **ExecFileLister correctness:** header-parsed full paths; both default roots listed; a listing failure on either root surfaces as error (fail-closed inspection), never silently partial.

Out of scope: repeating Prompt25/Prompt27 broadly, O-01/O-02/E-1/E-2 carry-forwards, G5 design, hosted ops (NOT RUN).

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./fly/ -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run at `c766eb6` claimed EXIT 0, transcript `localgate-20261211T165046Z-p2471131`; reproduce, do not carry).
- Container inventory afterward (`label=studio.devtest.managed=true`): empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt28.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (symlink seam closed; G4 acceptable, G5 may proceed under mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion).
- **Per-check disposition:** §3 items 1–4 CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced (overlay probes encouraged).
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/PR/merge or hosted operations — publication remains a separate owner decision.
