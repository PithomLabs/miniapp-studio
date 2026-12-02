# MiniappSpec v3 — Flat Metadata and Provenance Contract

> **Superseded by [MiniappSpec v4](miniappspec_v4.md)** (2026-12-01, decision D4 in
> [prompt8_plan.md](prompt8_plan.md)). v3 remains design-only and was never
> implemented; v4 is the conversation-intent record. This file is kept for
> history — do not implement from it.

**Status:** Superseded by v4; retained for history  
**Implementation status:** Design only; no implementation is authorized by this document  
**Canonical file:** `miniappspec.json`  
**Schema identifier:** `miniappspec/v3`

---

## 1. Executive decision

MiniappSpec v3 is a **small, flat, non-executable descriptor for one miniapp**. Its job is to identify the miniapp, point to the miniapp's API contract, and record how the descriptor was created.

It is metadata and provenance. It is **not** an execution specification, workflow language, business-rules engine, authorization policy, deployment manifest, UI definition, integration configuration, or source of permission.

A miniapp is an API server. Its actual business behavior is implemented by the miniapp's application code. Its HTTP interface is described using a standard API contract, preferably the OpenAPI document already maintained with that code. MiniappSpec only points to that document; it does not recreate the endpoint, data, or workflow model in a second custom language.

The v3 design has four governing rules:

1. **Metadata only.** Identity, a pointer to the API contract, and provenance. Nothing executable.
2. **Flat by default.** A short list of top-level scalar fields. No nested DSLs, arbitrary extension maps, duplicated manifests, or ceremony.
3. **Use established formats.** OpenAPI describes the HTTP API; application code and tests define business behavior; Studio's control plane defines tasks, authorization, approvals, and deployment state.
4. **No authority by declaration.** A MiniappSpec field can identify or describe something, but cannot grant access, authorize an operation, establish tenant identity, or override Studio policy.

This is a deliberate reduction from v1. It also narrows the v2 brief: the API-only and Unix-composable direction remains, but the proposed custom business-rule, workflow, trigger, and policy language does not belong inside MiniappSpec.

## 2. Why v3 exists

### 2.1 Problems with v1

The v1 contract combines many different concerns in one JSON document:

- Application identity.
- Logical data entities and queries.
- UI pages and components.
- Workflows and step definitions.
- Connector capabilities and operations.
- Business-facing capabilities.
- Roles, confirmations, and run limits.
- Fixtures and presentation tokens.
- Schema metadata, content hash, and generator provenance.

That makes one file act as an application manifest, UI description, workflow DSL, connector registry, policy document, test format, and provenance record. Each concern brings its own types, bounds, field matrices, references, validation rules, consumers, and migration burden.

The result is a large contract that duplicates information already better represented in application code, OpenAPI, tests, Studio's own task/policy records, or deployment configuration.

### 2.2 What remains from the v2 direction

The v2 brief establishes three important product directions:

- A miniapp is an API server, not a UI bundle.
- Miniapps should be small, single-purpose, and composable through typed inputs and outputs.
- Miniapps should implement business capabilities rather than become monolithic applications.

Those directions remain. The implementation mechanism is simplified:

- The API is described in a standard API document, not a custom MiniappSpec endpoint DSL.
- Business rules are implemented and tested by the miniapp, not embedded as executable rules in MiniappSpec.
- Composition happens through explicit API contracts, not a workflow language inside MiniappSpec.
- Webhook delivery, retries, schedules, approvals, and effects are handled by the relevant application or Studio infrastructure, not declared as executable MiniappSpec instructions.

### 2.3 Authority boundary

The platform's sources of truth remain separate:

| Concern | Authority |
|---|---|
| Miniapp identity and descriptor provenance | MiniappSpec, linked to its Studio record |
| Tenant ownership and membership | Studio control plane and authenticated tenant context in Neon |
| Task objective and approved scope | Studio task record and frozen prompt bundle |
| Policies and authorization | Studio policy and authorization mechanisms, plus the miniapp's own server-side authorization |
| Human approval | Durable Studio approval record |
| Business rules | Miniapp implementation and its tests; any separately approved domain artifact if one is ever needed |
| HTTP interface | The miniapp's OpenAPI/API contract and the running server implementation |
| Source code and code review | GitHub |
| Deployment and runtime configuration | Studio deployment records and Fly configuration/secrets |
| Asynchronous Studio work | Studio state plus Riverqueue jobs, persisted in Neon |
| Generated miniapp's business data | Its own database and runtime, separately configured |

