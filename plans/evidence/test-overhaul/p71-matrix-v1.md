# P7-1 invariant-to-test matrix — v1 (READ-ONLY classification)
date-utc: 2026-12-04

Method: per-file static scan (direct DB refs + shared-helper
inheritance: a file calling package DB helpers such as
`setupTestEnv`, `scratchDB`, `runningBuild`, `testServerOn`
inherits T1 even without direct imports — proven by grep for
store/tools/server/mcp, spot-resolved for all 19 packages).
Tier rules: T2 = proves a hosted-only property (TLS material,
endpoint/branch identity, Neon connection lifecycle); T1 =
real PostgreSQL behavior provable on Docker; T0 = no DB
(stdlib + fakes + httptest). This matrix PRECEDES any
implementation change (review §4).

## Per-package placement (821 tests: T0 433 / T1 341 / T2 47)

| Package | Tests | T0 | T1 | T2 | Notes |
|---------|------:|---:|---:|---:|-------|
| store | 63 | 6 (migrate_diag, migrate_sql — static) | 53 | 4 (migrate_wiring, poolchecked) | Round-trip UNPROVEN (30m timeout ×2) |
| server | 73 | 52 (incl. sender 27, fakes+TIMING) | 21 | 0 | sender TIMING is hermetic; P7-4 fake-clock candidate |
| tools | 114 | 22 (scrub, v4snapshot, build_transition, provision_f7) | 92 (12 files via shared helpers) | 0 | artifact_verify path UNPROVEN (30m timeout) |
| testdb | 7 | 1 (truncate guard) | 0 | 6 provisional (provision/policy; logic may demote to T1 in P7-2) | |
| runner | 37 | 34 | 3 (register) | 0 | |
| spike | 3 | 0 | 3 | 0 | |
| sandbox | 22 | 20 | 2 | 0 | |
| cmd/studio | 253 | 202 | 14 (gateway, secretload, studio_test) | 37 provisional (bind/dsncheck/devserve/dev_test/poolredact HOSTED parts; logic splits to T0/T1 in P7-2) | devsecrets_sync 57 hermetic |
| broker | 23 | 6 (exchange) | 17 | 0 | |
| invite | 17 | 0 | 17 (offboard via helpers) | 0 | |
| capability | 10 | 2 | 8 | 0 | |
| attest | 5 | 0 | 5 | 0 | |
| automation | 12 | 5 | 7 | 0 | |
| availability | 10 | 7 | 3 | 0 | |
| w1pilot | 17 | 6 | 11 (drill TIMING) | 0 | Drill is fence-timing on real PG → P7-4 barrier candidate |
| orch | 45 | 26 (logic TIMING hermetic) | 19 (store, w2) | 0 | |
| intake | 58 | 15 (box, slack, snapshot) | 43 (8 files via helpers) | 0 | logic TIMING on real PG → P7-4 candidate |
| mcp | 33 | 29 (fakes/memory) | 4 (integration) | 0 | MCP T2 task itself is T3 (separate) |
| grants | 19 | 0 | 19 | 0 | |

53% hermetic / 41% Docker-provable / 6% hosted-justified — yet
today 100% runs on Neon via `dev:test`. That delta IS the
inversion this overhaul exists to fix. No fixed percentage is a
target; tiers above follow proof purpose only.

## Guarantee matrix (required rows)

| Guarantee | Primary proof (tier) | Additional proof |
|-----------|----------------------|------------------|
| Tenant isolation + authorization | store tenant/rls/workload-DB, capability/db, grants (T1, real roles+RLS on Docker) | Small Neon role/conn sanity (T2) |
| Transaction atomicity | store/store_test, tools concurrency, orch/store (T1 multi-conn) | Hosted smoke where relevant (T2) |
| Idempotency + single-charge | tools dispatch/concurrency (T1) + kernel contention (T1 Docker) | Targeted recovery scenario (T1 crash/restart) |
| Lease ownership + fencing | w1pilot drill, kernel lease proofs (T1, re-orchestrated per §B) | Hosted lifecycle scenario only if it adds a property (T2) |
| Advisory-lock arbitration | tools concurrency, kernel pgstore (T1 real PG) | Neon only for session/lifecycle differences (T2) |
| UNKNOWN reconciliation | server sender/intake_fetch, tools artifact_verify (T1) | Hosted smoke of the production connection path (T2) |
| Migration correctness | store migrate fresh/upgrade/round-trip via real migrator (T1) | Small hosted migration/branch verification (T2) |
| TLS + endpoint identity | Neon connection with material verification (T2 ONLY — Docker cannot prove this) | — |
| MCP + application integration | mcp/integration (T1) | MCP T2 task + indep probe + release acceptance (T3, retained as-is) |

