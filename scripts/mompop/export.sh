#!/usr/bin/env bash
# Vendored Miniapp release export (M1 handoff artifact). Copies the
# estimator module out of the checkout, vendors ALL dependencies
# (including T1 + kernel, which dev resolves via local replaces),
# writes provenance, and proves the export builds + tests offline
# with no sibling directories and no network.
#
#   task mompop:export [DST=/tmp/mompop-export]
#
# The vendor tree is built in the checkout (where replaces resolve)
# and COPIED into the export; the checkout tree is always cleaned
# (trap) so dev keeps using live replaces. The export directory is
# the handoff artifact; the independence probe runs against it via
# ESTIMATOR_DIR (see indep-probe.sh).
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
DIR="${1:-${DST:-/tmp/mompop-export}}"
case "$(cd "$(dirname "$DIR")" 2>/dev/null && pwd -P)" in
  "$ROOT"|"$ROOT"/*)
    echo "export: refusing DST inside the checkout ($DIR) — exports live outside" >&2
    exit 2
    ;;
esac

cleanup_checkout_vendor() {
  rm -rf "$ROOT/miniapps/mom_n_pop/estimator/vendor"
}
trap cleanup_checkout_vendor EXIT

rm -rf "$DIR"
mkdir -p "$DIR"
cp -a "$ROOT/miniapps/mom_n_pop/estimator/." "$DIR"/
rm -rf "$DIR/vendor"

cd "$ROOT/miniapps/mom_n_pop/estimator" || exit 1
go mod vendor || exit 1
cp -a vendor/. "$DIR/vendor"/
cleanup_checkout_vendor
trap - EXIT

cd "$DIR" || exit 1
{
  echo "# estimator-pro v0.1.0 release provenance"
  echo "date-utc: $(date -u +%FT%TZ)"
  echo "studio-head: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  echo "go-version: $(go version)"
  echo
  echo "## vendored modules (vendor/modules.txt)"
  cat vendor/modules.txt
} > PROVENANCE.md
cp "$ROOT/LICENSE" ./LICENSE.studio 2>/dev/null || echo "note: root LICENSE not copied" >&2

# Independence proof: offline build + vet + hermetic tests with no
# sibling directories (replaces unresolvable by construction — the
# export stands alone) and no network.
export GOPROXY=off GOWORK=off GOFLAGS=-mod=vendor
go build ./... || exit 1
go vet ./... || exit 1
go test ./... -count=1 || exit 1

echo "export OK: $DIR"
