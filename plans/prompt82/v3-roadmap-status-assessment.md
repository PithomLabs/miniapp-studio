# V3 Roadmap Status and Gap Assessment

**Assignment:** prompt82 / `prompt_onboard.md` (new-agent onboarding, V3 roadmap audit, delivery gap assessment).
**Date:** 2026-12-11 (UTC).
**Repository:** `PithomLabs/miniapp-studio`, canonical implementation worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`.
**Method:** read-only audit of source, tests, evidence, canonical trackers, git history and review reports. No tests were executed for this report and no containers were created; test results cited below are therefore `CARRIED` from committed evidence unless explicitly labelled otherwise. No repo file other than this report was created or modified.

> **Moving baseline warning.** The worktree was under active concurrent implementation during this audit. HEAD advanced from `4a1840a` → `5e3fb1e` → `fe64cd7` → `baa3745` between 10:19Z and 10:23Z UTC, and the index/worktree changed between observations. All status observations below are pinned to the timestamps recorded in §2. The tracker and HEAD will have advanced further by the time this is read; nothing here should be treated as a current-state guarantee without re-checking.

---

## 1. Executive summary

**Overall V3 completion posture:** early-to-middle. G0 and G1 are complete and independently reviewed. G2 is roughly half delivered by card count (4 complete / 5 partial). G3, G4, G5 and G6 are largely not started, with some pre-existing mechanisms (API v3 admission pieces, Fly adapters, PG18 lane) that are foundations rather than card completion.

**Card accounting at the snapshot (59 V3 cards):**

| Classification | Count | Cards |
|---|---|---|
| COMPLETE | 25 | all G0 (10, one with owner-pending charter item), all G1 (11), G2-01/02/07/08 (4) |
| PARTIAL | 9 | G2-03, G2-04, G2-05, G2-06, G2-09, G3-05, G3-07, G5-02, G5-03 |
| NOT STARTED | 24 | G3-01/02/03/04/06/08/09/10, all G4 (7), G5-04/05/06/07, all G6 (5) |
| REMOVED FROM SCOPE | 1 | G5-01 (PG19 lane; deferred by owner decision) |

**Current workstream:** G2. The tracker's last entry (before the concurrent commits observed during this audit) reads "G2-09d landed … Next: G2-03 reals Registry slice"; a concurrent process then committed `fe64cd7 feat(g2-03): real MapRegistry + fx connection cross-check`.

**Is G2 complete?** No. G2-03 (grant→Connector runtime checks + Grant type split), G2-04 (Connector custody remainder), G2-05 (broker residuals: receipt attribution, KEK rotation, P13-04/P13-06), G2-06 (policy-v2 docs, template boot wiring, owner-controlled hosted legs) and G2-09 (typed-operation adapters, lifecycle evidence remainder) remain open. G2-07 and G2-08 are closed only "as scoped", with explicit downstream remainders mapped to G3-08/G4.

**Is the integrated-G2 review due now?** Not yet. It becomes due when G2-03/04/05/06/09 are genuinely complete. It is close (the last G2-09 slices landed), but the checkpoint should not be opened on partial cards. The review range must include the unreviewed local commits after `ad00da3` (13 commits at the last snapshot) and must explicitly cover P13-01 authorized-path reconciliation.

**Principal risks / structural blockers:**
- No structural blocker was found; development can continue.
- The charter still mandates PG18 **and** PG19 local lanes while V3 is PG18-only. The required versioned amendment is not approved, and the draft named in the tracker was not found in the worktree (owner action before G6).
- The canonical tracker does not enumerate every V3 card: G3-01..06, G4-01..07, G5-01..05 and G6-01..03 have no tracker lines, so progress on those cards is not visible in the one live tracker.
- Three central V3 enforcement artifacts do not exist yet: the EX policy registry (G3-01), the Capability catalog/conformance (G3-08), and `framework-contract/v0.2.0.json` + `task framework:check` (G3-09). The release freeze gate therefore does not exist today.
- All of G4 (Fly 2a/2b lifecycle, target binding, one-shot decision, egress, rolling update, teardown) is untouched as V3 cards; only pre-existing adapters (`fly/machines`, `fly/sprites`, `deploy/`) exist.
- No commit after the published `ad00da3` has been independently reviewed, so nothing local is push-eligible.

**Can development safely continue?** Yes, under the standing mandate: the next unblocked work is the G2 remainder, then the integrated-G2 checkpoint. Owner-only actions (charter amendment, hosted legs, push/merge) are listed in §13.

---

## 2. Verified repository baseline

| Item | Value |
|---|---|
| Worktree | `/home/chaschel/Documents/go/worktrees/studio-v02-impl` (linked worktree; the former main worktree `/home/chaschel/Documents/go/miniapp-studio` exists at `87aa301` on `distance/a29-miniapps-pin` and is not part of the active workflow) |
| Origin | `https://github.com/PithomLabs/miniapp-studio` |
| Branch / upstream | `vision/v02-impl` → `origin/vision/v02-impl` |
| Remote `vision/v02-impl` | `ad00da3` (verified with `git ls-remote`, ~10:16Z) |
| Remote `main` | `b50ae16` (verified with `git ls-remote`, ~10:16Z) |
| HEAD at 10:19:59Z | `5e3fb1e` (+12 local commits vs origin) |
| HEAD at 10:22:24Z | `fe64cd7` (+13) |
| HEAD at 10:23:35Z | `baa3745` (+14) |
| Local-only commit range | `ad00da3..HEAD` (13 commits at the last full observation; continues to grow) |
| Worktree cleanliness | **Dirty.** Modified/untracked files observed include `fly/connectors.go`, `connector/registry.go`, `runtime/fx/credential_test.go`, `plans/evidence/test-overhaul/localgate-latest.txt`, untracked `localgate-*` evidence directories, and untracked `plans/prompt82/milestone5.md` / `prompt_onboard.md`. The changes are concurrent implementation work, not abandoned state. |
| Canonical trackers | `plans/miniapp-studio-v0.2.0/todo.md` and `todo_plan.md`. Both are byte-identical to the `plans/prompt82/` copies and to the main-worktree mirror (md5 verified at snapshot). |
| Existing review checkpoints | G1 exit review (PASS WITH REMEDIATIONS, remediated); G2-02 design (prompt12 APPROVE); G2-02 implementation (prompt13 PASS WITH REMEDIATIONS, P13-01 later resolved); Forced RLS (prompt14 PWM → prompt15 APPROVE). Integrated-G2, post-G3 and pre-G6 are pending. |
| Deliverable | This report; `plans/prompt82/v3-roadmap-status-assessment.md` did not exist before this assessment. |

