# Prompt68.1 — Consolidated Implementation Plan

**Status:** Revised planning baseline after consolidated adversarial review  
**Repository:** `/home/chaschel/Documents/go/miniapp-studio`  
**Branch of record:** `main` (reconfirm HEAD before implementation)  
**Date:** 2026-12-03  
**Supersedes:** `plans/prompt68_plan.md` as the implementation-planning baseline once Owner accepts this revision  
**Authorization:** Planning only. This document does not authorize code changes, migrations, credentials, live provider actions, commits, pushes, deployments, or WU-RTD implementation. Each implementation work unit requires separate explicit Owner authorization.

---

## 0. Purpose, authority, and decision standard

This document consolidates the original Prompt68 plan, its mandatory Class B/C addendum, the independent DeepSeek and Z adversarial reviews, and the subsequent independent review. It preserves findings that are mutually consistent, resolves contradictory recommendations, and converts open-ended review observations into explicit implementation contracts and acceptance evidence.

It is intended to be sufficiently deterministic that two coding agents following it do not independently invent different dispatch, authorization, execution, or recovery models.

### 0.1 Authority order

When sources appear to conflict, follow this order:

1. The ratified `plans/roadmap8.3.md` and its frozen architecture/invariants.
2. Owner-ratified decisions and the explicit instructions in Prompt68/Prompt68.1.
3. This consolidated plan for implementation decomposition and acceptance.
4. Existing source code and tests, which must be inspected at the target commit before relying on any historical status claim.
5. Status documents and prior agent reports, which are leads, not proof of current implementation.

Do not change the frozen roadmap, Kernel boundary, product boundary, or Owner-authority model to make implementation easier. Any necessary architectural change must be raised as a separate, narrow Owner decision or ADR before implementation.

### 0.2 Planning-only boundary

The work units below are plans, not execution authorization. Do not implement them merely because they are described here. Do not run migrations against a shared/live database, provision credentials, contact providers, create Fly resources, deploy, commit, or push without explicit authorization for that exact action/work unit.

Preserve existing uncommitted work and unrelated files. Do not use destructive Git operations. Do not silently expand scope when source inspection reveals a gap; record the gap and propose the smallest bounded work unit.

### 0.3 Evidence rule

The current-state inventory below records the findings from the Prompt68 research pass. Before implementing any work unit, re-open the cited source and tests at the actual target commit. If source or test evidence differs, update the work-unit plan and acceptance matrix before changing code. A green test report, status document, file name, or symbol existence is not sufficient proof by itself.

A milestone is complete only when implementation and reproducible evidence exist. A mock, plan, scaffold, or passing unit test alone does not prove an external integration works.

---

## 1. Executive recommendation

### 1.1 Preserve the existing architecture; close the actual gaps

Reuse the existing Kernel v0 K1–K8, canonical `kernel/pgstore`, `kerneltest`, `minirun` Class B/C mechanics, and dry-run/golden harness. Reuse Studio's canonical tool/service layer, build/command state, HMAC gateway for gateway-owned remote workers, secret registry/loading/redaction patterns, `agentenv`, and existing read models. Add only thin MCP, local-agent pull dispatch, code-generation orchestration, per-Miniapp secret scaffolding, bounded operational introspection, skill discovery, demonstrated B/C remediations, and the separately authorized Class D runtime.

Do not add a workflow engine, scheduler, credential broker, persistence adapter, Kernel primitive, or second authority system.

### 1.2 Critical-path ordering

1. Verify transport compatibility against at least one real local coding-agent client and record the MCP boundary ADR.
2. Implement read-only MCP over canonical Studio services.
3. Implement the local-agent pull/claim lifecycle and result-ingestion path, then prove it with a real local coding agent.
4. Wire the approved MiniappSpec into a local coding-agent Go-source generation phase, then validate and collect generated artifacts through the existing trusted Studio pipeline.
5. Close Class B/C execution, cancellation, authorization, timeout, and class-binding gaps before the Class B/C end-to-end verdict can become complete.
6. Add secrets scaffolding, operations introspection, and first-class skill discovery/composition on the already-established platform path.
7. Keep WU-RTD design/planning parallel where useful, but do not begin Class D implementation until WU-BC is complete and the Owner separately authorizes WU-RTD.
8. Treat Fly Sandbox execution of generated Miniapp code as a distinct, explicitly planned optional work unit. Never confuse it with running the coding agent in Fly Sandbox.

### 1.3 Recommended defaults — no routine Owner questionnaire

| Decision | Required default | Reason / boundary |
|---|---|---|
| D1 — K3 at Class B/C entry | **Enforce K3 at tick and batch entry**, then re-check at every required item/effect boundary | Attribution is not authorization. Claiming leases, consuming resources, or starting work is an execution boundary. `DoEffect` checks alone do not protect pure work or batch scheduling. |
| D2 — cancellation | **Add durable cancellation** for Class B ticks and Class C batches. Batch cursor must distinguish `cancel_requested` and terminal `canceled`; preserve `aborted` for the existing error policy. | Caller-context cancellation alone does not survive process loss and does not stop future redrives. |
| Local Studio→agent interaction | **Pull/claim through MCP**, not server-initiated MCP push | MCP requests are client initiated. Reuse canonical Studio build/command state and guarded service methods; do not create another queue. |
| Dispatch ownership | The authenticated local agent claims work; server derives actor/tenant/client from auth context | A caller-supplied actor or tenant must not confer identity. |
| MCP transport | Run a bounded compatibility spike against real target client(s), then choose the smallest transport intersection. Do not assume Streamable HTTP or stdio works in every client. | Actual interoperability, not protocol preference, decides transport. |
| `geninput`/`genbuild` | Recommend **remove the dead production lane** after verifying zero production callers and preserving any still-used contracts; record the replacement path explicitly. | The plan reports zero production callers. Do not keep an unused second generation path. |
| WU-BC vs WU-RTD | B/C remediation is a **precondition to Class D implementation**. WU-RTD design work may proceed in parallel, but WU-RTD code must wait for WU-BC completion. | Prevents Class D from being treated as the remaining runtime priority while B/C safety gaps remain. |
| Fly Sandbox | Plan a distinct, optional generated-Miniapp execution work unit; prove the provider capability before relying on any secret-injection mechanism. No OpenCode-on-Fly-Sandbox. | Generated app execution and coding-agent execution are separate trust domains. |
| Test tier T3 | Define T3 as real external-boundary/e2e proof. Require it where a real boundary exists; mark N/A only with a specific reason. | Removes the dangling D6 reference and prevents mocks from being treated as integration proof. |

These are engineering recommendations, not permission to execute. Owner may explicitly override a recommendation before implementation; absent an override, implementation plans should use these defaults rather than reopening the same decisions.

**Decision register:** D1 and D2 are resolved by the recommended defaults above; D3 remains “Class D implementation not authorized”; D4 is “remove the unused `geninput`/`genbuild` production lane after complete reference proof”; D5 is “place the existing N3 prerequisite note at repo root”; the former D6 is retired because T1/T2/T3 are defined normatively in §15; D7 is “Fly Sandbox execution is optional WU-SBX with separate authorization and provider capability proof.” These are plan defaults/dispositions, not requests for routine Owner answers.

---

## 2. Frozen architectural invariants and non-negotiable boundaries

### 2.1 Studio architecture

Preserve the three planes and two loops in `roadmap8.3.md`:

- **Control plane:** deterministic, durable Studio lifecycle, task state, identity, authorization, approvals, leases/fencing, effects/audit/reconciliation, PR/deploy/handoff.
- **Generation plane:** replaceable coding-agent harness. Reasoning and code execution are task-scoped, phase-local, and do not own Studio lifecycle authority.
- **Miniapp/data plane:** generated Go Miniapps are independent programs with their own business data and effect state.
- **Two loops only:** Studio's durable outer loop and the coding-agent harness reasoning loop.

Studio is a domain-agnostic software generator/factory. Its responsibility ends at the approved deployment/handoff boundary. It is not a business-process runtime and must not own generated Miniapp business workflows after handoff.

### 2.2 Data and authority boundaries

- Studio Neon is the authoritative Studio control-plane database.
- Each generated Miniapp owns its own PostgreSQL database and its own business/effect state.
- Box, Slack, GitHub, Fly, and external schedulers remain authoritative for their respective data.
- Do not unify Studio Neon and Miniapp PostgreSQL into one database or one hidden state model.
- Studio plan approval is not Miniapp business approval. Use distinct IDs, policies, authorization checks, and evidence.
- Human approval, merge, and deployment authority must not be exposed as agent-self-service MCP tools.
- Agents may recommend policy changes but cannot create, activate, modify, or revoke standing business policies on behalf of the owner.

### 2.3 Kernel boundary

- Kernel v0 remains exactly K1–K8. No ninth primitive without a formal ADR under `docs/adr/kernel/` and Owner ratification under the frozen roadmap rule.
- K5/K6/K8 persistence uses the single canonical PostgreSQL adapter `kernel/pgstore`.
- K7 remains pure/stateless.
- No SQLite, CockroachDB, MySQL, or second persistence adapter for Kernel v0.
- Miniapp business logic, provider adapters, credentials, and business policy remain in Miniapp userland.
- Do not add DBOS or another workflow engine.
- Do not introduce a scheduler, workflow platform, marketplace, generic provider framework, or credential broker to solve a local gap.
- A Class D wait implementation may compose existing K1–K8 but must not expose a ninth public Kernel primitive. If that boundary changes, stop and request the required ADR/Owner decision.

### 2.4 MCP security boundary

MCP is an interoperability adapter, not a source of authority.

- MCP handlers call canonical Studio service/tool methods. They do not access Neon directly.
- No arbitrary SQL, shell, filesystem, Fly CLI, or general-purpose HTTP proxy tools.
- Read-only and scoped-write permissions are distinct authorization classes, enforced by authentication and canonical service guards.
- Every mutation is tenant-bound, audited, idempotent, and subject to existing freeze, budget, lease, revocation, and state-transition rules.
- Approval, merge, deploy, and `artifact.decide` remain unavailable as autonomous agent tools.
- Do not pass a caller's bearer token through to providers. Resolve actor, tenant, client, and permissions per authenticated request.
- Never expose secret values in MCP tools, resources, logs, artifacts, prompts, plans, or result payloads.

