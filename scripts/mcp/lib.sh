# scripts/mcp/lib.sh — shared MCP task library.
#
# Sourcing this file has no side effects (functions only; no `set`
# lines here — scripts set their own flags). `set -x`/xtrace is
# forbidden in every mcp script (enforced by scripts/mcp_test.go):
# credentials live in shell variables and must never hit a transcript.
#
# Exit codes (all scripts): 0 = complete; 1 = failed to observe/run;
# 2 = usage/env (missing input, bad permissions); 3 = missing
# dependency; 4 = secret-hygiene refusal (evidence would leak;
# nothing written).

mcp_ex_run=1
mcp_ex_usage=2
mcp_ex_dep=3
mcp_ex_secret=4

mcp_err() { printf 'mcp: %s\n' "$*" >&2; }

# mcp_need CMD... — exit 3 naming the first missing command.
mcp_need() {
  for _c in "$@"; do
    if ! command -v "$_c" >/dev/null 2>&1; then
      mcp_err "missing required command: $_c"
      exit 3
    fi
  done
}

# mcp_repo_root — studio repo root (these tools run inside the repo).
mcp_repo_root() {
  git rev-parse --show-toplevel 2>/dev/null || {
    mcp_err "not inside the studio repo (git rev-parse failed)"
    exit 2
  }
}

# mcp_work — disposable T3 scratch dir (default under /tmp).
mcp_work() {
  printf '%s\n' "${MCP_T3_WORK:-/tmp/studio-mcp-t3}"
}

# mcp_evidence_dir — plans/evidence/wu-mcp1 (override-able).
mcp_evidence_dir() {
  if [ -n "${MCP_EVIDENCE_DIR:-}" ]; then
    printf '%s\n' "$MCP_EVIDENCE_DIR"
  else
    _root="$(mcp_repo_root)" || exit 2
    printf '%s\n' "$_root/plans/evidence/wu-mcp1"
  fi
}

mcp_utc() { date -u +%Y-%m-%dT%H:%M:%SZ; }

# mcp_next_log STEM — first free plans/evidence/wu-mcp1/<stem>-vN.log.
# Prints the path; never overwrites an existing log.
mcp_next_log() {
  _dir="$(mcp_evidence_dir)" || exit 2
  mkdir -p "$_dir" || { mcp_err "cannot create $_dir"; exit 2; }
  _n=1
  while [ -e "$_dir/$1-v$_n.log" ]; do _n=$((_n + 1)); done
  printf '%s\n' "$_dir/$1-v$_n.log"
}

# mcp_log_header LOG CMD — prepend run metadata to a transcript.
mcp_log_header() {
  _sha="$(git -C "$(mcp_repo_root)" rev-parse --short HEAD 2>/dev/null || printf 'unknown')"
  {
    printf '# utc: %s\n' "$(mcp_utc)"
    printf '# target: %s\n' "$_sha"
    printf '# command: %s\n' "$2"
  } >>"$1"
}

# mcp_redact SECRETS_FILE — stream stdin to stdout replacing every
# fixed string listed in SECRETS_FILE (one per line) with <redacted>.
# Used on all transcripts; secrets never reach evidence or terminal.
# Line-streamed (never whole-read): callers tee live output during
# long legs. Precondition: secrets are single-line tokens (true for
# DSNs, passwords, keys — a secret containing a newline would not
# match across the line boundary). Byte-identical to whole-read
# replacement for all single-line secrets.
mcp_redact() {
  python3 -c '
import sys
pats = [l.rstrip("\n") for l in open(sys.argv[1]) if l.strip()]
out = sys.stdout
for line in sys.stdin:
    for p in pats:
        line = line.replace(p, "<redacted>")
    out.write(line)
    out.flush()
' "$1"
}

# mcp_redact_selftest SECRETS_FILE SECRET — prove the redactor kills
# SECRET before any streaming starts (fail-closed canary: callers
# abort instead of streaming past a broken redactor). Returns 0 iff
# the secret is fully redacted.
mcp_redact_selftest() {
  _got="$(printf '%s\n' "$2" | mcp_redact "$1")"
  [ "$_got" = "<redacted>" ]
}
