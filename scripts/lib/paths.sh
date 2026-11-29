# Miniapp Studio bootstrap path library.
#
# Single normalization boundary for every PREFIX-derived filesystem path.
# Raw "$PREFIX/suffix" concatenation is forbidden: with PREFIX=/ it
# produces //prefixed paths that leak into persistent state (/etc/passwd
# homes, unit files) and then fail strict consumers. Every persistent
# path must be built with pjoin and come out canonical.
#
# Sourced by scripts/bootstrap.sh; unit-tested by sourcing this file
# directly (it must have no side effects when sourced).

# canon_prefix prints the canonical form of a path prefix, or returns
# nonzero (printing nothing) when the value is unusable. Canonical
# means: absolute, no repeated separators, no . or .. components, no
# trailing slash — except the root prefix, which is exactly "/".
canon_prefix() {
  _cp_raw="$1"
  case "$_cp_raw" in
    ""|*[!a-zA-Z0-9_@%+=:,./-]*) return 1;;
  esac
  case "$_cp_raw" in
    /*) ;;
    *) return 1;;
  esac
  # Collapse repeated separators (builtins only: the toolchain check
  # runs after this library loads, so sed/awk may not exist yet).
  # ${v//\/\//\/} shrinks runs by one // per pass; iterate to fixpoint.
  _cp_rest="$1"
  while :; do
    case "$_cp_rest" in
      *//*) _cp_rest="${_cp_rest//\/\//\/}";;
      *) break;;
    esac
  done
  # Reject . and .. components (lexical; no filesystem access).
  case "$_cp_rest" in
    ""|/) printf '/'; return 0;;
  esac
  _cp_norm=""
  _cp_ifs="$IFS"; IFS="/"
  # shellcheck disable=SC2086
  set -f; set -- $_cp_rest; set +f
  IFS="$_cp_ifs"
  for _cp_seg in "$@"; do
    case "$_cp_seg" in
      ""|.) continue;;
      ..) return 1;;
      *) _cp_norm="$_cp_norm/$_cp_seg";;
    esac
  done
  if [ -z "$_cp_norm" ]; then
    printf '/'
  else
    printf '%s' "$_cp_norm"
  fi
}

# pjoin PREFIX SUFFIX prints the canonical join. PREFIX must already be
# canonical (canon_prefix output); SUFFIX must be absolute and clean
# (no //, no /. or /.. segments, no trailing slash except root).
# Guarantees exactly one separator at the boundary. Returns nonzero
# without printing on any violation (fail closed; never guess).
pjoin() {
  _pj_pre="$1"
  _pj_suf="$2"
  case "$_pj_pre" in
    ""|*[!a-zA-Z0-9_@%+=:,./-]*) return 1;;
  esac
  case "$_pj_suf" in
    ""|*[!a-zA-Z0-9_@%+=:,./-]*) return 1;;
  esac
  # Prefix must be canonical already (idempotence check).
  _pj_canon="$(canon_prefix "$_pj_pre")" || return 1
  [ "$_pj_canon" = "$_pj_pre" ] || return 1
  # Suffix must be absolute and clean.
  case "$_pj_suf" in
    /*) ;;
    *) return 1;;
  esac
  case "$_pj_suf" in
    *//*|*/./*|*/../*|*/.|*/..) return 1;;
  esac
  case "$_pj_suf" in
    /) printf '%s' "$_pj_pre"; return 0;;
  esac
  if [ "$_pj_pre" = "/" ]; then
    printf '%s' "$_pj_suf"
  else
    printf '%s%s' "$_pj_pre" "$_pj_suf"
  fi
}
