# W0 Contracts — studio-task/v1, studio-plan/v1, Commands, Receipts

Date: 2026-12-01. Status: frozen v1 drafts for owner review;
changes after freeze take a new version, never an edit. Content
stays flexible (user language, files, ordering); normalized
control events are strict (closed field sets, unknown fields
rejected).

## studio-task/v1 (orchestrator task record)

| Field | Type | Notes |
|---|---|---|
| schemaVersion | string | Exactly `studio-task/v1` |
| taskId | string (uuid7) | Stable identity |
| tenant, workspace, project | strings | Tenant-scoped; workspace/project from explicit config |
| promptBundle | object | Bundle ID + manifest digest (see prompt-bundle.md) |
| repo { org, name, baseBranch, baseSha } | object | From trusted project config, never agent URLs |
| state | enum | §10.1 task states (DISCOVERED…HANDED_OFF + BLOCKED/FAILED) |
| planRevisions | string[] | Plan IDs in order; approvals bind one digest |
| approvals | string[] | Approval record IDs (append-only refs) |
| budgets | object | Integers in canonical units + expiry (I-S6) |
| createdAt, updatedAt | RFC3339 | Orchestrator clock |

## studio-plan/v1 (generator plan artifact)

| Field | Type | Notes |
|---|---|---|
| schemaVersion | string | Exactly `studio-plan/v1` |
| planId, revision, parentRevision | strings | Immutable revisions; never overwrite |
| taskId, promptBundleDigest | strings | Exact inputs this plan answers |
| generator { harness, version, sprite } | object | Identity, not authority |
| objective, inScope[], outOfScope[] | strings | Objective is quoted human intent, not invented |
| assumptions[], unknowns[], questions[] | arrays | Unknowns block silently-passing gates |
| acceptance[] | strings | Testable criteria |
| target { repo, baseBranch, baseSha } | object | Must match envelope at approval |
| design[] | objects | Decisions + affected components/files |
| taskDag { nodes[], edges[] } | object | Dependencies, ordering, parallel sets |
| skills[] { id, version, digest, trust } | array | Selected skills + provenance |
| tools { allowed[], network, packages } | object | Allowlist form; no deploy permission expressible |
| budgets, retryPolicy | objects | Integers (I-S6); retries bounded + named |
| testStrategy, risks[], rollback | mixed | Evidence expected per item |
| authorizes / doesNotAuthorize | strings | Explicit authorization statement, both halves required |

## Approval command (typed, all channels normalize here)

Commands: `APPROVE_PLAN`, `REJECT_PLAN`, `REQUEST_REVISION`,
`CANCEL_TASK`, `PAUSE_TASK`, `RESUME_TASK`, `ANSWER_QUESTION`,
`ADD_CONTEXT`. Every command records: actor (authenticated
identity), channel (box|slack), source event/file identity +
provider event ID, task ID, target plan revision/digest (where
applicable), timestamp, decision evidence (bytes or digest ref).
Approval additionally binds: prompt digest, repo, base SHA,
action set, skill versions, permissions, budget, expiry. A
command that does not resolve to exactly one task + immutable
revision is not applied (clarify instead).

## Slack command/event envelope

Slack messages/actions map to the approval-command shape above
with: provider event/message ID (dedup key), thread ID → task
mapping proof, sender → Studio identity mapping proof,
signature verification result, received-at. Vague replies
("looks good" with no clear target) are recorded as discussion,
never as approval.

## Receipt envelope (every decision, refusal, and effect)

| Field | Notes |
|---|---|
| schemaVersion `studio-receipt/v1` | |
| receiptId, taskId, correlates[] | Links decision → effect chain |
| kind | decision \| refusal \| void \| effect \| error |
| actor, channel, at | Who/what/where/when |
| digests { prompt, plan, target } | IDs + SHA-256 hex, exact |
| detail | Typed reason/outcome; IDs only, no secrets/contents |
| provider { name, requestId } | SDK request ID where available |
| mode | live \| scripted-double \| mock (I-D2; never mock-as-live) |