### 2.5 Secrets and agent isolation

- Reuse `secrets/`, `secretspan/`, `agentenv/`, `scripts/cred/`, and the existing Taskfile patterns.
- Secrets are entered interactively by the human in a terminal (no echo), stored through the existing secure-file patterns, and supplied only to the runtime that needs them.
- The coding agent gets a fresh, explicitly constructed environment and never receives Miniapp runtime credentials.
- Generated code is an untrusted draft until admission, tests, digest binding, and the required human approval are complete.

### 2.6 Local, Sandbox, and production execution are different

Keep these distinct in design, code, documentation, and UI/output:

1. **Local agent execution:** a coding agent edits a local project worktree. This is not Fly Sandbox execution.
2. **Local Miniapp test execution:** generated Go code runs under the local test harness with fixtures/fake providers and no production credentials.
3. **Fly Sandbox execution:** optional disposable execution of the admitted generated Miniapp artifact, isolated from the coding agent. This is not OpenCode or another coding agent running inside Fly Sandbox.
4. **Production deployment:** deployment to Fly Machines under existing human authorization and release rules. Sandbox success does not imply production approval.

Do not treat Fly App secrets as Fly Sandbox secrets. `fly secrets set`/`fly secrets import` for a Fly App does not, by itself, prove how a Fly Sandbox receives a secret. Any Sandbox-specific injection must be proven against the actual provider interface before implementation.

---

## 3. Verified current-state inventory and verification obligations

The following is inherited from Prompt68's six read-only research tracks. It is a baseline, not a substitute for rechecking the target commit.

### 3.1 Kernel and Class B/C runtime

Reported existing implementation includes:

- K1–K8 and canonical `kernel/pgstore` adapter.
- `minirun.Tick`, duplicate resolution/adoption, lease renewal, fencing, audit events, and K6 result replay.
- `minirun.RunBatch`, stable item identity/digest, K6 per-item claims, cursor version/digest, resume, abort/continue policies, `BatchReport`, and per-item evidence.
- Migrations 000001–000006 for audit/idempotency, effects/attempts/receipts, cursors, fences/leases, cursor version/digest, and typed evidence.
- Memory conformance plus PostgreSQL PG16/PG18 test paths.
- Existing test names reported include `CheckTick`, `CheckFencedLeases`, `CheckTickRedrive`, `CheckBatch`, `CheckBatchRedrive`, `CheckCursor`, `CheckBatchKeyIsolation`, `CheckAuthorizedLifecycle`, `CheckAtomicRace`, `CheckAtomicCrash`, `CheckSuccessReadbacks`, and evidence-failure checks. Exact names and scenarios must be re-opened before relying on them.

Reported gaps include no Class D runtime; no K3 check at tick/batch entry; no durable batch cancellation/revocation; no explicit execution deadline for a tick or batch; and incomplete end-to-end class binding/admission/review enforcement.

### 3.2 Spec, generation, and admission

Reported current path:

`wizard.Run` → `generate.Generate` → exactly-one `miniappspec.json` artifact → strict spec validation → Studio provenance stamp → content digest.

The current `generate.Generate` prompt explicitly asks for a declaration/spec file, not Go code. Therefore this is not a complete Go Miniapp code-generation path.

Reported findings:

- `CapabilityOp.ExecutionClass` is validated as a declaration but is not consistently enforced in runtime dispatch.
- `PermissionsOf` does not bind class/placement into the approval contract.
- The capability review card does not fully display class/placement.
- Go admission has some all-class checks and D-specific checks, but no complete B/C behavior-mismatch enforcement.
- `geninput`/`genbuild` have no production callers in the inspected path; verify all references before removing them.
- The current service release path does not constitute execution of generated Go Miniapp code.

### 3.3 MCP and gateway

Reported findings:

- No MCP adapter exists in the repository; no MCP SDK dependency or server transport code exists.
- There are 29 canonical Miniapp Class A tools routed through `server/invoke.go`.
- Existing gateway dispatch uses durable command/outbox state, HMAC envelopes, and callback ingestion.
- The existing HMAC gateway is for gateway-owned harness/remote-agent execution. It must not be assumed to reach an arbitrary local MCP-connected coding-agent client.
- A retired/manual local B0/B1 bridge is not a substitute for an implemented local-agent dispatch path.

### 3.4 Secrets

Reported existing foundations:

- Metadata-only secret registry with no secret defaults and no secret CLI consumer.
- Strict loader and multi-source conflict rejection, `_FILE` support, dotenv parsing, and provenance.
- Secure file opening that rejects symlinks/non-regular files and requires owner-only permissions.
- Secret/DSN span redaction and a fresh `agentenv.Build` environment that rejects secret-shaped names/values.
- Existing `task ops:bootstrap`, `task dev:secrets-validate`, `task cred:doctor`, credential issue/rotate scripts, and `Taskfile.cred.yml` patterns.

Reported per-Miniapp gaps:

- Registry is currently Studio-singleton/hardcoded rather than generated from a per-app manifest.
- `wizard.Scaffold` does not yet emit the full per-Miniapp secret setup/doctor/sync experience.
- Doctor and environment-scope handling are Studio-oriented.
- Fly App secret sync exists only as a manual pattern; a Fly Sandbox injection path is not established.

### 3.5 Operational metadata

Reported Studio Neon state includes builds, turns, questions, commands, approvals, runs, deployments, orchestration journal/outbox/leases/dedup/freeze/budgets/unknowns, bridge lifecycle, poll cursors, receipts, grants, workload bindings, and broker credentials/leases.

Reported Miniapp PostgreSQL Kernel tables include audit events, idempotency claims/outcomes, effects/attempts/receipts, and cursors. Existing read APIs are primarily point-lookup APIs; bounded list/read models are incomplete.

No Studio-owned scheduler/cron table was identified. Scheduled triggering is external. Studio must not claim external scheduler health or success merely because a Miniapp tick executed.

### 3.6 Docs and prerequisites

- `plans/roadmap8.3.md` is the frozen architecture authority.
- `plans/roadmap_mcp.md` describes MCP as a thin interoperability interface over canonical APIs.
- `plans/mom_n_pop_primitives_plan_v2.md` defines the one-Miniapp Class A–D reference direction.
- `plans/adv_review_prompt67_clearance.md` reported CLEARED, with N1/M4 closed and N2 aligned.
- N3 is recorded in the user's project memory at `personal_project:miniapp-studio/go-plane-prereqs.md`; the repo-root `go-plane-prereqs.md` was not present in the reviewed state. N3 concerns `HasGoFiles` walk-error propagation and a symlink-loop regression test before enabling the Go plane. Place the record in the repo as WU-0; do not claim the source fix is implemented unless independently verified.
- `roadmap8.3_status.md` was reported stale relative to implementation. Reconcile it against source and the current clearance before treating its phase table as current truth.

---

## 4. Target interaction architecture: local-first MCP with pull dispatch

### 4.1 Two directions, one authority

**Agent → Studio:** context/state reads, skill discovery, work submission, progress, result/artifact submission, and follow-up messages through MCP tools.

**Studio → local agent:** durable work becomes claimable in canonical Studio build/command state. A local agent actively pulls/claims work through MCP. Studio does not attempt to initiate arbitrary JSON-RPC requests to an MCP client.

**Studio → gateway-owned remote agent:** retain the existing HMAC gateway/outbox/callback contract for builds explicitly owned by that gateway. Do not route local MCP agents through gateway-only assumptions.

### 4.2 Mandatory local-agent pull contract

Use the following logical MCP operations. Names may be adjusted to repository naming conventions, but semantics may not be weakened:

| Logical operation | Direction | Required behavior |
|---|---|---|
| `agent.claim_next` | Local agent → Studio | Atomically claim the next eligible local-agent build/command through the canonical Studio service. Returns no-work plus a bounded `retry_after_ms`, or a lease-bound assignment. |
| `agent.heartbeat` | Local agent → Studio | Renew the current assignment lease and return current cancellation/revocation/lifecycle signal. Must be fenced and idempotent. |
| `agent.report_progress` | Local agent → Studio | Append bounded, redacted, attributed progress evidence under the current lease. Progress does not advance approvals. |
| `agent.submit_result` | Local agent → Studio | Submit result metadata and artifact manifest through existing authenticated intake/verification paths. Reject stale lease generations, wrong build, mismatched digests, canceled work, and duplicate/conflicting result payloads. |
| `agent.ack_cancel` | Local agent → Studio | Acknowledge cooperative stop after the agent ceases work and its attempt workspace is quiescent. |
| `agent.assignment_status` | Local agent → Studio | Read current lifecycle, lease, and cancellation status for the authenticated assignment. |

These are adapter operations, not a second source of authority. They must call canonical service methods and existing transition/ingest logic. If a required canonical service method does not exist, add the smallest service-level method behind the same state boundary; do not write SQL in the MCP package.

### 4.3 Claim, lease, fencing, and workspace rules

1. Authenticated agent identity is derived from the local MCP credential and server-side registration. The caller may not submit or override its tenant, actor, or permission class.
2. Claim is a single-winner atomic transition over existing eligible build/command state. Reuse existing lease/outbox/build lifecycle machinery where it provides the invariant. Do not add a parallel queue.
3. A claim returns an opaque task-scoped lease capability plus a monotonically increasing fencing generation, lease expiry, build ID, and immutable assignment digest. Never reuse the claim token across builds.
4. Heartbeat renews only the current generation. An expired or superseded generation cannot report progress, submit artifacts, or advance state.
5. Each attempt uses an isolated local worktree/workspace keyed by build and generation. A stale agent must not be able to overwrite a newer attempt's files.
6. If agent A's lease expires and agent B claims a higher generation, A's later result is rejected. The accepted artifact must match B's current generation and assignment digest.
7. Polling uses a bounded backoff hint. The server returns `retry_after_ms`; clients use bounded exponential backoff with jitter and stop polling on user cancellation or credential revocation. Do not create an always-on daemon as part of this phase.
8. The configured local agent worker loop must be explicit: claim one assignment, execute one bounded task, heartbeat/report progress, submit result, then either stop or request the next task according to the configured worker mode. Do not depend on undocumented spontaneous server push or the model independently deciding to poll forever.
9. Cancellation is cooperative: Studio records `cancel_requested`; the next heartbeat/status response exposes it; the agent stops at the next safe boundary and acknowledges. If the process disappears, lease expiry fences it. Never claim a remote process was killed unless the selected harness proves that capability.
10. Agent result submission enters the existing authenticated intake/verifier. The MCP adapter never writes build state or artifact status directly.

