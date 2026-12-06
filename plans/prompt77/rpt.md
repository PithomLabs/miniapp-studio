# Kernel hosted leg: slowness investigation + architectural risks (rpt v1)
date-utc: 2026-12-05T10:00:00Z — to: architect — status: INVESTIGATED, awaiting v6
Trigger: VA-HOST v5 transcript (sb5-r10-kernel-v5.log) — suite died at the
10m budget during TestBatchPostgres without reaching the VA-fixed suites.

## 1. Bottom line
v5 is an infrastructure outcome, not a product failure: 12/12 executed
tests passed; the endpoint ran 1.3–2.7x slower than v4 on the identical
host (`ep-summer-heart-bb5ylz53`, same DB, 13h apart); the stuck frame
was a routine cursor read mid-flight. No failure touches VA/VB code. The
fixed suites are UNRUN (never green, never red). The 46-test suite needs
~12m at v4-pace and ~21m at v5-pace, so a single 10m budget cannot hold
at either pace — sharded in response (4 sequential shards, same
assertions, per-shard budget pinned at the same 10m default).

## 2. Evidence (all on disk)
- Same endpoint/DB v4→v5; per-test ratios: K4 2.1x, K6Fences 1.7x,
  K5Journal 1.7x, Tick 1.3x, K6Idem 1.6x, MigrateIdem 1.8x, K8 2.2x,
  MigrateConc 1.3x, BundleHook 2.7x, Pause 2.1x, Down 1.9x.
- No front-loading (test 12 as slow as test 1 relatively) ⟹ NOT a
  cold start. Sustained uniform factor ⟹ path/congestion/compute.
- Untouched paths slowed equally (K4/K5/K6/migrate have zero VA/VB
  diff): exonerates the new code. TickPostgres (WITH the new tick
  claimCtx) shows the LOWEST ratio (1.3x) and passed (92s) — partial
  hosted validation of that change; batch acquireItem path was
  mid-flight progressing normally when the budget expired.
- RTT amplification is structural: K4 0.02s Docker → 18s Neon (900x);
  K5Journal 0.08s → 88s (1100x). The suites do hundreds of sequential
  round trips; each costs a trans-Pacific RTT from this owner
  terminal (+08:00) to us-east-1 (~200ms × N explains the magnitudes).
  Recommend the architect verify with one timed trivial query from the
  owner terminal (not done by agent — no unilateral Neon touch).
- v4 itself never completed (died in BatchRedrive at 600s) ⟹ sharding
  is required independent of endpoint health.

## 3. Why sharding is the correct response (not masking)
- Per-test assertions, budgets, and race detector unchanged; only the
  batching changed (4 sequential `-run` shards, one transcript).
- The 10m figure was go's arbitrary default (script passed no
  -timeout), now pinned explicitly per shard — nothing was raised.
- Coverage guard fails loud if any test matches no shard (it caught a
  real 14-test omission during authoring); rebalance trigger
  documented (>8m/shard). Validated green 46/46 on Docker PG18.7.

## 4. Potential issues and residual risks
R1. Endpoint variance is now the dominant release risk. 1.3–2.7x
    swings decide time-budgeted legs independent of product quality.
    If this tier normally varies this much, EVERY hosted leg needs
    headroom design as standing policy (recommend: hosted legs must
    pass at 3x the healthy-pace budget), not per-incident fixes.
R2. Geography is a first-order cost driver (+08:00 terminal →
    us-east-1). Owner-terminal hosted legs will always pay ~200ms
    per sequential round trip. Options for architect: accept (shard
    generously), move the test branch region, or fund a
    low-latency runner. No silent alternative exists.
R3. S4 margin at v5-pace is ~25% (est. 7.5m vs 10m). A further
    degradation to ~3x would fail S4 without any product defect.
    Mitigation in place: per-shard times visible in v6; rebalance
    trigger documented; compute-sizing check recommended (below).
R4. Compute sizing unknown to agent. Sustained uniform slowdown fits
    throttled/minimum-size Neon compute. Recommend the architect
    check the Neon dashboard for this endpoint: compute size, CPU
    throttle/credits, active-time vs suspends during 09:11–09:21Z.
    If throttled, upsize for release legs (ops decision, not code).
R5. VA's deterministic timing tests add ~140s of wall-clock floors
    to the Neon leg at ANY pace (17+15+15+32+30+31s sleeps/bounds).
    Deliberate (determinism over speed); absorbed by sharding; will
    grow linearly with future timing tests — budget for it.
R6. Concurrent Neon workloads would invalidate leg timings and risk
    cross-talk (shared k18 branch). Existing rule (sequential legs
    only) must hold through release; v6 + T2 stay serialized.
R7. The 100s in-test watchdogs assume sub-minute bound firing; a
    >3x incident could trip a watchdog without product fault (loud
    FAIL, distinguishable by elapsed ≈ bound vs mid-range).

## 5. Recommended architect decisions
D1. Accept sharding as the standing shape for the kernel Neon leg
    (vs. examining compute/region changes first).
D2. Rule on R1: adopt a standing hosted-leg headroom policy (3x),
    or treat v5 as a one-off to watch.
D3. Rule on R2/R4: accept trans-Pacific + current compute, or
    authorize a region/compute change before v0.1.0 legs complete.
D4. Confirm v6 (sharded re-run, same command) is the correct next
    evidence-gathering step before any deeper action.

No code changes proposed in this report. No verdict change: v0.1.0
stays BLOCKED; VA-HOST stays OPEN pending a green v6+.
