#!/usr/bin/env bash
# probe.sh — H1 RTT comparison probe. Same code runs on the owner
# terminal and on an iad micro-machine (via repo clone), so the two
# legs are directly comparable. Prints TIMINGS ONLY (never the DSN).
# Usage:
#   probe.sh local <dsn-file> <tag>    # measure here (psql needed)
#   probe.sh remote <dsn-file> <tag>    # measure on iad via Fly
#   probe.sh fromenv <tag>             # measure with $PROBE_DSN (remote entry)
#   probe.sh summarize <tag> <phaseAB> <logfile>  # median/p95/min/max
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"

N=20

# query_loop <tag> — warm + phase A (20x single-query invocations:
# connect+query each) + phase B (one session, per-query \timing).
# DSN comes from $PROBE_DSN (never printed).
query_loop() {
  local tag="$1" i s e ms
  export PGCONNECT_TIMEOUT=10
  # System roots for verify-full (same trust basis as the Go pgx path;
  # psql otherwise demands ~/.postgresql/root.crt). Explicit bundle
  # first: psql <16 does not accept the `system` value. Verification
  # stays on in all cases.
  if [ -f /etc/ssl/certs/ca-certificates.crt ]; then
    export PGSSLROOTCERT=/etc/ssl/certs/ca-certificates.crt
  else
    export PGSSLROOTCERT=system
  fi
  psql "$PROBE_DSN" -X -qAt -c 'SELECT 1' >/dev/null || { echo "$tag: warm query failed" >&2; return 1; }
  echo "== $tag phaseA connect+query x$N =="
  for i in $(seq 1 $N); do
    s=$(date +%s%N)
    psql "$PROBE_DSN" -X -qAt -c 'SELECT 1' >/dev/null || { echo "$tag: query $i failed" >&2; return 1; }
    e=$(date +%s%N)
    ms=$(awk "BEGIN {printf \"%.1f\", ($e - $s) / 1000000}")
    echo "$tag A q$i: ${ms}ms"
  done
  echo "== $tag phaseB warm-session per-query x$N =="
  {
    echo '\timing on'
    for i in $(seq 1 $N); do echo "SELECT 1;"; done
  } | psql "$PROBE_DSN" -X -qAt 2>&1 | grep -E "^Time:" | awk -v tag="$tag" '{print tag " B: " $0}'
}

summarize() { # <tag> <phaseAB> <logfile>
  local tag="$1" phase="$2" log="$3"
  grep -E "$tag $phase" "$log" | grep -oE '[0-9]+\.[0-9]+ ?ms' | grep -oE '[0-9.]+' | sort -n | awk '
    { v[NR] = $1 }
    END {
      if (NR == 0) { print "none"; exit 1 }
      mid = int((NR + 1) / 2)
      p95 = int(NR * 0.95 + 0.999)
      if (p95 < 1) p95 = 1
      if (p95 > NR) p95 = NR
      printf "n=%d median=%.1fms p95=%.1fms min=%.1fms max=%.1fms\n", NR, v[mid], v[p95], v[1], v[NR]
    }'
}

mode="${1:-}"
case "$mode" in
  summarize)
    summarize "$2" "$3" "$4"
    ;;
  fromenv)
    [ -n "${PROBE_DSN:-}" ] || { echo "probe: PROBE_DSN unset" >&2; exit 2; }
    query_loop "$2"
    ;;
  fromenvexit)
    # Remote entry with exit marker (bootstrap trap cleared pre-exec).
    trap 'echo RUNNER_EXITCODE=$?' EXIT
    [ -n "${PROBE_DSN:-}" ] || { echo "probe: PROBE_DSN unset" >&2; exit 2; }
    query_loop "$2"
    ;;
  local)
    [ -f "$2" ] || { echo "probe: DSN file missing: $2" >&2; exit 2; }
    command -v psql >/dev/null || { echo "probe: local psql missing" >&2; exit 2; }
    PROBE_DSN="$(cat "$2")"
    export PROBE_DSN
    query_loop "$3"
    ;;
  remote)
    DSN_FILE="$2"; TAG="$3"
    APP="${HOSTED_RUNNER_APP:-studio-hosted-runner}"
    REGION="${HOSTED_RUNNER_REGION:-iad}"
    IMAGE="${HOSTED_RUNNER_IMAGE:-docker.io/library/golang:1.27-bookworm}"
    command -v fly >/dev/null || { echo "probe: flyctl missing" >&2; exit 2; }
    [ -f "$DSN_FILE" ] || { echo "probe: DSN file missing: $DSN_FILE" >&2; exit 2; }
    COMMIT="$(git -C "$ROOT" rev-parse HEAD)"
    NAME="probe-$(date -u +%Y%m%dT%H%M%SZ)-$$"
    SECRET_KEY="PROBE_DSN"
    IMPORTED=0
    cleanup() {
      if [ "$IMPORTED" = "1" ]; then
        hr_secret_remove "$APP" "$SECRET_KEY" >/dev/null 2>&1 || echo "WARN: probe secret may remain" >&2
      fi
      if ! hr_machine_gone "$APP" "$NAME"; then
        mid="$(fly machine list -a "$APP" --json 2>/dev/null | jq -r --arg n "$NAME" '.[] | select(.name==$n) | .id' | head -1)"
        if [ -n "$mid" ]; then
          fly machine destroy "$mid" -a "$APP" --force >/dev/null 2>&1 || true
        fi
      fi
    }
    trap cleanup EXIT INT TERM
    hr_secret_import "$APP" "$SECRET_KEY" "$DSN_FILE" >/dev/null 2>&1 || { echo "probe: secret import failed" >&2; exit 1; }
    IMPORTED=1
    PLOG="$(mktemp)"
    export HR_RUN_ENV=""
    if marked="$(hr_run_job "$APP" "$NAME" "$REGION" "$IMAGE" shared-cpu-1x 512 600 "$PLOG" -- sh -c "trap 'echo RUNNER_EXITCODE=\$?' EXIT; set -e
        export DEBIAN_FRONTEND=noninteractive
        if ! command -v git >/dev/null || ! command -v psql >/dev/null; then apt-get update -qq && apt-get install -y -qq git postgresql-client >/dev/null 2>&1; fi
        rm -rf /src && git clone -q --no-checkout https://github.com/PithomLabs/miniapp-studio.git /src
        cd /src && git checkout -q $COMMIT
        test \"\$(git rev-parse HEAD)\" = \"$COMMIT\"
        trap - EXIT
        exec scripts/hosted-runner/probe.sh fromenvexit $TAG")"; then
      grep -E "$TAG (A|B)" "$PLOG"
      if [ "$marked" != "0" ]; then
        echo "probe: remote failed (exit $marked); remote log tail:" >&2
        tail -25 "$PLOG" >&2
      fi
      rm -f "$PLOG"
      exit "$marked"
    fi
    echo "probe: remote job failed; last log lines:" >&2
    tail -15 "$PLOG" >&2
    rm -f "$PLOG"
    exit 1
    ;;
  *)
    echo "usage: probe.sh {local|remote|fromenv|summarize} ..." >&2
    exit 2
    ;;
esac
