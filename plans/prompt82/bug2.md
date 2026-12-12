v3 run finished: stamp/dbcheck PASS, T2 exit 201 (53 top-level PASS, 2 FAIL, and shard 2 hit its 600s ceiling), decision1 exit 201 (8m panic). Below is a paste-ready architect prompt grounded in the exact transcript failures, with the latency fix folded in as a design task. No files changed (plan mode).

---

## Architect prompt (copy/paste)

```
You are the reviewing architect (independent of the implementer) for Miniapp
Studio v0.2.0. Diagnose the remaining G6 hosted-acceptance failures below at
root cause and specify fixes. DO NOT write code — return diagnosis + fix
specification for the implementer. Inspect source, call paths, and transcripts
yourself; do not trust summaries.

NO BAND-AIDS (hard rules):
- No timeout inflation without a measured duration model per test/leg.
- No added sleeps, retry-until-pass loops, or poll-forever waits.
- No weakened/skipped assertions; on Postgres, no skip-to-green.
- No "raise the budget and rerun" as a fix for correctness failures.
- Fixes land at the owning component (production code if production defect),
  with screen–deterministic regression tests (barriers/fault seams, not sleeps).
- Every fix must be locally reproducible RED before the fix: the hosted runs
  take ~1h from the owner's network (Manila→us-east-1, ~200ms RTT, measured
  ~53s avg per pgstore test vs ~1s local). Require a latency-injection seam
  (e.g. delayed/fault-injecting store wrapper) so each failure reproduces on
  local Docker PG18 in seconds. State the repro per failure.

CONTEXT
- Worktree: /home/chaschel/Documents/go/worktrees/studio-v02-impl, branch
  vision/v02-impl. Relevant commits: Fix1 f50ba62 (deadline-ownership capture
  in kernel/minirun/batch.go runItem), Fix2 e2ab614+4c608f9 (deterministic
  timing fixtures), Fix3 d517a1b (sequential T2 shards, scripts/kernel/
  shards.py + shards.json, exact-set guard, 600s/shard), Fix4 0aa22d2
  (decision1 bounded 60s op contexts + stage timing), pin curate 5015ee0,
  evidence d0586f0. HEAD after those: d0586f0. Local gates green:
  framework:check EXIT 0 (kernel 208/54/7, P7 257/0/3).
- Hosted transcripts: plans/evidence/v0-2-0-impl/hosted/neon-03-kernelt2-rerun-v3.log
  and neon-04-decision1-v3.log (v2 transcripts likewise, suffix -v2).
- Standing constraints: sequential shards only (no parallel Neon), exact-set
  coverage guard retained, PG18 only, Neon sole hosted PG, zero-CLI (owner
  attests branch inside the picker; DSN value never logged/typed), secrets
  never in transcripts/Fly config/logs.

V3 RESULTS (owner-terminal picker run, same attested branch)
- stamp PASS, dbcheck PASS.
- kernel:test:db exit 201: 53 top-level PASS, 2 FAIL, all 7 shards attempted.
- live:decision1 exit 201: durable package panic at 8m0s; river suite never ran.

FAILURES TO DIAGNOSE (verbatim signatures)
1. TestItemSingleChargePostgres (31.23s) — first-ever Neon execution:
   - fire-then-fence (8.49s): compose.go:489 "pg: winner charges = 0"
     (single-charge guarantee: exactly-one winner charge expected).
   - fence-before-start (9.95s): compose.go:585 "lookup: kernel: no such
     idempotency claim" (fence path cannot find the claim it must fence).
   Questions: claim visibility/ordering protocol in pgstore under 200ms RTT?
   Handler-start signaling race across RTT? Fence-before-start setup relying
   on read-your-writes that the store doesn't guarantee? Genuine fencing
   defect in kernel/pgstore or kernel/minirun claim lifecycle?
2. TestBatchBoundsPostgres (127.82s) — two subtests, both deadline semantics
   AFTER Fix1 (note item-deadline-owns-first, fast-handler-delayed-proof and
   fence-loss-precedes now PASS):
   - overall-timeout (12.61s): bounds.go:334 resumed={Total:2 Completed:0}
     err='batch "ott-pg-1" item "i-0" held by another driver (redrive)'.
     Scenario: PG caller-cancel mid-handler, then redrive/resume expects the
     aborted claim released. Questions: who releases the claim on abort, on
     what clock/lease, and may resume contend with a still-dying driver?
     Is promptly-released-on-abort required, or must redrive wait/backoff on
     a lease the aborted driver will never renew? Which is the contract?
   - parent-deadline-wins-noncooperative (4.02s): bounds.go:493
     err='batch "pdw-1" exceeded its run deadline (MaxDuration 1m0s), want
     caller-deadline semantics (context.DeadlineExceeded)'. Note the 60s
     MaxDuration erroring after only 4.02s elapsed. Questions: what anchors
     runDeadline/MaxDuration (client start, claim row timestamp, DB clock)?
     Is there client↔DB clock skew (server timestamps vs client deadlines)
     under Neon? Full precedence table needed: parent ctx vs item timeout vs
     batch MaxDuration — who owns classification in every pairwise/tie case,
     and is BatchTimeout ever correct here?
3. Shard 2 duration-model failure: shard 2 hit the 600s ceiling
   (FAIL 600.023s) with TestOrderingEnforcedPostgres/batch-swallow-aborts
   still running (49s at cap); only 7 top-level tests completed in that
   shard. Bins were derived from v2 transcript durations (greedy ≤480s) plus
   14 never-run tests distributed by count. Questions: rebalance bins from
   v3 measured durations (+uncertainty margin for unknowns)? Per-shard
   ceiling still 600s — is that principled? Should unknown-duration tests
   get isolated/bounded first runs? Does the duration model belong in the
   shard manifest as data?
4. live:decision1 (t1/durable) cumulative-timeout: panic 'test timed out
   after 8m0s', running TestLiveRuntime_CancelAndFence (15s at cap) blocked
   in AuditSink.Append (kernel/pgstore/pgstore.go:215, via
   t1/durable/runtime.go:239 auditEvent ← Create:270 ←
   runtime_live_test.go:318), pgx Read. So the suite burned ~465s across
   earlier tests (each op bounded at 60s does not bound the sum), then hit
   the cap mid-test. Transcript is non-verbose: only 1 stage-timing line
   survived — Fix4's [timed] stage logs use t.Logf and were lost. Questions:
   (a) leg observability: run -v or -json so progress/stage timing survives
   a panic? (b) budget model: shard the durable suite like T2, raise package
   timeout on measured data, or same-region execution (below)? (c) is
   synchronous audit-append inside Create's tx a production latency concern
   at 200ms RTT, or test-only? (d) confirm TimerSweepWakes passed in v3
   (non-verbose transcript hides per-test results) — say what evidence
   would settle it.

5. LATENCY ARCHITECTURE (folded-in fix — design required): hosted legs from
   SE Asia pay ~200ms/RTT × hundreds of sequential round trips per test
   (~53s avg pgstore test, ~465s+ durable suite) vs ~1s local. A same-region
   runner pattern already existed: task kernel:test:db:neon → 
   scripts/fly/dispatch.sh created an ephemeral Fly iad machine, injected
   the Neon DSN at dispatch, ran sharded T2 there (~45m ceiling, 4 shards),
   destroyed the machine. It is BROKEN in this repo: dispatch.sh sources
   scripts/mompop/kernel-shards.sh, which no longer exists here (moved out
   with the mompop app). Design the in-repo replacement:
   - Reuse scripts/kernel/shards.py + shards.json (exact-set guard) — no
     parallel reimplementation; port/adapt dispatch to consume them.
   - DSN attestation: only the picker-attested branch (owner-confirmed in
     task g6:hosted-neon flow) may be used; DSN flows bind-file/picker →
     ephemeral machine at dispatch time only. Never stored in Fly app
     config/secrets config files in git, never logged, machine destroyed in
     all paths (verify cleanup on failure). Owner still runs ONE task.
   - Which legs move same-region: kernel:test:db (T2) and live:decision1?
     Fly legs (od5prove/sprite-smoke) remain blocked on credentials/TTY —
     out of scope except to note dependencies.
   - COMPARE alternatives with numbers: (i) same-region runner in iad;
     (ii) attested branch in a closer Neon region (e.g. ap-southeast-1) —
     what does that do to acceptance topology claims vs us-east-1 prod
     region?; (iii) accept ~1h direct runs with rebalanced shards +
     sharded decision1. Recommend one; state cost/risk/owner approvals
     needed (Fly machine creation is a privileged op — who runs it).

DELIVERABLE (per failure 1–4, and a section for 5):
- Verdict: production defect / test-fixture defect / harness-budget /
  environment-latency — with mechanism, citing file:line.
- Discriminating evidence: what to observe (transcript lines, queries,
  local latency-injected repro) that confirms/refutes each hypothesis.
- Fix specification at the owning component + regression test spec
  (deterministic, latency-injected, red-before-green locally).
- Duration model where budgets are involved (measured numbers, margin rule).
- Acceptance gates: local suites + framework:check + hosted rerun criteria
  (which legs, what pass/fail pattern closes it).
- Explicit non-goals and anything needing owner decision.
```

