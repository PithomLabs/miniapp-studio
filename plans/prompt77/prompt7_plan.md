# Prompt7 implementation plan — Testing Strategy Overhaul

Status: PLAN ONLY (no implementation authorized by this file).
Mandate: `plans/prompt77/prompt7.md` (§§1–17) + postmortem
`plans/prompt77/devtest.md`, as adversarially reviewed in
`plans/prompt77/devtest_review.md` (architect verdicts A–G,
binding where they narrow the postmortem). Plan written
2026-12-04 (UTC).

Binding review corrections applied throughout: timed-out suites
prove nothing (zero assertion failures ≠ zero product risk —
every timed-out invariant must be re-proven, never assumed);
Docker proves PostgreSQL behavior while Neon proves the hosted
contract (suspend/session state, TLS, identity — no fixed
percentage target); clocks for logical time only with real PG
contention preserved; calibration fails fast on unhealthy
endpoints and never inflates budgets; catalog-derived contracts
primary with static scanning as defense-in-depth; SetVersion
defaults to a separately tracked production fix; three-lane
test classification with owner/expiry (critical invariants
never indefinitely quarantined); release trains deferred.

## 0. Objective and non-goals

Implement prompt7's Stages 0–6 + acceptance gates A–E: a four-tier
(T0–T3) test architecture with a self-contained `task dev:test`
that runs the complete ordinary gate on Docker PostgreSQL 18 with
zero Neon access, template-based provisioning, deterministic
timing tests, bounded diagnosable waits, catalog-derived schema
contracts, structured evidence with failure classification, and a
narrow hosted-proof tier. Same guarantees, less cost; no
band-aids (§17).

Non-goals (per mandate): no Kernel primitives / K1–K8 changes, no
T1 catalogue expansion, no `api/` module work (§14), no release/
migration/credential authority changes, no commit/tag/push/deploy/
GO promotion, no PG16 reintroduction, no global `dbenv` loopback
relaxation.

## 1. Baseline facts (established at plan time, not assumed)

- HEAD `9278e64`, branch `main`, ~180-entry dirty worktree, zero
  commits. All prompt5/S5/PG18/truncate work uncommitted.
- R10 state: R3 ✅ (223 tests), R4 ✅ (13/13), R10-kernel red
  (deterministic timing failures, owner track decision open),
  `dev:test` re-run IN FLIGHT (`devtest2.log`: store hit 1800s
  timeout again; run continues), `mcp:t2` unrun. Release BLOCKED.
- Task inventory: `dev:test` (Neon-bound, serial `go test -p 1`
  over 19 packages, `-timeout 30m`), `dev:test-full`,
  `dev:init/migrate` exist; `dev:check`, `dev:test:focused`,
  `dev:test:neon`, `dev:test:release` do NOT exist.
- `dbenv` refuses loopback outright (`WantPGMajor = 18` already
  enforced); `testdb` provisions per-process run DBs on Neon.
- Prior art in-tree: `testdb.TruncateConversationTables` +
  `TestTruncateSetClosed` (single-source + closure guard),
  `probe_wait_serve` (bound + liveness + death detection),
  S5 `neon-lib.sh` (leak-checked versioned transcripts).
- Known production-correctness follow-up: `migratedb:SetVersion`
  commit escapes the 60s deadline (§10; fix-or-track decision
  belongs to Stage 4).

## 2. Sequencing decision (requires owner answer — see §8)

Prompt7 §3 protects the running `dev:test` but does not order the
overhaul against R10 closure. Recommendation:

- **Stages 0–1 (read-only: inventory + classification) may start
  immediately**, concurrent with the running leg — inspection
  commands only, zero interference, zero shared-infra use.
- **Stages 2+ (any code/task/policy change) gated on R10's
  `dev:test` leg being filed** (pass or diagnosed-fail), so the
  overhaul never moves the goalposts the release is measured
  against. The redefined `dev:test` must not become release
  evidence for v0.1.0 without a separate explicit decision.

## 3. Execution stages (mapped 1:1 to mandate §15)

