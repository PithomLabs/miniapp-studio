# Consolidated G4+G5 publication assessment

Date: 2026-12-11. Assessor: implementation agent (docs-only pass;
no tests rerun — assessed revisions already passed at exact SHAs,
per Prompt23 risk-based testing). Decision requested: owner
publication authorization for the exact range below. This
assessment performs no push, PR, merge, or branch operation.

## Exact range

- Base: `8cd68c6` (accepted G3 head; parent of merge `d567d38`
  on `origin/main` via PR #15 — ancestry re-verified by fetch
  at G4 preflight and ls-remote this session).
- Head assessed: `9cbeca3`.
- Range `8cd68c6..9cbeca3`: **32 commits, 86 files,
  +5646/−201**:
  - G4: `cd3524e` plan · `dfd45b0` G4-01 · `51aec1c` G4-02 ·
    `549268e` G4-07 · `0a2a0ca` tracker fix · `2907067` G4-03 ·
    `28c7529` G4-04 · `ea7048d` G4-05 · `9507dac` G4-06 ·
    `d87bcae` manifest regen · `46e597e` fence allowlist ·
    `fd40d0c` acceptance index
  - Prompt26 remediation: `12a8f82` OBS-B · `d33a6cb` OBS-A ·
    `78c8fd8` symlink · `1d806c5` evidence+Prompt27
  - G5: `5c55b8c` Phase 0 · `fb08b0b` G5-02 · `48fc944` G5-03 ·
    `042735f` digest fix · `7a946b0` G5-05/06 · `7ca56e3`
    E-1/E-2 · `483f353` G5-07 prep · `c64eaec` manifest regen ·
    `f9726e3` acceptance index
  - Prompt31 remediation: `e0f3d48` R-2 (plain dup) ·
    `c367796` R-1 (charter clause 14) · `f8e9814` transcript+
    Prompt32 · `beffd03` Prompt33 YAML hardening ·
    `9cbeca3` Prompt34 commission