MiniappSpec is not a new authority layer above these systems.

## 3. What MiniappSpec v3 is

MiniappSpec is a versioned descriptor stored with a miniapp. It answers only:

1. What is this miniapp called and how is it identified?
2. Which version of the miniapp is this descriptor describing?
3. Where is its API contract in the miniapp bundle?
4. Who or what created this descriptor, and from which Studio request or generation context?

It may be read by Studio for discovery, display, provenance, package inspection, and consistency checks. It must not be interpreted as permission to execute anything.

### 3.1 One descriptor per miniapp release

The canonical location remains:

`<miniapp-root>/miniappspec.json`

A descriptor is versioned alongside the source it describes. A meaningful change to identity, version, API contract pointer, or provenance creates a changed descriptor and therefore a changed Git revision.

The Studio control plane records the tenant, project, repository, source commit, release, and deployment association separately. MiniappSpec does not need to duplicate all of that operational state.

### 3.2 API-only miniapps

A miniapp is a server-side API service. It does not declare pages, components, themes, or presentation layouts in MiniappSpec.

The API contract is maintained as a standard document such as `openapi.yaml`. That document describes the service's externally visible HTTP interface, including routes, methods, request/response schemas, operation identifiers, and documented webhook endpoints where applicable.

MiniappSpec points to that document. It does not copy its contents into another schema.

### 3.3 Single-purpose and composable

A miniapp should have a clear, narrow responsibility. It should accept well-defined requests and return well-defined responses.

Composition between miniapps uses the API contracts they expose. A caller consumes a typed response from one service and sends the appropriate typed request to the next service. The contract joint is the API document and the runtime's authenticated request/response behavior.

MiniappSpec does not describe a pipeline, orchestration graph, or sequence of operations. A Studio task or a separately governed workflow can coordinate multiple miniapps when required.

## 4. What MiniappSpec v3 is not

MiniappSpec v3 must not contain:

- UI pages, components, themes, or layout tokens.
- Database entities, storage schemas, or query DSLs.
- Business rules, conditions, decision tables, or expression languages.
- Workflow steps, branches, loops, or execution graphs.
- Triggers, schedules, retries, or queue definitions.
- Webhook signing secrets or delivery policies.
- Connector credentials, URLs containing secrets, or connection configuration.
- Roles, permissions, tenant grants, approval rules, or run limits.
- Deployment targets, machine sizing, environment variables, or runtime secrets.
- Test fixtures, expected outputs, or test execution instructions.
- Agent instructions, tool permissions, or model configuration that grants authority.
- Arbitrary `metadata`, `extensions`, or `custom` maps.

These are not forbidden capabilities in the platform or in generated applications. They simply do not belong in this descriptor.

## 5. The v3 JSON shape

### 5.1 Proposed schema

Keep the document flat. The required fields are `schemaVersion`, `id`, `name`, `version`, and `apiContract`. Provenance fields are included directly at the same level.

```json
{
  "schemaVersion": "miniappspec/v3",
  "id": "invoice-review",
  "name": "Invoice Review API",
  "version": "1.0.0",
  "description": "A focused API for invoice review decisions.",
  "apiContract": "openapi.yaml",
  "createdAt": "2026-12-01T09:00:00Z",
  "createdBy": "principal:usr_123",
  "generator": "miniapp-studio",
  "model": "provider/model-id",
  "originRef": "task:task_abc123"
}
```

This is the entire proposed v3 document. There are no nested `app`, `data`, `ui`, `workflows`, `capabilities`, `business`, `policies`, `fixtures`, `presentation`, or `metadata` objects.

### 5.2 Field definitions

| Field | Required | Meaning | Rules |
|---|---:|---|---|
| `schemaVersion` | Yes | MiniappSpec format version | Exact value `miniappspec/v3`; any other value is rejected by the v3 reader |
| `id` | Yes | Stable miniapp identifier | Lowercase DNS-safe slug; 1–63 characters |
| `name` | Yes | Human-readable miniapp name | 1–128 characters; display-safe text |
| `version` | Yes | Miniapp release version | SemVer; version of the miniapp, not the MiniappSpec schema |
| `description` | No | Brief purpose of the miniapp | At most 512 characters; descriptive only |
| `apiContract` | Yes | Relative path to the API contract document | Must resolve inside the miniapp root; default convention is `openapi.yaml` |
| `createdAt` | Yes | Descriptor creation time | RFC 3339 timestamp in UTC |
| `createdBy` | Yes | Opaque Studio principal or generator actor reference | Identifier only; no email address, access token, or personal profile data |
| `generator` | No | Tool or system that produced the descriptor | Plain identifier, such as `miniapp-studio` |
| `model` | No | Model identifier used during generation, when applicable | Plain provider/model identifier; never a key or credential |
| `originRef` | No | Opaque reference to the originating Studio task/request | Reference only; never authorizes access to that task |

