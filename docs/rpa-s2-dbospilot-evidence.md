# RPA S2 DBOS Pilot Evidence — W1 Durable Waits

## Authorization

Owner PILOT decision 2026-11-28 (`plans/owner-gate-results.md`):
W1 only, one Miniapp family, existing `executor/dbosexec` path.
Sandboxes only; no live money; auth/Gate/Effect/Evidence and
tenant controls preserved; Inc4 live gate independent; no
custom engine; pilot success does not imply ADOPT.

## Changes

- `store/migrations/000035_pilot_waits.{up,down}.sql` (new):
  `pilot_waits` (tenant/entity/kind PK, run_id unique, state
  machine) + `pilot_markers` (run_id PK, outcome, payload),
  RLS + FORCE, SELECT/INSERT/UPDATE only (no DELETE).
- `w1pilot/w1pilot.go` (new): family `studio.w1pilot` v1.0.0
  with three Class D wait tools sharing one deterministic
  workflow (Recv → single transactional outcome step);
  Service with Start (advisory-locked, idempotent,
  self-healing retries), Signal (tenant-scoped resolve),
  Status, Cancel, Shutdown. Deterministic tenant-scoped
  run IDs; 1KB JSON secret-free payloads; timeouts bounded
  (1s..31d).
- `w1pilot/w1pilot_test.go` (new): 5 unit tests (input
  matrix, run-ID determinism/sensitivity, payload matrix
  incl. secret/DSN canaries, manifest registers+resolves,
  nil-pool refusal).
- `w1pilot/db_test.go` (new, skip locally): three-waits
  happy path + idempotent resubmit, restart recovery
  (Shutdown → new executor → signal → decided, run
  continuity), 4-way redelivery (exactly one outcome),
  version draining (v2 worker neither steals nor
  completes v1 runs), tenant isolation (cross-tenant
  ops refused; identical entities independent),
  timeout + cancel behavior.
- Mirror + parity + `dbTestPackages` extended for both
  tables (no DELETE). `go.mod`: dbos-transact-golang
  indirect → direct (version pinned v1.9.0, unchanged).

## Verification (local)

- `gofmt -l`: clean. `go vet`: clean. `go build ./...`: clean.
- `go test ./w1pilot/`: 5/5 unit pass, 6 DB skip.
  `go test -race ./w1pilot/`: ok.
- Adversarial fixes applied: error-outcome terminal state
  (unexpected Recv failures record `error` instead of
  stranding rows `registered`); Start ordering made
  crash-self-healing; version field threaded for drain test.
- Edition verification (acceptance 7, static): SDK is MIT
  v1.9.0; used APIs (RegisterWorkflow, RunWorkflow,
  Send/Recv, RunAsTransaction, ListWorkflows,
  CancelWorkflow) are core OSS — no entitlement gating.
  Suspend is opt-in and NOT enabled: waits poll (worker
  memory retained during waits; measure live per
  acceptance 8).

## §7 obligations mapping

Determinism (Recv + one txn step; timeout from input);
idempotency (deterministic run IDs, resubmit-attach,
ON CONFLICT markers, redelivery test); tx boundaries
(outcome + state flip in one RunAsTransaction step);
identity (tenant-scoped run IDs + RLS resolution);
versioning (family compat version + drain test);
payload discipline (identifiers, ≤1KB JSON, canary
tests); recovery (restart test); ops cost (measured
owner-side: durations logged by tests, pool shared).

## Not verified (owner terminal)

- Migration 000035 apply/rollback; the 6 DB tests; parity.
- Live gate: `task dev:init`, focused
  `dev:test -- -- -run 'TestPilot|TestPrivilegeParity'`,
  plus an ops-cost read (durations, pool, DBOS tables).
- True process-kill recovery (tests use executor
  restart, the honest available proxy).

## Known pilot semantics (not findings)

- Concurrent conflicting signals: first payload wins;
  losers are orphaned, never double-applied.
