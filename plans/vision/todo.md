# TODO — Miniapp Studio v2.2 implementation (canonical live tracker)

Plan: `plan2.md` (APPROVED 2026-12-06 — execution source of
truth; supersedes `plan.md` v1, retained untouched). Work-item
IDs match plan2.md §16. Evidence lands under
`plans/evidence/vision/`. No box checks without on-disk evidence.
Execution branch: `vision-v2.2` (cut from `origin/main` @ v0.1.0
merge; owner dirty/untracked files preserved untouched).

## Phase 0 — Baseline, contracts, risk spikes. Verdict: AGENT-COMPLETE + TECH-PROVEN (12/12), OWNER-GATED (V2P0-13 pending); overall NOT complete per §2 rule 7. Reconciled 2026-12-06 (`p0-reconcile-v1.md`).

- [x] [agent] V2P0-01 canonical-reference sweep; v2.2 cited
  everywhere, superseded docs pointer-noted — proven by
  review diff + `plans/evidence/vision/p0-sweep-v1.log`
- [x] [agent] V2P0-02 Phase 0 ADRs (agent-owned agent, MCP-first,
  CLI boundary, promotion, SOS separation, skills governance,
  T0/T1/K1–K8, exact-artifact, manifest schema, D7, D8) —
  proven by `docs/adr/0004-0015` landed (D7→admit/, D8→build-new
  after inspection, D2-fence in 0015)
- [x] [agent] V2P0-03 freeze MCP contract v1 + conformance
  harness — proven by contract doc + harness green run
  (`docs/mcp-framework-contract-v1.md`, `mcp/contract.go`,
  7/7 harness, full mcp green; filed in
  `plans/evidence/vision/p0-contract-v1.log`)
- [x] [agent] V2P0-04 SOS core migrations + Docker
  bootstrap/health/migrate/backup/restore from empty volume —
  proven by migration chain + bootstrap transcript
  (000055 4 tables + RLS + postconditions; `task
  vision:sos:bootstrap` PASS incl. dump round-trip; dev:test
  19/0 + dev:check green; filed in
  `plans/evidence/vision/sos-bootstrap-v1.log`)
- [x] [agent] V2P0-05 thin `studio` CLI (setup, status, doctor, mcp) —
  proven by help output + setup dry-run transcript
  (`cmd/studio/vision.go`; setup/status/doctor exit 0; mcp preexists;
  cmd/studio green; filed in `plans/evidence/vision/p0-cli-v1.log`)
- [x] [agent] V2P0-06 MCP skeleton (framework/skill/state tools)
  + read-path zero-write negatives — proven by tool test run
  (4 tools on wire sessions; schema parity; zero-write ×3;
  server state shapes + table-diff; 24-tool surface; dev:test
  19/0; filed in `plans/evidence/vision/p0-skeleton-v1.log`)
- [x] [agent] V2P0-07 skills home + schema v2 + fingerprint +
  lint + meta-skill stub — proven by lint run rejecting bad
  fixtures (home = in-repo skills/catalog/; v2 schema with
  framework_min/api_v3/classes lint-enforced; Go loader aligned
  to refuse non-semver + newer-framework; seed skill v2-ified;
  skills-author meta-skill; lint red-on-5-fixtures green-on-2
  good; TestSkillsMalformedVariants; filed in
  plans/evidence/vision/p0-skills-v3.log)
- [x] [agent] V2P0-08 golden-intent corpus v1 (10–20 reviewed) —
  proven by corpus file + review record (v1 assembly: 12
  intents; owner review CHANGES REQUIRED per phase0_imp.md;
  v2 revision DONE per approved phase0_imp_plan.md: 13
  intents, golden gi-001 + gi-013 Slack notifier,
  provider/budget/effects/approval corrections, conventions
  pinned; lint green v2 + v1 + 3 mutations caught; semantic
  APPROVAL GRANTED (V2P0-14, 2026-12-06, do-not-reopen);
  filed p0-corpus-v2.log + p0-corpus-review-v2.md)
- [x] [agent] V2P0-09 O1 spike (presence mechanism comparison +
  decision) — proven by spike report with ADR verdict (P1:
  pty AUTOMATED current ceremony; P2: no polkit agent
  headless; P3: localhost+button AUTOMATED; verdict:
  WebAuthn primary, companion fallback, ADR-0016; live
  proof deferred to Phase 1; p0-o1-v2.log +
  p0-o1-spike-v1.md)
- [x] [agent] V2P0-10 O2 spike (honesty matrix with probes) —
  proven by matrix + probe transcripts (ALL 16 secret files
  readable same-UID; config+repo writable; Neon+Sprites
  TCP-OK; Studio cmdlines visible; verdict: local host
  unisolated — untrusted validation to Sprites, creds stay
  in Studio process; p0-o2-v3.log + p0-o2-matrix-v1.md)
- [x] [agent] V2P0-11 Neon schema-compat proof + manifest ADR —
  proven by isolated-branch run log (TestSOSNeonCompatDB
  PASS on Neon PG18 run DB: v55 clean, 4 SOS tables
  RLS-forced, grants ok, 255s; joined narrow suite per
  anti-drift guard; manifest half satisfied by existing
  ADR-0012 — no duplicate ADR; p0-neoncompat-v1.log)
- [x] [agent] V2P0-12 no-agent-invocation probe — proven by
  static + runtime check output (HARD GATE GREEN: static
  package fence control/agentlaunch/generate + transitive
  os/exec allowlist gateway/dbenv(`go`-pinned) + gateway
  spawn-symbol fence over full closure; runtime 24/24 tools
  via wire path, 8/6/4 delegations, no child spawn, spool
  unwritable-impossible; 2 negative controls; p0-noinvoke-v1.log)
- [ ] [owner] V2P0-13 edit own agent's MCP config to point at
  Studio (exact snippet in setup output); agent proves live
  connection after — proven by connection transcript
- [x] [owner] V2P0-14 review V2P0-08 corpus (intent text,
  expected IR/class/permissions/scenarios); record approval or
  required changes — proven by review record (v1: CHANGES
  REQUIRED; v2 APPROVED by owner 2026-12-06; recorded in
  p0-corpus-review-v2.md; do not reopen)

## Phase 1 — Intent, plan, state, approvals. Verdict: AGENT-COMPLETE + TECH-PROVEN (9/9 agent items), OWNER-GATED (V2P1-10 skill review pending); overall NOT complete per §2 rule 7.

