# Pre-G6 Adversarial Review — Prompt30 (checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** pre-G6 review of the G5 workstream (PG18 lane formalization, doc REPLACE batch, release/freeze docs, E-1/E-2 parser hardening, charter-amendment preparation) plus the G4 publication assessment's accuracy. Assume completion claims may be inaccurate. Verify from source, diffs, and fresh execution. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. `adv_review_prompt25/27/28/29.md`, `prompt26.md`, `prompt29.md`, `prompt19_post.md`, `prompt22_post.md`, `prompt23.md`, `roadmap4_progress.md`, `CONTAINERS.md`; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local; remote branch absent post-G3-merge consumption — verify).
- G5 range `5cc46a9..HEAD` (8 commits at packet assembly + this packet's docs commit; establish exact HEAD yourself): Phase 0 assessment `5c55b8c`, G5-02 `fb08b0b`, G5-03 `48fc944`+`042735f`, G5-05/06 `7a946b0`, E-1/E-2 `7ca56e3`, G5-07 prep `483f353`, manifest regen `c64eaec`.
- Read `prompt23_plan_acceleration.md` (Phases 2–3), V3 §§17–20 + G5 card texts, evidence `g502/g503/g505-g506/g5-e1e2/g507/g5-index` logs, `g4-publication-assessment.md`, charter amendment draft, TB v2 draft, and canonical tracker G5 lines.

## 3. Scope — verify claims, hunt for overstatement

1. **G5-02 formalization honesty:** digest copies (3) still pinned equal by executed test; module pins exact; root-gate mechanism characterization accurate (fail-zero + unexpected-skip gate, no exact root count pin — refute if an exact pin actually exists or the skip gate is weaker than claimed); new composed lanes (scripts/hermetic) genuinely in framework:check and passing (run them); skip-allowlist curation legitimate (each added entry binding-gated, counts correct, no blanket allows); PG19 absence proof (grep yourself: lanes/digests/jobs/rows).
2. **G5-03 docs batch:** README claims now true (framework posture, local-first DB, layout, docs index links resolve); rewritten skills (skills-author, studio-agent-worker) describe only tools/commands that exist today (verify referenced task names exist; generated blocks/digests current); GUIDELINES/PROTOCOL/dev-contract/SKILLS "verified aligned, no edits" claim — spot-check for stale claims the batch missed; TB v2 draft honestly marked non-governing (policy:check still enforces v1-derived gates; no silent v2 enforcement snuck in).
3. **G5-05/G5-06:** release docs accurate (ops targets exist, migration steps match landed behavior incl. role/target/egress/one_shot requirements, limitations honest); freeze guidance matches V3 §26.5/26.6 and the manifest/gate as built; capability.md alignment note accurate (normative pointers resolve).
4. **E-1/E-2 hardening:** task-scoped parser really scopes to `tasks.check` (construct evasions: decoy indents at multiple levels, foreign cmds before/after, check task renamed/duplicated, flow-style cmds, anchors); executed mutations in shipped tests actually run the parser (not inspection); shipped manifest still validates through hardened parser.
5. **G5-07 prep:** charter draft enumerates ALL PG19 sites in current charter (re-grep yourself; count must match); amendments don't smuggle scope changes (diff draft intent vs V3/Prompt5 decisions); approval block truly blank/unapproved; charter file itself untouched (`git diff` on charter = empty across range); G5-04 boundary respected (no downstream edits anywhere in range).
6. **G4 publication assessment accuracy:** range/commits/files counts correct; secrets-scan claim reproducible (re-run your own patterns over the range diff); remote-state claims (branch absence, main SHA) current; review-artifact untracked flag accurate; gate transcripts cited exist.
7. **Integration:** framework:check composition (14 checks) matches manifest + taskfile exactly (strict parser — try to desync); manifest digests current at HEAD (regen equality); no accepted G3/G4 review reopened without regression evidence; preserved dirt untouched by every G5 commit (per-commit name lists).

Out of scope: executing G6, hosted proofs (NOT RUN), approving charter/TB-v2 (owner), re-reviewing G2–G4 acceptance absent regression.

## 4. Required gates (freshly executed by you; label exactly)

- `task framework:check` — **must run to completion EXIT 0** (author's run at `c64eaec` claimed EXIT 0, transcript `localgate-20261211T210306Z-p2612133`; reproduce, do not carry).
- Focused: `go test ./policy/ ./scripts/ -count=1`, `task skills:check`.
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt30.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (G5 complete as scoped; G6 execution may proceed under mandate after owner publication/charter decisions) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `NEEDS REWORK` / `BLOCKER`.
- **Per-item disposition:** G5-02, G5-03, G5-05, G5-06, E-1/E-2, G5-07-prep, Phase-0 assessment each COMPLETE / COMPLETE-AS-SCOPED / PARTIAL with `file:line` evidence; OPEN items with reproduced failures.
- **Gate results:** exact commands, labels, counts, transcripts.
- **Unverifiable list** + residuals carried into G6 (charter approval, TB-v2 approval, G4 publication, hosted legs, freeze).

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/PR/merge, charter/TB approval, hosted operations, or release — all remain owner decisions.