### P7-0 Baseline and inventory (read-only)

- Snapshot: HEAD/branch/worktree inventory, running-test process
  capture (done at plan time; re-verify at stage start), Docker
  daemon + `postgres:18-alpine` availability.
- Measure current `dev:test`: per-package durations/counts from
  `devtest.log` + `devtest2.log` (once filed), DB-vs-hermetic
  split, provisioning cost estimate, timing-sensitive test list,
  task/policy dependency map.
- Evidence: `plans/evidence/test-overhaul/p70-baseline-v1.log`
  (+ `.json` machine-readable appendix if cheap).
- Done when: the baseline log exists and every §15-Stage-0 bullet
  has a number or an explicit NOT-MEASURABLE with reason.

### P7-1 Test classification (read-only)

- Classify every test in the 19 `dev:test` packages T0–T3 per §5
  rules; no package left unclassified.
- Deliverable: invariant-to-test matrix (guarantee → tests →
  tier → why-this-tier → gaps/duplicates) as
  `plans/evidence/test-overhaul/p71-matrix-v1.md` (+ CSV for
  machine use). The matrix MUST precede any implementation
  change (review §4: mapping before code). Required
  guarantee rows at minimum: tenant isolation/authorization,
  transaction atomicity, idempotency/single-charge, lease
  ownership/fencing, advisory-lock arbitration, UNKNOWN
  reconciliation, migration correctness, TLS/endpoint
  identity, MCP/application integration. Hosted-tier rows
  must each state the Neon-only property (suspend/session
  behavior, TLS path, identity, hosted lifecycle — review
  §A); "parity" alone is rejected per §5. No fixed
  Docker/Neon percentage target — proof purpose places
  each test.
- Done when: matrix covers all packages; T2 rows each carry a
  falsifiable hosted-only justification; every invariant
  timed-out (not asserted) in S5 is marked UNPROVEN with its
  re-proof plan, never carried as green.

### P7-2 Docker-first execution + endpoint policy (core build)

- Design (before code): explicit test-only local policy —
  recommended shape is a test-only `dbenv` constructor or
  policy value constructible solely from test entry points
  (build-tag, caller allowlist, or unexported-token pattern),
  with production constructors unchanged. Evaluate 2+ shapes in
  a design note; pick the one that makes accidental production
  selection structurally impossible, not merely unlikely.
- Implement: local PG18 runner (start/acquire, version verify,
  isolated DBs, reaping on failure/interrupt), `dev:test`
  redefinition (no Neon), structured `go test -json` evidence +
  source-fingerprint proof record (§7), endpoint-identity guard
  (duplicate-endpoint + version-mismatch detection — the k16
  lesson as a gate).
- Negative tests FIRST (red-then-green): prod path rejects
  loopback/unapproved endpoints + enforces verify-full; local
  mode accepts only its disposable endpoint; missing Docker fails
  actionable; stale proof cannot authorize Neon; duplicate
  endpoints detected.
- New tasks: `dev:check` (new), `dev:test` (redefined),
  `dev:test:neon` (moved narrow suite), `dev:test:release`
  (explicit sequence), `dev:test:focused` (new). Keep
  `dev:test-full` name only if its semantics survive, else
  retire with a pointer. Self-capturing transcripts per
  zero-CLI §3.4 on every new owner-facing target.
- Evidence: design note + red/green transcripts +
  `p72-localgate-v1.log`. Done when gates A-partial (local
  legs) + C (failure behavior) pass on Docker with zero Neon
  packets (prove via env audit + connection logging, not trust).

### P7-3 Template provisioning

- Measure per-package migration cost first (from P7-0 data).
- Implement §8's 8-step verified-template flow through the real
  migrator; template identity = image/version + migration-chain
  fingerprint + extensions/config + fixture identity + roles
  handling (cluster-global, documented).
- Retain: fresh-DB migration tests, upgrade/downgrade + the
  round-trip test (it stays honest, just faster to provision
  around — or keep it on the fresh path deliberately).
