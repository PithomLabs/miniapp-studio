#!/usr/bin/env bash
# W0 Fly probe (read-only). Records app/machine/secrets/release
# inventory shapes. Every flyctl call below is a read; `secrets
# list` prints names only, never values.
# Env: W0_FLY_APP (optional; app-scoped checks skipped without),
# W0_TIMEOUT_SECS (default 90), W0_EVIDENCE_DIR.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

w0_need fly jq python3
w0_need_timeout
APP="${W0_FLY_APP:-}"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
flycap() { # NAME... — run fly, capture head -30 + exit code.
  _name="$1"
  shift
  if w0_with_timeout "${W0_TIMEOUT_SECS:-90}" fly "$@" >"$WORK/$_name.txt" 2>&1; then
    echo "$_name:0" >>"$WORK/rc.txt"
  else
    echo "$_name:$?" >>"$WORK/rc.txt"
  fi
  head -n 30 "$WORK/$_name.txt" >"$WORK/$_name.head" 2>/dev/null || true
}
: >"$WORK/rc.txt"
flycap apps apps list
if [ -n "$APP" ]; then
  flycap status status -a "$APP"
  flycap machines machines list -a "$APP"
  flycap secrets secrets list -a "$APP"
  flycap releases releases -a "$APP"
  HAVE_APP=1
else
  HAVE_APP=0
fi
export WORK HAVE_APP APP

if ! python3 - >"$WORK/result.json" <<'EOF'
import json, os
work = os.environ["WORK"]
rc = {}
try:
    for line in open(os.path.join(work, "rc.txt")):
        k, _, v = line.strip().partition(":")
        rc[k] = int(v)
except Exception:
    pass
def head(name):
    try:
        with open(os.path.join(work, name + ".head")) as f:
            return [ln.rstrip("\n") for ln in f][:30]
    except Exception:
        return []
out = {"apps": {"exit": rc.get("apps"), "head": head("apps")}}
if os.environ["HAVE_APP"] == "1":
    for name in ("status", "machines", "secrets", "releases"):
        out[name] = {"exit": rc.get(name), "head": head(name)}
    out["app"] = os.environ["APP"]
else:
    out["app"] = {"skipped": "no W0_FLY_APP"}
print(json.dumps(out))
EOF
then
  w0_err "could not shape fly evidence"
  exit 1
fi

w0_json_validate "$WORK/result.json" "fly evidence shaping"
ENVF="$WORK/envelope.json"
w0_envelope "fly" "$WORK/result.json" >"$ENVF"
w0_write_evidence "fly" "$ENVF"