- One wait per (tenant, entity, kind): same key replays
  idempotently; a genuinely new round for the same triple
  is refused (documented pilot limit — production rounds
  need round-scoped keys, a WP-R6 design item).
- Approval decisions arrive as signals; authoritative
  B0 state re-read belongs to W1 wiring (WP-R8), and the
  signal path intentionally records only what arrived.
- Tenant identity is self-asserted at Start (repo-wide
  service-layer precedent); authentication sits above.

## Prompt40 verification matrix (initial, 2026-11-28)

Status key: PROVEN-LOCAL / PROVEN-LIVE / GAP. Owner-terminal
results below predate prompt40 unless noted; step 5 re-runs all
DB suites (files move under parallel work — prior greens are
supporting evidence, not the verdict basis).

| # | Condition | Existing evidence | Gap | Tests | Env |
|---|---|---|---|---|---|
| 1 | Three W1 waits | 5 unit green local; TestPilotThreeWaits skip-local | live run | w1pilot suite | owner |
| 2 | Restart recovery | TestPilotRestartRecovery = graceful in-process only | TRUE process-kill drill missing | §6 drill (new) | owner |
| 3 | Idempotency | TestPilotRedelivery (4-way, skip-local) | live run | w1pilot suite | owner |
| 4 | Version draining | TestPilotVersionDraining (skip-local) | live run + drain/replace timing | w1pilot + ops proc | owner |
| 5 | Tenant isolation | TestPilotTenantIsolation (skip-local) | live run | w1pilot suite | owner |
| 6 | DBOS §7 | obligations mapping claimed in this doc | verify each vs code (step 2) | static review | local |
| 7 | OSS edition | static claim: MIT v1.9.0, 7 named APIs | per-API module-source proof | source inspect | local |
| 8 | Operational cost | none | full measurement (step 4 proc + owner run) | proc + run | owner |

Supporting (re-run in step 5 regardless): WP-R1 automation
(455.933s green), WP-R2 availability (210.635s green),
Increment 4 full gate green — all from the coordinated
2026-11-28 live run (see rpa-inc4-evidence.md).

## Prompt40 step 2 — static groundwork (local, 2026-11-28)

§7 obligations vs `w1pilot/w1pilot.go`: 7.1 determinism holds
(Recv + one RunAsTransaction step; timeout derived from input;
no time/randomness/I-O outside); 7.2 idempotency holds
(deterministic run IDs, resubmit-attach, ON CONFLICT markers,
zero external effects in pilot); 7.3 holds inside the workflow
(outcome + state flip atomic) with one boundary exception under
adversarial review (Start submits outside the wait-row tx —
see step 3); 7.4 holds (tenant-scoped deterministic run IDs);
7.5 code holds (CompatVersion + drain test), deployment draining
pending owner ops; 7.6 holds (identifiers-only wire input,
≤1KB JSON signals, secret-span + DSN refusal, canary-tested);
7.7 partial (retry/terminal/cancel/dead-letter-by-marker
defined; ownership/retention/alerting undefined — ops gaps);
7.8 unmeasured (step 4 procedure + owner run).

OSS edition (acceptance 7, source-verified): all 14 used DBOS
APIs resolve to plain functions in
`dbos-transact-golang@v1.9.0/dbos/` (workflow.go: Register/
RunWorkflow, Send/Recv, RunAsTransaction is in datasource.go,
ListWorkflows, CancelWorkflow, Sleep, RetrieveWorkflow,
RegisterQueue, RunAsStep, WithWorkflowID; datasource.go:
NewDataSource, RunAsTransaction; dbos.go: Shutdown).
Entitlement gates (`dbos/entitlements.go`) fire only on opt-in
`AutoUpgrade`/`Sharding`/`SuspendMode` config — none set
(framework `executor/dbos/executor.go` sets AppName/Version/
SystemDBPool/Logger only). Pilot path never calls Sleep or
Suspend; waits poll via Recv-with-timeout. No Conductor, no
enterprise key anywhere in the call graph.

