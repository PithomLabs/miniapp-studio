# MCP Framework Contract v1 (frozen)

Status: FROZEN (v2.2 plan2 V2P0-03). Any change requires a contract
major bump + plan amendment; additive minor fields only with
unknown-field-tolerant readers on both ends (which v1 mandates).

Contract version string: `mcp-framework/1` (returned by every
`framework.get` response; agents must check it before any other
call and refuse on major mismatch).

## Transport, auth, identity

- stdio only (`RunStdio`). One principal per process, resolved at
  startup from the configured key; multi-tenant fan-out means
  multiple processes, never multiplexed identities.
- Key classes: disjoint `owner` / `worker` (existing
  `mcp/auth.go`). Owner-only tools deny workers; worker tools
  deny owners only where the matrix says owner-only; reads
  enforce project binding (see below).
- No approval, merge, deploy-bypass, shell, SQL, filesystem, or
  Fly tools exist in this contract. Anything outside this
  document is not framework surface.

## Read/write/testability rules (normative)

- READ tools perform zero durable writes (asserted in tests via
  table-diff negatives). Retrieval is never audited as an event;
  only sampled telemetry, and only if Phase 0 justifies it.
- COMMAND tools require: caller identity + project binding,
  schema-valid input, capability/budget checks per matrix,
  idempotency key (`idempotency_key`, client-generated v4),
  single database transaction, audit event. Same key redelivered
  returns the original result, never re-executes.
- PROTECTED tools add: human approval current for the exact
  subject digest + budget fit + evidence currentness. No
  approval → `needs-approval`, never silent queueing.
- Unknown skill/contract/permission/evidence states deny.
  Agent-supplied `approved`/`approved_by`/verdict fields are
  rejected at schema validation — no code path records them.
- No DSN/token/password/provider-secret bytes in any request,
  response, log, or evidence (redaction tests per tool).
- Concurrency: one active state-mutating operation per
  (project, subject) — join, don't fork; version conflicts
  return `stale`/`conflict`, never last-write-wins.

## Error envelope (new; additive — legacy tools keep text)

Framework tools return failures as MCP error results whose text
body is exactly one JSON object:

    {"code": "<code>", "message": "<human sentence>",
     "details": {<optional machine fields>}}

Codes (frozen set): `denied` (not permitted), `needs-approval`
(human approval required first), `not-found` (no such resource),
`stale` (version/evidence superseded — refresh and retry),
`conflict` (concurrent state — join or retry), `unproven`
(required proof missing), `invalid` (schema/semantic input
error), `internal` (Studio-side failure — never leaks internals;
message is generic, details carry a correlation id only).

## Common shapes

- `digest`: lowercase hex sha256, 64 chars.
- `idempotency_key`: UUID v4 string, required on every COMMAND
  and PROTECTED tool.
- `page`: `{limit: int 1..100 default 50, cursor?: opaque}`.
- `page_info`: `{next_cursor?: opaque, total?: int}`.
- Monetary/time values: integer minor units + explicit unit
  field; no floats cross the contract.

## Tool reference (frozen names, kinds, schemas)

Kinds: READ | COMMAND | PROTECTED. All requests are JSON
objects; unknown fields REJECTED (`invalid`). All responses are
JSON objects per the shape below (plus `contract_version`).

### `framework.get` — READ, no scope

Request: `{}`. Returns versions (api_v3, t1_catalogue, kernel,
contract), class support (`["A","B"]`), template list (name,
version, digest), policy summary, validator catalogue (name,
version), `contract_version`.

### `skill.list` — READ, no scope

Request: `{}` (later minors may add `task_type` filter —
unknown today: reject). Returns `skills[]` (name, version,
summary, placement, required framework/API versions,
fingerprint) for activated skills only.

### `skill.get` — READ, version must exist + be activated

Request: `{name: string≤128, version?: semver}` (default:
latest activated). Returns full procedure, metadata, input/
output schemas, fingerprint. Unknown/withdrawn → `not-found`.

### `project.state` — READ, project binding

Request: `{project_id: string}`. Returns the §8.3 state
response: workspace binding, intent/plan digests + versions,
budget envelope + measured spend, validation summary,
PR/deploy state, blockers[], `allowed_next[]` (tool classes
legal from here). Unknown project → `not-found`.

### `intent.submit` — COMMAND, project

Request: `{project_id, idempotency_key, title≤200,
narrative_markdown≤32KiB, business_context?: object}`.
Validates schema + scope + budget-envelope existence; freezes
Intent Contract v1; stores intent + derived IR + version.
Returns `{intent_id, version: 1, digest}`. Resubmit same key →
original result.