- [x] [agent] V2P1-01 workspace registration + binding —
  proven by registration + path-escape refusal tests
  (admit.ResolveWorkspaceRoot + ContainPath shared with
  V2P2-04; server.RegisterWorkspace with owner check +
  versioned re-bind; A07 escapes refused incl. real
  RED-caught dangling-link hole; admit + server 93/0;
  p1-workspace-v1.log)
- [x] [agent] V2P1-02 `intent.submit` + Contract freeze/hash —
  proven by round-trip + digest test run (envelope
  freeze/hash; 000056 digest+idemkey; SubmitIntent with
  budget gate, advisory serialize, conflict-converge,
  atomic audit; MCP command owner+worker, read denied;
  25-tool surface; noinvoke pin generalized + verified;
  server/cmd green; p1-intent-v1.log)
- [x] [agent] V2P1-03 `plan.submit` + Studio `plan.summary` —
  proven by validation + summary-derivation tests (plan
  freeze/hash; 000057 idemkey + one-active index;
  approved-current intent gate, grant-envelope coverage
  in-tx, supersede versioning, facts-only summary;
  MCP command+read, 27-tool surface; server/cmd green;
  per-project narrowing + per-ask fit deferred to
  V2P1-07; p1-plan-v1.log)
- [x] [agent] V2P1-04 approval tools + human surface (O1
  verdict) + digest binding + invalidation — proven by
  approval flow test run (000058 requests+credentials;
  HMAC presence proofs; stdlib ES256 verify + 13
  refusals; request/status/complete + lazy invalidation;
  localhost ceremony + fallback-verify; MCP 29-tool
  surface; RT1–RT4 battery green; server/cmd green;
  live gesture + enrollment owner-deferred;
  capability/deploy subjects refused-for-now;
  p1-approval-v1.log)
- [x] [agent] V2P1-05 expanded `project.state` + resume
  semantics — proven by new-session resume test (§8.3:
  digests, envelope, approvals, full next-chain;
  completion advances subject rows; lifecycle + resume
  byte-identical; server/mcp green; p1-state-v1.log)
- [x] [agent] V2P1-06 six intent/plan/repo skills via
  governance — AGENT-COMPLETE (authored §7.4 six, dotted
  names resolved, 8/8 lint green; mcp green), governance
  completion (PR/review/activation) owner-pending via
  V2P1-10; overall NOT complete per §2 rule 7
  (p1-skills-v1.log + p1-skills-v1.md)
- [x] [agent] V2P1-07 unified budget API — proven by
  pre-check/breach tests (000059 minor unit; PrecheckSpend
  + TryConsume pre/during; plan fit gate real; budget_status
  MCP with marked estimate; nil-slice hardening; orch/
  server/cmd green; p1-budget-v1.log)
- [x] [agent] V2P1-08 promotion dry-run prototype, zero
  cutover — proven by isolated-branch dry-run log
  (manifest build + verify + zero-rows-moved on 2 Neon
  run DBs, 226s; parallel provisioning after 10m
  sequential timeout; R3 mechanics-only; p1-dryrun-v1.log
  + p1-dryrun-v1.md)
- [x] [agent] V2P1-09 approval red-team battery v1 (four
  attacks) — proven by battery log, all four fail-closed
  (RT1–RT4 green in full gate 1012/0; re-runs in Phase 4;
  p1-redteam-v1.log)
- [ ] [owner] V2P1-10 review V2P1-06 skill PRs (procedure,
  permissions, stop rules); approve or request changes —
  proven by review record

## Phase 2 — Framework, snapshots, validators, Class A. Verdict: NOT RUN

- [x] [agent] V2P2-01 `admit/` to v3 §3.3 scope + per-rule
  mutation negatives — proven by mutation log (v3
  extraction + 12-rule static subset + 15 fixtures,
  14/14 target rules fire, pass clean; honest
  static/runtime divisions incl. R12 values TBD;
  admit+mcp green; p2-admit-v1.log)
- [x] [agent] V2P2-02 derived-contract comparison — proven by
  match/mismatch fixture run (derive+compare+fingerprint,
  manifest section, studio contract check CLI, mismatch/
  missing fixtures, stability; admit/mcp/cmd green;
  version-history registry designed for V2P2-04;
  p2-derived-v1.log)
- [x] [agent] V2P2-03 `Verify` authority + snapshot-bound
  runner + real-PG conformance subset — authority + runner
  DONE and proven (binding, versions, attribution,
  WARN/FAIL; admit/mcp green); execution-based PG
  validators honestly sequenced into V2P2-05 (need
  snapshots/sandboxes); p2-verify-v1.log
- [x] [agent] V2P2-04 `code.register` (manifest/snapshot/
  digest) — proven by registration + tamper-refusal tests
  (000060 immutable-by-grant snapshots+files; shared
  traversal; dedupe + redelivery converge; mutation →
  new digest, old bytes intact; A07 refusals; MCP 31;
  server/cmd/admit/mcp green; p2-register-v1.log)
- [x] [agent] V2P2-05 `validate.run/details` + sandbox/Sprite
  placement — proven by validation run log (000061
  runs+checks; join-or-create; static via Verify +
  continuity + docker sandbox backend (real execution
  proven); sprite stub closed; MCP 33; server/cmd/
  admit/mcp green; p2-validate-v1.log)
- [x] [agent] V2P2-06 Class A template + SDK + six Phase 2
  skills via governance — AGENT-COMPLETE (sdk module +
  fail-fast registration + compiling template + §7.4 six,
  14/14 lint; sdk/admit/mcp green), governance completion
  (PR/review/activation) owner-pending via V2P2-08;
  overall NOT complete per §2 rule 7 (p2-skills-v1.log +
  p2-template-v1.md)
- [x] [agent] V2P2-07 Class A golden proof (summarizer) —
  AGENT-COMPLETE (real Class A app + full-loop e2e with
  real sandbox + app-role RLS isolation + determinism +
  vendor drift; toolchain pin, SOS test-role mirror +
  parity, vacuous-fixture repair with vacuity guard;
  golden 4/4, validate 4/4, server 121/0;
  p2-golden-v1.log)
  - [x] [agent] AP1-0 foundations (ids, refs, policy, gate
    ADR drafts) — proven by ap1-ids/shapes/policy/adrs-v1.log
  - [x] [agent] AP1-A Class A execution runtime (executor,
    ingress, Start→B, mom cutover) — proven by
    ap1-execa/inga/moma-v1.log (runtime:test:db,
    mompop:host:test green)