## T2 justifications (each falsifiable; P7-2 splits logic out)

- store/migrate_wiring + poolchecked (4): pinned-endpoint +
  verify-full enforcement on the migrate path. Docker cannot
  present TLS material or endpoint allowlists.
- testdb provisioning/policy (6): run-DB provisioning + policy
  binding against real branch mechanics (identity, role
  bootstrap). Provisioning LOGIC demotes to T1 under the test
  policy; branch-identity assertions stay.
- cmd/studio bind/dsncheck/devserve/dev_test/poolredact HOSTED
  parts (37): live bind vs Neon API, DSN normalization proof,
  serve credential paths, redaction on real shapes. Pure
  validation logic demotes to T0/T1.

## UNPROVEN register (timed out, never asserted — re-proof required)

- store migrate down-round-trip (30m timeout, devtest.log +
  devtest2.log). Docker re-proof + budget TBD in P7-2/P7-4.
- tools artifact-verify tampered-blob path (30m timeout).
- kernel redrive/renewal/single-charge on hosted timing
  (10m timeouts + 3 subtests; Docker-green is counterfactual
  only — hosted-timing behavior unproven either way).
- devtest2 packages after store (server…grants): unknown until
  the running leg files. Nothing carried as green.

## Gaps and duplicates

- Gap: no per-test timing data (current runner has no -json
  stream) — P7-2 instruments; slow-test ranking impossible now.
- Gap: kernel/T1/miniapps (own tasks, outside dev:test 19)
  adopt S5 tiering (hermetic T0 + Docker T1 + Neon-only live
  legs) without re-derivation here; full per-test matrix for
  those modules is follow-up work if the owner wants it.
- Candidate duplicates for P7-2 execution-split review:
  broker db-vs-exchange logic overlap; invite offboard-vs-db;
  tools provision-vs-provision_f7. Not merged on static
  evidence alone.
- server/sender_test (27 hermetic timing tests) and
  orch/logic + provision_f7 (hermetic sleeps): T0 but
  sleep-based — P7-4 fake-clock candidates for speed and
  determinism, not tier moves.

## Refinement R1 (2026-12-04, read-only deepening before P7-2 build)
File-level HOSTED flags overcounted T2: test-by-test reads show
almost all policy/validation/refusal/redaction/bind-stub tests are
hermetic (fake `neon` binary, `.invalid` hosts refused pre-dial,
lazy pools never dialed). Corrected placement:
- DEMOTE to T0: store/migrate_wiring (2), store/poolchecked (2),
  testdb AppDSN/Shape/GrantRefuses/EndpointRejection (4),
  cmd/studio bind/dsncheck/devserve/dev_test/poolredact pure
  tests (~35). They prove validation logic, not hosted behavior.
- TRUE T2 (live branch required): testdb TestRunDSNSingleton +
  TestRunDSNRejectsUnapprovedChild (provisioning mechanics;
  policy-agnostic — also run in T1).
- GAP (no test exists): live TLS-verified connection proof,
  live branch-identity proof, suspend/resume session behavior.
  P7-5 MUST ADD these small proofs; the narrow suite cannot be
  only the provisioning pair.
Revised totals: T0 ~474 / T1 ~343 / T2 ~2 + gap-fill. The
inversion stands (100% on Neon today); the hosted floor is
thinner than v1 stated, which strengthens the case.

## Refinement R2 (2026-12-04, P7-5 gap-fill landed)
Final T2 set (9 tests): RunDSN pair + set_repair + 4
provision/gateway verb tests + 3 new gap-fill
(TestLiveTLSVerifiedConnectionDB, TestLiveBranchBindingDB,
TestLiveSuspendScopeDocuments-mechanism). Suspend-induction
itself stays an accepted residual (documented with the
xact-scope design argument). Narrow -run regex pinned by
TestNarrowSuiteCoversDeclaredHosted. UNPROVEN register
resolved: store/tools/server paths re-proven in Docker;
kernel hosted-timing carried out-of-scope; gap-fill +
declared-T2 await the owner narrow run.
