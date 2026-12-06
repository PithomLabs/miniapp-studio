#!/usr/bin/env bash
# T3-agent setup (M3): build the studio binary, mint TWO disposable MCP
# credentials (owner-control + agent-worker with a registered agent id),
# and write a disposable opencode project with two MCP servers
# (studio-owner, studio-worker). Wipes and recreates the scratch dir
# (documented disposable). File-driven (dev.dsn pattern): DB/operator
# paths resolve from overridable vars; nothing is exported by hand.
# Prints the evidence log path. Secrets (values, hashes) never touch
# stdout or logs — only paths do. Evidence lands in wu-mcp2.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need go openssl python3 opencode

ROOT="$(mcp_repo_root)" || exit 2
export MCP_EVIDENCE_DIR="$ROOT/plans/evidence/wu-mcp2"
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
AGENT_ID="${MCP_T3_AGENT:-w-t3-1}"
case "$AGENT_ID" in
  *[!A-Za-z0-9._-]* | "" | -* | .* | _*) mcp_err "bad agent id (charset [A-Za-z0-9._-], leading alnum)"; exit 2 ;;
esac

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

# The two trust domains stay in separate files: the owner credential
# must never be present in the worker's environment or workspace.
umask 077
OWNER_KEY="$(openssl rand -hex 32)" || { mcp_err "owner key mint failed"; exit 1; }
WORKER_KEY="$(openssl rand -hex 32)" || { mcp_err "worker key mint failed"; exit 1; }
printf '%s' "$OWNER_KEY" >"$WORK/t3-owner.key"
printf '%s' "$WORKER_KEY" >"$WORK/t3-worker.key"
OWNER_HASH="$(printf '%s' "$OWNER_KEY" | openssl dgst -sha256 -r | awk '{print $1}')"
WORKER_HASH="$(printf '%s' "$WORKER_KEY" | openssl dgst -sha256 -r | awk '{print $1}')"
python3 - >"$WORK/t3-owner-keys.json" <<EOF
import json
print(json.dumps({"keys": [{"key_sha256": "$OWNER_HASH", "tenant": "$TENANT", "class": "owner-control", "label": "t3-agent-owner"}]}))
EOF
python3 - >"$WORK/t3-worker-keys.json" <<EOF
import json
print(json.dumps({"keys": [{"key_sha256": "$WORKER_HASH", "tenant": "$TENANT", "class": "agent-worker", "label": "t3-agent-worker", "agent_id": "$AGENT_ID"}]}))
EOF
chmod 600 "$WORK/t3-owner-keys.json" "$WORK/t3-worker-keys.json"
# Secrets sidecar for transcript redaction (0600, scratch only).
printf '%s\n%s\n%s\n%s\n' "$OWNER_KEY" "$OWNER_HASH" "$WORKER_KEY" "$WORKER_HASH" >"$WORK/.secrets"
chmod 600 "$WORK/.secrets"
OWNER_KEY=""; OWNER_HASH=""; WORKER_KEY=""; WORKER_HASH=""

cat >"$WORK/project/opencode.json" <<EOF
{"\$schema": "https://opencode.ai/config.json",
 "mcp": {
  "studio-owner": {"type": "local",
   "command": ["$WORK/studio-mcp", "mcp", "serve",
     "--dev", "--metadata-file", "$METADATA", "--dsn-file", "$DSN",
     "--operators-file", "$OPERATORS", "--keys-file", "$KEYS",
     "--grants-file", "$GRANTS", "--app-password-file", "$APPPW",
     "--marker-file", "$MARKER",
     "--mcp-keys-file", "$WORK/t3-owner-keys.json",
     "--mcp-key-file", "$WORK/t3-owner.key"],
   "environment": {"STUDIO_MCP_SKILLS_DIR": "$ROOT/skills/catalog"},
   "enabled": true},
  "studio-worker": {"type": "local",
   "command": ["$WORK/studio-mcp", "mcp", "serve",
     "--dev", "--metadata-file", "$METADATA", "--dsn-file", "$DSN",
     "--operators-file", "$OPERATORS", "--keys-file", "$KEYS",
     "--grants-file", "$GRANTS", "--app-password-file", "$APPPW",
     "--marker-file", "$MARKER",
     "--mcp-keys-file", "$WORK/t3-worker-keys.json",
     "--mcp-key-file", "$WORK/t3-worker.key"],
   "environment": {"STUDIO_MCP_SKILLS_DIR": "$ROOT/skills/catalog"},
   "enabled": true}}}
EOF

LOG="$(mcp_next_log t3-agent-setup)"
mcp_log_header "$LOG" "task mcp:t3-agent:setup"
{
  printf 'work=%s\n' "$WORK"
  printf 'tenant=%s agent=%s\n' "$TENANT" "$AGENT_ID"
  printf 'binary=%s (built ok)\n' "$WORK/studio-mcp"
  printf 'owner_keys=%s (0600)\n' "$WORK/t3-owner-keys.json"
  printf 'worker_keys=%s (0600)\n' "$WORK/t3-worker-keys.json"
  printf 'opencode_project=%s\n' "$WORK/project"
  printf 'dev_binding=%s\n' "$METADATA"
} >>"$LOG"
printf '%s\n' "$LOG"