Environment: Go 1.27.3 (`go.mod`), two primary modules (root + `kernel/`) plus `t1/`, `runtime/`, `sdk/` modules, and template modules under `templates/`. 246 commits on the branch at 10:21Z.

**Baseline integrity notes:**
- The milestone5 report's HEAD (`533f053`) is stale; five to six commits have landed since it was written.
- The worktree is shared with a concurrent implementation process. This is a coordination fact, not a defect, but it means the audit cannot treat any HEAD as final.
- `git worktree list` also shows prunable stale worktrees under `/tmp` (`/tmp/g7impl`, `/tmp/g7neon`, `/tmp/p1studio`). Housekeeping only; they are not containers.

---

## 3. Architecture and governance summary

**Product identity.** Miniapp Studio is a framework-only Go project for building domain-agnostic Miniapp software (ADR-0017): Studio owns generic development infrastructure (intent/contracts, API v3 classes, skills, capabilities/authorization, lifecycle/isolation, validation/evidence/audit, budgets, provider mechanisms, deploy); Miniapps own business domain, rules, schemas, workflows and approvals. The ADR-0017 A–E filter applies to every new abstraction.

**Two numbered application roles (plus UI/Edge, which is not a numbered role):**
- **Role 2a** — bounded conversational agent on a dedicated Fly Sprite: interprets language, reasons in bounded turns, uses declared tools/Connectors, proposes but cannot own authoritative state, mint authority, or hold broad credentials.
- **Role 2b** — deterministic durable Core on Fly Machines + Neon: owns state, persistence, authorization, grants, credential custody, Connectors, durable Effects, dispatch, reconciliation, fencing, budgets, receipts.
- **UI/Edge** — presentation/ingress only; Core APIs; no DB or consequential-effect authority.

**Source-level enforcement observed:** `connector/descriptor.go` defines a closed role set (`role-2a`, `role-2b`, `ui-edge`, `operator`) with deny-by-default semantics; `spec/types.go` carries `Target` and `Roles`; forced RLS is implemented and independently approved for kernel/runtime/t1 chains; `runtime/fx` carries the BusinessAuthorizer/identity fence; `kernel/` exposes exactly the K1–K8 primitive packages (identity, tenant, authz, audit, journal, idempotency, retry, receipts) with no ninth primitive. The V3 role/target manifest extension (G3-03) and Fly target binding (G4) are not implemented, so role enforcement is presently package-level and database-level rather than manifest/deploy-bound.

**Kernel and durability.** Kernel K1–K8 is the frozen primitive contract (`kernel/`), with `kernel/pgstore` as the one Postgres adapter. Durable Effects live in `runtime/fx` (+ `runtime/execa`/`runtime/execb`), with dispatch-certainty states, reconciliation, generation fencing, budgets, journal/idempotency and receipts. `UNKNOWN` reconciliation is reconcile-or-hold, never blind redispatch (G1-01 reviewed).

**API v3.** The typed SDK (`sdk/`) and admission (`admit/v3register.go`, `v3rules.go`, `derived.go`, `verify.go`, `policy.go`) exist and are exercised by a large fixture corpus (`admit/testdata/fail-v3-*`, `pass-v3`). The V3 authoring contract is not yet fully enforced (G3-07 open).

**Capability System.** Three layers: Layer 1 lifecycle composition (`t1/lifecycle`, `t1/config`, `t1/httpbound`, `t1/river`, `dbenv`); Layer 2 typed Capabilities (`connector.Descriptor`, `sdk.CapabilityRef`, `runtime/fx` execution); Layer 3 durable Effects (`runtime/fx`/execa/execb). The eight-area catalog/conformance deliverable (G3-08) does not exist.

**Locked infrastructure decisions.** Fly.io exclusive; Neon Postgres deployed; Docker PG18 local; Fly Managed Postgres prohibited (admit rule + `dbenv` deny); `sslmode=verify-full` enforced in the bind/DSN path; pools through `dbenv.Pool`/checked construction; PG19 deferred. **The charter (`plans/prompt82/charter-v0.2.0.md`) still contains mandatory PG19 language (lines 37, 236, 246–250, 265, 286, 292, 331, 337), so the governing-document set is internally contradictory until the owner-approved amendment lands.**

**Autonomous mandate.** `AGENTS.md` §6 + `AGENTS_DEVT.md` authorize continuous implementation, local commits, evidence and tracker updates, with stop conditions limited to structural blockers, owner-reserved decisions, privileged/live operations, and mandatory review checkpoints. GitHub push requires explicit ChatGPT approval of the exact reviewed range; merge/release/deploy/hosted operations are owner-controlled.

---

## 4. G0–G6 completion matrix

Status vocabulary: **COMPLETE**, **COMPLETE AS SCOPED**, **PARTIAL**, **NOT STARTED**, **DEFERRED**, **BLOCKED**. Test column: `CARRIED` = committed evidence exists but was not rerun by this audit; `NONE` = no test evidence observed; `NOT RUN` = known unexecuted leg.