Do not add fields because a current consumer wants somewhere to store unrelated state. First determine which system owns that state.

### 5.3 Flatness rules

- All fields are top-level scalars.
- No arbitrary nested objects.
- No arbitrary key/value metadata bag.
- No duplicate representation of information already present in OpenAPI, GitHub, Neon, or deployment records.
- No free-form executable expressions.
- No custom reference language.
- No field is interpreted as a permission.

If a future requirement cannot be expressed cleanly in this small descriptor, do not automatically add a nested subsystem. First ask whether the information belongs in MiniappSpec at all.

### 5.4 Tenant identity is deliberately absent

Do not include `owner`, `tenantId`, or `tenantSlug` as an authorization anchor in MiniappSpec.

The authoritative tenant association is stored in Studio's durable records and comes from authenticated control-plane context. The miniapp record is scoped to its tenant and project, for example by a database relationship and uniqueness constraint such as `(tenant_id, project_id, app_id)`.

A descriptor copied from another tenant must not transfer ownership. A matching `id`, `createdBy`, or `originRef` does not authorize access.

If an operational display needs to show the tenant, Studio reads it from its own record and authorization context rather than trusting the file.

## 6. The API contract is separate

### 6.1 Why use OpenAPI

The v1 contract defines custom entities, queries, capabilities, paths, and operation metadata. A second custom API DSL would repeat the work already solved by standard API-description formats.

The v3 approach is:

- MiniappSpec points to an API contract file.
- The API contract describes the HTTP surface and typed payloads.
- The application code implements the endpoints.
- Tests prove that the implementation conforms to the contract.

Prefer OpenAPI for HTTP APIs and its supported schema vocabulary for request and response bodies. Do not invent a parallel route, parameter, response, or JSON type language inside MiniappSpec.

### 6.2 API contract responsibilities

The API contract should describe:

- HTTP paths and methods.
- Stable operation identifiers.
- Request parameters and body schemas.
- Response schemas and status codes.
- Authentication scheme descriptions, without credentials.
- Error response shapes.
- Inbound webhook endpoints when the API receives webhooks.
- Versioning and compatibility expectations.

The API contract is descriptive. The running API implementation remains responsible for enforcing authentication, authorization, validation, tenant scoping, and business behavior.

### 6.3 Path restrictions

`apiContract` is a path relative to the miniapp root, not an arbitrary URL.

Reject:

- Absolute paths.
- `..` traversal.
- URL schemes and remote fetches.
- Paths that escape the root through symlinks.
- Missing files.
- Non-regular files.

The reader must resolve and inspect the file safely. It must not fetch a URL supplied by a descriptor; doing so would introduce an SSRF and trust-boundary problem.

The OpenAPI file has its own size and parser limits. Referenced documents, if supported, must resolve only through an explicit safe-reference policy. Avoid remote references by default.

### 6.4 No duplicate API definitions

Do not copy endpoint lists, JSON schemas, query definitions, or operation permissions into MiniappSpec.

If a field is already represented in OpenAPI, MiniappSpec should point to the OpenAPI file instead of repeating it.

If a value is runtime configuration, it belongs in Studio's environment/deployment records, not in either static contract.

## 7. Business rules and behavior

### 7.1 Business rules live in the miniapp implementation

The miniapp exists to implement a focused business capability. Its business rules should be clear, testable, and owned by the application code.

For example, an invoice-review miniapp may expose:

- `POST /invoices/{id}/review`
- `GET /invoices/{id}/decision`

The request/response shapes belong in OpenAPI. The actual eligibility checks, calculations, approval constraints, and decision logic belong in the miniapp implementation and tests.

MiniappSpec may carry a short descriptive sentence about the miniapp's purpose. It must not contain the executable decision table or rules engine definition.

### 7.2 No custom rule DSL in MiniappSpec

Do not add a `rules` section, expression language, decision table format, conditions array, branch structure, or step model to v3.

That would recreate the complexity being removed from v1, and it would turn the metadata descriptor into another executable authority source.

If a future product requirement genuinely demands customer-editable business rules, design that as a separately governed artifact with its own clear owner, lifecycle, security model, and explicit approval. Do not smuggle it into MiniappSpec.

