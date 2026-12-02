#!/usr/bin/env bash
# W2 Box probe payload. Runs INSIDE the sprite (uploaded by
# scripts/w2/probe-box.sh via `sprite exec --file`). Read-only.
# Prints exactly one JSON document to stdout; diagnostics to stderr.
# Needs only curl + python3 (no jq assumed in-sprite).
#
# This exercises the exact production call the bridge will make:
# one folder page (limit=10, id/version fields) through the
# sprite-authenticated gateway proxy. Owner-machine curl CANNOT auth
# here by design — credentials stay gateway-side and the gateway
# authenticates sprite callers.
#
# Redaction: counts + version-presence only. File names, the full
# gateway URL, and all bytes stay in-sprite; evidence carries a
# base-URL handle (sha prefix) for correlation, never the URL.
set -uo pipefail
need() {
  for _c in "$@"; do
    command -v "$_c" >/dev/null 2>&1 || {
      echo "w2-remote: missing required command: $_c" >&2
      exit 3
    }
  done
}
need curl python3

GW="${SPRITES_GATEWAY_URL:-https://api.sprites.dev/v1/gateway}"
FOLDER="${W2_BOX_FOLDER_ID:-0}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

get() {
  curl -sS --max-time 20 -o "$2" -w '%{http_code} %{time_total}' "$1" 2>/dev/null || echo "000 0"
}

LIST_INFO="$(get "$GW/list" "$WORK/list.json")"
BOXGW="$(python3 - "$WORK/list.json" <<'EOF' 2>/dev/null || true
import json, re, sys
try:
    node = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(1)
found = []
def walk(n):
    if isinstance(n, list):
        for v in n: walk(v)
    elif isinstance(n, dict):
        base = n.get("gateway_base_url")
        if not base:
            m = re.search(r"https?://[^\s'\"]+/gateway/[\w.\-]+/[\w.\-]+", str(n.get("usage_snippet", "")))
            base = m.group(0) if m else None
        if base:
            prov = str(n.get("provider", n.get("name", ""))).lower()
            if "box" in prov:
                found.append(base.rstrip("/"))
        for v in n.values():
            if isinstance(v, (dict, list)): walk(v)
walk(node)
if found: print(found[0])
EOF
)"
BOXSURFACE="$(python3 - "$WORK/list.json" <<'EOF' 2>/dev/null || true
import hashlib, json, re, sys
try:
    node = json.load(open(sys.argv[1]))
except Exception:
    print("{}")
    sys.exit(0)
out = []
def walk(n):
    if isinstance(n, list):
        for v in n: walk(v)
    elif isinstance(n, dict):
        base = n.get("gateway_base_url")
        if not base:
            m = re.search(r"https?://[^\s'\"]+/gateway/[\w.\-]+/[\w.\-]+", str(n.get("usage_snippet", "")))
            base = m.group(0) if m else None
        if base:
            prov = str(n.get("provider", n.get("name", ""))).lower()
            if "box" in prov:
                usage = re.sub(r"https?://[^\s'\"]+", "<gateway-base>", str(n.get("usage_snippet", "")))
                policy = re.sub(r"https?://[^\s'\"]+", "<gateway-base>", str(n.get("access_policy", "")))
                notes = re.sub(r"https?://[^\s'\"]+", "<gateway-base>", str(n.get("notes", "")))
                pinfo = re.sub(r"https?://[^\s'\"]+", "<gateway-base>", str(n.get("provider_info", "")))
                out.append({
                    "keys": sorted(str(k) for k in n.keys())[:30],
                    "scopes": n.get("scopes", n.get("scope")),
                    "operations": n.get("operations", n.get("supported_operations", n.get("actions"))),
                    "access_policy": policy[:400] or None,
                    "notes": notes[:300] or None,
                    "token_expires_at": n.get("token_expires_at"),
                    "updated_at": n.get("updated_at"),
                    "provider_info": pinfo[:300] or None,
                    "upstream_host": n.get("upstream_host"),
                    "usage": usage[:600],
                })
        for v in n.values():
            if isinstance(v, (dict, list)): walk(v)
walk(node)
print(json.dumps(out[:2]))
EOF
)"
export BOXSURFACE
export BOXGW LIST_INFO FOLDER WORK SPRITE_NAME="${SPRITE_NAME:-unknown}"

if [ -z "$BOXGW" ]; then
  python3 - <<'EOF'
import json, os
st, ms = (os.environ["LIST_INFO"].split() + ["0", "0"])[:2]
print(json.dumps({
  "sprite": os.environ["SPRITE_NAME"],
  "discovery": {"status": int(st), "box_found": False,
                "note": "no box entry in gateway list; check dashboard connector + allow-listing"},
  "skipped": "box gateway unavailable"}))
EOF
  exit 0
fi

PLAIN_INFO="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=10" "$WORK/plain.json")"
PAGE_INFO="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=10&fields=id,name,type,size,sha1,etag" "$WORK/page.json")"
export PLAIN_INFO PAGE_INFO
python3 - <<'EOF'
import hashlib, json, os
work = os.environ["WORK"]
def secs(s):
  try: return int(float(s.split()[1]) * 1000)
  except Exception: return 0
def status(s):
  try: return int(s.split()[0])
  except Exception: return 0
def load(name):
  try:
    with open(os.path.join(work, name)) as f: return json.load(f)
  except Exception: return {}
def errinfo(node):
  # Error fields only, never raw bodies: Box shape (code/message) or
  # gateway shape (error/error_description). Unknown shapes yield
  # their top-level keys so the next iteration can adapt — values
  # stay in-sprite.
  if not isinstance(node, dict):
    return {"shape": "non-json"}
  if node.get("type") == "error":
    return {"code": node.get("code"), "message": str(node.get("message", ""))[:160]}
  if "error" in node or "error_description" in node:
    return {"error": str(node.get("error", ""))[:120],
            "error_description": str(node.get("error_description", ""))[:160]}
  if not node:
    return {"shape": "empty"}
  return {"shape": "unknown", "keys": sorted(str(k) for k in node.keys())[:8]}
plain = load("plain.json")
page = load("page.json")
entries = page.get("entries") or []
files = sum(1 for e in entries if e.get("type") == "file")
folders = sum(1 for e in entries if e.get("type") == "folder")
identified = bool(entries) and all(e.get("id") and e.get("etag") for e in entries)
handle = hashlib.sha256(os.environ["BOXGW"].encode()).hexdigest()[:12]
try:
  surface = json.loads(os.environ.get("BOXSURFACE", "[]"))
except Exception:
  surface = []
print(json.dumps({
  "sprite": os.environ["SPRITE_NAME"],
  "box_base_handle": handle,
  "surface": surface,
  "plain": {"status": status(os.environ["PLAIN_INFO"]), "ms": secs(os.environ["PLAIN_INFO"]),
            "error": errinfo(plain)},
  "page": {"status": status(os.environ["PAGE_INFO"]), "ms": secs(os.environ["PAGE_INFO"]),
          "entries": len(entries), "files": files, "folders": folders,
          "all_versioned": bool(identified),
          "has_more": bool(page.get("next_marker")),
          "total_count": page.get("total_count"),
          "error": errinfo(page)}}))
EOF
