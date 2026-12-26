#!/usr/bin/env bash
# Prove additive wireschema compatibility against a real published
# github.com/PithomLabs/miniapp-studio root module from the official Go
# proxy/sumdb, then compare affected exported packages.
#
# Ownership / scope:
# - COMPAT_VERSION/COMPAT_EXPECTED_SUM select the published root wire baseline.
# - Nested baseline module tags (runtime, sdk, kernel, t1) are absent on
#   origin and the Go proxy; sdk/runtime export comparisons therefore use
#   the authoritative main tree, which is tree-identical to the published
#   baseline.
# - This is pre-publication evidence only. It does not tag, publish, or
#   verify a candidate module against proxy.golang.org.
#
# Usage: task release:compat:v0210  (or task release:compat:v0211)
# Evidence: plans/evidence/<candidate>/compatibility/compat-<baseline>-vN.log
#           plus versioned fixture/API artifacts beside that log.
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
cd "$ROOT"

VERSION="${COMPAT_VERSION:-v0.2.10}"
EXPECTED_SUM="${COMPAT_EXPECTED_SUM:-h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=}"
CANDIDATE="${COMPAT_CANDIDATE_RELEASE:-v0.2.12}"
LABEL="v$(printf '%s' "$VERSION" | tr -d 'v.')"

EVDIR="${COMPAT_EVIDENCE_DIR:-$ROOT/plans/evidence/${CANDIDATE}/compatibility}"
mkdir -p "$EVDIR"
N=1
while [ -e "$EVDIR/compat-$LABEL-v$N.log" ]; do N=$((N + 1)); done
STEM="$EVDIR/compat-$LABEL-v$N"
LOG="$STEM.log"
LOG_REL="${LOG#$ROOT/}"