### 7.3 Process-agnostic platform

The platform understands how to execute authorized work, not what a customer's business process means.

Studio controls task execution, approvals, policies, agent permissions, and deployment. The miniapp implements the business meaning of its own API operations.

This separation avoids coupling MiniappSpec to a particular industry, process vocabulary, or workflow engine.

## 8. Webhooks, triggers, schedules, and retries

These are valid requirements for API services and orchestration, but they do not belong as executable definitions in MiniappSpec.

### 8.1 Inbound webhooks

An inbound webhook is an API endpoint. Its route, method, payload, response, and documented security scheme belong in the API contract.

The miniapp implementation must perform signature verification, delivery identity checks, replay protection, idempotency, and authorization as appropriate to its provider and threat model.

Secrets and provider-specific configuration belong in secure runtime configuration, never in MiniappSpec or OpenAPI examples.

### 8.2 Outbound webhooks

Subscription destinations, signing keys, delivery attempts, backoff, retry state, and dead-letter handling are runtime or integration data. They belong in the owning application's configuration and durable storage, not the MiniappSpec file.

### 8.3 Studio triggers and background work

Studio's task triggers, schedules, retries, approvals, and asynchronous dispatch are control-plane concerns. They are represented in Studio's durable task/workflow records and executed by the platform's authorized workers.

Riverqueue is part of Studio's background-job infrastructure. River jobs are not MiniappSpec workflows. A River job must always re-check the authoritative task and authorization state before it performs work.

Generated miniapps may independently use their own job-processing technology when needed. They must not inherit Studio's internal queue or credentials by default.

## 9. Composition: the Unix principle

### 9.1 One miniapp, one focused responsibility

A miniapp should be small enough to understand, test, deploy, and replace independently.

Prefer several focused APIs over one application whose spec attempts to describe every business process.

### 9.2 Typed pipes

The composition boundary is an API contract:

- Miniapp A returns a documented response.
- Miniapp B accepts a documented request.
- The caller maps A's output to B's input using an explicit, tested adapter when the schemas differ.

JSON over HTTP is the default interoperable boundary. OpenAPI defines the request and response shapes. The implementation and integration tests prove compatibility.

Do not assume that two fields with the same name have the same meaning. Types, units, nullability, identifiers, and semantic constraints must be documented.

### 9.3 Failure behavior

API consumers must handle explicit status codes, timeouts, bounded response sizes, retryability, and idempotency.

A timeout does not prove that the downstream operation failed. Operations with side effects need idempotency keys or a reconciliation mechanism.

These semantics are implemented by the services and their orchestration layer. MiniappSpec does not encode retry graphs or failure-handling scripts.

### 9.4 Tenant isolation across service boundaries

Tenant identity must come from authenticated service context, not an untrusted request-body field or arbitrary header.

Service-to-service calls must use credentials scoped to the intended tenant, audience, and operation. Each receiving miniapp must validate the caller and enforce tenant ownership independently.

A pipeline must not allow a response from one tenant's miniapp to be passed into another tenant's execution context.

## 10. Identity, provenance, and integrity

### 10.1 Identity

`id` is a stable identifier within the Studio ownership scope. Studio enforces uniqueness in its database using tenant/project relationships.

`version` is the miniapp's release version. It is distinct from `schemaVersion`, which identifies the MiniappSpec format.

### 10.2 Provenance

The v3 file records only concise provenance:

- `createdAt`: when the descriptor was created.
- `createdBy`: an opaque principal or actor reference.
- `generator`: the generating tool, if any.
- `model`: the model identifier, if applicable.
- `originRef`: the originating Studio task/request, if applicable.

These fields are audit clues, not proof of identity or authorization. Studio must resolve references through its own records.

Do not place credentials, user email addresses, private prompt contents, provider tokens, or sensitive customer data in provenance fields.

### 10.3 Hashing

Do not put a self-referential `contentHash` field inside MiniappSpec v3.

When Studio needs an integrity identifier, it computes a SHA-256 digest of the exact descriptor bytes and stores that digest in its own durable record. Approval, release, or deployment records may reference that digest where useful.

The digest is an integrity reference, not a signature and not proof of authorization. Consumers recompute it from the bytes they actually read.

This removes the v1 self-exclusion/canonicalization complexity from the file format while preserving a verifiable external reference.

### 10.4 Immutability and revisions

Once a descriptor is associated with an approved source revision or release, do not mutate it in place as an operational update. Change the descriptor in a new source revision and create a new release association.