- [ ] [owner] V2P2-08 review V2P2-06 skill PRs; approve or
  request changes — proven by review record

## Phase 3 — Class B, PR, promotion, deploy. Verdict: NOT RUN

- [x] [agent] V2P3-01A Mom n Pop Class A demo via v3
  framework (amendment step 3, owner-ordered before
  V2P3-02) — AGENT-COMPLETE (v3 A-slice: 3 ops,
  zero Uses; shared loop helpers; same-file-key
  admission fix; mom 2/2 + golden 4/4 + validate
  4/4; p3-momA-v1.log)
- [ ] [agent] V2P3-01 Class B job + template + crash-recovery
  proofs — proven by kill-restart + no-dupe log
  - [x] [agent] AP1-B1 narrow Job→Effect slice (+NON-claims
    list) — proven by ap1-b1-v1.log; §16.3 rows PASS per
    ADR-0021 (decided D6); TTL-revocation explicitly UNPROVEN
  - [x] [agent] AP1-B full Class B (SG-1 markers, re-entry,
    triggers) — proven by ap1-bmark/bfull-v1.log (markers,
    Load/Tx, kill-restart, occurrence-dominated triggers,
    §20.7 version hold, mom B slice + class-b template; full
    battery + neighbors green incl. -race). SG-1 design
    DECIDED (ADR-0018); confirmation checkbox CHECKED
    (ap1-bmark + ap1-cfull green — text corrected 2026-12-07,
    was stale vs SG-1 FULLY CLOSED record).
  - [x] [agent] D1/D5 delegated: tx-bound values + P-1
    policy-version rule — proven by ratification record
    (ap1-d1d5-v1.md; values as proposed, explicit-version rule)
  - [x] [agent] D6 delegated: B1 §16.3 linearization design —
    proven by ADR-0021 (decided) + deterministic tests
    (ap1-b1-v1.log §B1-GATE-PROOF); no blocker
- [ ] [agent] V2P3-01B Mom n Pop Class B demo via v3
  framework (needs V2P3-01) — proven by full-loop
  transcript + crash-recovery evidence
- [ ] [agent] V2P3-02 GitHub PR adapter + merge checks —
  proven by prepare/open/verify test run (no real merge
  without owner action)
- [ ] [agent] V2P3-03 promotion operator (import/verify/
  cutover freeze) — proven by isolated-branch run log
- [ ] [agent] V2P3-04 per-Miniapp Neon provisioning +
  assertions — proven by provisioning + assertion log
- [ ] [agent] V2P3-05 `deploy.request` + Fly Machine deploy +
  health/smoke/rollback — proven by deployment evidence
  bundle (BLOCKED without O2 verdict — see R2)
- [ ] [agent] V2P3-06 `handoff.get` + four Phase 3 skills —
  proven by handoff packet + governance records
- [ ] [owner] V2P3-07 credential grants for Neon/Fly/GitHub
  via existing secrets workflow (agent names exact missing
  bindings at phase entry) — proven by binding receipts,
  never values
- [ ] [owner] V2P3-08 review V2P3-06 skill PRs; approve or
  request changes — proven by review record

## Phase 4 — Golden paths, adversarial proof, MVP exit. Verdict: NOT RUN

- [ ] [agent] V2P4-01 document-summarizer golden run —
  proven by golden transcript + evidence bundle
- [ ] [agent] V2P4-02 Slack-notifier golden run — proven by
  golden transcript + evidence bundle
- [ ] [agent] V2P4-03 restart/resume proofs — proven by
  kill-restart + new-session transcripts
- [ ] [agent] V2P4-04 Claude Code smoke on frozen contract —
  proven by smoke report (contract untouched or both
  re-run)
- [ ] [agent] V2P4-05 adversarial battery (17 classes) +
  Neon/secrets verification — proven by battery log
  - [ ] [agent] AP1-OP operator surface (7 actions, same
    authorities) — REMEDIATION IN PROGRESS (prompt7): prior
    ap1-op-v1.log claims stand except F-01/F-05 intersections
    (grant tenancy, migration ownership), under re-verification
  - [x] [agent] AP1-ACC v3 §20 acceptance batteries +
    readiness declaration — COMPLETE RESTORED 2026-12-07
    (remediation-verified per ap1-remediation-reassess.log:
    F-01..F-05 + M-01..M-18 resolved, R-ACC/OQ reconciled,
    full gates green, frozen boundaries intact;
    owner-terminal production gates retained per R-ACC10)
  - [x] [agent] P7-REM-F01 tenant-bound authorization (+ migration) — COMPLETE 2026-12-07, proven by ap1-remediation-f01.log (battery 7/7, B1 re-proof 9/9, full runtime suite -race green, mom host green; restricted-role NOT RUN under OQ-3)
  - [x] [agent] P7-REM-F02 keyless effect state machine (+ kill test) — COMPLETE 2026-12-07, proven by ap1-remediation-f02.log (battery 8/8 red-then-green incl. real kill leg applied==1, full runtime suite -race green, mom host green; M-04 closed here)
  - [x] [agent] P7-REM-F03 engine-enforced approval serialization — COMPLETE 2026-12-07, proven by ap1-remediation-f03.log (battery 20/20 red-then-green, engine row lock + marked-Tx apply rule + forced-mark admission, full suite -race green, sdk/policy/translator/mom green; M-08 closed via corrected-record)
  - [x] [agent] P7-REM-F04 B/C schema identity + compatibility — COMPLETE 2026-12-07, proven by ap1-remediation-f04.log (wireschema + bind capture + intake/marker/envelope persistence + worker/replay/envelope compares + static depth; matrix 16/16 red-then-green, full runtime suite -race green, admit/server/deploy/cmd/sdk/policy/mom green)
  - [x] [agent] P7-REM-F05 release migration ownership + host fix — COMPLETE 2026-12-07 (F-05a framework + F-05b appendix in ap1-remediation-f05.log: mom verify-only, drift gate wired to tooling+CI, 3 claims withdrawn/corrected, refusal legs green, policy green)
  - [x] [agent] P7-REM-KEYLESS keyless-crash residual (close on F-02 proof) — CLOSED 2026-12-07 by ap1-remediation-f02.log (engine-enforced gate + kill proof)
  - [x] [agent] P7-REM-M minor findings hygiene pass (M-01..M-18) — COMPLETE 2026-12-07, proven by ap1-remediation-minor.log + reassess.log M-14 appendix (CI nested-db job + sdk:offline, parity 15/15, M-03 completion fix)
  - [x] [agent] P7-REM-ACC residual reconciliation + acceptance reassessment — COMPLETE 2026-12-07, proven by ap1-remediation-reconcile.log + ap1-remediation-reassess.log (R-ACC1/3 rewritten, OQ-1..6 closed, full gates green, AP1 COMPLETE restored)
