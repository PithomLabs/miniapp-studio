#!/usr/bin/env bash
# Prove a clean consumer can install the staged candidate module family from
# the final release tree via a file-backed GOPROXY, empty Go caches, and no
# replace directives.
#
# Ownership / scope:
# - This is STAGED pre-publication evidence generated from the local release
#   tree (modules.lock + canonical module archives). It is NOT official
#   proxy.golang.org/sumdb verification and does not publish anything.
# - Official proxy/sumdb verification is post-publication and owner-run.
# - The consumer imports stdlib-only packages from the root module
#   (wireschema) and sdk; all five staged module archives are downloaded and
#   checked against modules.lock in a fresh module cache first.
#
# Usage: task release:staged-consumer
# Evidence: plans/evidence/<release>/staged-consumer/staged-consumer-vN.log
#           plus versioned go.sum/download artifacts beside that log.
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
cd "$ROOT"

VERSION="${STAGED_RELEASE:-v0.2.12}"
EVDIR="${STAGED_CONSUMER_EVIDENCE_DIR:-$ROOT/plans/evidence/${VERSION}/staged-consumer}"
TARGET_SHA="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
SOURCE_STATUS="$(git status --porcelain --untracked-files=normal 2>/dev/null || true)"
if [ -n "$SOURCE_STATUS" ]; then
  TREE_STATE="dirty(worktree-or-untracked)"
else
  TREE_STATE="clean"
fi
mkdir -p "$EVDIR"
N=1
while [ -e "$EVDIR/staged-consumer-v$N.log" ]; do N=$((N + 1)); done
STEM="$EVDIR/staged-consumer-v$N"
LOG="$STEM.log"
LOG_REL="${LOG#$ROOT/}"

