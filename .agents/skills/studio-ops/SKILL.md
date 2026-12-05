---
name: studio-ops
description: Enforce Miniapp Studio's standing operations bundle — Taskfile-first zero-CLI delivery, versioned evidence logs, minimal affected-only testing, and one common progress tracker.
---

# Studio Ops Bundle

Use whenever work involves repeatable terminal operations, test evidence,
or multi-phase execution in this repo. Pure single-file code edits with no
terminal evidence need not trigger it.

## 1. Zero-CLI / Taskfile-first

Any CLI operation a human must repeat ships as a repository-owned script
exposed through a Taskfile target FIRST. The owner runs `task <name>`, never
assembles shell commands.

- Scripts carry the implementation (`scripts/<area>/`); Taskfiles orchestrate.
- One command per workflow; smaller targets per step where useful.
- Safe by default: preflight validation, explicit env detection, bounded
  timeouts, meaningful exit codes, no `set -x`/xtrace anywhere near secrets.
- Follow the area's `lib.sh` conventions (exit codes, redaction helpers,
  never-overwrite log allocation) and its script gates (e.g.
  `scripts/mcp_test.go`: `bash -n`, no-xtrace, executable bit — `write_file`
  does not set it, so `chmod +x` new scripts).
- Secret hygiene: values never reach stdout, logs, configs, or Git. Redact
  transcripts against a 0600 patterns file, verify absence afterwards, and
  refuse (delete the artifact) if a leak would occur.
- Human-only steps (credentials, MFA, dashboard config, explicit
  authorization) stay human — the Taskfile makes them obvious instead of
  pretending to automate them.

## 2. Versioned evidence logs

Every terminal command that produces evidence lands in a versioned log:
`<stem>-vN.log` under the work unit's evidence directory, first free N,
never overwrite an existing log. Record the exact command, exit status,
and target SHA in the log header. Capture is script-side, never
owner-assembled: the script allocates the log, tees its own output,
leak-checks, and prints the artifact path — the human types the bare
`task` command only (see AGENTS_ZERO_CLI.md §3.4; reference:
`scripts/mompop/neon-lib.sh`).

## 3. Minimal affected-only testing

Run only the tests the change requires, and justify each run. Carry prior
green results forward instead of re-running them. Every skip states its
exact reason; a test that cannot run is NOT RUN or BLOCKED, never PASS.
A partial run never supports a green claim.

## 4. Common progress tracker

Each multi-phase execution maintains exactly one
`plans/<task>_progress.md`: phase states, independent gate verdicts,
stop/blocker list with owner decisions, evidence pointers, activity log.
Update it at every phase boundary and on any stop or blocker. Never
scatter status across ad-hoc files.
