#!/usr/bin/env python3
"""Allowlisted bind-file -> environment loader (G6 hosted-neon).

Reads the owner's existing binding files (dev-neon.json metadata
+ dev.dsn) and writes a shell env file (mode 0600) containing
ONLY the allowlisted variables the t1 live suites consume:
TEST_DATABASE_URL, NEON_PROJECT_ID, NEON_BRANCH_ID,
NEON_PARENT_BRANCH, NEON_PROJECT_NAME, NEON_BRANCH_NAME,
NEON_BRANCH_PROTECTED, NEON_ENDPOINT_HOSTS.

Values are shlex-quoted (safe to source; no eval of config text
beyond quoted assignments) and NEVER printed: stdout carries
only the output path and entry count. Missing required inputs
are reported by NAME only. No credential is copied anywhere
else; callers source the file in-process and delete it.
"""
import argparse
import json
import os
import shlex
import sys

REQUIRED = ("project_id", "branch_id", "branch_name", "endpoint_hosts", "protected")
OPTIONAL = ("parent_branch", "project_name")

def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--metadata", required=True)
    ap.add_argument("--dsn", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    try:
        with open(args.metadata, encoding="utf-8") as fh:
            meta = json.load(fh)
    except FileNotFoundError:
        print("neon-env-loader: metadata file missing (name only): " + os.path.basename(args.metadata), file=sys.stderr)
        return 2
    except json.JSONDecodeError:
        print("neon-env-loader: metadata file is not valid JSON", file=sys.stderr)
        return 2

    missing = [k for k in REQUIRED if k not in meta or meta[k] in (None, "")]
    if missing:
        print("neon-env-loader: missing required binding keys: " + ", ".join(missing), file=sys.stderr)
        return 2

    try:
        with open(args.dsn, encoding="utf-8") as fh:
            dsn = fh.read().strip()
    except FileNotFoundError:
        print("neon-env-loader: DSN file missing (name only): " + os.path.basename(args.dsn), file=sys.stderr)
        return 2
    if not (dsn.startswith("postgres://") or dsn.startswith("postgresql://")):
        print("neon-env-loader: DSN file does not contain a postgres URL (refusing)", file=sys.stderr)
        return 2

    hosts = meta["endpoint_hosts"]
    if isinstance(hosts, list):
        hosts_val = ",".join(str(h).strip().lower() for h in hosts if str(h).strip())
    else:
        hosts_val = str(hosts).strip()

    protected = meta["protected"]
    if isinstance(protected, bool):
        protected_val = "true" if protected else "false"
    else:
        protected_val = str(protected).strip().lower()
        if protected_val not in ("true", "false", "1", "0"):
            print("neon-env-loader: protected value not in {true,false,1,0} (refusing)", file=sys.stderr)
            return 2
    if not hosts_val:
        print("neon-env-loader: endpoint_hosts empty after normalization (refusing)", file=sys.stderr)
        return 2

    entries = [
        ("TEST_DATABASE_URL", dsn),
        ("NEON_PROJECT_ID", str(meta["project_id"])),
        ("NEON_BRANCH_ID", str(meta["branch_id"])),
    ]
    if meta.get("parent_branch"):
        entries.append(("NEON_PARENT_BRANCH", str(meta["parent_branch"])))
    if meta.get("project_name"):
        entries.append(("NEON_PROJECT_NAME", str(meta["project_name"])))
    entries += [
        ("NEON_BRANCH_NAME", str(meta["branch_name"])),
        ("NEON_BRANCH_PROTECTED", protected_val),
        ("NEON_ENDPOINT_HOSTS", hosts_val),
    ]

    fd = os.open(args.out, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        for k, v in entries:
            fh.write(f"{k}={shlex.quote(v)}\n")
    print(f"neon-env-loader: wrote {args.out} ({len(entries)} allowlisted entries)")
    return 0

if __name__ == "__main__":
    sys.exit(main())