- [ ] [agent] V2P4-06 zero-CLI acceptance count — proven by
  owner-action tally vs §14 bar
- [ ] [agent] V2P4-07 residual register + MVP exit artifact
  (only on all-PASS) — proven by exit declaration file
- [ ] [owner] V2P4-08 golden-judgment + PR merges for golden
  runs (exact PR links supplied at phase entry) — proven
  by merge records

## Post-MVP (gated, deferred). Verdict: DEFERRED BY PLAN

- [ ] [agent] Phase 5 compat + governed external MCP (entry:
  MVP exit + demand) — NOT RUN
- [ ] [agent] Phase 6 coarse + Class C/D (entry: SG-1, OD-1,
  OD-2 ADRs + proofs) — NOT RUN (entry now via delegated
  ratification, prompt2)
  - [x] [agent] AP1-C Batch (source contract, RunBatch
    driver, per-item re-entry) — proven by ap1-csrc/cfull-v1.log
    (source arg + snapshot admission, tenant-bound resolution,
    kind routing, §20.6 matrix incl. source_fingerprint CLI
    proof, no-second-engine gate, kill-restart mid-batch,
    C triggers, §20.7(C) hold, disposition table; full
    battery + neighbors green incl. -race).
  - [x] [agent] AP1-D Flow (OD-1 host, OD-2 Tx, signals,
    approvals, triggers, pinning) — implementation milestone
    reached; D-02/D-03/D-04 claims under prompt7 remediation
    (F-02/F-03/F-04) — proven by
    ap1-dhost/dtx/dsig/dtrig-v1.log (D-01 DONE: ap1-dhost —
    translator + host + cursors + Wait/Sleep + divergence +
    version routing + worker + fenced delivery + §20.4 kills.
    D-02 DONE: ap1-dtx — all six OD-2 windows proven
    (row-lock kills, terminate ambiguity, fence loss, RTD6).
    D-03 DONE: ap1-dsig — delivery engine (bind mirrors,
    in-tx validation chain, wait-entry arming), §10.8 matrix
    + §20.2 race + crash-Deliver kill + approval E2E proven
    (translator decl-resolution + admit auth_print incl.).
    D-04 DONE: ap1-dtrig — version registry + AdoptVersion +
    expiry wakes + sweep + queue topology + D triggers +
    callbacks (§20.7(D) proven). Full battery green.)
  - [x] [agent] D2/D3/D4 delegated: SG-1/OD-1/OD-2 ADR
    ratification — proven by decided ADR records (D2 SG-1
    FULLY CLOSED: design decided + confirmation checkbox
    CHECKED (ap1-bmark + ap1-cfull green). D3 OD-1 DECIDED
    (ADR-0019: verified-straight-line translation + replay
    cursors; exact §8 amendment + §20.5 coverage recorded;
    draft's edge/vacation text corrected). D4 OD-2 DECIDED
    (ADR-0020: split-commit with business-marker truth; R2
    reading + intent-vs-letter + labeling rule recorded).
    Owner may still amend (amendment reopens D proofs).
- [ ] [agent] Phase 7 maintenance + optional hosted (entry:
  proven need + fencing proof) — NOT RUN
- [ ] [agent] Phase 8 Companion/endpoints/ecosystem (entry:
  per-item proof gates) — NOT RUN

## Closeout. Verdict: NOT RUN

- [ ] [agent] Retire planning track state; link final
  evidence index — proven by index file

## Next sprint (prompt79, approved 2026-12-07). Verdict: IN PROGRESS

Plan: `plans/vision/next-sprint-implementation-plan.md` (16
units W0–W15; V2P3/V2P4 IDs reused where they exist, else
NSP-*). Revisions R2 (W15/W10 reconcile + digest chain) +
R2a (OpenAPI pins) approved. Execution: W0–W9 + W6-followup
+ W4-followup + G3B/G4 DONE + pushed; W4 linkage accepted
2026-12-08 (owner); W10 DEPENDENCY-GATED (needs OD-2 +
OD-5 + W9-continuity + hosted-CI direction).

- [ ] [owner] OD-5 live Machines proof: run
  `FLY_API_TOKEN=<tok> FLY_ORG=<org> task od5:prove` in
  the owner terminal (probe-generated proof only; no
  manual attestation, no `NewLiveClient` bypass)
- [ ] [owner] OD-2 Tier-2 residual risk: explicitly ACCEPT
  (recommended, with `exposure:process`) or DECLINE
  (blocks W10 deploy path; authorizes no gateway/sidecar)
- [ ] [owner] Neon 000062 status + 000064/000065
  pre-application: verify migration state on shared Neon
  (UNVERIFIED — no agent binding exists); then per the
  000065 header: confirm 000062, apply 000064, run
  `verify_audit_chain` per tenant read-only, apply 000065
  only on clean; STOP + report on any fork/ambiguity.
  Agent cannot touch shared Neon (no credentials/access).
- [ ] [owner] W9 audit continuity: decide how hash-chained
  audit events + continuity are handled across future
  promotion (allowlist excludes `app.audit_events`; chain-
  era handling UNDEFINED). Blocks production-promotion
  readiness, not W9 mechanics. Agent cannot invent the
  transfer/anchoring policy.
- [ ] [owner] Hosted CI proof: Fly-native CI per T2/ADR-007
  (controller on a Fly Machine + GitHub App key + Neon
  project key per ADR-010/011) with a live §13 matrix run.
  Status NOT RUN (Actions dark; agent cannot provision or
  credential hosted runners). See runbook path in ADR-007.

- [x] [agent] W0/NSP-00 converge held-out Phases 0–2 — proven
  by slice commits bf3ea09 (mcp) + bdbec32 (migrations) +
  3b24f23 (server) + 5bb759f (skills) + docs slice
- [x] [agent] W1/NSP-01 MCP completion — proven by
  commit (4 handlers + typed errors + audit read + fence;
  mcp/server/cmd suites green, 37/37 tools)
- [x] [agent] W2/NSP-02 local toolkit — proven by
  commit (setup --install + doctor --toolkit + manifest;
  8 new tests + cmd suite + policy green)
- [x] [agent] W3/NSP-03 validate-local + parity — proven by
  commit (advisory CLI + skew refusal + parity test;
  cmd/server suites green, policy green)
- [x] [agent] W4/NSP-04 audit chain — implementation
  complete (000062 + 000064 verifier + 000065 head writer);
  evidence linkage ACCEPTED by owner 2026-12-08: 6 bundles
  re-verified present + internally consistent (5× 31/0/0 +
  108/0/4, exit 0, Docker PG18; provenance base d8dc089,
  dirty worktree, fp 18418d9c — historical runs, never
  clean-checkout runs). Report:
  w4-followup-evidence-v1.md. F5 canonicalization NOT
  implemented (skipped under owner condition; review
  found no live divergence).
- [x] [agent] W5/NSP-05 policy audit — proven by
  commit (B1/F audit table in plan §13, zero surviving
  knobs; 9 RLS predicates + regression test; suites
  green)
- [x] [agent] W6/NSP-06 sandbox proof — proven by
  commit (hardened flags + caps + GOPROXY=off +
  digest-bound sandbox.spec evidence; 7 sandbox tests:
  flags/spec/fetch/exfil/ephemeral/kill/recorded;
  server/cmd suites + policy green; restore UNPROVEN)
- [x] [agent] W15/NSP-15 Machines adapter — proven by
  commit (adapter + reconciler + fake + 21-test battery;
  OD-5 probe + proof gate + fences; suites + policy
  green; live proof awaits owner OD-5 run)
- [x] [agent] W7/NSP-07 Tier-2 credentials — proven by
  commit (creds injector + refusal battery + admission
  clause; suites + policy green; OD-2 acceptance open)
- [x] [agent] W8/V2P3-02 PR adapter — proven by
  commit (typed gh adapter + merge checks + refusal
  battery; pr gate 24/0/0; server 136/0/0; policy
  green; never-merges by construction)
- [x] [agent] W9/V2P3-03 promotion — proven by
  commit (governed operator + Docker rehearsal green;
  Neon T2 skip-honest; no cutover path exists; policy
  green; audit-chain failure pre-existing, reported)
  Audit note: promotion never touches audit rows
  (allowlist excludes app.audit_events); chain-era
  audit continuity is UNDEFINED (no copy/verify/
  anchor path) — open follow-up item, not a W9
  defect. Rehearsal-green claim downgraded to
  UNVERIFIABLE-AS-ATTRIBUTED (transcripts unlinked);
  rerun + link on next promotion change.
- [x] [agent] W6-followup fetch reproducibility —
  proven by commit (offline-vendor model: vendored
  build green + modules.txt enforcement + vendor in
  digest + honest Go-limitation pin; suites green;
  restore UNPROVEN retained)
- [ ] [agent] W10/V2P3-05+06 deploy + handoff —
  DEPENDENCY-GATED (closed until W8+W9+W6fetch+OD-2+
  OD-5 proven; digest chain + min_secrets_version +
  networking + health + rollback preserved)
- [x] [agent] W4-followup link-ordered verification —
  proven by 6 published bundles (counts re-tallied from
  transcripts) + fresh DB-lane re-proof (audit subset
  green inside 1151/0/22); down/up round-trip green;
  exit criteria met; owner linkage accepted 2026-12-08.
- [x] [agent] Test-gate remediation (G1/G2/G5/G6) —
  proven by merged message router + tests, AGENTS_TODO
  §2.1, reclassifications recorded, app-role legs green.
- [x] [agent] G3B/G4 gate split — implementation PASS
  (commits 8426440 + 164d962, pushed + verified present;
  evidence g3b-g4-gate-v1.log). Clean hermetic: PASS
  (12/12, exit 0, gates-20261207T171230Z, 436/436 skips
  classified). Local DB lane: PASS (1151/0/22 honest
  skips, exit 0, localgate-20261207T172644Z-p1162473).
  Hosted CI: NOT RUN (no runner; see owner item).
- [ ] [agent] W11/V2P4-01 summarizer slice — NOT RUN
- [ ] [agent] W12/V2P4-02 notifier slice — NOT RUN
- [ ] [agent] W13/V2P4-03..07 proof battery — NOT RUN
- [ ] [agent] W14/NSP-14 deprecation marking — NOT RUN
- [x] [agent] P13 remediation (M1–M4 + L1–L2) — implementation PASS
  (pipefail + reason-drift contract + parity hardening +
  nested count pins + coverage map + e2e classification +
  drills; evidence p13-remediation-v1.md +
  p13-remediation-hermetic.log; scripts suite green,
  ci-parity 17/17, 5 nested tasks pinned-green,
  hermetic live 436/436 allowed with 0 drift; uncommitted,
  awaiting owner acceptance for full closeout)

## Activity log

- 2026-12-06: planning deliverables proposed (plan.md v1,
  todo.md, todo_plan.md); all boxes NOT RUN by construction;
  awaiting owner approval to execute.
- 2026-12-06: plan2.md revision (R1–R10 amendments); added
  owner items V2P0-14, V2P1-10, V2P2-08, V2P3-08; tracker now
  follows plan2.md; all boxes still NOT RUN; awaiting owner
  approval.
- 2026-12-06: plan2.md APPROVED by owner (+3 review cleanups
  applied pre-freeze); execution branch `vision-v2.2` cut from
  origin/main; Phase 0 execution started (V2P0-01 in progress).
- 2026-12-06: V2P0-01 DONE (5 pointer notes, zero tracked
  staleness, evidence filed); V2P0-02 (Phase 0 ADRs) next.
- 2026-12-06: V2P0-02 DONE (ADR-0004–0015 committed);
  V2P0-03 (MCP contract freeze) next.
- 2026-12-06: V2P0-03 DONE (contract v1 frozen, 7/7 harness,
  mcp green); V2P0-04 (SOS core) next.
- 2026-12-06: V2P0-04 DONE (000055 + bootstrap PASS +
  dump/restore + gates green; guard restructure as test file);
  V2P0-05 (CLI) next.
- 2026-12-06: V2P0-05 DONE (setup/status/doctor thin CLI + mcp
  verified; evidence filed); V2P0-06 (MCP skeleton) next.
- 2026-12-06: V2P0-06 DONE (4 tools live on wire sessions,
  underscore rename recorded, dev:test green); V2P0-07 (skills
  home) next.
- 2026-12-06: V2P0-07 DONE (in-repo catalog, v2 schema,
  lint+fixtures, meta-skill, loader aligned); V2P0-08 DONE
  (12-intent corpus + lint, semantic review→V2P0-14);
  V2P0-09 DONE (O1 spike: pty-automated TTY ceremony,
  WebAuthn primary, ADR-0016); V2P0-10 DONE (O2 matrix:
  same-user agent reaches all secrets, verdict filed);
  V2P0-11 DONE (Neon PG18 compat v55 + ADR-0012 covers
  manifest); V2P0-12 DONE (no-invoke HARD GATE GREEN).
  All agent items complete; owner V2P0-13/V2P0-14 gate
  the Phase 0 exit.
- 2026-12-06: prompt3 (domain-agnostic principle) DONE per
  approved prompt3_plan.md: ADR-0017, AGENTS.md invariant,
  README + lifecycle links, MCP Policies clause (7/7
  harness + mcp green), both skills + meta-skill rule
  (lint green), domain audit (zero VIOLATIONs),
  roadmap-amendment-01 (Mom n Pop A–D north star).
  V2P0-14 corpus v2 APPROVED by owner. V2P0-13 (owner MCP
  config) is the sole remaining Phase 0 gate. Changes
  left UNCOMMITTED per prompt §8 (no-commit rule).
- 2026-12-06: P1 agent items V2P1-01–V2P1-09 DONE with
  evidence (workspace/intent/plan/approvals+WebAuthn/
  state/skills/budgets/promotion-dry-run/red-team);
  V2P1-10 owner-pending. P2 agent items V2P2-01–
  V2P2-07 DONE with evidence (admit/derived/Verify/
  register/validate+docker-sandbox/template+SDK/
  golden); V2P2-08 owner-pending. Full gate 1031/0.
  P2 boundary report filed (p2-boundary-v1.md):
  agent-complete, owner-gated. V2P3-01A Mom n Pop
  Class A demo DONE (mom 2/2 + golden 4/4 +
  validate 4/4; p3-momA-v1.log). V2P3-01
  investigated: v3-Job→DoEffect shim over frozen
  K5/K6/K8, single-effect-site scope (multi-site
  step journaling deferred to SG-1), Miniapp-side
  runtime via the miniapp-kernel require+replace
  precedent. Next: implement V2P3-01.
- 2026-12-07: prompt2 GO (AP1 to completion, 6 decisions
  delegated); AP1-0/AP1-A re-verified green (runtime:test:db,
  mompop:host:test, sdk:test); AP1 boxes mapped to V2P2-07/
  V2P3-01/Phase 6/V2P4-05 (no second tracker); B1-GATE
  recorded (ap1-b1gate-v1.log); ids→runtime/internal move next.
- 2026-12-07: ids→runtime/internal/ids correction DONE (pure
  move, all suites + drift + offline proof re-green;
  ap1-idscorr-v1.log). No external consumers existed.
- 2026-12-07: D1/D5 DECIDED under prompt2 delegation (values
  ratified as proposed; explicit PolicyVersion rule;
  ap1-d1d5-v1.md). B1 authorization investigation next.
- 2026-12-07: AP1-B1 DONE (fx driver + execb host + River E2E
  exactly-once; 36 new tests green incl. -race); D6 DECIDED
  (ADR-0021: authz-tx linearization, no frozen touch);
  test-db.sh hardened (-p 1 + migrate lock). SG-1 next.
- 2026-12-07: SG-1 design DECIDED (D2; ADR-0018: marker-first
  ClaimStep, K6 stays sole claim/fencing authority).
- 2026-12-07: AP1-B DONE (B-01 markers/Load/Tx/kill-restart,
  ap1-bmark; B-02 occurrence-dominated triggers, §20.7
  version hold, mom B slice + class-b template, ap1-bfull).
  Full runtime battery + sdk/admit/server-drift/policy/mom/
  golden/offline/contracts ALL green incl. -race. SG-1
  confirmation checkbox stays OPEN per its own condition
  (needs ap1-cfull). AP1-C next.
- 2026-12-07: AP1-C DONE (C-01 source/driver ap1-csrc; C-02
  re-entry/triggers ap1-cfull; 20 new tests incl. real
  kill-restart, tenant isolation, engine gate, CLI contract
  proof). SG-1 FULLY CLOSED (ADR-0018 checkbox checked).
  OD-1/OD-2 decision next (genuine gate before AP1-D).
- 2026-12-07: OD-1/OD-2 DECIDED under prompt2 delegation
  (D3/D4; evidence re-verified against t1/durable + v3 text,
  no draft claim taken on word). OD-1 = verified-straight-
  line translation + replay cursors (ADR-0019; §8 form
  preserved, subset + vacation register explicit; draft
  corrected on edges/vacations). OD-2 = split-commit,
  intent-not-letter, R2 reading, hard labeling rule
  (ADR-0020). Owner may amend (reopens D proofs). AP1-D
  implementation UNBLOCKED.
- 2026-12-07: AP1-D-01 DONE (ap1-dhost: sdk Run/Wait/Sleep/
  cursors, flowtranslate + studio flow CLI, Flow host,
  divergence/version taxonomy, FlowWorker + T1 fenced
  composition, §20.4 kill battery (7), §20.5 coverage).
  Full battery + neighbors green. D-02 (Tx windows) next.
- 2026-12-07: AP1-D-02 DONE (ap1-dtx; proof-only slice, zero
  implementation delta — all six OD-2 windows green:
  row-lock between-tx kill, terminate ambiguity, fence-loss
  adoption, RTD6 wait recovery; labeling audit clean).
  D-03 (signals) next.
- 2026-12-07: AP1-D-03 DONE (ap1-dsig; delivery engine +
  §10.8 matrix + §20.2 race (locking-read load-bearing) +
  crash-Deliver kill + approval E2E over real Start; D3
  reject-and-reshow decided; translator/admit deltas +
  vendors synced). Full battery + neighbors green.
  D-04 (D triggers + routing) next.
- 2026-12-07: AP1-D-04 DONE (ap1-dtrig; multi-version
  registry + facade protocol version + AdoptVersion
  (attested) + def-fp enforcement + expiry wakes
  (sweep+hook) + sweep worker + queue topology (fenced D
  vs unfenced ops) + live-state resume uniqueness + D
  triggers + HMAC callbacks; §20.7(D) proven). Full
  battery + neighbors green. AP1-OP next.
- 2026-12-07: AP1-OP DONE (ap1-op: T-150 seven actions in
  runtime/operator (hostless, same authorities) + studio-op
  CLI + Taskfile op:* tasks; §20.9 operator legs green;
  evidence gates refuse all negatives; D-OP0 placement
  (boundary-forced runtime) + D-OP1 shapes-only outputs).
  Full battery + neighbors green. AP1-ACC next.
- 2026-12-07: AP1-ACC DONE (ap1-acc: §20.1–20.13 map
  all-PASS (branch vacation + RLS deferral noted); A01–A17
  v3 legs (runtime PASS, product NOT RUN with owners);
  T-210 checklist held; readiness declared with R-ACC1–10;
  kernel/T1 frozen suites green (live NOT RUN, owner gate)).
  AP1 COMPLETE — no structural blockers remain.
- 2026-12-07: AP1 COMPLETE/WITHDRAWN (prompt7 P0):
  ap1-adversarial-v1.md (read-only input) invalidated the
  acceptance declaration (F-01..F-05 Critical/Major + M-01..M-18).
  Baseline: vision-v2.2 @ b978ead82fc78731ca14bdf9cdbe706bf1506e81,
  290 dirty entries preserved, no commits. R-ACC3 EXPANDED
  (pending remediation evidence): grant plane is currently
  tenant-free (F-01) and release migration ownership is absent
  (F-05) — grants must NOT be described as tenant-filtered until
  F-01 lands. KEYLESS-RESIDUAL REGISTERED (close on F-02 proof).
  M-11 desync fixed (D box checked + remediation note; B text
  corrected). Remediation items P7-REM-* registered above.
- 2026-12-07: P7-REM-F01 COMPLETE (ap1-remediation-f01.log):
  grant identity is (tenant, subject, object, operation),
  tenant from trusted context only, fail-closed; battery 7/7,
  B1 re-proof 9/9, suite -race green, mom green. The P0
  "NOT tenant-filtered" caveat is lifted for the grant plane
  itself; RLS/database-roles half stays open under OQ-3.
- 2026-12-07: P7-REM-F02 COMPLETE (ap1-remediation-f02.log):
  keyless re-call gated on NotApplied/safety evidence across
  retry/adopt/restore/retention; battery 8/8 red-then-green
  incl. real kill leg (applied==1); recordedResponse stale-
  resolve bug fixed driver-side (kernel frozen); M-04 closed.
  KEYLESS-RESIDUAL CLOSED.
- 2026-12-07: P7-REM-F03 COMPLETE (ap1-remediation-f03.log):
  engine-held subject FOR SHARE (binder-declared coordinates)
  + immutable accept record + marked applying-Tx with in-tx
  revalidation + forced-mark admission; non-locking race
  proven linearizable, apply-void terminal with evidence;
  SSI candidate explicitly rejected (pinned atomicity); M-08
  closed via corrected-record (migration immutable).
- 2026-12-07: P7-REM-F04 COMPLETE (ap1-remediation-f04.log):
  wireschema derivation + compat rule; input shapes at Start
  with worker pre-decode holds; marker result shapes with
  replay holds; journal response envelopes with replay holds
  (legacy grandfathered); static type prints + ContractDiff
  breaking/backstop; records dropped by no-decode-point
  analysis; re-recorded 6 fixtures + 2 miniapps; M-13 area
  classified; SDK re-vendored.
- 2026-12-07: P7-REM-F05 COMPLETE (ap1-remediation-f05.log
  F-05b appendix): mom verify-only (MigrateTestDB purged
  from main paths; tests use the real migrator), drift gate
  wired (`task runtime:migrate:*` + CI hermetic line),
  three false claims withdrawn/corrected with pointers,
  stale/drift refusal legs green; manifest at 14 entries.
- 2026-12-07: P7-REM-M SUBSTANTIALLY COMPLETE
  (ap1-remediation-minor.log): all M-items verified
  firsthand (consolidated 14/14 legs -race green;
  M-13 comment corrected to audited closure; M-15 flowsMu
  red-then-green with genuine race trace; M-18 reverse leg
  red-then-green + real leftover removed; v3 digest
  re-verified; policy gate green). Box stays open for M-14
  final CI validation + M-11 final sync at reassessment.
- 2026-12-07: P7-REM-ACC reconciliation (ap1-remediation-reconcile.log):
  R-ACC1 amended (no miniapp-row bound, River 24h, O(held));
  R-ACC3 rewritten (F-01 lifted, zero runtime RLS, no prod
  role, superuser tests — owner-terminal); OQ-1/2/3/5/6
  resolved (OQ-2 proven by mid-flight adoption test; OQ-6
  CLI proof re-executed MATCH→MISMATCH; LiveRace mirrors
  re-scoped to tenant); OQ-4 CONVERTED to minor defect and
  FIXED (nanosecond occurrence mint; 57→29 loss proven
  then closed); attack-claim audit clean (product legs
  stay NOT RUN with owners). Re-verification next.
- 2026-12-07: P7-REM-M COMPLETE (M-14 appendix in
  ap1-remediation-reassess.log): sdk:offline added + fmt
  leg fixed, CI nested-db job (runtime:test:db +
  mompop:host:test, self-provisioned disposable PG),
  release needs nested-db, ci-parity 15/15 PASS; M-03
  overcorrection found by the full gate and fixed
  (ErrNoEffect → seq 1; real failures still hold).
- 2026-12-07: P7-REM-ACC COMPLETE + AP1 COMPLETE
  RESTORED (ap1-remediation-reassess.log): full gates
  green (runtime:test:db 8/8 -race, sdk+offline, mom
  host, admit/server/deploy/cmd/policy, kernel/T1
  hermetic zero-FAIL, policy:check, ci-parity 15/15),
  §20.6 CLI proof re-executed, v3 digest + frozen
  boundaries intact, owner-terminal gates retained.
  Standing futures: R-ACC1 drain/migrate, one real
  Actions run of nested-db.
- 2026-12-07: NF-03 fast-follow COMPLETE
  (ap1-nf03-fast-follow.log, verdict PASS): reciprocal
  forced-mark check in BindFlow + single-flowsMu atomic
  bind sections (BindApproval/BindSignal) + RLock worker
  signal lookups; 7/7 battery red-then-green (-race),
  F-03 both orderings green, full runtime:test:db 8/8,
  policy green, v3 digest + kernel/t1 intact. Pre-existing
  worktree preserved (313 entries, no stash/clean).
  NF-01/02/04 untouched. AP1 GitHub publication audit next
  (separate step; no commits yet).
- 2026-12-07: AP1 PUBLISHED (ap1-publication-audit-v1.log):
  commit aa439e8 → origin/vision-v2.2 (346 files, file-by-file
  triage, isolated-worktree gates all green). Held out intact:
  mcp/orch/skills/store tracks, server surface (needs MCP2
  types — lands with that track), governance bundle, binaries.
  Audit fixed pre-push: drift gate → admit/, tech-boundary
  redactions, wireschema vet split, canary literal split.
  Worktree retains 215 excluded entries, verified intact.
- 2026-12-07: Sprint execution authorized (owner GO on
  prompt79 R2 plan). W0 converging held-out Phases 0–2
  in slices; NSP-* tracker section opened above.
- 2026-12-07: W0 DONE + pushed (bf3ea09/5 slices →
  15ddb2c on origin/vision-v2.2; 8/8 battery green).
  Fixes inside: dup validate_run row, v3loop helpers
  restored verbatim, drift gate deduped to admit/,
  momnpop A+B rework + A-only negative, manifest A
  binding, binaries removed + ignored. Carried to W1:
  typed service-error propagation, CompleteApproval
  AST fence. NOTE: remote housekeeping observed
  (vision-v2.2 recreated by this push; main moved;
  closeout/testing branches gone) — owner-side,
  untouched.
- 2026-12-07: W1 DONE (4 handlers registered 37/37;
  central protected gate; typed ServiceError bridge;
  server AuditEvents project-scoped read; mcp/server/
  cmd suites green). Fixed in passing: BudgetStatus
  tenant predicate (order-dependent cross-tenant read
  under superuser RLS bypass — root-caused via
  bisect). Carried: bare-id EXISTS oracles + RLS
  posture review → W5 audit.
- 2026-12-07: W2 DONE + pushed (002327c; setup --install
  + doctor --toolkit + manifest; 8 tests + cmd suite +
  policy green). W3 DONE + pushed (533576b; advisory
  CLI + skew refusal + parity test; cmd/server green).
  Deviation (honest): skew refusal lives in
  validate-local, not code_register — no version fields
  ride submissions, so a register-side refusal needs a
  contract minor (deferred with trigger, needs ADR).
- 2026-12-07: W4 DONE + pushed (ba7b3be; 000062 trigger
  chain + SQL verify + wrapper + 9 DB tests; store/
  server suites + policy green). W5 DONE + pushed
  (c9c2feb; B1/F audit table in plan §13 with zero
  surviving knobs; 9 RLS predicates + regression;
  suites green).
- 2026-12-07: W6 DONE + pushed (de48882; hardened docker
  sandbox: --memory=2g/--cpus=2/--pids-limit=256,
  GOPROXY=off + explicit GOSUMDB, observed image digest
  bound to run evidence as sandbox.spec; 7 tests incl.
  live-detector exfil control + 20s kill proof;
  server/cmd suites + policy green; Sprite stub
  retained, restore UNPROVEN).
- 2026-12-07: R2a pushed (0154ba0; OpenAPI-grounded:
  name non-unique, secrets wire pins, freshness
  binding). W15 DONE + pushed (21360e7; adapter +
  reconcile + fake + probe + fences; OD-5 run ready,
  execution owner-side). W7 DONE + pushed (ba449df;
  creds injector + refusal battery + admission
  clause; OD-2 open).
- 2026-12-07: W8 DONE + pushed (a9cdc0d; gh adapter +
  merge checks + 24-test battery; DigestTree shared
  primitive + register refactor proven equivalent).
  NOTE: plain `go test` SKIPS all testdb suites (no
  binding) — gates must run via task dev:test* (the
  W6 8-check change is retro-proven by this gate).
- 2026-12-07: W9 DONE + pushed (0d53a8c; promotion
  operator + 13-test battery + Docker rehearsal;
  000063 ledger; Neon T2 skip-honest). FINDING (pre-
  existing, proven on untouched base f52c58f):
  TestAuditChainConcurrentAppends fails — W4 chains
  in commit order but verifies in BIGSERIAL id
  order (higher id can chain before lower commits).
  Fix direction: verify must follow prev_hash links.
  Left for W4-followup (out of W9 scope).
- 2026-12-07: W6-followup DONE + pushed (6e86821;
  offline-vendor model + 5 proofs + vendor-in-digest;
  server+admit 318/0/0, pr 24/0/0, policy green).
  W6 fetch gate CLOSED (proxy horn rejected with
  reason); restore UNPROVEN retained.
- 2026-12-07: W4-followup + writer fix + test-gate
  DONE + pushed (8d07c8b; 000064 link verifier + 000065
  lock-ordered head + 31-test corpus 5× green + G2/G5/
  G6; full store 108/0/4 honest-T2; server+cmd 523/0/7
  honest-T2; policy green). STRUCTURAL FINDING: writer
  forked (review induction invalid — alloc order ≠
  commit order); trigger fix owner-authorized on
  repro evidence. F5 skipped (owner condition); G3/G4
  pending owner fork decision; W4 proof-BLOCKED clears
  on owner evidence-linkage (see w4-followup-evidence-
  v1.md). 000062-on-Neon UNVERIFIED (no binding).
- 2026-12-07: G3B+G4 DONE + pushed (8426440; exact skip
  allowlist 436+3 + wrapper + release split hermetic/db;
  CI wired, parity green; W4 bundles published for
  linkage). My W6 noinvoke regression fixed (pinned
  resolveImageID); SOS Fatal→Skip; 3 testdb probes
  local-gate-only. Peer fence break (devseedui dbenv
  import) reported, untouched. Actions still dark.
- 2026-12-08: Prompt12 closeout DONE + pushed (4eb1469;
  clean-checkout hermetic 12/12 + parity green + DB lane
  1151/0/22 honest skips; W4 linkage accepted + recorded;
  G3B/G4 reconciled; owner register: OD-2/OD-5 open, Neon
  000062 UNVERIFIED, W9 continuity open, W10 closed,
  hosted CI NOT RUN). Dirty-tree hermetic red is peer's
  in-flight intake work (unclassified skips caught live —
  gate working as designed); peer files untouched.
