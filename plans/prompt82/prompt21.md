# Post-G3 Adversarial Review — Prompt21 (mandatory checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** post-G3 review of the complete Enforcement + Conformance workstream landed since the reviewed G2 base. Assume card-completion and honesty claims may be inaccurate — especially every "bounded-gap", "cannot prove", and "complete" disposition. Verify from source, diffs, and fresh execution. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md` for containers (canonical lanes/labels, verified removal). Preserve the worktree exactly, including preserved dirt listed in §2.

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local only; remote branch absent post-merge).
- G2 base `6406f4d` (parent of merge `0fef066` on `origin/main`, PR #14). G3 head at packet assembly `5d8ea0c`. Range `6406f4d..5d8ea0c` (12 commits; +2 docs commits for this packet/evidence — establish exact HEAD yourself):

| Commit | Scope |
|---|---|
| `f418470` | Agreed execution plan (docs) |
| `500d8bc` | G3-01 EX registry + admission consumption + matrices |
| `f7105f2` | G3-03 role/target matrix (EX-08) + EX-13 authority |
| `466cdf5` | G3-07 authoring hardening (dot-import, dynamic refs, role DB) |
| `6923b76` | G3-08 eight-area catalog |
| `f305ef0` | G3-02 skill generation + drift |
| `25f8728` | G3-05 provenance records + tightening |
| `e852bcc` | G3-04 hermetic meta-tests |
| `602b377` | G3-06 conformance registry (10 families) |
| `d437e5d` | G3-09 manifest candidate + framework:check (+runtime pin curation) |
| `5acab07` | G3-10 Growth Gate template + drift pin |
| `5d8ea0c` | Manifest regen at acceptance HEAD |

- Expected worktree dirt (preserve, do not touch): `AGENTS_CONTAINER.md` modified, `CONTAINERS.md` + `prompt19_post.md` + `prompt20.md` untracked, gate-generated `plans/evidence/test-overhaul/localgate-*` artifacts.
- Read `prompt20.md` (§§3–10 acceptance text), `prompt20_plan_g3.md`, evidence logs `g301/g302/g303/g304/g305/g306/g307/g308/g309/g310-*` + `g3-index-v1.log` in `plans/evidence/v0-2-0-impl/`, canonical tracker `plans/miniapp-studio-v0.2.0/todo.md`, and `adv_review_prompt18.md`/`adv_review_prompt19.md` for carried observations.

## 3. Scope — verify the integrated chain, card by card and end-to-end

1. **G3-01:** Registry is the single policy source (no duplicated semantics in catalog/Skills); schema/honesty validation actually fails closed (try your own mutations beyond the shipped ones); enforced flags truthful per record (spot-check EX-01/02/09 bindings+tests resolve and mean what the invariant claims; EX-05/11 gap honesty); admit consumption really blocks on invalid registry.
2. **G3-03:** Matrix matches EX-08 text (2a→sprite, 2b→machine, ui-edge→machine w/o authority, isolated→sprite, local dev-only); missing/unknown declarations fail at admission; EX-13 components (2a/ui-edge DB bans) cannot be bypassed via substrate/class combinations you construct; post-admission role mutation detected by digest; G1 identity/export contracts intact (export golden).
3. **G3-07:** New denials (dot-import, dynamic site/cap refs, role DB imports) actually fire and cannot be evaded by aliased/qualified variants you devise; derived-vs-manifest and snapshot binding intact; template compile test genuinely builds against retained SDK; responsibility table in `docs/architecture/api-v3-authoring.md` accurate per negative (especially grant-less = runtime layer, uncertain-op residual).
4. **G3-08:** All 8 areas present; every `supported` entry's implementation/test/policy refs resolve and the mechanism does what the entry claims (sample at least one per area); deferred/unsupported rows honest (provider-operations zero-impl claim re-verified by inventory); connector/ stdlib-only purity intact.
5. **G3-02:** Generation deterministic (regen = committed bytes); drift check fails on tampered bindings AND on registry/catalog changes without regeneration; hand prose preserved except generated blocks; no hosted MCP reintroduced; stale MCP prose residual accurately described.
6. **G3-05:** AdmissionRecord really binds verdict+snapshot+registry/catalog digests (tamper/cross-snapshot reuse rejected — try variants); tightening classifier matches its documented table incl. grandfather-overrides and silent-grandfather rejection; DeploymentProvenanceContract makes no deployment claim.
7. **G3-04/G3-06:** Meta-tests are hermetic and would fail CI on real divergence (run one mutation yourself differently); conformance registry refs all resolve, families complete, cannot_prove statements honest (egress especially).
8. **G3-09:** Manifest is generated (regen equality), candidate-kind only (freeze claim rejected), digests current; `task framework:check` composes exactly the mandated checks (remove one composition line in a temp copy of the taskfile text and confirm validation catches it conceptually via the token scan — do not modify the real tree); exports snapshot current.
9. **G3-10:** Template contains all 8 criteria + approval path; no self-approval loophole in wording; drift test actually pins it.
10. **Integration:** Walk the §4 chain (sources → registry → contracts → admission → snapshot verification → catalog → Skills → provenance → conformance → framework:check) looking for parallel registries, duplicated semantics, dead wiring (consumers that don't consume), or claims with no executable proof. Check preserved dirt untouched and tracker honesty (complete vs partial vs deferred per card).

Out of scope: G4+ design/implementation (except verifying G3 records defer correctly), hosted Neon/Fly legs (NOT RUN, owner-terminal), charter amendment (G5/owner).

## 4. Required gates (freshly executed by you; label exactly)

- `task framework:check` — **must run to completion**; report exit code and per-step results. (Author's run at `5d8ea0c`: EXIT 0 — do not carry it, reproduce or label CARRIED.)
- Focused re-runs as needed: `go test ./policy/ ./admit/ ./connector/`, `task skills:check`, `task policy:check`.
- Container inventory afterward (`label=studio.devtest.managed=true`): empty or accounted.
- No carried result presented as newly observed; anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt21.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (G3 complete; G4 may proceed under mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `NEEDS REWORK` / `BLOCKER`.
- **Per-card disposition:** G3-01..10 each COMPLETE / COMPLETE-AS-SCOPED / PARTIAL with `file:line` evidence; for OPEN items the concrete failure reproduced.
- **Integration findings:** chain breaks, duplicate sources, dead wiring, dishonest records.
- **Gate results:** exact commands, PASS/FAIL/SKIP/NOT RUN/CARRIED, counts, transcripts.
- **Unverifiable list** and **residuals carried to G4/G5/G6**.

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/merge/freeze — publication and the G6 freeze remain separate owner actions.