WORK="$(mktemp -d "${TMPDIR:-/tmp}/compat-${LABEL#v}.XXXXXX")"
cleanup() {
  chmod -R u+w "$WORK" 2>/dev/null || true
  rm -rf "$WORK" 2>/dev/null || true
}
trap cleanup EXIT

TARGET_SHA="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
SOURCE_STATUS="$(git status --porcelain --untracked-files=normal 2>/dev/null || true)"
if [ -n "$SOURCE_STATUS" ]; then
  TREE_STATE="dirty(worktree-or-untracked)"
else
  TREE_STATE="clean"
fi
BASE_REF="${COMPAT_BASE_REF:-origin/main}"
BASE_SHA="$(git rev-parse "$BASE_REF" 2>/dev/null || echo unknown)"
GO_VERSION="$(go version)"
GOOS_GOARCH="$(go env GOOS)/$(go env GOARCH)"
MODULE="github.com/PithomLabs/miniapp-studio"

export GOMODCACHE="$WORK/modcache"
export GOPROXY="${COMPAT_GOPROXY:-https://proxy.golang.org}"
export GOSUMDB="${COMPAT_GOSUMDB:-sum.golang.org}"
export GOWORK=off
export GOFLAGS=-buildvcs=false

log() { printf '%s\n' "$*" | tee -a "$LOG"; }
run() {
  printf '+ %s\n' "$*" | tee -a "$LOG"
  set +e
  "$@" 2>&1 | tee -a "$LOG"
  local code=${PIPESTATUS[0]}
  set -e
  if [ "$code" -ne 0 ]; then
    log "FAIL exit=$code command=$*"
    printf 'evidence: %s\n' "$LOG" >&2
    exit "$code"
  fi
}
capture() { # capture <artifact> <command...>
  local artifact="$1"; shift
  printf '+ %s > %s\n' "$*" "$artifact" | tee -a "$LOG"
  set +e
  "$@" >"$artifact" 2>>"$LOG"
  local code=$?
  set -e
  cat "$artifact" | tee -a "$LOG"
  if [ "$code" -ne 0 ]; then
    log "FAIL exit=$code command=$* artifact=$artifact"
    printf 'evidence: %s\n' "$LOG" >&2
    exit "$code"
  fi
}
capture_docs() { # capture_docs <artifact> <dir> <packages...>
  local artifact="$1" dir="$2"; shift 2
  : >"$artifact"
  local pkg code=0
  for pkg in "$@"; do
    printf '===== PACKAGE %s =====\n' "$pkg" >>"$artifact"
    set +e
    go -C "$dir" doc -all "$pkg" >>"$artifact" 2>>"$LOG"
    code=$?
    set -e
    if [ "$code" -ne 0 ]; then
      log "FAIL go doc -all $pkg in $dir exit=$code"
      printf 'evidence: %s\n' "$LOG" >&2
      exit "$code"
    fi
  done
  log "docs artifact: $artifact lines=$(wc -l <"$artifact") sha256=$(sha256sum "$artifact" | cut -d' ' -f1)"
}
run_diff() { # run_diff <artifact> <old> <new>
  local artifact="$1" old="$2" new="$3"
  set +e
  diff -u "$old" "$new" >"$artifact"
  local code=$?
  set -e
  if [ "$code" -gt 1 ]; then return "$code"; fi
  if [ -s "$artifact" ]; then
    log "diff artifact: $artifact sha256=$(sha256sum "$artifact" | cut -d' ' -f1)"
    cat "$artifact" | tee -a "$LOG"
  else
    log "diff artifact: $artifact (empty)"
  fi
  return 0
}

log "== $CANDIDATE additive compatibility proof vs published $VERSION =="
log "date: $(date -u +%Y%m%dT%H%M%SZ)"
log "command: ${COMPAT_COMMAND:-task release:compat:v0210}"
log "target_sha: $TARGET_SHA"
log "target_tree_state: $TREE_STATE"
log "baseline_source_ref: $BASE_REF@$BASE_SHA"
log "go_version: $GO_VERSION"
log "platform: $GOOS_GOARCH"
log "module: $MODULE@$VERSION"
log "goproxy: $GOPROXY"
log "gosumdb: $GOSUMDB"
log "evidence_log: $LOG_REL"
log

if [ "$TREE_STATE" != "clean" ]; then
  git status --short 2>/dev/null | tee -a "$LOG" || true
  log
fi

log "== 1. published module provenance and checksum =="
mkdir -p "$WORK/old"
cp "$ROOT/scripts/release/compat/v0210-v1probe.go.tmpl" "$WORK/old/main.go"
cat >"$WORK/old/go.mod" <<EOF
module compatprobe.example/v0210v1

go 1.27.3

require $MODULE $VERSION
EOF
MOD_JSON="$STEM.module.json"
capture "$MOD_JSON" go -C "$WORK/old" mod download -json "$MODULE@$VERSION"
MOD_DIR="$(python3 - "$MOD_JSON" <<'PY'
import json,sys
print(json.load(open(sys.argv[1]))["Dir"])
PY
)"
MOD_SUM="$(python3 - "$MOD_JSON" <<'PY'
import json,sys
print(json.load(open(sys.argv[1]))["Sum"])
PY
)"
MOD_ZIP="$(python3 - "$MOD_JSON" <<'PY'
import json,sys
print(json.load(open(sys.argv[1]))["Zip"])
PY
)"
MOD_GOMOD="$(python3 - "$MOD_JSON" <<'PY'
import json,sys
print(json.load(open(sys.argv[1]))["GoMod"])
PY
)"
MOD_GOMODSUM="$(python3 - "$MOD_JSON" <<'PY'
import json,sys
print(json.load(open(sys.argv[1]))["GoModSum"])
PY
)"
log "module_dir: $MOD_DIR"
log "module_zip: $MOD_ZIP"
log "module_go_mod: $MOD_GOMOD"
log "module_sum: $MOD_SUM"
log "module_go_mod_sum: $MOD_GOMODSUM"
if [ "$MOD_SUM" != "$EXPECTED_SUM" ]; then
  log "FAIL published module sum $MOD_SUM != expected $EXPECTED_SUM"
  exit 1
