#!/usr/bin/env python3
"""Kernel T2 sequential shard runner + exact-set coverage guard.

Shards derive from measured hosted durations (v2+v3 transcripts,
max across sessions; per-test values + sources in
shards-durations.json). Model (architect §3): est = 1.5x measured
(observed v2->v3 variance up to 1.30x), unknown-duration tests
priced at a 100s prior before margin and isolated <=2 per shard
until first measured run; bins target sum(measured) <=400s
(sum(est) <=600s ceiling). Rebalance is a data review against
shards-durations.json, then regenerate here. The guard requires the union of shard membership to
equal the live test set EXACTLY (missing, extra, or
duplicated names all fail) — a count check alone could pass with
one test duplicated and another omitted. When tests are added,
removed, renamed, or rebalanced, this guard fails until the
shard lists in shards.json are deliberately regenerated.

Build model (bug3 §3 dedup): ONE `go test -c -race` binary is
built per invocation; enumeration uses the binary's own
`-test.list`, and shards execute the binary directly
(`-test.run/-test.v/-test.count=1/-test.timeout 600s`). This
deletes the old non-race `go test -list` build (thrown away)
plus per-shard `go test` rebuild overhead, and the stray
GOFLAGS=-mod=mod enumeration mode. Nonzero binary exit = shard
failure (same semantics as `go test`). Working directory
(bug4 §1): shards exec with cwd=kernel/pgstore — the package
directory, exactly as `go test` runs the binary there; tests
reading package-relative files (pgstore.go, migrations/*.sql)
depend on it.

Usage (from kernel/):
  python3 ../scripts/kernel/shards.py guard   # set-equality only
  python3 ../scripts/kernel/shards.py run     # guard + sequential shard runs

Env: KERNEL_TEST_DATABASE_URL must be set for `run`.
"""

import json
import os
import subprocess
import sys
import tempfile

_BINARY = None


def load_shards():
    here = os.path.dirname(os.path.abspath(__file__))
    with open(os.path.join(here, "shards.json")) as fh:
        return json.load(fh)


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


def build_binary(kernel_dir):
    """Build the single -race pgstore test binary; measure cgroup
    peak memory around the build (bug4 §3 — NOT process RSS)."""
    global _BINARY
    if _BINARY:
        return _BINARY
    tmp = tempfile.mkdtemp(prefix="shards-bin-")
    path = os.path.join(tmp, "pgstore.test")
    result = {}

    def _build():
        result["out"] = subprocess.run(
            ["go", "test", "-c", "-race", "-o", path, "./pgstore/"],
            cwd=kernel_dir, capture_output=True, text=True)

    peak = _measure_peak(_build)
    out = result.get("out")
    if peak is None:
        print("shard-build: cgroup_peak_memory_bytes=unavailable (pgstore -race build)")
    else:
        print(f"shard-build: cgroup_peak_memory_bytes={peak} (pgstore -race build)")
    if out is None or out.returncode != 0:
        print(f"shard-build: go test -c failed\n{out.stdout if out else ''}\n{out.stderr if out else 'no output'}", file=sys.stderr)
        return None
    _BINARY = path
    return path


def listed_tests(binary):
    out = subprocess.run(
        [binary, "-test.list", ".*"],
        capture_output=True, text=True,
    )
    if out.returncode != 0:
        print("shard-guard: binary -test.list failed", file=sys.stderr)
        return None
    return sorted(l.strip() for l in out.stdout.splitlines() if l.strip().startswith("Test"))


def guard(kernel_dir, listed=None):
    shards = load_shards()
    flat = [t for shard in shards for t in shard]
    errs = []
    if len(flat) != len(set(flat)):
        errs.append("duplicate test names across shards")
    if listed is None:
        binary = build_binary(kernel_dir)
        if binary is None:
            return ["test binary build failed"]
        listed = listed_tests(binary)
        if listed is None:
            return ["binary -test.list failed"]
    missing = sorted(set(listed) - set(flat))
    extra = sorted(set(flat) - set(listed))
    if missing:
        errs.append("tests missing from shards: " + ",".join(missing))
    if extra:
        errs.append("shard entries not in test list: " + ",".join(extra))
    return errs


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "guard"
    here = os.path.dirname(os.path.abspath(__file__))
    kernel_dir = os.path.normpath(os.path.join(here, "..", "..", "kernel"))
    errs = guard(kernel_dir)
    if errs:
        for e in errs:
            print("shard-guard: " + e, file=sys.stderr)
        print("shard-guard: rebalance required (see plans/evidence/v0-2-0-impl/g6-hosted-results-v1.log)", file=sys.stderr)
        return 1
    shards = load_shards()
    total = sum(len(s) for s in shards)
    print(f"shard-guard: exact-set OK ({total} tests, {len(shards)} shards)")
    if mode == "guard":
        return 0
    if mode != "run":
        print(f"shards: unknown mode {mode!r} (want guard|run)", file=sys.stderr)
        return 2
    binary = build_binary(kernel_dir)
    if binary is None:
        return 1
    failures = 0
    only = 0
    if len(sys.argv) > 3 and sys.argv[2] == "--shard":
        only = int(sys.argv[3])
    for i, shard in enumerate(shards, 1):
        if only and i != only:
            continue
        pattern = "^(" + "|".join(shard) + ")$"
        print(f"shard {i}/{len(shards)}: {len(shard)} tests", flush=True)
        # BUG4 §1: exec from the PACKAGE directory (go test's
        # contract) — pgstore tests read pgstore.go + migrations/
        # relative to it. Fix the runner, never the tests.
        proc = subprocess.run(
            [binary, "-test.run", pattern, "-test.v",
             "-test.count=1", "-test.timeout", "600s"],
            cwd=os.path.join(kernel_dir, "pgstore"),
        )
        print(f"shard {i}/{len(shards)}: exit={proc.returncode}", flush=True)
        if proc.returncode != 0:
            failures += 1
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
