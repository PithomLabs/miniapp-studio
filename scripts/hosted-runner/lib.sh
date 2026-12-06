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
  # NOTE: import/unset exit nonzero on machine-less apps (cosmetic
  # deploy error) while the mutation lands — verify by STATE below,
  # not by exit code.
  fly secrets import -a "$app" <"$tmp" >/dev/null 2>&1 || true
  shred -u "$tmp" 2>/dev/null || rm -f "$tmp"
  # Presence propagates asynchronously — poll briefly.
  local i
  for i in $(seq 1 6); do
    if fly secrets list -a "$app" --json 2>/dev/null | grep -q "\"$key\""; then
      return 0
    fi
    sleep 5
  done
  return 1
}

# hr_secret_remove <app> <key> — unset and VERIFY absence (fails loud
# if the key still lists afterwards; absence also propagates async).
hr_secret_remove() {
  local app="$1" key="$2" i
  fly secrets unset "$key" -a "$app" >/dev/null 2>&1 || true
  for i in $(seq 1 6); do
    if ! fly secrets list -a "$app" --json 2>/dev/null | grep -q "\"$key\""; then
      return 0
    fi
    sleep 5
  done
  return 1
}

# hr_machine_gone <app> <name> — true iff no machine carries the name.
hr_machine_gone() {
  local app="$1" name="$2"
  ! fly machine list -a "$app" --json 2>/dev/null | grep -q "\"$name\""
}

# hr_machine_id <app> <name> — print the machine ID (fails if absent).
hr_machine_id() {
  local app="$1" name="$2"
  fly machine list -a "$app" --json 2>/dev/null | jq -r --arg n "$name" '.[] | select(.name==$n) | .id' | head -1
}

# hr_machine_image <app> <id> — resolved image digest, field-picked
# (NEVER dump full machine config: it embeds env values). Polls up to
# ~60s: the field populates shortly after launch, not instantly.
hr_machine_image() {
  local app="$1" id="$2" i digest
  for i in $(seq 1 12); do
    digest="$(fly machine status "$id" -a "$app" --json 2>/dev/null | jq -r '.image_ref.digest // empty')"
    if [ -n "$digest" ]; then
      printf '%s' "$digest"
      return 0
    fi
    sleep 5
  done
  return 1
}

# hr_machine_wait <app> <id> <timeout_s> — poll until stopped/destroyed
# (0) or timeout (124). The command's exit code is NOT in the API
# (exit_code fields stay null); callers parse their own EXITMARKER
# line from the fetched logs instead.
hr_machine_wait() {
  local app="$1" id="$2" timeout_s="$3" start now st bad=0
  local poll="${HR_WAIT_POLL_SECS:-10}"
  start=$(date +%s)
  while :; do
    # Per-poll timeout (preventive): the 45min ceiling is checked between
    # polls, so a hung status call would suspend it indefinitely.
    st="$(timeout 60 fly machine status "$id" -a "$app" --json 2>/dev/null | jq -r '.state // empty')"
    case "$st" in
      stopped|suspended|destroyed|failed) return 0 ;; # terminal; caller validates via exit marker
      "") bad=$((bad + 1)); [ "$bad" -ge 6 ] && return 1 ;; # persistent unreadable ≈ gone (v11: one blip killed a healthy run)
      *) bad=0 ;;
    esac
    now=$(date +%s)
    if [ $((now - start)) -ge "$timeout_s" ]; then return 124; fi
    sleep "$poll"
  done
}

# hr_machine_logs <app> <id> — recent logs for one machine (works
# post-stop; color codes stripped by callers as needed).
hr_machine_logs() {
  fly logs -a "$1" -m "$2" --no-tail 2>/dev/null
}

# hr_run_job — full ephemeral-machine lifecycle with exit propagation:
# launch (no --rm: explicit control), wait for terminal state, fetch
# logs, parse our RUNNER_EXITCODE marker, destroy, verify gone.
# Usage: hr_run_job <app> <name> <region> <image> <size> <mem> <timeout_s> <logfile> -- <cmd...>
# Extra machine env arrives via HR_RUN_ENV (space-separated -e pairs;
# values must not contain literal spaces — DSNs never do).
# Prints the remote exit code on stdout; returns nonzero on any
# infrastructure failure (launch/wait/fetch/destroy/marker).
hr_run_job() {
  local app="$1" name="$2" region="$3" image="$4" size="$5" mem="$6" timeout_s="$7" log="$8"
  shift 8
  [ "${1:-}" = "--" ] && shift
  # shellcheck disable=SC2086
  if ! fly machine run "$image" -a "$app" -r "$region" --name "$name" \
    --vm-size "$size" --vm-memory "$mem" --restart no ${HR_RUN_ENV:-} \
    -- "$@" >>"$log" 2>&1; then
    echo "job $name: launch failed" >>"$log"
    return 1
  fi
  local mid
  mid="$(hr_machine_id "$app" "$name")"
  if [ -z "$mid" ]; then
    echo "job $name: launched machine not found" >>"$log"
    return 1
  fi
  local digest
  if digest="$(hr_machine_image "$app" "$mid" 2>/dev/null)" && [ -n "$digest" ]; then
    echo "job $name: image $digest" >>"$log"
  fi
  local wcode=0
  hr_machine_wait "$app" "$mid" "$timeout_s" || wcode=$?
  echo "--- remote output ($name) ---" >>"$log"
  hr_machine_logs "$app" "$mid" 2>/dev/null | sed -r 's/\x1b\[[0-9;]*m//g' >>"$log" || true
  echo "--- end remote output ---" >>"$log"
  fly machine destroy "$mid" -a "$app" --force >/dev/null 2>&1 || true
  if ! hr_machine_gone "$app" "$name"; then
    echo "job $name: machine NOT destroyed" >>"$log"
    return 1
  fi
  if [ "$wcode" -ne 0 ]; then
    echo "job $name: wait failed ($wcode)" >>"$log"
    return 1
  fi
  local marked
  marked="$(grep -oE "RUNNER_EXITCODE=[0-9]+" "$log" | tail -1 | cut -d= -f2)"
  if [ -z "$marked" ]; then
    echo "job $name: NO EXIT MARKER" >>"$log"
    return 1
  fi
  echo "$marked"
  return 0
}