### G0 — baseline, scope, legacy disposition (10 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G0-01 | Base freeze, G7 merge verify, sdk go-version skew | COMPLETE | `99f15ab` + `g0-01-base-v1.log` | CARRIED (static gates green) | OD-G0-4 | none |
| G0-02 | Leaf removals (hostexec, sandbox, spike, r0, api-docs) | COMPLETE | `9b64dcb` + `g0-02-leaves-v1.log` | CARRIED | G0-01 | none |
| G0-03 | Agent-product removal (gateway agent paths, mcp, tools, …) | COMPLETE | `9755163` + `a2-removal-v1.log` | CARRIED | G0-02 | none |
| G0-04 | Control-plane removal (server, store, approve, verbs) | COMPLETE | `9755163` + `a2-removal-v1.log` | CARRIED | G0-03 | none |
| G0-05 | Coupling audits (grants, webauth, approvals, deploy, …) | COMPLETE | `5b4a334` + `g0-05-coupling-v1.log` | CARRIED | G0-04 | none |
| G0-06 | Doc drafts (TB-policy v2, prereq v3, dev-contract, README) | COMPLETE (drafts) | `38ab905`; owner approval of v2 still pending in G5/G6 | CARRIED | G0-05 | TB policy v2 not present in tree (`docs/architecture/technology-boundary-policy-v1.md` only) |
| G0-07 | Pin procedure verify + G7 identity proof | COMPLETE | `31d1511` + `g0-07-exit-v1.log` | CARRIED (full battery incl. kernel:test) | G0-06 | none |
| G0-08 | Instruction/authority reconciliation + drift gate | COMPLETE | `5b81323` + `g0-08-instructions-v1.log` | CARRIED (24-source drift gate, mutation-proven) | G0-07 | none |
| G0-09 | Charter/policy alignment amendment | COMPLETE AS SCOPED (agent prep) | Tracker cites draft `charter-amendment-pg18-capability-DRAFT.md`; **the file was not found anywhere in the worktree** | NONE observed | G0-06 | Owner approval; draft artifact missing/recreate |
| G0-10 | Capability preservation audit | COMPLETE | `25682d7` + `g0-10-capability-audit-v1.log` | CARRIED | G0-05 | none |

### G1 — core public contracts (11 cards + F1–F10 remediations)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G1-01 | Dispatch-certainty machine | COMPLETE | `4eacfa1`, F1/F2 `0b72fed`, R-05 `f5baa7c` + `g1-01-dispatch-v1.log`, `f1f2-dispatch-v1.log`, `r05-dispatch-hold-v1.log` | CARRIED (28-pair battery + PG18 legs) | G0 | none |
| G1-02 | River seam ruling + implementation | COMPLETE | `41714c7`, F3 `2e93eb1`, F4 `abe25b5` + `g1-02-riverseam-v1.log` | CARRIED | G1-01 | G4 sweeper wiring per F3 ruling |
| G1-03 | Call-site identity rules + enforcement | COMPLETE | `d50bf03`, F5 `b521485` + `g1-03-identity-v1.log` | CARRIED | G1-01 | branded type option in G3-07 |
| G1-04 | Fencing primitives + hard-budget wiring | COMPLETE | `ad5fe69` + `g1-04-fencing-budgets-v1.log` | CARRIED (P7 + runtime DB) | G1-01 | none |
| G1-05 | Package freeze / export lists / internal map | COMPLETE | `14ee8a9`, F6/F7/F9 `abe25b5`, F8 `2e93eb1` + `g1-05-freeze-v1.log` | CARRIED (denial proofs) | G1-01..04 | framework freeze is G3-09 |
| G1-06 | Supervisor REPLACE + EX-04 battery | COMPLETE | `b5b6810` + `g1-06-supervisor-v1.log` | CARRIED | G1-05 | none |
| G1-07 | Outbox-family forced decision | COMPLETE | `d07c291` + `g1-07-outbox-decision-v1.log` | CARRIED | G1-05 | none |
| G1-08 | DBOS DEFER ratification + gates | COMPLETE | `edcb8b3` + `g1-08-dbos-defer-v1.log` | CARRIED | G1-05 | none |
| G1-09 | Dapr component contracts | COMPLETE | `5550494` + `g1-09-dapr-v1.log` | CARRIED | G1-05 | none |
| G1-10 | API versioning scheme | COMPLETE | `690044f`, F10 `b521485` + `g1-10-apiversion-v1.log` | CARRIED | G1-05 | none |
| G1-11 | Capability layering + public contract | COMPLETE | `5e71cc5` + `g1-11-capability-contract-v1.log` | CARRIED (descriptor thread + P7 + runtime DB) | G1-05 | catalog is G3-08 |
| Exit review | G1 adversarial review | COMPLETE | `plans/prompt82/adv_review.md` @ `690044f`; PASS WITH REMEDIATIONS; F1–F10 landed | Review (not rerun) | G1 | none |

### G2 — config, factors, credentials, Neon, Capability runtime (9 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G2-01 | Factor III implementation (14 items) | COMPLETE | `8666cea` + `g2-01-factor3-v1.log`; `t1/config` spec/provenance/reload/secret safety | CARRIED | G1 | item-12 admit binding waits on G4 role manifest |
| G2-02 | Mint-caller design + 2b wiring | COMPLETE | design `bd47c04`/`538b6ce`; impl `093cfe7`, `aff0632`, `2fc1d83`, `cd2cb78`; review prompt13 PWM; P13-01 fix `a8558ad` | CARRIED (PG18) | G2-01 | P13-04/P13-06 → G2-05; P13-07 documented |
| G2-03 | Grant→Connector runtime checks + Grant type split | PARTIAL | first slice `947e70f` + `g203-descriptor-gate-v1.log`; concurrent `fe64cd7` registry/cross-check just landed | CARRIED slice | G2-02 | full registry remainder; Grant type split → G2-08/D-01 |
| G2-04 | ConnectorClient custody + token minimization | PARTIAL | `g204-connector-custody-v1.log`; `fly/connectors.go` under active change | CARRIED (hermetic) | G2-02 | hosted Fly leg NOT RUN (owner terminal); remainder in progress |
| G2-05 | GAP-2/3 residuals + broker guarantees | PARTIAL | `g205-rotation-v1.log`; refresh rotation persisted | CARRIED (broker focused 29/0) | G2-02 | receipt attribution hardening, KEK rotation, P13-04, P13-06 |
| G2-06 | Neon enforcement (R-TB7-1, roles/RLS, pools) + Managed exclusion | PARTIAL | `b1e41e6`/`31bb4e4`/`112d4ed`; Forced RLS `97e7196`/`b0cd0c9`/`f925dee`/`43a8c95`/`d2ffdb2`/`4ddf0ef`; F-01..F-03 `6166b02`/`9d6cc4d`/`dd58506`; R15-01 `ad00da3`; prompt14 PWM, prompt15 APPROVE | CARRIED (full runtime PG18 lane at `dd58506`) | G2-02 | policy-v2 docs; template boot wiring; hosted Neon legs (owner); TB policy v2 absent |
| G2-07 | Factor-gap closure (I–XII) | COMPLETE AS SCOPED | `954cb3e` (IV), `6c1306e` (XI), `g207-factor8-doctrine.md`, `g207-closeout-v1.log` | CARRIED (t1 clean 216) | G2-01 | I/V → G3; VI/VII/IX/XII → G4+; X → G5/G6; VIII doctrine |
| G2-08 | Capability authorization boundary | COMPLETE AS SCOPED | `3be4bfc` slice 1; `533f053` closeout + `g208-closeout-v1.log` | CARRIED (targeted PG18) | G2-02 | structured descriptor Grants → G3-08; workload attestation → G4 D-01 |
| G2-09 | Capability execution adapters + lifecycle composition | PARTIAL | `a8558ad`, `f7594d3`, `6ef6183`, `4a1840a`, `06c7214`, `5e3fb1e` + `g209-p1301-routing-v1.log`, `g209a`..`g209d`; `runtime/execb/lifecycle_compose_test.go` | CARRIED (PG18 composition proof at 06c7214) | G2-02/G2-08 | concrete typed-operation adapters; lifecycle evidence remainder; integrated-G2 checkpoint |

