# scripts/w0/lib.sh — shared W0 probe library.
#
# Sourcing this file has no side effects (functions only; no `set`
# lines here — probes set their own flags). `set -x`/xtrace is
# forbidden in every w0 script (enforced by scripts/w0_test.go):
# tokens live in shell variables and must never hit a transcript.
#
# Exit codes (all probes): 0 = observation complete, even when the
# observed state is negative (ok:false, resource absent — that is a
# finding, recorded in evidence); 1 = could not observe (transport,
# timeout, auth, parse failure); 2 = usage/env (missing input, bad
# permissions, CLI not logged in); 3 = missing dependency;
# 4 = secret-hygiene refusal (evidence would leak; nothing written).
#
# Subshell pitfall: `exit` inside $(...) exits only the subshell.
# Never capture a refusing helper (w0_secret_file, w0_repo_root)
# in command substitution and continue: either call it bare and
# reuse the input, or append `|| exit N` to the assignment.

w0_ex_probe=1
w0_ex_usage=2
w0_ex_dep=3
w0_ex_secret=4

w0_err() { printf 'w0: %s\n' "$*" >&2; }

# w0_need CMD... — exit 3 naming the first missing command.
w0_need() {
  for _c in "$@"; do
    if ! command -v "$_c" >/dev/null 2>&1; then
      w0_err "missing required command: $_c"
      exit 3
    fi
  done
}

# w0_repo_root — studio repo root (these tools run inside the repo).
w0_repo_root() {
  git rev-parse --show-toplevel 2>/dev/null || {
    w0_err "not inside the studio repo (git rev-parse failed)"
    exit 2
  }
}

# w0_evidence_dir — W0_EVIDENCE_DIR override or plans/w0/evidence.
w0_evidence_dir() {
  if [ -n "${W0_EVIDENCE_DIR:-}" ]; then
    printf '%s\n' "$W0_EVIDENCE_DIR"
  else
    _root="$(w0_repo_root)" || exit 2
    printf '%s\n' "$_root/plans/w0/evidence"
  fi
}

w0_utc() { date -u +%Y-%m-%dT%H:%M:%SZ; }

w0_stamp() { date -u +%Y%m%dT%H%M%SZ; }

# w0_millis — epoch milliseconds (python3; GNU date %N is not portable).
w0_millis() {
  python3 -c 'import time; print(int(time.time() * 1000))'
}

# w0_need_timeout — require timeout(1) or gtimeout (macOS coreutils).
# Records the winner in _W0_TIMEOUT_BIN. Exit 3 naming both if absent.
w0_need_timeout() {
  if command -v timeout >/dev/null 2>&1; then
    _W0_TIMEOUT_BIN="timeout"
  elif command -v gtimeout >/dev/null 2>&1; then
    _W0_TIMEOUT_BIN="gtimeout"
  else
    w0_err "missing required command: timeout (or gtimeout)"
    exit 3
  fi
}

# w0_with_timeout SECS CMD... — run under the timeout binary,
# passing its exit code through unchanged (124 on timeout).
w0_with_timeout() {
  _wt_secs="$1"
  shift
  w0_need_timeout
  "$_W0_TIMEOUT_BIN" "$_wt_secs" "$@"
}

# w0_handle STRING — stable 12-hex handle for an ID (python3),
# printed with a trailing newline.
w0_handle() {
  printf '%s' "$1" | python3 -c 'import hashlib,sys; print(hashlib.sha256(sys.stdin.buffer.read()).hexdigest()[:12])'
}

# w0_secret_file PATH WHAT — path must be set and name an existing
# regular 0600 non-empty file. Prints the path. Never prints content.
w0_secret_file() {
  _p="${1:-}"
  _w="${2:-secret file}"
  [ -n "$_p" ] || {
    w0_err "$_w not set (empty path)"
    exit 2
  }
  [ -f "$_p" ] || {
    w0_err "$_w not found: $_p"
    exit 2
  }
  # Mode via python3: stat -c (GNU) and stat -f (BSD) disagree.
  _mode="$(python3 -c 'import os,sys; print(oct(os.stat(sys.argv[1]).st_mode & 0o777)[2:])' "$_p" 2>/dev/null)" || _mode=""
  [ "$_mode" = "600" ] || {
    w0_err "$_w must be mode 0600 (saw ${_mode:-unknown}): $_p"
    exit 2
  }
  [ -s "$_p" ] || {
    w0_err "$_w is empty: $_p"
    exit 2
  }
  printf '%s\n' "$_p"
}

# w0_redact_check FILE — exit 4 if FILE matches secret-value
# patterns. Evidence must carry handles/booleans/counts, never
# credential values, connection IDs, or token-shaped strings.
w0_redact_check() {
  _f="$1"
  if grep -qE 'Bearer [A-Za-z0-9._~-]|xox[baprs]-[A-Za-z0-9-]+|gh[pousr]_[A-Za-z0-9_]+|gho_[A-Za-z0-9_]+|BEGIN .*PRIVATE KEY|api\.sprites\.dev/v1/gateway/[a-z]+/[A-Za-z0-9_.-]{6,}|"(token|access_token|secret)"[[:space:]]*:[[:space:]]*"[^"<$][^"]*"' "$_f"; then
    w0_err "secret-hygiene refusal: evidence matches a secret-value pattern; nothing written"
    exit 4
  fi
}

# w0_json_validate FILE WHAT — exit 1 unless FILE is valid JSON.
w0_json_validate() {
  jq empty "$1" 2>/dev/null || {
    w0_err "$2 did not return valid JSON"
    exit 1
  }
}

# w0_envelope PROBE RESULTFILE — wrap result JSON in the standard
# envelope {probe, at, mode, result} on stdout. Mode is always
# "live" here: these probes make real read-only calls (or honestly
# fail); stub/mock runs happen only in tests, never in evidence.
w0_envelope() {
  _probe="$1"
  _res="$2"
  jq -n --arg probe "$_probe" --arg at "$(w0_utc)" --arg mode "live" \
    --slurpfile result "$_res" \
    '{probe: $probe, at: $at, mode: $mode, result: $result[0]}'
}

# w0_write_evidence NAME SRCFILE — validate JSON, redact-check,
# then atomically write <dir>/<name>-<stamp>.json and refresh
# latest-<name>.json. Prints the written path.
w0_write_evidence() {
  _name="$1"
  _src="$2"
  w0_json_validate "$_src" "evidence for $_name"
  w0_redact_check "$_src"
  _dir="$(w0_evidence_dir)"
  mkdir -p "$_dir" || {
    w0_err "cannot create evidence dir: $_dir"
    exit 1
  }
  _dest="$_dir/$_name-$(w0_stamp).json"
  _tmp="$_dest.$$tmp"
  cp "$_src" "$_tmp" && mv "$_tmp" "$_dest" || {
    w0_err "cannot write evidence: $_dest"
    rm -f "$_tmp"
    exit 1
  }
  cp "$_dest" "$_dir/latest-$_name.json" || {
    w0_err "cannot refresh latest-$_name.json"
    exit 1
  }
  printf '%s\n' "$_dest"
}
