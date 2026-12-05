#!/usr/bin/env bash
# Miniapp Studio one-time bootstrap: identities, service-owned secrets,
# config, delegation token, assets, service start, and verification.
#
# Security contract (enforced below, not just documented):
# - Runs as root (re-execs via sudo); secret values transit only
#   root-owned memory and service-owned files. Never run unwrapped.
# - Refuses non-TTY stdin: no piped/agent-driven secret entry, ever.
# - Verifies its own integrity confirmation against owner-recorded
#   values; never self-attests (the hash printed here is convenience
#   only — the verdict is the owner's typed confirmation).
# - Values never appear in argv, env, logs, or transcripts.
# - Idempotent: safe to re-run; reports created/present/fixed per item.
# - `set -x` is forbidden in this file (lint-asserted): tracing would
#   print secret values.
set -euo pipefail

VERSION="bootstrap/1"
SERVICE_USER="miniapp-studio"
AGENT_USER="studio-agent"
AGENT_GROUP="miniapp-users"

PREFIX="/"
DRY_RUN=0
ALLOW_UNPRIVILEGED_TEST=0
RESET_SECRETS=0
REPO_ROOT=""
STUDIO_BIN=""
TENANT="acme"

usage() {
  cat >&2 <<EOF
usage: bootstrap.sh [--prefix DIR] [--dry-run] [--tenant T] [--reset-secrets]
       [--allow-unprivileged-test] [--repo DIR] [--studio-bin PATH]

One-time Studio provisioning. Must run on a TTY; re-execs under sudo.
--prefix temp-dir + --allow-unprivileged-test is the test seam (refused
for any non-temp prefix).
EOF
}

log()  { printf '%s\n' "$*"; }
fail() { printf 'bootstrap: FAIL: %s\n' "$*" >&2; exit 1; }

GO_BIN=""; OPENCODE_BIN=""; PREBUILT=""
while [ $# -gt 0 ]; do
  case "$1" in
    --prefix) PREFIX="$2"; shift 2;;
    --dry-run) DRY_RUN=1; shift;;
    --tenant) TENANT="$2"; shift 2;;
    --reset-secrets) RESET_SECRETS=1; shift;;
    --allow-unprivileged-test) ALLOW_UNPRIVILEGED_TEST=1; shift;;
    --repo) REPO_ROOT="$2"; shift 2;;
    --studio-bin) STUDIO_BIN="$2"; shift 2;;
    --go-bin) GO_BIN="$2"; shift 2;;
    --opencode-bin) OPENCODE_BIN="$2"; shift 2;;
    --prebuilt) PREBUILT="$2"; shift 2;;
    -h|--help) usage; exit 0;;
    *) fail "unknown flag $1 (see --help)";;
  esac
done

case "$TENANT" in
  *[^a-z0-9-]*|"") fail "tenant must be [a-z0-9-] (got ${TENANT:-empty})";;
esac

# Re-exec carriers, defined before first use (set -u).
DRY_FLAG=""; RESET_FLAG=""; REPO_FLAG=""; BIN_FLAG=""; GO_FLAG=""; OC_FLAG=""; PREBUILT_FLAG=""
[ "$DRY_RUN" = "1" ] && DRY_FLAG="--dry-run"
[ "$RESET_SECRETS" = "1" ] && RESET_FLAG="--reset-secrets"
[ -n "$REPO_ROOT" ] && REPO_FLAG="--repo $REPO_ROOT"
[ -n "$STUDIO_BIN" ] && BIN_FLAG="--studio-bin $STUDIO_BIN"