### G3 — enforcement + conformance (10 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G3-01 | Registry site+schema + EX-01..13 + admit consumption | NOT STARTED | No EX registry exists; only incidental EX references in tests/comments (`admit/admit_test.go`, `policy/provision_guards_test.go`) | NONE | G2 | entire card |
| G3-02 | Skill generation + drift CI | NOT STARTED | `skills/catalog/` exists (17 skills) but no generator/drift task; only `.agents/skills` instruction drift test | NONE | G3-01 | generator, drift CI |
| G3-03 | Manifest role/target extension + EX-08 matrix | NOT STARTED | No 2a/2b role manifest constants; `spec.Target`/`Roles` exist only generically | NONE | G3-01, G4 | entire card |
| G3-04 | CI meta-tests + divergence fixture | NOT STARTED | `policy/evidence_test.go`, `policy/export_freeze_test.go` exist (G1-era) but no EX registry to meta-test | NONE | G3-01 | entire card |
| G3-05 | Provenance + tightening semantics | PARTIAL | `admit/digest.go` (`DigestTree`), `t1/evidence/evidence.go` (`Verify`, conformance), `admit/verify.go` | CARRIED (package tests) | G3-01 | tightening classes, admission record wiring |
| G3-06 | Conformance suites (restart/fencing/residue/egress/rotation/upgrade) | NOT STARTED | No V3 conformance suite; per-package tests exist | NONE | G2..G4 | entire card |
| G3-07 | API v3 agent-authoring enforcement | PARTIAL | `sdk/` typed surface; `admit/v3register.go`, `v3rules.go`, `derived.go`, `verify.go`, `policy.go`; fixtures `fail-v3-*`/`pass-v3` | CARRIED (admit suite) | G1 | scaffold, full static rule coverage, snapshot-bound acceptance tests, runtime split, malformed/dynamic fail-closed, diagnostics |
| G3-08 | Capability catalog/conformance | NOT STARTED | No eight-area catalog, no generated descriptor catalog | NONE | G1-11, G2-08, G3-01 | entire card |
| G3-09 | Framework contract manifest + public-surface freeze | NOT STARTED | No `framework-contract/` directory; no `framework:check` task in any Taskfile | NONE | G3-01..08 | entire card |
| G3-10 | Growth Gate + drift meta-tests | NOT STARTED | No proposal template/checklist or negative divergence tests | NONE | G3-09 | entire card |

### G4 — Fly runtime + lifecycle (7 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G4-01 | 2b Machine contract | NOT STARTED | Pre-existing `fly/machines/` adapter only; no V3 card work | CARRIED (old adapter tests) | G2, G3 | entire card |
| G4-02 | 2a Sprite contract | NOT STARTED | Pre-existing `fly/sprites.go`/`deploy/sprite.go` | CARRIED | G2, G3 | entire card |
| G4-03 | One-shot contract OR documented DEFER | NOT STARTED | No one-shot target/mode in `fly/`; kill-switch decision not recorded | NONE | G4-01/02 | entire card (or documented defer) |
| G4-04 | Deploy binding audit + first-boot verify | NOT STARTED | `deploy/bundle.go`/`releaser.go` exist; no exact-API binding/first-boot self-verify | CARRIED (old deploy tests) | G3-03 | entire card |
| G4-05 | Rolling update + rollback | NOT STARTED | No rolling-update/rollback implementation found | NONE | G4-04 | entire card |
| G4-06 | Drain/shutdown + teardown/decommission | NOT STARTED | Generic `t1/lifecycle` Drain exists; no teardown/decommission | CARRIED (generic drain tests) | G4-04 | entire card |
| G4-07 | GAP-4 Machine egress resolution | NOT STARTED | No resolution record; egress references are adapter-level only | NONE | G4-01 | entire card |

D-01 (attestation source) and D-02 are unresolved and assigned to G4; the tracker has no G4 card lines at all.

### G5 — local DB/test/CI + docs (7 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G5-01 | PG19 lane | REMOVED FROM SCOPE | V3 §19: no work; PG19 deferred | N/A | owner decision | none |
| G5-02 | PG18 lane hardening + pins | PARTIAL | `task dev:test` (Docker PG18), module countcheck pins (kernel 203/54/7, t1 217/22/0, runtime 63/260/6, sdk 29/0/0), digest-pinned image `postgres@sha256:0115267a…` | CARRIED | G0 | formal card acceptance; root-module pin lives inside `studio dev test` |
| G5-03 | Doc REPLACE batch | PARTIAL | Some docs updated in G0; README still opens with legacy "operating platform" posture; TB policy remains v1 | NONE | G1–G4 | README, SKILLS, GUIDELINES §2, PROTOCOL, dev-contract, TB-v2 approval |
| G5-04 | Downstream alignment proposal (SHOULD) | NOT STARTED | None | NONE | G5-03 | entire card |
| G5-05 | Release docs | NOT STARTED | None | NONE | G5-03 | entire card |
| G5-06 | Freeze and agent guidance | NOT STARTED | `capability.md` partially points at V3 (line 578) but still references v2 elsewhere | NONE | G3/G4 | entire card |
| G5-07 | Framework manifest and charter cut | NOT STARTED | No manifest; charter PG19 clauses still binding; amendment draft absent | NONE | G5-06, owner | entire card + owner approval |

