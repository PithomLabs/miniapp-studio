#!/usr/bin/env bash
# W0 GitHub probe (read-only). Records auth method/scopes, branch
# protection shape, webhook inventory (presence only), and merge
# payload field presence. Every gh call below is a read. All
# shaping happens in our own python step (never delegated to
# `gh --jq`), so redaction holds even if a flag is ignored.
# Env: W0_GITHUB_REPO (required, OWNER/REPO), W0_GITHUB_BRANCH
# (default: repo default branch), W0_GITHUB_PR (optional PR number;
# merge-payload check skipped without), W0_TIMEOUT_SECS (default
# 90), W0_EVIDENCE_DIR.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

w0_need gh jq python3
w0_need_timeout
gh api --help 2>/dev/null | grep -q -- '--include' || {
  w0_err "gh too old: need api --include support"
  exit 2
}
REPO="${W0_GITHUB_REPO:-}"
[ -n "$REPO" ] || {
  w0_err "set W0_GITHUB_REPO to OWNER/REPO"
  exit 2
}
case "$REPO" in
  *[!A-Za-z0-9_.\/-]* | */*/* | /* | */ | "" | -*)
    w0_err "W0_GITHUB_REPO must look like OWNER/REPO"
    exit 2
    ;;
esac

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
w0_with_timeout "${W0_TIMEOUT_SECS:-90}" gh auth status >"$WORK/auth.txt" 2>&1 || {
  w0_err "gh not authenticated or unreachable (run: gh auth login)"
  exit 2
}
# ghapi OUTFILE ARGS... — gh api with headers captured. Writes the
# response body to OUTFILE ({} when unparseable) and
# "<http_status> <transport 0/1>" to OUTFILE.meta. A missing status
# line means the server was never reached — recorded as
# inaccessible, never confused with an absent resource.
ghapi() {
  _out="$1"
  shift
  _raw="$_out.raw"
  w0_with_timeout "${W0_TIMEOUT_SECS:-90}" gh api --include "$@" >"$_raw" 2>"$WORK/gh.err" || true
  _st="$(sed -n 's|^HTTP/[0-9.][0-9.]* \([0-9][0-9][0-9]\).*|\1|p' "$_raw" 2>/dev/null | head -n 1)"
  [ -n "$_st" ] || _st=0
  awk 'BEGIN{p=0} /^\r?$/{if(!p){p=1;next}} p' "$_raw" >"$_out" 2>/dev/null || true
  [ -s "$_out" ] || echo '{}' >"$_out"
  if [ "$_st" -ne 0 ]; then _tr=1; else _tr=0; fi
  printf '%s %s\n' "$_st" "$_tr" >"$_out.meta"
}
ghapi "$WORK/repo.json" "repos/$REPO"
PRIVATE="$(jq -r '.private // "unknown"' "$WORK/repo.json")"
BRANCH="${W0_GITHUB_BRANCH:-$(jq -r '.default_branch // empty' "$WORK/repo.json")}"
[ -n "$BRANCH" ] || BRANCH="HEAD"
ghapi "$WORK/protection.json" "repos/$REPO/branches/$BRANCH/protection"
ghapi "$WORK/hooks.json" "repos/$REPO/hooks"
if [ -n "${W0_GITHUB_PR:-}" ]; then
  ghapi "$WORK/pr.json" "repos/$REPO/pulls/$W0_GITHUB_PR"
  HAVE_PR=1
else
  HAVE_PR=0
fi
export WORK REPO BRANCH PRIVATE HAVE_PR

if ! python3 - >"$WORK/result.json" <<'EOF'
import hashlib, json, os, re
work = os.environ["WORK"]
def load(n):
    try:
        with open(os.path.join(work, n)) as f: return json.load(f)
    except Exception: return {}
def handle(s):
    return hashlib.sha256(str(s).encode()).hexdigest()[:12]
auth = open(os.path.join(work, "auth.txt")).read()
m = re.search(r"Token scopes?:\s*(.+)", auth)
scopes = (m.group(1).strip() if m else "")
method = "app" if "app" in auth.lower() else ("oauth" if "oauth" in auth.lower() else "unknown")
def sub(obj, key):
    v = (obj or {}).get(key)
    return v if isinstance(v, dict) else {}
def meta(n):
    try:
        s, t = open(os.path.join(work, n + ".meta")).read().split()
        return {"http_status": int(s), "transport_ok": t == "1"}
    except Exception:
        return {"http_status": 0, "transport_ok": False}
repo_meta = meta("repo.json")
prot = load("protection.json")
if not isinstance(prot, dict): prot = {}
prot_meta = meta("protection.json")
if not prot_meta["transport_ok"]:
    protection = {"present": None, "unreachable": prot_meta}
elif prot_meta["http_status"] == 404:
    protection = {"present": False, "http_status": 404}
else:
    ea = prot.get("enforce_admins")
    protection = {
        "present": True, "http_status": prot_meta["http_status"],
        "required_status_checks": sub(prot, "required_status_checks").get("strict"),
        "enforce_admins": (ea.get("enabled") if isinstance(ea, dict)
                           else (ea if isinstance(ea, bool) else None)),
        "dismiss_stale_reviews": sub(prot, "required_pull_request_reviews").get("dismiss_stale_reviews"),
        "required_approving_review_count": sub(prot, "required_pull_request_reviews").get("required_approving_review_count")}
hooks_meta = meta("hooks.json")
hooks = load("hooks.json")
if hooks_meta["transport_ok"] and hooks_meta["http_status"] == 200 and isinstance(hooks, list):
    hooks_out = {"available": True,
                 "hooks": [{"name": h.get("name"), "active": h.get("active"), "events": h.get("events")}
                           for h in hooks]}
else:
    hooks_out = {"available": False, "unreachable": hooks_meta}
rpr = load("pr.json") if os.environ["HAVE_PR"] == "1" else None
pr_meta = meta("pr.json") if os.environ["HAVE_PR"] == "1" else {"transport_ok": False, "http_status": 0}
if rpr is None:
    merge = {"skipped": "no W0_GITHUB_PR"}
elif not pr_meta["transport_ok"] or pr_meta["http_status"] != 200:
    merge = {"available": False, "unreachable": pr_meta}
elif os.environ["PRIVATE"] == "false":
    merge = {"merged": rpr.get("merged"), "merge_commit_sha": rpr.get("merge_commit_sha"),
             "base": (rpr.get("base") or {}).get("ref"), "head": (rpr.get("head") or {}).get("sha")}
else:
    merge = {"merged_present": "merged" in rpr,
             "merge_commit_sha_present": "merge_commit_sha" in rpr,
             "base_present": "ref" in (rpr.get("base") or {}),
             "head_present": "sha" in (rpr.get("head") or {})}
print(json.dumps({
  "repo": os.environ["REPO"], "branch": os.environ["BRANCH"],
  "private": (os.environ["PRIVATE"] == "true") if os.environ["PRIVATE"] in ("true", "false") else None,
  "repo_meta": repo_meta,
  "auth": {"method_hint": method, "scopes": scopes},
  "protection": protection,
  "hooks": hooks_out,
  "merge_payload": merge,
  "account_handle": handle(auth),
}))
EOF
then
  w0_err "could not shape github evidence"
  exit 1
fi

w0_json_validate "$WORK/result.json" "github evidence shaping"
ENVF="$WORK/envelope.json"
w0_envelope "github" "$WORK/result.json" >"$ENVF"
w0_write_evidence "github" "$ENVF"
