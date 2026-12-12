# Scoped Adversarial Re-Review — Prompt33 Final Closures (Prompt36)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt33 final closures on top of the Prompt34-approved remediation: P1-a target vocabulary/non-emptiness, P1-d production commit-boundary fencing under serialized transitions, P1-c removal-failure proofs. OBS-A/OBS-B and Prompt34-closed items stand unless these commits regress them. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. reviews/prompts/posts; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local ahead of PR #16 head `1aed13e` by the remediation commits; establish exact HEAD/range yourself).
- Range `9cbeca3..HEAD`: `45e20f0` P1-a, `8353561` P1-d, `c1da372` P1-c tests, + evidence/tracker + this prompt. Read `adv_review_prompt34.md` residuals, the owner Prompt33 constraints (epoch monotonicity/no-ABA, commit-boundary proof, atomic transition, typed not-found, teardown propagation), the three diffs, and `plans/evidence/v0-2-0-impl/g4-pr16-final-closures-v1.log`.

## 3. Scope (exactly the three closures — try to break each)

1. **P1-a target vocabulary:** empty, whitespace-only, miscased, and unknown targets refused on BOTH stored and expected sides, including both-empty; no normalization into validity. Probe additional variants (trailing spaces, case, unknown words) via overlay tests against `verifyRecordAt`.
2. **P1-d production fencing:** (i) epoch capture at Rollout/Rollback/Deploy entry + re-validation inside the serialized transition — a stale rollout must be fenced BEFORE any switch/swap and must never overwrite a newer live release (deterministic interleave probes: park-before-switch and park-inside-swap; verify gate.current and symlink target always agree after every interleaving you construct); (ii) epochs never reuse/restore (ABA: token from epoch N of release R must stay fenced after switch-away-and-back); (iii) swap/verify failures restore gate+link verified or surface `errDeploymentUnhealthy` with gate left fenced (never false success); (iv) nil gate refused everywhere (Rollout, Rollback, Deploy) before writes/activation; (v) drain-timeout semantics: outstanding tokens → fenced proceed; naked inflight → fail closed unswitched. Confirm plain Deploy (first deploy) is gated and covered.
3. **P1-c removal proofs:** injected file-removal and empty-dir-removal failures abort teardown with step errors and produce NEITHER `destruction-proven` NOR a receipt. Probe additional removal-failure placements (link removal, nested file removal) if constructible deterministically.
4. **Preservation:** OBS-A marker sweep, OBS-B always-inspect, symlink resolver contract, E-1/E-2 parser protections, G5-02..06 work — spot-check via focused suites; diff inspection confirms range touches only deploy verify/rollout/teardown tests + evidence/tracker (+ go.mod already recorded in Prompt33 base).

Out of scope: repeating Prompt30/32/34, charter/TB approvals, G6 design, hosted ops.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./deploy/ -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run claimed EXIT 0, transcript `localgate-20261212T034943Z-p2929693`; reproduce, do not carry).
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt36.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (the three closures hold; PR #16 + remediation range mergeable pending owner decision) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion).
- **Per-closure disposition:** P1-a, P1-d, P1-c each CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize pushing the remediation commits, updating/merging PR #16, signing charter/TB-v2, hosted operations, or release.
