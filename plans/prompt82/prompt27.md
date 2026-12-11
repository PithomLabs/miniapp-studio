# Scoped Adversarial Re-Review — Prompt26 OBS-A/OBS-B/Symlink Remediation (Prompt27)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt26 bounded G4 remediation (OBS-B failed-turn residue, OBS-A orphan ownership, Sprite symlink confinement). Prompt25's other findings stand accepted per Prompt26; do not repeat the full Prompt25 review unless this remediation regresses them. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md` modified; `CONTAINERS.md`, `prompt19_post.md`, `prompt22_post.md`, `prompt23.md`, `roadmap4_progress.md` untracked; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `78c8fd8`; remediation range `fd40d0c..78c8fd8`: `12a8f82` OBS-B, `d33a6cb` OBS-A, `78c8fd8` symlink confinement (+ this prompt's docs commit).
- Read `prompt26.md` (owner disposition), `adv_review_prompt25.md` OBS-A/OBS-B/symlink findings verbatim, the three fix diffs, and `plans/evidence/v0-2-0-impl/g4-remediation-obs-v1.log`.

## 3. Scope (exactly the three findings — try to evade each fix)

1. **OBS-B:** Post-turn residue inspection must run on every exit (success, fn error, cancellation). Construct evasions: residue written then fn returns error; ctx cancelled mid-turn; replacement itself fails; disconnect fails. Verify errors.Join preserves each independently (execution sentinel, residue, replacement, disconnect) and generation fencing/replacement actually occurs. Check cleanup truly cannot be skipped via ctx (WithoutCancel usage) or lister error paths (lister failure after fn error must not mask residue handling silently).
2. **OBS-A:** Sweep deletion requires deployment-id present AND `studio-role=2b` AND not kept. Construct evasions: whitespace-only deployment-id, marker case variants, marker present but deployment-id for a KEPT deployment under different casing, metadata maps mutated post-listing. Confirm unknown/unmarked machines survive in unit AND teardown contexts, marked-stale still deleted, kept preserved.
3. **Symlink confinement:** cache symlink → outside target write must be detected via resolution and trigger replacement; resolver error on a new path must fail closed as residue; inside-cache resolution allowed. Probe evasions: resolver returns relative path, `..` segments in resolved output, symlink chains (link→link→outside), new path that is itself a directory symlink created mid-turn. Lexical-only mode (nil resolver) must be documented as weaker wherever claimed.
4. **No regressions:** G4-01 adoption, G4-02 clean/cache turns, G4-06 teardown sweep semantics (marked shapes), egress/admission paths unchanged except intended residue/sweep behavior. Diff inspection: only remediation-scoped files changed in range.

Out of scope: re-opening other Prompt25 areas, O-01/O-02/E-1/E-2 carry-forwards, G5/G6 design, hosted ops (NOT RUN).

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./fly/ ./deploy/ ./admit/ -count=1` — must pass (or label failures precisely).
- `task framework:check` — must run to completion EXIT 0 (author's run at `78c8fd8` claimed EXIT 0, transcript `localgate-20261211T161628Z-p2420491`; reproduce, do not carry).
- Container inventory afterward (`label=studio.devtest.managed=true`): empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt27.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (OBS-A/OBS-B/symlink closed; G4 may be accepted, G5 may proceed under mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (finding unfixed, with reproduced evasion).
- **Per-finding disposition:** each of the three findings CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/PR/merge or G6 hosted operations — publication remains a separate owner decision after this checkpoint.