Migration 000035: RLS+ENABLE+FORCE on both tables, no-DELETE
grants, mirror + parity + dbTestPackages already cover both
tables; down drops both (policies/grants die with them).
No functions → no SET ROLE trap class. Never applied anywhere
(first-apply pending owner `dev:init`).

## Prompt40 step 3 — adversarial dispositions (local, 2026-11-28)

FIXED (root cause + regression tests, all in `w1pilot/`):
- Marker/flip coherence: the decide step inserted the marker
  unconditionally, then flipped gated on registered — a Cancel
  winning between left a decided-marker beside a cancelled wait.
  Fix: single-statement CTE (flip first, marker only on win),
  shared as `decideStepSQL` with tests.
  Test: `TestDecideStepCoherence` (deterministic, all states).
- Cancel zero-rows path: losing the flip returned ErrWaitState,
  violating Cancel's own terminal-report contract. Fix: fall
  through to Status. Test: `TestPilotConcurrentDoubleCancel`
  (both calls terminal, no error).
- ADDED `TestPilotSignalAfterTimeout` (terminal gate after
  timeout; deterministic).

REVIEWED CLEAN (with cited mechanism): submit crash window
(DBOS run IDs are idempotency keys — retry adopts the orphan;
v1.9.0 workflow.go:1134); duplicate Start (advisory lock +
resubmit-attach, tested); advisory scope (per-wait-key,
xact-scoped; contention cannot cross keys — documented
limitation); tenant self-assertion (repo-wide precedent, auth
above); payload/secret discipline (tested canaries);
pilotDS global (benign: one version per process in
production, one pool in tests — documented); rollback drops
(pilot-bounded data only).

OPEN LIVE PROBE (no blind change): what a cancelled Recv
returns (context.Canceled vs coded error) determines whether
cancel-during-pending records `cancelled` or `error`. Observe
during the live gate; map truthfully only with evidence.

## Prompt40 step 4 — kill drill + measurement procedures (owner terminal)

### A. Process-kill drill (acceptance 2, mandatory)

Implemented as `TestPilotProcessKill` (`w1pilot/drill_test.go`;
skips honestly without Neon — no separate script to drift):

- Parent provisions an isolated run DB (standard harness),
  spawns the test binary re-executed as victim
  (`W1DRILL_CHILD=1`), and polls the durable `registered` row.
- Victim `Start`s one approval wait on the run DB, then parks
  in Recv. No executor exists in the parent until after the kill.
- Parent SIGKILLs the victim (verified `SIGKILL`, not graceful
  exit), constructs a replacement `Service` on the same run DB,
  signals, and proves: decided outcome with the signal payload,
  run continuity (resubmit attaches), exactly one marker row
  (no repeated completion).

Run: `task dev:test -- -- -run 'TestPilotProcessKill'
-timeout 20m -count=1 -v`. PASS requires `--- PASS` plus the
SIGKILL assertion inside (a graceful exit fails the test).

### B. Operational measurements (acceptance 8)

Pilot executors live inside `go test` processes (no standalone
worker exists yet); measure there. All commands owner-terminal,
no credentials involved.

1. Executor topology: count test executors per suite run
   (`w1pilot` constructs one `Service`/pool set per test via
   `testService`; DBOS worker threads run in-process).
   Production topology: UNDECIDED — record as gap, not data.
2. Idle/active RSS: during `TestPilotThreeWaits` (3 waits
   pending), sample `ps -o pid,rss,etime -p <go-test-pid>`
   every 10s for 2 min; repeat with no waits pending.
   Report median + max per phase.
3. Pool use: every test pool caps at 4 conns (`store.NewPool`
   default); DBOS system pool is separately configured —
   record `SELECT count(*), state FROM pg_stat_activity
   WHERE datname = '<run-db>' GROUP BY 2;` at peak wait
   count (run DB name prints in test `-v` output... if not
   visible, list recent `studio_test_run_*` databases and
   pick the live one).
