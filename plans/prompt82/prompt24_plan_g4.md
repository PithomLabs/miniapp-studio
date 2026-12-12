# Prompt24 execution plan — G4 Fly runtime + lifecycle (AGREED)

**Status:** Agreed via owner Q&A (2026-12-11). G4 execution starts only on a
separate owner "go" in build mode. Governing inputs: V3 plan §19 G4 cards,
`prompt23_plan_acceleration.md` (Phase 1), Prompt21/Prompt22 APPROVEs.

## Decisions recorded (owner Q&A)

1. **Branch:** Continue on existing local `vision/v02-impl` atop `8cd68c6`.
   Merge `d567d38` is a true merge (parents `0fef066` + `8cd68c6`), so the
   next PR diff stays G4-only. No new branch, no reset/rebase/switch.
   Push/PR only at G4 acceptance on owner authorization; merge retained
   by owner.
2. **G4-03 one-shot:** Evidence-first, default documented DEFER. Implement
   a one-shot contract only if a concrete v0.2.0 need is demonstrated
   during execution; absent that, land the DEFER decision record. No
   unsafe surface invented to fill the card.
3. **G4-07 egress scope:** Resolution + admission binding. Decision record
   naming the enforceable egress point per target, admission/matrix
   updates, adapter-level configuration proven on fakes. EX-05 flips to
   enforced only if a real binding lands; hosted egress proof stays
   NOT RUN (G6).
4. **Hosted operations:** Fakes/local proofs only in G4. Zero live Fly or
   Neon operations during execution; hosted verification is G6
   owner-terminal.

## Verified starting point (2026-12-11, read-only checks)

- PR #15 MERGED: merge commit `d567d38d970b411b3f94192db4e1970f1233e75b`
  on `origin/main`, parents `0fef066` (prior main) + `8cd68c6` (G3 head).
  G3 is merged and closed; Prompt21/Prompt22 APPROVEs stand and are
  never reopened without concrete regression evidence.
- Local `vision/v02-impl` at `8cd68c6` (direct merge parent). Remote
  branch also at `8cd68c6` from the G3 publication push.
- Preserved worktree items (never stage/touch): `AGENTS_CONTAINER.md`
  (modified), `CONTAINERS.md`, `prompt19_post.md`, `prompt22_post.md`,
  `prompt23.md`, `roadmap4_progress.md` (untracked), gate-generated
  localgate artifacts.
- Existing foundations to inspect before building (not assume missing):
  `fly/machines/` adapter + reconcile tests, `fly/sprites.go`,
  `fly/lifecycle.go` + `lifecycle_adapter.go` + contract/fake tests,
  `fly/interfaces.go`, `deploy/bundle.go` + `releaser.go` + `sprite.go`,
  `fly/connectors.go` custody (G2), `t1/lifecycle` Manager composition.

## Preflight (first execution actions, before any edit)

1. Fetch `origin`; verify `8cd68c6` is ancestor of `origin/main`
   (`d567d38`) and local HEAD/branch/index state; record starting HEAD.
2. Inventory preserved dirt (above) — record, exclude from all commits.
3. Re-read V3 G4 card texts (§19) and inspect the foundations above:
   per-card gap analysis recorded in evidence before implementation.
4. Confirm plan-file identity of governing plan
   (`miniapp-studio-v0.2.0-implementation-plan-v3.md`, byte-identical to
   `v3_plan.md` as verified in G3 preflight).

## Execution DAG (all seven cards, Prompt23 Phase 1)

Order adjustable only on proven dependency, rationale in evidence:

1. **G4-01 2b Machine contract** — deterministic authority runtime surface
   contract (Machine lifecycle semantics the 2b Core binds to), built on
   surviving `fly/machines` adapter; fake-provider proofs.
2. **G4-02 2a Sprite contract** — bounded non-authoritative conversational
   runtime surface (no DB handles/credentials), on surviving
   `fly/sprites.go`; negative proofs for authority leakage.
3. **G4-07 GAP-4 Machine egress resolution** (depends G4-01) — Decision 3
   scope: resolution record + admission binding + adapter config on
   fakes; flips EX-05 only with a real enforceable binding.
4. **G4-03 one-shot OR documented DEFER** — Decision 2: evidence
   evaluation first; DEFER decision record (kill-switch rationale,
   revisit trigger, Growth Gate path) unless a concrete v0.2.0 need is
   demonstrated, in which case minimal contract + fake proofs.
5. **G4-04 deploy binding audit + first-boot verify** (depends G3-03,
   landed) — exact-API binding from manifest role/target declarations to
   deploy bundle/releaser; first-boot self-verification on fakes.
6. **G4-05 rolling update + rollback** (depends G4-04) — readiness-gated
   rollout, stop-intake, compat window, rollback armed; flips EX-11.
7. **G4-06 drain/shutdown + teardown/decommission** — LC-8/LC-9 order
   with per-component maxima, destruction proof (re-list absent on fake),
   zombie sweep, audit retention; closes EX-10 residual.

Per-card loop identical to G3: inspect → implement full acceptance →
focused tests during work (fakes/local; `-race` where concurrency;
red-then-green; mutation proofs for fail-closed claims) → versioned
evidence in `plans/evidence/v0-2-0-impl/` → canonical tracker only
(`plans/miniapp-studio-v0.2.0/todo.md`) → focused local commit with
staged-list verification → auto-advance. No per-card owner approvals,
no intermediate status pauses, no repeated accepted reviews, no suite
reruns at identical SHAs without cause (Prompt23 acceleration rules).

## Acceptance boundary

- `task framework:check` to completion at G4 head (includes manifest
  candidate regenerated at G4 HEAD deliberately).
- Lifecycle/egress/rollout/teardown fake-provider proof matrix green.
- Managed-container inventory empty; exact counts/labels reported
  (PASS/FAIL/SKIP/NOT RUN/CARRIED — hosted legs NOT RUN).
- Evidence index for G4 (per-card SHAs + residuals).

## Post-G4 checkpoint (mandatory stop)

Freeze snapshot; record base (`8cd68c6` lineage / merged main) and G4
head SHAs + full range; assemble packet (per-card mapping, target/role
contract proofs, egress resolution, deploy binding, rollout/teardown
evidence, framework:check result, residuals); author independent
post-G4 review prompt (new trust boundary — Decision recorded in
Prompt23 Q&A); request review; bounded findings fixed autonomously +
focused re-review only. **Stop for APPROVE. No G5 start before it.**
Publication (push/PR) only on owner authorization; merge retained
by owner.

## Hard boundaries (unchanged)

No live Fly/Neon/credential operations; no push/PR/merge/branch ops
until the checkpoint authorization point; no V3/ADR/role/Kernel/
provider-scope changes; no third role, no Managed Postgres, PG19
stays deferred, DBOS stays deferred; never reset/clean/stash/
overwrite the worktree; preserved dirt never staged; G2/G3 reviews
never reopened without concrete regression evidence.
