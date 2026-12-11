# Post-G3 Adversarial Review — Prompt21

## Review identity

| Field | Value |
|---|---|
| Repository | `PithomLabs/miniapp-studio` |
| Worktree | `/home/chaschel/Documents/go/worktrees/studio-v02-impl` |
| Branch | `vision/v02-impl` (local only; remote branch absent post-merge) |
| Verified HEAD | `6525f88` (pinned 2026-12-11T13:51Z, unchanged at gate completion) |
| Review range | `6406f4d..6525f88` — 14 commits, 159 files, +6,536/−319 |
| G2 base | `6406f4d` (parent of merge `0fef066` on `origin/main`, PR #14) |
| Remote | `main` = `0fef066`; no `vision/v02-impl` ref (post-merge state as expected) |
| Post-packet commits | `5fbb834` (acceptance index + Prompt21, docs), `6525f88` (skillsgen implementation fix missed by pathspec) |
| Worktree condition | Preserved dirt untouched: `AGENTS_CONTAINER.md` (M); untracked `CONTAINERS.md`, `prompt19_post.md`, `prompt20.md`, `milestone6.md`, `roadmap4_progress.md`; gate-generated `localgate-*` evidence. No source changes outside the reviewed commits. |
| Date | 2026-12-11 |
| Method | Independent read-only review: range diff and source inspection per card, mutation-test inspection, integration-chain walk, and a fresh full `task framework:check`. No fixes, commits, pushes or tracker edits. Containers followed `AGENTS_CONTAINER.md`; final managed inventory empty. |

---

## Verdict

**APPROVE.**

All ten G3 cards are complete against their V3/Prompt20 acceptance criteria. The enforcement chain is single-sourced and actually wired end to end: canonical EX registry → admission consumption → Skills generation → Capability catalog cross-checks → framework manifest digests → composed `framework:check`. No parallel registry, duplicated policy semantics, dead consumer, or dishonest record was found. The fresh composed gate passed every step, including both full PG18 lanes.

G4 may proceed under the standing mandate. This APPROVE does **not** authorize push, merge or the v0.2.0 freeze; those remain owner actions.

---

## Per-card disposition

### G3-01 EX policy registry + matrices + admission consumption — **COMPLETE**

- Canonical source `policy/exregistry.json` (schema v1, exactly EX-01..13) with the single loader/digest/validator in `policy/exregistry.go:70-247`.
- Fail-closed validation is real: vocabulary checks (`policy/exregistry.go:155-194`), honesty rule enforced=true ⇒ resolvable binding + negative test, enforced=false ⇒ bounded + gap + follow-up (`:198-212`), and repo-root filesystem resolution of mechanism file/symbol, negative tests and Skill dirs (`:216-246`).
- Admission consumption is wired: `admit/exregistry.go` blocks with `policy/ex-registry` findings; `policy/cmd/check/main.go:196-205` validates against the tree.
- Registry honesty spot-checked: EX-05 `enforced=false` gap→G4-07; EX-11 `enforced=false` gap→G4-05; EX-01/02/09 enforced with resolvable mechanisms (`gateway/supervisor.go#StartAs`, `runtime/fx/fx.go#Execute`, `broker/store.go#Mint`) and negative-test references. EX-10 is enforced (bounded drain) with a downstream teardown note (G4-06) — see OBS-7.
- Mutations rejected: `TestEXRegistryMutationsFailClosed` (binding removal, dangling test, dropped record) plus the G3-04 JSON-level meta-tests.
- No duplicated semantics: matrices `docs/architecture/ex-traceability.md` are generated from the registry and drift-pinned; Skills and catalog reference canonical IDs only.

### G3-03 Manifest role/target matrix (EX-08) + EX-13 authority — **COMPLETE**

- `admit/roletarget.go:61-82` implements exactly the required matrix: 2a→sprite, 2b→machine, ui-edge→machine, isolated→sprite (never ui-edge), local dev-only. Unknown roles/targets are never allowed; `2c` rejected (no third role).
- Manifest extension in `admit` (`WorkflowDecl.Role/Target/IsolatedTask`), deliberately not overloading `spec.Role`/`spec.Target` (business role and UI path).
- Fail-closed findings for missing/unknown/matrix violations and EX-13 authority (`admit/roletarget.go:150-208`): 2a with DB substrate, ui-edge with DB or durable substrate, isolated under ui-edge.
- Source-level EX-13 complement `checkRoleSourceImports` (`:110-148`) denies `database/sql`, `pgx`, `dbenv`, `broker`, `t1/durable`, `kernel/pgstore` in files bound to 2a/ui-edge workflows. The substrate database requirement is exempted only for those roles (`admit/substrate.go:53-64`) and remains mandatory for every other classified workflow.
- Post-admission role mutation is caught by the closure ManifestSHA digest (`TestRoleTargetPostAdmissionMutationDigest`); G1 identity/export contracts unchanged (export golden in the gate).
- 60 fixture manifests + both templates migrated; matrix test covers 15 combinations.

### G3-07 API v3 authoring enforcement — **COMPLETE**

- Three concrete gaps closed with real fixtures: dot-imported SDK registrations now denied (`admit/v3register.go`, `fail-v3-dotimport`), dynamic Effect-site capability/site refs denied instead of silently skipped (`admit/v3rules.go` R6, `fail-v3-dynamic-site`), and 2a/ui-edge database-authority imports denied with `file:line` (`admit/roletarget.go:110-148`, `fail-role2a-db`).
- Existing extraction, 12 rule families, derived-vs-manifest comparison and snapshot `Verify` remain intact (`admit/derived.go:168-430`, `admit/verify.go:86`, `admit/policy.go:34`).
- The template compile test is genuine: it copies `templates/class-a` to a temp dir, substitutes the checkout's SDK, and runs a real offline `go build`.
- The responsibility table in `docs/architecture/api-v3-authoring.md` was checked against the negatives: grant-less declaration is honestly assigned to the runtime layer (fx mint gate), and the uncertain-op residual is stated, not concealed. Static analysis is not claimed to prove arbitrary Go safe.

### G3-08 Eight-area Capability catalog — **COMPLETE**

- `policy/catalog.json`: 19 entries covering all eight areas (Foundation 3, Database 2, Background 3, Security 3, Infrastructure 2, Execution 2, Observability 2, DX 2); 15 supported, 3 deferred, 1 unsupported.
- Validation `policy/catalog.go:112-244` is fail-closed and non-tautological: namespaced IDs, area/layer vocabularies, EX cross-check against the canonical registry, supported ⇒ real implementation + executable negative test, deferred/unsupported ⇒ concrete gap + named follow-up, plus repo-root resolution of implementation symbols and test references.
- Sample spot-checks per area resolve: `t1/lifecycle/lifecycle.go#NewManager`, `pgutil/pool.go#NewPoolChecked`, `t1/river/adapter.go#Start`, `grants/grant.go#Evaluate`, `fly/connectors.go#NewConnectorClientWithTokenProvider`, `runtime/fx/fx.go#Execute`, `receipts/receipts.go#EmitTx`, `templates/class-a/main.go#main`.
- Deferred honesty re-verified: `execution.provider-operations` records zero production Layer-2 implementations (matches the independent inventory: no non-test `sdk.Capability[...]` binders exist), `background.pubsub` deferred (Growth Gate), `foundation.actors` unsupported (rejected by V3), `security.crypto-block` deferred. Connector stdlib-only purity preserved (catalog lives in `policy/`, not `connector/`).

### G3-02 Skill generation + drift CI — **COMPLETE**

- `policy/skillsgen.go` regenerates bindings deterministically from the embedded EX registry + catalog: `skill.json` generated block (registry/catalog digests, policy IDs, SKILL.md content hash), SKILL.md bindings between markers; hand prose untouched.
- `task skills:gen` / `task skills:check` exist (`Taskfile.skills.yml`) and `skills:check` is composed into `framework:check`.
- Drift detection proven: shipped-no-drift, bindings content (security.prepare cites EX-01/02/09), and tamper→detect→repair tests. Registry/catalog change without regeneration is caught because the digests live in the generated block (also pinned by a G3-04 meta-test).
- No hosted MCP reintroduced (no `mcp/` package exists); the stale MCP prose in `skills-author` and `studio-agent-worker` is a self-declared residual (OBS-6).

### G3-05 Provenance + tightening semantics — **COMPLETE**

- `admit/provenance.go`: `BuildRecord` (source, toolchain, sorted module deps), `ArtifactIdentity` digest validation, `AdmissionRecord` binding snapshot + framework contract identity + EX registry version/digest + catalog version/digest + verdict + validators/scenarios with a canonical self-digest, and `ValidateAdmissionRecord` recomputing and binding the expected snapshot. `DeploymentProvenanceContract` is shape-only and makes no deployment claim.
- Wired into the single verification authority: `admit/verify.go:169-170` populates `Verdict.Admission` from the canonical Verify outcome; no second authority.
- `admit/tightening.go` implements the documented five-class table; silent grandfathering (expired or zero-expiry) is rejected, grandfather cannot waive a critical enforced-flip.
- Tamper and cross-snapshot reuse rejected by `TestAdmissionRecordBinding`; `TestTighteningClasses` exercises all classes.

### G3-04 CI meta-tests + divergence fixtures / G3-06 conformance registry — **COMPLETE**

- `policy/g304_metatest_test.go` mutates temp copies/in-memory structures (registry binding removal, dangling negative test, dropped record, catalog supported-without-proof, skill digest tamper) and requires the expected rejection. Composes existing struct-level, drift, digest, tightening, export and role-mutation tests rather than duplicating them.
- The G3-04 "composed gate check removed" mutation is explicitly carried into G3-09 (see OBS-1).
- `policy/conformance.json` registers all ten mandated families with proves / cannot_prove / lane / resolvable executable test / canonical EX binding; `policy/conformance.go` rejects dropped families, dangling test refs, missing cannot_prove and unknown lanes/EX IDs. `cannot_prove` statements are honest, notably egress (admission-boundary only; no enforceable provider-egress point, EX-05/G4-07), residue teardown (G4-06), rolling update (G4-05), provider operations (zero impls).

### G3-09 Framework contract manifest + `framework:check` + export snapshots — **COMPLETE (candidate kind, as V3 requires)**

- `framework-contract/v0.2.0.json` is generated by `cmd/frameworkgen` from canonical sources: `kind=release-contract-candidate`, 5 modules with Go versions, 4 API versions, K1–K8 inventory (8), 11 role/target combinations, content digests of EX registry/catalog/conformance/policy exports/traceability/framework Taskfile, 14 skill digests, 12 required checks, assumptions and 7 deferred items, plus a self-digest.
- Freeze claims are rejected by validation (`TestFrameworkManifestMutationsFailClosed`: `final-freeze` kind, stale registry digest, self-digest tamper, kernel shrink, required-check removal from the manifest list).
- `Taskfile.framework.yml:10-25` composes exactly the mandated checks (manifest, dev:check, policy, kernel check+test, sdk offline+test, skills, runtime:test, t1:test, dev:test, runtime:test:db) with no duplicated test logic; `policy/frameworkmanifest.go:255-300` validates required-check completeness, Taskfile composition, and digest-vs-tree.
- Exports snapshots are current and enforced by the composed `dev:check` (export freeze tests); `policy/testdata/exports.txt` grew by the new public policy surface.
- Runtime skip pin curated 261→262 for the PG18-gated `TestConsumeReevaluateDenies` (pass count unchanged at 63; honest).

### G3-10 Growth Gate + drift meta-tests — **COMPLETE**

- `docs/architecture/growth-gate-template.md` contains all eight V3 criteria (generic responsibility with ADR-0017; evidence; existing-mechanism search; minimal surface; authority/enforcement/proof; correct layer/role placement; compatibility; complete implementation), plus the approval path (proposal → ADR where required → explicit recorded owner approval → focused implementation → drift verification) and the explicit prohibition on agent self-approval.
- `TestGrowthGateTemplateComplete` pins the eight criteria, approval path and self-approval prohibition; composed registry/catalog/skills/manifest mutation tests provide the divergence enforcement.

---

## Integration findings

Chain walked: sources → EX registry → contracts → admission → snapshot verification → catalog → Skills → provenance → conformance → `framework:check`.

- **Single policy source:** the EX registry is the only EX definition. Skills, catalog and traceability docs reference canonical IDs and are drift-checked against it; no parallel registry found.
- **No duplicated semantics:** role/target admission lives once (`admit/roletarget.go`); substrate only exempts the two authority-free roles from its database requirement. Catalog validation cross-checks the registry rather than copying it.
- **No dead wiring:** every consumer exists and is composed — `admit` consumes the registry, `policy:check` validates it against the tree, `skills:check` regenerates from it, the catalog cross-checks it, the manifest digests it, and `framework:check` composes all of them.
- **Claims have executable proof:** each supported catalog entry has an implementation and negative test; each conformance family has a resolvable test; each manifest digest is validated against the tree.
- **Tracker honesty:** all ten G3 cards are marked landed with evidence and the residuals (EX-05/11/10 downstream, Layer-2 ops G6, hosted legs NOT RUN, freeze not claimed) are recorded in the tracker and the acceptance index.
- **Preserved dirt:** untouched (verified by status before and after the review).

---

## Gate results (freshly executed at `6525f88`)

| Gate | Exact command | Result | Detail / transcript |
|---|---|---|---|
| Composed framework gate | `task framework:check` | **PASS (exit 0)** | Every composed step green; no failing step in the full output |
| ├ manifest | `go run ./cmd/frameworkgen -root . -check` | **PASS** | candidate matches canonical sources |
| ├ dev:check | `task dev:check` | **PASS** | static gate clean (composed) |
| ├ policy | `task policy:check` | **PASS** | deps+boundary+endpoint+EX registry |
| ├ kernel static | `task kernel:check` | **PASS** | MODULE-BOUNDARY-OK |
| ├ kernel tests | `task kernel:test` | **PASS** | 203 pass / 54 skip / 7 pkg-skip (exact pin) |
| ├ sdk offline | `task sdk:offline` | **PASS** | offline build/vet/test green |
| ├ sdk tests | `task sdk:test` | **PASS** | 29/0/0 (exact pin) |
| ├ skills | `task skills:check` | **PASS** | no drift |
| ├ runtime hermetic | `task runtime:test` | **PASS** | 63/262/6 (exact pin) |
| ├ t1 | `task t1:test` | **PASS** | 217/22/0 (exact pin) |
| ├ P7 local gate | `task dev:test` | **PASS** | 249/0/3, pkgs=5, 57s; transcript `plans/evidence/test-overhaul/localgate-20261211T135525Z-p2276129/` (proof exit 0) |
| └ runtime PG18 | `task runtime:test:db` | **PASS** | all packages `ok` under `-race`, incl. `runtime/execb` 183.127s, `runtime/fx` 16.331s | shell transcript `sh_2655fc676001lNidrJdrYuVGRY` |
| Container inventory | `docker ps -a --filter label=studio.devtest.managed=true` | **PASS** | zero managed containers remaining after all lanes |

Focused package re-runs (`go test ./policy/ ./admit/ ./connector/`, `task skills:check`, `task policy:check`) were **not run separately**: every one of them is already composed in the full gate above, freshly executed at the exact review HEAD. Running them again would duplicate the same evidence; the composed result is authoritative. Nothing required by this review is NOT RUN.

---

## Observations (non-blocking; no verdict impact)

| ID | Observation |
|---|---|
| OBS-1 | `TestFrameworkManifestMutationsFailClosed` pins required-check removal from the manifest's list, but the Taskfile-line-removal leg is proven only by inspection of `policy/frameworkmanifest.go:273-284` (`strings.Contains`), not by an executed mutation. The g309 evidence wording ("from manifest or Taskfile.framework.yml") is slightly stronger than the test. |
| OBS-2 | The Taskfile composition check uses `strings.Contains` over the whole file; a future comment containing a check token could mask a removed composition line. Today no comment contains any of the 11 non-self tokens, so the check is effective. |
| OBS-3 | The manifest's `source_commit` (`5acab07`) is one commit behind the commit that carries the manifest (`5d8ea0c`), because generation precedes its own commit. This is the documented provenance exemption in `frameworkgen -check`; the final freeze (G6-04) will regenerate deliberately. |
| OBS-4 | Missing role/target declarations are enforced for classified workflows (Class A–D) only (`admit/roletarget.go:150-164`). Unclassified entries can omit role/target; if an unclassified workflow can ever execute, this is a gap. Runtime execution classes are classified today, so no live bypass was demonstrated. |
| OBS-5 | The 2a/ui-edge database-import scan is scoped to files matching the workflow's `Files` globs (`admit/roletarget.go:110-148`). An imported helper not matched by any workflow glob would evade the source scan; the enforcing boundary remains the runtime absence of DB authority for 2a/ui-edge, so this is a detection-layer limitation, not a boundary break. |
| OBS-6 | Two hand-authored Skill prose bodies (`skills-author`, `studio-agent-worker`) still describe retired MCP tooling. Generated bindings are current and drift-checked; the prose residual is self-declared and belongs to content work. |
| OBS-7 | EX-10 is recorded `enforced=true` while carrying a `follow_up` to G4-06 (teardown proof). The schema permits it and the drain invariant is genuinely enforced; the teardown claim is correctly not made. |

---

## Unverifiable items

- Hosted Neon/Fly legs and credentials: **NOT RUN** (owner-terminal, G6-02/G6-03).
- Live provider egress and provider-exchange semantics: **NOT RUN** (no hosted access; EX-05 bounded gap, G4-07).
- G4 Fly target binding and first-boot verification: **NOT RUN** (G4-04 scope).
- Final v0.2.0 freeze: not claimed; the manifest is a candidate (`kind=release-contract-candidate`).
- Downstream Miniapp compatibility against a pinned checkout: **NOT RUN** (no downstream checkout in this worktree).
- The Taskfile-removal mutation was verified by inspection only, to avoid modifying the real tree (OBS-1).

## Residuals carried to G4/G5/G6

- EX-05 provider egress → G4-07; EX-11 rolling update/rollback → G4-05; EX-10 teardown/decommission proof → G4-06.
- Zero production Layer-2 Capability implementations (O-05) → G3-08 deferred row / representative Miniapp at G6.
- TB policy v2 and the PG18/PG19 charter amendment → G5-03/G5-07, owner approval.
- Stale MCP prose in two Skills (OBS-6).
- Manifest final freeze and owner go/no-go → G6-04/G6-05.
- Carried observations from Prompt18/19 (O-01 broker rotation commit window, O-02 receipt authority taxonomy) remain unchanged; this range did not touch them.
