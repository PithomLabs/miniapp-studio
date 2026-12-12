# Live checklist — v0.2.0 implementation planning (prompt4)

Track: `plans/miniapp-studio-v0.2.0/`. Evidence: `plans/evidence/v0-2-0-plan/`.

Current proposed plan: `implementation-plan-v2.md` (PG18-only per prompt5 §2;
v1 preserved unchanged). Stages A–F below are the completed prompt4 planning
record; Amendment P5 is the prompt5 delta.

## Stage A — Phase 0 baseline (§5)

Verdict: PASS (A1–A5 done with evidence; see logs).

## Stage A closeout

Stage A exit met: baseline + governing docs + 13-area inventory +
downstream inspection + provider docs all on disk. Carried forward:
G7 absent from HEAD+main (G0 base-tree decision); amended-ADR-004
citation unchased (Stage B); GAP-1..4 provider gaps (Stages C–D).

- [x] Record repo truth (root/branch/HEAD/time/status) [agent] — `phase0-baseline-v1.log`
- [x] Read governing docs (AGENTS_*, Skills, roadmap3, prompt3_review) [agent] — `a2-governing-docs-v1.log` + `a2-reference-resolution-v1.log`
- [x] Complete Studio §5.1 inventory with evidence labels [agent] — `a3-studio-inventory-v1.log`
- [x] Complete downstream §5.2 inspection + legacy Role-1 list [agent] — `a4-downstream-v1.log`
- [x] Complete provider docs §5.4 with lookup dates [agent] — `a5-provider-docs-v1.log`

## Stage B — Phases 1–2 (§6–7)

Verdict: PASS (B1–B4 done with evidence; see logs).

- [x] Build legacy disposition table [agent] — `b1-disposition-v1.log` (21 RETAIN / 40+ REMOVE / 6 REPLACE / 5 OD)
- [x] Draw package/dependency map + forbidden imports [agent] — `b2-packagemap-v1.log`
- [x] Map enforcement-without-third-role [agent] — `b3-enforcement-v1.log`
- [x] Build Dapr applicability matrix [agent] — `b4-dapr-v1.log`

## Stage B closeout

Exit met. Carried forward: gateway outbox-family forced G0 decision;
grants/orch + webauth/server + t1/approvals coupling audits; amended-ADR-004
hygiene item (OD-G0-5); G7 base-tree decision (OD-G0-4).

## Stage C — Phases 3–5 (§8–10)

Verdict: PASS (C1–C4 done with evidence; see logs).

- [x] Close twelve-factor matrix + Factor III 14 items [agent] — `c1-twelvefactor-v1.log`
- [x] Close role→target binding + Sprite/Machine/one-shot contracts [agent] — `c2-targets-v1.log`
- [x] Close Neon contract + Managed-Postgres exclusion [agent] — `c3-neon-v1.log`
- [x] Close principal×credential×target matrix + Connector verification [agent] — `c4-credentials-v1.log`

## Stage C closeout

Exit met. Carried forward: G2-1..G2-5 credential gaps (esp. Mint caller);
t1/approvals + webauth G0 coupling audits; R-TB7-1 caller-validation rule;
TB-policy v2 + prereq v3 + dev-contract rewrites as G0 items.

## Stage D — Phases 6–8 (§11–13)

Verdict: PASS (D1–D3 done with evidence; see logs).

- [x] Close durability: identity, dispatch/outcome machines, fencing, River/DBOS [agent] — `d1-durability-v1.log`
- [x] Close LC-1..LC-10 coverage matrix [agent] — `d2-lifecycle-v1.log`
- [x] Close EX-01..EX-13 registry + negative tests [agent] — `d3-policy-v1.log`

## Stage D closeout

Exit met. Big honest findings: dispatch-certainty machine MISSING (G1-1);
two River seams (G1-2); DBOS runtime never implemented (G1-3 DEFER);
C5 resolved (EX provenance cited). Carried forward: G1-1..G1-5.

## Stage E — Phases 9–10 (§14–15, §17)

Verdict: PASS (E1–E3 done with evidence; see logs).

- [x] Close PG18/PG19 lanes + container lifecycle + downstream discrepancy [agent] — `e1-pglanes-v1.log`
- [x] Write canonical `implementation-plan-v1.md` (24 sections) + gates/cards [agent] — file on disk (4,030 words)
- [x] Run adversarial review (12 checks) + write `prompt_adv.md` [agent] — `e3-adversarial-v1.log` + `prompt_adv.md`

## Stage E closeout

Exit met. E3 verdict: APPROVE (1 fix applied E3-F1, 2 notes). Suggested
owner audit: b1/d1/c4 logs + §19 cards before accepting v1.

## Stage F — Completion (§19)

Verdict: PASS (F1–F2 done with evidence; see logs).

- [x] Deliver 17-item completion report + verdict [agent] — `f1-completion-v1.log` + chat report
- [x] Confirm no-mutation (worktree diff vs A1, containers untouched) [agent] — `f2-no-mutation-v1.log`

## Stage F closeout

Track complete. All 6 stages PASS. Plan v1 proposed (not accepted —
owner review next; suggested audit: b1/d1/c4 logs + §19 cards).

## Amendment P5 — PG18-only scope (prompt5)

Verdict: PASS (P5-A–E done; v2 awaiting owner approval; no implementation started).

- [x] Re-read inputs + classify roadmap3.1 + open amendment log [agent] — `amendment-pg18-v1.log` (P5-A section)
- [x] Copy v1→v2 + PG19 sweep (16 hits + related terms) + rewrite §§1,2,4,17–20,22–24 [agent] — `implementation-plan-v2.md` + `amendment-pg18-v1.log` (P5-B section)
- [x] Reconcile tracker to v2 + PG18 scope (no second tracker) [agent] — this section + `amendment-pg18-v1.log` (P5-C section)
- [x] Focused 7-item adversarial check [agent] — `amendment-pg18-v1.log` (P5-D section)
- [x] §8 report + verdict, stop for approval (no implementation) [agent] — chat report

## Implementation — V3 GOVERNING (v2/v1 immutable history), G1 executing (worktree: studio-v02-impl @ b50ae16)

Verdict: V3 adopted; G0 done; G1-01..11 + F1–F10 + R-05 LANDED; G2-01 + R-01/R-02/R-03/R-05/R-06 LANDED; standing mandate adopted (deb5528, AGENTS.md §6); G2-02 design amended (538b6ce) + prompt12 APPROVE; G2-02 IMPLEMENTATION LANDED (093cfe7 N-06, aff0632 P12-M2, 2fc1d83 seam, cd2cb78 integration). Count pins (kernel 202, t1 215, runtime 58/248, sdk 29). Next: G2-03..09 continuous per mandate; integrated-G2 checkpoint review after G2; post-G3 review.

