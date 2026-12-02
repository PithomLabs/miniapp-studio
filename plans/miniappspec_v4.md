# MiniappSpec v4 — User Intent Record

**Status:** Architecture guideline for future implementation  
**Implementation status:** Design only; this document does not authorize code changes  
**Canonical filename:** `miniappspec.json`  
**Schema identifier:** `miniappspec/v4`

---

## 1. The decision

**MiniappSpec exists for one purpose only: to capture what humans discussed with the coding agent so the user's intent can be traced later.**

It is not an application descriptor, API specification, requirements DSL, execution manifest, policy, or approval record.

The artifact preserves the visible conversation that expresses the user's intent: what the human originally asked for; what the coding agent asked or proposed; what the human clarified, corrected, constrained, accepted, or rejected; and how the discussion evolved over time.

The human's messages are the evidence of human intent. Agent messages are included only to preserve the context of the exchange. An agent statement never becomes human intent merely because it appears in the same file.

**The simplest rule: preserve the conversation; do not turn it into another specification language.**

## 2. What MiniappSpec v4 contains

The v4 document contains only:

1. The schema version.
2. An ordered list of visible conversation messages between humans and the coding agent.
3. For each message: its source message ID, conversation ID, speaker, actor ID, timestamp, and text content.

There are no other top-level sections.

### 2.1 Proposed JSON shape

```json
{
  "schemaVersion": "miniappspec/v4",
  "messages": [
    {
      "messageId": "msg_01JEXAMPLE001",
      "conversationId": "conv_01JEXAMPLE",
      "speaker": "human",
      "actorId": "user_123",
      "createdAt": "2026-12-01T09:00:00Z",
      "content": "Build an application that helps our team review invoices."
    },
    {
      "messageId": "msg_01JEXAMPLE002",
      "conversationId": "conv_01JEXAMPLE",
      "speaker": "agent",
      "actorId": "agent_opencode",
      "createdAt": "2026-12-01T09:00:12Z",
      "content": "Should invoice review include approval by a human before an invoice is marked approved?"
    },
    {
      "messageId": "msg_01JEXAMPLE003",
      "conversationId": "conv_01JEXAMPLE",
      "speaker": "human",
      "actorId": "user_123",
      "createdAt": "2026-12-01T09:01:03Z",
      "content": "Yes. A person must approve it. The application must never approve an invoice automatically."
    }
  ]
}
```

This is illustrative. IDs and timestamps must come from Studio's authoritative conversation records, not be invented by the coding agent.

### 2.2 Field definitions

| Field | Required | Meaning | Rule |
|---|---:|---|---|
| `schemaVersion` | Yes | Format version | Exact value `miniappspec/v4`; unsupported versions fail closed |
| `messages` | Yes | Ordered human–agent exchange | Non-empty array; preserve order |
| `messageId` | Yes | Stable ID of original conversation message | Opaque source ID; unique within document |
| `conversationId` | Yes | Conversation containing the message | Opaque source ID; never an authorization credential |
| `speaker` | Yes | Message author type | Exactly `human` or `agent` |
| `actorId` | Yes | Authenticated human or registered agent identity | Opaque identifier from Studio; descriptive only |
| `createdAt` | Yes | Original message timestamp | RFC 3339 UTC timestamp from source record |
| `content` | Yes | Visible message text | Preserve wording and order, subject to §7 |

No `app`, `data`, `ui`, `apiContract`, `workflow`, `business`, `policy`, `capability`, `deployment`, `generator`, `model`, `owner`, `tenant`, or arbitrary `metadata` field is part of v4.

## 3. What counts as part of the conversation

Capture the user-visible exchange between the human participant(s) and the coding agent that concerns the miniapp.

**Include:**
- Human requests and prompts.
- Human clarifications, corrections, constraints, exclusions, preferences, priorities, decisions, and conversational approvals.
- Agent questions that provide context for human responses.
- Agent proposals, interpretations, explanations, and summaries that the human sees and may accept, reject, or correct.
- Later human changes of intent, preserving earlier messages rather than rewriting history.