### G6 — release acceptance (5 cards)

| Card | Requirement | Status | Evidence / commit | Tests | Deps | Remaining |
|---|---|---|---|---|---|---|
| G6-01 | RC cut + full local matrix + evidence pack | NOT STARTED | None | NONE | G0–G5 | entire card |
| G6-02 | Neon hosted acceptance | NOT STARTED (OWNER ACTION) | None | NOT RUN | G6-01, owner | entire card |
| G6-03 | Fly hosted acceptance | NOT STARTED (OWNER ACTION) | None | NOT RUN | G6-01, owner | entire card |
| G6-04 | Framework freeze verification | NOT STARTED | Depends on `framework:check` (G3-09), which does not exist | NONE | G3-09, G5-07 | entire card |
| G6-05 | Owner go/no-go + release + tag | NOT STARTED (OWNER) | None | N/A | G6-01..04 | entire card |

---

## 5. Capability System assessment

### Layer 1 — framework-managed lifecycle
Implemented mechanisms (source-verified): typed config/validation with provenance and reload (`t1/config`), lifecycle Manager with hooks and bounded drain (`t1/lifecycle`), HTTP readiness (`t1/httpbound`, `/readyz` added in `06c7214`), River worker lifecycle (`t1/river`), pool construction/closure (`dbenv`, `pgutil`), explicit migration tooling (`runtime/migrate`, `migratedb`), graceful shutdown composition proven on PG18 (`g209d-lifecycle-v1.log`). **Gap:** no single documented bootstrap path or catalog entry set; the eight-area inventory (G3-08) does not exist, so the composed facilities are not enumerable as a supported contract.

### Layer 2 — typed Capabilities
Implemented: descriptor contract with stable ID/version, purpose, roles, grants, effect class, targets and validation (`connector/descriptor.go`); `sdk.CapabilityRef`; typed execution through `runtime/fx` with descriptor gate at Mint (G2-03 slice 1), business authorization seam, identity fence, budgets and credential injection (G2-08/G2-09). **Gaps:** no eight-area catalog or generated descriptor catalog; no conformance suite binding descriptors to EX policies; structured descriptor Grants are deferred to G3-08; supported-ID/unknown-ID fail-closed is only partially exercised.

### Layer 3 — durable Effects
Implemented and independently reviewed at G1: dispatch-certainty machine, reconcile-or-hold, UNKNOWN handling, fencing, budgets, journal/idempotency, receipts, Effect schemas (`runtime/fx`, `runtime/execa`, `runtime/execb`, `kernel/journal`, `kernel/idempotency`, `kernel/receipts`). **Gap:** G2-09 remainder (concrete typed-operation adapters) and the integrated-G2 review.

### Eight catalog areas (V3 §25.2)

| Area | Layers | Current mechanism | Status | Gap |
|---|---|---|---|---|
| Foundation | 1 | `t1/config`, `t1/lifecycle`, `t1/httpbound`, signals | PARTIAL | catalog entry; single bootstrap path |
| Database | 1 (+2 scoped) | `dbenv`, `pgutil`, `migratedb`, `testdb`, `runtime/migrate`; Neon endpoint/TLS checks; PG18 lane | PARTIAL | policy-v2 docs; catalog; hosted proofs |
| Background execution | 1+3 | `t1/river`, `runtime/fx`, `execa`, `execb` | PARTIAL | G2-09 adapters; catalog |
| Security | 1+2+3 | `grants`, `broker`, `secrets`, `connector`, `runtime/fx` authorize, forced RLS | PARTIAL | Grant type split, attestation (D-01), KEK rotation, receipt attribution |
| Infrastructure | 1+2 | `fly/machines`, `fly/sprites`, `fly/lifecycle*`, `deploy/` | NOT STARTED as V3 | all G4 cards; target binding |
| Execution | 2+3 | `sdk`, `runtime/execa/execb/fx` | PARTIAL | G2-09 remainder; conformance |
| Observability | 1+3 | `t1/observe` (+ value scrubbing), fx observability span/outcome | PARTIAL | full OTel scope; catalog |
| Developer experience | cross | `skills/catalog`, `templates/`, Taskfiles, admit diagnostics | PARTIAL | G3-02 generation/drift; G3-09 `framework:check`; scaffolding |

---

## 6. Twelve-factor coverage matrix

Ownership follows the V3/c1 matrix; do not read "scoped" rows as complete.

