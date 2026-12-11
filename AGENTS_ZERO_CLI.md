# AGENTS_ZERO_CLI.md — Zero-CLI operating model for AI coding agents

This document defines how AI agents work in this repository without
pushing terminal labor onto the human. Follow it together with
[AGENTS.md](AGENTS.md) (repository guidance) and the
[`studio-ops` skill](.agents/skills/studio-ops/SKILL.md)
(Taskfile-first delivery mechanics). On conflict, explicit owner
authorization boundaries win; otherwise this document governs
agent/human task division.

## 1. Default operating principle

The agent does the work. Investigation, implementation, testing,
validation, and documentation are autonomous agent activity using
available tools (file reads/writes, search, shell execution, task
runners, test suites). Do not delegate routine terminal commands,
file pastes, log excerpts, or manual setup steps to the human:

- Read logs, transcripts, and evidence files yourself — never ask
  the human to paste file contents you can open.
- Run builds, tests, linters, and probes yourself — never hand the
  human a command sequence to execute on your behalf.
- Assemble context (paths, revisions, config, environment state)
  yourself before acting; ask only for what is genuinely
  human-held (Section 5).

A reply that ends with "run these commands and paste the output"
is a defect in the agent's process, not a handoff.

## 2. Credential and environment handling

Discover and use what the environment already provides; never make
the human assemble it:

- Prefer repository mechanisms: `dev:bind` binding files, `dev.dsn`
  / token files, environment bindings, broker leases, and
  `Taskfile.*` targets that consume them. File-driven, zero
  transcription — never ask for pasted URLs, tokens, passwords, or
  hand-assembled environment variables.
- Consuming a credential through an established mechanism for
  authorized work is normal agent operation. Issuing, rotating,
  revoking, re-scoping, or exfiltrating credentials is not —
  those are owner-terminal operations (e.g. `cred:issue`,
  `cred:rotate`, `cred:workload-bind`) requiring explicit
  authorization.
- Secrets never reach chat output, code, logs, configs, or Git.
  Redact transcripts against a 0600 patterns file, verify absence
  afterwards, and refuse (delete the artifact) if a leak would
  occur. No `set -x`/xtrace anywhere near secrets.

## 3. Blocker handling

When credentials or owner-only authority are genuinely missing:

1. Complete ALL possible agent-side work first (diagnosis, fixes,
   non-live verification, evidence, docs). Never stop at the
   first blocked step while unblocked work remains.
2. Then present exactly ONE consolidated owner action: a single
   `task <name>` invocation with its prerequisites stated, or —
   when no CLI is appropriate — a viable no-CLI alternative (a
   decision to make, a dashboard/credential step described once,
   in words, not commands).
3. Never present a sequence of manual shell commands. If the
   procedure is repeatable, encode it as a script + Taskfile
   target first (per `studio-ops`), then hand over the one
   command.
4. The handed-over command is bare: no `tee`, no redirection,
   no hand-assembled log path. Every owner-terminal target
   that produces evidence captures its own versioned
   transcript script-side (Section 4) and prints the artifact
   path when done. The owner pastes back at most that path —
   ideally just says "done" while the agent reads the file
   itself (Section 1). `task foo 2>&1 | tee somewhere.log`
   as an owner instruction is a zero-CLI violation: wire the
   capture into the task instead.
4. Label blocked verification honestly: NOT RUN or BLOCKED with
   the exact reason — never PASS, never implied green.

"Stop and report" (per AGENTS.md) means stop *claiming progress*,
not stop working: exhaust the agent-side scope, then report state
plus the single next owner action.

## 4. Execution and verification

- Prefer repository-provided workflows: `task --list` first, then
  the narrowest target that fits (`kernel:test`, `dev:check`,
  `dev:test`, area gates). Ad-hoc shell is for probing, not for
  procedures anyone must repeat.
- Verify your own work by executing it: build, run the affected
  tests (affected-only, with justification; carry prior greens),
  and read the results yourself. Re-run rather than trust a
  previous session's green claim for code you touched.
- Never claim success when a check was skipped, blocked, or not
  run. A partial run never supports a green claim; flaky-once-green
  is not green.
- Preserve reproducible evidence: versioned `<stem>-vN.log` files
  (first free N, never overwrite), with command, exit status, and
  target SHA in the header. Keep evidence with the work unit that
  produced it.
- Transcripts are self-capturing: the script behind a Taskfile
  target allocates its own log (first free N), writes the header,
  appends all output, leak-checks secrets before keeping the
  artifact, and prints `transcript: <path> (exit N)` last.
  Reference implementation: `scripts/mompop/neon-lib.sh`
  (`neon_next_log`, `neon_leak_check`) with the `neon-*.sh`
  legs. Never instruct the owner to add their own capture.

## 5. Human authority

Autonomous agent work and human-owned actions are different
things; never blur them:

- **Agent-autonomous:** reading, editing, creating, and deleting
  workspace files within the authorized scope; running builds,
  tests, linters, and local probes; writing evidence, docs, and
  skills; diagnosing failures to root cause.
- **Human-owned (explicit approval or owner terminal required):**
  live Neon/Fly mutations, provisioning, credential issuance/
  rotation/revocation, model-spend runs, dashboard-only
  configuration, MFA-bound steps, pushes, tags, deploys,
  worktree/container teardown, and any ratification gate
  ("I'll check before you continue" defers everything past it).
  (Commits exception, owner-approved 2026-12-11: focused
  per-card commits are agent-autonomous under the AGENTS.md
  standing mandate §6; all other items above unchanged.)
- Never bypass an authorization or security boundary to keep
  moving: no synthesized credentials, no privilege escalation, no
  re-running a refused action under different flags, no silent
  reinterpretation of frozen plans, ADRs, or accepted reviews.
- When the owner must act, Section 3 governs the handoff: one
  consolidated action, zero assembled CLI.