**Exclude:**
- System and developer instructions that are not part of the visible human–agent discussion.
- Hidden model reasoning or private chain-of-thought.
- Tool calls, raw tool results, command output, logs, and infrastructure telemetry.
- Background worker events and internal execution traces.
- Credentials, tokens, passwords, private keys, and other secret values.
- Binary attachment contents. The source `messageId` links to the original Studio message and its attachments.
- Unrelated messages that do not concern this miniapp.

Do not copy tool output into the conversation merely because the agent cited it. Tool results and execution evidence belong to Studio's evidence records.

## 4. Human intent and agent context must never be confused

This distinction is the central semantic rule of MiniappSpec v4.

### 4.1 Human messages are the intent evidence

A `speaker: "human"` message records what the authenticated human actually said. Do not paraphrase, normalize, strengthen, weaken, or silently reinterpret it.

If the human changes their mind, preserve both the original statement and the later correction in chronological order. Do not overwrite the earlier statement.

### 4.2 Agent messages are context, not authority

A `speaker: "agent"` message records what the coding agent communicated to the human. It may contain a question, proposal, recommendation, or summary. It does not become user intent merely because it is present.

An agent statement such as "I will assume X" remains an agent statement. Silence from the human is not acceptance. A later explicit human confirmation, correction, or rejection is recorded as a separate human message.

### 4.3 Do not create derived requirements

MiniappSpec v4 does not contain extracted `requirements`, `decisions`, `acceptanceCriteria`, `constraints`, `preferences`, `scope`, `nonGoals`, or `intentSummary` sections.

Those labels invite the generator to interpret, classify, consolidate, or invent meaning. The ordered exchange is the record. Downstream readers may reason from it, but must distinguish direct human statements from agent context and their own interpretation.

If the conversation is ambiguous or contradictory, preserve the ambiguity. The coding agent must ask the human or use Studio's clarification process. It must not silently resolve a material conflict by choosing whichever statement is easiest to implement.

### 4.4 Approval statements are not authorization records

A human message saying "approved" is part of the conversation and can help explain intent. It is not, by itself, an execution authorization.

Studio's authenticated approval record remains authoritative for the approved task, scope, target, permissions, and operation. MiniappSpec cannot grant authority, approve an operation, or bypass an approval gate.

## 5. Flatness and simplicity rules

V4 deliberately avoids a domain model inside the JSON file.

- One top-level schema version.
- One top-level `messages` array.
- One flat object per message.
- No nested objects or arbitrary extension/metadata maps.
- No derived summaries or duplicated representations.
- No custom expression, workflow, schema, or taxonomy language.
- No miniapp configuration hidden in message metadata.

Do not add a field merely because a consumer wants somewhere to put information. First ask whether it is actually part of the human–agent conversation. If not, it does not belong in MiniappSpec.

Do not add `accepted`, `approved`, `current`, `authoritative`, `resolved`, or `superseded` flags. These statuses are either explicit in the human messages themselves or belong to Studio's task and approval records.

Do not add an `intentSummary`. A summary may be useful in the UI or agent working context, but it is derived content and must not be confused with preserved source messages.

## 6. Source of truth and lifecycle

### 6.1 Studio conversation records remain the source

Studio's durable conversation store is the canonical source for original message identity, authenticated author, timestamp, message text, and attachment references.

MiniappSpec is a portable, versioned snapshot of the relevant visible exchange. It must be generated from those durable records, not reconstructed from agent memory, terminal history, logs, or filenames.

The `actorId`, `messageId`, `conversationId`, and `createdAt` fields must be copied from authoritative source records. The coding agent must never invent or infer them.

### 6.2 Association with a miniapp

The association between a MiniappSpec file and its miniapp comes from the Studio project/workspace record and repository location. The JSON file does not need to repeat an app ID, slug, tenant ID, owner, or project ID.

The path remains:

`<miniapp-root>/miniappspec.json`

Studio's database determines which tenant and project own that workspace. File contents cannot change that ownership.

### 6.3 Multiple conversations