WORK="$(mktemp -d "${TMPDIR:-/tmp}/staged-consumer-${VERSION#v}.XXXXXX")"
TMPLOG="$WORK/evidence.log"
trap 'code=$?; if [ -f "$TMPLOG" ] && [ ! -f "$LOG" ]; then cp "$TMPLOG" "$LOG" 2>/dev/null || true; fi; chmod -R u+w "$WORK" 2>/dev/null || true; rm -rf "$WORK" 2>/dev/null || true; exit "$code"' EXIT

log() { printf '%s\n' "$*" | tee -a "$TMPLOG"; }
run() {
  printf '+ %s\n' "$*" | tee -a "$TMPLOG"
  set +e
  "$@" 2>&1 | tee -a "$TMPLOG"
  local code=${PIPESTATUS[0]}
  set -e
  if [ "$code" -ne 0 ]; then
    log "FAIL exit=$code command=$*"
    exit "$code"
  fi
}
capture() { # capture <artifact> <command...>
  local artifact="$1"; shift
  printf '+ %s > %s\n' "$*" "$artifact" | tee -a "$TMPLOG"
  set +e
  "$@" >"$artifact" 2>>"$TMPLOG"
  local code=$?
  set -e
  cat "$artifact" | tee -a "$TMPLOG"
  if [ "$code" -ne 0 ]; then
    log "FAIL exit=$code command=$* artifact=$artifact"
    exit "$code"
  fi
}

log "== $VERSION staged file-proxy consumer proof =="
log "date: $(date -u +%Y%m%dT%H%M%SZ)"
log "command: ${STAGED_CONSUMER_COMMAND:-task release:staged-consumer}"
log "target_sha: $TARGET_SHA"
log "target_tree_state: $TREE_STATE"
log "go_version: $(go version)"
log "platform: $(go env GOOS)/$(go env GOARCH)"
log "goflags: -buildvcs=false"
log "release: $VERSION"
log "scope: STAGED pre-publication proof; official proxy.golang.org/sumdb verification NOT RUN (owner-run post-publication)"
log "evidence_log: $LOG_REL"
if [ "$TREE_STATE" != "clean" ]; then
  printf '%s\n' "$SOURCE_STATUS" | tee -a "$TMPLOG"
fi
log

log "== 1. modules.lock is current and staging archives match it =="
run go run ./scripts/release/moduleslock -root . -release "$VERSION" -verify
run go run ./scripts/release/moduleslock -root . -release "$VERSION" -stage-proxy "$WORK/proxy"
run sha256sum modules.lock
run find "$WORK/proxy" -type f -name '*.zip' -print0
log "staged proxy files: $(find "$WORK/proxy" -type f | wc -l)"
log

log "== 2. consumer module has no replace directives =="
CONSUMER="$WORK/consumer"
mkdir -p "$CONSUMER"
python3 - "$ROOT/modules.lock" "$VERSION" <<'PY' >"$CONSUMER/go.mod"
import json, sys

lock = json.load(open(sys.argv[1]))
want = sys.argv[2]
if lock.get("release") != want:
    sys.exit(f"modules.lock release {lock.get('release')} != {want}")
if len(lock.get("modules", [])) != 5:
    sys.exit(f"modules.lock has {len(lock.get('modules', []))} modules, want 5")
print("module stagedconsumer.example")
print()
print("go 1.27.3")
print()
print("require (")
for module in lock["modules"]:
    print(f"\t{module['path']} {module['version']}")
print(")")
PY
cat >"$CONSUMER/main.go" <<'EOF'
package main

import (
	"fmt"
	"reflect"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/wireschema"
)

func main() {
	s, err := wireschema.Of(reflect.TypeOf(struct {
		Q string `json:"q"`
	}{}))
	if err != nil {
		panic(err)
	}
	ok, reason := wireschema.Compatible(s, s)
	var req sdk.AgentRequest
	_ = req
	fmt.Printf("schema=%s kind=%s compatible=%v reason=%q\n", s.Version, s.Root.Kind, ok, reason)
}
EOF
if grep -Eq '^[[:space:]]*replace[[:space:]]' "$CONSUMER/go.mod"; then
  log "FAIL consumer go.mod contains a replace directive"
  exit 1
fi
cat "$CONSUMER/go.mod" | tee -a "$TMPLOG"
log "PASS consumer go.mod has no replace directives"
mkdir -p "$WORK/modcache-download" "$WORK/gocache-download" "$WORK/modcache-build" "$WORK/gocache-build"
for d in "$WORK/modcache-download" "$WORK/gocache-download" "$WORK/modcache-build" "$WORK/gocache-build"; do
  if [ -n "$(find "$d" -mindepth 1 -print -quit)" ]; then
    log "FAIL cache directory not empty before run: $d"
    exit 1
  fi
done
log "PASS module and build caches start empty"
log

log "== 3. download all five staged modules with empty module cache and file GOPROXY =="
python3 - "$ROOT/modules.lock" <<'PY' >"$WORK/modlist.txt"
import json, sys
lock = json.load(open(sys.argv[1]))
for module in lock["modules"]:
    print(module["path"], module["version"], module.get("sum", "-"))
PY
: >"$WORK/module-downloads.jsonl"
idx=0
while read -r mod ver want_sum; do
  idx=$((idx + 1))
  art="$WORK/download-$idx.json"
  capture "$art" env \
    GOMODCACHE="$WORK/modcache-download" GOCACHE="$WORK/gocache-download" \
    GOPROXY="file://$WORK/proxy" GOSUMDB=off GOPRIVATE= GONOPROXY= GONOSUMDB= GOWORK=off \
    GOFLAGS=-buildvcs=false go -C "$CONSUMER" mod download -json "$mod@$ver"
  python3 - "$art" "$mod" "$ver" "$want_sum" <<'PY'
import json, sys
path, mod, ver, want = sys.argv[1:5]
doc = json.load(open(path))
got = doc.get("Sum", "")
if want != "-":
    if got != want:
        sys.exit(f"FAIL {mod}@{ver} sum {got} != modules.lock {want}")
    print(f"PASS {mod}@{ver} sum matches modules.lock: {got}")
else:
    if not got.startswith("h1:"):
        sys.exit(f"FAIL root archive missing h1 sum: {got!r}")
    print(f"PASS root {mod}@{ver} archive staged (root sum is intentionally external to modules.lock): {got}")
PY
  cat "$art" >>"$WORK/module-downloads.jsonl"
done <"$WORK/modlist.txt"
log "PASS all staged module archives downloaded in a fresh cache"
log

log "== 4. clean consumer build/run from the file proxy (fresh build caches) =="
run env \
  GOMODCACHE="$WORK/modcache-build" GOCACHE="$WORK/gocache-build" \
  GOPROXY="file://$WORK/proxy" GOSUMDB=off GOPRIVATE= GONOPROXY= GONOSUMDB= GOWORK=off \
  GOFLAGS="-buildvcs=false -mod=mod" go -C "$CONSUMER" build -o "$WORK/staged-consumer" .
run env \
  GOMODCACHE="$WORK/modcache-build" GOCACHE="$WORK/gocache-build" \
  GOPROXY="file://$WORK/proxy" GOSUMDB=off GOPRIVATE= GONOPROXY= GONOSUMDB= GOWORK=off \
  GOFLAGS="-buildvcs=false -mod=readonly" go -C "$CONSUMER" mod verify
out="$(env GOMODCACHE="$WORK/modcache-build" GOCACHE="$WORK/gocache-build" "$WORK/staged-consumer")"
log "consumer output: $out"
printf '%s\n' "$out" | grep -Eq '^schema=json/v1 kind=object compatible=true reason=""$' || {
  log "FAIL unexpected consumer output: $out"
  exit 1
}
log "PASS consumer compiled and ran from staged file proxy with no replaces"
log

cp "$WORK/module-downloads.jsonl" "$STEM.module-downloads.jsonl"
cp "$CONSUMER/go.sum" "$STEM.consumer-go.sum"
run sha256sum "$STEM.module-downloads.jsonl" "$STEM.consumer-go.sum"
log "artifact: $STEM.module-downloads.jsonl"
log "artifact: $STEM.consumer-go.sum"
log
log "exit=0"
log "== RESULT: PASS (staged file-proxy consumer proof; NOT official proxy/sumdb verification) =="
log "evidence: $LOG_REL"