| Factor | V3 requirement | Current implementation | Enforcement layer | Owning card | Evidence | Remaining gap |
|---|---|---|---|---|---|---|
| I. Codebase | One codebase, many deploys; module boundary | Two Go modules (root + kernel) plus t1/runtime/sdk; `kernel:check` import boundary | Static | G3/G5 | `kernel:import_pin_test.go`, `policy/` | API v3 authoring boundary; downstream alignment (G5-04) |
| II. Dependencies | Explicit, vendored/pinned; no implicit services | `policy:check`, dependency policy, module pins | Static | G0/G3 | `policy/deps.go`, `Taskfile.policy.yml` | framework manifest digest (G3-09) |
| III. Config | Typed, env-only, secret-safe, provenance, reload | `t1/config` full Factor III contract | Static+runtime | G2-01 (COMPLETE) | `g2-01-factor3-v1.log` | admit role binding waits on G4 manifest |
| IV. Backing services | Bound resources, no embedded endpoint | `dbenv`, DSN normalization, admit no-embedded-DSN | Static+runtime | G2-07 (scoped) | `954cb3e`, `g207-factor4-dsn-v1.log` | API v3 backing-service declarations (G3) |
| V. Build/release/run | Provenance record, artifact identity | `admit/digest.go`, `t1/evidence`, deploy receipts | Static+runtime | G3-05 (PARTIAL) | source | tightening semantics; admission record wiring |
| VI. Processes | Stateless processes, restart conformance | Runtime processes are stateless; restart drills not built | Runtime | G3-06/G4-05 | none yet | restart/upgrade conformance |
| VII. Port binding | Readiness, target binding per role | `t1/httpbound` readiness; target binding absent | Runtime | G4-01/04 | `06c7214`, `g209d` | Fly target matrix + first-boot verify |
| VIII. Concurrency | Fencing, leases, budgets | Kernel K5–K8, fx fencing sentinel, broker budgets | Runtime+DB | G1-04 (COMPLETE) | `g1-04-fencing-budgets-v1.log`, `g207-factor8-doctrine.md` | target-specific concurrency (G4) |
| IX. Disposability | Graceful drain, teardown | `t1/lifecycle` drain; no teardown | Runtime | G4-06 | `t1/lifecycle` tests | teardown/decommission |
| X. Dev/prod parity | Same artifact/contract, PG18 vs Neon | Config parity; PG18 lane exists; Neon hosted legs not run | Runtime+ops | G5-02/G6-02 | dev-contract | parity mechanics, hosted proof |
| XI. Logs | Structured telemetry, no authority | `t1/observe` + value scrubbing (`api_key` gap closed) | Runtime | G2-07 (scoped) | `6c1306e`, `g207-factor11-observe-v1.log` | full OTel scope (G5) |
| XII. Admin processes | Explicit migrations/admin tasks | `runtime/migrate`, `pgutil/migrate`, `task dev:setup` | Runtime | G4/G5 | source | release/admin runbooks |

---

## 7. API v3 and coding-agent enforcement assessment

**Present and source-verified:**
- Typed SDK surface: `sdk/sdk.go`, `sites.go`, `task.go`, `refs.go`, `signals.go`, `run.go`, `db.go`, `identity.go`, `source.go`, with version lockstep constants (G1-10).
- Import-aware extraction: `admit/v3register.go` verifies the exact SDK import and parses registrations (Query/Command/Job/Batch/Flow forms) into `V3Registration`.
- Static rules: `admit/v3rules.go` (registration validation, permission shape, nondeterministic-source scan, approvals, class binding).
- Derived contract: `admit/derived.go` (`DeriveContract`, `CompareContract`, `OpFingerprint`).
- Snapshot/digest and verification: `admit/verify.go` (`Verify`), `admit/digest.go` (`DigestTree`).
- Runtime policy: `admit/policy.go` (`CheckRuntimePolicy`).
- Fixture corpus: `admit/testdata/fail-v3-*` (batch source, capability, class A, class manifest, flow handler, logical key missing/time, permission, query bare, registration, signal, site uses, unkeyed, version) and `pass-v3`.

**Gaps (G3-07 remains open):**
- No scaffold/discovery contract binding the SDK surface to generated agent guidance (G3-02).
- The static/runtime responsibility split is not documented as the V3 §27.3 matrix; runtime obligations (grant, target, dynamic refs, transaction profile) are not all wired.
- Snapshot-bound acceptance is not proven end-to-end with tests that detach validation from the source snapshot.
- Malformed/unparseable registrations and dynamically constructed refs are not comprehensively proven fail-closed.
- No immutable framework manifest to bind the SDK identity (G3-09), so an agent can still author against an un-frozen surface.

**Bypass assessment:** the strongest current barriers are import-scoped admit rules plus module-boundary checks; the weakest are the missing manifest/catalog bindings and the absence of a runtime enforcement split. Static Go analysis cannot prove arbitrary code safe (V3 §27.3); no claim to the contrary is made here.

---

## 8. Security and durability assessment

**Implemented safeguards (source-verified):**
- Role separation: closed role set in `connector/descriptor.go`; Role 2a has no DB handle path in the typed SDK; `spec` rejects prohibited authority fields for 2a/ui-edge (G2-01/R-03).
- Principal/tenant identity: kernel identity/tenant; `runtime/fx` entry identity fence (`Perm.Subject == Actor`) and BusinessAuthorizer before Mint (G2-08).
- Grant authority: `grants.Grant`/`Store`; declaration is separate from grant; Capability/operation mapping at Mint; expiry/revocation/budget legs exercised.
- Credential custody: `broker.Mint`/`Consume` with per-send Mint/Consume inside provider try; credential injection into controlled calls; refresh-token rotation persisted at Mint finalize; ConnectorClient fail-closed custody/redirect refusal/redaction (G2-04 slice).
- Effects: stable LogicalKey + call-site identity; dispatch-certainty states; reconcile-or-hold; generation fencing; durable budgets; receipts; UNKNOWN never auto-redispatched.
- Database isolation: forced RLS across kernel/runtime/t1 with app-role test harness and fresh-DB lifecycle; Prompt15 APPROVE.
- Secrets: typed secret fields, redacted formatting, no plaintext in errors; observe value scrubbing.

**Tested guarantees (CARRIED, not rerun):** Prompt13 (G2-02 implementation, PASS WITH REMEDIATIONS), Prompt14/15 (Forced RLS, final APPROVE), G1 exit review, and the evidence logs `g2-01`, `g206-step*`, `g208`, `g209*`, `r01r06`, `r02r03`, `r05`.

**Observations / outstanding risks:**
- P13-04 broker-side failure attribution and P13-06 concurrent refresh-token rotation remain tracked in G2-05.
- P13-07 spend-under-record crash window is documented, not eliminated.
- KEK rotation path and receipt attribution hardening are open (G2-05/G2-06).
- Grant type split (SpriteGrant/MachineGrant) is deferred to G2-08/D-01; workload attestation source is unresolved (G4 D-01).
- Hosted Neon/Fly credential and egress behavior is NOT RUN in this phase (owner terminal, G6).
- F-04 empty-tenant constraint and F-05 operator CLI pool exceptions remain tracked hardening items.

---

## 9. Developer experience and container lifecycle

