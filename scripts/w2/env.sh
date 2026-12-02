# W2 shared env loader (sourced, not executed): fills UNSET vars from
# plans/w2/.env (written by: task w2:setup). Exported vars always win.
# P3-8: no eval — names are validated to [A-Za-z0-9_]+ and values flow
# through a single quoted export word (assignment, never execution).
w2_load_env() {
  _f="plans/w2/.env"
  [ -f "$_f" ] || return 0
  while IFS='=' read -r _k _v || [ -n "$_k" ]; do
    case "$_k" in ''|'#'*) continue ;; esac
    case "$_k" in [!A-Za-z_]*|*[!A-Za-z0-9_]*) continue ;; esac
    if [ -z "$(printenv "$_k" 2>/dev/null)" ]; then export "$_k=$_v"; fi
  done < "$_f"
}