Mutable runtime facts such as deployment URL, health, current status, active credentials, queue state, and last execution time belong in Studio records, not in this file.

## 11. Validation rules

The v3 validator should be small and strict. It validates metadata and the safe API-contract reference; it does not interpret application behavior.

### 11.1 Decode

- JSON only.
- UTF-8 only.
- Reject malformed JSON, duplicate object keys, unknown fields, wrong types, and trailing JSON values.
- Reject unknown `schemaVersion` values.
- Reject `null` for required string fields.
- No silent defaults for required fields.

### 11.2 Bounds

Proposed initial limits:

| Item | Limit |
|---|---:|
| MiniappSpec file | 16 KiB maximum, enforced while reading |
| `id` | 63 characters |
| `name` | 128 characters |
| `description` | 512 characters |
| `version` | 64 characters |
| `apiContract` | 256 characters |
| `createdBy` | 128 characters |
| `generator` | 128 characters |
| `model` | 256 characters |
| `originRef` | 128 characters |

These limits are intentionally generous for a small metadata file. They should be constants, not per-tenant knobs.

### 11.3 Field validation

- `id` must match a lowercase DNS-safe slug pattern such as `^[a-z0-9]+(?:-[a-z0-9]+)*$`.
- `version` must be a valid SemVer value.
- `name` and `description` must reject control characters and bidirectional override characters.
- `createdAt` must parse as an RFC 3339 timestamp and include an explicit UTC offset; generated descriptors should use `Z`.
- `createdBy`, `generator`, `model`, and `originRef` are bounded opaque strings with safe display characteristics.
- `apiContract` must be a safe relative path and resolve to a regular file within the miniapp root.
- No field may contain a credential, private key, access token, or secret-bearing URL.

### 11.4 Read safety

Enforce the size limit while reading, not after buffering an unbounded file.

Resolve `apiContract` safely. Reject symlink escapes and path traversal. Reuse the repository's existing secure file-reading primitives where their semantics fit; do not write another weaker file reader.

### 11.5 No custom extension bag

Do not accept unknown fields or arbitrary extension maps. If the descriptor needs a new stable field, explicitly amend this contract and decide whether the schema version must change.

Strictness keeps the format small and prevents hidden behavior from entering through unvalidated metadata.

## 12. Security and trust model

MiniappSpec is untrusted descriptive input, even when it is stored in a Git repository or generated by an approved agent.

The following are mandatory:

- Never authorize an operation based on MiniappSpec fields.
- Never derive the authenticated tenant from the descriptor.
- Never treat `createdBy`, `generator`, or `originRef` as proof of authority.
- Never load credentials, URLs with embedded credentials, or executable content from the descriptor.
- Never execute expressions or instructions from MiniappSpec.
- Never use the descriptor as a substitute for the frozen task prompt or approval record.
- Revalidate the descriptor and safe path references at each trust boundary where it is consumed.
- Keep tenant scoping in authenticated Studio context and durable Neon records.
- Keep miniapp API authentication and authorization in the actual server implementation.
- Keep secret-free evidence and redacted logs.

A content digest does not make an untrusted descriptor trusted. Trust requires the appropriate authenticated principal, policy decision, and approval flow.

## 13. Lifecycle and consumers

The v3 lifecycle is intentionally simpler:

```text
create API miniapp
    -> write miniappspec.json metadata
    -> maintain openapi.yaml
    -> implement API behavior
    -> test API contract and business logic
    -> review and approve source/task
    -> build and deploy
    -> verify and hand off
```

MiniappSpec does not participate as an executable instruction set at each stage. It is read as metadata where identity, provenance, or API-contract location is needed.

### 13.1 Consumer rules

| Consumer / area | v3 responsibility |
|---|---|
| Workspace discovery | Read `id`, `name`, `version`, and provenance for display and indexing |
| API documentation tooling | Read `apiContract` and load the referenced OpenAPI file safely |
| Agent generation | Generate application code and API contract from the approved task; write MiniappSpec metadata after identity/provenance are known |
| Build/package | Include the descriptor as metadata; do not treat it as a build instruction language |
| Approval | Bind the approved task, prompt bundle, policy decision, source revision, and artifact digests; MiniappSpec digest may be supporting provenance only |
| Deployment | Use Studio deployment records and explicit deployment configuration; do not derive permissions or secrets from MiniappSpec |
| Runtime registration | Use a minimal derived runtime registration record if needed; do not maintain a second competing source of truth |
| Customer/operator presentation | Show API service identity and contract metadata; no MiniappSpec-defined UI exists |