A miniapp may be discussed in more than one conversation. The `messages` array may contain messages from multiple `conversationId` values.

Each message carries its own `conversationId`, so the source can be traced without a separate conversation index or nested conversation objects. Within each conversation, preserve the source conversation order. When several conversations are included, their relative array order is only a deterministic packaging order; it does not claim that one conversation caused or superseded another.

Only include conversations that actually concern the miniapp. Studio decides the association using its project/task records and authenticated context. The file cannot attach itself to another tenant or project by naming an ID.

### 6.4 Updates are append-preserving snapshots

When relevant discussion continues, Studio creates a new MiniappSpec snapshot containing the prior captured messages plus the newly relevant messages.

Previously captured messages are not paraphrased or rewritten to make history appear consistent. New clarifications are appended in source order.

The file itself does not contain a separate revision number, update timestamp, or history tree. The repository revision and Studio artifact records provide that history.

### 6.5 Integrity metadata lives outside the file

If Studio needs to identify or verify exact snapshot bytes, it computes a digest and records it in its own artifact/provenance record.

Do not include `contentHash`, approval fingerprints, bundle digests, deployment IDs, or receipts inside MiniappSpec. Those are platform evidence and lifecycle concerns, not user intent.

A digest proves byte identity; it does not prove that the conversation was authorized, that the agent interpreted it correctly, or that a requested action is approved.

## 7. Privacy and secret handling

The purpose is to preserve intent, not to collect unnecessary personal or confidential information.

- Never store credentials, tokens, passwords, private keys, database URLs containing credentials, or other secret values in `content`.
- Apply the platform's secret detection and redaction before writing the file. Replace detected secret material with a stable marker such as `[REDACTED]` while preserving the message ID and surrounding intent where possible.
- Do not copy binary attachments into MiniappSpec. Preserve the source message reference; attachment access remains governed by Studio.
- Do not include internal system/developer prompts or hidden model reasoning.
- Keep personal or confidential details only when necessary to preserve the user's stated intent. Do not copy unrelated profile information from the conversation.
- Apply existing workspace file-permission and secure-read rules. The file is not public merely because it is stored in a repository.
- Errors, logs, diagnostics, and evidence must not print full message contents by default. Prefer message IDs and validation codes.

If sanitization would materially change the meaning of a human message, do not guess at a replacement. Preserve a safe redacted representation and flag the source message for authorized review in Studio.

## 8. What v4 explicitly does not do

MiniappSpec v4 does not:

- Describe what the miniapp does at runtime.
- Define API endpoints, HTTP methods, request/response schemas, or OpenAPI documents.
- Define database tables, data entities, queries, or persistence models.
- Define UI pages, components, themes, or presentation.
- Define business rules, conditions, calculations, decision tables, or domain models.
- Define workflows, steps, triggers, schedules, webhooks, retries, or job queues.
- Define execution classes A/B/C/D, compute placement, trust mode, or resource limits.
- Define capabilities, connectors, credentials, permissions, or access policies.
- Define tenant identity, ownership, membership, delegation, or authorization.
- Define approvals, release gates, deployment targets, or runtime configuration.
- Define test fixtures or expected program behavior.
- Tell the coding agent how to implement the request.
- Prove that an implementation satisfies the user's request.

These concerns remain in their proper systems: application code and tests, API contracts, Studio tasks and policies, approval records, Neon operational state, Riverqueue jobs, Fly infrastructure, and GitHub source history.

## 9. Authority boundaries

| Information | Authoritative source | MiniappSpec's role |
|---|---|---|
| Original human message | Studio conversation record | Preserve a traceable snapshot |
| Agent response | Studio conversation record | Preserve visible context; never treat as human intent |
| Human identity | Authenticated Studio identity | Record opaque `actorId`; does not authenticate anyone |
| Tenant and project ownership | Studio control plane and Neon | No ownership declaration |
| Task objective and approved scope | Studio task and frozen prompt bundle | Conversation context only |
| Approval and authorization | Durable Studio approval/policy records | No authority |
| Application API | Application source and its API contract | No API definition |
| Business behavior | Miniapp implementation and tests | No business logic |
| Code and history | GitHub | Snapshot may be versioned with source; GitHub remains code authority |
| Deployment and runtime | Studio deployment records and Fly | No deployment instruction |