### 4.4 End-to-end interaction sequence

```text
Human / Box / canonical request
  -> Studio accepts request and creates durable build/task state
  -> Local coding agent calls agent.claim_next (MCP pull)
  <- Studio returns one assignment + lease generation + immutable digest
  -> Agent creates isolated attempt worktree and executes bounded task
  -> Agent calls heartbeat / report_progress as required
  <- Studio returns current lease and cancel/revocation state
  -> Agent submits artifact manifest + result through agent.submit_result
  -> Studio verifies lease, digests, artifact policy, attribution, and admission
  -> Studio advances canonical lifecycle / requests human decision when required
  -> Human observes progress/result through conversation.stream / status reads
```

Gateway-owned remote builds continue through the existing gateway path and are not claimable through the local-agent tool. Local claims must filter by owner/mode so a local agent cannot steal a gateway-owned assignment.

### 4.5 MCP transport and real-client compatibility gate

Do not hard-code Streamable HTTP merely because it supports a server-side listener, and do not hard-code stdio merely because it is common for local clients.

Before WU-MCP1 implementation commits to a transport:

1. Inspect the MCP transports supported by the actual locally installed coding-agent client(s) available in the Owner's environment.
2. Build the smallest disposable protocol spike against the official Go MCP SDK and test the candidate transport with a real client.
3. Select the smallest transport set that works with the primary client. Add a second transport only if a second intended client demonstrably requires it.
4. Record exact tested client version, transport, command/configuration, authentication behavior, and a reproducible smoke test in `docs/local-mcp-clients.md`.
5. Keep tool handlers transport-independent so stdio and Streamable HTTP, if both needed, share one authorization and service path.

For loopback HTTP, bind only to loopback, validate `Origin`, reject remote origins, use authenticated per-user/per-agent credentials, and apply the MCP protocol's required session/stateless semantics. For stdio, keep credentials out of argv and logs; read them only through the secure configured environment/file mechanism. No remote OAuth work in this phase.

**Real-client acceptance is mandatory:** one locally installed third-party coding-agent client must complete a bidirectional task cycle. Protocol mocks alone are insufficient. A second client is desirable; if unavailable, pair one real-client test with protocol conformance and record the limitation rather than claiming universal compatibility.

### 4.6 MCP tools and resources

Expose a minimal set of read and scoped-write methods over canonical services.

**Read/context tools:**

- `build.packet`, `build.status`, `conversation.get`, `conversation.list`, `conversation.stream`, `spec.get`, `artifact.status`, `activity.list`.
- Bounded pagination, strict input decoding, tenant scoping, redacted outputs, stable cursors.
- Build status resources may compose build, turn, open questions, approvals, command state, and artifact verification summaries; they must not reveal credentials or hidden authorization material.

**Agent lifecycle tools:**

- `agent.claim_next`, `agent.heartbeat`, `agent.report_progress`, `agent.submit_result`, `agent.ack_cancel`, `agent.assignment_status` as specified above.
- `conversation.create`, `message.send`, `build.create`, and eligible `build.cancel` remain guarded by existing state machines and IdempotencyKey/payload-fingerprint rules.

**Skill discovery tools:**

- `skills.list` and `skills.get` expose only Studio-registered, approved skill metadata/content and digest/version. They are read-only and must not become arbitrary filesystem access. See §9.

**Never expose:** approval decision, merge, deployment authorization, arbitrary SQL, shell, arbitrary filesystem access, arbitrary Fly CLI, raw credential reads, or direct Neon operations.

### 4.7 Authentication and permission classes

- Resolve actor, tenant, agent/client identity, and permission class from the authenticated key/config at request time.
- Maintain separate read-only and scoped-write credential classes. Tool-level guards and key-level permission checks must agree; a read-only key cannot call writes even if the underlying tool exists.
- Keep credentials in owner-only secure files or protected environment injection. Never put bearer tokens in client config checked into Git.
- Writes require explicit per-tool capability mapping, current lease where applicable, idempotency key, payload fingerprint, and canonical service guard.
- `question.answer` and similar attribution-sensitive tools must not allow an agent to impersonate the human or self-answer a question that requires human input.

---

## 5. Complete Miniapp generation path

### 5.1 Separate spec generation from Go source generation

The current `generate.Generate` path produces a validated `miniappspec.json`; it does not generate runnable Go source. Do not describe that path as a complete Miniapp generator.

The intended lifecycle is:

1. **Intent → MiniappSpec:** retain the current declaration-only generation, strict validation, Studio provenance stamp, and content digest.
2. **Spec approval:** bind the spec digest and its declared operations/classes/placements into the approval record.
3. **Go source task:** Studio creates a bounded local-agent assignment containing the approved spec, pinned Go/template/runtime contract, allowed files/artifacts, test contract, and relevant trusted skill digests.
4. **Local coding agent implementation:** the local agent generates a Go Miniapp in its isolated attempt worktree. The MCP server does not expose arbitrary filesystem or shell tools; the local harness/workspace is the agent's execution boundary.
5. **Collection:** the harness returns a manifest of source files, `go.mod`, migrations, `miniapp.json`, and required documentation through the existing authenticated artifact collection path. Validate path, kind, size, digest, and manifest closure. Do not accept extra files outside the declared artifact contract.
6. **Admission and verification:** run formatting, `go vet`, build, tests, deterministic/import/transport/kernel/coverage checks, class-binding checks, and secret scanning. Reject mismatches.
7. **Approval:** bind the approved source digest, spec digest, module/runtime version, manifest digest, and skill digests into the review/approval tuple. Any change invalidates the approval and requires re-review.
8. **Execution/deployment:** local fixture test, optional Fly Sandbox execution, and production deployment are separately gated stages (§2.6).

### 5.2 Required generation outputs

At minimum, a generated Go Miniapp candidate has:

- A valid Go module and pinned dependency set consistent with the frozen runtime contract.
- `miniapp.json` containing the admitted Miniapp identity, version, class/operation manifest, runtime compatibility, and immutable spec/source references.
- Go source organized into business-domain modules and provider adapters in Miniapp userland.
- Miniapp-owned PostgreSQL migration artifacts only where needed; no connection to Studio Neon.
- Unit, integration, and fixture tests appropriate to its declared classes.
- Secret registry manifest and generated setup/doctor/Taskfile contract (§6).
- Reproducible artifact manifest/digests.

### 5.3 Generation guardrails

- The coding agent may write application code only in its isolated worktree and only within the assignment artifact contract.
- The coding agent receives no production Miniapp secrets, Studio database credentials, or unrestricted provider credentials.
- The agent cannot self-approve generated code, authorize merge, or deploy.
- Generated business logic must not import private Studio internals or reach into Studio Neon.
- A class declaration is not proof of runtime support; see §10.
- If the existing `geninput`/`genbuild` lane remains unreferenced after full call-graph verification, remove it in a separately authorized cleanup step and record why the local coding-agent generation phase supersedes it. Do not preserve two competing production code-generation paths.

---

## 6. Generated Miniapp secrets experience

### 6.1 Reuse the existing security model

Build on `secrets/`, `secretspan/`, `agentenv/`, `OpenSecure`/`ReadSecureFile`, registry validation, credential scripts, and Taskfile patterns. Do not add Vault/OpenBao or a new secret manager for this phase.

A generated Miniapp receives a per-app metadata manifest. The generator emits the app-specific registry, setup script, doctor, validation, planning, issue/rotate commands, and runtime secret mapping. Registry metadata can contain names, purpose, sensitivity, rotation, consumers, environments, and notes; secret values never appear in the manifest.

### 6.2 Interactive user setup

