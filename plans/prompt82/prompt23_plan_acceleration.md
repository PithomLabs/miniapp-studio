# Prompt23 execution plan — acceleration mandate + G3 publication → G4 → G5 → G6 (AGREED)

**Status:** Agreed via owner Q&A (2026-12-11). Phase 0 execution starts only
on a separate owner "go" in build mode. Governing inputs:
`plans/prompt82/prompt23.md` (acceleration mandate), V3 plan §19 card
graph, Prompt21 APPROVE + Prompt22 APPROVE (OBS-1/OBS-2 closed;
E-1/E-2 non-blocking parser-hardening observations).

## Decisions recorded (owner Q&A)

1. **Scope:** Immediate step (Phase 0 G3 publication closeout) in execution
   detail, plus G4/G5/G6 outlines with gates. Execution stops at the G3
   publication gate; G4 starts only after the owner's merge authorization.
2. **E-1/E-2 disposition:** Recorded as pre-G6 follow-up hardening, not a
   G3 blocker and not fixed in the publication range (Prompt22 APPROVE
   stands). Scheduled as the first pre-G6 hardening slice (G5 batch or
   G6 prep — assigned at that time, tracked in canonical tracker).
3. **Post-G4 checkpoint:** Included. G4 introduces Fly lifecycle (new trust
   boundary beyond AGENTS §6.3's listed checkpoints); one integrated
   post-G4 adversarial review prompt at G4 acceptance, then stop.
4. **Plan artifact:** this file, `plans/prompt82/prompt23_plan_acceleration.md`.

## Verified starting point (2026-12-11, read-only checks)

- Prompt22 verdict **APPROVE** (`plans/prompt82/adv_review_prompt22.md`);
  acceptance records preserved at `b4c7a57`. E-1/E-2 recorded there as
  pre-G6 hardening.
- HEAD `b4c7a57` on local `vision/v02-impl`; G3 range `6406f4d..b4c7a57`
  (16 commits incl. plan/acceptance docs). Remote branch absent;
  `origin/main` = `0fef066` (G2 merge, PR #14).
- G3 stands accepted (Prompt21 APPROVE + OBS remediation + Prompt22
  APPROVE). Publication is the only open G3 action, and it is
  owner-controlled.
- Preserved worktree items (never stage/touch): `AGENTS_CONTAINER.md`
  (modified), `CONTAINERS.md`, `prompt19_post.md`, `prompt20.md`,
  `roadmap4_progress.md` (untracked), gate-generated localgate artifacts.

## Phase 0 — G3 publication closeout (immediate step)

1. Re-verify exact range `6406f4d..HEAD`: commit list, ancestry in
   `origin/main` (G2 base), clean staged state, preserved-dirt inventory.
2. Confirm E-1/E-2 pre-G6 tracking exists in the canonical tracker
   (added at `b4c7a57`); reference, do not duplicate.
3. Write `plans/prompt82/g3-publication-assessment.md`: exact commit
   range with SHAs, gate evidence summary (framework:check EXIT 0 runs +
   transcripts at `d437e5d`/`5d8ea0c` + post-fix run), honest residuals
   (EX-05→G4-07, EX-11→G4-05, EX-10→G4-06, Layer-2 ops→G6, O-01/O-02,
   O-04 TB-v2/charter→G5/owner, O-07→manifest already landed, stale
   skill prose→G5, E-1/E-2→pre-G6), and publication options for the
   owner's decision (push branch + PR vs other mechanics — mechanics are
   the owner's choice; the agent executes none of them).
4. Canonical tracker line (tracker only; no copy sync unless owner
   redirects). One focused docs commit, explicit pathspecs.
5. **STOP for owner publication decision. No push, PR, merge, branch op.**

## Phase 1 — G4 Fly runtime + lifecycle (only after merge gate resolves)

Dependency order from V3 §19 (adjust only on proven dependency, recorded
in evidence): G4-01 2b Machine contract → G4-02 2a Sprite contract →
G4-07 Machine egress resolution (depends G4-01; flips EX-05) →
G4-03 one-shot contract OR documented DEFER (kill-switch decision record;
no implementation by default) → G4-04 deploy binding audit + first-boot
verify (depends G3-03, landed) → G4-05 rolling update + rollback (depends
G4-04; flips EX-11) → G4-06 drain/shutdown + teardown/decommission
(flips EX-10 residual). Per-card loop identical to G3: inspect → implement
full acceptance → focused tests (fakes/local proofs; hosted Fly NOT RUN,
owner-terminal G6) → evidence → canonical tracker → focused commit →
auto-advance. Integrated G4 acceptance (framework:check at G4 head +
lifecycle/egress/onboarding proofs on fakes) → post-G4 checkpoint prompt
→ **stop for independent APPROVE**. Bounded findings fixed autonomously
+ focused re-review only.

## Phase 2 — G5 PG18, docs, freeze guidance (after post-G4 APPROVE)

Batched independent work: G5-02 PG18 lane formal acceptance + pins;
G5-03 doc REPLACE batch (README, SKILLS, GUIDELINES §2, PROTOCOL,
dev-contract, stale skill prose cleanup incl. skills-author/
studio-agent-worker MCP-era text); TB policy v2 **draft** authored for
the owner approval track (approval itself remains owner's; no policy
version bump without it); G5-04 downstream alignment proposal (SHOULD,
owner-authorized separate change); G5-05 release docs; G5-06 freeze and
agent guidance (capability.md→V3 alignment, freeze/growth policy,
framework:check usage); G5-07 manifest/charter-cut prep (final manifest
content from G5 tree + PG18-only charter amendment drafted for owner
approval — no release on unresolved contradiction). E-1/E-2 parser
hardening lands in this batch or as first pre-G6 slice (Decision 2).

## Phase 3 — G6 release acceptance (agent prep; owner decisions terminal)

RC candidate from merged main line + full local matrix
(`task framework:check` at RC SHA) + evidence pack → pre-G6 checkpoint
prompt → **stop**. Hosted Neon (G6-02) and Fly (G6-03) legs are
owner-authorized/owner-run; agent never claims hosted verification
unperformed. Framework freeze verification (G6-04) is agent-prepared
evidence; owner approves freeze and go/no-go/release/tag (G6-05) alone.

## Acceleration rules (Prompt23 §§1–3, binding throughout)

- One autonomous run per milestone; no per-card pauses, status reports,
  or routine approvals. Routine engineering decisions are the agent's
  within V3; stop only for structural blockers, owner-reserved
  decisions, privileged/hosted operations, or mandatory checkpoints.
- Risk-based testing: focused tests during implementation; broad gates
  only at acceptance boundaries. No suite rerun at an identical source
  revision without cause; docs-only changes trigger no suites; carried
  greens stay labeled CARRIED, never re-presented as fresh PASS.
- No repeated accepted reviews; no duplicate plans/prompts/trackers/
  evidence when canonical artifacts serve. Batch tracker/evidence/commit
  admin into the same run.
- Quality bar unchanged: Role 2a/2b boundaries, security/tenancy/
  lifecycle guarantees, PG18 verification, and layer honesty (never
  claim enforcement at a layer that cannot enforce it) all stay intact.
- Canonical tracker only (`plans/miniapp-studio-v0.2.0/todo.md`);
  focused commits with staged-list verification; preserved dirt and
  localgate artifacts never staged.

## Hard boundaries (unchanged)

No push/PR/merge/branch ops/tags/releases/deployments or hosted
Neon/Fly/credential operations without explicit owner authorization.
No V3/ADR/role/Kernel/provider/product-direction changes. Never
reset/clean/stash/overwrite the worktree. G3 reviews (Prompt21/22)
are accepted and never reopened absent concrete regression evidence.