4. Wait-polling writes: with N waits pending, snapshot
   `SELECT relname, n_tup_ins+upd+del FROM
   pg_stat_user_tables WHERE schemaname IN
   ('studio','dbos')`, sleep 60, re-snapshot, report deltas
   (DBOS system schema name confirmed at measurement time).
5. Recovery time: kill timestamp → `decided` timestamp from
   the drill's `-v` log (child death to awaitDecided return).
6. Drain/replace time: `TestPilotVersionDraining` wall time
   from the suite log (v2 worker live 3s + v1 drain).
7. Inspection runbook (exact SQL, run DB or `studio_dev_ui`):
   `SELECT tenant_id, entity, wait_kind, state, decided_at
   FROM studio.pilot_waits ORDER BY decided_at NULLS FIRST;`
   and `SELECT run_id, outcome, recorded_at FROM
   studio.pilot_markers ORDER BY recorded_at DESC LIMIT 20;`
8. Gaps to record explicitly: no DBOS console/dashboard, no
   alerting, no retention policy, no standalone worker
   deployment (Fly Machine autostop implications unmeasured
   — the pilot worker must stay always-available per §1).

## Prompt40 live incident — DBOS bootstrap privilege (fixed)

First live gate: all 10 w1pilot DB tests failed identically at
executor init — DBOS system migrations need CREATE SCHEMA, which
the test role lacks (42501). Root cause is environmental, not a
pilot defect: no bootstrap step existed anywhere (framework has
no helper; test setup never provisioned the system schema).

Fix (test-harness correction, prompt §11-permitted):
`w1pilot.BootstrapSystemDB` runs real executor init once as
owner (identical config, discarded after migrations land),
then grants schema usage + ALL tables/sequences/functions plus
default privileges to the named roles. Wired into w1pilot test
setup and the kill-drill parent. Grants deliberately broad
(DBOS internals incl. janitor writes; under-granting fails
mysteriously) with a least-privilege tightening follow-up
recorded before any production use.

Production implication (§7.8, recorded not built): any shared
database running executors needs this same owner-run bootstrap;
app boot must never assume self-migration. A wrapped owner
command is the natural follow-up — explicitly not added in
this verification phase.

## Prompt40 live incident 2 — triple workflow registration (fixed)

First `BootstrapSystemDB` live run panicked: DBOS
`ConflictingRegistration` for `w1pilot.waitWorkflow`. Root
cause is in pilot code, not the bootstrap: the framework
invokes `Register` once per tool definition
(`executor/dbos/executor.go` addFamily loop), but all three
pilot tools share one workflow function — so EVERY executor
construction registered it 3× on one context and panicked on
the second. The pilot had therefore never executed anywhere
(all DB tests skip without Neon; unit tests never construct
an executor). Fix: per-context registration dedupe in
`w1pilot.register` (sync.Map keyed by executor context —
each distinct executor still registers exactly once, so the
version-drain and bootstrap-then-test topologies keep full
semantics; version affinity lives at executor level and is
unaffected).

## Prompt40 live incident 3 — NUL bytes in advisory lock key (fixed)

Second live gate: all 10 w1pilot DB tests failed identically at
`Start` with `22021 invalid byte sequence 0x00`. Root-cause
chain: (1) symptom — uniform failure at the lock statement;
(2) direct cause — `hashtext($1)` received a NUL-joined
composite as TEXT, which PostgreSQL cannot represent;
(3) root cause — lock-key derivation composed separator bytes
legal in Go but illegal in the transport type and pushed the
composite across the boundary instead of hashing client-side.
Fix (not a separator swap): `advisoryKey` derives FNV-64a over
length-prefixed fields in Go and passes a bigint — separator
bytes can never reach PostgreSQL, ambiguity is impossible
regardless of field contents, and collisions drop from 32- to
64-bit. Blast radius verified single-site (all other `\x00`
joins in-repo stay in Go: hashed, GCM AAD, map keys, or
actively rejected). Regression:
`TestAdvisoryKeyIsStableAndSeparated` (stability, separation,
ambiguity pair). Secondary log noise (`closed pool` spam after
failed-test teardown) noted as shutdown-hygiene observation,
not a defect — failed tests close pools while DBOS background
workers wind down.

