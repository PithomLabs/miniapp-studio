# live-secrets.sh — one-time per-provider bind for live gates (sourced).
# Non-secret answers persist in a config file; each provider key persists
# in its own 0600 file under $HOME/.config/miniapp-studio (repo DSN/token
# convention). Stored keys load ONLY on interactive terminals (owner runs);
# non-interactive runs use env only, so automation can never spend.
# FORCE=1 re-prompts everything (rotation). Values are never printed.
# shellcheck disable=SC2148

live_state_dir() {
  local d="${HOME}/.config/miniapp-studio"
  mkdir -p "$d" && chmod 700 "$d"
  printf '%s' "$d"
}

live_config_file() { printf '%s/agent-live-config.env' "$(live_state_dir)"; }
live_key_file() { printf '%s/agent-live-%s.key' "$(live_state_dir)" "$1"; }

live_shquote() {
  local s="$1" out="'" c
  while IFS= read -r -n1 c; do
    if [ "$c" = "'" ]; then out="${out}'\\''"; else out="${out}${c}"; fi
  done <<< "$s"
  printf '%s' "${out}'"
}

# live_load_config fills UNSET vars from remembered non-secret answers.
# Explicit env (even set-but-empty, for clearing a remembered value)
# always wins over memory.
live_load_config() {
  local f line k v
  f="$(live_config_file)"
  [ -f "$f" ] || return 0
  while IFS= read -r line; do
    k="${line%%=*}"; v="${line#*=}"
    case "$k" in ""|\#*) continue;; esac
    if [ -z "${!k+x}" ]; then eval "export $k=$v"; fi
  done < "$f"
}

# live_save_config VAR=val ... merges answers into the config file.
live_save_config() {
  local f tmp kv k v
  f="$(live_config_file)"
  tmp="$(mktemp)"
  if [ -f "$f" ]; then cp "$f" "$tmp"; fi
  for kv in "$@"; do
    k="${kv%%=*}"; v="${kv#*=}"
    grep -v "^${k}=" "$tmp" > "${tmp}.n" 2>/dev/null || true
    mv "${tmp}.n" "$tmp"
    printf '%s=%s\n' "$k" "$(live_shquote "$v")" >> "$tmp"
  done
  mv "$tmp" "$f"
  chmod 600 "$f"
}

# live_key_load VAR name: silently set $VAR from its 0600 file when
# bound. Never prompts. TTY-only; no-op otherwise.
live_key_load() {
  local var="$1" name="$2" f val
  if [ ! -t 0 ]; then
    return 0
  fi
  f="$(live_key_file "$name")"
  if [ "${FORCE:-0}" != "1" ] && [ -s "$f" ]; then
    val="$(cat "$f")"
    export "$var=$val"
  fi
  unset val || true
}

# live_key VAR file-label: ensure $VAR is set from its 0600 file (prompt
# once and bind on first use or FORCE=1). TTY-only; no-op otherwise.
# Usage: live_key MODEL_API_KEY model "MODEL_API_KEY"
live_key() {
  local var="$1" name="$2" label="$3" f val
  if [ ! -t 0 ]; then
    return 0
  fi
  f="$(live_key_file "$name")"
  if [ "${FORCE:-0}" != "1" ] && [ -s "$f" ]; then
    val="$(cat "$f")"
    export "$var=$val"
    return 0
  fi
  printf '%s (input hidden, stored 0600 for reuse; empty skips): ' "$label" >&2
  IFS= read -rs val < /dev/tty || true
  printf '\n' >&2
  if [ -n "${val:-}" ]; then
    printf '%s' "$val" > "$f" && chmod 600 "$f"
    export "$var=$val"
  fi
  unset val || true
}