- Measure before/after provisioning time; report, don't project.
- Evidence: `p73-provision-v1.log` with measurements. Done when:
  template path faster AND a tamper-the-template negative control
  (mutated fixture/migration → identity mismatch → refusal)
  passes.

### P7-4 Determinism + bounded operations

- Timing-test inventory per §9 taxonomy (logical vs PG-clock vs
  arbitration vs scheduling vs network vs liveness — never
  conflated), split EXACTLY along review §B lines:
  (i) logical time (expiration, backoff, retry, lease-deadline
  decisions): controllable-clock conversion via the evalkit
  precedent — no new Kernel time abstraction, no frozen K1–K8
  interface change; test the A-claims-B-after-expiry sequence
  against the advanced logical clock, asserting persisted
  single-effect outcome. (ii) real PG contention (arbitration,
  advisory locks, uniqueness, atomicity): barrier/channel/
  explicit-coordination re-orchestration per the 7-step fencing
  shape with persisted-outcome assertions — never a fake clock
  for the database clock, never mocks for the lock manager.
  (iii) harness wall time: generous, finite, diagnosed bounds
  only; endpoint calibration FAILS FAST on unhealthy
  endpoints and must never inflate budgets until red turns
  green (review §B).
- Standardize the wait pattern repo-wide from `probe_wait_serve`
  (§10 seven-way distinction: alive-slow / not-ready / dead /
  unreachable / stuck / deadline / assertion-fail).
- `SetVersion`: investigate driver/tx semantics (including the
  pgx context-aware Commit surface, which still leaves
  interrupted outcomes ambiguous). DEFAULT: separately tracked
  production correctness item with exact spec (normal commit /
  pre-persistence failure / ambiguous + independent-conn
  reconcile + safe retry; never report definite rollback on
  UNKNOWN) — per review §F. Implement inside this mandate ONLY
  if the investigation proves containment (test-harness-side
  fix with zero production-behavior change); record the
  decision with evidence either way.
- Catalog-first schema contracts (review §D): wherever a test
  helper must track schema, prefer deriving the relationship
  from PostgreSQL catalogs at runtime (FK closure from
  `pg_constraint`, never broad CASCADE outside disposable
  DBs); keep the single canonical helper; RETAIN the static
  migration-scan guard as defense-in-depth with negative
  controls (it already caught the 000046 omission shape).
  Document intentional exceptions explicitly.
- Three-lane classification (review §G): Normal / Extended /
  Quarantined-investigation with owner + reason + issue +
  evidence + expiry on every quarantine entry; fencing/authz/
  tenancy/idempotency/recovery/migration invariants can never
  sit in indefinite quarantine; a quarantined test is never
  represented as passing, and no test changes lanes merely
  because it failed.
- Evidence: `p74-determinism-v1.log`. Done when: converted tests
  pass repeatedly (≥10x) on Docker, negative controls (pause the
  stale worker mid-window, kill -9 mid-commit in a fixture)
  behave as specified.

### P7-5 Narrow hosted proof

- Move ONLY P7-1's T2 rows into `dev:test:neon`, fronted by
  the review-§E preflight as a separate gate: reachability +
  TLS actually enforced; expected PG major; intended
  db/endpoint/branch; role/permissions correct; no duplicate
  endpoint across legs; bounded readiness probe with
  cold/warm latency recorded (cold reported/warmed, dead
  aborts before hours burn); no stale run DBs or conflicting
  sessions — plus the per-test hosted-only justifications.
- Docker-proof gate: Neon stage verifies a matching green Docker
  proof for the exact source fingerprint (§7); stale proof or
  changed source refuses; endpoint actually verified (connect +
  `SHOW server_version` + branch identity), never trusted from
  filenames.
- Owner-terminal sequence prepared (self-capturing, zero-CLI);
  no Neon touched by the agent in this stage beyond what the
  existing owner-terminal policy authorizes per-leg.