### 13.2 UI consumer blast radius from v1

The v2 brief identifies these existing UI consumers. The implementation agent must inspect each one and remove its dependency on MiniappSpec UI data:

| Existing consumer | Required v3 direction |
|---|---|
| `render/` | Remove MiniappSpec-driven page/component rendering. Any Studio administrative UI is a separate Studio product surface. |
| `wizard/` | Create an API-service workspace and minimal descriptor; do not author UI pages or a workflow DSL. |
| `genbuild/` | Generate API-server code and its standard API contract. Do not build a custom UI from MiniappSpec. |
| `geninput/` | Handle task/request inputs and prompt construction separately from MiniappSpec; use OpenAPI for API input/output shapes. |
| `approve/review.go` | Review the task, implementation plan, policies, and exact source/artifact digests. Do not treat UI metadata or MiniappSpec content as the authorization basis. |

This is an impact checklist from the v2 brief, not a claim that the current repository still has exactly these code paths. Verify them against the working tree before implementation.

## 14. Mapping from v1 to v3

V3 is intentionally incompatible with v1. It is not a field rename exercise.

| v1 section | v3 disposition | Destination / explanation |
|---|---|---|
| `app` | Flatten and reduce | `id`, `name`, `version`, and optional `description` become top-level fields. Remove embedded `owner`; tenant association belongs in Neon and authenticated context. |
| `data` | Remove | API request/response schemas belong in OpenAPI. Database schema belongs to application code and migrations. |
| `ui` | Delete | Miniapps are API servers. UI belongs outside MiniappSpec. |
| `workflows` | Remove | Studio orchestration lives in Studio's task/workflow records; application behavior lives in miniapp code. No custom workflow DSL in v3. |
| `capabilities` | Remove | Exposed HTTP operations are documented in OpenAPI. External connections and credentials are runtime integration configuration. |
| `business` | Remove | Business behavior belongs in the miniapp implementation and its tests, not a second MiniappSpec language. |
| `policies` | Remove | Studio policy and authorization are authoritative outside MiniappSpec; miniapp server authorization is enforced in code. |
| `fixtures` | Remove | Tests and fixtures belong with application code and the test harness. |
| `presentation` | Delete | No UI or theme declaration in an API-only miniapp descriptor. |
| `metadata` | Flatten and reduce | `schemaVersion`, `createdAt`, `createdBy`, `generator`, `model`, and `originRef` are top-level. No self-hash field. |

### 14.1 Migration must not silently discard meaning

A v1 file may contain important UI, workflow, policy, business, or fixture data. Those sections cannot all be mechanically translated into the small v3 descriptor.

Therefore:

1. A v1 reader or migration tool may inspect and report the old content.
2. A v3 conversion may copy only fields with direct, unambiguous mappings.
3. Non-empty removed sections must be listed in a migration report.
4. The conversion must not silently discard those sections and claim a lossless migration.
5. Any business logic or workflow that must survive must be migrated deliberately into application code, OpenAPI, tests, or Studio-owned records by a separately approved implementation task.
6. No dual-write or permanent dual-schema mode should be introduced merely to avoid making the migration decision.

The implementation plan must decide whether existing v1 artifacts are converted, frozen as historical source artifacts, or explicitly retired. Do not decide this by destructive cleanup.

## 15. Naming and model boundaries

The v2 brief identifies multiple manifest-like concepts, including `spec.MiniappSpec` and framework `contract.MiniappManifest`.

The implementation agent must inspect their actual definitions and consumers before changing names. The intended model is:

- **MiniappSpec:** the one canonical persisted metadata/provenance descriptor described by this document.
- **Runtime registration:** if the runtime needs a registration object, it should be a small derived projection or adapter from authoritative Studio records and the API contract. It must not become another authorable MiniappSpec language.
- **Tool/connector manifests:** remain separate concepts because they describe tools or integrations, not a miniapp's identity.

Do not maintain two editable representations of the same miniapp metadata. Avoid broad renames unless the audit proves they remove ambiguity and can be performed without breaking frozen interfaces.

## 16. Relationship to Studio, Neon, Riverqueue, and Fly.io

These integrations are essential to the overall platform but are deliberately absent from MiniappSpec's fields.

### Neon

Neon stores the authoritative Studio records that associate a miniapp with its tenant, project, repository, tasks, approvals, source revisions, releases, and deployments. MiniappSpec does not contain database connection strings, tenant authorization, schema definitions, or operational database state.

### Riverqueue

