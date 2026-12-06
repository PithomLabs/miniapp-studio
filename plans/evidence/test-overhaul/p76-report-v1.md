# P7-6 final verification report — v1 (§16-E)
date-utc: 2026-12-04

## 1. Verdict: COMPLETE — overhaul delivered and proven

All P7-0–P7-6 acceptance gates are supported by on-disk
evidence below. The local Docker gate is green and stable,
the narrow hosted suite is green on live Neon, refusal paths
are demonstrated, and quarantines are empty by mechanism, not
by assertion. R10 remains independently BLOCKED (see §12).

## 2. Implementation changes (complete list)
- dbenv: typed-kind policy (localTest marker, LocalTestPolicy,
  IsLocalTest, RequireNeon), disjoint CheckEndpoint paths,
  TLS/plain PoolConfig branch, binding kind field,
  MigrationFingerprint.
- testdb: local-binding honor (file-first, Neon fallback),
  template clone path with fail-closed verification,
  TruncateConversationTables single source (P7-3 carry-in
  from R10), catalog closure probe, gap-fill live proofs,
  live negative controls (version, TLS, closure, template).
- store: RequireNeon in NewPoolChecked; MigrateOnce caller
  confinement guard; fresh-path retention guard; local
  reference confinement guard; set_repair T2: skip.
- cmd/studio: local runner (lifecycle, fingerprint, proof,
  endpoint guard, skip gate, lanes, reap), neon verb
  (preflight, proof verification, narrow suite, transcript),
  legacy executor preserved behind it, dsncheck/init/migrate
  RequireNeon, T2: skips for verb tests, stub-sleep 5s→1s ×2.
- Test fixes at root cause: CHECK trio (dual timestamps),
  stale model contract (D1), endpoint-child env strip,
  poll-once second rollover.
- Tasks: check/test/test:focused/test:neon/test:release cut
  over; test-full retired. Docs: AGENTS.md + README gate rows.

## 3. Test counts (final Docker proof localgate-*-p2073207)
- Local: 960 pass / 0 fail / 19 skip / 19 pkgs / 125s.
  Skips: 11 sandbox toolchain (explicit reasons) + 8 T2:
  declared-hosted (run in the narrow suite, not absent).
- Race: 959/0/19, zero data races, 210s.
- Narrow hosted (owner, 2 runs): 9/9 green (provisioning,
  TLS 1.3 verified, branch binding, suspend mechanism,
  set_repair, 4 verb tests).
- Repetition: stub timeouts 10x, gateway 10/10 fresh,
  poll-once 10/10 fresh, testdb 3x fresh. No flakes.

## 4. Exact commands
- `task dev:check` / `task dev:test` / `task dev:test -- --race`
- `task dev:test:focused PKGS='./x/...'` / `task dev:test:neon`
- Module race preserved: kernel:test 5/5, t1:test 15/15,
  mompop:test 10/10, mcp:test ok.

## 5. Transcripts
plans/evidence/test-overhaul/: p70/p71(+R1+R2,CSV)/p72(+design)/
p73/p74(+setversion-item)/p75 logs, localgate-*/proof.json +
go-test.jsonl (7 runs), neon-20261205T013546Z.log.

## 6. Before/after (measured only)
- Legacy Neon full gate: NEVER completed (30m timeouts ×4+,
  hours burned, Ctrl-C'd twice). No green baseline exists and
  none is claimed — the before-state is "red by timeout".
- Local gate: 960/0/19 in ~120s, reproducible (4 consecutive
  greens: 958, 957, 960, 959-race).
- Provisioning: 18.3s → 7.4s migrate-phase (template 0.9s;
  remainder is genuine migration tests + converge checks).
- Slowest pkgs: tools 20s, testdb 19s (live negative controls),
  studio 17s, w1pilot 17s (lifecycle proofs), server 16s.
- Hosted: 821-test monolith (hours, timeouts) → 9 narrow
  tests (~7 min owner run).
- Diagnosis: unstructured text → proof record (counts, first
  error, slowest 20, reasoned skips) + full transcript.
- Environmental caveat: R10 Neon legs ran on a pathologically
  slow endpoint (161–421s suites); local numbers measured
  uncontended. The comparison is across substrates BY DESIGN
  (that is the overhaul); absolute speedups should be quoted
  with this note.

## 7. Cleanup proof
- Ctrl-C mid-gate: container reaped synchronously, run dir
  removed, partial proof preserved with exit 1 (reproduced
  after fixing a reap race with sync.Once).
- Reaper selectivity (live): 60-min-old run DB dropped,
  fresh run DB + self + non-run DBs (kernel, sb5_*) untouched;
  staged fixture removed; steady-state single fresh DB noted.
- No unrelated databases or user data altered (verified by
  cluster inventory before/after).

## 8. Outstanding hosted evidence
- Narrow 9/9 filed (transcript + tails). Nothing further
  hosted is required by P7.
- R10's mcp:t2 + kernel disposition + release verdict are a
  SEPARATE track, still open (see §12).

## 9. Production follow-ups (tracked, not waived)
- SetVersion unbounded commit (p74-setversion-item-v1.md):
  specified, unimplemented, needs its own mandate.
- Kernel hosted-timing tolerance: pre-existing, out of P7
  scope, still blocks v0.1.0 GO.
- Suspend-induction per se: accepted residual with mechanism
  proof + design argument (recorded in-test).

## 10. Status ledger (final)
- PASS: 960 local + 9 narrow hosted + all refusal/negative
  controls + module race gates.
- FAIL: none open.
- UNPROVEN: kernel hosted-timing behavior (carried); true
  suspend-induction (accepted residual).
- UNRUN: nothing in P7 scope (all 19 pkgs + narrow suite ran).
- QUARANTINED: none (registry empty by validation, not fiat;
  T2: skips are hosted-lane, all executed).

## 11. Adversarial review (P7-6, structural only)
Five findings, all fixed in-stage with regression coverage:
shared-container collision → per-process names; mid-run tree
drift → post-run fingerprint re-verification; MigrateOnce
caller split → confinement guard; proof-dir timestamp
collision → pid suffix; evidence-churn voiding proofs →
inputs-only fingerprint matcher (found live by an owner
refusal). No remaining structural blockers found in the 8
review areas; w1pilot/DBOS timing and store migration costs
recorded as intentionally preserved, not deferred defects.

## 12. Boundaries honored + release status
- 180+-entry dirty tree preserved (read-only git throughout;
  no clean/reset/stash); prior evidence untouched (new
  test-overhaul/ area); K1–K8 + T1 catalogue untouched
  (verified: no kernel/t1 production diffs in P7 stages);
  no second execution authority (one runner, one policy
  type); SetVersion unimplemented as decided; agent-side
  Neon access zero in P7-6 (one pre-existing owner run
  verified, none initiated); no commit/tag/push/deploy.
- R10 REMAINS INDEPENDENTLY BLOCKED: kernel timing decision,
  mcp:t2 leg, and release verdict are untouched by this
  overhaul. P7-6 completion authorizes nothing beyond itself.
