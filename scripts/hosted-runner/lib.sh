#!/usr/bin/env bash
# lib.sh — shared hosted-runner helpers (Fly Machines).
# Sourced by dispatch.sh and probe.sh. Assumes bash + flyctl + jq.
# Never prints secret values: configs are field-picked, transcripts
# are leak-checked by callers against the DSN file.

# hr_secret_import <app> <key> <value_file> — set a Fly secret from a
# file WITHOUT exposing the value in ps output (stdin redirect, not
# -e/argv). Verifies the key appears afterwards.
hr_secret_import() {
  local app="$1" key="$2" file="$3" tmp
  tmp="$(mktemp)" || return 1
  chmod 600 "$tmp" || { rm -f "$tmp"; return 1; }
  printf '%s=' "$key" >"$tmp"
  cat "$file" >>"$tmp"
  printf '\n' >>"$tmp"
  if ! fly secrets import -a "$app" <"$tmp" >/dev/null 2>&1; then
    shred -u "$tmp" 2>/dev/null || rm -f "$tmp"
    return 1
  fi
  shred -u "$tmp" 2>/dev/null || rm -f "$tmp"
  fly secrets list -a "$app" 2>/dev/null | grep -qE "^${key}[[:space:]]" || \
    fly secrets list -a "$app" --json 2>/dev/null | grep -q "\"$key\""
}

# hr_secret_remove <app> <key> — unset and VERIFY absence (fails loud
# if the key still lists afterwards).
hr_secret_remove() {
  local app="$1" key="$2"
  fly secrets unset "$key" -a "$app" >/dev/null 2>&1 || return 1
  if fly secrets list -a "$app" --json 2>/dev/null | grep -q "\"$key\""; then
    return 1
  fi
  return 0
}

# hr_machine_gone <app> <name> — true iff no machine carries the name.
hr_machine_gone() {
  local app="$1" name="$2"
  ! fly machine list -a "$app" --json 2>/dev/null | grep -q "\"$name\""
}

# hr_machine_image <app> <name> — resolved image digest, field-picked
# (NEVER dump full machine config: it embeds env values).
hr_machine_image() {
  local app="$1" name="$2" id
  id="$(fly machine list -a "$app" --json 2>/dev/null | jq -r --arg n "$name" '.[] | select(.name==$n) | .id' | head -1)"
  [ -n "$id" ] || return 1
  fly machine status "$id" -a "$app" --json 2>/dev/null | jq -r '.image_ref // .image // empty'
}
