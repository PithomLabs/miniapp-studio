# scripts/miniapps/lib.sh — shared pin/cache helpers (A-29).
# Sourced by sync.sh and resolve.sh. Defines functions only; no side effects.
# Single implementation of pin parsing, cache paths, and cache validation.

# The only repository sync may fetch from (supply-chain fail-closed: a pin
# naming any other repo is rejected even though the pin file is tracked).
CANONICAL_REPO="https://github.com/PithomLabs/miniapps.git"

# parse_pin <file>: strict parse into PIN_REPO/PIN_SHA/PIN_DATE/PIN_SOURCE.
# 0 on success; 1 with a stderr diagnostic otherwise.
parse_pin() {
  local file="$1" line key val
  PIN_REPO=""; PIN_SHA=""; PIN_DATE=""; PIN_SOURCE=""
  local seen_repo="" seen_sha="" seen_date="" seen_source=""
  [ -r "$file" ] || { echo "miniapps: pin file unreadable: $file" >&2; return 1; }
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line%$'\r'}"
    case "$line" in ''|'#'*) continue ;; esac
    case "$line" in *=*) ;; *) echo "miniapps: pin: malformed line: $line" >&2; return 1 ;; esac
    key="${line%%=*}"; val="${line#*=}"
    case "$key" in
      repo) [ -z "$seen_repo" ] || { echo "miniapps: pin: duplicate key: $key" >&2; return 1; }
        seen_repo=1; PIN_REPO="$val" ;;
      sha) [ -z "$seen_sha" ] || { echo "miniapps: pin: duplicate key: $key" >&2; return 1; }
        seen_sha=1; PIN_SHA="$val" ;;
      date) [ -z "$seen_date" ] || { echo "miniapps: pin: duplicate key: $key" >&2; return 1; }
        seen_date=1; PIN_DATE="$val" ;;
      source) [ -z "$seen_source" ] || { echo "miniapps: pin: duplicate key: $key" >&2; return 1; }
        seen_source=1; PIN_SOURCE="$val" ;;
      *) echo "miniapps: pin: unknown key: $key" >&2; return 1 ;;
    esac
  done < "$file"
  [ -n "$PIN_REPO" ] && [ -n "$PIN_SHA" ] && [ -n "$PIN_DATE" ] && [ -n "$PIN_SOURCE" ] \
    || { echo "miniapps: pin: missing required key (want repo, sha, date, source)" >&2; return 1; }
  [ "$PIN_REPO" = "$CANONICAL_REPO" ] \
    || { echo "miniapps: pin: noncanonical repo: $PIN_REPO" >&2; return 1; }
  case "$PIN_SHA" in *[!0-9a-f]*|"") echo "miniapps: pin: bad sha: $PIN_SHA" >&2; return 1 ;; esac
  [ "${#PIN_SHA}" -eq 40 ] \
    || { echo "miniapps: pin: bad sha: $PIN_SHA" >&2; return 1; }
  case "$PIN_DATE" in ????-??-??) ;; *) echo "miniapps: pin: bad date: $PIN_DATE" >&2; return 1 ;; esac
  return 0
}

# cache_root: XDG_CACHE_HOME/miniapp-studio, or ~/.cache/miniapp-studio.
# Relative/empty XDG_CACHE_HOME falls back (spec-compliant fail-safe).
cache_root() {
  local xdg="${XDG_CACHE_HOME:-}"
  case "$xdg" in
    /*) printf '%s/miniapp-studio' "$xdg" ;;
    *) printf '%s/.cache/miniapp-studio' "${HOME:?HOME unset}" ;;
  esac
}

# cache_path <sha>: full path of the pinned cache dir. Validates sha shape.
cache_path() {
  local sha="${1:?cache_path: sha required}"
  case "$sha" in *[!0-9a-f]*|"") echo "miniapps: invalid sha: $sha" >&2; return 1 ;; esac
  [ "${#sha}" -eq 40 ] || { echo "miniapps: invalid sha: $sha" >&2; return 1; }
  printf '%s/miniapps@%s' "$(cache_root)" "$sha"
}

# validate_cache <dir> <sha> <repo>: 0 iff dir is a clean checkout of sha from repo.
validate_cache() {
  local dir="$1" sha="$2" repo="$3"
  [ -d "$dir/.git" ] || { echo "miniapps: $dir: not a git checkout" >&2; return 1; }
  local head; head=$(git -C "$dir" rev-parse HEAD 2>/dev/null) \
    || { echo "miniapps: $dir: no HEAD" >&2; return 1; }
  [ "$head" = "$sha" ] || { echo "miniapps: $dir: HEAD $head != pin $sha" >&2; return 1; }
  local url; url=$(git -C "$dir" config --get remote.origin.url 2>/dev/null) \
    || { echo "miniapps: $dir: no origin" >&2; return 1; }
  [ "$url" = "$repo" ] || { echo "miniapps: $dir: origin $url != $repo" >&2; return 1; }
  [ -z "$(git -C "$dir" status --porcelain 2>/dev/null)" ] \
    || { echo "miniapps: $dir: dirty working tree" >&2; return 1; }
  return 0
}
