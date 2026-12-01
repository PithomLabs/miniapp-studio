#!/usr/bin/env bash
# W0 Box probe payload. Runs INSIDE the sprite (uploaded by
# scripts/w0/probe-box.sh via `sprite exec --file`). Read-only.
# Prints exactly one JSON document to stdout; diagnostics go to
# stderr. Needs only curl + python3 (no jq assumed in-sprite).
#
# Privacy rule: Box root lists record counts + types only (the root
# may hold unrelated personal folders). Names are recorded only
# inside the configured prompt folder, where grouping design needs
# them. The full gateway connection URL never leaves this script:
# evidence carries its prefix (through ".../box/") plus a handle.
set -uo pipefail

need() {
  for _c in "$@"; do
    command -v "$_c" >/dev/null 2>&1 || {
      echo "w0-remote: missing required command: $_c" >&2
      exit 3
    }
  done
}
need curl python3

GW="${SPRITES_GATEWAY_URL:-https://api.sprites.dev/v1/gateway}"
FOLDER="${W0_BOX_FOLDER_ID:-0}"
FILE_ID="${W0_BOX_FILE_ID:-}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# get URL OUTFILE — fetch, print "<status> <seconds>".
get() {
  curl -sS --max-time 20 -o "$2" -w '%{http_code} %{time_total}' "$1" 2>/dev/null || echo "000 0"
}

LIST_INFO="$(get "$GW/list" "$WORK/list.json")"
LIST_STATUS="${LIST_INFO%% *}"
LIST_MS="$(python3 -c "print(int(float('${LIST_INFO##* }')*1000))" 2>/dev/null || echo 0)"

# Find the Box connection base URL (tolerant walk, Doppel-style):
# gateway_base_url field or first /gateway/ URL inside usage_snippet.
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
            m = re.search(r"https?://[^\s'\"]+/gateway/[\w.\-]+/[\w.\-]+|file://[^\s'\"]+/box/[\w.\-]+",
                          str(n.get("usage_snippet", "")))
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
export BOXGW LIST_STATUS LIST_MS GW FOLDER FILE_ID WORK SPRITE_NAME="${SPRITE_NAME:-unknown}"

if [ -z "$BOXGW" ]; then
  python3 - <<'EOF'
import json, os
print(json.dumps({
  "sprite": os.environ["SPRITE_NAME"],
  "discovery": {"status": int(os.environ["LIST_STATUS"]), "ms": int(os.environ["LIST_MS"]),
                "box_found": False,
                "note": "no box entry in gateway list; check dashboard connector + allow-listing"},
  "skipped": "box gateway unavailable"}))
EOF
  exit 0
fi

ROOT_INFO="$(get "$BOXGW/2.0/folders/0/items" "$WORK/root.json")"
T1="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=100" "$WORK/folder.json")"
T2="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=100" /dev/null)"
T3="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=100" /dev/null)"
PAGE_INFO="$(get "$BOXGW/2.0/folders/$FOLDER/items?limit=2" "$WORK/page.json")"
export ROOT_INFO T1 T2 T3 PAGE_INFO
if [ -n "$FILE_ID" ]; then
  META_INFO="$(get "$BOXGW/2.0/files/$FILE_ID" "$WORK/meta.json")"
  DL_INFO="$(get "$BOXGW/2.0/files/$FILE_ID/content" "$WORK/blob.bin")"
  export META_INFO DL_INFO HAVE_FILE=1
else
  export HAVE_FILE=0
fi

python3 - <<'EOF'
import hashlib, json, os
work = os.environ["WORK"]
boxgw = os.environ["BOXGW"]
def secs(s):
  try: return int(float(s.split()[1]) * 1000)
  except Exception: return 0
def status(s):
  try: return int(s.split()[0])
  except Exception: return 0
def load(name):
  try:
    with open(os.path.join(work, name)) as f: return json.load(f)
  except Exception: return None
def handle(s):
  return hashlib.sha256(s.encode()).hexdigest()[:12]
prefix = boxgw.rsplit("/", 1)[0] + "/"
out = {
  "sprite": os.environ["SPRITE_NAME"],
  "discovery": {"status": int(os.environ["LIST_STATUS"]), "ms": int(os.environ["LIST_MS"]),
                "box_found": True, "box_base_prefix": prefix,
                "box_base_handle": handle(boxgw)},
  "webhook": "manual-dashboard-check",
}
root = load("root.json") or {}
entries = root.get("entries") or []
types = {}
for e in entries:
  t = e.get("type", "?")
  types[t] = types.get(t, 0) + 1
out["root"] = {"status": status(os.environ["ROOT_INFO"]), "ms": secs(os.environ["ROOT_INFO"]),
               "total_count": root.get("total_count"), "type_counts": types}
folder = load("folder.json") or {}
fentries = folder.get("entries") or []
out["folder"] = {
  "timing": [{"try": i + 1, "status": status(os.environ[k]), "ms": secs(os.environ[k])}
             for i, k in enumerate(("T1", "T2", "T3"))],
  "total_count": folder.get("total_count"),
  "entries": [{"type": e.get("type"), "name": e.get("name")} for e in fentries[:30]],
}
page = load("page.json") or {}
out["pagination_keys"] = sorted(page.keys()) if isinstance(page, dict) else []
if os.environ["HAVE_FILE"] == "1":
  meta = load("meta.json") or {}
  out["file"] = {"meta_status": status(os.environ.get("META_INFO", "0 0")),
                 "meta_keys": sorted(meta.keys()) if isinstance(meta, dict) else []}
  try:
    with open(os.path.join(work, "blob.bin"), "rb") as f: blob = f.read()
    sha = hashlib.sha256(blob).hexdigest()[:16]
  except Exception:
    blob, sha = b"", None
  dl = os.environ.get("DL_INFO", "0 0")
  out["file"]["download"] = {"status": status(dl), "bytes": len(blob), "sha_prefix": sha}
else:
  out["file"] = {"skipped": "no W0_BOX_FILE_ID"}
print(json.dumps(out))
EOF