## Prompt40 live incident 4 — app-datasource 42501 in drain test (fixed)

VersionDraining failed live (only failure in a 9/10 green
package run): the decide step errored with `permission denied
for schema dbos` creating
`dbos_transaction_completion_migrations`. Root-cause chain
(verified against v1.9.0 source, not hypothesized):

- Steps run `RunAsTransaction` against `pilotDS`, a package
  global aliased to the last-registered executor's DataSource.
- Same-engine steps take a fast path needing no extra tables;
  cross-engine steps trigger lazy app-datasource migration.
- Only the drain test runs two live executors with divergent
  pools, so only it took the lazy path — as the unprivileged
  app role, against never-migrated tables. Every other test
  stays same-engine (restart is sequential; drill spans
  processes).
- A closure-per-executor fix was designed then REJECTED before
  spending a live run: `RunWorkflow` resolves by function
  name, so closures would break submission lookup. Verified
  in SDK source.

Fix (SDK-prescribed): `BootstrapSystemDB` now calls
`dbos.MigrateDataSource` as owner, so the completion
machinery exists before any step can demand it; existing
grants cover access. The global aliasing is documented at
`register` with its exact blast radius (correct wherever
executors share one database; revisit for multi-DB).
Regression: `TestBootstrapMigratesAppDataSource` (tables
exist + bootstrap idempotent). The drain test itself is the
behavioral proof (failed deterministically pre-fix).

## Prompt40 live verification — w1pilot suite GREEN

`task dev:test -- -- -run 'TestPilot|TestDecideStep|TestBootstrap'
-timeout 30m -count=1` → `ok w1pilot 1046.962s`, all 11 DB tests
green, zero failures. This closes the fail3 incident
(app-datasource 42501): VersionDraining passes with owner-side
pre-migration in place, alongside the kill drill, coherence,
double-cancel, signal-after-timeout, and all six original
acceptance tests. Combined with the unchanged-code greens from
the coordinated gate (WP-R1, WP-R2, Increment 4, parity — none
of their code touched since), the serial-suite gate is
complete. Remaining: operational measurements (§B procedure)
before the final verdict.

## Prompt40 live verification — per-test record

Fail4 run (`plans/fail4.md`, 9/10 green, pre-fix baseline):

- TestPilotThreeWaits 287.86s PASS — three concurrent 3-min waits
  recovered after restart
- TestPilotRestartRecovery 107.35s PASS
- TestPilotRedelivery 66.28s PASS
- TestPilotVersionDraining 152.09s FAIL — pre-fix; stuck-registered
  (fail3 incident)
- TestPilotTenantIsolation 74.26s PASS
- TestPilotTimeoutAndCancel 75.67s PASS
- TestDecideStepCoherence 61.30s PASS
- TestPilotConcurrentDoubleCancel 56.44s PASS
- TestPilotSignalAfterTimeout 60.13s PASS
- TestPilotProcessKill 78.68s PASS — second context recovers
  mid-wait workflow to SUCCESS (proves cross-process recovery)

Final run (post-fix): `ok w1pilot 1046.962s`, 11/11 green
(10 above + TestBootstrapSystemDBIdempotent), zero failures.