- **Taskfile-first:** yes. Root Taskfile includes dev/op/t1/release/kernel/policy/live/sdk/runtime task files; operations are script-backed (e.g. `scripts/runtime/test-db.sh`, `scripts/release/gates.sh`).
- **Container ownership:** `AGENTS_CONTAINER.md` is installed. `internal/testlifecycle` implements owner labels, safe owner classification (Unknown zero value, ESRCH/start-time/boot-ID evidence), and the canonical PG18 digest `postgres@sha256:0115267a…`. The canonical Go lane (`cmd/studio/devtestlocal.go`), the shell lane (`scripts/runtime/test-db.sh`, labels + unique name + trap) and `migratedb/pgproxy_test.go` (unique name + `testlifecycle.OwnerLabels`, no blind pre-rm) all participate. CI pins the same digest.
- **Honest gaps:** the AGENTS_CONTAINER §9 historical residual table was not fully re-dispositioned by this audit (not verified item by item). `scripts/runtime/test-db.sh` still uses `--rm` plus a name-based trap; the name is unique per run, so this is within the contract's deferred-cleanup intent, but it is weaker than ID-gated removal. Prunable stale worktrees under `/tmp` exist (not containers).
- **Docs consistency:** README still carries the legacy hosted-platform posture; `capability.md` partially references V3 but still references v2; TB policy v2 is absent. These are G5-03/G5-06/G5-07 work.
- **Conformance/countcheck discipline:** countcheck pins exist per module; skip allowlist is exact-both-directions; hermetic gate exists.

---

## 10. Dependency graph (current state → G6)

```
[now] G2-03/04/05/06/09 remainders
        │
        ▼
   integrated-G2 adversarial review  ◄── mandatory checkpoint (range ad00da3..HEAD; P13-01 coverage)
        │  (owner/ChatGPT approval of range → push; owner merge decision)
        ▼
   G3-01 registry ──► G3-02 skills ──► G3-04 meta-tests
        │                 │
        ├──► G3-03 role/target manifest ──► G4-04 deploy binding
        ├──► G3-05 provenance
        ├──► G3-06 conformance
        ├──► G3-07 API v3 enforcement
        ├──► G3-08 capability catalog
        └──► G3-09 framework manifest + framework:check ──► G3-10 Growth Gate
        │
        ▼
   post-G3 adversarial review
        │
        ▼
   G4-01..07 (Fly 2a/2b lifecycle, one-shot kill-switch, egress, rolling update, teardown; D-01/D-02)
        │
        ▼
   G5-02..07 (PG18 hardening, docs, release docs, freeze guidance, charter cut)  ◄── owner charter approval
        │
        ▼
   pre-G6 adversarial review
        │
        ▼
   G6-01 RC ──► G6-02/03 hosted acceptance (owner) ──► G6-04 freeze verification ──► G6-05 owner go/no-go
```

**Critical path:** G2 remainder → integrated-G2 → G3-09 (manifest/`framework:check`) → post-G3 → G4 → G5-07 → pre-G6 → G6.

**Parallelizable:** G5-02 lane hardening (after G0, independent); G3 static work can begin after G2 completes; documentation work can trail implementation.

**Prerequisites not yet satisfied:** G3 needs the G2 credential rules for EX-09 and the G1 export freeze (satisfied); G4 needs G2+G3; G6 needs the owner-approved charter amendment.

---

## 11. Risk register

Severity: HIGH = blocks a milestone or release; MEDIUM = material but continue; LOW = housekeeping.

| ID | Sev | Description | Evidence | Affected card | Required action | Continue? | Owner? |
|---|---|---|---|---|---|---|---|
| RISK-01 | HIGH | Charter still mandates PG18+PG19 dual lanes while V3 is PG18-only; amendment not approved | `charter-v0.2.0.md` lines 236/246–250 etc.; no amendment draft found | G5-07, G6-05 | Recreate/preserve the versioned amendment; owner approves before G6 | Yes | Yes (approval) |
| RISK-02 | MEDIUM | Canonical tracker omits G3-01..06, G4-01..07, G5-01..05, G6-01..03 | `plans/miniapp-studio-v0.2.0/todo.md` | all omitted cards | Add card lines/statuses at the next tracker update | Yes | No |
| RISK-03 | HIGH | G2 incomplete (5 partial cards) | §4 matrix | G2-03/04/05/06/09 | Finish remainders before integrated-G2 | Yes | No |
| RISK-04 | HIGH | No `framework-contract/v0.2.0.json` and no `task framework:check`; release freeze gate absent | no such dir/task | G3-09, G6-04 | Implement in G3 | Yes | No |
| RISK-05 | HIGH | No EX policy registry; policy bindings lack one canonical source | no registry in `policy/` | G3-01..04 | Implement registry + records | Yes | No |
| RISK-06 | MEDIUM | No Capability catalog/conformance | no catalog | G3-08 | Implement | Yes | No |
| RISK-07 | MEDIUM | API v3 enforcement incomplete (snapshot binding, runtime split, malformed/dynamic) | §7 | G3-07 | Strengthen + test | Yes | No |
| RISK-08 | HIGH | All G4 Fly lifecycle cards untouched; attestation D-01 unresolved | no G4 tracker lines; no role manifest | G4-01..07 | Execute G4 after G3 | Yes | No |
| RISK-09 | MEDIUM | No local commit after `ad00da3` is independently reviewed | remote at `ad00da3`; 13+ local commits | publication | Integrated-G2 review + ChatGPT range approval | Yes | Approval |
| RISK-10 | MEDIUM | Worktree is concurrently modified; HEAD moved 4 times during the audit | §2 | baseline integrity | Coordination; no destructive ops | Yes | No |
| RISK-11 | MEDIUM | TB policy v2 / policy-v2 docs absent | only v1 in `docs/architecture` | G2-06, G5-03 | Draft + owner approval | Yes | Partial |
| RISK-12 | LOW | Tracker cites a charter-amendment draft that is absent from the worktree | tracker line 117; repo-wide search | G0-09/G5-07 | Recreate or correct the tracker reference | Yes | No |
| RISK-13 | LOW | README/front-door still describes a hosted "operating platform" | `README.md` opening | G5-03 | Rewrite in G5 | Yes | No |
| RISK-14 | LOW | Prunable stale worktrees under `/tmp` | `git worktree list` | housekeeping | Prune when safe | Yes | No |
| RISK-15 | MEDIUM | Broker residuals: P13-04 attribution, P13-06 rotation race, P13-07 spend window, KEK rotation, receipt attribution | Prompt13 report; tracker G2-05 | G2-05 | Close or explicitly accept with evidence | Yes | No |