### `plan.submit` — COMMAND, project

Request: `{project_id, idempotency_key, intent_id,
intent_version, plan_markdown≤64KiB, classes[] ⊆ {A,B},
capabilities[] (declared), budget_ask?: minor-units}`.
Validates: intent version approved-and-current, classes
supported, capabilities ⊆ envelope, budget fits. One active
plan version per intent (new version supersedes; never
mutates). Returns `{plan_id, version, digest,
studio_summary, required_validators[]}`.

### `plan.summary` — READ, project

Request: `{plan_id, version?}` (default: active). Returns the
cached Studio-rendered summary + digest + validator list.
Recomputed only on new plan version, never live-edited.

### `approval.request` — COMMAND, project

Request: `{project_id, idempotency_key, subject_type:
"intent"|"plan"|"capability"|"deploy", subject_digest,
scopes[]}`. Subject digest MUST match stored Studio facts or
`invalid`. One open request per (subject, type) — re-request
returns the existing request. Returns `{approval_id,
human_surface_url, expires_at, scopes[]}`.

### `approval.status` — READ, project

Request: `{approval_id}`. Returns `{status:
pending|approved|denied|expired, approver_id?, digest,
decided_at?}`. The `approver_id` is Studio-recorded human
identity — never agent-settable (schema has no such input).

### `code.register` — COMMAND, project + workspace binding

Request: `{project_id, idempotency_key, path: repo-relative,
plan_id, plan_version}`. Path must resolve inside the bound
workspace (symlink-safe; escape → `denied`). Snapshots bytes
immutably; same content digest → same snapshot id (dedupe).
Returns `{snapshot_id, manifest, digest, file_count}`.

### `validate.run` — COMMAND, project + snapshot

Request: `{project_id, idempotency_key, snapshot_id,
validator_set?: "default"|"full"}`. Snapshot must be
registered and immutable. One active run per snapshot (join,
don't fork); rerun mints a new run id. Returns `{run_id,
verdicts[]: {validator, version, verdict, evidence_ref},
overall}`.

### `validate.details` — READ, project + run

Request: `{run_id, check?: name}`. Returns full machine
evidence for failures (paths, diffs, logs refs). Unknown
run → `not-found`.

### `pr.prepare` — PROTECTED, project

Request: `{project_id, idempotency_key, snapshot_id}`.
Gates: snapshot==workspace head; evidence current (validation
run on this digest green); plan approval current; budget
fits. PR branch per snapshot digest (re-run returns
existing). Returns `{pr_url, pr_number, head_sha}`.

### `deploy.request` — PROTECTED, project + environment

Request: `{project_id, idempotency_key, environment:
"production", merge_sha, approval_id}`. Gates: human merge
verified (repo + actor/policy + exact SHA); evidence current;
approval + budget current; capability allowlist. Deploy id
per (merge SHA, env) — redelivery returns existing, never
duplicates. Returns `{deployment_id, url, handoff_ref,
rollback_target}`.

### `handoff.get` — READ, project + deployment

Request: `{deployment_id}`. Returns URL, repo+rev, env, data
ownership, operator requirements, cost (sourced), evidence
refs. Unknown deployment → `not-found`.

### `audit.events` — READ, project

Request: `{project_id, page?}`. Returns paged authoritative
events (newest first). Reads are not audited.

### `budget.status` — READ, project

Request: `{project_id}`. Returns envelope, Studio-measured
spend (minor units), agent-spend estimate LABELED as estimate.
Estimates never gate; measured spend does.

## Migration notes (binding)

- `skill.list`/`skill.get` coexist with legacy `skills_list`/
  `skills_get` (different names — no collision). Legacy pair
  deprecated post-MVP per D2; new code uses dotted names only.
- Dispatch tools (`agent.*`, spool/build flows) keep exact
  current behavior + error text (T2-pinned) until the post-MVP
  removal window. No new caller may depend on them.
- `framework.get` `contract_version` (`mcp-framework/1`) is
  independent of the MCP server Implementation version.

## Conformance harness (what green means)

`mcp/contract_test.go` asserts: version constant exact;
tool-name registry exact (17 names, no more, no fewer);
request/response round-trips per tool; unknown-field rejection
per request shape; error-envelope shape + frozen code set;
kind classification (each tool in exactly one of READ/COMMAND/
PROTECTED); idempotency-key presence on all COMMAND/PROTECTED
requests. The skeleton (V2P0-06) additionally asserts served
InputSchema equality against these shapes.
