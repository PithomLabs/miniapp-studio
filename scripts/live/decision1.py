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
  directly — one compile per package, no per-shard rebuilds,
  each exec'd from its PACKAGE directory (t1/durable resp.
  t1/river — go test's cwd contract, bug4 §1);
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


def _cgroup_peak_path():
    """Own cgroup v2 memory.peak path, or None (bug4 §3)."""
    try:
        for line in open("/proc/self/cgroup"):
            parts = line.strip().split(":")
            if len(parts) == 3 and parts[1] == "":
                cand = "/sys/fs/cgroup" + parts[2] + "/memory.peak"
                if os.path.exists(cand):
                    return cand
    except OSError:
        pass
    cand = "/sys/fs/cgroup/memory.peak"
    return cand if os.path.exists(cand) else None


def _measure_peak(fn):
    """Run fn() EXACTLY ONCE, measuring cgroup peak around it when
    possible (bug4 §3, prompt40/41 refinement). Measurement is
    purely best-effort and NEVER suppresses or alters the build:
    open/reset failures disable measurement (stale peaks are
    never reported); only measurement-READ errors become None;
    fn() exceptions propagate UNWRAPPED (fn is outside every
    measurement except); the descriptor is always closed via
    finally without masking a build exception. Label is cgroup
    peak bytes (cgroup + descendants), never process RSS."""
    path = _cgroup_peak_path()
    fd = None
    enabled = False
    if path:
        try:
            fd = os.open(path, os.O_RDWR)
            os.write(fd, b"0")
            enabled = True
        except OSError:
            if fd is not None:
                os.close(fd)
                fd = None
            enabled = False
    try:
        fn()
        if not enabled:
            return None
        try:
            os.lseek(fd, 0, os.SEEK_SET)
            return int(os.read(fd, 64).decode().strip())
        except (OSError, ValueError):
            return None
    finally:
        if fd is not None:
            os.close(fd)


def build_binary(pkg):
    """Build ./<pkg>/ test binary once; measure cgroup peak
    memory around the build (bug4 §3 — NOT process RSS)."""
    if pkg in _BINARIES:
        return _BINARIES[pkg]
    tmp = tempfile.mkdtemp(prefix="decision1-bin-")
    path = os.path.join(tmp, pkg + ".test")
    result = {}

    def _build():
        result["out"] = subprocess.run(
            ["go", "test", "-c", "-o", path, "./" + pkg + "/"],
            capture_output=True, text=True)

    peak = _measure_peak(_build)
    out = result.get("out")
    if peak is None:
        print(f"decision1-build: cgroup_peak_memory_bytes=unavailable ({pkg} build)")
    else:
        print(f"decision1-build: cgroup_peak_memory_bytes={peak} ({pkg} build)")
    if out is None or out.returncode != 0:
        print(f"decision1-build: go test -c failed for {pkg}\n{out.stdout if out else ''}\n{out.stderr if out else 'no output'}",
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
        # BUG4 §1: exec from the PACKAGE directory (go test's
        # contract). Binary paths are absolute (mkdtemp), so cwd
        # change is safe. Fix the runner, never the tests.
        pkg_dir = os.path.normpath(os.path.join(
            os.path.dirname(os.path.abspath(__file__)), "..", "..", "t1", pkg))
        res = subprocess.run(
            [binaries[pkg], "-test.run", pattern, "-test.v",
             "-test.count=1", "-test.timeout", "8m"],
            cwd=pkg_dir,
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
