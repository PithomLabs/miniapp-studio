# Miniapp Studio secret-prompt library.
#
# Echo discipline for secret entry: echo is disabled BEFORE the prompt
# bytes exist, so no scheduler interleaving can echo a fast-arriving
# secret. (Prompt-print then `read -s` leaves an echo-on window: a
# typist reacting to the prompt bytes can land input before `read`
# disables echo. Under parallel-test load that window produced
# transcript leaks; this ordering closes it structurally, with no
# sleeps or retries.)
#
# Sourced by scripts/bootstrap.sh; unit-tested by sourcing this file
# directly (it must have no side effects when sourced).

# secret_prompt reads one secret line into $1 (variable name) after
# printing $2 as the prompt. Echo stays off from before the prompt
# until after the read; echo is always restored, including on EOF.
# Returns nonzero on EOF/error (caller aborts entry).
secret_prompt() {
  _sp_var="$1"
  _sp_text="$2"
  case "$_sp_var" in
    ""|*[!a-zA-Z0-9_]*) echo "secret_prompt: bad variable name" >&2; return 1;;
  esac
  command -v stty >/dev/null 2>&1 || { echo "secret_prompt: stty missing" >&2; return 1; }
  stty -echo < /dev/tty || return 1
  printf '%s' "$_sp_text"
  _sp_rc=0
  IFS= read -rs "$_sp_var" < /dev/tty || _sp_rc=$?
  stty echo < /dev/tty || _sp_rc=$?
  echo
  if [ -z "${!_sp_var:-}" ]; then _sp_rc=1; fi
  _sp_out=$_sp_rc
  unset _sp_var _sp_text _sp_rc
  return $_sp_out
}