No risk was elevated to a structural blocker.

---

## 12. Adversarial-review schedule

**Already passed (do not rerun):**

| Checkpoint | Verdict | Range/record |
|---|---|---|
| G1 exit review | PASS WITH REMEDIATIONS; F1–F10 landed | `adv_review.md` @ `690044f` |
| G2-02 design | APPROVE | `adv_review_prompt12.md` |
| G2-02 implementation | PASS WITH REMEDIATIONS; P13-01 fixed (`a8558ad`) | `adv_review_prompt13.md`, range `669fdb6..7274660` |
| Forced RLS | PASS WITH REMEDIATIONS → APPROVE after F-01..F-03 and R15-01 | `adv_review_prompt14.md`, `adv_review_prompt15.md`, range `38df079..4ddf0ef` |

**Still mandatory:**

| Checkpoint | When | Required scope | Exact range |
|---|---|---|---|
| Integrated G2 | After G2-03/04/05/06/09 complete | Trust chain end-to-end: trusted principal/tenant, declaration vs grant, grant evaluation/revocation, credential resolution Mint/Consume, Connector custody, Effect creation/execution, budget/spend, dispatch certainty/reconciliation, fencing/recovery, Capability adapters/lifecycle composition, RLS/DB isolation. P13-01 authorized reconciliation explicitly. | `ad00da3..HEAD-at-checkpoint` (plus any reviewed-range gaps) |
| Post-G3 | After all G3 cards | API v3 authoring/admission/derived/snapshot/runtime, Skills/catalog, provenance, policy/runtime enforcement, conformance, manifest, Growth Gate, compatibility | range at checkpoint |
| Pre-G6 | After G4/G5 integration | Fly lifecycle/target binding, PG18/Neon requirements, operational safety, freeze, docs, release gates | range at checkpoint |

**Additional focused review justified now?** No. The concurrent G2-03 registry/cross-check change touches the credential path, but it will be inside the integrated-G2 scope; a separate review would be redundant unless it changes a trust boundary in a way the checkpoint cannot cover.

---

## 13. Git publication and merge readiness

| Item | State |
|---|---|
| Last verified published SHA | `ad00da3` (`origin/vision/v02-impl`) |
| Current local-only range | `ad00da3..HEAD` (13+ commits at snapshot, growing; plus uncommitted work) |
| Has every commit in the range passed the required review? | **No.** G2-07/08/09 slices and G2-03 registry work are unreviewed. |
| Push eligibility | **Not eligible.** Requires integrated-G2 review + ChatGPT explicit approval of the exact range (AGENTS_DEVT §6). |
| Expected next push checkpoint | The integrated-G2 milestone range, after G2 completion. |
| Integrated-G2 merge eligibility | G2 complete + integrated-G2 review passed + ChatGPT assessment + explicit owner merge authorization. |
| Owner-controlled actions outstanding | Charter amendment approval; push approval; merge; release tag; hosted Neon/Fly acceptance; any deployment |

Do not push, merge, tag or deploy from this assessment.

---

## 14. Recommended next actions (dependency order)

**Immediate (agent, continue under mandate):**
1. Finish G2-09 remainder: concrete typed-operation adapters + lifecycle composition evidence.
2. Finish G2-03: complete the registry/cross-check slice; record the Grant type-split disposition (G2-08/D-01).
3. Finish G2-05: receipt attribution, KEK rotation, P13-04/P13-06 dispositions.
4. Finish G2-06: policy-v2 docs, template boot wiring; record hosted legs as NOT RUN/owner.
5. Reconcile the tracker: add missing V3 card lines (G3-01..06, G4-01..07, G5-01..05, G6-01..03) and correct the missing charter-draft reference.
6. Assemble the integrated-G2 review package (range, evidence, open findings) and stop at the checkpoint.

**After integrated-G2 approval:**
7. Start G3-01 (EX registry) and G3-02 (Skill generation/drift) in parallel where independent.
8. Advance G3-07 (API v3 enforcement), G3-05 (provenance), then G3-08 (catalog), G3-09 (manifest/`framework:check`), G3-10 (Growth Gate).
9. Then G4 Fly lifecycle cards, G5 docs/freeze, pre-G6 review, G6.

**Parallelizable:** G5-02 PG18 lane hardening; documentation drafts that do not depend on unfrozen contracts.

**Review gates:** integrated G2 (next), post-G3, pre-G6.

**Owner-only actions:** charter amendment approval; hosted Neon/Fly acceptance; push/merge/release. The charter amendment is required before G6 but does not block G2/G3/G4.

---

## 15. Confidence and unverifiable items

- **No tests were executed for this report.** All test claims are `CARRIED` from committed evidence or review reports. NONE of them is a fresh PASS.
- Source presence/absence was verified directly (files, symbols, Taskfiles, registry/catalog/manifest absence).
- Individual test coverage per card was not re-derived test-by-test; the evidence logs and tracker citations were checked for existence, not replayed.
- Hosted Neon/Fly behavior is unverified and owner-controlled.
- The kernel T2 Neon lane and the full PG18 suites were not run in this audit.
- The concurrent writer's in-flight changes are unverified; HEAD may move again.
- The `AGENTS_CONTAINER` historical residual dispositions were not re-derived item by item.
- The exact count of skipped tests and the root-module count pin live inside `studio dev test` and were not re-derived.
- Where the tracker claimed an artifact that is absent (charter amendment draft), the repository state was trusted over the tracker claim.

---

## Final recommendation

**1. CONTINUE IMPLEMENTATION.**

G2 remainder work is unblocked, no new adversarial review is due yet, and no structural blocker was found. The immediate next action is to finish the G2-03/05/06/09 remainders and then open the integrated-G2 checkpoint with the exact `ad00da3..HEAD` range. Owner action on the PG18/PG19 charter amendment is required before G6, not now.
