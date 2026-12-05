---
type: project
description: Self-capturing owner transcripts standing principle
---

# Standing principle: self-capturing transcripts (owner-ordered 2026-12-04)

Owner-terminal commands are bare. Every Taskfile target that produces verification evidence captures its own versioned transcript script-side and prints the artifact path when done. Never instruct the owner to assemble `tee`, redirection, or log filenames: `task foo 2>&1 | tee somewhere.log` as an owner instruction is a zero-CLI violation — wire the capture into the task instead.

Implementation standard: script allocates first-free-N `<stem>-vN.log` under the work unit's evidence dir, writes command/exit/SHA header, appends all output, leak-checks secrets (refuse + delete artifact on leak), prints `transcript: <path> (exit N)` last. Owner pastes back at most that path. Reference: `scripts/mompop/neon-lib.sh` (`neon_next_log`, `neon_leak_check`).

Recorded in AGENTS_ZERO_CLI.md §3.4 + §4 and studio-ops skill §2. Applies to all future owner handoffs, runbooks, and task designs.
