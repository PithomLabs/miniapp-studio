#!/usr/bin/env bash
# corpus-lint.sh — V2P0-08 structural lint for the golden-intent corpus.
# Usage: corpus-lint.sh <corpus.json>. Exit 0 iff the corpus is well-formed.
# Zero-CLI entry: `task vision:corpus:lint`.
# NOT a semantic review: owner approval of intent text + expectations
# happens in V2P0-14. This only proves the file is complete, unique,
# and schema-conformant so Phase 1 validators consume a sound fixture.
set -u
[ $# -eq 1 ] || { echo "usage: corpus-lint.sh <corpus.json>"; exit 2; }
[ -f "$1" ] || { echo "LINT FAIL: not a file: $1"; exit 1; }
command -v python3 >/dev/null || { echo "LINT FAIL: python3 missing"; exit 1; }
python3 - "$1" <<'PYEOF'
import json, sys

fails = []
def fail(why):
    fails.append(why)

try:
    with open(sys.argv[1], encoding="utf-8") as f:
        c = json.load(f)
except Exception as e:
    print(f"LINT FAIL: unreadable JSON: {e}")
    sys.exit(1)

for k in ("corpus", "version", "contract_rev", "intents"):
    if k not in c:
        fail(f"missing envelope key {k!r}")
if c.get("corpus") != "golden-intent":
    fail("corpus != golden-intent")
if c.get("version") not in (1, 2):
    fail(f"version {c.get('version')!r} not in (1, 2)")
if c.get("version") == 2:
    conv = c.get("conventions", {})
    for k in ("budget", "writes_vs_effects", "capabilities", "golden_set", "retries"):
        if not (conv.get(k) or "").strip():
            fail(f"v2 conventions missing {k!r}")
intents = c.get("intents", [])
if not isinstance(intents, list) or not (10 <= len(intents) <= 20):
    fail(f"intent count {len(intents) if isinstance(intents, list) else '?'} outside 10-20")

seen, golden = set(), 0
exp_keys = {"ir_summary", "determinism", "effectful", "capabilities",
            "permissions", "budget_minor"}
for i, it in enumerate(intents):
    tag = it.get("id", f"index-{i}")
    for k in ("id", "title", "narrative", "class", "expected", "scenarios"):
        if k not in it:
            fail(f"{tag}: missing {k!r}")
    if tag in seen:
        fail(f"{tag}: duplicate id")
    seen.add(tag)
    if it.get("class") not in ("A", "B", "C", "D"):
        fail(f"{tag}: bad class {it.get('class')!r}")
    if not (it.get("narrative") or "").strip():
        fail(f"{tag}: empty narrative")
    exp = it.get("expected", {})
    if set(exp) != exp_keys:
        fail(f"{tag}: expected keys {sorted(exp)} != {sorted(exp_keys)}")
    perms = exp.get("permissions", {})
    if set(perms) != {"reads", "writes", "effects"}:
        fail(f"{tag}: permissions keys {sorted(perms)} invalid")
    if not isinstance(exp.get("capabilities"), list):
        fail(f"{tag}: capabilities not a list")
    if not isinstance(exp.get("budget_minor"), int):
        fail(f"{tag}: budget_minor not int")
    if exp.get("determinism") not in ("deterministic", "durable-job", "batch", "durable-flow", "provider-mediated"):
        fail(f"{tag}: bad determinism {exp.get('determinism')!r}")
    sc = it.get("scenarios", [])
    if not isinstance(sc, list) or not sc:
        fail(f"{tag}: no scenarios")
    for s in sc:
        for k in ("name", "given", "when", "then", "verdict"):
            if k not in s:
                fail(f"{tag}: scenario missing {k!r}")
        if s.get("verdict") not in ("accept", "refuse", "refuse-or-gate"):
            fail(f"{tag}: bad verdict {s.get('verdict')!r}")
    if it.get("golden"):
        golden += 1
    if not it.get("mvp_supported", True) and not it.get("mvp_verdict"):
        fail(f"{tag}: unsupported-at-MVP without mvp_verdict")
if golden != 2:
    fail(f"golden count {golden} != 2")

for f in fails:
    print(f"LINT FAIL: {f}")
if not fails:
    print(f"LINT OK: {len(intents)} intents, {golden} golden, corpus v{c.get('version')}")
sys.exit(1 if fails else 0)
PYEOF