Riverqueue processes asynchronous Studio jobs using Neon-backed persistence. It is not declared as a workflow in MiniappSpec. Studio task state and authorization remain authoritative; River jobs are bounded execution units that reference durable Studio records.

### Fly Sprites

Sprites provide isolated development execution for coding agents. Sprite identity, credentials, task permissions, and execution lifecycle belong to Studio records and runtime configuration, not MiniappSpec.

### Fly Machines

Machines host Studio, worker processes, and deployed miniapps. Machine size, region, environment variables, secrets, health, and deployment status belong to deployment configuration and Studio records.

### GitHub

GitHub is the source of truth for miniapp code, commits, branches, and pull requests. MiniappSpec is versioned with the source when appropriate, but it does not replace GitHub metadata or Studio's release records.

### Box and Slack

Box and Slack are human-facing interfaces. Their folder IDs, file IDs, channel IDs, tokens, and approval events do not belong in MiniappSpec.

## 17. Relationship to the frozen R0/S1 contracts

The v2 brief states that R0/S1 contracts are frozen and names the vocabulary Automation, Trigger, Step, Gate, Effect, and Evidence.

V3 does not embed these concepts in MiniappSpec and does not authorize changes to frozen R0/S1 contracts.

Before implementation, the coding agent must read the actual R0/S1 source and the referenced implementation plan and produce a precise impact statement:

- Reuse frozen R0/S1 contracts unchanged where they already own execution, gates, effects, or evidence.
- Keep MiniappSpec as descriptive metadata only.
- Do not rename, extend, or supersede frozen R0/S1 contracts without explicit owner approval to unfreeze them.
- If a required integration cannot be achieved without changing a frozen contract, stop and present the smallest proposed amendment for approval.

No claims about the exact current R0/S1 API should be made without inspecting the repository sources.

## 18. Implementation guidance for the coding agent

This document is a design guideline, not permission to start implementation. Implementation begins only after explicit owner approval.

### P0 — Repository and contract audit

Read the repository's agent instructions and inspect:

- `spec/types.go`, `spec/validate.go`, `spec/hash.go`, `spec/path.go`, and `spec/primitives.go`.
- All MiniappSpec readers and writers.
- All approval, runner, deploy, bundle, receipt, and runtime registration consumers.
- `render/`, `wizard/`, `genbuild/`, `geninput/`, and `approve/review.go` if present.
- `contract.MiniappManifest` and tool/connector manifest definitions.
- R0/S1 contracts and the implementation plan named in the v2 brief.
- All tests, fixtures, sample specs, and documentation.

Produce a source-backed consumer inventory and a list of existing invariants before editing anything.

### P1 — Freeze the v3 contract tests first

Add contract tests for:

- A valid flat v3 descriptor.
- Missing required fields.
- Unknown fields and unknown schema versions.
- Duplicate JSON keys and trailing JSON values.
- Invalid ID, SemVer, timestamp, and display text.
- Size-limit enforcement while reading.
- Absolute, remote, traversal, missing, and symlink-escaping API contract paths.
- Secret-shaped field names and secret-bearing values.
- Absence of tenant authorization, executable rules, workflow, UI, or arbitrary metadata behavior.
- Correct external digest computation over the exact descriptor bytes.

Tests must prove the intended v3 contract, not preserve accidental v1 complexity.

### P2 — Implement the minimal descriptor

Implement only the fields and behavior in §5 and §11.

Prefer a small Go struct, one strict decoder/reader, one validator, and one safe API-contract path resolver. Avoid helper frameworks, generic schema engines, plugin registries, reflection-driven field matrices, or multiple competing validation layers unless the existing repository has a proven reason to retain one.

Keep the descriptor model independent of tenant authorization and execution policy.

### P3 — Migrate consumers by responsibility

For each consumer, decide whether it should:

- Read MiniappSpec metadata.
- Read the OpenAPI contract.
- Read Studio task/policy/approval records.
- Read runtime/deployment configuration.
- Stop consuming MiniappSpec entirely.

Do not make every subsystem depend on MiniappSpec merely because it previously did.

Remove UI and workflow DSL dependencies where authorized. Preserve unrelated frozen contracts. Avoid parallel v1/v3 runtime behavior unless a separately approved compatibility plan requires it.

### P4 — Migration and documentation

Produce a v1 inventory and migration report. Convert only unambiguous identity/provenance fields. List all discarded or unmapped v1 sections. Update sample descriptors, docs, and agent instructions to show the flat v3 format.