The generated user experience must support these exact logical commands (Taskfile aliases may follow the repository's namespacing convention):

```text
task <app>:setup
task <app>:doctor
task <app>:validate
task <app>:plan -- <env>
task <app>:fly-sync -- <fly-app>
task <app>:issue
task <app>:rotate
```

Required behavior:

- `setup`: require an interactive TTY, prompt with no echo for secret values, validate before persistence, write atomically with owner-only permissions, and never echo values.
- `doctor`: report names/status only (`ok`, `missing`, `conflict`, `failed`, `skipped`, `unknown`); task wrapper gates on status while the underlying diagnostic may preserve the existing non-failing report convention.
- `validate`: strict manifest/value parse, source conflict detection, required-variable checks, and Fly App mapping validation.
- `plan`: local-only display of variable names and target environment; never display values.
- `fly-sync`: explicitly targets a **Fly App/Machine deployment**, not a Fly Sandbox. Use the provider-supported secure input path; never interpolate secret values into shell text, logs, command output, Git, or MCP payloads.
- `issue`/`rotate`: reuse current token/credential issuance/rotation patterns and require explicit output destination controls; never print secrets by default.

The generator must test no-secret defaults, no `cli` consumer for secrets, `_FILE` handling, duplicate source refusal, no symlink following, atomic 0600 install, redaction, and no agent environment leakage.

### 6.3 Fly Sandbox distinction

Do not claim that `fly-sync` provisions Fly Sandbox credentials. The Sandbox-specific runtime credential mechanism is a separate capability check in WU-SBX (§13.10). Until verified, Sandbox runs use fake providers/no credentials. If no documented, secure, scoped Sandbox injection exists, do not pass secrets through an improvised file, command line, MCP tool, or agent environment; record Sandbox secret injection as unsupported/deferred.

---

## 7. Operational metadata and introspection

### 7.1 Scope and authority split

The first introspection experience is for local development and troubleshooting over registered, owner-authorized connections. It is not a new Studio monitoring plane for handed-off customer applications.

- Studio Neon queries report Studio build/task/approval/command/deployment lifecycle.
- Miniapp PostgreSQL queries report Miniapp-local K4/K5/K6/K8 operational evidence and migration state.
- Do not merge these views into one ambiguous data model.
- Post-handoff monitoring or SaaS operations remain a product-boundary change requiring an Owner amendment.

### 7.2 Allowlisted metadata contract

Use existing tables and point-lookup APIs where possible. Add only the smallest bounded list/read models needed for:

**Studio side:** build/turn/question status, command queue/lease state, approval decision status, orchestration journal/unknown/freeze/budget summaries, runs, deployments, and gateway lifecycle. Do not expose secret-bearing broker records.

**Miniapp side:** audit events, idempotency outcomes, effect states/attempts/receipts, batch cursor offset/status/report, tick execution status, and installed migration/schema versions from the known migration ledger. Do not permit arbitrary schema crawl or SQL.

**External scheduler side:** there is no Studio-owned scheduler/cron table in the reviewed inventory. Studio may report the last observed Class B tick execution only when a trigger event was delivered and recorded. It must report external schedule state as `unknown`/`not connected` unless an explicit, separately authorized scheduler telemetry integration is configured. Never infer “cron succeeded” from “tick completed.”

### 7.3 Example query responses

- “Is build X done?” → bounded `{status, turn, open_questions[], approvals[], command_state}`.
- “What failed in batch Y?” → `{cursor:{offset,status,version}, report:{total,completed,failed,errors[]}}`.
- “Did scheduled tick Z execute?” → `{trigger_observed, tick_status, last_observed_at, outcome, source}`; do not claim scheduler success if the scheduler source is unavailable.
- “Which migrations/schema versions are installed?” → `{database_identity, migration_versions[], latest_version, checked_at}` from the allowlisted migration ledger only.
- “Is effect Z decided?” → `{state, attempt, receipt_digest, reconciliation_status}`.
- “Anything quarantined?” → `{unknown:[{key,since,reason_code}]}` with secrets and sensitive payloads redacted.

### 7.4 Security and performance

- Registered connection only; explicit identity and environment for each request.
- Read-only database credential with only required view/function privileges. If security-definer functions are necessary, review their `search_path`, owner, argument validation, and tenant boundary.
- Keyset pagination, strict limits, query deadlines, bounded response sizes, no raw payload dumps.
- Redact with existing secret/DSN scrubbers and audit access.
- No K5–K8 duplication in Studio or MCP.
- Studio plan approval and Miniapp business approval remain distinct.

---

## 8. Class A–D generation and runtime guardrails

Execution class is assigned **per operation**, not per Miniapp. Risk, trust, and placement are independent axes and must remain independent in the schema, review, approval, and runtime.

| Class | Contract | Representative operation | Runtime owner |
|---|---|---|---|
| A | Synchronous bounded read/compute | Estimate calculation or CRM lookup | Admitted synchronous Miniapp handler |
| B | One-shot background/tick invocation | Voicemail poll or payment-status check | `minirun.Tick` + K1–K8 as applicable |
| C | Finite bounded batch with durable item progress | CSV import/contact batch | `minirun.RunBatch` + cursor/item claims |
| D | Durable multi-step workflow with waits/checkpoints | Owner approval wait → simulated payment → UNKNOWN reconciliation | WU-RTD, planning only; implementation separately authorized |

### 8.1 Declaration and binding requirements

- `CapabilityOp.ExecutionClass` must be present, validated, and included in `PermissionsOf`, the approval/digest tuple, the artifact/manifest contract, and the human review card.
- `placement` is independently bound into the approval tuple; do not infer it from class.
- Admission cross-checks MiniappSpec operation declarations against `miniapp.json`/generated manifest, generated Go registration, and the selected runtime entry point.
- A declared B/C/D operation must not silently execute through the Class A interpreter. The existing Studio interpreter path remains Class A-only until a matching runtime path is proven; refuse non-A operations there.
- For generated Go Miniapps, admission requires a corresponding B/C/D runtime registration and the matching Kernel runner.
- A behavior/class mismatch, missing runtime registration, missing required policy, or digest mismatch fails closed before approval/execution.
- Review card shows class, risk, trust, placement, and the exact effect/approval boundary.
- `Summarize` and admission must use equivalent recursive closure/manifest counting rules; fix count parity and test nested-file behavior.

### 8.2 Class A

- Synchronous read/compute.
- No durable workflow engine or effect journal for pure work.
- Effectful external mutation must still use the established effect contract and authorization.
- Fixture tests, admission checks, and digest-bound approval apply.

### 8.3 Class B

- One invocation represents one stable logical tick, with stable tenant/namespace/tick identity (e.g. scheduled fire identity).
- Lease and fencing prevent concurrent/stale completion; adoption after crash is single-winner.
- A mandatory positive `MaxDuration`/deadline bounds handler execution. `Await` is only duplicate-wait time; it is not an execution timeout. `Lease` is ownership duration, not a handler deadline.
- K3 is checked at tick entry and again at any required item/effect boundary. Attribution (`actor`) is not authorization.
- Handler cancellation/timeout stops further work. Durable cancellation is represented in the K6 outcome/state path; process-context cancellation alone is not durable cancellation.
- K7 retries are effect-level and typed. There is no hidden unbounded retry loop inside `Tick`. A completed/failed/canceled logical tick replays its terminal outcome; a later scheduled tick has a new stable tick identity. Manual retry must be a new authorized operation with idempotent effect keys and explicit UNKNOWN reconciliation where needed.
- External scheduler owns scheduling. The Miniapp owns execution and outcome evidence only.

### 8.4 Class C

- Batch input is finite and identified by stable batch key, item IDs, and digest.
- Refuse duplicate/empty item IDs, changed/reordered input on resume, oversized item count, and oversized aggregate payload before work begins.
- Require positive overall batch deadline and bounded per-item deadline. Process sequentially (`MaxConcurrency=1`) in v0 unless the existing implementation and tests prove a different value safe; do not add parallel item execution in this remediation.
- Cursor progress is durable and conditional. Never advance beyond an item whose required effect/receipt outcome is not durably established.
- Preserve per-item idempotency, partial success, and abort/resume semantics.
- K3 is checked at batch entry and before each next item/effect boundary. Revocation prevents new items/effects from starting. If an external effect was already in flight when cancellation/revocation occurred, preserve UNKNOWN/reconciliation semantics rather than claiming it was undone.
- Durable cancellation is distinct from `aborted`; cancellation preserves committed item results and prevents ordinary resume. A deliberately authorized new run must use a new batch identity or an explicit audited resume policy.

### 8.5 Class D

- Durable approval/wait/checkpoint/resume/cancel/reconcile is planned in §11 only.
- No implementation authorized here.

---

## 9. Agent skill model and discoverability

### 9.1 Skill contract

A skill is a small, versioned, one-task-per-agent instruction artifact. Minimum structure:

```text
SKILL.md
scripts/        # optional, narrowly scoped helpers
references/     # optional, bounded reference material
```

Frontmatter/metadata includes: name, version, purpose, inputs, outputs, required tools/permissions, risk/trust/placement axes, expected evidence, and acceptance criteria. Include source repository/commit, content digest, and trust/provenance metadata.

### 9.2 Composition

- Compose small skills through the existing Studio outer-loop task DAG; do not build a marketplace or a second orchestration engine.
- A skill may guide harness reasoning but never grants authority, mutates permissions, activates business policy, or substitutes for Kernel authorization.
- Bind skill digests into the task/approval tuple. A changed skill digest invalidates approval for work that depends on it.
- Skills have explicit inputs/outputs and permissions. Each agent invocation performs one bounded task and returns evidence.
- Parallelize only independent work units; use isolated worktrees and durable Studio task state.

### 9.3 Discoverability

Add read-only `skills.list` and `skills.get` MCP tools (or equivalent resources) over the Studio-registered skill catalog. The catalog is an allowlist, not a filesystem browser. Results expose metadata, version, digest, source/provenance, trust classification, and approved content only. No write/update/install-from-arbitrary-URL tool is included in this phase.

### 9.4 Example composition

A lead-to-payment example may compose voicemail monitor → CRM record → estimate calculation → owner approval checkpoint → simulated payment → accounting record → follow-up draft. Each step is a bounded skill invocation with frozen inputs, explicit permissions, evidence outputs, and human approval at the money boundary.

---

## 10. Class B/C remediation (WU-BC) and exhaustive coverage matrix

### 10.1 WU-BC scope

WU-BC is the only work unit that closes the Class B/C runtime/admission gaps. It must not be moved into WU-RTD. It reuses `minirun`, K1–K8, `pgstore`, admission, spec/manifest validation, and review rendering.

Required remediation:

1. K3 authorization at tick entry and batch entry, with rechecks before each next item/effect boundary.
2. Durable Class B tick cancellation and durable Class C batch cancellation with safe quiescence/fencing.
3. Explicit bounded handler execution for B and bounded overall/per-item execution for C.
4. Explicit class/behavior/runtime binding in Spec, manifest, permission contract, approval digest, admission, and review card.
5. Ensure the Class A interpreter refuses non-A operation execution; generated Go runtime registration must match each declared class.
6. Complete error/retry/cancel/revocation semantics and the adversarial tests below.
7. Verify database migrations, PG16/PG18 adapter tests, concurrency/race tests, and tenant isolation.

### 10.2 Recommended cancellation state transitions

**Class B tick:** add a conditional, fenced K6 cancellation transition using the existing idempotency/effect store contract. The implementation must represent at least `cancel_requested` and terminal `canceled` (or an equivalent provably safe two-phase stop). A cancellation cannot overwrite `completed`, `failed`, or `unknown` truth. A worker that loses ownership or sees cancellation must stop before starting another effect and must not complete with a stale generation.

**Class C batch:** extend the durable cursor lifecycle with `cancel_requested` and terminal `canceled`, preserving `running`, `completed`, and `aborted`. `aborted` continues to mean the existing OnErrorAbort behavior and remains resumable according to the current contract. Cancellation preserves completed and failed item evidence, prevents new items from starting, waits for an in-flight item to quiesce or become UNKNOWN/reconciliation-required, then marks the cursor canceled. A canceled batch is terminal for the same batch identity.

The exact migration must be derived from the actual current CHECK constraints and migration conventions. Do not hand-edit an existing migration that has shipped; add a forward migration and down-stack convergence test.

### 10.3 Timeout and boundedness contract

**Class B:** require positive `TickPolicy.MaxDuration`; create a deadline-bound handler context from the earlier of caller deadline and policy deadline. `Await` only controls duplicate wait; `Lease` controls ownership and renewal. Test that a non-cooperative/slow handler cannot complete after its deadline or fencing loss. If cancellation cannot stop a provider request already transmitted, record the effect outcome as UNKNOWN and require reconciliation; do not falsely record a clean cancellation.

**Class C:** require positive `BatchPolicy.MaxDuration`, `ItemTimeout`, `MaxItems`, and a bounded aggregate input/payload limit. Use sequential item processing (`MaxConcurrency=1`) for v0. An overall deadline stops new items; a per-item deadline terminates the current attempt under the explicit error policy. Timed-out work must preserve the same durable item/effect/fencing rules as any other failure. Do not add a scheduler or unbounded streaming mode.

### 10.4 Retry contract

- K7 is the retry/backoff policy primitive; it remains pure and bounded.
- Class B does not add an implicit retry loop to `Tick`. Effect-level provider retries occur through the existing typed `DoRetry`/effect contract. A whole-tick redrive after an undecided crash uses the same identity and fencing. A new scheduled occurrence uses a new stable tick identity.
- Class C retries are item-scoped. A batch redrive replays committed items, adopts eligible undecided item claims after lease expiry, and resumes from the durable cursor. `OnErrorAbort` leaves the failed item resumable according to the existing contract; `OnErrorContinue` records the item failure and continues. Neither policy may silently re-run a confirmed effect.
- Keyless irreversible effects remain UNKNOWN/quarantined and never silently repeat.
- Retry exhaustion, permanent failure, and timeout must be explicitly represented in status/report evidence.

### 10.5 Exhaustive B/C coverage matrix

Statuses: **complete** = source and specific regression tests prove the invariant; **partial** = implementation exists but the exact required scenario or a required layer lacks proof; **missing** = capability is absent; **not applicable** = requirement does not apply to the specified path, with rationale. Before changing status to complete, re-open and run the relevant test.

| Class / layer / requirement | Existing implementation/evidence reported by Prompt68 | Required proof / status at plan time | Work unit |
|---|---|---|---|
| B — claim, lease, fencing, single winner | `minirun/tick.go`, `lease.go`, K6 `Claim/Renew/Adopt`; reported tests: `CheckFencedLeases` (live refusal/16-way single winner), `TestAdoptSQLUsesDBTime`, `TestTickClosedPool` | **Partial pending rerun/source confirmation.** Prove overlap, lease expiry, single winner, stale completion refusal, store outage fail-closed on Memory and PG16/PG18. | WU-BC verification |
| B — bounded handler execution | `TickPolicy{Await,Lease}`; reported `CheckTickRedrive` covers bounded duplicate wait, not handler deadline | **Missing.** Require positive `MaxDuration`, deadline context, timeout test, no completion/effect after deadline/fence loss. | WU-BC |
| B — duplicate invocation and replay | `awaitOrAdopt`, result replay; reported `CheckTick`, `CheckTickRedrive` | **Partial pending explicit duplicate/overlap mapping.** Prove duplicate returns decided result and never duplicates committed business effect. | WU-BC verification |
| B — crash/restart and adoption | `awaitOrAdopt`, `tick.adopted` audit, reported `CheckTickRedrive` (crash/adopt generation and renewal stand-down) | **Partial pending PG/race confirmation.** Prove crash before outcome, lease expiry adoption, renewal stand-down, stale worker zero-write. | WU-BC verification |
| B — retryable/permanent failure and retry exhaustion | K7 runner, `OutcomeForClass`, effect-level `DoRetry`; reported `CheckRetry` and `CheckDoEffect` | **Partial.** Prove retry/backoff/deadline/Retry-After as applicable, permanent failure, exhaustion, UNKNOWN handling; document no hidden tick retry loop. | WU-BC |
| B — timeout/cancellation | no explicit max handler duration or durable tick cancel reported | **Missing.** Test deadline, caller cancel, durable cancel request, worker quiescence, no stale completion, in-flight effect UNKNOWN semantics. | WU-BC |
| B — K3 at tick entry | K3 is checked inside effect path, not tick entry | **Missing.** Test revoked/unauthorized tick refused before claim/work/resource allocation. | WU-BC |
| B — K3 before effect/revocation | `DoEffect` authorization lifecycle tests reported (`CheckAuthorizedLifecycle`, denial journals nothing) | **Partial.** Add explicit revocation-before-effect test and prove no new effect begins after revocation is observed. | WU-BC |
| B — rerun without duplicate business effect | K5/K6 idempotency and `DoEffect` paths | **Partial.** Prove repeated same tick and new authorized retry cannot duplicate confirmed effect; UNKNOWN is reconciled. | WU-BC |
| B — tenant isolation | K6 composite keys, `Join`, provider key composition; reported isolation probes/joined-key cross-tenant tests | **Partial pending explicit isolation tests across tick/claim/cancel/read APIs.** | WU-BC verification |
| B — status/audit/evidence | `tick.*` audit events; reported `CheckEvidenceFailure` tick cases and `CheckSuccessReadbacks` | **Partial pending timeout/cancel/revoke event coverage and no-silent-evidence tests.** | WU-BC |
| C — batch and item identity | `itemsDigest`, stable IDs, `Join`; reported `CheckBatchKeyIsolation` alias-group tests | **Partial pending duplicate submission, delimiter/collision, and digest mismatch tests.** | WU-BC verification |
| C — bounded count/bytes/time/concurrency | `MaxItems` and positive lease; reported `CheckBatch` bound-refusal case | **Partial.** Add aggregate payload limit, positive overall and per-item deadline, explicit sequential `MaxConcurrency=1`, oversize and timeout refusals. | WU-BC |
| C — cursor integrity and resume | Versioned cursor/digest; reported `CheckCursor` and `CheckBatchRedrive` (reorder/substitution/digest refusal, abort/resume) | **Partial pending crash-mid-chunk and PG verification.** Prove no skipping, reordering, cursor rollback, or advancement beyond durable outcomes. | WU-BC verification |
| C — partial success/error policy | `OnErrorAbort`, `OnErrorContinue`, `BatchReport`; reported `CheckBatch` continue-partial and report-coherence cases | **Partial pending selective retry and failure-report persistence tests.** Prove successful items remain complete; only eligible items retry. | WU-BC verification |
| C — per-item idempotency | `acquireItem`, `runItem`, K5/K6/K8 integration; reported `CheckBatchRedrive` concurrency/adoption and keyless-UNKNOWN cases | **Partial pending duplicate batch/item delivery and provider-effect proof.** | WU-BC verification |
| C — crash/restart/concurrency/fencing | claim/adopt and versioned cursor patterns | **Partial.** Prove simultaneous drivers, worker crash during item, stale generation, driver conflict, restart/resume on PG16/PG18 and `-race`. | WU-BC verification |
| C — effect/receipt/cursor ordering | `DoEffect`, receipt stores, cursor-after-item flow; reported keyless-redrive zero-provider-recall test | **Partial pending explicit assertion that cursor cannot advance past unconfirmed effect/receipt.** | WU-BC verification |
| C — cancellation | no durable cancel API/status reported; context cancel only stops invocation | **Missing.** Add `cancel_requested`/`canceled`, preserve partial report, stop new items, settle in-flight effect/UNKNOWN, reject ordinary resume after canceled. | WU-BC |
| C — K3 at batch entry and item boundaries | no batch-entry K3 reported | **Missing.** Test no claim/start if unauthorized; revoke between items prevents next item/effect. | WU-BC |
| C — duplicate batch submission | not separately mapped in original matrix | **Partial/missing until proven.** Same batch key/input must converge/replay; changed input must refuse; conflicting concurrent submit must not duplicate work. | WU-BC |
| C — tenant isolation | composite keys and cursor key reportedly tenant-scoped | **Partial pending cross-tenant cursor, cancellation, and report probes.** | WU-BC verification |
| C — status/report/audit | batch/item audits, `BatchReport`, dry-run cursor view; reported `CheckEvidenceFailure` batch-item cases | **Partial.** Include cancellation, timeout, revocation, retry exhaustion, and per-item failure evidence. | WU-BC |
| B/C — persistence/migration/adapters | migrations 000001–000006; PG16/PG18 tasks reported | **Partial until re-run.** Verify forward migration, down-stack convergence, CHECK states, tenant constraints, PG16 and PG18 adapter behavior. | WU-BC |
| B/C — admission/class behavior | `ExecutionClass` validated but not consistently consumed by runtime | **Missing.** Cross-check spec/manifest/Go registration/runtime; reject mismatch and non-A interpreter execution. | WU-BC |
| B/C — approval and review binding | class/placement absent from `PermissionsOf`/review card per audit | **Missing.** Bind class and placement into approval digest and show them to human reviewer. | WU-BC |
| B/C — generated-app demonstration | no generated Go Miniapp exists in the reported tree | **Missing.** After WU-GEN + WU-BC, Mom-n-Pop exercises one real fixture-backed B tick and one bounded C batch. | WU-MNP |
| Pure B/C operation — K5/K6/K8 use | Kernel effects are required only for external effects | **Not applicable when the operation is provably pure/read-only and has no external mutation.** Keep tests proving no unnecessary effect journal is introduced. | WU-BC verification |

**Current verdict remains: B/C NEED REMEDIATION.** Do not mark rows complete merely because earlier conformance reports were green. The verdict may change only when all applicable rows are source-verified and required tests pass on Memory, PG16, PG18, and race-enabled runs.

---

## 11. WU-RTD — Class D durable runtime (planning only)

### 11.1 Scope

Class D is a durable multi-step workflow with wait/checkpoint/resume/cancel/reconcile behavior. WU-RTD planning may be refined in parallel with independent work, but implementation is not authorized in this plan.

### 11.2 Design direction

- PostgreSQL-native, Miniapp-owned persistence over the canonical `kernel/pgstore` adapter.
- Reuse K1–K8, especially K3 authorization, K5 effect journal, K6 idempotency, K7 bounded retry, and K8 receipts.
- A minimal internal wait/checkpoint state machine with durable due time, version/fencing, state transitions, and bounded claim-due runner.
- Reuse the single-winner adoption/fencing patterns already proven in `minirun/batch.go`; do not duplicate B/C behavior or create a second orchestration runtime.
- No DBOS, no second adapter, no new public Kernel primitive, no scheduler product. An external trigger may invoke due work; Studio does not become a business-workflow scheduler.
- Waiting for human business approval is Miniapp userland state and authority. Studio's build approval must not satisfy it.

### 11.3 Acceptance scenario

Lead arrives → estimate computed → proposal persisted → Miniapp owner-approval checkpoint waits → approval resumes the operation → simulated payment effect executes through `DoEffect` → UNKNOWN/quarantine path is exercised → reconciliation resolves → immutable receipts and audit evidence complete.

Use fixture/fake providers only. No live payment, accounting, email, or customer communication.

### 11.4 Required recovery tests

- Crash during wait; restart and resume.
- Lease expiry and single-winner adoption.
- Renewal failure/stand-down causes zero further provider calls.
- Version/fence stale-writer attempt produces zero writes.
- Duplicate approval delivery is idempotent and does not resume twice.
- Authorization revocation before resume prevents subsequent work/effects.
- Cancel-vs-fire and cancel-vs-resume races are single-winner.
- UNKNOWN payment outcome requires explicit reconciliation; no silent re-fire.
- Memory and PG16/PG18 conformance plus `-race`.

### 11.5 Dependency and authorization gate

- WU-RTD **design/planning** may proceed in parallel with WU-BC.
- WU-RTD **implementation** depends on: (a) source-level verification that WU-KEFFECT and WU-RTB/C are complete at the target commit; (b) WU-BC verdict B/C COMPLETE; (c) this WU-RTD design remaining within the frozen Kernel boundary; and (d) separate explicit Owner authorization.
- Do not infer “done per status” from `roadmap8.3_status.md`; verify source and tests.
- The Mom-n-Pop all-four-class demonstration cannot be marked complete until the separately authorized WU-RTD implementation is complete. Before that, demonstrate A/B/C and label D as planned/not implemented.

---

## 12. Minimal Mom-n-Pop reference Miniapp

Build one Miniapp with internal modules and one Miniapp-owned PostgreSQL/effect boundary. Do not port 16 separate deployables or all 16 reference skills.

### 12.1 Required representative operations

- **A:** estimate calculation (optionally a fixture-backed CRM lookup).
- **B:** one voicemail-poll tick or payment-status poll, deduplicated and fixture-backed.
- **C:** bounded CSV import with stable row IDs, resumable cursor, partial-failure report, and fake/local data.
- **D:** owner-approval wait plus simulated payment/UNKNOWN reconciliation, only after WU-RTD implementation is separately authorized.

### 12.2 Explicitly not ported

- Remaining reference skills' full behavior.
- Sixteen separate Miniapps/deployables or an inter-Miniapp framework.
- Live Stripe, QuickBooks, Outlook, Mailchimp, Graph, Grasshopper, or other provider credentials/transactions/customer communication.
- Standing-policy engine, DBOS, ninth primitive, second database adapter, generic workflow engine, scheduler, provider framework, or marketplace.
- Real Box/Slack/GitHub/Fly integration beyond the authorized platform integration work units.

### 12.3 Purpose

The example demonstrates reusable platform capabilities—class declaration, authorization, durable execution, retry, cursor, effect evidence, secret setup, introspection, skill composition—not Mom-n-Pop-specific features built into Studio.

---

## 13. Dependency-ordered work units

Every unit below is implementation-planning only. Each requires separate Owner authorization before code changes. A work unit must stop and report if its source re-verification invalidates its assumptions.

### WU-0 — Records and baseline truth

**Purpose:** Place the N3 prerequisite record in the repository and reconcile the stale status/documentation and unused generation-lane decision.

**Files:** repo-root `go-plane-prereqs.md`; a short decision record for the `geninput`/`genbuild` lane; update the stale roadmap status only if source truth has been reconciled and the update is in scope.

**Steps:**
1. Verify the exact memory-record text and copy it without altering the technical requirement.
2. Verify `HasGoFiles` implementation and all call sites; record that the symlink-loop/error-propagation regression test remains a prerequisite until implemented and tested.
3. Search all production references to `geninput`/`genbuild`; confirm zero production callers before recommending removal.
4. Record D4: remove the dead production lane after reference proof; the approved MiniappSpec→local-agent Go generation workflow in WU-GEN is the single planned source-generation path.
5. Reconcile `roadmap8.3_status.md` against current code and completed work units; never rewrite history or mark unverified work complete.

**Dependencies:** none.  
**Acceptance:** N3 note exists at the repo path; generation-lane disposition is recorded with reference evidence; stale status claims are corrected only where verified.  
**T1/T2/T3:** T1 documentation/reference audit; T2 N/A; T3 N/A (no external boundary).  
**Rollback:** revert only the documentation changes in this unit.

### WU-MCP0 — MCP ADR and transport compatibility spike

**Purpose:** Make the MCP boundary and real-client transport decision explicit before building handlers.

**Deliverables:** `docs/adr/` MCP boundary ADR; `docs/local-mcp-clients.md`; a minimal disposable Go SDK transport spike/tests.

**Steps:**
1. Record MCP as an adapter over canonical services, with no authority duplication.
2. Probe real client(s) and choose the smallest transport set actually supported.
3. Document loopback/origin/auth requirements for HTTP or credential/process requirements for stdio.
4. Define read-only vs scoped-write key classes and client configuration examples for the tested client(s).
5. Record non-supported clients/transports rather than claiming universal support.

**Dependencies:** none.  
**Acceptance:** ADR approved; at least one actual local coding-agent client connects successfully to the disposable server; exact setup/removal instructions are documented; no credentials in config/Git/logs.  
**T1:** protocol/handler contract tests. **T2:** N/A for the spike unless a disposable DB is required. **T3:** real client connection required.  
**Rollback:** remove spike server/config and retain ADR/evidence.

### WU-MCP1 — Read-only MCP adapter and skill discovery

**Purpose:** Ship the safe read-only MCP surface over canonical Studio services.

**Files:** new `mcp/` adapter package and server registration; read handlers/resources; `skills.list`/`skills.get`; Taskfile tests/serve targets.

**Steps:**
1. Implement strict input decoding, bounded outputs, keyset pagination, and secret redaction.
2. Delegate every read to canonical service/read-model methods; no direct Neon SQL in MCP handlers.
3. Enforce authenticated actor/tenant/client and read-only key class.
4. Add build/status/conversation/spec/artifact/activity reads and skill-catalog reads.
5. Test tenant isolation, unauthenticated refusal, forbidden field redaction, bounds, and stable cursors.

**Dependencies:** WU-MCP0.  
**Acceptance:** every read delegates to canonical services; no raw SQL/FS/shell tools; read-only key cannot mutate; tests and real-client context query pass.  
**T1:** handler/auth/unit tests with `-race`. **T2:** disposable PostgreSQL read-model tests where needed. **T3:** actual selected client invokes reads.  
**Rollback:** disable/remove MCP read routes; preserve canonical services.

### WU-MCP2 — Scoped writes and local-agent pull dispatch

**Purpose:** Complete bidirectional local-agent task execution without relying on server-initiated MCP push or gateway-only dispatch.

**Files:** MCP write/agent handlers; minimal canonical service/claim methods if absent; state transition tests; local worker skill/loop contract; result-intake wiring.

**Steps:**
1. Map every write tool to an existing canonical transition/service and explicit permission class.
2. Implement `agent.claim_next`, `agent.heartbeat`, `agent.report_progress`, `agent.submit_result`, `agent.ack_cancel`, and `agent.assignment_status` as specified in §4.
3. Reuse existing build/command rows and lease/outbox mechanisms. Add only the minimum lease/fencing fields or transition if the canonical state lacks safe local claims; never add a parallel task queue.
4. Separate local-agent assignments from gateway-owned remote builds.
5. Use generation-fenced isolated attempt workspaces; reject stale/late results and conflicting duplicate submissions.
6. Wire result/artifact submission through authenticated ingest/verification; retain HMAC callback path for gateway-owned work.
7. Implement bounded pull/backoff and explicit worker loop. No unsolicited server-to-client JSON-RPC, no unbounded polling daemon.
8. Preserve human-only approval/merge/deploy and question-attribution boundaries.
9. Add client setup docs with exact tested command/config and a real-agent round trip.

**Dependencies:** WU-MCP0 and WU-MCP1.  
**Acceptance:** a real local coding agent claims a Studio-created task, receives immutable context, reports progress, honors cancellation, submits a valid artifact/result, and Studio verifies and advances its durable lifecycle. Duplicate delivery, crash/lease-expiry, stale generation, and unauthorized mutation are rejected or safely redriven.  
**T1:** state/auth/idempotency/fencing unit tests. **T2:** disposable Neon-compatible integration tests. **T3:** real coding-agent client end-to-end task cycle required.  
**Rollback:** disable write/claim handlers; leave canonical Studio state intact; no destructive deletion of task history.

### WU-GEN — Local coding-agent Go Miniapp generation pipeline

**Purpose:** Turn the approved MiniappSpec into a real runnable Go Miniapp through the local coding-agent task path.

**Files:** generation phase contract, task templates/skills, artifact manifest/collector integration, admission wiring, generated-app fixture tests, `miniapp.json` schema/validator if missing.

**Steps:**
1. Keep `generate.Generate` as intent→MiniappSpec only.
2. Create a separate source-generation assignment bound to spec digest, template/runtime versions, class manifest, and trusted skill digests.
3. Let the local coding agent generate Go source in an isolated worktree; no secrets or privileged environment.
4. Collect exact declared artifacts (`go.mod`, Go source, migrations if any, `miniapp.json`, tests, docs) through the authenticated artifact contract.
5. Validate paths/kinds/sizes/digests; run gofmt, vet, build, tests, admission, import/transport/secret checks.
6. Reject unregistered classes, class mismatches, undeclared files, or digest drift.
7. Bind source/spec/manifest/skill digests into the review/approval tuple.

**Dependencies:** WU-MCP2; existing spec/admission contracts. WU-BC is required before the generated app can be accepted as demonstrating B/C.  
**Acceptance:** a fresh MiniappSpec can be converted by a real local coding agent into a valid Go Miniapp artifact, collected and admitted reproducibly; no secrets enter the agent environment; source/spec digests are approval-bound.  
**T1:** generation contract/admission tests. **T2:** generated app build/tests against disposable local DB where needed. **T3:** real local agent generates and submits a fixture-backed app.  
**Rollback:** disable source-generation phase while retaining declaration-only spec generation.

### WU-SEC — Per-Miniapp secrets scaffold

**Purpose:** Generate secure, interactive, first-class secrets setup for each Miniapp.

**Files:** manifest schema, per-app registry constructor, setup/doctor/validate/plan/fly-sync/issue/rotate emitters, wizard scaffold integration, generated-app secret tests.

**Steps:**
1. Parameterize existing registry/agentenv/doctor logic from a validated per-app manifest.
2. Generate no-echo TTY setup, strict validation, atomic owner-only storage, doctor, plan, and rotation tasks.
3. Keep secrets out of code, Git, build artifacts, agent env, logs, MCP, and PRs.
4. Implement `fly-sync` only for the verified Fly App/Machine secret mechanism; do not label it Sandbox injection.
5. Test `_FILE`, conflicts, no defaults, no CLI secret consumer, symlink refusal, 0600, redaction, and fresh-agent environment.

**Dependencies:** WU-0 source/manifest contract; WU-GEN only for generated-app acceptance. **Not dependent on D4/genbuild**, because the insertion point is the live `wizard.Scaffold` path.  
**Acceptance:** fresh generated app completes setup→doctor→validate→plan→dry fly-sync with fixture values and zero secret leakage.  
**T1:** parser/registry/security tests. **T2:** N/A unless a disposable local app database is needed. **T3:** clean temporary workspace interactive setup test; live Fly App mutation is not part of acceptance.  
**Rollback:** remove generated scaffold integration; preserve existing Studio secrets infrastructure.

### WU-INT — Bounded operations introspection

**Purpose:** Expose useful read-only Studio and Miniapp operational status without creating post-handoff Studio monitoring.

**Files:** allowlisted view/read models on the correct database sides, least-privilege read-only credential contract, MCP read handlers, tests/docs.

**Steps:**
1. Inventory exact migration/status tables at implementation time.
2. Add bounded list APIs over existing point lookups where required.
3. Add allowlisted migration-version reads and clear external-scheduler status semantics.
4. Add example responses in §7 and redaction/audit coverage.
5. Keep Studio Neon and Miniapp PostgreSQL queries separate.

**Dependencies:** WU-MCP1.  
**Acceptance:** example queries return contracted shapes with bounds, tenant isolation, redaction, read-only grants, and audited access; no arbitrary SQL. External cron status returns unknown unless external scheduler telemetry is explicitly connected.  
**T1:** view/handler/security tests. **T2:** read-only PG16/PG18 tests for Miniapp metadata and the supported Studio test DB. **T3:** actual selected MCP client queries a local registered test Miniapp.  
**Rollback:** revoke read grants/disable introspection routes.

### WU-SKL — Skill format, composition, and example workflow

**Purpose:** Make small trusted skills composable and discoverable without building a marketplace.

**Files:** skill schema/docs, example skills, digest/provenance validator, one multi-skill DAG example, worker-loop skill.

**Steps:**
1. Define metadata/input/output/permission/evidence/acceptance format.
2. Validate frontmatter and record source/commit/content digests for the referenced Mom-n-Pop skills.
3. Define safe DAG composition through Studio task state and isolated agent tasks.
4. Implement the local worker loop instructions that call MCP claim/heartbeat/result tools; no always-on service is implied.
5. Add approved-catalog discovery through WU-MCP1 `skills.list/get`.

**Dependencies:** WU-MCP1; WU-MCP2 for the worker-loop execution example.  
**Acceptance:** one example multi-skill flow is discoverable, version/digest pinned, bounded, and each step has explicit permissions and evidence; no skill can authorize itself.  
**T1:** schema/digest/permission tests. **T2:** N/A. **T3:** real selected client retrieves a skill and performs one bounded fixture-backed skill task.  
**Rollback:** remove new catalog entries/docs without changing Studio authority.

### WU-BC — Class B/C safety and completeness remediation

**Purpose:** Close all missing/partial B/C invariants from §10; no Class D work is included.

**Files:** `kernel/minirun/`, K6 store interfaces and `kernel/pgstore`, new forward migrations, kernel conformance tests, spec/manifest/admission/permission/review code, generated Go runtime registration, Taskfile gates.

**Steps:**
1. Re-verify every matrix row against actual code and tests.
2. Implement K3 entry gates and required revocation rechecks.
3. Implement durable tick cancellation and batch `cancel_requested`/`canceled` semantics, with fenced quiescence.
4. Add B tick and C batch deadlines/input bounds; keep C concurrency sequential at 1.
5. Enforce spec/manifest/runtime/permission/approval class binding; refuse non-A interpreter execution.
6. Complete class-specific error, retry, timeout, cancellation, revocation, replay, and status evidence.
7. Add adversarial regression tests and forward migration(s), preserving already-shipped migration files.
8. Run Memory + PG16 + PG18 + `-race`; report all skipped tests and reasons.

**Dependencies:** none for Kernel-level fixes; source/manifest changes may coordinate with WU-GEN. The final B/C generated-app demonstration depends on WU-GEN.  
**Acceptance:** every applicable §10 matrix row is complete; no B/C safety gap is moved into WU-RTD; B/C fixture operations work in generated Miniapp; B/C verdict flips only with source/test evidence.  
**T1:** Memory conformance/unit/admission with `-race`. **T2:** PG16 and PG18 migrations/adapter tests. **T3:** fixture-backed generated Miniapp B tick and C batch invoked through the real local development path; no live provider transactions.  
**Rollback:** per-change rollback only; database schema changes require forward-safe rollback plan and no destructive data loss.

### WU-MNP — Mom-n-Pop integration demonstrator

**Purpose:** Demonstrate A/B/C and, when authorized, D in one reference Miniapp.

**Files:** `miniapps/mom_n_pop/` generated Go Miniapp, fake providers/fixtures, tests, README/runbook, skill examples.

**Dependencies:** WU-GEN + WU-BC + WU-SEC + WU-INT + WU-SKL; Class D portion additionally requires WU-RTD implementation and its separate authorization.  
**Acceptance before Class D:** A estimate, B one-shot tick, and C bounded resumable batch work with fixtures; secrets are entered through generated setup; operational queries show state. Mark D as planned/not implemented.  
**Acceptance after Class D authorization:** complete the approval-wait/UNKNOWN-reconciliation flow in §11.  
**T1/T2/T3:** unit + disposable PG16/PG18 as applicable; T3 uses the real local agent for generation and local fixture execution. No real customer data/provider actions.  
**Rollback:** remove only the example app; do not alter platform primitives.

### WU-RTD — Class D runtime design (planning only)

**Purpose:** Finalize §11 design, dependencies, migrations, and test plan.  
**Dependencies:** verify WU-KEFFECT and WU-RTB/C in source; WU-BC completion is required before code implementation, not before planning.  
**Acceptance:** design is internally consistent with K1–K8, no ninth primitive/second adapter/DBOS, recovery tests include duplicate approval and revocation, and implementation remains unstarted pending separate Owner authorization.  
**T1/T2/T3:** design review only; implementation test tiers are specified in §15.  
**Rollback:** revise plan only; no code/migration exists in this unit.

### WU-SBX — Optional generated-Miniapp Fly Sandbox execution

**Purpose:** Prove and, if supported, implement disposable execution of an admitted generated Miniapp in Fly Sandbox. This is **not** OpenCode/coding-agent execution in Fly Sandbox.

**Prerequisites:** WU-GEN admission and digest contract; explicit Sandbox API/capability verification; separate Owner authorization for this unit.

**Steps:**
1. Verify the actual Fly Sandbox API/SDK supports ephemeral execution, resource limits, filesystem/workspace isolation, network policy, log/evidence retrieval, teardown, and a secure scoped secret mechanism if secrets are required.
2. Bind execution to the exact approved source/spec/manifest digests. Refuse drift.
3. Run only after admission, required tests, and human approval.
4. Default to no secrets and fake providers. If secure Sandbox secret injection cannot be demonstrated from a supported provider interface, keep secret-requiring Sandbox execution disabled.
5. Capture bounded execution result/evidence and destroy the Sandbox/workspace; never treat Sandbox success as production deployment approval.
6. Do not use Fly App secrets as a substitute for Sandbox secret injection.

**Acceptance:** documented provider capability proof plus a disposable fixture-only generated Miniapp run with source digest binding, resource/network scope, evidence capture, and teardown. If the provider cannot meet the contract, report unsupported/deferred; do not improvise a credential channel.  
**T1:** policy/binding tests. **T2:** N/A unless the app requires a disposable Miniapp PG. **T3:** real ephemeral Fly Sandbox run required for claiming support.  
**Rollback:** disable Sandbox execution; local testing and production release remain separate.

---

## 14. Milestones and completion gates

| Milestone | Work units | Required evidence / gate |
|---|---|---|
| M0 — Baseline truth | WU-0 | N3 repo record, live-source verification, dead-lane disposition, status doc reconciled only where proven. |
| M1 — MCP boundary and client transport | WU-MCP0 | MCP ADR; actual local client connects; exact client config/runbook. |
| M2 — Read-only MCP | WU-MCP1 | Authenticated context/status/skill reads; read-only key cannot mutate; redaction/pagination/tenant tests. |
| M3 — Bidirectional local-agent loop | WU-MCP2 | Real agent claims a task, reports progress, observes cancel, submits result; lease/fencing/idempotency/recovery evidence. |
| M4 — Real Go Miniapp generation | WU-GEN | Real local agent generates a Go Miniapp from an approved spec; artifact collection, admission, tests, and digest-bound approval pass. |
| M5 — B/C complete | WU-BC | Every applicable §10 row complete on Memory, PG16, PG18 and race; B/C verdict is evidence-derived. This gate must precede Class D implementation. |
| M6 — Secrets and operations | WU-SEC, WU-INT | Generated setup/doctor/validate/plan/dry Fly App sync; bounded Studio/Miniapp introspection; no secret leak. |
| M7 — Skills and A/B/C reference app | WU-SKL, WU-MNP | Skill catalog discoverable; one Miniapp demonstrates A/B/C with fixtures. D clearly labeled planned until authorized. |
| M8 — Class D | WU-RTD | Design complete now; implementation only after M5 and separate Owner authorization. All-four-class demo only after implementation. |
| M9 — Optional Sandbox | WU-SBX | Actual disposable Fly Sandbox execution, source-bound and evidenced; otherwise explicitly unsupported/deferred. |

M6/M7 work can proceed in parallel where dependencies permit. M5 must be complete before WU-RTD code begins. WU-RTD planning may proceed while M5 is in progress.

---

## 15. Test tiers and evidence requirements

The earlier plan referred to T1/T2/T3 but had no T3 definition and a dangling D6 reference. This section replaces that ambiguity. There is no Owner decision D6; these tiers are normative for every work unit.

### T1 — Unit, contract, and in-memory conformance

- Fast unit and contract tests.
- Memory-store/kernel conformance.
- `go test -race` for concurrency-sensitive paths.
- Strict schema, manifest, admission, redaction, auth, and failure-path tests.

### T2 — Disposable database/integration proof

- Disposable PostgreSQL only; use existing project harness and supported matrix.
- Kernel adapter tests on PG16 and PG18.
- Forward migration and down-stack convergence tests.
- Tenant isolation, lease/fencing, cancellation, cursor, receipt, and read-only grant tests.
- Never use a shared/live database for routine tests.

### T3 — Real external-boundary proof

T3 is required when a work unit crosses an external client/provider/sandbox boundary:

- MCP: actual locally installed coding-agent client talks to the running Studio MCP server and completes a task cycle.
- Go code generation: real local agent produces and submits an artifact through the real harness path.
- Secret UX: clean temporary workspace interactive setup; no live secret sync required.
- Introspection: actual MCP client queries a registered local test Miniapp.
- Fly Sandbox: actual disposable Sandbox run required to claim Sandbox support.

If there is no external boundary for a work unit, mark T3 **N/A with a reason**. Never say “T3 dropped” without recording why. No live payments, customer communication, real third-party business transactions, or production credentials in T3.

### Evidence bundle per work unit

Every completion report includes:

- Target commit SHA and dirty-worktree summary.
- Exact files changed and work-unit mapping.
- Commands executed and exit statuses.
- Test counts: passed/failed/skipped, with every skip explained.
- T1/T2/T3 result or explicit N/A reason.
- Migration and database-version evidence where applicable.
- Relevant adversarial regression tests and the invariant each proves.
- Security/redaction scan evidence where credentials/secrets are involved.
- Known gaps and decisions required; no green claims based only on partial runs.

---

## 16. Dependency graph and sequencing rules

```text
WU-0 ───────────────────────────────────────────────────────────────────┐
                                                                         │
WU-MCP0 -> WU-MCP1 -> WU-MCP2 -> WU-GEN --------------------------------+--> WU-MNP (A/B/C)
                  │           │                                        │
                  │           └-------------------------> WU-SKL -------┤
                  └---------------------> WU-INT -----------------------┤
WU-SEC -----------------------------------------------------------------┤
                                                                         │
WU-BC (parallel with MCP/SEC/INT/SKL where source isolation permits) ---┘
   │
   └── M5 B/C COMPLETE gate ──> WU-RTD implementation (separate Owner authorization)
                                  │
                                  └──> WU-MNP Class D completion

WU-GEN + admission + explicit Owner authorization ──> WU-SBX (optional, separate auth)
```

Rules:

1. WU-MCP0 precedes all MCP code.
2. WU-MCP1 precedes MCP writes, skill discovery, and MCP introspection tools.
3. WU-MCP2 precedes local-agent Go source-generation work.
4. WU-BC may proceed in parallel with independent platform work, but its B/C COMPLETE verdict must precede WU-RTD implementation and the all-four-class demonstration.
5. WU-RTD design may proceed in parallel with WU-BC; this does not authorize WU-RTD code.
6. WU-SEC does not depend on D4/genbuild disposition; it integrates with the live `wizard.Scaffold` path.
7. WU-INT is local-dev/troubleshooting only; post-handoff monitoring is prohibited without an Owner amendment.
8. WU-SBX is optional and isolated from coding-agent execution and production deployment.
9. Verify claimed completed dependencies from source and tests at the target commit, not from stale status documents.

---

## 17. Risks, controls, and explicit deferrals

| Risk / ambiguity | Control or disposition |
|---|---|
| MCP server cannot spontaneously control a local MCP client | Pull/claim contract in §4; no server-push assumption. |
| Gateway HMAC path confused with local MCP agent | Separate gateway-owned remote path from local pull claims. |
| Agent crash/lease expiry causes concurrent stale edits | Generation-fenced assignment and isolated attempt worktrees; reject stale result. |
| Transport works in protocol mock but not actual client | WU-MCP0 real-client compatibility gate and T3. |
| Spec class is advisory only | Bind class/placement to approval, manifest, permission, admission, and runtime. |
| B/C mechanics mistaken for complete B/C support | Exhaustive §10 matrix and evidence-derived verdict. |
| Tick `Await` mistaken for handler timeout | Mandatory positive B `MaxDuration`; explicit timeout tests. |
| Batch `MaxItems` mistaken for full boundedness | Overall/per-item deadline and payload bound; sequential concurrency=1. |
| Process cancellation mistaken for durable cancellation | Durable tick/batch cancel states, quiescence, fencing, and tests. |
| K3 check exists only inside effects | K3 entry and per-item/effect rechecks. |
| Fly App secrets mistaken for Fly Sandbox secrets | Separate provider capability proof; no improvised channel. |
| Fly Sandbox execution omitted or confused with agent execution | Explicit optional WU-SBX and distinct trust stages in §2.6. |
| Cron success inferred from tick result | Separate trigger-observed vs scheduler-health fields; external telemetry unknown if absent. |
| MCP exposes privileged actions | Read/write key classes; approval/merge/deploy tools absent. |
| Agent receives Miniapp credentials | Fresh agent environment; runtime secrets only in app runtime. |
| Post-handoff monitoring creeps into Studio | Local-dev-only introspection; amendment tripwire. |
| Dead genbuild lane competes with new pipeline | D4 records removal after full call-graph proof; one code-generation path. |
| Test tier ambiguity / dangling D6 | T1/T2/T3 defined in §15; no D6. |
| Status documents claim obsolete completion | Reconcile from source; verify dependencies before scheduling. |
| Class D becomes a new public Kernel primitive | Internal composition of K1–K8 only; ADR/Owner gate if boundary changes. |

### Explicit deferrals

- Remote MCP/OAuth transport.
- OpenCode or any coding agent running inside Fly Sandbox.
- Fly Sandbox secret injection until the supported provider API is proven.
- Full 16-skill Mom-n-Pop port, marketplace, and general-purpose skill runtime.
- DBOS, new workflow engine, scheduler, second database adapter, ninth Kernel primitive.
- Live provider credentials, real payments, external customer communications.
- Studio-owned post-handoff business workflow monitoring.
- UI work and broad operations dashboard work.
- Arbitrary MCP resources/tools for shell, SQL, files, or provider APIs.

---

## 18. Final plan verdict and implementation authorization gates

### 18.1 Consolidated review verdict

**APPROVED AS A COHERENT PLANNING BASELINE AFTER THIS REVISION; IMPLEMENTATION REMAINS SEPARATELY AUTHORIZED.**

The material findings from the adversarial reviews are incorporated:

- Local Studio→agent dispatch is concretely pull/claim-based and testable.
- Real local-client interoperability is a milestone, not an assumption.
- WU-BC remediation is explicit and its coverage matrix includes the mandatory B/C failure modes and persistence layer.
- D1/D2 have grounded recommended defaults and are not routine Owner questionnaires.
- WU-BC must complete before WU-RTD implementation; WU-RTD planning may proceed in parallel.
- Fly Sandbox execution is explicitly represented as a separate optional work unit, not silently dropped and not confused with coding-agent execution or Fly App secret sync.
- Go Miniapp generation is distinguished from MiniappSpec generation and has an explicit local-agent implementation path.
- Skill discovery, migration introspection, external scheduler limitations, test tiers, and transport config evidence are explicit.
- Timeout/boundedness, durable cancellation, K3, approval binding, and class mismatch are included in B/C remediation.

### 18.2 Gates before implementation

Before any code work begins, the Owner authorizes the relevant work unit(s). In addition:

- WU-MCP0 must establish a real client/transport choice before WU-MCP1.
- WU-MCP2 requires a real-client end-to-end acceptance test.
- WU-GEN requires digest-bound approved spec and a bounded local agent worktree.
- WU-BC cannot be called complete while any applicable §10 matrix row is partial/missing.
- WU-RTD implementation requires B/C COMPLETE, verified WU-KEFFECT/WU-RTB/C dependencies, and separate Owner authorization.
- WU-SBX requires verified Fly Sandbox capability and separate Owner authorization.

### 18.3 Final B/C verdict rule

At the time this plan is written, the verdict remains **B/C NEED REMEDIATION**. Change it to **B/C COMPLETE** only when the full §10 matrix is re-derived from source and tests at the target commit, all applicable rows are complete, Memory + PG16 + PG18 + `-race` evidence is recorded, and the A/B/C generated-Miniapp demonstrator passes with fixtures/fake providers.

Do not claim Class D complete until WU-RTD is separately authorized, implemented, and its complete recovery suite passes. Do not claim Fly Sandbox support until WU-SBX's real T3 provider test passes.
