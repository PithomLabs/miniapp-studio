#!/usr/bin/env python3
"""cgroup-fixture.py — prompt40 Item-3 + owner refinement probe.

For BOTH runners (scripts/kernel/shards.py, scripts/live/
decision1.py): _measure_peak must
  - run fn() EXACTLY ONCE on every path (missing interface,
    unwritable interface, reset failure, bogus readable file);
  - return None (honest unavailable) on every measurement
    failure — never a stale/invented value;
  - NEVER swallow a genuine build failure: fn() exceptions
    propagate unwrapped in BOTH unavailable and enabled modes,
    with the descriptor closed via finally.
The pre-fix helper returned before calling fn() when the cgroup
path was missing/unwritable (build silently skipped).
"""

import importlib.util
import os
import sys
import tempfile
from unittest import mock


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
MODULES = [
    ("shards", load("shards_runner", os.path.join(ROOT, "scripts/kernel/shards.py"))),
    ("decision1", load("decision1_runner", os.path.join(ROOT, "scripts/live/decision1.py"))),
]

FAIL = 0


def report(ok, desc, detail=""):
    global FAIL
    if ok:
        print(f"CGROUP-FIXTURE ok: {desc}")
    else:
        print(f"CGROUP-FIXTURE FAIL: {desc} {detail}")
        FAIL = 1


def run_case(mod, name, desc, fake_path):
    """fn runs once, result None (measurement unavailable family)."""
    calls = {"n": 0}
    mod._cgroup_peak_path = lambda: fake_path
    result = mod._measure_peak(lambda: calls.__setitem__("n", calls["n"] + 1))
    report(calls["n"] == 1 and result is None, f"{name}: {desc}",
           f"(fn calls={calls['n']}, result={result!r})")


def run_raises(mod, name, desc, fake_path):
    """fn raising RuntimeError must propagate unwrapped, once."""
    calls = {"n": 0}

    def boom():
        calls["n"] += 1
        raise RuntimeError("build boom")

    mod._cgroup_peak_path = lambda: fake_path
    try:
        mod._measure_peak(boom)
        report(False, f"{name}: {desc}", "(no exception propagated)")
    except RuntimeError as e:
        report(calls["n"] == 1 and str(e) == "build boom",
               f"{name}: {desc}", f"(calls={calls['n']}, err={e!r})")
    except BaseException as e:  # wrong type = masking
        report(False, f"{name}: {desc}", f"(wrong exception {type(e).__name__}: {e})")


for name, mod in MODULES:
    orig_path = mod._cgroup_peak_path
    run_case(mod, name, "path missing -> fn runs, unavailable", None)
    run_case(mod, name, "path nonexistent -> fn runs, unavailable", "/nonexistent/memory.peak")
    run_case(mod, name, "path /dev/null (unparsable read) -> fn runs, unavailable", "/dev/null")
    run_case(mod, name, "path is a directory (open fails) -> fn runs, unavailable", "/tmp")

    # Unwritable regular file: open(O_RDWR) fails EACCES (non-root).
    fd, unwritable = tempfile.mkstemp(prefix="peak-unwritable-")
    os.write(fd, b"12345")
    os.close(fd)
    os.chmod(unwritable, 0o400)
    try:
        run_case(mod, name, "path unwritable (chmod 400) -> fn runs, unavailable", unwritable)
    finally:
        os.chmod(unwritable, 0o600)
        os.unlink(unwritable)

    # Reset-failing: real writable file, but the reset write raises.
    fd, writable = tempfile.mkstemp(prefix="peak-writable-")
    os.write(fd, b"99999")
    os.close(fd)
    real_write = os.write

    def failing_write(fwhat, data):
        raise OSError("simulated reset failure")

    try:
        mod._cgroup_peak_path = lambda: writable
        calls = {"n": 0}
        with mock.patch.object(mod.os, "write", failing_write):
            result = mod._measure_peak(lambda: calls.__setitem__("n", calls["n"] + 1))
        report(calls["n"] == 1 and result is None,
               f"{name}: reset write fails -> fn runs, unavailable (no stale peak)",
               f"(calls={calls['n']}, result={result!r})")
    finally:
        os.unlink(writable)

    # Genuine build failures propagate unwrapped in both modes.
    run_raises(mod, name, "build raises + measurement unavailable -> propagates", None)
    fd, enabled_file = tempfile.mkstemp(prefix="peak-enabled-")
    os.write(fd, b"0")
    os.close(fd)
    try:
        run_raises(mod, name, "build raises + measurement enabled -> propagates", enabled_file)
    finally:
        os.unlink(enabled_file)

    # Real environment: fn runs exactly once; result int or None.
    mod._cgroup_peak_path = orig_path
    calls = {"n": 0}
    result = mod._measure_peak(lambda: calls.__setitem__("n", calls["n"] + 1))
    report(calls["n"] == 1 and (result is None or isinstance(result, int)),
           f"{name}: real env fn ran once (result={'measured' if result is not None else 'unavailable'})",
           f"(calls={calls['n']}, result={result!r})")

print("CGROUP-FIXTURE PASS" if FAIL == 0 else "CGROUP-FIXTURE FAIL")
sys.exit(FAIL)
