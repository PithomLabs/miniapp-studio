# Pre-G6 Adversarial Review — Prompt37 (checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** pre-G6 review of the release-candidate preparation: merged-main identity, RC manifest, local matrix evidence, and owner-decision readiness. G6 execution (hosted proofs, freeze, release) has NOT happened and must not be claimed. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. all `adv_review_prompt*.md`, prompts/posts, `roadmap4_progress.md`, `CONTAINERS.md`; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local; contains merged main via fast-forward).
- RC head at packet assembly `f9db658` on merged main `534732a` (PR #16 merge, parents `d567d38` + reviewed `9c78ff6`). Establish exact HEAD/range yourself.
- Read `g6-index-v1.log`, `g4-g5-publication-assessment.md`, charter amendment draft (`charter-v0.2.0-amendment-pg18-v1.md`), TB v2 draft, Prompt21–36 verdict chain (adv_review files in worktree), canonical tracker G5/G6 lines.

## 3. Scope — RC readiness and decision readiness only

1. **Merge identity:** `9c78ff6` ancestor of `origin/main`; merge commit parents correct; RC tree == reviewed tree (diff empty except manifest provenance); no unreviewed commits snuck into the merged range (compare PR #16 commit list vs range).
2. **Manifest integrity:** candidate at RC regenerates byte-identical (except source_commit provenance semantics as documented); digests current vs tree (registry/catalog/conformance/skills/taskfile/exports); kind=candidate (no freeze claim anywhere in RC artifacts/docs).
3. **Local matrix evidence:** author's `framework:check` EXIT 0 at RC is real — reproduce it (or the hermetic/scripts/policy subsets plus P7) and confirm counts/transcripts exist as cited. Hosted legs must be labeled NOT RUN everywhere (docs, tracker, evidence) — hunt for any hosted overclaim.
4. **Owner-decision readiness:** charter draft completeness (14 clauses, broad zero-hit criterion, blank approval block, charter untouched in history); TB-v2 draft honestly non-governing (policy:check still enforces v1-derived gates; no silent v2 enforcement); G6 checklist accuracy (remaining steps match V3 §19 G6-01..05 and owner gates).
5. **Residual honesty:** EX-05 gap, live-shape docs-derived status, O-01/O-02, E-1/E-2 closure, preserved-dirt inventory — verify each against source/tracker; flag any understatement.

Out of scope: executing G6 hosted legs, signing anything, G3–G5 re-review absent regression in RC range, release decisions.

## 4. Required gates (freshly executed by you; label exactly)

- `task framework:check` — must run to completion EXIT 0 (author's RC run claimed EXIT 0, transcript `localgate-20261212T083944Z-p3022256`; reproduce, do not carry).
- `go run ./cmd/frameworkgen -root . -check` and `task skills:check` fresh.
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt37.md` containing:

- **Review identity:** verified HEAD, RC/merge identities, worktree condition, date, method.
- **Verdict:** `APPROVE` (RC prep sound; G6 may proceed to owner-gated execution) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `BLOCKER`.
- **Per-check disposition:** §3 items 1–5 READY or OPEN with `file:line` evidence.
- **Gate results:** exact commands, labels, counts, transcripts.
- **Owner-decision list:** charter signature, TB-v2 decision, hosted-leg authorizations, publication already done (PR #16 merged) — explicitly NOT decided by this review.

Judge by reproduced behavior, not log claims. APPROVE does not authorize hosted operations, freeze, tag, or release.
