---
type: project
description: Taskfile-first ops standing principle
---

# Standing principle: Taskfile-first operations (owner-ordered 2026-12-01)

No manual CLI procedures for the user. Any CLI operation required from a human must first be implemented as a repository-owned script and exposed through a Taskfile target. The developer/operator runs a `task` command, never assembles shell sequences.

Implementation standard: (1) Taskfile-first — scripts hold implementation, Taskfiles orchestrate; (2) one-command workflows with smaller per-step targets; (3) safe by default — read-only probes, preflight validation, env detection, bounded timeouts, redaction, meaningful exit codes; (4) evidence auto-collected to the designated evidence dir in reviewable format; (5) no duplicated procedures — docs never duplicate script behavior; (6) human intervention only for credentials/MFA/grants/dashboard config/explicit authorization, made obvious by the Taskfile.

Applies to all future implementation plans, agent prompts, code reviews, runbooks, and recommendations. First application: W0 probe runbooks → `task w0:probe` + per-step targets, evidence to `plans/w0/evidence/`, Slack probe read-only (posting = separately authorized integration test).
