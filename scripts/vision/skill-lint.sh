#!/usr/bin/env bash
# skill-lint.sh — V2P0-07 compatibility lint for skills/catalog/.
# Usage: skill-lint.sh <catalog-dir>. Exit 0 iff every skill passes.
# Zero-CLI entry: `task vision:skills:lint`.
# Rules: schema allowlist (unknown keys rejected), name==dir,
# semver version, SKILL.md present/non-empty/≤256KiB, framework_min
# compatible with mcp-framework/1, classes ⊆ ABCD, fingerprint
# recomputed (same canonicalization as mcp/skills.go).
set -u
[ $# -eq 1 ] || { echo "usage: skill-lint.sh <catalog-dir>"; exit 2; }
ROOT="$1"
[ -d "$ROOT" ] || { echo "LINT FAIL: not a dir: $ROOT"; exit 1; }
command -v python3 >/dev/null || { echo "LINT FAIL: python3 missing"; exit 1; }
python3 - "$ROOT" <<'PYEOF'
import json, os, re, sys, hashlib

root = sys.argv[1]
allowed = {"name","version","description","inputs","outputs","permissions",
    "acceptance","risk","trust","placement","task_type","framework_min",
    "api_v3","classes","capabilities","validators","budget_minor",
    "time_limit_s","stops"}
fails, count = [], 0
for name in sorted(os.listdir(root)):
    d = os.path.join(root, name)
    if not os.path.isdir(d):
        continue
    count += 1
    local = []
    def fail(why, _local=local, _name=name):
        _local.append(f"{_name}: {why}")
    if len(name) > 64 or not re.fullmatch(r"[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*", name):
        fail("bad directory name"); fails.extend(local); continue
    try:
        with open(os.path.join(d, "skill.json"), "rb") as f:
            raw = f.read()
        meta = json.loads(raw)
    except Exception as e:
        fail(f"skill.json unreadable: {e}"); fails.extend(local); continue
    if not isinstance(meta, dict):
        fail("skill.json not an object"); fails.extend(local); continue
    for k in meta:
        if k not in allowed:
            fail(f"unknown key {k!r}")
    if meta.get("name") != name:
        fail("name != directory")
    if not re.fullmatch(r"\d+\.\d+\.\d+", str(meta.get("version", ""))):
        fail("version not semver")
    if not meta.get("description"):
        fail("description missing")
    fm = str(meta.get("framework_min", ""))
    if fm and not re.fullmatch(r"mcp-framework/1(\..*)?", fm):
        fail(f"framework_min {fm!r} incompatible with mcp-framework/1")
    for c in meta.get("classes", []) or []:
        if c not in ("A", "B", "C", "D"):
            fail(f"class {c!r} invalid")
    try:
        with open(os.path.join(d, "SKILL.md"), "rb") as f:
            body = f.read()
    except Exception:
        fail("SKILL.md unreadable"); fails.extend(local); continue
    if not body.strip():
        fail("SKILL.md empty")
    if len(body) > 256 * 1024:
        fail("SKILL.md over 256KiB")
    if local:
        fails.extend(local)
        continue
    digest = "sha256:" + hashlib.sha256(
        meta["name"].encode() + b"\x00" + meta["version"].encode() +
        b"\x00" + raw + b"\x00" + body).hexdigest()
    print(f"LINT OK: {name} {meta.get('version')} {digest}")
if count == 0:
    fails.append("catalogue empty")
for f in fails:
    print(f"LINT FAIL: {f}")
sys.exit(1 if fails else 0)
PYEOF