A MiniappSpec file may be copied, edited, or supplied by an untrusted party. Every consumer must treat its contents as descriptive data. It must never use `actorId`, `conversationId`, message text, or any other field as proof of identity, tenant membership, approval, or permission.

## 10. Validation requirements

Validation should be intentionally small and strict.

### 10.1 Structural validation

- Decode JSON strictly.
- Reject malformed JSON, unknown fields, duplicate JSON keys if the decoder supports detection, wrong types, and trailing JSON values.
- Require `schemaVersion` to equal `miniappspec/v4` exactly.
- Require a non-empty `messages` array.
- Require every message to contain all six message fields.
- Accept only `human` and `agent` for `speaker`.
- Reject empty IDs, empty actor IDs, empty content, invalid timestamps, duplicate `messageId` values, and invalid UTF-8.
- Preserve message array order. Do not sort by timestamp or rewrite content during validation.
- Enforce one finite maximum file size at read time, not after fully buffering an unbounded file. Reuse the platform's established safe-read mechanism and limit policy rather than inventing multiple competing limits.

### 10.2 Content validation

- Validate that message IDs and conversation IDs use the platform's accepted opaque-ID format; do not invent a second ID system.
- Reject forbidden control characters that can spoof terminal output, while preserving ordinary multiline message text.
- Reject or redact detected secret material according to §7.
- Do not parse message text as commands, expressions, SQL, paths, URLs to fetch, or executable instructions.
- Do not attempt semantic validation of whether the user's request is sensible, complete, consistent, or implementable. That is a human/agent conversation concern, not a schema concern.

### 10.3 No semantic authority checks inside MiniappSpec

The reader does not decide whether the speaker is authorized, whether the task is approved, or whether an action can execute.

Studio validates message IDs, actor identity, conversation association, tenant/project membership, and approval using its own authoritative records and authorization mechanisms when creating a snapshot or taking a consequential action.

## 11. Relationship to existing Miniapp Studio contracts

V4 must simplify MiniappSpec without creating a new competing manifest or silently breaking frozen platform contracts.

### 11.1 `spec.MiniappSpec`

The `spec/` package should own only:

- the v4 message-record types;
- strict reading and writing;
- structural validation; and
- minimal canonical serialization if an existing consumer requires it.

It must not own runner admission, authorization, business execution, UI generation, connector execution, API routing, deployment, or workflow interpretation.

### 11.2 `contract.MiniappManifest` and tool manifests

The existing framework `contract.MiniappManifest` and tool-manifest concepts must be inspected before implementation.

Do not blindly rename them, duplicate them, or move all their fields into a replacement manifest. Determine which execution consumers genuinely need those declarations and identify their existing authoritative owner.

MiniappSpec v4 is not that owner. If an execution descriptor is still required, it must remain a separate, explicitly owned platform contract and must not be called MiniappSpec.

The implementation plan must present the ownership map and consumer impact before moving or deleting manifest fields.

### 11.3 Frozen R0/S1 contracts

Inspect the frozen contracts in `r0/doc.go`, `r0/core.go`, and `r0/policy.go`.

V4 must not silently rewrite or unfreeze them. If a frozen contract assumes MiniappSpec carries execution or policy fields, document the exact dependency and request explicit owner approval before changing that contract.

## 12. Migration from v1 and v3

V1 and v3 represent a different purpose. Migration must not pretend that application definitions are user-intent conversations.

### 12.1 V1

V1 contains app identity, data, UI, workflows, capabilities, business capabilities, policies, fixtures, presentation, and metadata. None of those sections should be mechanically copied into v4.

Where the originating human–agent conversation is available in Studio's durable conversation records, generate v4 from those source messages.

Where the conversation is unavailable, do not fabricate intent from the old application descriptor. Preserve the old file as a legacy artifact and mark the intent record unavailable in Studio's external migration record.