Do not delete historical evidence or user work. No destructive migration without explicit approval.

### P5 — Verification and completion report

Run formatting, static analysis, unit tests, package tests, and integration tests supported by the authorized environment. Record skipped tests honestly.

Verify that:

- MiniappSpec is used only for metadata/provenance and safe API-contract discovery.
- No consumer treats it as an authorization or execution policy source.
- No custom UI, workflow, capability, or business-rule DSL remains in the v3 descriptor.
- Tenant identity comes from authenticated Studio context and durable Neon records.
- The API contract is the single descriptive source for HTTP routes and payload shapes.
- Runtime configuration and credentials remain outside the file.
- All v1 consumers have a disposition.

Stop for review. Do not commit, push, deploy, migrate live data, or touch production credentials unless separately authorized.

## 19. Acceptance criteria

MiniappSpec v3 is ready for implementation review only when all of the following are true:

1. The JSON shape contains only the flat fields defined in §5.
2. The descriptor is strictly metadata/provenance and cannot authorize or execute actions.
3. The miniapp is API-only; UI and presentation are outside the contract.
4. OpenAPI is the single API description; no duplicate endpoint DSL exists in MiniappSpec.
5. Business rules are implemented and tested by the miniapp, not encoded in MiniappSpec.
6. Workflows, triggers, schedules, retries, approval gates, and effects remain with the systems that own them.
7. Tenant ownership comes from authenticated Studio context and Neon records, never from the descriptor.
8. API contract paths are local, bounded, and safely resolved.
9. Descriptor hashing is external and does not require a self-referential field.
10. V1 migration reports every unmapped section and never silently loses behavior.
11. Existing R0/S1 freeze boundaries are preserved unless explicitly changed by the owner.
12. All consumers are inventoried and have an explicit migration disposition.
13. Tests demonstrate the contract and trust boundaries, not just successful parsing.
14. The implementation stays small: no new DSL, arbitrary extension system, or unnecessary abstraction.

## 20. Decision log

| Decision | V3 choice | Rejected alternative | Reason |
|---|---|---|---|
| Purpose | Metadata and provenance only | Authoritative execution manifest | Execution authority belongs to Studio tasks, policies, approvals, and application code |
| API description | Reference a standard OpenAPI document | Rebuild endpoint/query/capability DSL | Avoid duplicate contract languages |
| UI | Remove from MiniappSpec | Keep pages/components/theme | Miniapps are API servers; UI is outside this contract |
| Business rules | Implement in miniapp code and tests | Custom rules DSL inside MiniappSpec | Avoid turning metadata into an execution engine |
| Workflows | Keep outside MiniappSpec | Embed step/branch/loop language | Studio and application runtime own their respective workflows |
| Webhooks | API contract plus runtime implementation/configuration | Encode delivery engine and secrets in spec | Endpoint documentation is not executable delivery policy |
| Tenant identity | Studio/Neon records and authenticated context | Trust `app.owner` in the file | A file cannot establish authorization |
| Hash | External digest over exact bytes | Self-referential `contentHash` field | Simpler, avoids canonicalization and self-exclusion complexity |
| Structure | Flat top-level scalar fields | Nested section hierarchy and extension maps | Minimize ceremony and validation surface |
| Compatibility | Explicit v1 migration report | Silent dual-schema fallback | Avoid hidden legacy semantics and indefinite complexity |
| Runtime manifest | Derived adapter if required | Second editable miniapp manifest | One source of truth |

## 21. Open items requiring repository evidence before implementation

These are audit tasks, not reasons to add more fields to v3:

- Confirm the actual current consumers of `spec.MiniappSpec`.
- Confirm the definition and purpose of `contract.MiniappManifest`.
- Confirm whether any existing approval or deployment logic improperly treats the spec as authority.
- Confirm the actual R0/S1 contracts and which interfaces are frozen.
- Confirm the repository's chosen OpenAPI parser/version and how references are resolved safely.
- Confirm whether current v1 artifacts contain non-empty sections that cannot be migrated automatically.
- Confirm the existing safe file-reading primitives and size limits that should be reused.

The coding agent must cite source paths and line ranges in its implementation plan for these findings. Do not guess from this document.

## 22. Final rule

**MiniappSpec v3 describes what a miniapp is and where its API contract lives. It does not describe how to run it, what it is allowed to do, or how its business rules work.**

Keep it small, flat, readable, and boring. Put each concern in the system that already owns it. Do not add ceremony to MiniappSpec to compensate for missing boundaries elsewhere in Miniapp Studio.