- Remote state at assessment: `origin/main` = `d567d38`;
  **`vision/v02-impl` does not exist remotely** (consumed by the
  PR #15 merge). Publication = fresh branch push of local HEAD
  + PR to `main`. History is linear atop the merge parent — a
  normal fast-forward-eligible push, no force push exists or
  is needed. This assessment commit itself extends the range by
  one docs commit (freeze the range at decision time).

## Changed files by area (top-level counts)

plans 30 · skills 18 · fly 11 · deploy 7 · policy 5 · docs 5 ·
admit 3 · root taskfiles/scripts/runtime 1 each (+ framework-
contract manifest, README). Full list: `git diff --name-only
8cd68c6..9cbeca3` (86 files).

## Secrets scan (re-run at writing time)

Range diff scanned for private-key headers, AWS/GitHub/OpenAI/
chat token shapes, and password/api-key assignments:
**no matches**. Known-disposable local test password constant
pre-exists outside this range (0 occurrences in diff).

## Review coverage (all preserved in worktree)

| Review | Verdict | Fate |
|---|---|---|
| Prompt21 (post-G3) | APPROVE (owner-accepted) | G3 merged PR #15 |
| Prompt22 (OBS-1/2 narrow) | APPROVE | closed; E-1/E-2 spawned pre-G6 hardening (landed in G5) |
| Prompt25 (post-G4) | APPROVE issued, owner-downgraded to PASS WITH REMEDIATIONS (prompt26) | OBS-A/OBS-B/symlink remediated |
| Prompt27 (Prompt26 re-review) | OBS-A/B CLOSED; symlink 1 gap | Prompt33 spelling hardening |
| Prompt29 (Prompt28 re-review) | APPROVE (owner-accepted) | G4 formally accepted |
| Prompt30 (pre-G6/G5) | PASS WITH REMEDIATIONS (R-1 count, R-2 dup bypass) | Prompt31 bounded cycle |
| Prompt32 (R-1/R-2 narrow) | R-1 CLOSED; R-2 spelling residual OPEN | Prompt33 YAML fix |
| Prompt34 (Prompt33 re-review) | APPROVE (owner-accepted) | R-2 CLOSED; G5 technically accepted |

Review artifacts (adv_review_prompt25/27/28/29/30/32/34,
prompt26/29/31, milestone6) currently sit **untracked** in the
worktree — recommended preservation commit (precedent
`b4c7a57`) before or with publication so the review chain ships
with the code it accepted. Agent has not committed them (owner
artifacts; untouched).

## Gate evidence at assessed revisions (carried, exact-SHA)

- `task framework:check` EXIT 0 at `46e597e` (G4 acceptance;
  transcript `localgate-20261211T154109Z-p2372863`).
- `task framework:check` EXIT 0 at `c766eb6` (Prompt27 fix;
  transcript `localgate-20261211T165046Z-p2471131`).
- `task framework:check` EXIT 0 at `c64eaec` (G5 acceptance;
  transcript `localgate-20261211T210306Z-p2612133`).
- `task framework:check` EXIT 0 at `beffd03` tree (Prompt33;
  transcript `localgate-20261212T002057Z-p2777486`).
- Managed-container inventory empty after each composed run.
- Manifest validator re-verified OK at `9cbeca3` tree this
  session (docs-only deltas since `beffd03` do not enter
  digested inputs).

## Residuals + owner-pending decisions (unchanged honesty)

1. **G4+G5 publication itself** — this assessment requests it.
2. **Charter amendment** (PG18-only, 14 clauses + Capability/
   freeze/Growth insertions): DRAFT in
   `plans/prompt82/charter-v0.2.0-amendment-pg18-v1.md`,
   approval block blank — owner signature required; charter
   file untouched until then.
3. **TB policy v2**: DRAFT in
   `docs/architecture/technology-boundary-policy-v2-DRAFT.md`;
   v1 still governs `policy:check` until owner approval.
4. **Hosted legs** (Neon PG18 T2/hosted, Fly Machine/Sprite
   proofs, egress/rollout/teardown hosted depths): NOT RUN —
   G6 owner-terminal.
5. **Final freeze + release go/no-go**: G6 owner decisions;
   manifest herein is a candidate only.
6. Carried observations: O-01 (broker commit-window), O-02
   (receipt taxonomy) — tracked, non-blocking.

## Preserved worktree dirt (excluded from every commit)

Modified: `AGENTS_CONTAINER.md`, `cmd/studio/devtestreap.go`,
`cmd/studio/devtestreap_test.go`, `scripts/runtime/test-db.sh`.
Untracked: `CONTAINERS.md`, `plans/prompt82/adv_review_prompt25.md`,
`adv_review_prompt27.md`, `adv_review_prompt28.md`,
`adv_review_prompt29.md`, `adv_review_prompt30.md`,
`adv_review_prompt32.md`, `adv_review_prompt34.md`,
`prompt19_post.md`, `prompt22_post.md`, `prompt23.md`,
`prompt26.md`, `prompt29.md`, `prompt31.md`,
`roadmap4_progress.md`; gate-generated localgate artifacts.

## Recommendation

Authorize: (1) preservation commit for the untracked review
artifacts above (agent-executed, docs-only), (2) fresh push of
`vision/v02-impl` at the frozen assessment HEAD, (3) PR to
`main` titled for G4+G5. Merge remains the owner's hand.
Alternatives: push only (hold PR), or hold all — G6 entry
checklist below assumes merge eventually lands; G6 execution
does not start before it.

## G6 entry checklist (preparation only — nothing executed)

Owner gates first: (a) publication+merge of this range,
(b) charter amendment signature, (c) TB-v2 decision.

Agent-side G6 prep after those gates:
1. RC cut from merged `main`; regenerate candidate manifest at
   RC SHA; freeze-candidate digests locked for review.
2. Full local matrix at RC: `task framework:check` + kernel T2
   reference path check (owner-bound Neon branch for hosted
   legs only) + conformance families re-run at RC.
3. Evidence pack assembly (per-milestone logs, gate transcripts,
   review chain Prompt21–34, residuals register).
4. Pre-G6 checkpoint prompt (mandatory, AGENTS §6.3): frozen
   RC snapshot, packet, independent review, stop for APPROVE.
5. Owner-terminal handoff notes: Neon hosted acceptance
   (PG18), Fly Machine/Sprite + egress/rollout/teardown hosted
   proofs — executed only under explicit owner authorization
   in the owner's terminal; agent records NOT RUN until then.
6. Freeze verification prep (G6-04 evidence: manifest/source/
   artifact identity, snapshots, K1–K8 inventory, digests) for
   owner approval + go/no-go (G6-05, owner alone).