- Evidence: `p75-hosted-v1.log` (agent-side: gate logic +
  refusal proofs; owner transcripts appended when run). Done
  when: every refusal path demonstrated (stale proof, dup
  endpoint, wrong version, missing Docker proof).

### P7-6 Full verification + adversarial review

- Clean-state full local gate + repetition runs for sensitive
  tests + Ctrl-C residue proof + `-race` retention check.
- Before/after measurement table (§16-D): total runtime,
  provisioning, slowest packages/tests, migration time, hosted
  legs count/duration, diagnosis time. Measured values only.
- Docs: task docs, testing-architecture doc, runbook updates,
  tracker updates.
- One focused adversarial review of the implemented architecture
  (fresh prompt, hostile, file:line); fix structural blockers
  only; record the report + dispositions.
- Final implementation report per §16-E (12 items) as
  `plans/evidence/test-overhaul/p76-report-v1.md`.
- Done when: gates A–E all demonstrated with on-disk evidence.

## 4. Boundaries and stop conditions

- All §4 boundaries hold (PG18, verify-full, no K1–K8/T1/api/
  release-authority changes, no commit/tag/push/deploy/GO).
- Stop + report on: genuine structural blocker, any required
  frozen-authority change, Docker unavailable for a required
  gate, a local failure that root-cause analysis traces to
  product behavior (file it, don't weaken the test), or any
  instruction conflict with the release track.
- Never: delete/relax assertions for green, widen a timeout
  without the §17 8-step root-cause treatment, quarantine a
  fencing/authz/tenancy/migration invariant, claim a timed-out
  suite as passing, or let the overhaul redefine v0.1.0's
  already-filed release evidence.
- Never: dynamically inflate semantic deadlines until red turns
  green (review §B/§6); overwrite in-flight evidence or disturb
  its execution environment (review §6); reclassify a failure
  as non-blocking merely because its package lives in another
  module (review §C — pinned-dependency verification first).

## 5. Evidence, tracking, verification discipline

- New evidence area `plans/evidence/test-overhaul/` (keeps
  release evidence `v0-impl/` uncontaminated); versioned
  non-overwriting logs; secrets never recorded (metadata +
  fingerprints only, leak-checked).
- Tracker: on GO, append P7-0..P7-6 sections to the canonical
  `plans/prompt77/todo.md` (prompt77 precedent; prompt7 lives in
  that folder). Verdict flips only on on-disk evidence.
- Every behavioral change red-then-green with negative controls;
  every gate in §16-A–E demonstrated by transcript, not prose.

## 6. Risks (top 5)

1. `dbenv` policy surgery is the highest-blast-radius item: a
   mistake either re-opens loopback to production (security) or
   leaves tests Neon-bound (objective failed). Mitigation:
   design-before-code, negative-tests-first, prod-path refusal
   suite kept green throughout.
2. Classification scale (19 packages, hundreds of tests) tempts
   package-level hand-waving. Mitigation: the matrix is
   per-invariant with a named owner-test; unclassified = stage
   incomplete.
3. `SetVersion` may need production-scope authority beyond this
   mandate. Mitigation: §10's explicit either/or with an
   evidence-backed decision record.
4. The running/dirty release track can contaminate baselines.
   Mitigation: §2 gating + fingerprint-bound proofs (§7).
5. Time-box creep: this is a large mandate. Mitigation: stage
   gates are binary (evidence exists or stage is open); report
   per-stage completion, never a single big-bang finish.

## 7. What this plan needs from the owner

1. **Sequencing (blocking):** approve §2 as written (P7-0/P7-1
   read-only concurrent OK; P7-2+ gated on R10's `dev:test` leg
   filed), or direct otherwise.
2. **Scope confirmation:** P7-2's `dev:test` redefinition will
   retire the current Neon-bound `dev:test` semantics (moved to
   `dev:test:neon`). Confirm the release track has no further
   need of Neon-bound `dev:test` after R10 files it — else the
   plan must carry both names through a transition window.
3. Nothing else: task naming, evidence area, and stage order
   follow mandate + repo precedent and need no review cycle
   unless the owner disagrees.