fi
log "published fingerprint: $MOD_DIR/wireschema/wireschema.go"
run sha256sum \
  "$MOD_DIR/wireschema/wireschema.go" \
  "$MOD_DIR/wireschema/wireschema_test.go" \
  "$MOD_ZIP" \
  "$MOD_GOMOD"
if [ -f "$WORK/modcache/cache/download/github.com/!pithom!labs/miniapp-studio/@v/${VERSION}.ziphash" ]; then
  log "cache_ziphash: $(cat "$WORK/modcache/cache/download/github.com/!pithom!labs/miniapp-studio/@v/${VERSION}.ziphash")"
fi
# The published root module go.mod requires miniapp-studio/sdk v0.0.0 and
# replaces it with ./sdk. Replace directives in dependencies are ignored by
# the main module, and nested baseline tags are absent from the proxy, so bind
# that otherwise-unused require to the sdk tree inside the same published zip.
# The wire probe imports only wireschema, which has stdlib-only imports.
log "probe sdk binding: replace github.com/PithomLabs/miniapp-studio/sdk => $MOD_DIR/sdk (unused by wireschema import graph)"
printf '\nreplace github.com/PithomLabs/miniapp-studio/sdk => %s/sdk\n' "$MOD_DIR" >>"$WORK/old/go.mod"
run go -C "$WORK/old" mod tidy
log

log "== 2. unchanged consumer compiles against $VERSION and candidate =="
mkdir -p "$WORK/cand"
cp "$ROOT/scripts/release/compat/v0210-v1probe.go.tmpl" "$WORK/cand/main.go"
cat >"$WORK/cand/go.mod" <<EOF
module compatprobe.example/v0210v1

go 1.27.3

require $MODULE v0.0.0

replace $MODULE => $ROOT

replace github.com/PithomLabs/miniapp-studio/sdk => $ROOT/sdk
EOF
run go -C "$WORK/cand" mod tidy
run go -C "$WORK/old" build -o "$WORK/oldprobe" .
run go -C "$WORK/cand" build -o "$WORK/candprobe" .
capture "$STEM.old-api.txt" "$WORK/oldprobe" verify-api
capture "$STEM.candidate-api.txt" "$WORK/candprobe" verify-api
run cmp "$STEM.old-api.txt" "$STEM.candidate-api.txt"
log "PASS unchanged consumer (unkeyed Node/Schema + v1 API) compiles and verifies on both"
log

log "== 3. real producer/reader bidirectional v1 proof =="
run "$WORK/oldprobe" emit "$STEM.$LABEL-old-v1.json"
run sha256sum "$STEM.$LABEL-old-v1.json"
run "$WORK/candprobe" emit "$STEM.candidate-v1.json"
run sha256sum "$STEM.candidate-v1.json"
run cmp "$STEM.$LABEL-old-v1.json" "$STEM.candidate-v1.json"
log "PASS candidate default output is byte-identical to $VERSION output"
run "$WORK/candprobe" read "$STEM.$LABEL-old-v1.json"
log "PASS candidate reader accepts published $VERSION output"
run "$WORK/oldprobe" read "$STEM.candidate-v1.json"
log "PASS real $VERSION reader accepts candidate default output"
log

log "== 4. in-memory tool schema envelope cannot be misread by $VERSION if accidentally marshaled =="
mkdir -p "$WORK/candv2"
cp "$ROOT/scripts/release/compat/v0210-v2probe.go.tmpl" "$WORK/candv2/main.go"
cat >"$WORK/candv2/go.mod" <<EOF
module compatprobe.example/v0210v1

go 1.27.3

require $MODULE v0.0.0

replace $MODULE => $ROOT

