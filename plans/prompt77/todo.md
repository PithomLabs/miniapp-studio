# Prompt77 todo — live checklist

Single live tracker per `plans/prompt77/todo_plan.md`. A box checks
only when its evidence pointer exists on disk.
Baseline history: P0–P6 were PLAN-ONLY against `main` @
`9278e64` (no code/fixes/commits/tags/deploys). E/R/S/P7
tracks executed against the dirty tree; C1–C7 published
them as `testing-overhaul-p7` @ `fb9bbb6` (PR #3 draft).
V-track (prompt8) baseline: `release-v0.1.0-closeout` off
`fb9bbb6` — see the V0-track scope section below.

## P0 Baseline inventory. Verdict: COMPLETE

- [x] [agent] Record git baseline (HEAD, branch, worktree
  inventory) — proven by header of
  `plans/evidence/v0-plan/baseline-v1.log`
- [x] [agent] Inventory T1 12+7 catalogue existence/status matrix
  (paths or MISSING per package; resolve `policy/` + `minirun` +
  `identity` homonyms against in-tree owners) — proven by
  `plans/evidence/v0-plan/t1-matrix-v1.log`
- [x] [agent] Reconcile Mom-n-Pop locations (`miniapps/mom_n_pop`
  vs out-of-repo `mom_pop_miniapp`) with recency/completeness
  evidence; agent recommends authoritative copy, owner ratifies
  at closeout — proven by
  `plans/evidence/v0-plan/momnpop-v1.log`
- [x] [agent] Inventory Taskfiles, CI, gates, migrations,
  conformance suites (exact commands, no invention) — proven by
  `plans/evidence/v0-plan/gates-v1.log`
- [x] [agent] Carry prompt76 closeout (adv_review2 residual,
  decision1 RT/RTD state, TB8 live legs) + extract patterns_plan2
  authority (LOCKED T1, §9, Twelve-Factor) — proven by
  `plans/evidence/v0-plan/carryover-v1.log`

## P1 T1 core assessment. Verdict: COMPLETE

- [x] [agent] Per-package contract/status/conformance/tests/docs
  for the 12 core packages (narrow contracts only; no `health`/
  `ministd`) — proven by
  `plans/evidence/v0-plan/t1-core-v1.log`
- [x] [agent] Versioning + module-fragmentation recommendation
  grounded in repo structure — recorded in the §P1 log above
  (`t1/` home + own go.mod mirroring kernel replace precedent)

## P2 Capability decisions. Verdict: COMPLETE

- [x] [agent] Inclusion/deferment ruling per capability package
  against Golden Path needs (AI-disabled proof required) —
  proven by `plans/evidence/v0-plan/caps-v1.log` (include webauth/
  approvals-build + river/durable-relocate; defer aillib/toolbound/
  blobkit)

## P3 Golden Path reference plan. Verdict: COMPLETE

- [x] [agent] A–D demo architecture + minimum user journey
  (screens, operations, states, acceptance tests; UI stays in
  the example Miniapp) — proven by
  `plans/evidence/v0-plan/golden-v1.log`
- [x] [agent] Independence-test criteria (standalone build, owned
  config/state, no Studio runtime dependency, provider-adapter
  replaceability) — recorded in the §P3 log above (+3 alignment
  items incl. estimator-Docker-vs-Neon ruling)

## P4 Control plane + release boundary. Verdict: COMPLETE

- [x] [agent] Studio lifecycle stage gaps (requirements →
  handoff) with acceptance criteria per stage — proven by
  `plans/evidence/v0-plan/studio-v1.log`
- [x] [agent] v0.1.0 scope line: must-complete vs pipeline, gates
  matrix, freeze + maintenance rules — proven by
  `plans/evidence/v0-plan/release-v1.log`

## P5 Hardening + backlog + residuals. Verdict: COMPLETE

- [x] [agent] Tightening scope from actual findings (quality /
  reliability / security / build axes; no cosmetic refactors) —
  proven by `plans/evidence/v0-plan/harden-v1.log` (gofmt+vet
  clean; H1–H6 scoped)
- [x] [agent] Future-work pipeline (unique IDs, severity,
  promotion criteria) + residual verification (F1/G-01,
  adv_review2 MINOR, prior findings: fixed/documented/accepted/
  blocking) — proven by `plans/evidence/v0-plan/backlog-v1.log`
  (13 FW items; adv MINOR still open → v0.1.0 docs gate)

## P6 Canonical plan + review prompt. Verdict: COMPLETE

- [x] [agent] Assemble `plans/prompt77/v0-1-plan-v1.md` (§10
  17-section structure; dependency-ordered phases; concrete
  work units; go/no-go checklist) — file on disk is the proof
- [x] [agent] Write `plans/prompt77/prompt_adv.md` per
  AGENTS_TODO.md §6 (hostile reviewer, exact scope,
  load-bearing attack checklist, APPROVE / NEEDS-REWORK /
  REJECT) — file on disk is the proof

## Closeout

- [x] [agent] Completion report (plan path, baseline, scope
  decisions, blockers, deferred categories, code-untouched
  confirmation) — `v0-1-plan-v1.md` §Completion report section
  (in-file, per mandate §12)
- [x] [owner] Ratify the canonical plan (review gate; covers the
  Mom-n-Pop authority recommendation). No command — reply with
  APPROVED / amendments. → APPROVED 2026-12-04; Copy-B import
  ratified; implementation GO (this file's P0–P6 stay green as
  the planning record; execution tracked below).

## E1 Foundation execution. Verdict: COMPLETE

- [x] [agent] WU-T1HOME: t1/ scaffold + go.mod + gates —
  proven by `plans/evidence/v0-impl/t1home-v1.log`
  (build + policy:check + empty-suite green)
- [x] [agent] Copy-B import into `miniapps/mom_n_pop/` (+
  keep in-repo plans/; freeze external path as provenance) —
  proven by `plans/evidence/v0-impl/copyb-v1.log`
- [x] [agent] WU-T1PKG observe/identity/config (+red-green
  each) — proven by `plans/evidence/v0-impl/t1a-v1.log`
  (16 tests; OTel v1.48.0 pinned; endpoint-gate note incl.)
- [x] [agent] WU-T1MINIRUN-DOC mapping doc — `t1/MINIRUN.md`
  on disk (callable surface via `go doc`, frozen restatement)

## E2 Mechanics execution. Verdict: COMPLETE

- [x] [agent] WU-T1PKG lifecycle/resilience/providerkit/
  httpbound/runlib/policy/evidence/evalkit — proven by
  `plans/evidence/v0-impl/t1b-v1.log` (34 tests, red-green
  each, -race)
- [x] [agent] WU-RIVER-MOVE + WU-DURABLE-MOVE (git mv,
  decouple, classbind+boundary+fixtures rewire, conformance
  re-green) — proven by `plans/evidence/v0-impl/t1move-v1.log`
  (admit == 7 pre-existing baseline; live re-proof = owner
  follow-up; FW-POL1 observation recorded)

## E3 Capabilities execution. Verdict: COMPLETE

- [x] [agent] WU-WEBAUTH + WU-APPROVALS (app-local,
  boundary conformance) — proven by
  `plans/evidence/v0-impl/caps-v1.log` (11 tests red-green,
  -race; t1 suite 15 ok)

## E4 Golden Path execution. Verdict: COMPLETE

- [x] [agent] WU-GOLDEN-A/B/C/D slices (AI-disabled legs
  green) — proven by `plans/evidence/v0-impl/golden-v1.log`
  (6 pkgs ok -race; slice D = approval/ 9 tests: park/decide,
  exactly-once issuance, denial w/o send, tenant isolation,
  bounded failure, cross-runtime recovery, double-decide
  refused, journal evidence, cancel + late-decide refused)
- [x] [agent] WU-GOLDEN-UI1 lists (lead/Sink/Store List +
  memory fakes, red-green each) + persist extraction +
  inbox table (scratch-PG verified)
- [x] [agent] WU-GOLDEN-UI2 usecase pkg (canonical ops,
  hermetic tests) — inbox = PG pointers, verdicts live
- [x] [agent] WU-GOLDEN-UI3 server pkg (6 screens + login
  via webauth + webhook, httptest hermetic)
- [x] [agent] WU-GOLDEN-UI4a PG leads + PG contacts sink
  (000003/000004, slice conformance, scratch-PG verified)
- [x] [agent] WU-GOLDEN-UI4 CLI rewire (price/show/serve
  via usecase) + river worker + prod wiring (serve smoke
  on scratch; river live leg owner-terminal)
- [x] [agent] WU-GOLDEN-CONVERGE (4 adapter legs green:
  leads UI/webhook/direct, estimates CLI/UI, followup
  UI/River, approval UI/durable + receipts)
- [x] [agent] WU-GOLDEN-INDEP (6-criteria battery) — proven
  by `plans/evidence/v0-impl/golden2-v1.log` (10 pkgs -race;
  persist DB green on scratch PG16; indep:probe + Neon legs
  owner-terminal; memory-only approvals/evidence documented)

## E5 Studio + hardening execution. Verdict: COMPLETE

- [x] [agent] WU-STUDIO-CREEP (runtime-creep audit:
  CLEAN) + acceptance matrix doc (studio-matrix-v1.md)
- [x] [agent] WU-STUDIO-GAPS (8 reds fixed: admit
  closure-scope product fix + fixture drift; deploy
  manifest drift; handoff carried from E4)
- [x] [agent] WU-H1 dead-code audit (4 gated removals
  proven; keeps justified; root dep cleanup + inventory)
- [x] [agent] WU-H2 error-semantics pass (stage homes;
  audit-clean, no changes)
- [x] [agent] WU-H3 ctx-propagation audit (gateway ctx
  fix + 2 regression tests; rest justified)
- [x] [agent] WU-H4 new-code race/crash completion
  (t1 15/15 + estimator 10/10 -race; 2 crash tests added)
- [x] [agent] WU-H5 migration/bootstrap audit (2
  fresh-bootstrap fixes proven; rest sound; owner
  procedure recorded)
- [x] [agent] WU-H6 secret/PII sweep + redaction tests
  (TLS serve path, sim trim, UI hygiene test, T1 emit
  sweep clean) — proven by
  `plans/evidence/v0-impl/studio-v1.log`

## E6 Docs + gates + freeze execution. Verdict: COMPLETE

- [x] [agent] WU-DOCS (README currency, docs/v0.1 set:
  catalogue, Golden Path, boundary, ops, gates, notes;
  estimator README rewritten)
- [x] [agent] WU-GATES (umbrella 11/12 + transcripts, CI
  parity green, go/no-go pack, 10 gap fixes)
- [x] [agent] WU-FREEZE (catalogue lock 15/15,
  version.txt, release notes, maintenance rules;
  CONDITIONAL GO) — proven by
  `plans/evidence/v0-impl/close-v1.log`

## R-track scope (prompt3 remediation)

Mandate: `plans/prompt77/prompt3.md` (frozen); trigger:
`plans/prompt77/adv_review_v0.1.0.md` (CONDITIONAL GO
invalidated: 2 BLOCKER, 4 MAJOR, 4 MINOR). Sections below
extend THIS tracker per mandate §1 (no competing plan).
Evidence: `plans/evidence/v0-impl/rem-*-v1.log` (red-green
per unit) + per-finding §14 records. Frozen: K1–K8, D1,
Neon-only/verify-full, locked T1 catalogue (improve, never
expand), no w1pilot/ changes. Neon/loopback/CI legs are
owner-terminal with exact commands; nothing live is claimed
without transcripts.

## R0 Baseline + T1 audit. Verdict: COMPLETE

- [x] [agent] R0-BASE: verify HEAD/branch/worktree/
  uncommitted/untracked untouched; trace every review
  finding to file:line; confirm frozen authorities
  intact — proven by
  `plans/evidence/v0-impl/rem-r0-v1.log`
- [x] [agent] R0-T1AUDIT: audit 15 T1 packages × 12
  criteria (§9); emit fix list (cross-Miniapp
  justification) or KEEP rationale each — proven by
  `plans/evidence/v0-impl/rem-t1audit-v1.log`
  (8 fixes F-T1-1..8; 7 keeps)

## R1 B1 decision/signal atomicity. Verdict: COMPLETE (Neon legs via R3-NEON)

- [x] [agent] R1-STORE: PG approvals Store on Miniapp
  Neon DB (migration, T1 conformance vs Memory incl.
  Wait/expiry semantics) — proven by
  `plans/evidence/v0-impl/rem-b1-v1.log` (§Correction
  1–2; folded per §14 single-record rule)
- [x] [agent] R1-ATOMIC: shared-tx Decide+Signal;
  idempotent resend; conflicting-decide refused; 9
  failure-injection tests red-green (7 RED pre-fix) —
  proven by `plans/evidence/v0-impl/rem-b1-v1.log`
  (PG legs proven by R3-NEON below)

## R2 B2 UNKNOWN reconciliation. Verdict: COMPLETE (Neon legs via R3-NEON)

- [x] [agent] R2-CLASSIFY: outcome classification
  (definite-fail / confirmed / ambiguous) through
  frozen K5 APIs; no incompatibility found — proven by
  `plans/evidence/v0-impl/rem-b2-v1.log`
- [x] [agent] R2-RECONCILE: provider-aware reconcile
  path for issuance AND followup (unified Sender
  contract); safe held outcome; no blind resubmission;
  8+4 tests red-green (6 RED pre-fix) — proven by the
  §R2 log above
- [x] [agent] R2-CLAIMS: corrected exactly-once wording
  (logical vs provider) in code, tests, docs — proven
  by diff hunks cited in the §R2 log above
  (persistence legs proven by R3-NEON below)

## R3 M4 durable production state. Verdict: AGENT-COMPLETE (R3-NEON pending)

- [x] [agent] R3-ESTORE: PG evidence Store (K4/K8
  authority preserved; no parallel receipt system) +
  conformance — proven by
  `plans/evidence/v0-impl/rem-m4-v1.log` (folded per
  §14 single-record rule)
- [x] [agent] R3-WIRE: purged NewMemory approvals/
  evidence from prod paths; sessions dispositioned
  explicitly (keep-memory + rationale); migrations
  ordered/repeatable/fresh-safe — proven by
  `plans/evidence/v0-impl/rem-m4-v1.log`
- [x] [agent] R3-RECOVERY: genuine restart proofs
  written (fresh pools post-close); vacuous test
  deleted as superseded — proven by live tests +
  the §R3 log above (execution via R3-NEON)
- [ ] [owner] R3-NEON: run the full Miniapp Neon
  suite (covers R1+R2+R3 PG legs) —
  `ESTIMATOR_TEST_DATABASE_URL=<miniapp-neon-dsn>
  task mompop:test` then paste the transcript path;
  agent files PASS/FAIL per leg

## R4 M1 handoff independence. Verdict: AGENT-COMPLETE (R4-PROBE pending)

- [x] [agent] R4-VENDOR: vendored release artifact
  (provenance/licensing intact; dev ergonomics kept;
  no publication assumed) — proven by
  `plans/evidence/v0-impl/rem-m1-v1.log`
- [x] [agent] R4-EXPORT: export outside checkout;
  offline build + vet + 10/10 suite; vendor audit
  (studio excluded) — proven by the §R4 log above
- [ ] [owner] R4-PROBE: run the independence battery
  — `ESTIMATOR_DATABASE_URL=<miniapp-neon-dsn>
  task mompop:indep:probe` then paste the
  `indep-probe-*.json` path; agent files the verdict
  (no proven claim before artifacts exist)

## R5 M2 gate exit status. Verdict: COMPLETE

- [x] [agent] R5-EXIT: accumulate failures, nonzero
  exit on any red, per-gate output kept, skips
  accurate; 5-scenario harness regression + CI
  release job observes code — proven by
  `plans/evidence/v0-impl/rem-m2-v1.log`

## R6 M3 specbuild disposition. Verdict: COMPLETE

- [x] [agent] R6-BASELINE: clean-baseline vs current
  offender sets reproduced (dbenv identical; spec +1
  untracked); import-cause + legitimacy analysis —
  proven by `plans/evidence/v0-impl/rem-m3-v1.log`
- [x] [agent] R6-DISPOSE: §2-table supplement (plan v2
  immutable); 4 dbenv exclusions + symbol tests; 3
  spec Deferred entries; fixture regression both
  directions — proven by the §R6 log above

## R7 Minor findings. Verdict: COMPLETE

- [x] [agent] R7-m1: Miniapp-local approval policy
  (separation-of-duties default; role/tenant
  enforcement; fail closed) via T1 contracts; 5-path
  tests + Flow test + 3 suites prove SoD end-to-end —
  proven by `plans/evidence/v0-impl/rem-minors-v1.log`
- [x] [agent] R7-m2: doc corrections (gates.md, notes,
  golden-path limitations); final consistency in R10 —
  proven by diff hunks in the §R7 log
- [x] [agent] R7-m3: PTY-flake ROOT CAUSE fixed
  (echo-off-before-prompt, no serial fallback);
  deterministic static RED + PTY probe + prefix sim —
  proven by the §R7 log above
- [x] [agent] R7-m4: expiration contract DURABLE TTL
  (evidence-backed choice); expiry→cancel+receipt;
  ManualClock tests — proven by the §R7 log above

## R8 T1 residual fixes. Verdict: COMPLETE

- [x] [agent] R8-FIX: F-T1-6 boot config, F-T1-7
  observe wiring, F-T1-8 doc corrections (F-T1-1..5
  landed in R1/R2/R3); catalogue unchanged (lock
  script green) — proven by
  `plans/evidence/v0-impl/rem-t1fix-v1.log`
- [x] [agent] R8-CONF: full T1 suite + conformance +
  race green — `task t1:test` 15/15 in the §R8 log

## R9 Residual reconciliation. Verdict: COMPLETE

- [x] [agent] R9-DISPOSE: every R0 finding + residual
  re-traced to implementation; all CLOSED agent-side
  except owner-terminal live legs (evidence, not
  code) — proven by
  `plans/evidence/v0-impl/rem-resid-v1.log`

## R10 Verification + closeout. Verdict: COMPLETE (agent legs)

- [x] [agent] R10-GATES: fresh umbrella 12/12 green
  (exit 0) + catalogue lock + standalone export
  build — proven by
  `plans/evidence/v0-impl/rem-gates-v1.log`
- [x] [agent] R10-DOCS: release-notes (m3 supersede +
  remediation entry); gates.md Golden Path READMEs
  T1 contracts verified current — proof listed in
  the §R10 log + this tracker
- [x] [agent] R10-REPORT: CONDITIONAL GO — proven by
  `plans/evidence/v0-impl/rem-report-v1.md`
- [ ] [owner] R10-LIVE: remaining live legs only (as
  one set; commands in report): Neon integration,
  loopback probe if pending, T1/MCP live, CI
  dry-run, release migrations — transcripts pasted,
  agent files; no commit/tag/push/deploy here

## S0 Baseline + Docker readiness (prompt5). Verdict: COMPLETE

- [x] [agent] S0-BASE: HEAD 9278e64/main/161 dirty,
  no inherited DB env, Docker 29.5.2 + PG16/18
  images; version decision PG16+PG18 from repo
  contracts — proven by
  `plans/evidence/v0-impl/sb-s0-v1.log`
- [x] [agent] S0-PIN: River v0.51.2 Start =
  background + nil-on-started, Stop graceful;
  full lifecycle mapped incl. 3 gaps (nil-exit,
  no HTTP shutdown, Close path) — proven by
  `sb-s0-v1.log` §§semantics/map

## S1 SB1 serve lifecycle (BLOCKER). Verdict: COMPLETE

- [x] [agent] S1-RED: liveness + occupied-port tests
  failed vs old code with the exact SB1 symptom
  (early exit 0) — proven by
  `plans/evidence/v0-impl/sb-s1-v1.log` RED
- [x] [agent] S1-FIX: sync Start, bind-before-print,
  Serve/ServeTLS + Shutdown (new httpbound API),
  drain-on-both-exits — proven by diff hunks cited
  in the §S1 log
- [x] [agent] S1-GREEN: 7/7 serve tests + 8/8
  httpbound incl. -race — proven by the §S1 log
  GREEN transcript

## S2 SB2 probe JSON (MAJOR). Verdict: COMPLETE

- [x] [agent] S2-SWEEP: one `%q` site + check()
  interpolation; other matches ruled out;
  extraction byte-identical — proven by
  `plans/evidence/v0-impl/sb-s2-v1.log`
- [x] [agent] S2-RED: 3/3 parser tests failed vs
  real lib output (bare-ts parse errors) — proven
  by the §S2 log RED
- [x] [agent] S2-FIX: python3 encoder, derived
  counts, atomic publish, schema preserved — 4/4
  green — proven by the §S2 log GREEN + artifact

## S3 Docker Postgres suites. Verdict: COMPLETE

- [x] [agent] S3-UP: PG16.16 + PG18.7 disposables,
  fresh sb5_* DBs, targets verified via safe
  metadata, secrets never printed — proven by
  `plans/evidence/v0-impl/sb-docker-v1.log`
- [x] [agent] S3-SUITES: estimator 66/66 PASS zero
  skip on PG16+PG18; kernel pgstore -race green
  zero skip both; T1-live honestly skips (Neon-only
  by frozen contract → R3-NEON) — proven by the
  §S3 sections of the same log

## S4 Full local release + Docker-first gate. Verdict: COMPLETE

- [x] [agent] S4-GATES: umbrella 12/12 exit 0 (env
  proven DB-free); catalogue 15/15; export
  standalone 10/10; Docker probe 13/13 with
  parsing evidence — proven by
  `plans/evidence/v0-impl/sb-docker-v1.log` §S4
- [x] [agent] S4-GATE: PASS — Neon UNLOCKED; zero
  unexplained skips; no Neon touched — proven by
  the same log §verdict

## S5 Neon verification (locked until S4 PASS). Verdict: NOT RUN

- [ ] [owner] S5-NEON: existing approved sequence
  only (R3-NEON → R4-PROBE → R10-LIVE items above),
  exact current commands, test branch only,
  verify-full preserved, secrets never printed;
  transcripts pasted, agent files — no prod
  migration, deploy, commit, tag, or push

## S6 SB1/SB2 closeout. Verdict: COMPLETE

- [x] [agent] S6-REPORT: FIXED — LOCAL DOCKER GREEN;
  all 12 §9 items; review preserved + disposition
  here; release BLOCKED until S5 — proven by
  `plans/evidence/v0-impl/sb-fix-v1.md`
- [x] [agent] S6-NOREG: edits confined to 7 SB1/SB2
  paths; umbrella 12/12 re-run; prior evidence
  intact — proven by the §S6 report §noreg

## P7-0 Baseline + inventory (prompt7). Verdict: COMPLETE

- [x] [agent] P7-0-BASE: HEAD/branch/180 dirty, running
  leg captured untouched, Docker 29.5.2 + PG18-only,
  dev:test path/durations, 19-pkg DB split, 23-file
  timing inventory, task/policy map — proven by
  `plans/evidence/test-overhaul/p70-baseline-v1.log`

## P7-1 Test classification (prompt7). Verdict: COMPLETE

- [x] [agent] P7-1-MATRIX: 821 tests placed (T0 433 /
  T1 341 / T2 47) with helper-inheritance rule; 9-row
  guarantee matrix; falsifiable T2 justifications;
  UNPROVEN register; gaps/duplicates — proven by
  `plans/evidence/test-overhaul/p71-matrix-v1.md` + CSV

## P7-2 Docker-first execution (prompt7). Verdict: COMPLETE

- [x] [agent] P7-2-POLICY: typed-kind policy + constructor
  separation + RequireNeon at 4 prod gates + static
  confinement; 20+ negative tests; live Docker proof —
  proven by `plans/evidence/test-overhaul/p72-localgate-v1.log`
- [x] [agent] P7-2-TASKS: 5 tasks cut over; runner with
  proof record + endpoint guard + skip gate; full gate
  945/0/16 in 120s; 12 failures root-caused; gate-C
  proofs — proven by the §P7-2 log above

## P7-3 Template provisioning (prompt7). Verdict: COMPLETE

- [x] [agent] P7-3-TEMPLATE: real-migrator template +
  verifiable identity + tamper refusals + fresh-path pin;
  migrate-phase 18.3→7.4s (gate flat at ~120s, test-bound;
  confounder recorded) — proven by
  `plans/evidence/test-overhaul/p73-provision-v1.log`

## P7-4 Determinism + bounded ops (prompt7). Verdict: COMPLETE

- [x] [agent] P7-4-CLOCKS: 2 stub sleeps 5s→1s (rest
  investigated + preserved with reasons); catalog-first
  closure live; lanes mechanism (empty registry);
  SetVersion specified separately; 10x repetitions;
  full gate 956/0/16 — proven by
  `plans/evidence/test-overhaul/p74-determinism-v1.log`

## P7-5 Hosted proof (prompt7). Verdict: COMPLETE

- [x] [agent] P7-5-NEON: 9-test narrow suite + gap-fill
  proofs + preflight + proof gate + all refusal paths +
  UNPROVEN review + adversarial fixes + final Docker
  proof (958/0/19) — proven by
  `plans/evidence/test-overhaul/p75-hosted-v1.log`
- [x] [owner] P7-5-RUN: narrow suite 9/9 green on live
  Neon across 2 runs (client TLS 1.3 verified; proxy
  theory proven; no bypass) — transcripts
  neon-20261205T013546Z.log + pasted tails, filed in
  the §P7-5 log above

## P7-6 Verification + closeout (prompt7). Verdict: COMPLETE

- [x] [agent] P7-6-GATE: full gate 960/0/19 + race 959 +
  repetition + reaper/interrupt proofs + measurements +
  docs — proven by
  `plans/evidence/test-overhaul/p76-report-v1.md`
- [x] [agent] P7-6-ADV: 5 structural findings, all fixed
  in-stage with regression coverage — proven by §11 of
  the §P7-6 report above

## V0-track scope (prompt8 release closure)

Mandate: `plans/prompt77/prompt8.md` (frozen at execution;
untracked until the first closeout-branch commit, which
commits it with this tracker). Base: `testing-overhaul-p7`
@ `fb9bbb6` (origin-verified 2026-12-05; PR #3 OPEN draft
→ main; `main` @ `9278e64` untouched). Branch:
`release-v0.1.0-closeout` (created at GO off the verified
head; never main; never rewrite PR #3's 7 commits).
Evidence: `plans/evidence/v0.1-closeout/` (kernel hosted
re-runs continue `sb5-r10-kernel-vN.log` at v5+ via the
existing k18 script). Frozen per §3: K1–K8, T1 catalogue,
PG18, verify-full, Docker-first P7 architecture,
River/K5–K8/Class-D authorities. Verdict scope:
RELEASE-READY (awaiting explicit owner authorization) or
BLOCKED — no tag/release/deploy/promote (§2, §10, §12).

## V0 Closeout setup. Verdict: COMPLETE

- [x] [agent] V0-STATE: re-verify branch/HEAD/worktree/
  remotes/PR #3 state per §2; record actual heads or
  newer owner-approved head — proven by
  `plans/evidence/v0.1-closeout/v0-state-v1.log`
- [x] [agent] V0-BRANCH: create `release-v0.1.0-closeout`
  off the verified head; commit frozen mandate + this
  tracker as commit 0 — branch ref + hash in the §V0
  log above
- [x] [agent] V0-READ: read canonical tracker, R10
  activity/evidence, p76 report, SetVersion spec,
  T2 runbook + existing T2 evidence — reading list +
  open-obligation table in the §V0 log above

## VA Kernel hosted-timing (Workstream A). Verdict: AGENT-COMPLETE (VA-HOST pending)

- [x] [agent] VA-INV: reconstruct the 3 deterministic
  k18 failures (TestTickRedrivePostgres/renewal-keeps-
  alive, TestDoEffectFencesPostgres single-charge pair,
  TestBatchRedrivePostgres/concurrent-drivers) from
  sb5-r10-kernel-v1..v4; name the invariant behind
  each test; determine mechanism (orchestration vs
  product vs infra) — proven by
  `plans/evidence/v0.1-closeout/va-inv-v1.log`
- [x] [agent] VA-FIX: root-cause fix (barriers/cancel/
  arbitration, never timeout inflation, fake DB
  clocks, mocks, or weakened fencing/single-effect
  assertions); local proof: dev:check, dev:test,
  kernel tests, race, fresh-process reps — proven by
  `plans/evidence/v0.1-closeout/va-fix-v1.log`
- [ ] [owner] VA-HOST: hosted re-proof on the approved
  k18 binding — run `task kernel:test:db:neon`, paste
  the transcript path; agent files the verdict per
  §A.5 failure classes (product/orchestration/infra/
  bounded-wait/assertion)
- [ ] [agent] VA-FILE: repeatable-evidence decision
  (cold/warm measured, endpoint identity verified) —
  proven by `plans/evidence/v0.1-closeout/va-host-v1.log`

## VB SetVersion production fix (Workstream B). Verdict: COMPLETE

- [x] [agent] VB-INV: driver/tx semantics (BeginTx
  propagation, post-cancel connection fate, commit
  interruption, poisoned behavior, marker schema,
  concurrent callers); establish the soundness
  condition for absent-marker reads — proven by
  `plans/evidence/v0.1-closeout/vb-inv-v1.log`
- [x] [agent] VB-FIX: bounded commit incl. deadline,
  ambiguous-tx connection poison (never reuse),
  fresh-connection reconcile, committed / not-
  committed / UNKNOWN-only-when-justified, no blind
  retry, serialized concurrent callers; migration if
  needed (local-only, rollout order documented, never
  applied to production) — proven by diff hunks +
  `plans/evidence/v0.1-closeout/vb-fix-v1.log`
- [x] [agent] VB-ADV: §B.3 battery on real Docker PG18
  (proxy/blackhole fault injection for lost acks and
  transport cuts, never mocked errors; still-running-
  tx race; poisoned-reuse; deadline cleanup) —
  proven by `plans/evidence/v0.1-closeout/vb-adv-v1.log`
- [x] [agent] VB-PROOF: normal-commit unchanged, retry-
  after-non-commit, migration fresh+upgrade compat —
  proven by the §VB logs above; separately reviewable
  commit per §B.5

## VC MCP T2 + R10 closure (Workstream C). Verdict: BOTH LEGS GREEN hosted

- [x] [agent] VC-SCOPE: inventory T2 evidence
  (t2-tools-v3 25 PASS, t2-mcp-v1 4 PASS) and prove
  staleness vs closeout source (T1 extraction +
  gateway changes); establish exact T2 contract from
  task defs + runbook + R10 — proven by
  `plans/evidence/v0.1-closeout/vc-scope-v1.log`
- [x] [agent] VC-LOCAL: §C.2 prerequisites (dev:check,
  dev:test, MCP/race/gateway/integration, build+
  policy gates, local Docker PG18) — proven by
  `plans/evidence/v0.1-closeout/vc-local-v1.log`
- [ ] [owner] VC-T2: both live legs on approved
  bindings — run `task mcp:t2`, paste transcript
  paths; no substitute credentials/scopes, no
  weakened auth, no silent skips; agent files per-
  assertion results
  v5 (t2-tools leg, fingerprint 2c37eb6 — PRE-BUG-C-fix):
  RED by cumulative 30m0s package timeout, NOT an assertion
  failure: 24 subtests passed (88-191s EACH — full migration
  replays × trans-Pacific RTT), zero --- FAIL, mcp package
  green; the alarm fired 33s into TestAgentContentScrubbedOnRead
  with ~29.5min already spent. Same disease the H-track cured
  for kernel: owner-terminal → Neon RTT. Honest paths (need
  owner/architect GO, NOT agent-assumed): (a) run T2 on the iad
  runner (H5-GEN generalization — no assertion/timeout changes);
  (b) shard T2-tools with per-shard budgets (test-architecture
  change). Timeout inflation is NOT an option. NOTE: even green,
  v5's fingerprint predates the BUG-C fix — final VC proof must
  bind the release candidate. Proven by
  `plans/evidence/wu-mcp2/t2-tools-v5.log` (+ v4 stub).
  PATH-A HOSTED (per architect GO): v1 (fingerprint 1aee8b7) =
  placement proof, 25/25 in ~4min; v2 (fingerprint 7e11444,
  current candidate incl. BUG-C fix) = QUALIFYING: 25/25 pass
  (all names + per-test timings in-window), 0 fail/race/panic,
  exit 0, wall ~3.9min, cleanup verified. Unchanged argv (same 19
  pkgs, TestAgent, -timeout 30m — no inflation/sharding); tests +
  t2-run.sh byte-identical; harness = dispatch-t2/remote-run-t2
  + task mcp:t2:hosted. Proven by
  `plans/evidence/wu-mcp2/t2-tools-hosted-v1.log` (placement) +
  `t2-tools-hosted-v2.log` (qualifying). t2-mcp leg hosted v1
  (fingerprint c2bb9f7, current candidate incl. BUG-C fix):
  7/7 pass (TestLiveAgentCycle, TestLiveAgentTenantIsolation,
  TestLiveReadDelegation, TestLiveTenantIsolation +
  TestLiveBranchBindingDB, TestLiveSuspendScopeDocuments,
  TestLiveTLSVerifiedConnectionDB), 0 fail/race/panic, exit 0,
  wall ~3.7min, cleanup verified. Count grew 4→7 with the tree
  under identical argv (all 4 stale-scope names present). Proven
  by `plans/evidence/wu-mcp2/t2-mcp-hosted-v1.log`. VC-T2 CLOSED.
- [ ] [agent] VC-R10: close R10 tracker boxes from
  actual evidence only (history preserved; old
  timeouts never rewritten as passed; new proofs
  cited by fingerprint) — proven by
  `plans/evidence/v0.1-closeout/vc-r10-v1.log`

## V4 Integration + release verification. Verdict: NOT RUN

- [x] [agent] V4-FLAKES: reproduce + root-cause + fix
  the 2 publication flakes (gateway TestAdapterStatus
  TempDir race, cmd/gateway TestCheckAgentSpawnIdentity
  pipe race) — owner-confirmed in scope 2026-12-05;
  proven by `plans/evidence/v0.1-closeout/v4-flakes-v1.log`
- [x] [agent] V4-GATES: full §8 sequence on the exact
  candidate HEAD (dev:check, dev:test, race gates,
  release:gates, catalogue-lock, MCP T2, kernel
  hosted, SetVersion acceptance, CI parity + CI
  result on the pushed branch, migration compat,
  policy) with source-bound proofs; stale proofs
  re-run after every material change — proven by
  `plans/evidence/v0.1-closeout/v4-gates-v1.log`
  EXECUTED on candidate 1bad563: dev:check ✓, dev:test 961/0/19
  ✓, race gates ✓ (release:gates + pgstore/migratedb race),
  release:gates 12/12 ✓, catalogue-lock 15/15 ✓, MCP T2 hosted
  25/25+7/7 ✓, kernel hosted 53/53 ×3 ✓, SetVersion 27/27+race
  re-run ✓, CI parity ✓ + CI result UNPROVEN (Actions silent),
  migration compat ✓ (cross-substrate), policy ✓. Per-gate log
  filed as `plans/evidence/v0.1-closeout/v4-gates-v1.log`.
- [x] [agent] V4-ADV: one focused adversarial review
  (§9 standard: invariant → root cause → mechanism
  fix → regression + negative controls → real-
  substrate proof → reps → evidence); structural
  blockers fixed, no cosmetic loops — proven by
  `plans/evidence/v0.1-closeout/v4-adv-v1.log`
- [x] [agent] V4-LEDGER: §8 release ledger (9 rows,
  PASS/FAIL/UNPROVEN/UNRUN/BLOCKED/N-A only, no
  inferred passes) — table in final-report-v1.md §ledger
  FILED as `plans/evidence/v0.1-closeout/ledger-v1.md`
  (8 PASS + 1 UNPROVEN [CI result]; V5 embeds/links it into
  final-report-v1.md §ledger).

## V5 Branch, PR, final report. Verdict: NOT RUN

- [ ] [agent] V5-COMMITS: §11 separation (kernel,
  SetVersion+migrations, MCP T2, integration/docs;
  more if needed, each reviewable; per-commit tests
  + fmt/vet + source-bound evidence; no amend-over-
  red; PR #3's 7 commits byte-identical) — hashes in
  `plans/evidence/v0.1-closeout/v5-push-v1.log`
- [ ] [agent] V5-PUSH: push `release-v0.1.0-closeout`
  only (never main; no tags); on push-protection
  stop, report file+line, owner dismisses confirmed
  synthetic fixtures only — remote ref in the §V5
  log above
- [ ] [agent] V5-PR: draft PR closeout →
  testing-overhaul-p7 with ledger + evidence refs
  (mandate §10/§11 authorization, confirmed by plan
  GO); both PRs left unmerged — PR URL in the §V5
  log above
- [ ] [agent] V5-REPORT: `plans/evidence/v0.1-closeout/
  final-report-v1.md` (all 16 §12 items + verdict:
  RELEASE-READY awaiting authorization, or BLOCKED
  with exact evidence + remaining action) — file on
  disk is the proof

## V6 Closeout. Verdict: NOT RUN

- [ ] [agent] V6-FLIP: flip R10-LIVE + S5 boxes from
  prompt8 evidence (or record BLOCKED with runbook);
  close the V-track; activity log complete — this
  tracker is the proof
- [ ] [owner] V6-DECIDE: release authorization is
  OUT OF SCOPE for prompt8 (verdict only). No
  command — owner decides GO/N-GO separately after
  reading final-report-v1.md.

## H0-track scope (rpt_review: co-located hosted runner)

Mandate: `plans/prompt77/rpt_review.md` (architect review of rpt.md;
extends prompt8 scope per its §7 — no competing plan). Problem: the
46-test kernel Neon leg pays trans-Pacific RTT per sequential round
trip from this owner terminal (+08:00 → us-east-1), amplified to
~21m at v5-pace; 1.3–2.7x endpoint variance decides budgets. Fix:
accept 4-shard batching (done) + move execution to an ephemeral
same-region (iad) Fly Machine; keep the public command, assertions,
race cover, watchdogs, sequential rule, and evidence contract
unchanged. Evidence: `plans/evidence/v0.1-closeout/h-*-v1.log`.
H4-RUN fulfills the VA-HOST box (same command + stronger placement);
VC-T2 follows H5 per review §7.6 (existing box, not duplicated).
Frozen: K1–K8, T1 catalogue, PG18, verify-full, Docker-first P7,
Neon project/region (no move), no compute resize without H2
evidence, no timeout inflation, no weakened assertions.

## H0 Authorization + runner design. Verdict: COMPLETE

- [x] [owner] H0-AUTH: authorize (a) metered Fly spend for micro
  ephemeral runs (~30m/run + probes, shared-cpu-1x, per-second
  billing on the chosen org), (b) org/app selection (agent
  recommends org `personal` (owner override 2026-12-05: pithomlabs path hit
  account risk-flag; personal in good standing) + new app
  `studio-hosted-runner` (created, machine-host only, never deployed)), (c)
  DSN-via-ephemeral-machine-env design (script-read from the
  existing 0600 k18 file, never typed/pasted; redacted
  transcripts; destroyed on all paths — same ps-exposure class
  as existing scripts). No command — reply with the three
  decisions. Blocks all H-work touching Fly.
- [x] [agent] H0-APP: resolve/create the runner app (machine host
  only, never deployed); record org/app/region/pinned image +
  resolved digest — proven by
  `plans/evidence/v0.1-closeout/h0-app-v1.log`
- [x] [agent] H0-DESIGN: runner contract (fingerprint proof:
  clone + `git rev-parse HEAD` must equal the passed commit or
  fail pre-test; secret handling per H0-AUTH(c); exit-code
  propagation; destroy guarantees incl. failure/cancel paths:
  trap + `--rm` + destroy-by-recorded-ID fallback + orphan
  sweep; local-vs-remote dispatch behind the unchanged public
  command with a documented local fallback) + dry-run proof
  (trivial command: exit code, logs, destroy verified) —
  proven by `plans/evidence/v0.1-closeout/h0-design-v1.log`

## H1 Diagnosis validation. Verdict: COMPLETE

- [x] [agent] H1-REGION: record endpoint-region evidence
  (hostname us-east-1 + owner one-line dashboard confirm of the
  Neon project region; no Neon API keys handled agent-side) —
  proven by `plans/evidence/v0.1-closeout/h1-diag-v1.log`
- [x] [agent] H1-RTT: same warm reused-connection trivial query,
  N=20 sequential, owner terminal vs iad micro-runner (H0 probe
  mode); report median/p95 connect + query times both sides —
  proven by the §H1 log above (numbers decide the geography
  thesis; no code changes)

## H2 Neon metrics inspection. Verdict: NOT RUN

- [ ] [owner] H2-METRICS: dashboard-only (no CLI): open the Neon
  console → the k18 test branch/compute → window 2026-12-05
  09:11–09:21 UTC; record CU/CPU, RAM, active/idle connections,
  pooler waits, cache hit rate, query-perf table; paste back the
  filled table (or screenshots if export is unavailable)
- [ ] [agent] H2-RULE: apply the review §3 decision rule to the
  filed metrics (saturated → resize-for-test-period; pooler →
  pooling config; cache → working set; healthy → latency thesis
  stands; inconclusive → change nothing) — proven by
  `plans/evidence/v0.1-closeout/h2-metrics-v1.log`

## H3 Shard hardening. Verdict: COMPLETE

- [x] [agent] H3-GUARD: formally prove the guard exhaustive AND
  disjoint (46/46 match exactly one shard; demonstrate a planted
  omission + a planted duplicate both fail loud); confirm
  assertions/race/watchdogs byte-identical to the unsharded leg —
  proven by `plans/evidence/v0.1-closeout/h3-guard-v1.log`

## H4 Same-region hosted suite. Verdict: GREEN (v13)

- [x] [owner] H4-RUN: run `task kernel:test:db:neon` (now
  runner-dispatched; same bare command); expect ~8m healthy;
  paste the transcript path. Fulfills VA-HOST on green.
  v7 postmortem: dispatch.sh carried BOTH the stale H0 inline
  `fly machine run` AND the hr_run_job call with the same $NAME —
  first launch succeeded, second collided (already_exists), trap
  cleaned up (zero machines/secrets verified). Fix: stale block
  deleted; `task kernel:hosted:audit` (launch-audit.sh) regresses
  the single-launch invariant (11/11 green; pre-fix dispatch
  fails it). Honest gap: the H0 dry-run exercises lib.sh only,
  never dispatch.sh wiring — the real H4 re-run is the proof.
- [x] [agent] H4-FILE: v13 TALLY — S1 exit=0 11/11, S2 exit=0 4/4,
  S3 exit=0 2/2 (TestTickRedrivePostgres, TestDoEffectFencesPostgres),
  S4 exit=0 29/29 (incl. TestBatchRedrivePostgres); 46 pass, 0 fail,
  0 race, 0 panic; fingerprint 2330c78 (origin-verified + tally-format
  self-proof + EXPECTED_COMMIT gate); machine destroyed, secret removed
  (live-verified); zero FAIL lines — proven by
  `plans/evidence/v0-impl/sb5-r10-kernel-v13.log`

## H5 Repeatability + headroom. Verdict: NOT RUN

- [x] [owner] H5-BASE: repeat `task kernel:test:db:neon` twice
  more (3 total runs); paste both transcript paths. SUPERSEDED:
  agent-executed under VA-follow-up GO (owner-approved spend):
  v20/v21/v22 = 3 consecutive perf-2x greens, same fingerprint,
  sequential, cleanup verified each leg. DISCLOSURE (historical):
  H5a/H5b run one commit past H4's 2330c78 — the delta adds only
  per-shard `dur=` to the tally (H5-HEADROOM needs in-window
  timings); kernel/ is byte-identical (verified via diff at commit).
  H5a (v14) = RED: S1 11/11 dur=1041s, S2 4/4 dur=24s, S3 2/2
  dur=127s, S4 exit=1 27/29 — TestTickTimeoutPostgres/
  effects-keep-outcomes + ONE UNKNOWN suite (name scrolled out;
  excerpt caught the wrong side). §A.5: UNPROVEN-mechanism,
  hosted-only (local Docker PG18: focused x5 GREEN, full S4 x2
  GREEN, throttled-subset GREEN — same code, same -race).
  S1's 1041s = cold -race compile on shared-cpu-1x (outside the
  10m go-timeout, which covers the run phase only). Cleanup
  verified (zero machines/secrets). Harness now fixed (failure
  names+diagnostics print post-tally; per-poll timeout 60s guards
  the 45min ceiling) — next owner run is a DIAGNOSTIC re-run
  (H5a'), not H5b; repeatability counting restarts at green.
  H5a' (v15) = RED, SAME signature 2/2: S4 exit=1 27/29 —
  TestTickTimeoutPostgres (bounds.go:127: UNKNOWN effect read back
  ATTEMPTING v2, must stay quarantined) + TestItemSingleCharge-
  Postgres (winner charges = 0). §A.5: INFRA-suspected (150ms
  leases vs 1-shared-vCPU throttle starvation: S1 compile
  1041s→1205s proves extreme stolen-time; GOMAXPROCS=1 serializes
  all goroutines) with PRODUCT-NOT-EXCLUDED. Local repro
  exhausted (focused x5, S4 x2, throttled subset, GOMAXPROCS=1+
  burners — ALL GREEN, same code+race). Decisive experiment:
  ONE performance-2x run (2 dedicated CPUs kill both starvation
  and throttle lottery) — green proves sizing, red proves product
  race. AWAITING owner spend approval; size knob
  (HOSTED_RUNNER_VM/MEM) to be threaded zero-CLI on approval.
  v16 (perf-2x, agent-run under owner GO) = GREEN 46/46:
  S1 11/11 dur=42s, S2 4/4 dur=5s, S3 2/2 dur=112s, S4 29/29
  dur=46s; both v14/v15 failures green; wall ~5min (vs ~30min
  shared). §A.5 VERDICT: INFRA-SIZING-PROVEN — shared-cpu-1x
  throttle starvation, not a product race (S1 1041-1205s→42s is
  the mechanism made visible). Qualified size = performance-2x
  (dedicated cores kill the throttle lottery; shared-2x/4x deliberately
  untested — shared CPUs keep the nondeterminism poison). H5
  repeatability REBASED on perf-2x (mixed-size counting rejected):
  v16 = baseline #1; two more perf-2x runs = H5 close. Headroom
  (v16): every shard ≪10m (margins 5-120x); T_healthy pending
  the 3-run set. Cleanup verified zero/zero.
  CORRECTION — v16's INFRA-SIZING-PROVEN verdict was premature:
  v17 (perf-2x) RED with the SAME two failures+shapes (ATTEMPTING/v2,
  charges=0) at FAST shard times (S1 42s — no starvation); v18
  (perf-2x) green. Score: 3/6 hosted green across sizes, local
  always green. Agent-side proxy experiment PROVES the mechanism:
  +15/+5/+2ms RTT inflation reproduces both shapes locally 10/10
  (X=2 gradient: 5x no-row, 4x PENDING/v1, 1x ATTEMPTING/v2 —
  the deadline aborts Open/Begin/Decide at every phase).
  Shape A (quarantine): PRODUCT — DoEffect's recordDecision runs
  under the tick's deadline ctx, so a 150ms MaxDuration aborts the
  in-flight DecideAtomic TX; violates effect.go's own "known
  outcomes recorded" promise. Fix (NOT H-track — needs VA-follow-up
  mandate): detach the decide (mirror tick.go recordCtx
  WithoutCancel+30s); NO test-side fix exists (op wedges till
  1min lease expiry, test does no redrive). Shape B (charges=0):
  TEST-CONTRACT — kernel correctly refuses the POST once fenced
  (never charge while fenced); renewFailStore fails from t=0 so
  the T+50ms renewal check races the POST with no kernel ordering
  promise. Fix: barrier-gate the fault (fail renewals only after
  the charge lands) — VA-philosophy, no production change — also
  needs the follow-up mandate (kernel suite change). Release stays
  BLOCKED. Proxy+logs kept at /tmp/pgdelay.py, /tmp/proxy*.log
  for follow-up re-runs.
- [x] [agent] H5-HEADROOM: T_healthy from the 3 runs (max; p95
  needs N the mandate won't fund — state the substitution);
  verify every shard < 10m with margin; record the 3x
  orchestration budget and what it explicitly does NOT cover
  (assertions, watchdogs, fencing, tx correctness, per-test
  cancel) — proven by
  `plans/evidence/v0.1-closeout/h5-headroom-v1.log`
  FILED: v20/v21/v22 shard maxes S1=45s S2=5s S3=112s S4=46s
  (margins 5-120x vs 600s); T_healthy (max wall) ≈ 5.2min vs
  45min ceiling (~9x). Substitution stated: N=3 supports max
  only, not p95. Budget covers orchestration (launch/wait/fetch/
  destroy) only — NOT assertions, fencing/tx correctness
  (covered by the suites themselves), per-test cancel, or
  Neon-side variance (P99 unmeasured — see VF-ADV R1).
- [ ] [agent] H5-GEN: generalize the runner to reusable hosted-
  gate shape (task/payload params, not kernel-hardcoded) + usage
  doc; T2 stays owner-terminal-executed until runner dispatch is
  separately authorized — proven by
  `plans/evidence/v0.1-closeout/h5-gen-v1.log`

## VA-FOLLOWUP bug tracker (owner GO 2026-12-05; release BLOCKED till green)

- BUG-A (PRODUCT, CLOSED): tick 150ms MaxDuration aborts in-flight
  DoEffect outcome bookkeeping — fixed by detached bounded (30s)
  recordDecision + attempt-ran test precision. Proven: proxy
  RED→GREEN 10/10, unit RED→GREEN, 3 consecutive hosted greens.
- BUG-B (TEST-CONTRACT, CLOSED): CheckItemSingleCharge raced POST
  vs fence with no kernel ordering promise — fixed by barrier-gated
  fault injection (fire-then-fence + fence-before-start, 10/10 each
  on +2ms proxy) + fail-closed + conserved-charge proofs, confirmed
  on 3 consecutive hosted greens.
- BUG-C (PRODUCT, CLOSED): PENDING journal row (or missing row)
  + expired K6 had NO adopt path — fixed by adopt-if-expired in
  doEffectUnheld (Attempts:0 gate; shared doEffectOwned winner
  body). Proven: 14 deterministic tests RED pre / GREEN post;
  six properties both backends; BW-ADV ACCEPT; full gates green;
  3 consecutive hosted greens (v24/v25/v26, 53/53 each).
- [x] [agent] VF-RED: fresh RED baselines for both shapes via +2ms
  proxy (bash + pipefail; exit codes verified) — proven by
  `/tmp/red_baseline.log` (+ preserved proxy at `/tmp/pgdelay.py`):
  exit=1, tick 10/10 + charge 10/10 red
- [x] [agent] VF-A: detached bounded (30s, WithoutCancel)
  recordDecision mirroring tick.go recordCtx + attempt-ran gating
  with preAttemptState (evidence-dictated: +2 proxy aborts
  Open/Begin/Decide at every phase; phantom UNKNOWN for never-ran
  attempts correctly refused) + deterministic stub-decider unit
  test (RED pre-fix, 3/3 GREEN post) — proven by
  `/tmp/green_tick.log` (10/10), `/tmp/green_both.log` (exit 0)
- [x] [agent] VF-B: mock onCharge barrier (mutex-guarded setter) +
  restructured CheckItemSingleCharge: fire-then-fence (fault arms
  strictly post-charge) + fence-before-start (fault arms at
  attempt entry, POST strictly post-Done; fail-closed calls==0 +
  conserved single charge on resume) — proven by
  `/tmp/green_both.log` (10/10 both subtests, +2ms proxy)
- [x] [agent] VF-GATE: kernel:test race green; full pgstore Docker
  race exit=0 153/0 (`/tmp/full_pgstore.log`); dev:test 961/0/19
  (`localgate-20261205T232231Z-p2600987`); dev:check green
  (one struct-field alignment); minirun re-ran post-format
- [x] [agent] VF-ADV: focused adversarial self-review (fencing/tx)
  — FINAL ACCEPT, countersigned — proven by
  `plans/evidence/v0.1-closeout/vf-adv-v1.md`
- [x] [agent] VF-H5: 3 consecutive perf-2x hosted greens, sequential
  (v20/v21/v22, all 46/46, fingerprint 117a0cd, cleanup verified)
- [x] [agent] VF-FILE: BUG-A/BUG-B CLOSED with filed evidence.
  H5 path: H5-BASE satisfied (3x perf-2x greens); H5-HEADROOM
  margins 5-120x per shard, T_healthy ≈ 5.2min vs 45min ceiling.
  Release still BLOCKED on: BUG-C (own mandate needed), MCP T2
  re-proof (VC-T2 owner transcript outstanding).
- [x] [agent] BW-RED: 14 deterministic RED tests (memory manual-
  clock + PG SQL-expiry): adopt-path tests RED pre-fix, live-lease
  + nonzero controls green both sides
- [x] [agent] BW-FIX: adopt-if-expired (Attempts:0 gate; shared
  doEffectOwned body; ErrNoClaim re-claim; decided→replay)
- [x] [agent] BW-PROOF: RED→GREEN all 14; kernel:test race green;
  full pgstore Docker race green; dev:test exit 0 (19 pkgs,
  980 pass, 0 fail); dev:check green
- [x] [agent] BW-ADV: adversarial fencing review — ACCEPT, all six
  condition-3 properties established — proven by
  `plans/evidence/v0.1-closeout/bw-adv-v1.md`
- [x] [agent] BW-HOST: 3 sequential perf-2x hosted greens
  (v24/v25/v26, 53/53 each, fingerprint 8750215, cleanup verified;
  run from clean clone — real tree dirty with owner's t2-run.sh)
- [x] [agent] BW-FILE: BUG-C CLOSED with filed evidence.
  Release BLOCKED only on: t2-mcp hosted leg (same command
  LEG=mcp, needs GO) + final integrated gates + ledger.

## N0-track scope (Neon hygiene + JSON relocation; unblocks H4)

Owner directive 2026-12-05: restart Neon state from scratch; relocate
all root JSON files to `$HOME/.config/miniapp-studio`; standardize on
ONE Neon project (agent picks). Pick: `miniapp-studio-dev`
(purpose-named; hosts the working bindings + measured endpoint;
defaults already match; k18-named project confuses a binding name
with a purpose). "Restart" covers Neon projects/branches/bindings +
local binding files ONLY — code, evidence, tracker, and branches are
preserved. Evidence: `plans/evidence/v0.1-closeout/n-*-v1.log`.
Sequence: N1 relocate (agent) → N2 owner reset+rebind → N3 re-verify
→ H4 unblocks. Prior gate proofs invalidate on N1 (source changes);
V4-GATES re-runs everything on the final HEAD regardless.

## N0 Reset decisions. Verdict: COMPLETE

- [x] [owner] N0-RESET: in the Neon dashboard: (0) name the third
  project / confirm it disposable; (1) confirm nothing of value
  outside miniapp-studio-dev (test-run DBs only); (2) delete (or
  archive) the other two projects; (3) in miniapp-studio-dev drop
  and recreate a clean `dev` branch (kills stale endpoints +
  residue); reply with the resulting project/branch inventory.
  No CLI — dashboard only. Blocks N2.

## N1 JSON relocation. Verdict: COMPLETE

- [x] [agent] N1-MOVE: move dev-neon.json, dev-serve.json,
  dev-diag-roles.json, dev-parity.local.json defaults to
  `$HOME/.config/miniapp-studio/` (Taskfile vars, cmd/studio
  flag defaults, scripts, docs); dir auto-created; env overrides
  preserved; no old-path fallback (clean break); update all
  affected tests — proven by `plans/evidence/v0.1-closeout/
  n1-move-v1.log` + green affected suites
- [x] [agent] N1-CLEAN: after N2 rebinds land (new location
  verified working), delete the root JSON copies (gitignored
  regenerable bindings; current dev binding IDs already recorded:
  shiny-morning-29404035 / br-wild-darkness-bbzeld6q) — proven by
  `ls` + the §N1 log above

## N2 Rebind. Verdict: COMPLETE

- [x] [owner] N2-REBIND: `FORCE=1 task kernel:neon:bind TARGET=k18`
  (paste the NEW dev-branch DSN when prompted, hidden); then `rm
  ~/.config/miniapp-studio/dev.dsn` (explicit delete required by
  design) + `task dev:bind` (defaults already miniapp-studio-dev
  + dev; needs `neon` CLI as before); paste both success lines
  (transcripts only — never DSN values)

## N3 Re-verification. Verdict: COMPLETE

- [x] [agent] N3-GATES: dev:check + dev:test + release:gates +
  race legs on the post-N1 tree with fresh bindings (Docker legs
  agent-side; hosted legs via the established owner boxes) —
  proven by `plans/evidence/v0.1-closeout/n3-gates-v1.log`
- [ ] [agent] N3-H4: H4/H5/T2 proceed per H-track on the clean
  state (existing boxes; no duplication)

## Activity log (append-only, one line each)

- 2026-12-04: prompt77 tracker created (todo.md + todo_plan.md per
  todo skill, prompt76 pattern); awaiting GO.
- 2026-12-04: GO received (P0–P6 + Closeout, plan-only); P0 done:
  baseline clean @9278e64; T1 matrix (3 present/adjacent, 16
  missing, 3 homonyms ruled); mom-n-pop reconciled (external =
  base); gates + carryover inventoried.
- 2026-12-04: P1 done (12 core: 11 build, minirun maps to frozen
  kernel; t1/ home + own go.mod recommended); P2 done (include 4,
  defer 3 AI/doc packages).
- 2026-12-04: P3 done (A–D demo architecture on estimator domain,
  6-screen journey, independence criteria, 3 alignment items).
- 2026-12-04: P4 done (8 lifecycle stages inventoried; scope
  line + gates matrix + freeze rules recorded).
- 2026-12-04: P5 done (H1–H6 hardening from static findings;
  13-item FW pipeline; residuals triaged, adv MINOR open).
- 2026-12-04: P6 + agent closeout done (v0-1-plan-v1.md §1–16
  + completion report; prompt_adv.md written). Only the owner
  ratification box remains open.
- 2026-12-04: Plan RATIFIED + implementation GO; self-check
  clean (no plan change); E1 done (t1/ scaffold + gate wiring,
  Copy-B byte-identical import, observe/identity/config
  red-green, minirun mapping).
- 2026-12-04: E2 done (8 T1 pkgs red-green, 34 tests; river/
  durable relocated with history; admit == 7 baseline reds;
  boundary/t1-imports-studio rule added).
- 2026-12-04: E3 done (webauth + approvals red-green, 11
  tests; lazy-expiry + fixation defense pinned).
- 2026-12-04: E4 slice D done: estimator/approval/ (durable
  estimate-approval workflow over t1 approvals/evidence +
  minirun DoEffect); golden-v1.log (6 pkgs ok -race).
- 2026-12-04: E4 UI+converge+indep done: usecase/server/
  worker/persist/CLI/river wiring; golden2-v1.log (10 pkgs
  ok -race, scratch-PG green); E4 COMPLETE.
- 2026-12-04: E5 done: stages green + matrix, H1 (4
  removals + dep cleanup), H2 (clean), H3 (gateway ctx
  fix), H4 (+2 crash tests), H5 (2 bootstrap fixes), H6
  (TLS path + hygiene); studio-v1.log. E5 COMPLETE.
- 2026-12-04: E6 done: docs/v0.1 set + READMEs,
  release umbrella (11/12) + CI parity + 10 gap fixes,
  catalogue lock + notes + version; close-v1.log.
  v0.1.0 = CONDITIONAL GO. E6 COMPLETE.
- 2026-12-04: R-track plan appended (R0–R10, prompt3
  remediation; existing tracker extended, no new plan
  file); awaiting instruction. No code touched.
- 2026-12-04: R8 done (AppConfig boot, observe spans,
  catalogue docs; mompop 10/10, t1 15/15, policy
  green); R9 done (all findings re-traced, zero
  agent-side residuals); R10 agent legs done (fresh
  umbrella 12/12 exit 0, export standalone build,
  release-notes, CONDITIONAL GO report). Owner legs
  R3-NEON/R4-PROBE/R10-LIVE outstanding.
- 2026-12-04: prompt5 SB1/SB2 plan appended (S0–S6,
  NOT RUN); grounding: SB1+SB2 confirmed present at
  HEAD 9278e64, Docker 29.5.2 available; awaiting GO.
- 2026-12-04: prompt5 S0–S6 agent legs done (SB1
  supervisor + SB2 JSON fixes, RED→GREEN both;
  estimator 66/66 PG16+PG18, kernel pgstore green,
  umbrella 12/12, Docker probe 13/13). Outcome
  FIXED — LOCAL DOCKER GREEN; Neon unlocked; S5
  owner transcripts outstanding; release BLOCKED.
- 2026-12-04: independent review sb-adv-review-v1.md
  APPROVE — READY FOR S5; fmt-gate residual proven
  void (T121935Z shows FAIL fmt; my tail-view misread
  corrected in sb-docker-v1.log + sb-fix-v1.md).
  S5 owner transcripts outstanding; release BLOCKED.
- 2026-12-04: S5 zero-CLI wiring added (agent-side):
  neon-lib/bind/test-db/probe/t1/kernel scripts +
  mompop/t1/kernel :neon targets; failure paths
  verified, no Neon touched. CI dry-run dispositioned
  DEFERRED behind commit authorization (uncommitted
  tree cannot dry-run CI). Awaiting S5 transcripts.
- 2026-12-04: S5 R3-NEON estimator leg VERIFIED (sb5-r3-
  estimator-v1.log: Neon target, 3/3 pkgs ok, 66 PASS,
  0 skip, exit 0). T1 leg + R4 + R10 outstanding.
- 2026-12-04: S5 R3-NEON T1 leg VERIFIED (sb5-r3-t1-v1.log:
  Neon + bound dev-branch policy, 4/4 pkgs ok, 157 PASS,
  0 skip, exit 0). R3-NEON COMPLETE. R4 + R10 outstanding.
- 2026-12-04: S5 R4 v1 FAILED Neon 4/9 (empty serve.log;
  30s loop vs slow Neon startup — instrument gap, CLI
  proves DSN fine). Fix: bounded 150s wait + death
  detection + failure diagnostics; Docker re-proven
  13/13. Awaiting R4 Neon re-run (v2).
- 2026-12-04: S5 R4 v2 VERIFIED Neon 13/13 exit 0
  (ready-after 22s; v1 cold-start >30s explains the
  gap). R4-PROBE COMPLETE. R10 outstanding.
- 2026-12-04: S5 R10-kernel leg FAILED (timing tests +
  10m timeout, identical both runs; k16/k18 share one
  PG18.7 endpoint — PG16 proof outstanding). Out of
  SB1/SB2 scope (zero kernel diff; Docker-green).
  Analysis filed; release BLOCKED; owner decision req.
- 2026-12-04: S5 R10-kernel v2 FAILED identically (same
  3 subtests + 10m timeouts); k16/k18 DSN files are
  byte-identical — still one PG18 endpoint, no PG16
  proof. Deterministic failure confirmed.
- 2026-12-04: standing rule recorded: owner instructions
  must be complete runbooks (prerequisites first, every
  step, nothing assumed) to avoid wasted runs.
- 2026-12-04: owner disposition: k18-only kernel leg
  (PG16 Neon optional per gates.md; Docker PG16 covers
  portability). neon-kernel.sh + task rewired k18-only.
  Awaiting single-version re-run (v3).
- 2026-12-04: k16 dropped per owner: DSN file deleted,
  bind target + task descs now estimator|k18 only.
- 2026-12-04: repo-wide PG18 upgrade done per owner:
  kernel track k18-only, prereq v2 (v1 intact), docs +
  fixtures + scripts upgraded, policy green. Preserved:
  ratified ADR, evidence reports, version-floor facts.
- 2026-12-04: S5 R10-kernel v3 Ctrl-C'd by owner at 114s
  (teardown noise, not a script bug — script verified
  clean). v4 k18-only COMPLETED: 30 PASS, same 3 timing
  FAILs + 10m timeout. Deterministic across 4 runs.
  Kernel-track decision still required for GO.
- 2026-12-04: R10 dev:test failures root-caused (agent
  investigation): server_test.go TRUNCATE omits
  prompt_bundles/prompt_bundle_blobs (migration 000046
  FK -> artifact_blobs RESTRICT); mcp/tools lists
  already include them. Fix proposed, awaiting owner
  go-ahead (Studio test code, outside SB1/SB2).
- 2026-12-04: truncate fix implemented (owner-authorized):
  testdb.TruncateConversationTables single source +
  TestTruncateSetClosed migration-scan guard (negative
  control proven); 3 call sites rewired; vet/fmt/green.
  True proof needs owner dev:test re-run on Neon.
- 2026-12-04: R10 dev:test: 0 truncate errors (fix
  works), 0 assertion FAILs; store+tools packages hit
  30m timeouts (migrate commit + LockEntity wedged on
  Neon IO). Endpoint-wide slowness; advised Ctrl-C +
  Neon health check + fresh retry.
- 2026-12-04: dev:test timeouts refined: store+tools died
  on 30m package budgets (victim tests only 7m/28s in;
  earlier tests ate the budget on slow Neon). Latent
  real bug: migratedb SetVersion Commit ignores the 60s
  OpTimeout (database/sql Commit takes no ctx). testdb/
  runner/spike green post-tools. Stop validated.
- 2026-12-04: zero-CLI rule extended per owner: owner
  commands are bare (self-capturing transcripts, no
  owner tee/redirection). AGENTS_ZERO_CLI.md (§3.4,
  §4) + studio-ops skill (§2) updated.
- 2026-12-04: DB-testing postmortem delivered as
  plans/prompt77/devtest.md (8 incidents, 1 latent
  prod bug, 6 lessons; dev:test re-run still in
  flight, mcp:t2 + kernel decision open).
- 2026-12-04: P7-0 done (baseline; running leg untouched)
  + P7-1 done (821-test T0/T1/T2 matrix + UNPROVEN
  register). P7-2+ BLOCKED on R10 dev:test leg filing
  per approval; no code/task/policy changes made.
- 2026-12-04: devtest.log "separate run" section is an
  owner paste, not a second run — single live run
  confirmed, no competition. Pasted section corroborates
  the store/SetVersion-timeout signature (provenance:
  manual paste).
- 2026-12-04: R10 dev:test leg FILED as partial (owner
  Ctrl-C after server): store FAIL-timeout, server
  FAIL-timeout + 1 assertion failure (gateway outbox 1s
  budget vs ~5s Neon round trips — slowness-induced,
  audit-log proven); tools..grants UNRUN; zero 0A000
  (truncate fix holds). 1 orphaned run DB (auto-reaps
  next run). P7-2 gate question put to owner.
- 2026-12-04: OWNER DECISION: P7-2 UNBLOCKED (partial R10
  filing satisfies gate; store/server timeouts + 1
  assertion failure filed, 17 UNRUN, no 0A000, R10
  BLOCKED). Direct cutover confirmed. P7-2 started.
- 2026-12-04: P7-2 COMPLETE (local Docker gate: policy,
  runner, tasks, proof record; full gate 945/0/16 in
  120s; 12 first-gate failures root-caused fixed). Next:
  P7-3 template provisioning.
- 2026-12-04: P7-3 COMPLETE (verified template via real
  migrator; refusals proven live; fresh path pinned;
  migrate-phase 18.3→7.4s; gate ~120s test-bound).
  Stopping before P7-4 per approval (report first).
- 2026-12-04: P7-4 COMPLETE (timing triage: 2 stub fixes,
  rest preserved w/ reasons; catalog-first live; lanes
  mech; SetVersion tracked separately; 10x reps; gate
  956/0/16). Stopping before P7-5 per approval.
- 2026-12-04: P7-5 GO (narrow T2 only, UNPROVEN review,
  preflight+refusals, exact-source proof, owner hosted
  run, no promotion). Starting implementation.
- 2026-12-04: P7-5 agent legs done (narrow suite + gap-fill
  + preflight + refusals + UNPROVEN review + adversarial
  fixes + final Docker proof). Owner narrow run pending;
  P7-6 gated on separate decision.
- 2026-12-04: P7-5 owner run #1 partial: testdb 4/5 (TLS
  oracle wrong, fixed client-side), set_repair PASS Neon.
  Final Docker proof 958/0/19 filed. Awaiting narrow
  re-run for the TLS test + cmd/studio transcript.
- 2026-12-04: P7-5 narrow run #1 filed: 8/9 green (only
  the superseded TLS oracle red; proof gate + preflight
  held live). One-test re-run outstanding.
- 2026-12-04: P7-5 tooling: test-neon --run + transcripts;
  fresh Docker proof 958/0/19. Awaiting TLS re-run.
- 2026-12-04: P7-5 fingerprint scope fix (inputs-only
  matcher; tracker/evidence churn excluded); fresh Docker
  proof 959/0/19. Narrow re-run unblocked.
- 2026-12-04: P7-5 COMPLETE (narrow 9/9 live Neon; TLS
  1.3 verified client-side, proxy theory proven, no
  bypass). Stopping before P7-6 per approval.
- 2026-12-04: P7-6 GO (final verification). Starting:
  reaper proof, race mode, repetition batch.
- 2026-12-04: P7-6 COMPLETE (final gate 960/0/19 + race;
  adversarial fixes; report filed). Prompt7 DONE P7-0..6.
  R10 still BLOCKED; no further work started.
- 2026-12-04: P7 ACCEPTED COMPLETE by owner (all 7 stages;
  new testing architecture is the baseline). R10 still
  BLOCKED; kernel/SetVersion/mcp:t2/verdict carried.
- 2026-12-04: GitHub prep delivered (manifest-v1 + status/
  stat/diffs under plans/evidence/github-prep/): 221
  entries inventoried, secrets audit clean (fixtures
  flagged for push-protection), 7-commit plan, 1
  exclusion. NO commit/push — awaiting manifest approval.
- 2026-12-05: C1–C7 applied, verified per-commit in
  isolation, pushed as testing-overhaul-p7 (fb9bbb6);
  PR #3 OPEN draft → main; main untouched;
  version.txt excluded. Final gates 12/12 + 960/0/19.
- 2026-12-05: prompt8 V-track plan appended (V0–V6,
  all NOT RUN); grounded on verified origin heads,
  PR #3 draft state, SetVersion spec, R10 residuals,
  T2 evidence (stale-tree re-proof required), and
  the 3 named kernel timing failures. ONE scope
  question open (V4-FLAKES: fix the 2 publication
  flakes in closeout vs defer as hygiene). No code,
  branch, or commits — awaiting GO.
- 2026-12-05: GO received (V0–V6 incl. V4-FLAKES;
  header housekeeping ordered). V0 done: origin
  heads verified, closeout branch @ be32665 (commit
  0: mandate + tracker + v0-state), header fixed,
  reading list filed. VA starting.
- 2026-12-05: VA-INV done (F1/F2 = 150–300ms leases vs
  ttl/3 renewal cap vs Neon RTT — test defects; F3 =
  unbounded acquireItem (product) + discarded HandlerCtx
  (test); tick path verified bounded). VA-FIX done:
  P1 recordCtx claims, T1–T4 + keyless threading,
  wedged-claim RED→GREEN (100s hang → 32.06s),
  mem+race+pg-Docker-race green, root 960/0/19.
  VA-HOST owner run outstanding.
- 2026-12-05: VB done: bounded commit + fresh-pool reconcile +
  terminate-first gate + UNKNOWN semantics + mutex + ConnectTimeout
  default. Battery 14/14 (48s, -race clean); worktree RED 6/8 on
  old code (definite-timeout wrong answers + 7-row interleave);
  gate 960/0/19 on VB tree; dbenv 34/34. No DDL (§B.4 vacuous).
  VC-SCOPE done (T2 target 2b5ce5f 12 commits back; 25+4 set
  identical, everything underneath moved — re-proof required).
- 2026-12-05: VC-LOCAL done (dev gate 960/0/19 on VB tree;
  mcp/tools/gateway -race green; policy caught the reconcile
  pool site live — justified registry entry, gate re-green).
  Starting V4-FLAKES (agent-side; owner legs batch after).
- 2026-12-05: V4-FLAKES done (F1 drain-join; F2 replay buffer +
  ReadCloser contract + post-exit regression red-green; 2 parallel
  ./... runs zero-fail). V4-ADV done (2 structural findings fixed:
  pool-drain leak, claim-ctx correction + tick await bounds +
  2 tests; residuals documented). All agent-side work COMPLETE;
  VA-HOST + VC-T2 owner transcripts outstanding.
- 2026-12-05: VA-HOST v5 filed: INFRA verdict (12/12 pass, 1.7x
  endpoint slowdown, died on cumulative 10m; fixed suites UNRUN).
  Sharded the kernel leg 4-way (guard-verified 46/46, Docker-
  validated green); same owner command re-runs to v6. VA-HOST
  stays OPEN pending green.
- 2026-12-05: architect rpt_review received (move runner to iad,
  inspect metrics, harden guard, 3x headroom, v6 next). H-track
  plan appended (H0–H5, all NOT RUN); grounded on flyctl v0.5.26
  (authed), orgs personal+pithomlabs, --rm machines, PUBLIC repo,
  Go 1.27.3. No implementation — awaiting GO.
- 2026-12-05: GO on H-track with H0-AUTH resolved (bounded Fly
  spend one-micro-at-a-time; org pithomlabs + dedicated app;
  DSN via Fly Secrets only, removed + verified after; 45m
  ceiling; 10m/shard kept; no silent local fallback; size+cost
  reported pre-billable). BLOCKER: Fly account risk-flagged
  (app creation refused) — owner unlock required before ANY
  Fly work. Proceeding agent-side: H0 scripts + H3 proof.
- 2026-12-05: H0 scripts done (shard lib + dispatch + remote-run
  + probe + lib; static clean; LOCAL path live-tested Docker exit
  0 with stamp; probe smoke green, zero DSN strings). H3 done
  (guard proven both directions + flag-diff). H0-APP/H0 dry-run +
  H1 await the Fly unlock. H-track agent-side non-Fly work done.
- 2026-12-05: H0-AUTH amended: org personal (owner decision;
  pithomlabs creation refused by risk flag). App
  studio-hosted-runner created in personal. Proceeding: dry-run,
  H1 probes (agent-side, authorized).
- 2026-12-05: H0 done (app studio-hosted-runner in personal;
  dispatch/remote/probe/lib scripts; dry-run 10/10 green;
  image go1.27.4 + digest pinned; cost basis filed). Early push
  next (remote execution requires origin state).
- 2026-12-05: H1-RTT done: owner 236.9ms vs iad 2.3ms warm-query
  median (103x) — geography thesis proven with numbers; probe
  scripts hardened along the way (explicit machine lifecycle,
  exit markers, state-verified secrets, psql<16 roots).
  H1-REGION awaits the owner one-liner; H2/H4/H5 are owner legs.
- 2026-12-05: architect assessment recorded: 103x RTT proves
  geography; owner-side 227-635ms spread explains v4/v5 variance;
  zero-machine/zero-secret cleanup accepted. Adopted objective:
  close v0.1.0 blockers with reproducible evidence (3x iad Kernel
  greens + metrics + MCP T2; invariants preserved; no inflation,
  weakening, concurrency, or promotion without authorization).
  Release stays BLOCKED. Sequence confirmed: H1 confirm, H2
  metrics (no resize without saturation evidence), H4, H5 x2,
  then MCP T2. Awaiting owner evidence.
- 2026-12-05: H1-REGION closed (dashboard confirms us-east-1).
  Owner project paste raised 3 alignment flags (see handoff):
  (a) project NAMED miniapp-studio-k16 shows Version 18 — need
  k18-DSN→project mapping; (b) single branch named 'production'
  must be confirmed dev/test playground before H4 (we TRUNCATE
  on it); (c) 0.25↔2 CU autoscale is now the prime variance
  suspect (need CU-over-time in H2). Found: kernel pgstore path
  never checks/logs server_version (dbenv has WantPGMajor=18).
  Proposed: runner-preflight version gate (fail if ≠ 18).
- 2026-12-05: N1-MOVE done (4 JSONs default to ~/.config;
  writers mkdir; docs + regression test; suites green; clean
  break proven, no fallback). Pick filed: miniapp-studio-dev.
  Blocked on owner N0 reset + N2 rebind, then N1-CLEAN + N3.
- 2026-12-05: N0 partial: third project deleted by owner;
  nothing of value outside miniapp-studio-dev (confirmed).
  Still open: miniapp-studio-k18 project disposition +
  drop/recreate dev in the keeper + inventory reply.
- 2026-12-05: N0: miniapp-studio-k18 deleted by owner. One item
  left: drop/recreate dev in miniapp-studio-dev + inventory.
- 2026-12-05: survivor miniapp-studio-dev shows ZERO Dec usage
  (0 CU/history/network) while v1-v5+H1 ran heavy traffic against
  ep-summer-heart ⟹ bindings pointed elsewhere (deleted k18
  project most likely; dev-neon.json name went stale across
  renames). TCP accepts on the old endpoint (proxy shell only).
  Plan invariant either way: fresh dev in survivor + rebind.
  H2 rescoped: owner checks survivor graphs for a Dec-5-09:11
  spike (present = metrics exist; absent = confirmed gone).
  Awaiting: survivor branch list + disposability + spike check.
- 2026-12-05: rebind-readiness: bind enforces verify-full;
  runner preflight refuses pooler + non-verify-full DSNs
  (kernel never enforced either). Unit-proven on fake DSNs.
- 2026-12-05: N0+N1+N2+N3 COMPLETE (reset to miniapp-studio-dev
  + fresh dev; bindings verified; root JSONs deleted; dev:check
  + dev:test 961/0/19 x2 + release:gates 12/12 green; one
  w1pilot load flake observed and filed). H4 CLEARED.
- 2026-12-05: H4 first attempt correctly REFUSED (dirty tree:
  owner-deleted patterns.txt chat-export + studio binary +
  rpt_review.md append). Verified both deletions safe
  (unreferenced) + gitignored; filed v6 refusal log as the
  fail-closed proof. Re-running H4 next.
