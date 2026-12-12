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
equal the live `go test -list` set EXACTLY (missing, extra, or
duplicated names all fail) — a count check alone could pass with
one test duplicated and another omitted. When tests are added,
removed, renamed, or rebalanced, this guard fails until the
shard lists in shards.json are deliberately regenerated.

Usage (from kernel/):
  python3 ../scripts/kernel/shards.py guard   # set-equality only
  python3 ../scripts/kernel/shards.py run     # guard + sequential shard runs

Env: KERNEL_TEST_DATABASE_URL must be set for `run`.
"""

import json
import os
import subprocess
import sys


def load_shards():
    here = os.path.dirname(os.path.abspath(__file__))
    with open(os.path.join(here, "shards.json")) as fh:
        return json.load(fh)


def listed_tests(kernel_dir):
    out = subprocess.run(
        ["go", "test", "-list", ".*", "./pgstore/"],
        cwd=kernel_dir, capture_output=True, text=True,
        env={**os.environ, "GOFLAGS": "-mod=mod"},
    )
    if out.returncode != 0:
        print("shard-guard: go test -list failed", file=sys.stderr)
        return None
    return sorted(l.strip() for l in out.stdout.splitlines() if l.strip().startswith("Test"))


def guard(kernel_dir, listed=None):
    shards = load_shards()
    flat = [t for shard in shards for t in shard]
    errs = []
    if len(flat) != len(set(flat)):
        errs.append("duplicate test names across shards")
    if listed is None:
        listed = listed_tests(kernel_dir)
        if listed is None:
            return ["go test -list failed"]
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
    failures = 0
    only = 0
    if len(sys.argv) > 3 and sys.argv[2] == "--shard":
        only = int(sys.argv[3])
    for i, shard in enumerate(shards, 1):
        if only and i != only:
            continue
        pattern = "^(" + "|".join(shard) + ")$"
        print(f"shard {i}/{len(shards)}: {len(shard)} tests", flush=True)
        proc = subprocess.run(
            ["go", "test", "./pgstore/", "-race", "-count=1", "-timeout", "600s", "-run", pattern, "-v"],
            cwd=kernel_dir,
        )
        print(f"shard {i}/{len(shards)}: exit={proc.returncode}", flush=True)
        if proc.returncode != 0:
            failures += 1
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
