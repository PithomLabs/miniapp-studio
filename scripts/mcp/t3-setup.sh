#!/usr/bin/env bash
# T3 setup: build the studio binary, mint a disposable MCP credential
# + keys file (0600), and write a disposable opencode project config.
# Wipes and recreates the scratch dir (documented disposable).
# File-driven (dev.dsn pattern): DB/operator/key paths resolve from
# overridable vars defaulting to the dev binding files; nothing is
# exported by hand. Prints the evidence log path. Secrets (values,
# hashes) never touch stdout or logs — only paths do.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need go openssl python3 opencode

ROOT="$(mcp_repo_root)" || exit 2
resolve() {
  _p="$1"
  case "$_p" in
    /*) printf '%s\n' "$_p" ;;
    ./*) printf '%s\n' "$ROOT/${_p#./}" ;;
    *) printf '%s\n' "$ROOT/$_p" ;;
  esac
}
METADATA="$(resolve "${MCP_DEV_METADATA:-$HOME/.config/miniapp-studio/dev-neon.json}")"
DSN="$(resolve "${MCP_DEV_DSN:-$HOME/.config/miniapp-studio/dev.dsn}")"
OPERATORS="$(resolve "${MCP_DEV_OPERATORS:-$HOME/.config/miniapp-studio/operators.json}")"
KEYS="$(resolve "${MCP_DEV_KEYS:-$HOME/.config/miniapp-studio/miniapp-keys.json}")"
GRANTS="$(resolve "${MCP_DEV_GRANTS:-$HOME/.config/miniapp-studio/miniapp-grants.json}")"
APPPW="$(resolve "${MCP_DEV_APP_PASSWORD:-$HOME/.config/miniapp-studio/app-role.pw}")"
MARKER="$(resolve "${MCP_DEV_MARKER:-$HOME/.config/miniapp-studio/dev-serve.json}")"
for _f in "$METADATA" "$DSN"; do
  [ -f "$_f" ] || { mcp_err "missing dev binding file: $_f (run task dev:bind first)"; exit 2; }
done
for _f in "$OPERATORS" "$KEYS" "$GRANTS" "$APPPW" "$MARKER"; do
  [ -f "$_f" ] || { mcp_err "missing dev serve file: $_f (run task dev:serve-init first)"; exit 2; }
done
# The MCP credential tenant must resolve to a framework credential or
# every tool call fails closed server-side. Verify against operator
# tenant names only (hashes/credentials never printed).
TENANT="${MCP_T3_TENANT:-t-live-a}"
if ! TENANT="$TENANT" OPS="$OPERATORS" python3 - <<'EOF'
import json, os, sys
doc = json.load(open(os.environ["OPS"]))
tenants = sorted({o.get("tenant", "") for o in doc.get("operators", [])} - {""})
want = os.environ["TENANT"]
if want not in tenants:
    print("provisioned tenants: %s" % (", ".join(tenants) or "(none)"), file=sys.stderr)
    sys.exit("mcp: tenant %r has no framework credential (set MCP_T3_TENANT to a provisioned tenant)" % want)
EOF
then
  exit 2
fi

WORK="$(mcp_work)"
case "$WORK" in
  /tmp/*) ;;
  *) mcp_err "refusing scratch outside /tmp: $WORK"; exit 2 ;;
esac
rm -rf "$WORK"
mkdir -p "$WORK/project" || { mcp_err "cannot create $WORK"; exit 2; }
chmod 700 "$WORK"

if ! (cd "$ROOT" && go build -o "$WORK/studio-mcp" ./cmd/studio) >/dev/null 2>&1; then
  mcp_err "studio build failed"
  exit 1
fi

umask 077
KEY="$(openssl rand -hex 32)" || { mcp_err "key mint failed"; exit 1; }
printf '%s' "$KEY" >"$WORK/t3.key"
HASH="$(printf '%s' "$KEY" | openssl dgst -sha256 -r | awk '{print $1}')"
python3 - >"$WORK/t3-keys.json" <<EOF
import json
print(json.dumps({"keys": [{"key_sha256": "$HASH", "tenant": "$TENANT", "class": "tenant-read", "label": "t3-probe"}]}))
EOF
chmod 600 "$WORK/t3-keys.json"
# Secrets sidecar for transcript redaction (0600, scratch only).
printf '%s\n%s\n' "$KEY" "$HASH" >"$WORK/.secrets"
chmod 600 "$WORK/.secrets"
KEY=""; HASH=""

cat >"$WORK/project/opencode.json" <<EOF
{"\$schema": "https://opencode.ai/config.json",
 "mcp": {"studio": {"type": "local",
   "command": ["$WORK/studio-mcp", "mcp", "serve",
     "--dev", "--metadata-file", "$METADATA", "--dsn-file", "$DSN",
     "--operators-file", "$OPERATORS", "--keys-file", "$KEYS",
     "--grants-file", "$GRANTS", "--app-password-file", "$APPPW",
     "--marker-file", "$MARKER",
     "--mcp-keys-file", "$WORK/t3-keys.json",
     "--mcp-key-file", "$WORK/t3.key"],
   "environment": {"STUDIO_MCP_SKILLS_DIR": "$ROOT/skills/catalog"},
   "enabled": true}}}
EOF

LOG="$(mcp_next_log t3-setup)"
mcp_log_header "$LOG" "task mcp:t3:setup"
{
  printf 'work=%s\n' "$WORK"
  printf 'tenant=%s\n' "$TENANT"
  printf 'binary=%s (built ok)\n' "$WORK/studio-mcp"
  printf 'keys_file=%s (0600)\n' "$WORK/t3-keys.json"
  printf 'opencode_project=%s\n' "$WORK/project"
  printf 'dev_binding=%s\n' "$METADATA"
} >>"$LOG"
printf '%s\n' "$LOG"
