# Post-G4 Adversarial Review — Prompt25 (mandatory checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** post-G4 review of the Fly runtime + lifecycle workstream. Assume card-completion and honesty claims may be inaccurate — especially every EX flip (EX-05 gap narrowing, EX-10 residual close, EX-11 enforced), the one-shot DEFER, and live-shape claims. Verify from source, diffs, and fresh execution. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md` for containers. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md` modified; `CONTAINERS.md`, `prompt19_post.md`, `prompt22_post.md`, `prompt23.md`, `roadmap4_progress.md` untracked; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local, ahead of merged G3 head `8cd68c6`; `origin/main` at merge `d567d38`).
- Range `8cd68c6..HEAD` (11 commits at packet assembly; establish exact HEAD yourself): plan `cd3524e`, G4-01 `dfd45b0`, G4-02 `51aec1c`, G4-07 `549268e`+tracker `0a2a0ca`, G4-03 `2907067`, G4-04 `28c7529`, G4-05 `ea7048d`, G4-06 `9507dac`, manifest regen `d87bcae`, fence allowlist `46e597e`.
- Read `prompt24_plan_g4.md` (incl. owner addendum), V3 §§10/14/16/19/20, evidence `g4-traceability-v1.log` + `g401…g406-*.log` + `g4-index-v1.log`, canonical tracker G4 lines, and Prompt21/22 APPROVEs for carried observations (O-01..O-07, E-1/E-2).

## 3. Scope — verify lifecycle truth, not adapter familiarity

1. **G4-01 Machine contract:** Start/Stop/Restart verbs semantics on fake + live-client shapes (live shapes must be honestly docs-derived, LiveProof-gated, never called live); MachineRuntime drain order stop-claim→stop→pool-close actually enforced (try to break ordering/concurrency); SIGINT context; orphan sweep deletes only non-kept deployment-ids; reconciler adoption still exactly-once.
2. **G4-02 Sprite contract:** per-(app,tenant) boundary cannot collide or share; turn statelessness residue detection cannot be evaded via cache-dir tricks (path canonicalization bypasses: `..`, symlinks, relative forms, case); generation fencing after Replace; idle sweep honesty when provider SetPower unsupported; 2a credential/DB surface absence (spec fields, labels, turn execution).
3. **G4-07 egress:** Sprite validation/default-deny cannot be bypassed (wildcard forms, whitespace, sole-rule edge cases); adapter boundary really normalizes before provider call; admission rejects restricted Machine/local always (try declaration variants: missing target, unknown target, sprite+machine combos); EX-05 record honesty (still bounded-gap — agree or refute with evidence).
4. **G4-03 one-shot DEFER:** decision record matches V3 §10 five conditions; guard (`oneshot/disabled`) cannot be bypassed by declaration variants; no enabling code path exists (grep).
5. **G4-04 deploy binding:** per-component refusals trigger independently (tamper each component yourself on a double/local backend); first-boot identity-through-current-link proof is real (link substitution attacks); Deploy refuses mismatched records upfront; no credential material in records/receipts.
6. **G4-05 rollout/rollback:** compat window enforced (version bump, one-step migration); readiness gate precedes switch (service-fault injection); drain-or-fence bound honored (never unbounded); paired rollback restores wholesale and gate flips; check Deploy split didn't break G4-04 verify (matrix re-run).
7. **G4-06 teardown:** destruction proof is real (re-list absence — try residue injection beyond the shipped one: undeleted subdirs, link recreation races); partial-failure resume idempotence; receipt retained with no secrets; zombie sweep scope correct (kept deployments survive in non-teardown sweep use).
8. **Credential boundary (§4 addendum):** Fly management credentials absent from 2a/2b workload specs/configs/logs/evidence (grep new code for token/secret handling); machines-fence allowlist extension (`fly`, `deploy`) justified and minimal — refute if it widens live-client reach beyond injected-API composition; LiveProof gate intact (od5gate test).
9. **Integration:** no parallel lifecycle/deploy machinery beside existing seams (t1/lifecycle Manager duplication in MachineRuntime is documented inline-implementation — judge whether the no-t1-edge rationale holds); registry flips (EX-10/EX-11) truthful; manifest regenerated (digests current at HEAD); tracker honesty per card.

Out of scope: G5/G6 design, hosted Fly/Neon proof (NOT RUN — owner-terminal G6), reopening G2/G3 accepted reviews absent concrete regression.

## 4. Required gates (freshly executed by you; label exactly)

- `task framework:check` — **must run to completion EXIT 0** (author's run at `46e597e` claimed EXIT 0, transcript `localgate-20261211T154109Z-p2372863`; reproduce, do not carry).
- Focused: `go test ./fly/... ./deploy/ ./admit/ ./policy/` fresh.
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason, never PASS.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt25.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (G4 complete; G5 may proceed under mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `NEEDS REWORK` / `BLOCKER`.
- **Per-card disposition:** G4-01/02/03/04/05/06/07 each COMPLETE / COMPLETE-AS-SCOPED / PARTIAL with `file:line` evidence; OPEN items with concrete reproduced failures (especially any evasion you construct).
- **Credential-boundary finding:** explicit verdict on §3.8.
- **Gate results:** exact commands, labels, counts, transcripts.
- **Unverifiable list** (hosted proofs) and residuals to G5/G6.

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/PR/merge (owner publication decision) or G6 hosted operations.