is_temp_prefix() {
  case "$PREFIX" in
    /tmp/*|/var/tmp/*) return 0;;
    *) return 1;;
  esac
}

# --- path boundary: one normalization point for every PREFIX-derived path --
# Raw "$PREFIX/suffix" concatenation is forbidden (with PREFIX=/ it yields
# //prefixed paths that persist into /etc/passwd homes and unit files).
# canon_prefix runs once here; every path below is built with pjoin.
case "$0" in
  /*) _PL_SELF="$0";;
  *) _PL_SELF="$(pwd)/$0";; # pwd is a builtin: safe before toolchain check
esac
# Builtins only here (${var%/*}, no dirname/cd): this block runs before
# the toolchain check, which tests behavior under a stub PATH.
_PL_LIB="${_PL_SELF%/*}/lib/paths.sh"
[ -f "$_PL_LIB" ] || fail "path library missing ($_PL_LIB)"
# shellcheck disable=SC1090
. "$_PL_LIB"
_PR_LIB="${_PL_SELF%/*}/lib/prompt.sh"
[ -f "$_PR_LIB" ] || fail "prompt library missing ($_PR_LIB)"
# shellcheck disable=SC1090
. "$_PR_LIB"
PREFIX="$(canon_prefix "$PREFIX")" || fail "noncanonical --prefix (must be absolute, no .. components)"
unset _PL_SELF _PL_LIB

if [ "$ALLOW_UNPRIVILEGED_TEST" = "1" ]; then
  is_temp_prefix || fail "--allow-unprivileged-test requires a temp --prefix"
fi



# --- mode detection (pure): test runs stay unprivileged ----------------------
TEST_MODE=0
if [ "$(id -u)" != "0" ] && [ "$ALLOW_UNPRIVILEGED_TEST" = "1" ]; then
  log "test mode: continuing unprivileged under temp prefix"
  TEST_MODE=1
fi

# --- toolchain (pre-elevation): resolve with the OWNER's PATH -----------
# Root's minimal PATH lacks user-local toolchains, so resolution and the
# studio build happen here, before any re-exec. Results ride explicit
# flags across the boundary (never env).
if [ -z "$REPO_ROOT" ]; then
  case "$0" in
    /*) _SELF="$0";;
    *) _SELF="$(pwd)/$0";;
  esac
  REPO_ROOT="$(cd "$(dirname "$_SELF")/.." && pwd)"
fi
if [ "$DRY_RUN" != "1" ]; then
  if [ -z "$GO_BIN" ]; then
    GO_BIN="$(command -v go)" || fail "go toolchain not on PATH (install Go, then re-run bootstrap)"
  fi
  [ -x "$GO_BIN" ] || fail "go binary $GO_BIN not executable"
  if [ -z "$OPENCODE_BIN" ]; then
    OPENCODE_BIN="$(command -v opencode)" || fail "opencode binary not on PATH (agents need it; install first, then re-run bootstrap)"
  fi
  [ -x "$OPENCODE_BIN" ] || fail "opencode binary $OPENCODE_BIN not executable"
  if [ -z "$PREBUILT" ]; then
    PREBUILT_DIR="$(mktemp -d "${TMPDIR:-/tmp}/studio-prebuilt.XXXXXX")" || fail "prebuild staging failed"
    PREBUILT="$PREBUILT_DIR/studio"
    (cd "$REPO_ROOT" && "$GO_BIN" build -o "$PREBUILT" ./cmd/studio) || fail "go build failed"
    log "prebuilt studio binary staged"
  fi
  GO_FLAG="--go-bin $GO_BIN"; OC_FLAG="--opencode-bin $OPENCODE_BIN"; PREBUILT_FLAG="--prebuilt $PREBUILT"
fi

# --- paths ----------------------------------------------------------------
if [ -z "$REPO_ROOT" ]; then
  REPO_ROOT="$(cd "$(dirname "$SCRIPT_SELF")/.." && pwd)"
fi
STATE_DIR="$(pjoin "$PREFIX" /var/lib/miniapp-studio)" || fail "path join failed (STATE_DIR)"
SECRETS_DIR="$STATE_DIR/secrets"
SECRETS_FILE="$SECRETS_DIR/secrets.env"
OPERATORS_FILE="$STATE_DIR/operators.json"
AGENT_HOME="$(pjoin "$PREFIX" /var/lib/studio-agent)" || fail "path join failed (AGENT_HOME)"
SUDOERS_DST="$(pjoin "$PREFIX" /etc/sudoers.d/miniapp-studio)" || fail "path join failed (SUDOERS_DST)"
UNIT_DST="$(pjoin "$PREFIX" /etc/systemd/system/miniapp-studio.service)" || fail "path join failed (UNIT_DST)"
UNIT_SRC="$REPO_ROOT/deploy/systemd/miniapp-studio.service"
if [ -z "$STUDIO_BIN" ]; then
  STUDIO_BIN="$(pjoin "$PREFIX" /usr/local/bin/studio)" || fail "path join failed (STUDIO_BIN)"
fi
if [ -n "${SUDO_USER:-}" ]; then
  OWNER_HOME="$(getent passwd "$SUDO_USER" | cut -d: -f6)"
else
  OWNER_HOME="$HOME"
fi
# Test seam (guarded): redirect the owner tree under a temp prefix.
# Production runs never set BOOTSTRAP_TEST_HOME (refused outside test mode).
if [ -n "${BOOTSTRAP_TEST_HOME:-}" ]; then
  if [ "$TEST_MODE" != "1" ]; then
    fail "BOOTSTRAP_TEST_HOME is test-only (refusing production-shaped run)"
  fi
  OWNER_HOME="$BOOTSTRAP_TEST_HOME"
fi
OWNER_CONFIG="$OWNER_HOME/.config/miniapp-studio/config.env"
OWNER_TOKEN="$OWNER_HOME/.config/miniapp-studio/operator-token.txt"

# --- dry-run support -------------------------------------------------------
if [ "$DRY_RUN" = "1" ]; then
  log "DRY-RUN: would verify toolchain + repo at $REPO_ROOT"
  log "DRY-RUN: would ensure users $SERVICE_USER, $AGENT_USER, group $AGENT_GROUP"
  log "DRY-RUN: would ensure dirs $STATE_DIR $AGENT_HOME with ownership/modes"
  log "DRY-RUN: would prompt for registry secrets + secret-file contents (stdin, no echo)"
  log "DRY-RUN: would write $SECRETS_FILE (0600, atomic) + reference-only $OWNER_CONFIG (inert; nothing loads it)"
  log "DRY-RUN: would issue operator token + register its hash"
  log "DRY-RUN: would install unit + agent template + polkit rule (hash-verified), remove retired sudoers drop-in, start service, run doctor"
  log "DRY-RUN: no changes made"
  exit 0
fi

# --- privilege: whole run is root-owned ----------------------------------
if [ "$(id -u)" != "0" ] && [ "$TEST_MODE" != "1" ]; then
  log "re-executing under sudo so secret memory is root-owned..."
  # shellcheck disable=SC2086
  exec sudo --preserve-env=TERM "$0" --prefix "$PREFIX" $DRY_FLAG $RESET_FLAG --tenant "$TENANT" $REPO_FLAG $BIN_FLAG $GO_FLAG $OC_FLAG $PREBUILT_FLAG
fi
if [ -z "${SUDO_USER:-}" ] && [ "$TEST_MODE" != "1" ]; then
  fail "run via sudo from your owner account (bare root shells cannot resolve the owner identity)"
fi

# --- step 0: integrity gate (before anything else) -----------------------
if [ ! -t 0 ]; then
  fail "stdin is not a terminal: secret entry requires an interactive owner terminal (refusing piped/agent-driven run)"
fi

SCRIPT_SELF="$0"
case "$SCRIPT_SELF" in
  /*) ;;
  *) SCRIPT_SELF="$(pwd)/$SCRIPT_SELF";;
esac
if command -v sha256sum >/dev/null 2>&1; then
  SCRIPT_HASH="$(sha256sum "$SCRIPT_SELF" | awk '{print $1}')"
else
  SCRIPT_HASH="unavailable (no sha256sum)"
fi
log "bootstrap integrity gate:"
log "  script: $SCRIPT_SELF"
log "  sha256: $SCRIPT_HASH"
log "Confirm ALL of: (1) this matches your independently recorded review value,"
log "  (2) the source baseline was reviewed and authorized, (3) no agent is running."
printf 'Type yes to proceed: '
read -r CONFIRM
if [ "$CONFIRM" != "yes" ]; then
  fail "integrity not confirmed; refusing to proceed"
fi


need() { command -v "$1" >/dev/null 2>&1 || fail "missing prerequisite: $1"; }
need install; need visudo; need systemctl; need useradd; need getent; need stty
# go/opencode resolve pre-elevation (owner PATH), never here: root's
# minimal PATH cannot see user-local toolchains.

# as_owner runs its arguments as the invoking owner (no-op wrapper in
# test mode, where the invoker already is the owner).
as_owner() {
  if [ "$TEST_MODE" = "1" ] || [ -z "${SUDO_USER:-}" ]; then
    "$@"
  else
    sudo -u "$SUDO_USER" "$@"
  fi
}

# own path user group mode: chown+chmod, skipped in test mode (where the
# invoker owns everything already).
own() {
  if [ "$TEST_MODE" = "1" ]; then
    return 0
  fi
  chown "$2:$3" "$1" || fail "chown $1 failed"
  chmod "$4" "$1" || fail "chmod $1 failed"
}

# --- step 1: install studio (prebuilt pre-elevation) -------------------------
log "== studio binary =="
[ -x "$PREBUILT" ] || fail "prebuilt binary missing ($PREBUILT)"
if [ -x "$STUDIO_BIN" ] && cmp -s "$PREBUILT" "$STUDIO_BIN"; then
  log "  present: $STUDIO_BIN matches fresh build"
else
  mkdir -p "$(dirname "$STUDIO_BIN")" || fail "mkdir bin dir failed"
  # Stage + atomic rename (never cp-overwrite): re-runs must not fail
  # with ETXTBSY while the previous service still executes the old
  # binary, and must never leave a truncated executable behind.
  # install(1) refuses cross-device renames internally; cp+chmod+mv is
  # explicit. The temp lives beside the target (same filesystem).
  BINTMP="$(mktemp "$(dirname "$STUDIO_BIN")/.studio.XXXXXX")" || fail "binary stage failed"
  cp "$PREBUILT" "$BINTMP" || { rm -f "$BINTMP"; fail "install binary failed"; }
  chown root:root "$BINTMP" 2>/dev/null || true
  chmod 0755 "$BINTMP" || { rm -f "$BINTMP"; fail "chmod binary failed"; }
  mv -f "$BINTMP" "$STUDIO_BIN" || { rm -f "$BINTMP"; fail "install binary failed"; }
  log "  installed: $STUDIO_BIN"
fi
STUDIO="$STUDIO_BIN"
case "$PREBUILT" in
  /tmp/studio-prebuilt.*|/var/tmp/studio-prebuilt.*) rm -rf "$(dirname "$PREBUILT")" || true;;
esac
# Agent runtime needs a self-contained opencode binary: a symlink into
# the owner's toolchain dangles inside the agent unit (ProtectHome +
# 0700 owner tree block it), so LookPath fails. Install a root-owned
# COPY at the system path (refreshed on every bootstrap re-run, like
# the studio binary); remove the legacy owner-tree symlink if present.
OC_BIN="$(pjoin "$PREFIX" /usr/local/bin/opencode)" || fail "path join failed (OC_BIN)"
OC_LEGACY="$(pjoin "$PREFIX" /usr/bin/opencode)" || fail "path join failed (OC_LEGACY)"
if [ -L "$OC_LEGACY" ]; then
  rm -f "$OC_LEGACY" || fail "legacy opencode symlink removal failed"
  log "  removed legacy symlink: $OC_LEGACY"
elif [ -e "$OC_LEGACY" ]; then
  log "  present: $OC_LEGACY is a real file (left untouched; $OC_BIN takes precedence on agent PATH)"
fi
if [ -x "$OC_BIN" ] && cmp -s "$OPENCODE_BIN" "$OC_BIN"; then
  log "  present: $OC_BIN matches $OPENCODE_BIN"
else
  mkdir -p "$(dirname "$OC_BIN")" || fail "mkdir opencode dir failed"
  OC_TMP="$(mktemp "$(dirname "$OC_BIN")/.opencode.XXXXXX")" || fail "opencode stage failed"
  cp "$OPENCODE_BIN" "$OC_TMP" || { rm -f "$OC_TMP"; fail "opencode copy failed"; }
  chown root:root "$OC_TMP" 2>/dev/null || true
  chmod 0755 "$OC_TMP" || { rm -f "$OC_TMP"; fail "opencode chmod failed"; }
  mv -f "$OC_TMP" "$OC_BIN" || { rm -f "$OC_TMP"; fail "opencode install failed"; }
  OC_VER="$("$OC_BIN" --version 2>/dev/null | head -1 || true)"
  log "  installed: $OC_BIN${OC_VER:+ ($OC_VER)}"
fi

# --- step 2: identities + dirs ---------------------------------------------
log "== identities =="
ensure_user() { # name home shell
  local name="$1" home="$2" shell="$3"
  if [ "$TEST_MODE" = "1" ]; then
    log "  skipped (test mode): user $name"
    return 0
  fi
  if id "$name" >/dev/null 2>&1; then
    log "  present: user $name"
  else
    useradd --system --home "$home" --shell "$shell" "$name" || fail "useradd $name failed"
    log "  created: user $name"
  fi
}
ensure_user "$SERVICE_USER" "$STATE_DIR" "/usr/sbin/nologin"
ensure_user "$AGENT_USER" "$AGENT_HOME" "/usr/sbin/nologin"
if [ "$TEST_MODE" != "1" ]; then
  usermod -L "$AGENT_USER" >/dev/null 2>&1 || true
  if getent group "$AGENT_GROUP" >/dev/null 2>&1; then
    log "  present: group $AGENT_GROUP"
  else
    groupadd "$AGENT_GROUP" || fail "groupadd failed"
    log "  created: group $AGENT_GROUP"
  fi
  if id -nG "$SUDO_USER" 2>/dev/null | tr ' ' '\n' | grep -qx "$AGENT_GROUP"; then
    log "  present: $SUDO_USER in $AGENT_GROUP"
  else
    usermod -aG "$AGENT_GROUP" "$SUDO_USER" || fail "usermod $SUDO_USER failed"
    log "  added: $SUDO_USER to $AGENT_GROUP (takes effect at next login; sg covers this run)"
  fi
else
  log "  skipped (test mode): agent lock + group"
fi

log "== directories =="
ensure_dir() { # path owner group mode
  if [ ! -d "$1" ]; then
    mkdir -p "$1" || fail "mkdir $1 failed"
    log "  created: $1"
  else
    log "  present: $1"
  fi
  own "$1" "$2" "$3" "$4"
}
ensure_dir "$SECRETS_DIR" "$SERVICE_USER" "$SERVICE_USER" "0700"
# Spool: service-owned, agent-group traverse-only + setgid. The agent
# reaches exactly its own job dir (named by its instance id); group
# inheritance keeps runtime-created job dirs accessible without chown.
ensure_dir "$STATE_DIR/spool" "$SERVICE_USER" "$AGENT_USER" "2730"
ensure_dir "$AGENT_HOME" "$AGENT_USER" "$AGENT_USER" "0700"
ensure_dir "$AGENT_HOME/work" "$AGENT_USER" "$AGENT_USER" "0700"
ensure_dir "$AGENT_HOME/.config" "$AGENT_USER" "$AGENT_USER" "0700"

# --- stale temp cleanup (reported, never silent) ---------------------------
STALE="$(find "$SECRETS_DIR" -maxdepth 1 -name '.secrets.*' 2>/dev/null || true)"
if [ -n "$STALE" ]; then
  # shellcheck disable=SC2086
  rm -f $STALE || fail "stale temp cleanup failed"
  log "  cleaned stale temp files from an interrupted run"
fi

# --- step 3: secrets (atomic collect → validate → install) ------------------
log "== secrets =="
if [ -s "$SECRETS_FILE" ] && [ "$RESET_SECRETS" != "1" ]; then
  # Idempotent re-run: a file that validates is kept, never re-entered.
  if "$STUDIO" config validate-secrets --file "$SECRETS_FILE" >/dev/null 2>&1; then
    log "  present: $SECRETS_FILE validates (kept; --reset-secrets to re-enter)"
    SKIP_SECRETS_ENTRY=1
  else
    fail "$SECRETS_FILE exists but is invalid (refusing to overwrite; re-run with --reset-secrets to re-enter)"
  fi
fi
if [ "$RESET_SECRETS" = "1" ]; then
  printf 'Type RESET to delete existing secrets and re-enter: '
  read -r RESET_CONFIRM
  if [ "$RESET_CONFIRM" != "RESET" ]; then
    fail "reset not confirmed; refusing to proceed"
  fi
  rm -f "$SECRETS_FILE"
  log "  reset: removed existing secrets file"
fi
if [ "${SKIP_SECRETS_ENTRY:-0}" != "1" ]; then
NAMES="$("$STUDIO" config list-secrets --names-only)" || fail "list-secrets failed"
[ -n "$NAMES" ] || fail "empty secret set"
TMP_SECRETS="$(mktemp "$SECRETS_DIR/.secrets.XXXXXX")" || fail "temp secrets file failed"
chmod 0600 "$TMP_SECRETS" || fail "chmod temp secrets failed"
trap 'rm -f "${TMP_SECRETS:-}"' EXIT
ABORTED=0
while IFS= read -r NAME; do
  [ -n "$NAME" ] || continue
  VALUE=""
  if ! secret_prompt VALUE "$NAME: "; then
    ABORTED=1; break
  fi
  printf '%s=%s\n' "$NAME" "$VALUE" >> "$TMP_SECRETS" || { ABORTED=1; break; }
  VALUE=""
done <<EOF_NAMES
$NAMES
EOF_NAMES
if [ "$ABORTED" = "1" ]; then
  rm -f "$TMP_SECRETS"
  fail "secret entry aborted: no secrets file written (safe to retry)"
fi
"$STUDIO" config validate-secrets --file "$TMP_SECRETS" || fail "candidate secrets failed validation"
own "$TMP_SECRETS" "$SERVICE_USER" "$SERVICE_USER" "0600"
mv "$TMP_SECRETS" "$SECRETS_FILE" || fail "atomic install failed"
trap - EXIT
log "  installed: $SECRETS_FILE (atomic, validated)"
fi

# --- step 3b: secret-file contents (Fly token) -------------------------------
log "== secret files =="
while IFS='=' read -r VAR TARGET; do
  [ -n "$VAR" ] || continue
  DEST="$SECRETS_DIR/$TARGET"
  case "$DEST" in
    "$SECRETS_DIR"/*) ;;
    *) fail "refusing unsafe secret-file target $TARGET";;
  esac
  if [ -s "$DEST" ]; then
    log "  present: $VAR already provisioned"
    continue
  fi
  FVAL=""
  if ! secret_prompt FVAL "$VAR (value for $TARGET): "; then
    fail "secret-file entry aborted"
  fi
  if [ -z "$FVAL" ]; then
    fail "empty value for $VAR; refusing to write"
  fi
  FTMP="$(mktemp "$SECRETS_DIR/.file.XXXXXX")" || fail "temp file failed"
  chmod 0600 "$FTMP" || fail "chmod temp failed"
  printf '%s' "$FVAL" > "$FTMP" || fail "write temp failed"
  FVAL=""
  own "$FTMP" "$SERVICE_USER" "$SERVICE_USER" "0600"
  mv "$FTMP" "$DEST" || fail "atomic install of $TARGET failed"
  log "  installed: $DEST"
done < <("$STUDIO" config list-secret-files)

# --- step 4: owner reference + token + operators ------------------------------
# The service reads ZERO owner-tree paths (its --config dependency was
# removed: the 0700 owner directory blocks the service identity's
# traversal). config.env is a reference template only — inert, never
# loaded by the control plane. Written once when missing, left alone
# afterwards; operators/operators.json keeps hashes service-side.
log "== owner config =="
OWNER_CONFIG_DIR="$(dirname "$OWNER_CONFIG")"
mkdir -p "$OWNER_CONFIG_DIR" || fail "mkdir $OWNER_CONFIG_DIR failed"
if [ -n "${SUDO_USER:-}" ]; then
  SUDO_UID="$(id -u "$SUDO_USER")"; SUDO_GID="$(id -g "$SUDO_USER")"
  chown "$SUDO_UID:$SUDO_GID" "$OWNER_CONFIG_DIR"; chmod 0700 "$OWNER_CONFIG_DIR"
fi
if [ ! -f "$OWNER_CONFIG" ]; then
  "$STUDIO" config template --out "$OWNER_CONFIG" >/dev/null 2>&1 || fail "reference template render failed"
  if [ -n "${SUDO_USER:-}" ]; then
    SUDO_UID="$(id -u "$SUDO_USER")"; SUDO_GID="$(id -g "$SUDO_USER")"
    chown "$SUDO_UID:$SUDO_GID" "$OWNER_CONFIG"; chmod 0600 "$OWNER_CONFIG"
  fi
  log "  installed reference-only: $OWNER_CONFIG (inert; nothing loads it)"
else
  log "  present: $OWNER_CONFIG (left untouched; reference only)"
fi

log "== operator token =="
TOKEN_OUT="${OWNER_CONFIG_DIR}/operator-token.txt"
TOKEN_CAPTURE="$(mktemp)" || fail "capture temp failed"
if as_owner "$STUDIO" config token-issue --out "$TOKEN_OUT" > "$TOKEN_CAPTURE" 2>&1; then
  HASH_LINE="$(grep -oE 'login_token_sha256: [0-9a-f]{64}' "$TOKEN_CAPTURE" | awk '{print $2}' || true)"
else
  # token-issue refuses when the file exists: reusing a provisioned token
  # is idempotent, not an error — but the hash must already be registered.
  if grep -q "refusing to overwrite" "$TOKEN_CAPTURE" 2>/dev/null; then
    log "  present: operator token file (left untouched)"
    if [ ! -s "$OPERATORS_FILE" ]; then
      # Token exists but its hash was never registered (interrupted run):
      # recompute the hash from the file (hash only, value never printed)
      # instead of stranding the operator. The registered hash covers the
      # raw token bytes (file content minus trailing newline).
      HASH_LINE="$(tr -d '\n' < "$TOKEN_OUT" 2>/dev/null | sha256sum | awk '{print $1}')"
      [ -n "$HASH_LINE" ] || fail "could not re-derive token hash; run token-rotate explicitly"
      log "  re-derived missing operator hash from existing token file"
    else
      HASH_LINE="present"
    fi
  else
    cat "$TOKEN_CAPTURE" >&2
    rm -f "$TOKEN_CAPTURE"
    fail "token-issue failed"
  fi
fi
rm -f "$TOKEN_CAPTURE"
[ -n "$HASH_LINE" ] || fail "could not read token hash from token-issue output"
if [ "$HASH_LINE" != "present" ]; then
  OPTMP="$(mktemp "$STATE_DIR/.operators.XXXXXX")" || fail "operators temp failed"
  chmod 0600 "$OPTMP" || fail "chmod temp failed"
  printf '[{"tenant":"%s","login_token_sha256":"%s"}]\n' "$TENANT" "$HASH_LINE" > "$OPTMP" || fail "operators temp failed"
  own "$OPTMP" "$SERVICE_USER" "$SERVICE_USER" "0600"
  mv "$OPTMP" "$OPERATORS_FILE" || fail "operators install failed"
  log "  registered operator hash in $OPERATORS_FILE"
fi

# --- step 5: assets ------------------------------------------------------------
log "== assets =="
UNIT_SRC="$REPO_ROOT/deploy/systemd/miniapp-studio.service"
AGENT_UNIT_SRC="$REPO_ROOT/deploy/systemd/studio-agent-job@.service"
POLKIT_SRC="$REPO_ROOT/deploy/polkit/10-miniapp-studio-agent.rules"
[ -f "$UNIT_SRC" ] || fail "missing asset $UNIT_SRC"
[ -f "$AGENT_UNIT_SRC" ] || fail "missing asset $AGENT_UNIT_SRC"
[ -f "$POLKIT_SRC" ] || fail "missing asset $POLKIT_SRC"
log "--- systemd unit (review) ---"
cat "$UNIT_SRC"
log "--- agent template unit (review) ---"
cat "$AGENT_UNIT_SRC"
log "--- polkit rule (review) ---"
cat "$POLKIT_SRC"
log "--- sudoers (retired Phase 4: drop-in will be REMOVED, not installed) ---"
printf 'Type install to write these assets: '
read -r INSTALL_CONFIRM
if [ "$INSTALL_CONFIRM" != "install" ]; then
  fail "asset install not confirmed"
fi
# UNIT_DST was built once via pjoin in the paths block above.
mkdir -p "$(dirname "$UNIT_DST")"
MAIN_TMP="$(mktemp "$(dirname "$UNIT_DST")/.unit.XXXXXX")" || fail "unit temp failed"
sed "s/OWNER_USERNAME/${SUDO_USER:-root}/g" "$UNIT_SRC" > "$MAIN_TMP" || { rm -f "$MAIN_TMP"; fail "unit render failed"; }
grep -q "OWNER_USERNAME" "$MAIN_TMP" && { rm -f "$MAIN_TMP"; fail "unit still contains unsubstituted OWNER_USERNAME"; }
# Structural pin for the bootstrap-socket fix: the rendered unit must
# reference zero owner-tree paths (the 0700 owner directory blocks the
# service identity's traversal). --config is gone from serve-control.
grep -qE '/home/|/root/|\$HOME|--config' "$MAIN_TMP" && { rm -f "$MAIN_TMP"; fail "unit references an owner-tree path (socket-fix invariant violated)"; }
chmod 0644 "$MAIN_TMP" || { rm -f "$MAIN_TMP"; fail "unit chmod failed"; }
mv -f "$MAIN_TMP" "$UNIT_DST" || { rm -f "$MAIN_TMP"; fail "unit install failed"; }
# Phase 4 retirement: the sudo dispatch path is deleted, so its
# drop-in must not exist. Remove exactly this file (never a
# directory), then prove sudoers as a whole still parses.
if [ -e "$SUDOERS_DST" ] || [ -L "$SUDOERS_DST" ]; then
  [ -f "$SUDOERS_DST" ] || fail "refusing to remove non-file $SUDOERS_DST"
  rm -f "$SUDOERS_DST" || fail "sudoers drop-in removal failed"
  log "  removed retired sudoers drop-in: $SUDOERS_DST"
else
  log "  absent (already retired): $SUDOERS_DST"
fi
if [ "$TEST_MODE" != "1" ]; then
  visudo -c >/dev/null || fail "visudo -c failed after sudoers removal"
fi
# Agent template unit + polkit rule: atomic stage-and-rename (P2-3
# lesson: never redirect-install over a live unit file). The template
# has no substitutions — byte-identical install, verified; the polkit
# rule likewise.
AGENT_UNIT_DST="$(pjoin "$PREFIX" /etc/systemd/system/studio-agent-job@.service)" || fail "path join failed (AGENT_UNIT_DST)"
POLKIT_DST="$(pjoin "$PREFIX" /etc/polkit-1/rules.d/10-miniapp-studio-agent.rules)" || fail "path join failed (POLKIT_DST)"
mkdir -p "$(dirname "$AGENT_UNIT_DST")" "$(dirname "$POLKIT_DST")"
UNIT_TMP="$(mktemp "$(dirname "$AGENT_UNIT_DST")/.unit.XXXXXX")" || fail "unit temp failed"
cp "$AGENT_UNIT_SRC" "$UNIT_TMP" || fail "unit stage failed"
chmod 0644 "$UNIT_TMP" || fail "unit chmod failed"
mv -f "$UNIT_TMP" "$AGENT_UNIT_DST" || fail "agent unit install failed"
cmp -s "$AGENT_UNIT_SRC" "$AGENT_UNIT_DST" || fail "installed agent unit differs from reviewed asset"
RULE_TMP="$(mktemp "$(dirname "$POLKIT_DST")/.rule.XXXXXX")" || fail "rule temp failed"
cp "$POLKIT_SRC" "$RULE_TMP" || fail "rule stage failed"
chmod 0644 "$RULE_TMP" || fail "rule chmod failed"
mv -f "$RULE_TMP" "$POLKIT_DST" || fail "polkit rule install failed"
cmp -s "$POLKIT_SRC" "$POLKIT_DST" || fail "installed polkit rule differs from reviewed asset"
log "  installed + verified unit, agent template, and polkit rule (sudoers retired)"
if [ "$PREFIX" = "/" ]; then
  systemctl daemon-reload || fail "daemon-reload failed"
  # restart (not enable --now): re-runs must pick up a fresh binary
  # even when an old instance is already active.
  systemctl enable --quiet miniapp-studio || fail "service enable failed"
  systemctl restart miniapp-studio || fail "service start failed"
  # Poll the socket itself: is-active can report active during restart
  # backoff while nothing listens. Thirty seconds, then fail loudly.
  SOCK="$(pjoin "$PREFIX" /run/miniapp-studio/control.sock)" || fail "path join failed (SOCK)"
  READY=0
  for _try in $(seq 1 30); do
    if [ -S "$SOCK" ]; then READY=1; break; fi
    sleep 1
  done
  if [ "$READY" != "1" ]; then
    fail "control socket never appeared (service failing to boot; inspect: sudo journalctl -u miniapp-studio)"
  fi
  log "  service active, socket present"
else
  log "  skipped systemctl under --prefix (test mode)"
fi

# --- step 6: verify --------------------------------------------------------------
# Doctor needs a running service, which test mode never starts: verify
# there is limited to the static checks the script already performed.
if [ "$TEST_MODE" = "1" ]; then
  log "== verify =="
  log "  skipped live doctor under --prefix (test mode); static checks above are the verdict"
  log "bootstrap complete: test-mode run finished"
  exit 0
fi
log "== verify =="
CONTROL_SOCK="$(pjoin "$PREFIX" /run/miniapp-studio/control.sock)" || fail "path join failed (CONTROL_SOCK)"
DOCTOR_BASE=("$STUDIO" config doctor
  --control-socket "$CONTROL_SOCK"
  --operator-token-file "$TOKEN_OUT"
  --agent-home "$AGENT_HOME")
# Owner pass skips root-only rows (covered by the privileged pass);
# the privileged pass asserts everything including sudo-gated rows.
OWNER_DOCTOR_ARGS=("${DOCTOR_BASE[@]}" --skip-sudo-gated)
# Fresh group credentials matter: the owner's login session predates its
# miniapp-users membership, so a direct dial can fail where sg succeeds.
# Probes and runs carry stdin /dev/null plus timeout so a failing sg can
# never hang on a password prompt (doctor prompts for nothing itself).
sg_usable() {
  command -v sg >/dev/null 2>&1 || return 1
  command -v timeout >/dev/null 2>&1 || return 1
  as_owner timeout 10 sg "$AGENT_GROUP" -c true </dev/null >/dev/null 2>&1
}
if sg_usable; then
  log "  owner doctor via sg($AGENT_GROUP) (fresh group credentials)"
  # shellcheck disable=SC2086,SC2046
  as_owner timeout 120 sg "$AGENT_GROUP" -c "$(printf '%q ' "${OWNER_DOCTOR_ARGS[@]}")" </dev/null \
    || fail "owner doctor pass failed"
else
  log "  sg unavailable; trying direct (log out/in if socket permission fails)"
  as_owner "${OWNER_DOCTOR_ARGS[@]}" </dev/null \
    || fail "owner doctor pass failed (if socket permission denied: log out and back in for the new group, then re-run bootstrap)"
fi
"$STUDIO" config doctor --control-socket "$CONTROL_SOCK" --operator-token-file "$TOKEN_OUT" --agent-home "$AGENT_HOME" || fail "privileged doctor pass failed"
log "bootstrap complete: all rows ready"
