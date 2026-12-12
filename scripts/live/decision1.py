#!/usr/bin/env python3
"""Decision1 live-leg shard runner (architect §4, dedup bug3 §3).

The durable+river Neon suites each burned their whole 8m package
budget on cumulative RTT latency (hundreds of sequential round
trips from SE Asia) before later tests ran — and the non-verbose
leg discarded per-test/stage timing on panic. This runner:

- enumerates the exact decision1 test set via each test binary's
  own `-test.list` (durable: TestLive|TestStoreConformancePG|
  TestMigrate_FreshApply; river: TestLive) and requires the shard
  groups below to equal it EXACTLY (missing/extra/duplicate
  fails before anything runs);
- builds each package test binary ONCE (no -race: parity with
  the historical leg) and executes shards from the binaries
  directly — one compile per package, no per-shard rebuilds;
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

import os
import subprocess
import sys
import tempfile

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

_BINARIES = {}


def build_binary(pkg):
    """Build ./<pkg>/ test binary once; record peak RSS when
    /usr/bin/time -v is available (bug3 §2 measurement)."""
    if pkg in _BINARIES:
        return _BINARIES[pkg]
    tmp = tempfile.mkdtemp(prefix="decision1-bin-")
    path = os.path.join(tmp, pkg + ".test")
    cmd = ["go", "test", "-c", "-o", path, "./" + pkg + "/"]
    timed = os.path.exists("/usr/bin/time")
    if timed:
        cmd = ["/usr/bin/time", "-v"] + cmd
    out = subprocess.run(cmd, capture_output=True, text=True)
    if timed:
        for line in out.stderr.splitlines():
            if "Maximum resident set size" in line:
                kb = line.rsplit(":", 1)[-1].strip()
                print(f"decision1-build: peak RSS {kb} kbytes ({pkg} build)")
                break
        else:
            print("decision1-build: peak RSS unavailable (no /usr/bin/time -v report)")
    else:
        print("decision1-build: peak RSS unavailable (/usr/bin/time missing)")
    if out.returncode != 0:
        print(f"decision1-build: go test -c failed for {pkg}\n{out.stdout}\n{out.stderr}",
              file=sys.stderr)
        sys.exit(1)
    _BINARIES[pkg] = path
    return path


def listed(binary, pkg):
    out = subprocess.run(
        [binary, "-test.list", PATTERNS[pkg]],
        capture_output=True, text=True,
    )
    if out.returncode != 0:
        print(out.stdout)
        print(out.stderr, file=sys.stderr)
        sys.exit("decision1-shards: binary -test.list failed for " + pkg)
    return [ln.strip() for ln in out.stdout.splitlines()
            if ln.strip().startswith("Test")]


def main():
    binaries = {pkg: build_binary(pkg) for pkg in ("durable", "river")}
    for pkg in ("durable", "river"):
        want = listed(binaries[pkg], pkg)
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
            [binaries[pkg], "-test.run", pattern, "-test.v",
             "-test.count=1", "-test.timeout", "8m"],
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
