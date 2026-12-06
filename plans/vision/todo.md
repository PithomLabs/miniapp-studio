# TODO — Miniapp Studio v2.2 implementation (canonical live tracker)

Plan: `plan2.md` (APPROVED 2026-12-06 — execution source of
truth; supersedes `plan.md` v1, retained untouched). Work-item
IDs match plan2.md §16. Evidence lands under
`plans/evidence/vision/`. No box checks without on-disk evidence.
Execution branch: `vision-v2.2` (cut from `origin/main` @ v0.1.0
merge; owner dirty/untracked files preserved untouched).

## Phase 0 — Baseline, contracts, risk spikes. Verdict: NOT RUN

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
  pinned; lint green v2 + v1 + 3 mutations caught; final
  semantic APPROVAL awaits owner V2P0-14 on v2; filed
  p0-corpus-v2.log + p0-corpus-review-v2.md)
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
- [ ] [owner] V2P0-14 review V2P0-08 corpus (intent text,
  expected IR/class/permissions/scenarios); record approval or
  required changes — proven by review record (v1: CHANGES
  REQUIRED recorded; v2 candidate ready at
  testdata/golden-intent/corpus-v2.json with record
  p0-corpus-review-v2.md PENDING)

## Phase 1 — Intent, plan, state, approvals. Verdict: NOT RUN

- [ ] [agent] V2P1-01 workspace registration + binding —
  proven by registration + path-escape refusal tests
- [ ] [agent] V2P1-02 `intent.submit` + Contract freeze/hash —
  proven by round-trip + digest test run
- [ ] [agent] V2P1-03 `plan.submit` + Studio `plan.summary` —
  proven by validation + summary-derivation tests
- [ ] [agent] V2P1-04 approval tools + human surface (O1
  verdict) + digest binding + invalidation — proven by
  approval flow test run
- [ ] [agent] V2P1-05 expanded `project.state` + resume
  semantics — proven by new-session resume test
- [ ] [agent] V2P1-06 six intent/plan/repo skills via
  governance — proven by PRs + lint + activation records
- [ ] [agent] V2P1-07 unified budget API — proven by
  pre-check/breach tests
- [ ] [agent] V2P1-08 promotion dry-run prototype, zero
  cutover — proven by isolated-branch dry-run log
- [ ] [agent] V2P1-09 approval red-team battery v1 (four
  attacks) — proven by battery log, all four fail-closed
- [ ] [owner] V2P1-10 review V2P1-06 skill PRs (procedure,
  permissions, stop rules); approve or request changes —
  proven by review record

## Phase 2 — Framework, snapshots, validators, Class A. Verdict: NOT RUN

- [ ] [agent] V2P2-01 `admit/` to v3 §3.3 scope + per-rule
  mutation negatives — proven by mutation log
- [ ] [agent] V2P2-02 derived-contract comparison — proven by
  match/mismatch fixture run
- [ ] [agent] V2P2-03 `Verify` authority + snapshot-bound
  runner + real-PG conformance subset — proven by
  conformance run on Docker PG18
- [ ] [agent] V2P2-04 `code.register` (manifest/snapshot/
  digest) — proven by registration + tamper-refusal tests
- [ ] [agent] V2P2-05 `validate.run/details` + sandbox/Sprite
  placement — proven by validation run log
- [ ] [agent] V2P2-06 Class A template + SDK + six Phase 2
  skills via governance — proven by PRs + lint + activation
- [ ] [agent] V2P2-07 Class A golden proof (summarizer) —
  proven by end-to-end golden transcript
- [ ] [owner] V2P2-08 review V2P2-06 skill PRs; approve or
  request changes — proven by review record

## Phase 3 — Class B, PR, promotion, deploy. Verdict: NOT RUN

- [ ] [agent] V2P3-01 Class B job + template + crash-recovery
  proofs — proven by kill-restart + no-dupe log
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
  OD-2 ADRs + proofs) — NOT RUN
- [ ] [agent] Phase 7 maintenance + optional hosted (entry:
  proven need + fencing proof) — NOT RUN
- [ ] [agent] Phase 8 Companion/endpoints/ecosystem (entry:
  per-item proof gates) — NOT RUN

## Closeout. Verdict: NOT RUN

- [ ] [agent] Retire planning track state; link final
  evidence index — proven by index file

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