replace github.com/PithomLabs/miniapp-studio/sdk => $ROOT/sdk
EOF
run go -C "$WORK/candv2" mod tidy
run go -C "$WORK/candv2" build -o "$WORK/candv2probe" .
run "$WORK/candv2probe" emit-v2 "$STEM.candidate-v2.json"
run sha256sum "$STEM.candidate-v2.json"
run "$WORK/oldprobe" check-v2-rejected "$STEM.candidate-v2.json"
log "PASS real $VERSION reader rejects the versionless in-memory v2 envelope"
run "$WORK/candprobe" check-v2-rejected "$STEM.candidate-v2.json"
log "PASS candidate v1 parser rejects the versionless in-memory v2 envelope"
run "$WORK/candv2probe" read-old-v1 "$STEM.$LABEL-old-v1.json"
log "PASS candidate v1 parser reads $VERSION output"
log

log "== 5. affected exported APIs compared =="
# wireschema: actual published $VERSION module vs candidate package.
capture_docs "$STEM.$LABEL-wireschema.doc.txt" "$WORK/old" "$MODULE/wireschema"
capture_docs "$STEM.candidate-wireschema.doc.txt" "$WORK/cand" "$MODULE/wireschema"
run_diff "$STEM.wireschema.doc.diff" "$STEM.$LABEL-wireschema.doc.txt" "$STEM.candidate-wireschema.doc.txt"
# Old exported func/type/const signature lines must all survive. (Doc prose
# and additive declarations are allowed; review the full diff artifact.)
missing=0
while IFS= read -r line; do
  case "$line" in
    func\ *|type\ *|const\ *|var\ *)
      if ! grep -Fqx -- "$line" "$STEM.candidate-wireschema.doc.txt"; then
        log "FAIL removed/changed wireschema export line: $line"
        missing=1
      fi
      ;;
  esac
done <"$STEM.$LABEL-wireschema.doc.txt"
if [ "$missing" -ne 0 ]; then exit 1; fi
log "PASS all published $VERSION wireschema exported signature lines retained"

# sdk/runtime: nested baseline tags are absent remotely; compare against
# authoritative main (tree-identical to the published baseline).
if [ "$BASE_SHA" = "unknown" ]; then
  log "FAIL cannot resolve baseline ref $BASE_REF"
  exit 1
fi
mkdir -p "$WORK/base"
git archive "$BASE_SHA" | tar -x -C "$WORK/base"
capture_docs "$STEM.base-sdk.doc.txt" "$WORK/base/sdk" . ./policy
capture_docs "$STEM.candidate-sdk.doc.txt" "$ROOT/sdk" . ./policy
run_diff "$STEM.sdk.doc.diff" "$STEM.base-sdk.doc.txt" "$STEM.candidate-sdk.doc.txt"
capture_docs "$STEM.base-runtime.doc.txt" "$WORK/base/runtime" ./agent ./execb ./voice
capture_docs "$STEM.candidate-runtime.doc.txt" "$ROOT/runtime" ./agent ./execb ./voice
run_diff "$STEM.runtime.doc.diff" "$STEM.base-runtime.doc.txt" "$STEM.candidate-runtime.doc.txt"
for pair in "base-sdk:candidate-sdk" "base-runtime:candidate-runtime"; do
  old="${pair%%:*}"; new="${pair##*:}"
  while IFS= read -r line; do
    case "$line" in
      func\ *|type\ *|const\ *|var\ *)
        if ! grep -Fqx -- "$line" "$STEM.${new}.doc.txt"; then
          log "FAIL removed/changed $new export line: $line"
          missing=1
        fi
        ;;
    esac
  done <"$STEM.${old}.doc.txt"
done
if [ "$missing" -ne 0 ]; then exit 1; fi
log "PASS all baseline sdk/runtime exported signature lines retained (additive-only; see diffs)"
log
log "exit=0"
log "== RESULT: PASS (published root $VERSION wire baseline; nested $VERSION tags absent, sdk/runtime baseline = tree-identical authoritative main) =="
log "evidence: $LOG_REL"