- [x] Confirm implementation base: origin/main @ b50ae16 in a new clean worktree (dirty checkout preserved) [owner] — GO received; worktree created, canonical untouched
- [x] V0-G0-01 base freeze + G7-identity proof + inventory re-verify at base [agent] — worktree commit 99f15ab + `plans/evidence/v0-2-0-impl/g0-01-base-v1.log`
- [x] V0-G0-02 leaf removals (hostexec, sandbox, spike, api-docs; r0→G0-03) [agent] — worktree commit 9b64dcb + `g0-02-leaves-v1.log` (hermetic green)
- [x] V0-G0-03 agent-product removal [agent] — worktree commit 9755163 (A2, one green deletion commit) + `a2-removal-v1.log` (nine-step, G0-03 split)
- [x] V0-G0-04 control-plane removal [agent] — worktree commit 9755163 (A2) + `a2-removal-v1.log` (nine-step, G0-04 split)
- [x] V0-G0-05 coupling audits [agent] — worktree commit 5b4a334 + `g0-05-coupling-v1.log` (5 guards migrated to policy/, 4 retired)
- [x] V0-G0-06 doc drafts + V0-G0-07 pin verify [agent] — worktree commits 38ab905 (docs) + 31d1511 (exit) + `g0-07-exit-v1.log` (pins verified, full battery green)
- [x] V0-G0-08 instruction/authority reconciliation [agent] — worktree commit 5b81323 + `g0-08-instructions-v1.log` (6 docs reconciled, 24-source drift gate built + mutation-proven, capability.md pointer fixed; role-boundary doc is merge-time).
- [x] V0-G0-09 charter/policy alignment [agent prep DONE; owner approval PENDING] — draft `charter-amendment-pg18-capability-DRAFT.md` (12 PG18 line-items + 3 Capability/freeze insertions + companion checklist + approval block; history preserved). Owner approval required before G6 (V0-G5-07 gate).
- [x] V0-G0-10 Capability preservation audit [agent] — worktree commit 25682d7 + `g0-10-capability-audit-v1.log` (full checklist revalidated vs HEAD: extraction diffs identical, removals zero-ref, Ref/primitives/manifest retained; attestation production → G2-08). PASS, no remediation.
- [x] V0-G1-01 dispatch-certainty machine [agent] — worktree commit 4eacfa1 + `g1-01-dispatch-v1.log` (28-pair battery + 7/7 live legs + full runtime suite green)
- [x] V0-G1-02 River seam ruling + implementation [agent] — worktree commit 41714c7 + `g1-02-riverseam-v1.log` (documented split + 3 enforcement tests; pins 50/235/6)
- [x] V0-G1-03 call-site identity rules + enforcement [agent] — worktree commit d50bf03 + `g1-03-identity-v1.log` (rules v1, dead-trap removal, admit rule, collision leg; pins 49/236/6)
- [x] V0-G1-04 fencing primitives + hard-budget wiring [agent] — worktree commit ad5fe69 + `g1-04-fencing-budgets-v1.log` (sentinel+conformance+line, budget v2+gate+bind; P7 242 green)
- [x] V0-G1-05 package freeze [agent] — worktree commit 14ee8a9 + `g1-05-freeze-v1.log` (5 goldens + internal map + 4 repo guards + t1 allowlist + 11/11 denial; all gates green).
- [x] V0-G1-06 supervisor REPLACE + EX-04 battery [agent] — worktree commit b5b6810 + `g1-06-supervisor-v1.log` (extend-with-role, WaitTimeout/Drain/ErrTimeout, 6-test battery, EX-04 admit binding; all green).
- [x] V0-G1-07 outbox-family forced decision [agent] — worktree commit d07c291 + `g1-07-outbox-decision-v1.log` (REMOVE ratified: Effect owns dispatch; zero stragglers; 3 doc mentions re-homed).
- [x] V0-G1-08 DBOS DEFER ratification + gate-retention proof [agent] — worktree commit edcb8b3 + `g1-08-dbos-defer-v1.log` (w1pilot entry removed, empty gate enforced, fixtures re-homed, substrate/dryrun retained; all green).
- [x] V0-G1-09 Dapr component contracts [agent] — worktree commit 5550494 + `g1-09-dapr-v1.log` (17-row versioned registry + validation + M13 denial; all gates green).
- [x] V0-G1-10 API versioning scheme (sdk/runtime/t1 consts + compat tests) [agent] — worktree commit 690044f + `g1-10-apiversion-v1.log` (APIVersion=3 lockstep + agreement test + async floor + Rule-5 golden pin; sdk/t1/runtime suites green).
- [x] V0-G1-11 Capability layering and public contract [agent] — worktree commit 5e71cc5 + `g1-11-capability-contract-v1.log` (descriptor v1 + version pin + stdlib-purity pin + 7-step live thread; P7 242 + hermetic 49/0 + runtime DB 9/9 green). Contract ratified — G1-05 freeze UNBLOCKED.
- [x] G1 exit adversarial review [owner-accepted] — `plans/prompt82/adv_review.md` (8 reviewers + synthesis @ 690044f). Verdict: PASS WITH REMEDIATIONS, no structural blockers; G2-01 cleared. G1 NOT an unconditional clean exit until F1–F10 repaired. Limits honestly recorded: some DB legs/mutation probes/negative-skew not re-run by reviewers; live CI unobserved (§G). Next integrated review after G3.
- [x] F1 reconcile paths (G1-01) [agent] — worktree commit 0b72fed + `f1f2-dispatch-v1.log` (ReconcileDispatch + journal verdicts + machine exits + 7-leg PG18 battery; no auto caller yet, G4 sweeper per F3). LANDED. R-05 follow-up (prompt8 review): Dispatching hold self-edge `f5baa7c` + `r05-dispatch-hold-v1.log` (PG18 legs observed).
- [x] F2 CasDispatch allowlist (G1-01) [agent] — worktree commit 0b72fed + `f1f2-dispatch-v1.log` (illegal pairs error; illegal test plants legalized; hermetic IllegalCAS). LANDED.
- [x] F3 sweep disposition (G1-02) [agent] — worktree commit 2e93eb1 + `f3f8-split-ci-v1.log` (ruling records per-runtime owners + G4 rule; seam test pins kinds/queue/shapes + unwired; probe-verified). LANDED (G4 wiring still gated on the ruling).
- [x] F4 constructor-needle evasion (G1-02) [agent] — worktree commit abe25b5 + `f6f7f4f9-gates-v1.log` (import-scoped needle; alias probe trips). LANDED.
- [x] F5 identity bypass (G1-03) [agent] — worktree commit b521485 + `f5f10-identity-binds-v1.log` (13 verb site args covered: literal-or-Site(); 19 fixtures; full admit green; branded-type stays G3-07 option). LANDED.
- [x] F6 kernel.Version unfrozen (G1-05) [agent] — worktree commit abe25b5 + `f6f7f4f9-gates-v1.log` (root in frozen set +29 golden). LANDED.
- [x] F7 sdk enumeration leg (G1-05+G1-10) [agent] — worktree commit abe25b5 + `f6f7f4f9-gates-v1.log` (leg grafted; probe package trips). LANDED.
- [x] F8 kernel:check wiring (G1-05) [agent] — worktree commit 2e93eb1 + `f3f8-split-ci-v1.log` (Go import pin stdlib+self+pgx, probe-verified; kernel:check in CI; pin 202). LANDED (no G3 follow-up needed).
- [x] F9 catalogue-lock.sh false positive (G1-05) [agent] — worktree commit abe25b5 + `f6f7f4f9-gates-v1.log` (non-package dirs skipped; 15/15 + probe-verified; script kept). LANDED.
- [x] F10 bind floors (G1-10) [agent] — worktree commit b521485 + `f5f10-identity-binds-v1.log` (5 binds check version-match + floor; 2 skew tests refactored faithful; full execa+execb PG18 green). LANDED.
- [x] V0-G2-01 Factor III implementation (14 items, §9) [agent] — worktree commit 8666cea + `g2-01-factor3-v1.log` (versioned specs, typed fields, opaque secret refs, provenance, Reload, downgrade rule, CheckRole, admit no-dotenv/no-secret-default, framework self-guard; t1 30/30 -race + admit full green). Item-12 admit binding waits on G4 manifest role.
- [x] R-01 secret validation errors echo plaintext (prompt8) [agent] — worktree commit 1596a3e + `r01r06-secret-safety-v1.log` (Secret-branch errors value-free, load+Reload; red-proven). LANDED.
- [x] R-06 Snapshot has no redacting formatter [agent] — worktree commit 1596a3e + `r01r06-secret-safety-v1.log` (String/GoString/MarshalJSON render Redacted only). LANDED.
- [x] R-02 legacy Load/LoadEnv bypass [agent] — worktree commit 8cd3729 + `r02r03-legacy-uiedge-v1.log` (Deprecated shims + admit config/no-legacy-load; zero prod callers; removal at freeze). LANDED.
- [x] R-03 CheckRole ui-edge authority acceptance [agent] — worktree commit 8cd3729 + `r02r03-legacy-uiedge-v1.log` (ui-edge rejects Authority fields like 2a; D-01 G4 binding deferred). LANDED.
- [x] R-05 Dispatching hold-leg illegal CAS [agent] — worktree commit f5baa7c + `r05-dispatch-hold-v1.log` (deliberate hold self-edge only; persisted evidence; PG18 legs). LANDED. R-04/O-02 tracked only (low; design §I).
- [x] V0-G2-02 DESIGN Mint-caller + 2b-boundary wiring (G2-1) [agent] — worktree commit bd47c04 + `plans/prompt82/g2-02-design.md` + `g2-02-design-v1.log` (§12 A–I; c4-credentials-v1.log ABSENT from repo, C4 from V3 §12+prompt4; design only, fx.Conn untouched). DONE.
- [x] V0-G2-02 IMPLEMENTATION (fx CredentialMinter seam per design §C) [agent] — worktree commits 093cfe7 (N-06) + aff0632 (P12-M2) + 2fc1d83 (seam/adapter) + cd2cb78 (per-send integration/injection/tests); prompt12 APPROVE (adv_review_prompt12.md, P12-M1/M2 folded in); runtime:test 58/248/6 + runtime:test:db PASS. LANDED under standing mandate (AGENTS.md §6, deb5528); design amendment 538b6ce.
- [x] V0-G2-03 grant→Connector runtime checks + Grant type split (G2-2/5) [agent] — CLOSED as scoped (947e70f descriptor gate + mapping + decision record plans/prompt82/g2-03-design.md; fe64cd7 MapRegistry + fx cross-check; 818a7af golden chore; g203-registry-v1.log + g2-closeout-audit-v1.log: type-split → G2-08/D-01 decision record, GrantStore merge → G2-08 reconciliation, structured Grants → G3-08).
- [x] V0-G2-04 ConnectorClient custody + token minimization (G2-3) [agent] — CLOSED as scoped (349312b fail-closed custody; baa3745 token-provider seam + default-deny synthesis + redaction + ClearAccessToken; g204-minimization-v1.log + g2-closeout-audit-v1.log: live Fly leg owner-terminal G6-03, production wiring rides G4 composition — no prod callers yet).
- [x] V0-G2-05 GAP-2/3 residuals + broker guarantees + tests (G2-4) [agent] — CLOSED as scoped (7274660 rotation persistence; 9443d3e rotation CAS + receipt attribution/failure receipts + Consume re-Evaluate, P13-04/P13-06; be29d4a KEK keyring dual-read + RotateKEK; g205-ab-v1.log + g205-c-v1.log + g2-closeout-audit-v1.log: keyring host wiring rides G4 composition — no Miniapp-boot root in-repo, bulk re-seal sweep is a future operator verb).
- [x] V0-G2-06 Neon enforcement (R-TB7-1 upgrade, roles/RLS, pools) + versioning (§9.13) [agent] — CLOSED as scoped, code complete (slices 1-3 b1e41e6/31bb4e4/112d4ed; Forced RLS steps 0-5 97e7196..4ddf0ef; prompt14 PWM → F-01/F-02/F-03 6166b02/9d6cc4d/dd58506 → prompt15 APPROVE; R15-01 ad00da3; g2-closeout-audit-v1.log: TB policy-v2 docs+approval → G5-03/G5-07 owner track, template boot seam OpenWithPool ready (no template DB-boot code exists), hosted Neon legs owner-terminal G6-02).
- [x] V0-G2-07 factor-gap closure (I–XII per §8) [agent] — CLOSED as scoped (954cb3e Factor IV, 6c1306e Factor XI, g207-factor8-doctrine.md; remainders owned by G3/G4/G5/G6 per c1 matrix). Evidence g207-closeout-v1.log.
- [x] V0-G2-08 Capability authorization boundary [agent] — CLOSED as scoped (slice 1 3be4bfc entry identity fence + BusinessAuthorizer seam; closeout assessment g208-closeout-v1.log: declaration≠grant enforced, oracle-resolved subjectType, RLS tenant scope, Targets resource gate, expiry/revocation/budget legs, denial battery inventoried. Structured descriptor Grants → G3-08; workload attestation source → G4 D-01.)
- [x] V0-G2-09 Capability execution adapters + lifecycle composition [agent] — CLOSED as scoped (a8558ad P13-01 authorized-path credentialed reconcile; f7594d3 read-cap ctx+bounds g209a; 6ef6183 deadline/cancel legs g209b; 4a1840a observability g209c; 06c7214+5e3fb1e readiness/lifecycle g209d; g2-closeout-audit-v1.log honest inventory: zero prod Capability impls — typed operations beyond evidence fakes belong to G3-08 catalog / G4 lifecycle).
- [x] V0-G3-01 EX policy registry site+schema [agent] — LANDED (policy/exregistry.json schema v1 + typed loader/validator policy/exregistry.go; home policy/ per layering policy/boundary.go:88, design plans/prompt82/g3-01-exregistry-design.md; admit consumption at CheckEx + policy:check composition; LC×EX + Factor×EX matrices docs/architecture/ex-traceability.md with drift test; enforced EX-01/02/03/04/06/07/09/10/12, bounded-gap EX-05/08/11/13 with follow-ups; evidence g301-exregistry-v1.log; policy+admit suites PASS).
- [x] V0-G3-02 Skill generation + drift CI [agent] — LANDED (policy/skillsgen.go + policy/cmd/skillsgen; generated EX bindings/digests injected into all 14 skills/catalog entries, hand prose preserved; task skills:gen/skills:check; tamper-detect+repair test; evidence g302-skillsgen-v1.log; stale MCP prose in 2 skills flagged residual).
- [x] V0-G3-03 Manifest role/target extension + EX-08 matrix [agent] — LANDED (admit WorkflowDecl Role/Target/IsolatedTask + admit/roletarget.go matrix 2a->sprite, 2b->machine, ui-edge->machine, isolated->sprite, local dev-only; missing/unknown/matrix + EX-13 authority findings fail closed; 60 fixture manifests + templates migrated; EX-08 + EX-13 flipped enforced in policy registry, EX-05 gap updated ->G4-07; evidence g303-roletarget-v1.log; admit/policy/cmd/sdk suites PASS).
- [x] V0-G3-04 CI meta-tests + divergence fixture [agent] — LANDED (policy/g304_metatest_test.go FS-level mutations: registry binding/test/completeness, catalog proof, skill digest tamper — all hermetic temp copies; composes prior struct-level/drift/digest/tightening mutations; composed-gate-removal mutation explicitly carried to G3-09; evidence g304-metatests-v1.log).
- [x] V0-G3-05 Provenance + tightening semantics [agent] — LANDED (admit/provenance.go BuildRecord/ArtifactIdentity/AdmissionRecord bound into Verify Verdict + DeploymentProvenanceContract shape for G4; admit/tightening.go five-class classifier over EX registry diffs, silent grandfathering rejected; evidence g305-provenance-v1.log; admit suite PASS).
- [x] V0-G3-06 Conformance suites [agent] — LANDED (policy/conformance.json + validator: 10 families mapped to verified existing canonical tests with proves/cannot_prove/lane/EX bindings; mutations fail closed; egress honestly admission-boundary-only per EX-05; evidence g306-conformance-v1.log).
- [x] V0-G3-07 API v3 agent-authoring enforcement [agent] — LANDED (existing extraction/rules/derived/Verify surface hardened: dot-import SDK denial v3/registration, dynamic Effect-site ref denial v3/site-uses, role-2a/ui-edge DB import ban v3/role-db; fixtures fail-v3-dotimport/fail-v3-dynamic-site/fail-role2a-db; templates/class-a compile proof vs retained SDK; contract doc docs/architecture/api-v3-authoring.md with per-negative layer mapping; evidence g307-authoring-v1.log; admit suite PASS).
- [x] V0-G3-08 Capability catalog/conformance [agent] — LANDED (policy/catalog.json schema v1, 19 entries all 8 areas from surviving mechanisms; home policy/ after connector stdlib-only invariant rejected connector/ placement; supported entries machine-checked impl+EX+negative proof, deferred/unsupported honest rows incl. execution.provider-operations ->G6 per O-05; ValidateCatalog fail-closed + mutations; evidence g308-catalog-v1.log; policy/connector/admit suites PASS).
- [x] V0-G3-09 Framework contract manifest + public-surface freeze [agent] — LANDED as CANDIDATE (framework-contract/v0.2.0.json generated + validated; cmd/frameworkgen; task framework:check composes 12 canonical checks and passed FULL exit 0 incl. P7 249/0/3 + runtime PG18 -race; required-check-removal mutation closes G3-04 carry; runtime skip pin curated 261->262 for PG18-gated TestConsumeReevaluateDenies; final freeze remains G6; evidence g309-framework-v1.log).
- [x] V0-G3-10 Growth Gate + drift meta-tests [agent] — LANDED (docs/architecture/growth-gate-template.md v1: eight criteria + §A owner-approval path, agents never self-approve; TestGrowthGateTemplateComplete drift pin; composes G3-01/02/04/05/08/09 mutation+drift machinery; evidence g310-growthgate-v1.log).
- [x] V0-G4-01 2b Machine contract [agent] — LANDED (Start/Stop/Restart verbs on MachinesAPI + fake/live; fly/machinecontract.go MachineSpec validation + MachineRuntime stop-claim->drain->pool-close composition, SIGINT context, orphan sweep; fake proofs incl. adoption-without-duplicate; evidence g401-machine-v1.log; fly suites PASS). Traceability matrix: g4-traceability-v1.log.
- [x] V0-G4-02 2a Sprite contract [agent] — LANDED (fly/spritecontract.go: per-(app,tenant) dedicated sprite naming, spec validation incl. secret-label refusal, cold/warm turn lifecycle over fly.Lifecycle, statelessness residue enforcement with cache-dir allowance + forced replacement, generation fencing, idle sweep; evidence g402-sprite-v1.log; fly suites PASS).
- [x] V0-G4-03 One-shot contract OR documented DEFER [agent] — LANDED as documented DEFER/DISABLE (docs/architecture/g4-03-oneshot-decision.md: five V3 §10 kill-switch conditions evaluated, 4 unmet + G6 proof absent; admission guard oneshot/disabled fail-closed via WorkflowDecl.OneShot + checkOneShotDisabled; evidence g403-oneshot-decision-v1.log; admit suite PASS).
- [x] V0-G4-04 Deploy binding audit + first-boot verify [agent] — LANDED (deploy/verify.go: Deploy orchestration over existing bundle/releaser primitives + VerifyRelease per-component binding audit (target/app/role/version/grants/spec/digest named BindErrors) + FirstBootVerify boot-identity/service gate; SpriteDouble+LocalBackend proofs; evidence g404-deploy-verify-v1.log; deploy suite PASS).
- [x] V0-G4-05 Rolling update + rollback [agent] — LANDED (deploy/rollout.go: compat window (version bump + one-step migration), readiness-before-traffic, stop-intake, bounded drain-or-fence, atomic paired switch, paired Rollback, CallbackGate fencing; EX-11 flipped enforced; evidence g405-rollout-v1.log; deploy/policy suites PASS).
- [x] V0-G4-06 Drain/shutdown + teardown/decommission [agent] — LANDED (deploy/teardown.go exact LC-8/LC-9 order: service stop, workload hook, machine zombie sweep, current removal, release-tree deletion, re-list destruction proof, retained receipt; partial-failure resume; EX-10 residual closed in registry; evidence g406-teardown-v1.log; deploy/policy suites PASS).
- [x] V0-G4-07 GAP-4 Machine egress resolution [agent] — LANDED as resolution + fail-closed admission (Sprites: owned NetworkPolicy validation/default-deny at adapter + provision-time application; Machines/local: egress-restricted workloads REJECTED at admission, no enforceable point exists; EX-05 registry gap narrowed, still bounded-gap ->G6, honestly not enforced; evidence g407-egress-v1.log; fly/admit/policy suites PASS).
- [ ] V0-G5-01 PG19 lane — REMOVED FROM SCOPE [owner decision] — V3 NEW (PG18-only for v0.2.0; PG19 deferred post-v0.2.0; ID retained for traceability, no work).
- [x] V0-G5-02 PG18 lane hardening + pins [agent] — LANDED formal acceptance (audit: 1 digest x3 copies pinned equal by test, module exact pins, root gate = fail-zero + unexpected-skip gate with proof.json counts (exact-count pin deliberately rejected, rationale recorded), PG19 absence grep-proven + instruction-drift guard; gaps fixed: scripts+hermetic lanes composed into framework:check (12->14 mandated checks, manifest regen), skip-allowlist curated +4 broker DB skips +3 whole-package cmds; evidence g502-pg18-v1.log).
- [x] V0-G5-03 Doc REPLACE batch [agent + owner TB-v2 approval] — LANDED (README opening/limitations/prereqs/quickstart/layout/docs-index aligned to V3 framework posture + local-first PG18; GUIDELINES §2/§8.3 + PROTOCOL + dev-contract + SKILLS.md verified already-aligned via drift guard (no edits needed, recorded); stale skill prose rewritten (skills-author generation contract, studio-agent-worker prompt-file workflow) + bindings regenerated; TB policy v2 DRAFT authored (6 evidence-backed amendments, NOT APPROVED — owner approval block blank, v1 still governs); evidence g503-docs-v1.log; scripts suite PASS).
- [ ] V0-G5-04 Downstream alignment proposal (SHOULD) [agent] — V3 NEW (owner-authorized downstream change).
- [x] V0-G5-05 Release docs [agent] — LANDED (docs/release-v0.2.0.md: notes/ops/gates/migration guide + honest limitations; evidence g505-g506-release-freeze-v1.log).
- [x] V0-G5-06 freeze and agent guidance [agent] — LANDED (docs/architecture/freeze-guidance.md: freeze boundary, §26.5 change classes, tightening/deprecation, agent workflow, Growth-Gate escalation; capability.md alignment note to normative catalog/registry/manifest; evidence g505-g506-release-freeze-v1.log).
- [x] V0-G5-07 framework manifest and charter cut [agent prep + owner approval] — PREP LANDED, approval PENDING owner (charter-v0.2.0-amendment-pg18-v1.md DRAFT: 14 PG19 clauses amended PG18-only (Prompt31 R-1 correction incl. line 236 "PostgreSQL 19"; broad-pattern zero-hit criterion) + 3 Capability/freeze/Growth insertions completing G0-09 scope whose named draft is absent from worktree (discrepancy recorded); manifest candidate regenerated at G5 acceptance; approval block blank — owner signature required before G6 charter cut).
- [ ] V0-G6-01 RC cut + full local matrix + evidence pack [agent] — V3 NEW (depends G0–G5).
- [ ] V0-G6-02 Neon hosted acceptance [owner] — V3 NEW (owner-terminal PG18 hosted proof).
- [ ] V0-G6-03 Fly hosted acceptance [owner] — V3 NEW (owner-terminal 2a/2b/one-shot per inclusion).
- [ ] V0-G6-04 framework freeze verification [agent prep] — V3 NEW (framework:check on RC, identity/snapshot/digest/battery verification, immutable evidence record, owner approves freeze).
- [ ] V0-G6-05 owner go/no-go + release + tag [owner] — RENAMED from V2 G6-04 (same authority + evidence pack; any MUST red = NO-GO).

