#!/usr/bin/env python3
"""Decision1 live-leg shard runner (architect §4).

The durable+river Neon suites each burned their whole 8m package
budget on cumulative RTT latency (hundreds of sequential round
trips from SE Asia) before later tests ran — and the non-verbose
leg discarded per-test/stage timing on panic. This runner:

- enumerates the exact decision1 test set via `go test -list`
  (durable: TestLive|TestStoreConformancePG|TestMigrate_FreshApply;
  river: TestLive) and requires the shard groups below to equal
  it EXACTLY (missing/extra/duplicate fails before anything runs);
- runs 5 shards SEQUENTIALLY (durable x3, river x2), each with
  `-v` (stage timings + per-test durations survive a panic in
  the transcript) and the retained `-timeout 8m` per shard
  (partitioning, not inflation);
- CONTINUES on failure and tallies every shard, so one slow
  shard can never hide the river leg again.

Env (TEST_DATABASE_URL + NEON_*) is inherited from the caller
(picker/bind loaders); this script never reads, prints, or logs
credential values. Usage (from t1/):
  python3 ../scripts/live/decision1.py
"""

import subprocess
import sys

GROUPS = [
    ("durable", ["TestMigrate_FreshApplyAndRerun", "TestStoreConformancePG"]),
    ("durable", [
        "TestLiveRuntime_Completes",
        "TestLiveRuntime_RestartRecovery",
        "TestLiveRuntime_SignalWake",
        "TestLiveRuntime_TimerSweepWakes",
    ]),
    ("durable", [
        "TestLiveRuntime_CancelAndFence",
        "TestLiveRuntime_TenantIsolation",
        "TestLiveRuntime_UnknownReconciles",
    ]),
    ("river", [
        "TestLiveMigrateUpIdempotent",
        "TestLiveEnqueueVisibility",
        "TestLiveStartStopDrain",
    ]),
    ("river", [
        "TestLiveMiddlewareEndToEnd",
        "TestLiveDurableResumeEndToEnd",
    ]),
]

PATTERNS = {
    "durable": "TestLive|TestStoreConformancePG|TestMigrate_FreshApply",
    "river": "TestLive",
}


def listed(pkg):
    out = subprocess.run(
        ["go", "test", "./" + pkg + "/", "-list", PATTERNS[pkg]],
        capture_output=True, text=True,
    )
    if out.returncode != 0:
        print(out.stdout)
        print(out.stderr, file=sys.stderr)
        sys.exit("decision1-shards: go test -list failed for " + pkg)
    return [ln.strip() for ln in out.stdout.splitlines()
            if ln.strip().startswith("Test")]


def main():
    for pkg in ("durable", "river"):
        want = listed(pkg)
        got = [t for p, names in GROUPS if p == pkg for t in names]
        if sorted(want) != sorted(got) or len(got) != len(set(got)):
            print(f"decision1-shards: EXACT-SET MISMATCH for {pkg}")
            print(f"  listed:  {sorted(want)}")
            print(f"  grouped: {sorted(got)}")
            sys.exit(1)
    print(f"decision1-shards: exact-set OK ({len(GROUPS)} shards)")

    failures = 0
    for i, (pkg, names) in enumerate(GROUPS, 1):
        pattern = "^(" + "|".join(names) + ")$"
        print(f"decision1-shard {i}/{len(GROUPS)}: {pkg} {pattern}")
        res = subprocess.run(
            ["go", "test", "./" + pkg + "/", "-count=1", "-v",
             "-run", pattern, "-timeout", "8m"],
        )
        print(f"decision1-shard {i}/{len(GROUPS)}: {pkg} exit={res.returncode}")
        if res.returncode != 0:
            failures += 1
    if failures:
        print(f"decision1-shards: {failures} failing shard(s)")
        sys.exit(1)
    print("decision1-shards: all shards passed")


if __name__ == "__main__":
    main()