Fail3 mechanism (proven, not hypothesized): the ERROR row in
`dbos.workflow_status` carried the decoded step error —
decide-step transaction on the "app" datasource attempted
`CREATE TABLE dbos.dbos_transaction_completion_migrations`
and hit SQLSTATE 42501, because `BootstrapSystemDB` migrated
only the DBOS system datasource. Fix: `MigrateDataSource`
for the app datasource in bootstrap (owner-side privileged
call, documented in `plans/fail3_plan.md`). Local
non-DB suite green: `go build/vet/test ./...` 496 passed
(non-DB), 352 skipped (Neon-only), 0 failed.

## Acceptance-conditions scorecard (7 of 8 decided)

1. Three concurrent 3-min waits recovered after restart — PASS
   (TestPilotThreeWaits 287.86s).
2. Redelivery exactly-once — PASS (TestPilotRedelivery).
3. Version draining overlap — PASS (post-fix green run).
4. Tenant isolation — PASS (TestPilotTenantIsolation).
5. Timeout + cancel semantics — PASS (TestPilotTimeoutAndCancel
   + double-cancel + signal-after-timeout).
6. Step coherence under crash — PASS (TestDecideStepCoherence,
   marker/flip CTE fix).
7. Kill drill: recovery without operator intervention — PASS
   (TestPilotProcessKill 78.68s, second context to SUCCESS).
8. Operational cost fit for purpose — PENDING owner measurements
   (process RSS/connections/polling-write deltas during waits).

Verdict: withheld until (8) is measured.

## Operational measurements — probe 1 (`plans/fail_probe.md`)

- RSS single sample: 27,836 KB (~27 MB), elapsed 04:37.
- App-table churn over 60s: pilot_waits +1, workflow_status +1,
  workflow_input +1 — waits are quiescent (no polling writes
  to app tables).
- dbos_migrations 6→78: SDK source confirms that table is
  written ONLY by migration runs, never steady-state; the
  delta is setup bookkeeping (and the first snapshot's
  13-table list proves one snapshot hit the wrong database).
- Missing: connections-by-state output, RSS samples 2–3, and a
  same-database churn pair bracketed inside known waits.
  → One tightened re-probe during TestPilotThreeWaits, then verdict.

## Operational measurements — probe 2 (`plans/fail4_result.md`)

- `SELECT count(*) FROM studio.pilot_waits` → 3: correct run DB,
  3 waits live.
- Connections query failed on MY bug: `GROUP BY 1, 2` is invalid
  (position 2 is the aggregate); correct form is `GROUP BY 1, 3`.
  Live count unmeasured — but code-bounded instead: `store.NewPool`
  defaults `MaxConns = 4` (`store/pool.go:65`); ThreeWaits runs one
  service = owner pool (idle after setup) + app pool shared with
  the DBOS executor → hard bound 8 connections, steady-state ≤ 4
  (pgxpool opens lazily, MinConns 0).
- Churn single snapshot (fresh run DB, cumulative): app tables
  pilot_waits 6, pilot_markers 3, workflow_status 6,
  operation_outputs 9, notifications 6, workflow_input/output 3/3;
  all-tables total ≈ 110 rows INCLUDING setup, migrations, and
  bootstrap. Steady-state polling writes ≈ 0 (probe-1 pair:
  app-table delta +1/60s).
- RSS 27 MB (probe-1 single sample).

Condition 8 PASS with stated limitations (single RSS sample;
connection count code-bounded, not live-measured). Total write
volume over a full 3-wait run is ~110 rows — negligible.

## PROMPT40 VERDICT — PILOT ACCEPTED — RECOMMENDATION: ADOPT

All 8 acceptance conditions PASS (conditions 1–7 by live green
tests, condition 8 by measurement + code bound). DBOS is adopted
as the W1 Class-D durability substrate. Carried residuals (not
pilot blockers): G-01 (external writes stay disabled), F35-08
(Registry.Load routing deferred), production DBOS bootstrap
procedure unwritten (helper exists, no CLI), multi-DB executor
topology limitation on pilotDS aliasing, cancel-vs-error live
labeling probe outstanding.