## Prompt6 — Capability addendum (APPROVED with 5 refinements; runs alongside A1)

Verdict: P6 COMPLETE (A/B/C/D/E all PASS; addendum written; A2 unblocked).

- [x] P6-A primitive inventory: every reusable responsibility in every A2-deleted package dispositioned (R1 general gate) [agent] — `p6-addendum-v1.log` (16 rows @ 9b64dcb+A1)

- [ ] P6-A primitive inventory: every reusable responsibility in every A2-deleted package dispositioned (R1 general gate) [agent] — `p6-addendum-v1.log`
- [x] P6-B Capability preservation: canonical replacement + public usability + caller migration + contract tests PROVEN [agent] — PASS @ 5335058; `capability/` deletion UNBLOCKED
- [x] P6-C Effect/outbox durability: atomicity + dedup + retry + reconciliation PROVEN by existing tests [agent] — PASS (15/15 battery green on PG18); outbox deletion UNBLOCKED
- [x] P6-D Capability contract placement finalized before deletion [agent] — PASS: connector/ (implemented @ 5335058); G1-05 freezes exports
- [x] P6-E addendum file + tracker card-deltas + 13-item check (v2 untouched) [agent] — `capability-contract-addendum-v1.md` (13/13 PASS)

## G1 thread delta (from P6-E; V3 ADOPTION NOTE: the V0-G1-11 ID now belongs to V3's "Capability layering and public contract" card — see Implementation section. The P6-E acceptance thread below is PRESERVED as acceptance criteria, not a competing card.)