### 12.2 V3

V3 contains an application descriptor, API-contract pointer, creator/generator/model metadata, and origin reference. Those fields are not the v4 contract.

- `id`, `name`, `version`, and `description` are not copied into v4.
- `apiContract` remains with the application/API contract owner.
- `createdBy`, `generator`, and `model` are not a substitute for the original conversation.
- `originRef` may help locate a Studio task or conversation but is not itself the captured intent.

Use the origin reference only to locate authoritative conversation records. Generate v4 from the actual visible exchange. If messages cannot be retrieved, retain v3 as a legacy artifact and report that intent cannot be reconstructed.

### 12.3 Rollout and compatibility

- Inventory all v1/v3 readers and writers before changing implementation.
- Introduce a v4 reader and tests before switching the generator or consumers.
- Do not silently interpret a v1/v3 file as v4.
- Do not overwrite legacy files until the new snapshot is successfully generated, validated, and associated with the correct Studio record.
- Preserve historical source artifacts and repository history.
- Remove obsolete v1/v3 execution consumers only after their responsibilities have been mapped to the correct systems and owner approval is obtained for any frozen-contract change.
- A missing conversation is a migration gap, not permission to generate invented user intent.

## 13. Consumer migration guidance

The earlier v1/v2 design identified consumers that read MiniappSpec for more than identity or provenance. The implementation agent must audit the actual current tree and update each consumer according to its real responsibility.

| Consumer area | V4 treatment |
|---|---|
| `spec/` | Owns the small v4 conversation-intent structure, validation, and safe I/O only |
| `render/` | Must not render old spec-defined UI; any conversation display uses Studio's conversation service and authorization |
| `wizard/` | May help collect user input, but must not turn wizard state into a second MiniappSpec language |
| `genbuild/` | Reads authorized task context and conversation records; does not derive permissions from MiniappSpec |
| `geninput/` | Supplies sanitized user conversation context to the agent; distinguishes human messages from agent context |
| `approve/` | Uses Studio's durable approval record and exact task/scope binding; conversation text is evidence, not authorization |
| `runner/` | Must not admit or execute operations based on MiniappSpec contents |
| `deploy/` | Uses deployment records and approved artifacts, not MiniappSpec as deployment configuration |
| `contract.MiniappManifest` | Audited as a separate execution contract; no silent merge with v4 |

This table is a migration direction from the earlier design documents, not a claim that every package or call site still exists unchanged. The coding agent must verify the actual current repository and produce file-and-line evidence before implementation.

## 14. Implementation guidelines for the coding agent

This document is a target contract, not an instruction to begin implementation immediately.

Before coding:

1. Read the repository's current agent instructions, architecture decisions, and persistent memory.
2. Inspect `spec/types.go`, `spec/validate.go`, `spec/hash.go`, `spec/path.go`, and all current MiniappSpec readers and writers.
3. Inspect `runner/`, `approve/`, `deploy/`, `wizard/`, `render/`, `genbuild/`, `geninput/`, and `contract.MiniappManifest` consumers that actually exist.
4. Inspect the frozen R0/S1 contracts and list every dependency on v1/v3 fields.
5. Produce a concise source-backed consumer and authority map.
6. Identify which existing behavior must be removed, preserved, or moved to its actual owner.
7. Write an implementation plan with migration and rollback approach.
8. Stop for owner approval before modifying implementation code.

### Implementation principles

- Solve the underlying ownership problem, not only compilation errors caused by deleting fields.
- Keep v4 data structures flat and small.
- Do not add a framework, DSL, registry, plugin system, or arbitrary extension mechanism.
- Reuse Studio's authenticated conversation store and existing identity references.
- Preserve human message text faithfully, subject to secret/privacy rules.
- Keep agent-authored messages distinguishable from human messages at every consumer.
- Never infer human acceptance from silence or from an agent summary.
- Do not let MiniappSpec fields grant permissions or cause side effects.
- Do not break frozen R0/S1 interfaces without explicit owner approval.
- Use Taskfile-first workflows for any CLI operation required from a developer or operator.
- Protect unrelated working-tree changes. Do not commit, push, deploy, migrate, or provision without explicit authorization.