---

## Execution plan after the architect replies

1. **Implement per spec, red→green locally** — each failure gets a latency-injected local repro first (delayed store wrapper against Docker PG18), failing before the fix, passing after. No Neon reruns until local repros are green.
2. **Fix deadline semantics as one coherent change** if the architect confirms a precedence-table defect (parent/item/MaxDuration + clock anchoring) — single owning component (`kernel/minirun` ± `kernel/pgstore`), full pairwise test matrix.
3. **Rebalance/repair harness budgets from v3 measured data** — shard bins regenerated with margin for unknowns; decision1 leg gets `-v`/`-json` observability + sharding or budget per the spec. Exact-set guard must still enumerate 58/58 T2 tests.
4. **Restore the same-region runner in-repo** (if architect recommends it): port `dispatch.sh` shard consumption to `scripts/kernel/shards.*`, attested-DSN injection at dispatch only, ephemeral iad machine, cleanup-on-failure verified by a local/fixture test. Owner approval needed before any Fly dispatch (privileged op).
5. **Local gates**: `task kernel:test`, `task framework:check` EXIT 0, container inventory empty; secret-scan any new transcripts.
6. **Hosted rerun** via the single picker task (same attested branch): stamp → sharded T2 → decision1. Closeout = freeze-record update with per-leg verdicts, evidence log, tracker line, focused commits — then stop (no push/PR/freeze/tag/release without owner go).

One decision embedded in item 5 of the prompt for the architect (and ultimately you): same-region runner vs closer-region Neon branch vs accepting ~1h direct runs. The prompt asks for a recommendation with numbers rather than presuming — flag it if you'd rather dictate the direction upfront.