- [ ] P6-E acceptance thread (was: V0-G1-11; addendum §11): ONE versioned Capability end-to-end on fakes (descriptor + grants-bound-but-separately-issued + Effect path or documented pure reason + role/target fit + allow/deny/expiry/revocation/scope + race/failure/UNKNOWN + admission coverage + docs/Skills) [agent] — FOLDED INTO: V3 G1-11 (contract/descriptor/role-target-effect criteria) + G2-08 (grant/expiry/revocation/scope/budget denials) + G2-09 (Effect path/adapters/lifecycle) + G3-08 (catalog/conformance/admission). Satisfied when those four cards' acceptance closes it; tracked here until then.
- G2-02/03 += Capability Mint/Consume binding bullet; G3-01/03 += registry ID + admission matrix bullet; G4-01/02/04 += target binding bullet; G6-01 += thread end-to-end bullet (addendum §11; applied at gate kickoff).

## Activity log

- 2026-12-10: track opened; A1 done (`phase0-baseline-v1.log`).
- 2026-12-10: A2 done (16 doc sets read; 5 conflicts pre-flagged for G0).
- 2026-12-10: A3 done (13-area inventory; C1/C2/C3 resolved; G7 absent from HEAD+main).
- 2026-12-10: A4 done (placement/purity/clean-imports verified @3368d40; PG18-only confirmed; 12 downstream legacy files listed).
- 2026-12-10: A5 done (provider docs verified; PG19 GA confirmed; GAP-1..4 recorded). Stage A PASS.
- 2026-12-10: Stage B PASS (disposition + package map + enforcement + Dapr).
- 2026-12-10: Stage C PASS (12-factor/Factor III + targets + Neon + credentials).
- 2026-12-10: Stage D PASS (durability + LC + EX; dispatch-certainty gap found).
- 2026-12-10: Stage E PASS (PG lanes + 24-section plan + adversarial APPROVE).
- 2026-12-10: Stage F PASS (§19 report + verdict + no-mutation proof). Track complete.
- 2026-12-10: P5-A done (inputs re-read; roadmap3.1 classified historical; charter conflict recorded).
- 2026-12-10: P5-B done (v2 written; 16-hit sweep verified; v1 untouched).
- 2026-12-10: P5-C done (tracker on v2; history preserved; PG18 evidence cited).
- 2026-12-10: P5-D done (7/7 PASS; diff-confined; no blocker).
- 2026-12-10: P5-E done (§8 report delivered; READY FOR OWNER APPROVAL).
- 2026-12-10: Prompt6 approved with 5 refinements (R1 general preservation gate; R2/R3 proof standards; R4 A2 gating; R5 v2-frozen + P6-E). P6-A starting alongside A1.
- 2026-12-10: A1 committed (12f3df4; pgutil + chains + golden proof; dev:test 1178/0 + hermetic clean). P6-A PASS (16-row matrix). P6-B extraction (A1b) in progress.
- 2026-12-10: A1b committed (5335058; availability contract + tests). P6-B/C/D PASS (15/15 durability battery observed green). P6-E done (addendum + 13/13 + V0-G1-11 thread). ALL A2 GATES GREEN.
- 2026-12-10: Correction applied (2 owner-found + 1 self-found PG-scope misses in §§20/22); hardened re-sweep clean. v2 stands by for approval.
- 2026-12-10: OD-G0-4 finding: G7 already merged on origin (b50ae16 tip verified); base confirmation requested, G0 not started.
- 2026-12-10: Base approved (b50ae16); worktree + branch vision/v02-impl created; V0-G0-01 done (99f15ab, base green).
- 2026-12-10: V0-G0-02 done (9b64dcb; 4 leaves + gate curation; hermetic green).
- 2026-12-10: G0-03/04 prep done: full coupling graph mapped (store/ = schema+runner+helpers shared with RETAIN grants/broker/tests/template). Execution reshaped (same scope): A1 pgutil+chains+switches (additive), A2 full deletion (one green commit), evidence split per card. No architecture change.
- 2026-12-11: A2 committed (9755163; 669 files retired; NEW receipts/ chain for the audit ledger; dev:test 238/0/3 + hermetic clean + all module gates green). Nine-step evidence in `a2-removal-v1.log`.
- 2026-12-11: G0-05 committed (5b4a334; deploy/webauth/approvals/testrun clean; 5 provision guards migrated to policy/, 4 retired with rationale).
- 2026-12-11: G0-06 committed (38ab905; operator docs reconciled; 4 orphaned docs deleted; G1 residuals recorded: broker-verb DB prep, app-role rotation).
- 2026-12-11: G0 EXIT (31d1511; pins verified: fed0cc0 + G7 tags→2b1b3c79; full battery green incl. kernel:test 200/53/8). G0 acceptance met; G1 entry direct.
- 2026-12-11: G1-01 done (4eacfa1; dispatch-certainty machine + 28-pair battery + 7/7 live legs + full runtime suite green).
- 2026-12-11: G1-02 done (41714c7; River seam documented-split ruling + 3 enforcement tests; pins 50/235/6).
- 2026-12-11: G1-03 done (d50bf03; Identity Rules v1 + dead-trap removal + admit site-literal rule + collision leg; pins 49/236/6).
- 2026-12-11: G1-04 done (ad5fe69; fencing sentinel+conformance+line, broker budgets v2 + fx gate + host bind; P7 242/0/3 + full runtime DB green).
- 2026-12-11: V3 ADOPTED as governing baseline (v3-adoption-v1.log; V1/V2 frozen). All completed work preserved. G0-08/09/10 assessed (08+10 need work passes, 09 needs agent draft + owner approval). G1-11 ID collision resolved (V3 card owns ID; P6-E thread folded as criteria). G1-01 four-state deviation noted (compatible refinement). Next: G0-08/10, then G1-11 → G1-05, one card at a time.
- 2026-12-11: Prompt9 executed (owner-approved): R-01/R-06 1596a3e, R-05 f5baa7c, R-02/R-03 8cd3729, G2-02 design bd47c04 (all vision/v02-impl, no push). Ref()≠broker-ref (O-01) documented; c4-credentials-v1.log missing recorded in design §0. Next: G2-02 implementation pending owner authorization.
- 2026-12-11: Standing mandate adopted (deb5528); G2-02 amendment (538b6ce) + prompt12 APPROVE; G2-02 implementation LANDED (093cfe7/aff0632/2fc1d83/cd2cb78: N-06 guard, CapID entry check, CredentialMinter seam+adapter, per-send Mint/Consume+Conn injection, crash-window + concurrent-redelivery legs PG18 PASS). Autonomous continuation per AGENTS.md §6; next: G2-03.
- 2026-12-11: G2-03 first slice landed (descriptor gate at mint, fail-closed; distinct grant object/operation mapping; type-split deferred to G2-08/D-01 with decision record). Next: G2-04.
- 2026-12-11: G2-04 first slice landed (ConnectorClient custody hardening, hermetic PASS; hosted Fly leg NOT RUN owner-terminal). Next: G2-05 broker residuals.
- 2026-12-11: G2-05 first slice landed (refresh-token rotation persistence; broker focused gate 29/0 PASS). Next: G2-06 Neon enforcement scoping.
- 2026-12-11: Independent G2-02 IMPLEMENTATION review checkpoint opened (prompt13, range 669fdb6..7274660; P7 re-run required). Execution paused at checkpoint per mandate §6.3; G2-03/04/05 slices remain open cards. On APPROVE: auto-resume G2-06.
- 2026-12-11: Prompt13 PASS WITH REMEDIATIONS accepted (adv_review_prompt13.md); P13-01 guard (9d7fd19), P13-02/03/05 (3efb76f) landed; G2-06 slice 1 landed (Managed deny + RLS ENABLE). P13-01 authorized-path routing remains integrated-G2 gate. Next: G2-06 slices 2+ (admit/pools/R-TB7-1).
- 2026-12-11: G2-06 slice 2 landed (admit no-managed-postgres + substrate named ban; NewPoolChecked TLS unification). Next: R-TB7-1 slice.
- 2026-12-11: G2-06 slice 3 landed (R-TB7-1 OpenWithPool, operator switch, pgstore.Open lint). Next: forced-RLS design slice for kernel/runtime/t1 chains.
- 2026-12-11: P13-01 guard (9d7fd19) + P13-02/03/05 (3efb76f) landed; G2-06 slices 1-3 landed (b1e41e6/31bb4e4/112d4ed); forced-RLS design note recorded (plans/prompt82/g206-forced-rls-design.md), impl sequence queued. Next: catalog meta-test (step 0), then kernel pilot.
- 2026-12-11: Forced RLS steps 0-5 LANDED (97e7196/b0cd0c9/f925dee/43a8c95/d2ffdb2/4ddf0ef); focused independent Forced-RLS review checkpoint opened (prompt14, range 38df079..4ddf0ef). Execution pauses here per mandate; on APPROVE auto-continue G2-07.
- 2026-12-11: Prompt14 PASS WITH REMEDIATIONS accepted by owner; F-01 landed (guarded grants + default privileges + fresh-DB lifecycle PASS; execb standalone repro green). Next: F-02 execb test arms, F-03 catalog body pins, then prompt15 narrow re-review. Tracker now canonical HERE (consolidated 4ca27b9); main-worktree copy untouched.
- 2026-12-11: F-02 landed (9d6cc4d: execb/acc test tx arms, full runtime:test:db PASS); F-03 landed (catalog policy-body pins + mutation proof). Next: prompt15 narrow re-review checkpoint.
- 2026-12-11: Prompt14 remediations landed (4ca27b9 tracker consolidation HERE, 6166b02 F-01, 9d6cc4d F-02, dd58506 F-03); prompt15 narrow re-review checkpoint opened. Full runtime:test:db + P7 freshly PASS at dd58506. On APPROVE auto-resume G2-07.
- 2026-12-11: R15-01 CLOSED (sweep_select exact role-set pin + mutation variants; full runtime PG18 lane PASS). Prompt15 APPROVE stands; Forced RLS APPROVED with R15-01 closed. G2-06 remains open (policy-v2 docs + owner-controlled hosted legs). Push of fix commit held for owner approval of diff.
- 2026-12-11: G2-07 Factor IV slice landed (admit config/no-embedded-dsn; framework scan clean). Next: Factor XI observe value-scrubbing slice.
- 2026-12-11: G2-07 Factor XI slice landed (observe value scrubbing + api_key denylist + doctrine; t1 clean 216). G2-07 audit: remaining factors owned by later workstreams per c1 matrix (I/V→G3, VI/VII/IX/XII→G4+, X→G5/G6, VIII doctrine noted at closeout).
- 2026-12-11: G2-07 CLOSED as scoped (IV+X1 landed this execution, VIII doctrine recorded; I/V/VI/VII/IX/X/XII remainders matrix-owned by G3/G4/G5/G6). Next: G2-08.
- 2026-12-11: G2-08 slice 1 implemented locally (entry identity fence + business-authorization seam; targeted PG18 PASS, full lane pending at commit). Tracker synced: canonical here + prompt82 copy + main-worktree mirror (AGENTS_TODO one-live-tracker format preserved).
- 2026-12-11: G2-09 slice 1 landed (a8558ad: P13-01 authorized-path credentialed reconcile; PG18 legs PASS); G2-08 CLOSED as scoped (g208-closeout-v1.log). Next: G2-09 remainder (adapters/lifecycle), then integrated-G2 checkpoint.
- 2026-12-11: G2-09a landed (read-capability ctx threading + adapter output bounds; hermetic legs PASS). Next: fx deadline/cancel legs.
- 2026-12-11: G2-09c landed (fx Execute observability wrapper; policy:check PASS with otel deps). Next: G2-09d lifecycle composition + readiness probe.
- 2026-12-11: G2-09d landed (httpbound /readyz + Manager/Runner/pool composition order proven PG18). Next: G2-03 reals Registry slice.
- 2026-12-11: G2-03 slice 2 landed (MapRegistry + fx cross-check; PG18 denials PASS). Next: G2-04 hardening slice.
- 2026-12-11: G2-04 slice landed (token-provider seam, default-deny synthesis + allow_all refusal, TestCustomAPI redaction, ClearAccessToken; fly suite PASS). Live Fly verification owner-terminal NOT RUN; card stays open.
- 2026-12-11: G2-05a/b landed (rotation CAS + receipt attribution/failure receipts + Consume re-Evaluate; broker focused 31/0 PASS). Next: KEK keyring slice.
- 2026-12-11: G2-05c landed (KEK keyring dual-read + RotateKEK CAS re-seal; broker focused 32/0 PASS, policy:check PASS after golden chore 818a7af). Residuals: host keyring wiring + bulk sweep verb + live legs. Card stays open pending integrated-G2 checkpoint.
- 2026-12-11: Tracker reconciled (missing V3 card lines G3-01..06, G4-01..07, G5-01..05, G6-01..03 added per Prompt17 assessment §14.5; three tracker copies synced). Fresh P7 PASS 249/0/3 at 9f5bd14 (transcript localgate-20261211T103110Z-p2098108).
- 2026-12-11: G2-03/04/05/06/09 CLOSED as scoped (g2-closeout-audit-v1.log: every remainder mapped to named downstream owner or owner-terminal leg; G2-01/02/07/08 already closed). Integrated-G2 checkpoint OPENED (plans/prompt82/prompt18.md, range ad00da3..HEAD); execution paused at checkpoint per AGENTS.md §6.3 — independent review must run dev:test + runtime:test:db fresh. On APPROVE: auto-resume G3. No push (owner range approval only).
- 2026-12-11: Prompt18 verdict PASS WITH REMEDIATIONS (adv_review_prompt18.md, preserved 7693523): 10/11 areas closed; F-01 lifecycle test data race blocked APPROVE. F-01 FIXED test-only (shared eventRecorder + release/started barrier, poll deleted, exact-order assertion kept + pre-drain prefix assert; g2-f01-lifecycle-race-v1.log): task runtime:test:db PASS exit 0 at fix base 7693523 (execb ok under -race; focused single-test invocation NOT SUPPORTED by provisioner scripts/runtime/test-db.sh:57 — full-lane package evidence is the approved fallback, labeled as such). Managed-container inventory empty after lane. Integrated-G2 checkpoint PENDING narrow re-review (prompt19) — NOT approved yet. Carried: O-01 broker hardening, O-02 taxonomy decision, O-04 G5-03/G5-07, O-05 G3-08/G6, O-07 G3-09 manifest. O-06 deletion preserved unstaged/untouched. Tracker updated ONLY here per owner amendment (prompt82/main-mirror copies intentionally not synced this commit). No push/merge.
- 2026-12-11: Narrow F-01 re-review COMMISSIONED (plans/prompt82/prompt19.md; deliverable adv_review_prompt19.md). Execution stops at integrated-G2 checkpoint pending that verdict per AGENTS.md §6.3/§6.4(4). On APPROVE: submit exact range ad00da3..HEAD for owner publication assessment (push/merge owner-only; G3 per owner sequence after merge authorization).
- 2026-12-11: G4 PUBLISHED by owner (PR #15 merged d567d38; remote branch consumed). Prompt24 G4 plan agreed (cd3524e). G4 COMPLETE all 7 cards + Prompt26/27/28 remediation chain to Prompt29 APPROVE (owner-accepted; hardening c766eb6). Phase 0 assessment PRESENTED (plans/prompt82/g4-publication-assessment.md): range 8cd68c6..5cc46a9 (18 commits, +4076/-74), secrets scan clean, remote branch absent (fresh push needed), review artifacts prompt25/27/28/29 untracked flagged for preservation commit. G5 EXECUTION GO (Prompt23 plan): assess-then-continue + E-1/E-2 in-run decided. No push/PR/merge this run.
- 2026-12-11: G5 COMPLETE as scoped (Phase 0 assessment 5c55b8c; G5-02 fb08b0b lanes formalized into framework:check 12->14 checks + allowlist curation; G5-03 48fc944+042735f docs batch + TB-v2 DRAFT; G5-05/06 7a946b0 release/freeze docs; E-1/E-2 7ca56e3 parser hardening ahead of schedule; G5-07 prep 483f353 charter amendment DRAFT blank-approval; manifest regen c64eaec). G5-04 NOT executed (separately owner-authorized SHOULD). Acceptance: task framework:check EXIT 0 at c64eaec (transcript localgate-20261211T210306Z-p2612133; inventory empty). Evidence index g5-index-v1.log. Pre-G6 checkpoint OPENED (plans/prompt82/prompt30.md); execution STOPS here — G6 only after independent APPROVE + owner publication/charter decisions. No push/PR/merge/hosted ops.
- 2026-12-11: Prompt30 verdict PASS WITH REMEDIATIONS (owner-accepted, prompt31.md): R-2 duplicate check: parser bypass FIXED e0f3d48 (whole-file scan, duplicate rejected in all completeness combos, executed tests); R-1 charter draft completed this commit (clause 14 line 236, broad-pattern zero-hit criterion, tracker 13->14, g507 correction appended; charter untouched, approval block blank). Evidence g5-r1r2-remediation-v1.log. Narrow re-review commissioned (prompt32.md); STOPPED pending verdict — no push/PR/merge/G6.
- 2026-12-12: Prompt32 closed R-1; R-2 spelling-variant residual (quoted/commented duplicate check: keys evaded line parser) FIXED: YAML node parser (go.yaml.in/yaml/v3 promoted indirect->direct + inventory recorded; runtime indirect recorded hand-line due pre-existing tidy blocker) with semantic duplicate detection across spellings, alias/non-scalar unsupported fail-closed, string/nesting decoys ignored by construction. Executed tests: quoted/commented/dup-ordering/flow/alias cases. framework:check EXIT 0 post-fix (transcript localgate-20261212T002057Z-p2777486). Evidence g5-r2-yaml-hardening-v1.log. Narrow re-review commissioned (prompt34.md); STOPPED pending APPROVE — verdict remains PASS WITH REMEDIATIONS until then. No push/PR/merge/G6.
- 2026-12-11: G2 merged upstream (PR #14, origin/main 0fef066; remote vision/v02-impl absent; prompt20 issued). Preflight PASS (fetch + 6406f4d ancestry + plan-file identity). G3 EXECUTION GO received; plan prompt20_plan_g3.md approved. G3-01 LANDED (see card line; evidence g301-exregistry-v1.log). Next: G3-03.
- 2026-12-11: G3 COMPLETE (all 10 cards landed DAG order: G3-01 500d8bc, G3-03 f7105f2, G3-07 466cdf5, G3-08 6923b76, G3-02 f305ef0, G3-05 25f8728, G3-04 e852bcc, G3-06 602b377, G3-09 d437e5d, G3-10 5acab07; manifest regen 5d8ea0c). Acceptance: task framework:check EXIT 0 at 5d8ea0c (P7 249/0/3 transcript localgate-20261211T133945Z-p2256286; runtime PG18 -race green; container inventory empty). Evidence index g3-index-v1.log. Post-G3 checkpoint OPENED (plans/prompt82/prompt21.md, range 6406f4d..HEAD); execution STOPS here per Prompt20 §9 — no G4 start until independent APPROVE. Residuals: EX-05->G4-07, EX-11 rolling->G4-05, EX-10 teardown->G4-06, Layer-2 ops->G6, hosted legs NOT RUN, freeze NOT claimed (candidate only). No push/merge.
- 2026-12-11: Prompt21 APPROVE accepted by owner (adv_review_prompt21.md preserved in worktree by owner). Bounded pre-publication hardening OBS-1/OBS-2 LANDED: ValidateFrameworkComposition parses real Taskfile cmds (strict set equality; comment masking impossible) + executed mutation tests (removed line/comment-mask/duplicate/unknown); full task framework:check EXIT 0 post-fix (P7 transcript localgate-20261211T141203Z-p2295536). Evidence g309-composition-hardening-v1.log. Pending narrow re-review (prompt22); G3 acceptance otherwise stands. No push/merge/G4.
- 2026-12-11: Prompt22 APPROVE (adv_review_prompt22.md preserved b4c7a57); OBS-1/OBS-2 CLOSED, E-1/E-2 recorded pre-G6 follow-up (above). Prompt23 acceleration plan agreed+committed (128e606). Phase 0 publication assessment PRESENTED (plans/prompt82/g3-publication-assessment.md): remote vision/v02-impl already at b4c7a57 (full G3 range published, unmerged); unpublished delta = docs-only (128e606 + assessment commit), fast-forward push suffices. STOPPED for owner publication authorization — no push/PR/merge performed. G4 outline in prompt23_plan_acceleration.md starts only after merge gate.
- 2026-12-11: G3 PUBLISHED+MERGED by owner (PR #15, merge d567d38 true-merge; remote vision/v02-impl at 8cd68c6). Prompt24 G4 plan agreed (cd3524e) + owner addendum applied (traceability matrix, egress fail-closed, one-shot evidence bar, credential-boundary review). G4 COMPLETE all 7 cards (G4-01 dfd45b0, G4-02 51aec1c, G4-07 549268e, G4-03 2907067 DEFER, G4-04 28c7529, G4-05 ea7048d EX-11 flipped, G4-06 9507dac EX-10 closed; manifest regen d87bcae; fence allowlist 46e597e). Acceptance: task framework:check EXIT 0 at 46e597e (P7 transcript localgate-20261211T154109Z-p2372863; inventory empty). Evidence index g4-index-v1.log. Post-G4 checkpoint OPENED (plans/prompt82/prompt25.md, range 8cd68c6..HEAD); execution STOPS here — no G5 start until independent APPROVE. No push/PR (local range only).
- 2026-12-11: Prompt25 APPROVE NOT accepted by owner (prompt26.md): treat as PASS WITH REMEDIATIONS, G5 held. Bounded root-cause remediation LANDED: OBS-B 12a8f82 (always-inspect residue incl. error/cancel, errors.Join, fence+replace), OBS-A d33a6cb (marker-gated sweep: deployment-id + studio-role=2b required, unknowns preserved), symlink 78c8fd8 (LinkResolver resolution fail-closed). Full task framework:check EXIT 0 at 78c8fd8 (P7 transcript localgate-20261211T161628Z-p2420491). Evidence g4-remediation-obs-v1.log. Narrow re-review COMMISSIONED (prompt27.md); STOPPED pending verdict — no push/PR/merge/G5.
- 2026-12-11: Prompt27 re-review: OBS-A CLOSED, OBS-B CLOSED (owner-accepted); symlink downgraded OPEN on one executed gap (relative resolver output folded into cache by isCachePath forced-absolute Clean). Final hardening LANDED: validResolvedPath contract (non-empty+absolute+clean, else residue fail-closed), ExecFileLister header-aware full paths + cache root listing, nil-resolver lexical-only documentation (zero production callsites verified). framework:check EXIT 0 post-fix (transcript localgate-20261211T165046Z-p2471131). Evidence g4-remediation-symlink-v1.log. Narrow re-review COMMISSIONED (prompt28.md); STOPPED pending APPROVE — no push/PR/merge/G5.
- 2026-12-11: Pre-G6 framework-composition parser hardening recorded from Prompt22 observations E-1/E-2 (NON-BLOCKING follow-up; G3 remains accepted and is NOT reopened): E-1 — reject or otherwise robustly handle unexpected indentation and malformed composition entries; E-2 — identify and parse the named `check` task specifically, not merely the first `cmds:` block. When implemented, require executable mutation tests demonstrating that missing checks cannot be masked. Owned by G6 release readiness.
- 2026-12-11: E-1/E-2 HARDENING LANDED in G5 run (owner GO decision): parseTaskfileCmds rewritten task-scoped (named check task only, items must indent deeper than cmds key; decoys/foreign blocks not counted) + executed mutation tests (dedent decoy, task-level decoy, foreign cmds block). Evidence g5-e1e2-parser-v1.log. Closes the pre-G6 follow-up ahead of schedule.
- 2026-12-12: Prompt34 APPROVE accepted (R-2 CLOSED, G5 technically accepted; adv_review_prompt34.md). Consolidated G4+G5 publication assessment PRESENTED (plans/prompt82/g4-g5-publication-assessment.md): range 8cd68c6..9cbeca3 (32 commits, 86 files, +5646/-201), secrets scan clean, remote branch absent (fresh push needed), review artifacts untracked flagged for preservation commit, G6 entry checklist included (prep only). STOPPED for owner publication decision — no push/PR/merge performed. Charter + TB-v2 drafts remain owner-pending signatures.
- 2026-12-12: PR #16 pre-merge remediation LANDED (owner-directed, four findings): P1-a 0fe90c0 target equality; P1-b b134e61 typed not-found (fs.ErrNotExist; narrow Sprite stderr classifier; double wrapping; fail-closed readCurrentRecord); P1-c 9cb3659 teardown listing/removal propagation (no false destruction proof); P1-d 87e7d4e monotonic epoch-token fencing (commit-boundary, no ABA resurrection), mandatory gate, atomic switchWithGate with unhealthy-fenced state. framework:check EXIT 0 (transcript localgate-20261212T025505Z-p2862010). Evidence g4-pr16-remediation-v1.log. Narrow re-review commissioned (prompt35.md); STOPPED pending APPROVE — commits local atop PR #16 head, no push/PR-update/merge yet.
- 2026-12-12: Prompt34 APPROVE accepted with three final closures LANDED (owner Prompt33 constraints): P1-a 45e20f0 (target vocabulary+non-empty both sides, no normalization), P1-d 8353561 (serialized transMu transitions, entry epoch capture + re-validation at switch, mandatory gate incl. plain Deploy, deterministic concurrent-rollout fence tests), P1-c c1da372 (injected file/dir removal-failure proofs: no destruction-proven, no receipt). framework:check EXIT 0 (transcript localgate-20261212T034943Z-p2929693). Evidence g4-pr16-final-closures-v1.log. Narrow re-review commissioned (prompt36.md); STOPPED pending APPROVE — PR #16 remote head unchanged (1aed13e), remediation commits local only.
- 2026-12-12: G6 PREPARATION COMPLETE (owner GO): PR #16 merged (534732a, true merge d567d38+9c78ff6 verified ancestral, tree identical); local FF to merged main; RC manifest regen f9db658; framework:check EXIT 0 at RC (transcript localgate-20261212T083944Z-p3022256, inventory empty). Evidence pack g6-index-v1.log. Pre-G6 checkpoint OPENED (prompt37.md); STOPPED pending independent APPROVE + owner decisions (charter signature, TB-v2, hosted legs, freeze/release). No push/PR/merge/hosted ops.
- 2026-12-12: Evidence retention EXECUTED (owner decision): 222 localgate transcripts (162 tracked + 60 local-only) archived to ~/Documents/go/miniapp-studio-evidence-archive/test-overhaul/ (per-run tar.gz + manifest.json + SHA256SUMS; 116MiB -> 8.0MiB; 100% decompress+hash verified BEFORE removal); 162 tracked go-test.jsonl removed from Git (proof.json/summaries/neon logs kept append-only); .gitignore localgate-*/go-test.jsonl; AGENTS_TODO §2.1 bullet + CONTAINERS.md Tier 3 updated. Evidence: plans/evidence/test-overhaul/evidence-retention-v1.log + archive-manifest.json. No history rewrite/force-push (historical objects persist in clones). FOLLOW-UPS: [owner] copy #2 off-machine backup (rsync archive to designated independent destination + SHA256SUMS verify + record location; copy #1 retained until verified — no destination configured yet); [agent] writeProof archive-aware writer (separate authorized change: compressed jsonl to external archive, MINIAPP_EVIDENCE_ARCHIVE_DIR override, atomic manifest append, checksum-before-success, secret-scan parity, proof.json stays in Git). G6 RC transcript = separate mandatory release-evidence artifact in external archive.
- 2026-12-12: G6 PREPARATION EXECUTED (owner GO): RC identity frozen+recorded (source 534732a, checkout 3c7732c, manifest sha256 99deb82b.../digest 74bbade6...; evidence g6-rc-identity-v1.log); governance briefs prepared (charter 14-clause + TB-v2 6-amendment one-pagers, unsigned); hosted runbooks prepared (Neon 4-leg env-preset sequence + Fly od5/smoke via existing tasks, presence-only preflights, destructive ops enumerated, transcripts to plans/evidence/v0-2-0-impl/hosted/). STOPPED for owner signatures + owner-terminal hosted execution. No hosted ops/push/signatures by agent.
- 2026-12-12: G6-04 freeze-verification record PREPARED (g6-freeze-verification-v1.log): frozen RC identity 534732a + manifest digests re-verified current (frameworkgen -check OK); local matrix sections verified from carried transcripts; hosted sections explicitly PENDING owner transcripts (runbook legs listed NOT RUN). Awaiting: charter/TB signatures + owner-terminal hosted transcripts. No freeze claimed.
- 2026-12-12: G6 HOSTED LEGS EXECUTED (agent session, zero-CLI tasks): neon db:check PASS + dev:test:neon PASS (after fixing stale ./store/... suite pattern 5de88f9 found by execution; fresh local proof minted; one unrelated in-gate concurrency flake observed once, green rerun); kernel:test:db FAIL-BLOCKED 53/53 on missing k18 scratch marker (owner stamp prerequisite recorded in runbook, agent did not stamp); live:decision1 NOT RUN (TEST_DATABASE_URL/NEON_* absent, no file mechanism); Fly legs NOT RUN clean refusals (FLY_API_TOKEN/FLY_ORG absent; sprite-smoke token-file + interactive-terminal gates). Transcripts secret-scanned clean (0 matches) under plans/evidence/v0-2-0-impl/hosted/. Freeze record hosted sections filled accordingly (g6-hosted-results-v1.log). STOPPED for owner stamp + env-preset decision1 + Fly terminal legs + signatures/freeze decision.
- 2026-12-12: G6 HOSTED-NEON HANDOFF BUILT (owner zero-CLI correction): scripts/g6/hosted-neon.sh + neon-env-loader.py (allowlisted 7 NEON_* + TEST_DATABASE_URL, 0600 temp env, trap cleanup) + task g6:hosted-neon. Owner types displayed scratch host once (never auto-derived; mismatch/EOF abort pre-stamp); stamp->db:check->T2->decision1 sequence with self-capturing secret-scanned transcripts. Fixture tests ALL PASS (mismatch/EOF/match/loader/leak/cleanup). Agent did NOT execute hosted workflow. Evidence g6-hosted-neon-runbook-v1.log. STOPPED: owner runs the single bare invocation; Fly/signatures/freeze remain owner decisions.
- 2026-12-12: HOSTED-NEON BRANCH PICKER LANDED (owner UX amendment): studio dev hosted-neon reuses bind.go Neon listing/denylist/streamed-DSN mechanisms; always-on numbered branch selector (protected/denylisted/markerless ineligible, refresh on bad pick), single/configured project auto-select, confirm-displayed-identity attestation (no typing), selection JSON -> existing allowlisted loader -> stamp/T2/decision1 legs. Fixture tests: Go picker units + stubbed-neon shell fixture ALL PASS (mismatch/EOF/refresh/happy); framework:check EXIT 0 (P7 257/0/3, transcript localgate-20261212T121654Z-p3146778). Evidence g6-hosted-picker-v1.log. Narrow re-review commissioned (prompt38.md); STOPPED pending APPROVE — agent did not execute hosted workflow. Single owner invocation: task g6:hosted-neon.
- 2026-12-12: HOSTED-LEG REMEDIATION LANDED locally (architect diagnosis): Fix1 f50ba62 deadline-ownership capture in runItem; Fix2 e2ab614+4c608f9 deterministic timing fixtures (claim/run split, mid-handler caller deadline, lease sizing); Fix3 d517a1b sequential T2 shards (transcript-binned <=480s, exact-set guard, tenant own shard); Fix4 0aa22d2 decision1 bounded contexts + stage timing. Local PG18 sharded run green; framework:check EXIT 0 (transcript localgate-20261212T161011Z-p3225830). Evidence g6-hosted-fixes-v1.log. Hosted reruns PENDING owner single task g6:hosted-neon (picker-selected branch; stamp idempotent). No push.
- 2026-12-13: BUG2 ARCHITECT REMEDIATION LANDED locally (§§1-4; §5 evaluation-only, Fly NOT authorized/implemented): §2b production precedence fix 0029132 (+golden 8c8906d, pin 871c17c) — loop-top arm caller-deadline semantics, RED delayed-setup repro; §1/§2a fixtures 4c0dce8 (10s leases, 200ms/op delayed variants RED->GREEN memory+PG18, overall-timeout lease-wait); §3 rebalance 619821c (9 shards, 1.5x margin, durations manifest, guard 58/58); §4 decision1 -v sharded tally 0b7291d. framework:check EXIT 0 (transcript localgate-20261212T180704Z-p3326387; P7 flake TestDevTestConcurrentRunsIsolated x2 under load then green, recorded). Evidence g6-bug2-remediation-v1.log + diagnosis 1320ddb. Hosted rerun PENDING owner single task g6:hosted-neon. No push.
- 2026-12-13: SAME-REGION FLY RUNNER RESTORED (owner-directed, push authorized): neon-lib/neon-bind restored in-repo, dispatch+remote-run repaired (shards.py T2 + decision1 same machine, stamp-host refuse, JIT secret), g6:hosted-neon dispatches Fly iad by default (G6_HOSTED_LOCAL=1 direct fallback). Fixtures green (audit/wait/neon-lib/tally), framework:check EXIT 0 (transcript localgate-20261212T182755Z-p3360943). Evidence g6-fly-runner-v1.log. Owner one-time: fly auth login + fly apps create studio-hosted-runner --org personal; then task hosted:probe (RTT) + task g6:hosted-neon. Push executed at closeout.
- 2026-12-13: BUG3 ARCHITECT DIAGNOSIS DONE (read-only, owner amendments: 15min=target-not-gate, perf-4x lean, safeguards binding): ceiling arithmetic verdict (Option C one-machine leg budgets 2200s/450s, outer 2890s derived; t1 vet warmup 400s + triple verdict-collapse found), VM perf-4x/8GB validated (~$0.10/run modeled), compile dedup spec (delete vet warmups, single -race binary + -test.list, pinned 1.27.3 digest; volumes deferred), sleep floor = production semantics (1553s T2 measured; 15min INFEASIBLE — floor proof; 10s leases stand, 60s-lease audit = future card), log completeness (101-line truncation; fetch-limit + completeness assertion + interim polling), parallelism default NO. Evidence g6-bug3-diagnosis-v1.log + bug3.md (1320ddb-era charter). OWNER DECISIONS PENDING: perf-4x spend, Option C vs A, pinned image, margins. No implementation yet (diagnostic stage only). Fly v1 outcome: T2 ALL PASS same-region, D1 killed by outer ceiling (not failed).
