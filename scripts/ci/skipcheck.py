#!/usr/bin/env python3
"""G3B skip-policy enforcer: judges one `go test -json` stream.

Reads test2json from stdin (or files), compares skips against the
exact allowlist, and reports failures / unclassified skips / stale
entries / reason drift / allowed skips as SEPARATE sections.
Exit 0 iff: no test or package failures, every skip allowlisted,
every allowlist entry observed skipping (both directions —
staleness fails loudly so the list cannot rot silently), every
allowed skip's observed reason contains its section's expected
token (M2 reason-drift contract), and every `# CLASS (N)`
section holds exactly N entries.

Usage: go test -json -p 1 -count=1 ./... | skipcheck.py --allowlist FILE
Fail-closed: an empty/truncated stream fails (allowlist entries go
unseen -> stale). Always run go test with -count=1 (cached "ok"
lines carry no test events and would false-stale everything).
"""
import json
import re
import sys


def load_allowlist(path):
    allow = set()
    allow_pkg = set()
    expect = {}  # (pkg, test) -> expected reason substring (M2 reason-drift contract)
    cur_token = None
    cur_count = 0
    cur_want = None
    problems = []

    def close_section():
        if cur_want is not None and cur_count != cur_want:
            problems.append(
                f"section [expect: {cur_token}] declares {cur_want} entries, holds {cur_count}")

    with open(path) as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            if line.startswith("#"):
                m = re.match(r"# CLASS \((\d+)\)(?: \[expect: ([^\]]+)\])?", line)
                if m:
                    close_section()
                    cur_want = int(m.group(1))
                    cur_count = 0
                    cur_token = m.group(2)  # None for the bare-package section
                continue
            pkg, sep, test = line.partition(" ")
            test = test.strip()
            if pkg and test:
                allow.add((pkg, test))
                if cur_token:
                    expect[(pkg, test)] = cur_token
                cur_count += 1
            elif pkg and not sep:
                allow_pkg.add(pkg)  # bare package = whole-package skip (no test files)
                cur_count += 1
    close_section()
    if problems:
        raise ValueError("allowlist section drift: " + "; ".join(problems))
    return allow, allow_pkg, expect


def main():
    allow_path = None
    files = []
    args = sys.argv[1:]
    i = 0
    while i < len(args):
        if args[i] == "--allowlist" and i + 1 < len(args):
            allow_path = args[i + 1]
            i += 2
        else:
            files.append(args[i])
            i += 1
    if not allow_path:
        print("skipcheck: --allowlist FILE required", file=sys.stderr)
        return 2
    try:
        allow, allow_pkg, expect = load_allowlist(allow_path)
    except OSError as e:
        print(f"skipcheck: allowlist unreadable: {e}", file=sys.stderr)
        return 2
    except ValueError as e:
        print(f"skipcheck: {e}", file=sys.stderr)
        return 2

    results = {}  # (pkg, test) -> action
    reasons = {}
    outbuf = {}
    pkg_fail = []
    pkg_skip = []
    streams = [open(f) for f in files] if files else [sys.stdin]
    for s in streams:
        for line in s:
            try:
                e = json.loads(line)
            except ValueError:
                continue
            pkg, test, action = e.get("Package", ""), e.get("Test", ""), e.get("Action")
            if action == "output" and test:
                outbuf.setdefault((pkg, test), []).append(e.get("Output", ""))
            elif action in ("pass", "fail", "skip"):
                if test:
                    results[(pkg, test)] = action
                    if action == "skip":
                        blob = "".join(outbuf.get((pkg, test), []))
                        m = re.findall(r"_test\.go:\d+: (.*)", blob)
                        reasons[(pkg, test)] = m[-1].strip()[:160] if m else "(no reason line)"
                elif action == "fail":
                    pkg_fail.append(pkg or "(unknown package)")
                elif action == "skip":
                    pkg_skip.append(pkg or "(unknown package)")
        if s is not sys.stdin:
            s.close()

    failed = []
    failed_pkgs = set()
    for (pkg, test), action in sorted(results.items()):
        if action == "fail":
            failed.append(f"{pkg} {test}")
            failed_pkgs.add(pkg)
    # Package fails that merely mirror test fails are noise;
    # only true build/package errors get their own line.
    pkg_fail = sorted(set(pkg_fail) - failed_pkgs)
    unclassified = sorted(f"{p} {t} :: {reasons.get((p, t), '?')}"
                          for (p, t), a in results.items()
                          if a == "skip" and (p, t) not in allow)
    stale = sorted(f"{p} {t}" for (p, t) in allow
                   if results.get((p, t)) != "skip")
    stale += sorted(f"{p} (whole package ran)" for p in allow_pkg
                    if p not in pkg_skip)
    unclassified_pkg = sorted(p for p in pkg_skip if p not in allow_pkg)
    allowed = sorted(f"{p} {t} :: {reasons.get((p, t), '?')}"
                     for (p, t), a in results.items()
                     if a == "skip" and (p, t) in allow)
    # M2 reason-drift contract: an allowlisted skip whose observed
    # reason no longer contains its section's expected token fails.
    # Identity match alone is not enough — a reclassified skip
    # (new env failure, changed gate) must curate, not coast.
    drifted = sorted(f"{p} {t} :: observed [{reasons.get((p, t), '?')}] want [{expect[(p, t)]}]"
                     for (p, t), a in results.items()
                     if a == "skip" and (p, t) in allow
                     and (p, t) in expect
                     and expect[(p, t)] not in reasons.get((p, t), ""))

    bad = False
    if failed or pkg_fail:
        bad = True
        print("== FAILURES (must be zero) ==")
        for x in failed:
            print(f"  FAIL {x}")
        for x in pkg_fail:
            print(f"  PKG-FAIL {x} (build failure or package error)")
    if unclassified:
        bad = True
        print("== UNCLASSIFIED SKIPS (allowlist or fix) ==")
        for x in unclassified:
            print(f"  SKIP {x}")
    if unclassified_pkg:
        bad = True
        print("== UNCLASSIFIED WHOLE-PACKAGE SKIPS (new untested package?) ==")
        for x in unclassified_pkg:
            print(f"  PKG-SKIP {x}")
    if stale:
        bad = True
        print("== STALE ALLOWLIST ENTRIES (curate: test ran or vanished) ==")
        for x in stale:
            print(f"  STALE {x}")
    if drifted:
        bad = True
        print("== REASON DRIFT (allowlisted identity, unexpected reason — curate the token or fix the env) ==")
        for x in drifted:
            print(f"  DRIFT {x}")
    print(f"== ALLOWED SKIPS ({len(allowed)}, reported separately from passes) ==")
    for x in allowed:
        print(f"  ok-skip {x}")
    for p in sorted(set(pkg_skip) & allow_pkg):
        print(f"  ok-pkg-skip {p} (no test files)")
    if bad:
        print("skipcheck: GATE FAILED")
        return 1
    print(f"skipcheck: clean ({len(allowed)} classified skips, 0 failures)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