## 15. Required tests for a future implementation

### 15.1 Contract tests

- A valid v4 document decodes and round-trips without changing message order or content.
- Unknown schema versions refuse.
- Unknown fields refuse.
- Missing required fields refuse.
- Duplicate message IDs refuse.
- Invalid speaker values refuse.
- Invalid timestamps and malformed JSON refuse.
- Oversized input refuses at read time.
- Multiline messages are preserved.
- Human and agent messages remain distinguishable.
- Multiple conversations can be represented without losing source identity.

### 15.2 Intent-fidelity tests

- Original human request remains unchanged after agent clarification.
- Human correction is appended and the earlier message remains present.
- Agent proposal is not treated as human intent.
- Agent statement plus human silence does not produce an accepted decision.
- Explicit human rejection remains visible.
- Contradictory human messages are preserved rather than silently reconciled.
- Message array order is preserved even when timestamps are equal; ordering comes from the authoritative conversation sequence used by the writer.

### 15.3 Provenance and tenant-safety tests

- Message IDs, actor IDs, conversation IDs, and timestamps are copied from authenticated Studio records.
- Caller-supplied actor or tenant identity cannot forge message provenance.
- A conversation belonging to another tenant or project cannot be added to the current miniapp snapshot.
- Duplicate or foreign message references are rejected.
- MiniappSpec content cannot change workspace ownership or authorization.
- Human text saying "approved" does not bypass the durable approval record.

### 15.4 Privacy and safety tests

- Secret-shaped values are redacted before persistence.
- Redaction preserves surrounding intent and source message identity.
- Tool output, hidden/system prompts, and internal reasoning are not captured.
- Attachments are referenced through source messages and are not copied into the JSON file.
- Logs and validation errors do not dump full conversation content.

### 15.5 Consumer-boundary tests

- Runner admission does not execute or authorize based on MiniappSpec.
- Approval checks use Studio's authoritative approval records.
- Deployment behavior does not depend on removed MiniappSpec fields.
- Execution manifests, where still required, remain separate and are validated by their own owner.

Tests must exercise real production read/write and consumer paths. Do not rely only on isolated helper tests.

## 16. Acceptance criteria

MiniappSpec v4 is ready for implementation acceptance when:

- Its only purpose is capturing the visible human–coding-agent conversation relevant to user intent.
- The JSON shape contains only `schemaVersion` and `messages` with the six message fields defined above.
- Human intent evidence is distinguishable from agent context.
- Message source identity and timestamps come from Studio's authoritative conversation records.
- No derived requirements, summaries, execution semantics, or authority claims are stored in the file.
- Secrets and unrelated private data are excluded or safely redacted.
- Tenant ownership, task scope, approvals, and execution authority remain outside MiniappSpec.
- Existing manifest and R0/S1 contract relationships are reconciled without creating duplicate specification languages.
- V1/v3 migration preserves old artifacts and does not fabricate missing conversations.
- Consumer changes are mapped with source evidence and regression tests.
- The implementation plan, rollback strategy, and owner approval gate are complete before code changes begin.

## 17. Explicit non-goals

V4 does not attempt to solve:

- Miniapp application identity or catalog metadata.
- API contract or OpenAPI ownership.
- Application packaging or deployment manifests.
- Business-rule authoring or automation definitions.
- Execution classification or runtime admission.
- Agent planning format or implementation plan storage.
- Approval, authorization, or policy modeling.
- Conversation UI or transcript browsing.
- General-purpose event sourcing or a new conversation database.

Those systems may link to MiniappSpec or consume the conversation record, but they do not expand its schema.

## 18. Final principle

MiniappSpec v4 is not a description of the software the agent built. It is a traceable record of what the human asked the agent to build and what was discussed along the way.

The order and authorship of the messages matter. Human statements express human intent. Agent statements preserve context. Neither can be silently rewritten into a different meaning.

**Capture the user's intent. Preserve the conversation. Nothing more, nothing less.**
