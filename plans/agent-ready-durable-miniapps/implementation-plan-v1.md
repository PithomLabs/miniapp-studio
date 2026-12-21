# Agent-Ready and Durable Miniapps — Implementation Plan v1

| Field | Value |
|---|---|
| Status | PLAN (planning-only assignment; no implementation authorized by this document alone) |
| Canonical repository | `PithomLabs/miniapp-studio` |
| Planning worktree | `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning` |
| Planning branch | `planning/agent-ready-durable-miniapps` |
| Base commit | `87aa301ff2df49338a4fdb3648992487bd4919f5` (2026-12-09, `distance/a29-miniapps-pin`; default branch `main` was `9278e646…` and is 129 commits behind) |
| Agentic Web pin | `cognizant-ai-labs/agentic-web` @ `588a6b150af31d513a3a8df1be2349d51eabeb58` (MVP Profile 0.3, 18 Nov 2026) |
| Planning authorities | Owner task brief (this assignment), `AGENTS.md`, `AGENTS_ZERO_CLI.md`, `AGENTS_GUIDELINES.md`, `PRINCIPLES.md`, `docs/adr/*`, `docs/architecture/*` |
| Companion deliverables | `todo.md`, `decisions.md`, `acceptance-matrix.md`, `source-inventory.md` |

---

## 0. Executive summary

Miniapp Studio already owns most of the machinery this assignment asks for: the API v3 authoring SDK and validator; AST-derived contracts and an admission pipeline; default-deny kernel authorization; grants with RLS; a per-attempt-authorized `fx` Effect driver with UNKNOWN reconcile-or-hold; Execb Flow approvals bound to subject, revision and digest; a durable engine with fence linearization and split-commit recovery; K8 receipts and a hash-chained K4 audit; and budget/limit primitives. The work is therefore **connecting, exposing and closing specific gaps**, not building a new runtime.

The material gaps, in priority order:

1. **No single agent-facing capability contract** generated from existing declarations; runtime-bound capability declaration values are not exported (contract inputs exist in `tools/register.go`, `mcp/contract.go`, `admit.DeriveContract`, `spec.CapabilitiesSection`, `skills/catalog`, `grants.ListTenantCapabilities`).
2. **No payload binding in K6/effect identity**: a different request at the same Effect site can silently replay the first outcome (`kernel/idempotency/idempotency.go:38–42`, `runtime/internal/ids/ids.go:119–125`).
3. **No agent-specific admission rules** (agent-exposed operations must be API v3; no direct DB; no shadow authorization; declared budgets), and `admit.CheckRuntimePolicy` is not part of `admit.CheckEx`.
4. **No Class A consequential-approval path**: Flow approvals are strong for Class D, but a Class A Command has no approval precondition, and the MCP/agent surfaces advertise only classes A and B.
5. **No agent execution envelope** enforced server-side (MCP budget is status-only; `fx` has no budget; only the provider rate/concurrency limiter and `orch_budgets` exist).
6. **No unified, sanitized, correlated execution-evidence model** spanning agent turn → operation → effect → flow → receipt.
7. **Conformance is large but lacks adversarial rows** for caller-supplied identity, injection, fan-out exhaustion, same-key/different-payload, and evidence sanitization.
8. **Two frozen-layer issues** need an Owner decision: durable step rows can be overwritten by name (`t1/durable/pgstore.go:218–228`) and version adoption does not detect step reordering (`t1/durable/runtime.go:657–659`).

Recommendation: proceed in five phases (contract + admission first; durable identity + approvals second; boundary + budgets third; evidence + conformance fourth; interoperability and release last). Every change below is either an extension at an existing extension point (`mcp/`, `admit/`, `skills/`, `runtime/`, `cmd/studio`, tests) or an explicitly flagged frozen-layer decision. No new role, control plane, authorization system, workflow engine, scheduler, dispatcher or effect engine is proposed.

---

## 1. Mission, scope and non-goals

**Mission.** Make Miniapp Studio the framework for building durable business applications that can safely accept work from untrusted agents: agents may interpret, discover and propose; only narrowly authorized application capabilities may change business state; every consequential change is validated, committed, recorded and recoverable by the trusted runtime.

**Scope.** Framework-level contracts, metadata, admission rules, runtime enforcement, evidence and conformance for Miniapps that expose business operations to human UIs, coding agents, MCP clients, Neuro SAN peers and other external agents.

**Non-goals (hard).**

- No third Studio/governance runtime role; Role 2a stays bounded and untrusted, Role 2b stays deterministic authority.
- No Studio control plane, hosted coding-agent workspace, or hosted MCP control plane.
- No new orchestration framework, workflow engine, scheduler, dispatcher, effect engine, or parallel authorization system.
- No direct database access from Role 2a.
- No replacement or bypass of API v3.
- No capability manifest as authorization authority.
- No model prompt or browser confirmation as security enforcement.
- No infrastructure changes: PG18/Neon/Fly decisions stand (Fly Machines for durable trusted work, Fly Sprites for bounded agent work).
- No implementation, deployment, push or production operation as part of this planning assignment.

---

## 2. Evidence base and repository state

- All Studio findings are grounded in the base commit in the planning worktree, inspected as code and tests. DB-backed test legs skip without `KERNEL_TEST_DATABASE_URL` / `TEST_MINIAPP_DATABASE_URL`; this plan does not claim they ran.
- The Agentic Web findings are grounded in the local tree pinned at `588a6b15…` and the MVP Profile 0.3 specification; the reference implementation is a patched nsdeploy runtime, so spec, implementation and gaps are reported separately in `source-inventory.md` §4.
- The canonical implementation worktree (`distance/a29-miniapps-pin`, dirty) was not modified. The planning worktree is clean at branch creation.
- Classification vocabulary used throughout: **IMPLEMENTED** (code + test evidence), **PARTIAL** (mechanism exists but a required property is missing or unenforced), **PLANNED** (design text only), **MISSING** (no mechanism).

---

## 3. The Agent-Ready and Durable Miniapp Standard (invariants)

These invariants are the normative core of the plan. Each later task references at least one. Enforcement is layered; the column names the primary layers.

| ID | Invariant | Primary enforcement layers | Current status |
|---|---|---|---|
| **ARD-1** | One operation boundary: every Miniapp business operation invoked by a human UI, agent, MCP client or automation is an API v3 Query/Command/Job/Batch/Flow. No shadow business logic, no separate agent implementation. | API types, admission, runtime | PARTIAL (boundary exists; no rule that agent-exposed operations are v3) |
| **ARD-2** | The agent-ready capability contract is descriptive: generated from existing declarations, carries no authorization authority, and the Core's rules remain authoritative even when a client holds a perfect contract. | Static/generation, runtime | MISSING (single generated contract absent) |
| **ARD-3** | Trusted identity: tenant and principal are resolved at trusted ingress; a caller (including a model) never supplies authoritative tenant or principal identity. | Runtime ingress, DB/RLS | PARTIAL (tenantctx verifies; resolver is Miniapp-supplied; conformance thin) |
| **ARD-4** | Core authorization: every operation is authorized at the Role 2b/Core boundary using grants. Peer/origin policy, consent, CORS and schema validation are not authentication or authorization. | Runtime, DB | IMPLEMENTED (`kernel/authz`, `grants`, `fx`, RLS) |
| **ARD-5** | Separate read and write authority, with minimal typed data projections per capability. Read permission never implies write permission. | Grants, runtime, schema | PARTIAL (separation exists; projection metadata absent) |
| **ARD-6** | Declared consequences: effect class (read / write / consequential-irreversible) comes from typed declarations and Core policy; the model cannot reclassify an operation. | API types, admission, runtime | PARTIAL (axes/kind exist; not carried into the contract) |
| **ARD-7** | Durable approvals: a consequential operation requires an approval bound to authenticated principal, tenant, operation, resource, canonical payload, business revision and current grants; persisted as a durable event and enforced by the Core. | Runtime, DB | PARTIAL (Flow approvals strong; Class A path absent) |
| **ARD-8** | Stable identity with payload binding: every consequential mutation has a tenant/principal/operation-scoped idempotency identity bound to a canonical request digest; the same identity with different input is rejected, never replayed. | Runtime, DB | PARTIAL (fingerprints for Command/Start/Batch/Signal; missing for K6/effect identity) |
| **ARD-9** | Unknown is not failure: a timeout or disconnect never implies failure and never triggers a blind retry; the client reconciles using the original identity and performs authoritative readback. | Runtime, DB | IMPLEMENTED (with documented residuals) |
| **ARD-10** | Version pinning: workflow and capability versions are pinned; a mismatch in a running process holds for human review instead of silently continuing. | Runtime | IMPLEMENTED (HELD + AdoptVersion; adoption reorder gap) |
| **ARD-11** | Bounded execution: turn, tool, peer, fan-out, wall-clock, concurrency, token and spend budgets are enforced server-side at turn, workflow, tenant and provider levels; client limits are insufficient. | Runtime, DB | PARTIAL (provider + orch budgets exist; agent envelope absent) |
| **ARD-12** | Durable, sanitized evidence: operation, flow, event, principal, capability/version, authorization decision, approval, effect outcome, revision, retry and readback are correlated without exposing secrets, credentials, private context or unnecessary personal data. | Runtime, DB | PARTIAL (K8/K4 strong; no unified model) |
| **ARD-13** | Layered admission: rules are enforced by the strongest available deterministic layer (Go types, package boundaries, static/admission checks, runtime, database, conformance, release gates). A prompt instruction is never the only enforcement. | All | PARTIAL (strong pipeline; agent rules absent; policy not wired) |

---

## 4. Architecture

The intended flow preserves the existing role model:

```
untrusted agent / MCP client / browser / peer
        │  (proposal only; no business authority)
        ▼
MCP adapter / HTTP ingress  ──►  principal + tenant resolution at trusted boundary
        │                        (runtime/ingress, tenantctx, t1/identity)
        ▼
API v3 boundary (sdk/ declarations: Query | Command | Job | Batch | Flow)
        │  schema validation · class · effect metadata · capability Uses
        ▼
Role 2b trusted Core
  kernel/authz (default deny) · grants/ · RLS · revision/fence checks
        │
        ▼
runtime/execa (Class A)   runtime/execb (Class B/C/D)   t1/durable + River
        │                        │
        └──── runtime/fx Effect driver (per-attempt authorization,
               K6 idempotency, K5 journal, K8 receipts, UNKNOWN reconcile)
                        │
                        ▼
             provider / external effect
                        │
                        ▼
        authoritative readback + K8 receipt + K4 audit
```

Capability contract generation is a read-only projection across existing authorities:

```
mcp/contract.go + framework schemas ─┐
tools/register.go (Manifest/Schema)  ─┤
admit.DeriveContract (AST)          ─┼──► admit/agentcontract.go ──► cmd/studio contract emit
spec.CapabilitiesSection            ─┤        (types + digest)          (capabilities.json + digest)
skills/catalog metadata             ─┤
admit.AdmitVersion + validators     ─┘
grants.ListTenantCapabilities       ──► runtime envelope (not static contract)
```

No box in this diagram is a new authority. The contract is output-only; grants and the Core remain the authorization source.

---

## 5. Agentic Web lessons: what to adopt, adapt and avoid

Evidence is in `source-inventory.md` §4. The lessons that materially affect this plan:

| Lesson | Studio response | Invariant |
|---|---|---|
| Capabilities are published as machine-readable descriptions. | Generate one contract from existing API v3/MCP/spec/skills declarations; never a second registry. | ARD-2 |
| Agents use the same operations as the application. | API v3 is the single operation boundary for humans and agents. | ARD-1 |
| Peers are untrusted; origin policy is not identity. | Keep peer/origin checks as restrictions; authenticate principals and authorize at Core. | ARD-3, ARD-4 |
| Minimize data crossing boundaries with named-field allowlists. | Typed per-capability projections enforced server-side; do not copy `sly_data` as a Studio state mechanism. | ARD-5 |
| Classify reads, writes and irreversible actions; runtime owns confirmation. | Declared effect metadata + durable Core-verified approvals, not browser dialogs. | ARD-6, ARD-7 |
| Bound agent execution. | Extend existing budgets/limits into an agent execution envelope. | ARD-11 |
| Represent unknown outcomes honestly. | Keep UNKNOWN quarantine; add payload-bound identity and readback standards. | ARD-8, ARD-9 |
| Make execution inspectable. | Correlated sanitized evidence over K8/K4/journal. | ARD-12 |
| Test interoperability and security, not only configuration. | Adversarial conformance matrix executed on the existing lanes. | ARD-13 |

Rejected as authority: browser consent, CORS, origin allowlists, JSON Schema validation, in-memory receipts, BYOK local storage for business credentials, and browser-only execution for durable business work.

---

## 6. Repository-grounded gap analysis (requirements A–J)

Statuses are evidence-based at the base commit. "Existing authority" names the mechanism the plan reuses.

### A. Generated agent-ready capability contracts

**Status: PARTIAL.**

- Existing authorities: `tools/register.go:100–142` (single schema source, canonical manifest), `mcp/contract.go:23–75` + `mcp/framework.go:398–554` (framework tools), `admit/derived.go:168–202` (`DeriveContract` from AST), `spec/types.go:304–325` + `spec/validate.go:262–309` (provider capabilities), `mcp/skills.go:16–43` (skills metadata), `grants.ListTenantCapabilities` via `server/projectstate.go:52–58`.
- Existing emission path: `cmd/studio/contract.go:74–112` (`contract check --emit-derived` emits operations/signals/fingerprint) and `cmd/studio/toolkit.go:115–180,199–225` (manifest + digest verify).
- Missing: one combined contract; declaration values (kind, idempotency, retention, limits) exist only as Go arguments at bind time (`runtime/execb/execb.go:204–245`); `Host.declOf` has no accessor (`runtime/execb/execb.go:95–100`); `skill.json` v3 fields are parsed but not validated (`mcp/skills.go:128–155`); framework surfaces advertise only A/B (`mcp/framework.go:709–712`, `server/projectstate.go:50`).
- Planned only: the `api/` developer face (`api/IMPLEMENTATION_PLAN.md:276–283`).

### B. Same application operations for humans and agents

**Status: PARTIAL.**

- API v3 is the declared business boundary (`sdk/sdk.go:109–119`; `spec/types.go:84–110`), enforced in the AST/admission rules (`admit/v3register.go`, `admit/v3rules.go`) and at runtime (`runtime/execa`, `runtime/execb`).
- MCP is an adapter over Studio operations (`mcp/contract.go`, `mcp/server.go`), with a no-invoke fence (`mcp/noinvoke_test.go:121,410`).
- Missing: an explicit admission rule that any operation exposed to an agent/MCP client must be API v3 registered; full class advertisement; a static check against shadow business logic or shadow authorization.

### C. Least privilege and trust boundaries

**Status: PARTIAL.**

- Strong: ingress resolver with empty rejection (`runtime/ingress/ingress.go:43–45,86–90`), `tenantctx` install/verify/resolve (`runtime/internal/tenantctx/tenantctx.go:6–16,29–44,48–57`), default-deny `kernel/authz` (`kernel/authz/authz.go:52–89,104–134`), grants lifecycle + RLS (`grants/grant.go`, `store/migrations/000052_capability_grants.up.sql`), `fx` per-attempt authorization (ADR-0021), MCP key-class gates (`mcp/server.go:93–118`), MCP keyring hashes (`mcp/auth.go:36–45`), broker AEAD custody (`broker/*`), secrets hygiene (`secrets/*`).
- Gaps: Role 2a/2b governance docs absent at base (only `plans/prompt79`); broker not wired into `studio serve`; data minimization partial; the ingress resolver is Miniapp-supplied, so tenant spoofing needs explicit conformance; no per-capability projection metadata.
- Do not copy browser private-context mechanics; adapt the *idea* into server-enforced typed projections.

### D. Action effect and approval semantics

**Status: PARTIAL.**

- Existing: spec axes and `AutonomousAllowed` (`spec/types.go:327–369`, `spec/validate.go:311–343`), capability kind/idempotency declaration validation (`runtime/execb/execb.go:204–245`), fx mutating-kind gate (`runtime/fx/fx.go:678–688`), Studio approval ceremony bound to spec/bundle/admission/test digests (`approve/approve.go:40–79,203–240`), Execb Flow approvals bound to subject/revision/digest with `FOR SHARE` revalidation and apply-time re-check (`runtime/execb/deliver.go:198–303`, `runtime/execb/taskverbs.go:384–434`), MCP approval fence (`mcp/noinvoke` / `mcp/approval_test.go:147`).
- Gaps: effect/approval metadata absent from the agent contract; no Class A approval precondition; effect identity lacks payload binding; no conformance row for approval against a changed payload outside Flow.

### E. Durable operation semantics

**Status: PARTIAL.**

- Strong: K6 scoped idempotency (`kernel/idempotency/idempotency.go:38–42`), input fingerprints for Command/Start/batch/signal (`runtime/execa/execa.go:223,275–296`; `runtime/execa/start.go:321,405–407`; `kernel/minirun/batch.go:258,284–289`; `runtime/execb/deliver.go:84–99`), journal fencing (`kernel/journal/journal.go:105–109,216–218`), SG-1 split-commit (ADR-0020), UNKNOWN quarantine/reconcile/hold (`kernel/journal/journal.go:4–19,249–272`; `runtime/fx/fx.go:254–308,382–411,475–527`), readback (`runtime/fx/fx.go:310–366`; `t1/durable/runtime.go:582–594`), version HELD/AdoptVersion (`docs/architecture/durable-runtime-design-v1.md:64–67`; `t1/durable` runtime).
- Gaps: no payload digest in K6/effect identity (`idempotency.go:38–42`, `ids.go:119–125`); MCP intent convergence returns the original row without payload comparison (`server/intent.go:113–121`); durable step rows overwritable by name (`t1/durable/pgstore.go:218–228`); adoption does not detect step reordering (`t1/durable/runtime.go:657–659`); decide-boundary revocation is check-then-act (documented residual, `kernel/minirun/effect.go:79–88`).

### F. Durable Miniapp lifecycle

**Status: IMPLEMENTED (infrastructure), PARTIAL (agent integration).**

- Class A: `runtime/execa` (ingress+authz before tx, fingerprint, result row).
- Class B: `runtime/execb/execb.go:248` + `minirun.Tick`; Class C: `runtime/execb/batch.go:120`; Class D: `runtime/execb/flow.go:123` over `t1/durable` + River delivery.
- Foundations decided: SG-1 (ADR-0018), OD-1 replay history (ADR-0019), OD-2 split-commit (ADR-0020), B1 attempt authorization (ADR-0021).
- Gaps: no agent-facing budget/approval integration for Class A; Class D approval exists but the contract does not describe it; Role 2a must never own business state (doctrine to be enforced by admission).

### G. Bounded agent execution and inference

**Status: PARTIAL.**

- Existing: `runtime/fx/limits.go:78–206` provider rate/concurrency (PG-authoritative), `orch_budgets` + atomic `TryConsume` (`orch/budgets.go:17–30`), intent/plan refusal (`server/intent.go:86–90`, `server/plan.go:72–90`), K7 retry budgets (`kernel/retry/retry.go`), tick/batch bounds (`kernel/minirun/batch.go:187–222`), MCP `budget_status` read-only (`mcp/framework.go:170–185`).
- Gaps: no turn/tool/peer/fan-out envelope; no `fx` budget enforcement; MCP cannot enforce spend; no tenant-level aggregate across agent turns; `max_execution_seconds` is not actually read by the Agentic Web runtime (lesson: enforce, don't just declare).

### H. Observability and evidence

**Status: PARTIAL.**

- Existing: K8 receipts write-once per (op, attempt) (`kernel/receipts/receipts.go:100–145`), atomic receipt+audit with decision (`kernel/pgstore/atomic.go:37–165`), hash-chained K4 audit (`store/audit_chain.go:1–40`, `store/migrations/000054_audit_append_only.up.sql`), journal attempts, `receipts/receipts.go:49–68` detail allowlist, `secretspan` redaction, fx authz evidence.
- Gaps: no single correlated record spanning agent turn → API operation → effect → flow → receipt → resulting revision; no documented sanitization standard beyond existing redaction; no operator explanation surface beyond raw receipts/audit.

### I. Static admission and coding-agent enforcement

**Status: PARTIAL.**

- Existing: `admit.CheckEx` pipeline (`admit/admit.go:209–295`), 12 v3 rule IDs (`admit/v3rules.go:40–44`), class binding (`admit/classbind.go`), derived contract, `Verify` V1 (`admit/verify.go:86–165`), module/kernel boundaries, policy checks (`policy/cmd/check`, `Taskfile.policy.yml:7`), release/hermetic gates.
- Gaps: no agent-specific rules; `CheckRuntimePolicy` not called from `CheckEx` (`admit/policy.go:31–34`); `Verify` static-only; no dedicated `admit` Taskfile target; skill metadata unvalidated; code-only rules rely on AST, not Go types where types are possible.

### J. Conformance and security acceptance suite

**Status: PARTIAL.**

- Existing strengths: RLS behavior (`store/rls_behavior_test.go`), privilege parity (`store/privilege_parity_test.go`), fx authorization (`runtime/fx/authorize_test.go`), approvals (`approve/*_test.go`, `runtime/execb/approval_enforce_test.go`), signals (`runtime/execb/signals_test.go`), durable recovery (`t1/durable/recovery_test.go`), kernel fences/effects/lifecycle (`kernel/kerneltest/*`), MCP fences (`mcp/noinvoke_test.go`, `mcp/approval_test.go`), test lifecycle isolation (`internal/testlifecycle`).
- Missing rows: caller-supplied/forged identity at the operation boundary; cross-tenant via API; read-only capability attempting write end-to-end; effect-class manipulation; approval by wrong principal; approval against changed payload/revision outside Flow; prompt injection and malicious tool output; fan-out/budget exhaustion; credential/private-context leakage; same-key/different-payload for effects; evidence sanitization/integrity. DB-backed suites skip without DSNs.

---

## 7. Proposed changes and exact implementation locations

Each workstream reuses an existing authority. "Frozen impact" states whether the work touches `kernel/`, `t1/` or the v3 contract, which ADR-0010 forbids without owner escalation.

### WS1 — Generated agent-ready capability contract

- **Goal:** ARD-2. One generated, digest-verified `capabilities.json` describing framework tools, Miniapp operations, provider capabilities, skills, validators, and operation metadata (class, effect, approval, idempotency, revision, readback, budgets).
- **Locations:** new `admit/agentcontract.go` (types, version, digest, builders taking already-extracted descriptors); extend `admit/v3register.go:360–411` (`parseV3Spec`) to capture capability declaration literals; extend `admit/derived.go:84–104` to carry per-operation metadata; extend `cmd/studio/contract.go` with an emit verb that composes authorities (`mcp/contract.go`, `tools/register.go`, `spec`, `skills/catalog`, `admit`); extend `cmd/studio/toolkit.go:115–180,199–225` for digest/verify; `mcp/framework.go` and `server/projectstate.go` to advertise the contract.
- **Reuse:** `admit.DeriveContract`, `admit.Digest`, `tools.Manifest`, `mcp.ToolKinds`, `mcp/skills.go`, `wireschema` for compatibility doctrine.
- **Frozen impact:** none (extension points in `admit/`, `cmd/`, `mcp/`).
- **Security:** the contract must never be read on an authorization path. Add a structural test that no authz/decide code imports or consults contract output.

### WS2 — Agent admission and coding-agent enforcement

- **Goal:** ARD-1, ARD-13. Make the rules deterministic: agent-exposed operations must be v3 registered; Role 2a code has no DB handle; authorization goes through Core mechanisms; budgets are declared.
- **Locations:** `admit/v3rules.go` (new rule IDs and implementations), `admit/v3register.go` (AST extraction of agent exposure, DB handles, direct authz), `admit/admit.go:209–295` (wire rules), `admit/policy.go:34–71` (wire `CheckRuntimePolicy` into `CheckEx` or an explicit gate), `Taskfile.dev.yml`/`Taskfile.release.yml` (`admit:check`), `mcp/skills.go:128–155` (validate skill metadata), `skills/catalog/*` (guidance), `server/validate.go:454` (fix hardcoded Class A).
- **Reuse:** existing rule framework, policy engine, module boundary checks, release/hermetic gates.
- **Frozen impact:** none.
- **Security:** each rule gets a negative fixture; rules must fail closed on parse errors.

### WS3 — Durable operation identity and semantics

- **Goal:** ARD-8, ARD-9, ARD-10. Canonical request digest bound to idempotency identity; same identity with different input rejected; versions pinned; unknown-outcome/readback semantics standardized.
- **Locations:** `runtime/internal/ids/ids.go:119–125` (`EffectID` inputs), `runtime/execa/execa.go:223,275–296` and `runtime/execa/start.go:321,405–407` (extend fingerprint), `runtime/fx/fx.go` (derive effect identity from digest), `server/intent.go:113–121` (payload comparison), `t1/durable/*` only via a frozen-layer decision (see F-1/F-2), `runtime/execb/flow.go`/`adopt.go` for a pre-adoption fingerprint guard.
- **Reuse:** existing `input_fingerprint`, `items_digest`, signal identity, K6 namespaces, journal evidence.
- **Frozen impact:** runtime-layer approach avoids kernel changes; `t1/durable` issues are frozen (ADR-0010) and require Owner decision F-1/F-2. If K6 semantics must change, F-3 escalation.
- **Security:** conflicting input must return an explicit conflict with no state change; identical input must replay the recorded outcome; no blind retry on UNKNOWN.

### WS4 — Approval enforcement

- **Goal:** ARD-7. Consequential operations declare approval; approval is principal-, tenant-, payload-, revision- and grant-bound; persisted durably; verified in the Core transaction.
- **Locations:** contract metadata via WS1; `runtime/execb` (existing Flow approval validation, keep); `runtime/execa` (Class A approval precondition policy with an in-tx check, modeled on the Execb invariants and the `runtime/fx/grantstore.go` reference-pattern precedent); migrations under `runtime/execa/migrations/` for a reference approval record if Owner approves R-4; `approve/` stays the Studio owner ceremony; `mcp/` remains unable to approve.
- **Reuse:** Execb approval subject/revision/digest validation (`deliver.go:198–303`, `taskverbs.go:384–434`), approval lock (`approval_lock.go`), durable event persistence, grants.
- **Frozen impact:** none if the Class A policy lives in `runtime/execa`; a kernel change would escalate.
- **Security:** one-time consume; wrong principal/revision/digest/tenant denied; expired or revoked grant denied; denial mutates nothing; approval cannot be manufactured by MCP or the model.

### WS5 — Trust boundary and data minimization

- **Goal:** ARD-3, ARD-5. Caller-supplied identity rejected; read/write separated; per-capability typed projections; credentials remain server-side.
- **Locations:** `runtime/ingress`, `runtime/internal/tenantctx` (tests and contract docs), `sdk/refs.go` (projection metadata on capability declarations), `runtime/fx`/`runtime/execb` (enforce projection before response), `wireschema` (response compatibility), `broker/` + `cmd/studio/serve` wiring, `store/migrations` only if a new reference table is approved.
- **Reuse:** tenantctx, RLS, grants, broker AEAD, wireschema, `receipts` allowlist, `secretspan`.
- **Frozen impact:** none for metadata/tests; broker wiring is existing code.
- **Security:** projection is deny-by-default; a read capability cannot mutate; no credentials or private context in responses, logs or traces.

### WS6 — Bounded agent execution and inference

- **Goal:** ARD-11. A server-enforced execution envelope: turns, tool invocations, peer calls, fan-out, wall-clock, concurrency, tokens, spend, tenant aggregate, retries/recursion; separate ephemeral Role 2a limits from durable Class D budgets.
- **Locations:** `orch/budgets.go` + `store/migrations/000041_orch_budgets.up.sql` (extend envelopes or add tenant-scoped rows), `server/intent.go`/`server/plan.go` (consume), `mcp/framework.go` (enforce, not just report), `runtime/fx/fx.go` (per-attempt budget handle), `runtime/execb` (workflow budget), `kernel/retry` (unchanged).
- **Reuse:** atomic `TryConsume`, fx limits, K7, minirun bounds.
- **Frozen impact:** none expected (orch/server/runtime layers).
- **Security:** missing or exceeded budget refuses before side effects; tenant aggregates cannot be bypassed by a client; limits fail closed.

### WS7 — Execution evidence and observability

- **Goal:** ARD-12. One correlated, sanitized evidence record per consequential operation.
- **Locations:** `receipts/receipts.go:49–68` (extend allowlisted fields deliberately), `runtime/fx` and `runtime/execb` (emit correlation fields), `mcp/` (turn correlation), `kernel` receipts/audit consumption (no kernel change), an operator report in `cmd/studio` or `runtime/operator`.
- **Reuse:** K8 receipts, K4 audit, journal, `secretspan`, `testrun` evidence format.
- **Frozen impact:** none (consume existing records).
- **Security:** allowlist-only; hostile display strings tested; no tenant, principal, payload or secret leakage beyond the approved fields.

### WS8 — Conformance and security acceptance suite

- **Goal:** ARD-13 and executable proof of every other invariant.
- **Locations:** extend existing package tests where the property lives; add end-to-end rows under the existing e2e/test harness; `Taskfile.dev.yml` / `Taskfile.release.yml` for lanes. No new test framework.
- **Reuse:** `internal/testlifecycle`, `testdb`, `testrunner`, `testrun`, Docker PG18 lane, narrow Neon lane, `kerneltest`.
- **Frozen impact:** none.
- **Security:** each row must be objectively verifiable and recorded with honest pass/fail/inconclusive.

### WS9 — Interoperability adapters (optional, last)

- **Goal:** expose the same approved capabilities to MCP/other agent protocols without transferring authority.
- **Locations:** `mcp/` contract/tool exposure generated from WS1; no hosted control plane.
- **Frozen impact:** none. Deferred unless it materially improves the standard.

## 8. Dependencies and sequencing

- **Phase order:** PH0 → PH1 → PH2 → PH3 → PH4 → PH5. Phases 2 and 3 are independent of each other after PH1 and may run in parallel with two implementers.
- **Within Phase 1:** PH1-01 → PH1-02/PH1-03 → PH1-04 → PH1-05/PH1-06; PH1-08 → PH1-09 → PH1-10. PH1-07 and PH1-11 are independent.
- **Within Phase 2:** PH2-01 → PH2-02 → PH2-03; PH2-05 → PH2-06 → PH2-09. PH2-07/PH2-08 are blocked on Owner decisions F-1/F-2 and cannot be started before those decisions; the rest of Phase 2 is not blocked.
- **Within Phase 3:** PH3-06 → PH3-07; PH3-01..PH3-05 are independent. PH3-05 is blocked on R-6 if the Owner defers broker wiring.
- **Within Phase 4:** PH4-01 → PH4-02 → PH4-11; the conformance suites PH4-04..PH4-10 depend on the corresponding Phase 1–3 tasks; PH4-12/PH4-13 last.
- **Phase 5** follows a green Phase 4. WS9 is optional and must not delay the standard.

Critical path: PH0-01 → PH1-01 → PH1-04 → PH1-08 → PH1-09 → PH2-01 → PH2-02 → PH2-06 → PH4-09 → PH4-13.

---

## 9. Detailed phases and tasks

Legend: **Surface** = public API / DB schema / runtime behavior / developer workflow. **Frozen** = touches `kernel/`, `t1/` or the v3 contract text (ADR-0010 escalation). Every task is NOT STARTED at plan time; `todo.md` tracks status.

### Phase 0 — Isolation and baseline

**PH0-01 · Re-establish isolation and record base state**
- **Why & security:** guarantees the planning/implementation worktree cannot interfere with ongoing work.
- **Expected behavior:** worktree `studio-agent-ready-planning`, branch `planning/agent-ready-durable-miniapps`, base `87aa301…`; `git status` clean; canonical dirty worktree untouched.
- **Locations:** repository metadata only.
- **Depends / surface:** none / developer workflow.
- **Verification / evidence:** recorded `git worktree list`, `git rev-parse HEAD`, `git status --short` in an evidence log under `plans/evidence/agent-ready-durable-miniapps/`.

**PH0-02 · Baseline gate run**
- **Why & security:** establishes which gates are green before changes; prevents claiming pre-existing failures as regressions or vice versa.
- **Expected behavior:** safe read-only/hermetic gates run and recorded: `task dev:check`, `task policy:check`, `task kernel:check`, `task kernel:test`, `task mcp:test`, `task runtime:test`, `task t1:test`.
- **Locations:** existing Taskfiles.
- **Depends / surface:** PH0-01 / none.
- **Verification / evidence:** Taskfile output logs with pass/skip counts; DB-backed skips listed explicitly.

**PH0-03 · Frozen-authority inventory and escalation path**
- **Why & security:** prevents accidental frozen-layer edits (ADR-0010).
- **Expected behavior:** a written no-touch list (`kernel/`, `t1/`, v3 contract text) and the owner-escalation procedure; F-1/F-2/F-3 recorded in `decisions.md`.
- **Locations:** `docs/adr/0010-frozen-authorities.md`.
- **Depends / surface:** PH0-01 / none.
- **Verification / evidence:** inventory committed in the plan package; grep-based guard in PH4-13.

**PH0-04 · Ground Role 2a/2b ownership rules**
- **Why & security:** Owner guardrail 7: no mandatory role-scoped admission rule until ownership is grounded in real code and plans.
- **Expected behavior:** document the actual role model at the base commit, identify whether Role 2a can be recognized by admission, and decide whether a role-scoped rule is implementable or needs an explicit role declaration.
- **Locations:** `plans/prompt79/prompt.md:106–110`, `plans/prompt79/role2a.md`, `admit/admit.go:51–85`, `mcp/server.go:93–118`, `mcp/auth.go:36–45,88–96,148`.
- **Depends / surface:** PH0-01 / docs only.
- **Verification / evidence:** `role-ownership-grounding.md` with file:line evidence; outcome recorded in `decisions.md` RG-1.

### Phase 1 — Capability contract and admission (WS1, WS2)

**PH1-01 · Define `AgentContract` types, version and digest**
- **Why & security:** ARD-2; gives agents one description while keeping the Core authoritative.
- **Expected behavior:** `admit/agentcontract.go` defines deterministic, JSON-encoded sections (framework tools, Miniapp operations, provider capabilities, skills, validators, metadata: class, effect, approval, idempotency, revision, readback, budget) with a contract version and canonical digest. No pointers/maps without ordering.
- **Locations:** new `admit/agentcontract.go`; tests `admit/agentcontract_test.go`.
- **Depends / surface:** PH0-03 / public API (new types), developer workflow.
- **Verification / evidence:** golden JSON test; digest stability test across map ordering; `go test ./admit/`.

**PH1-02 · Extract capability declaration literals from the AST**
- **Why & security:** declaration values (kind, idempotency, retention, limits, authority) currently exist only at bind time, so static admission cannot see them.
- **Expected behavior:** `parseV3Spec` captures `Capability(...)`/`ProviderRequest` composite literal fields into `DerivedContract`; unresolved fields are a finding, not silence.
- **Locations:** `admit/v3register.go:360–411`, `admit/derived.go:84–104`; tests in `admit/v3rules_test.go`.
- **Depends / surface:** PH1-01 / no runtime change.
- **Verification / evidence:** fixtures with literal, missing and conflicting declarations; red/green test log.

**PH1-03 · Runtime declared-capabilities accessor + consistency test**
- **Why & security:** proves the static view matches what the runtime actually validates.
- **Expected behavior:** read-only `DeclaredCapabilities()` on `runtime/execb` Host exposing `declOf`/`conns` without any gating read; a test compares it to the AST-derived contract for the same fixture Miniapp.
- **Locations:** `runtime/execb/execb.go:95–100,204–245`; test in `runtime/execb`.
- **Depends / surface:** PH1-02 / public API (accessor).
- **Verification / evidence:** consistency test green; source-gate test that the accessor is never called on a decide path.

**PH1-04 · `contract emit` verb + digest verification**
- **Why & security:** produces the single agent-facing artifact without a second registry.
- **Expected behavior:** `studio contract emit --agent [--format json]` composes all authorities and prints `capabilities.json` + digest; `studio toolkit verify` validates the digest. No stored contract is consulted for authorization.
- **Locations:** `cmd/studio/contract.go:74–112`, `cmd/studio/toolkit.go:115–180,199–225`.
- **Depends / surface:** PH1-01/PH1-02/PH1-03 / developer workflow.
- **Verification / evidence:** golden output; tamper test fails verify; structural test no authz import of the artifact.

**PH1-05 · Contract compatibility rules and golden test**
- **Why & security:** agents must know when a capability changed incompatibly.
- **Expected behavior:** contract version pinned to `admit.AdmitVersion`; per-capability id+version; additive-only rule; removal/rename/effect change is breaking.
- **Locations:** `admit/agentcontract.go`, `wireschema` doctrine reuse; docs in `skills/catalog`.
- **Depends / surface:** PH1-04 / public API.
- **Verification / evidence:** golden old/new contract pairs; breaking-change test fails closed.

**PH1-06 · Advertise the contract and the full class set; validate skill metadata**
- **Why & security:** current agent surfaces are thin and can mislead a caller about available classes.
- **Expected behavior:** `framework_get` and `project_state` advertise A–D and the contract location/version; `skill.json` fields (`api_v3`, `classes`, `capabilities`, `validators`, `placement`, `trust`) are validated or rejected.
- **Locations:** `mcp/framework.go:704–713`, `server/projectstate.go:47–52`, `mcp/skills.go:128–155`, `skills/catalog/*/skill.json`.
- **Depends / surface:** PH1-04 / public API (advertised metadata).
- **Verification / evidence:** MCP contract tests; invalid-skill negative fixtures.

**PH1-07 · Fix hardcoded Class A in `server/validate.run`**
- **Why & security:** wrong class in `VerifyRequest` weakens class-specific checks.
- **Expected behavior:** the actual class from the operation is passed; test covers A/B/C/D.
- **Locations:** `server/validate.go:454`, `:577–600`.
- **Depends / surface:** none / runtime behavior.
- **Verification / evidence:** table-driven test per class.

**PH1-08 · Agent admission rules**
- **Why & security:** ARD-1/ARD-13; makes forbidden architecture fail deterministically instead of relying on prompts.
- **Expected behavior:** new rule IDs (e.g. `v3/agent-exposure`, `v3/no-shadow-authz`, `v3/declared-budget`) reject: agent-exposed business operations not registered in API v3; authorization logic outside `kernel/authz`/`grants`/`fx`; mutating capabilities without declared budgets. A role-scoped DB-handle rule is deferred until an explicit role declaration exists (PH0-04/RG-1). Parse errors fail closed.
- **Locations:** `admit/v3rules.go:40–44,123–222`, `admit/v3register.go`, `admit/admit.go:209–295`, testdata fixtures.
- **Depends / surface:** PH1-02 / admission behavior.
- **Verification / evidence:** one negative fixture per rule plus a passing fixture; rule list in `admit/README` or skills.

**PH1-09 · Wire `CheckRuntimePolicy` and add `admit:check`**
- **Why & security:** a policy that is never called is not enforcement.
- **Expected behavior:** `CheckRuntimePolicy` is part of `CheckEx` (or an explicit mandatory gate), and `task admit:check` runs admission plus policy on fixtures; release/hermetic gates invoke it.
- **Locations:** `admit/policy.go:34–71`, `admit/admit.go:209–295`, `Taskfile.dev.yml`, `Taskfile.release.yml`, `scripts/release/gates.sh`, `scripts/ci/hermetic-gate.sh`.
- **Depends / surface:** PH1-08 / developer workflow.
- **Verification / evidence:** task log; removing the policy call makes the gate red.

**PH1-10 · Skills, guidelines and negative fixtures**
- **Why & security:** coding agents need generated guidance that matches the deterministic rules.
- **Expected behavior:** `skills/catalog` documents contract use, admission rules, approval/idempotency expectations; each rule has a fixture pair.
- **Locations:** `skills/catalog/*`, `mcp/skills.go`, `AGENTS.md` (only if needed).
- **Depends / surface:** PH1-08/PH1-09 / developer workflow.
- **Verification / evidence:** skills loader test; fixture suite green.

**PH1-11 · ADR for the capability contract**
- **Why & security:** records a framework-level contract decision under the existing ADR process.
- **Expected behavior:** ADR-0022 "Agent-Ready Capability Contract (descriptive)" with context, decision, alternatives, consequences.
- **Locations:** `docs/adr/0022-*.md`.
- **Depends / surface:** PH1-04 / none.
- **Verification / evidence:** Owner review; ADR index updated.

### Phase 2 — Durable identity and approvals (WS3, WS4)

**PH2-01 · Canonical request digest helper**
- **Why & security:** ARD-8 needs one deterministic digest across paths.
- **Expected behavior:** canonical encoding (sorted fields, no transport noise) with tests and a documented stability rule; reused by execa, fx and intent.
- **Locations:** new `runtime/internal/reqdigest/` (runtime module) or reuse `admit/digest.go` if package-appropriate.
- **Depends / surface:** PH1-05 / internal API.
- **Verification / evidence:** golden vectors; same request over different encodings → same digest; different request → different digest.

**PH2-02 · Payload-bound effect identity**
- **Why & security:** prevents silent replay of a different request at the same Effect site (`idempotency.go:38–42`, `ids.go:119–125`).
- **Expected behavior:** the K6 namespace/key used by `fx` includes the canonical request digest; identical input replays the recorded outcome; same logical key with a different digest returns an explicit conflict and mutates nothing. Old rows remain readable via a versioned namespace; no blind migration.
- **Locations:** `runtime/internal/ids/ids.go:119–125`, `runtime/fx/fx.go:162+`, `runtime/execa/execa.go:223,275–296`, `runtime/execa/start.go:321,405–407`.
- **Depends / surface:** PH2-01 / runtime behavior (idempotency identity).
- **Verification / evidence:** tests same-key/same-payload (replay), same-key/different-payload (conflict, no state change), concurrent delivery (one winner), UNKNOWN reconcile under the new identity; compatibility test for pre-existing rows.

**PH2-03 · MCP intent convergence payload check**
- **Why & security:** `server/intent.go:113–121` returns the original row without comparing the payload.
- **Expected behavior:** convergence compares the canonical digest and rejects mismatches.
- **Locations:** `server/intent.go:113–121`.
- **Depends / surface:** PH2-01 / runtime behavior.
- **Verification / evidence:** intent tests with identical and conflicting payloads.

**PH2-04 · Revision/fencing metadata in the contract and enforcement audit**
- **Why & security:** ARD-10; clients need to know expected revisions.
- **Expected behavior:** each consequential capability declares revision/fencing expectations; audit confirms enforcement at the existing points (journal, K6, durable fence, approval revision); fix only where a path lacks it.
- **Locations:** `admit/agentcontract.go`, `runtime/execa`, `runtime/execb/deliver.go:265`, `runtime/execb/taskverbs.go:428`.
- **Depends / surface:** PH1-04 / metadata + possibly runtime.
- **Verification / evidence:** stale-revision tests per class.

**PH2-05 · Approval requirement metadata and Class A policy design**
- **Why & security:** ARD-7; Flow approvals exist, Class A has none.
- **Expected behavior:** contract marks `approval: required|optional|none` from effect/axes/grants; Owner decision R-4 selects the Class A mechanism (recommended: in-tx approval-reference precondition; alternative: require a Class D wrapper).
- **Locations:** `admit/agentcontract.go`, `sdk/refs.go`, decision record.
- **Depends / surface:** PH1-04 / public API (metadata).
- **Verification / evidence:** contract golden; decision recorded in `decisions.md`.

**PH2-06 · Reference Class A approval record and in-tx validation**
- **Why & security:** makes consequential Class A approvals durable and Core-enforced, not UI dialogs.
- **Expected behavior (if R-4 approved):** a reference approval table with tenant RLS, unique attempt identity, principal/tenant/subject/revision/digest columns, one-time consume; `runtime/execa` validates `FOR SHARE` inside the command tx and re-checks grant validity. The model/MCP cannot create or complete an approval.
- **Locations:** `runtime/execa/execa.go` command path, new `runtime/execa/migrations/`, tests.
- **Depends / surface:** PH2-05 / DB schema (reference migration), runtime behavior.
- **Verification / evidence:** wrong principal/tenant/revision/digest/expired/revoked/duplicate consume all denied with zero business mutation; happy path approved once.

**PH2-07 · Frozen item F-1: durable step row overwrite by name**
- **Why & security:** a later step with the same name can overwrite earlier history (`t1/durable/pgstore.go:218–228`), weakening replay integrity.
- **Expected behavior:** first an Owner decision (escalation per ADR-0010). If approved for a frozen change, a T1 authority process; if not, a `runtime/execb` pre-check rejects duplicate step names in a flow definition before execution.
- **Locations:** `t1/durable/pgstore.go:218–228` (frozen), `runtime/execb/flow.go` (guard), `flowtranslate`.
- **Depends / surface:** Owner decision F-1 / possibly frozen DB schema.
- **Verification / evidence:** duplicate-name fixture rejected; decision record.

**PH2-08 · Frozen item F-2: version adoption step reordering**
- **Why & security:** `AdoptVersion` can re-point a workflow to a reordered definition (`t1/durable/runtime.go:657–659`), risking wrong replay.
- **Expected behavior:** Owner decision F-2. Preferred non-frozen mitigation: `runtime/execb`/`flowtranslate` stores a step-order fingerprint at start and refuses adoption when it differs, holding for human review.
- **Locations:** `runtime/execb/adopt.go`, `flowtranslate/flowtranslate.go`, `t1/durable/runtime.go:657–659` if frozen change approved.
- **Depends / surface:** Owner decision F-2 / runtime behavior.
- **Verification / evidence:** reordered adoption held; same-order adoption succeeds; test log.

**PH2-09 · Approval conformance suite**
- **Why & security:** proves ARD-7 end to end.
- **Expected behavior:** tests for wrong principal, wrong tenant, changed payload, changed revision, revoked/expired grant, duplicate consume, MCP/model cannot approve, denial mutates nothing, approval replay is rejected.
- **Locations:** `runtime/execb/approval_enforce_test.go`, new `runtime/execa` tests, `mcp/approval_test.go`.
- **Depends / surface:** PH2-06 / tests only.
- **Verification / evidence:** all rows in `acceptance-matrix.md` §D pass on the Docker PG18 lane; Neon narrow lane for DB-specific rows.

**PH2-10 · ADR for payload-bound identity**
- **Why & security:** records the decision and whether any kernel semantics were touched.
- **Expected behavior:** ADR-0023 with the runtime-layer design and the F-3 escalation outcome.
- **Locations:** `docs/adr/0023-*.md`.
- **Depends / surface:** PH2-02 / none.
- **Verification / evidence:** Owner review; no unapproved frozen edits (diff check).

### Phase 3 — Trust boundary, projections and budgets (WS5, WS6)

**PH3-01 · Ingress identity conformance**
- **Why & security:** ARD-3; the resolver is Miniapp-supplied.
- **Expected behavior:** tests prove empty/absent identity is rejected, explicit vs ambient mismatch is denied, a caller-supplied tenant in a payload is never authoritative, and cross-tenant access fails.
- **Locations:** `runtime/ingress/ingress.go:43–45,86–90`, `runtime/internal/tenantctx/tenantctx.go:6–16,29–44,48–57`; tests.
- **Depends / surface:** PH0-02 / tests, docs.
- **Verification / evidence:** negative tests for each case; documented resolver contract.

**PH3-02 · Read/write separation conformance**
- **Why & security:** ARD-5; read permission must not enable writes.
- **Expected behavior:** a read-only capability attempting a mutating verb is denied at `fx`/`execb`; grant scopes are separate; tests cover direct and indirect attempts.
- **Locations:** `runtime/fx/fx.go:678–688`, `runtime/execb/execb.go:204–245`, `grants/grant.go`.
- **Depends / surface:** none / tests.
- **Verification / evidence:** denial tests with zero provider calls.

**PH3-03 · Per-capability output projections**
- **Why & security:** ARD-5; server-enforced data minimization instead of browser private context.
- **Expected behavior:** capabilities declare a typed response projection; the runtime validates the response against it before returning; undeclared fields never pass; read access to a field is independent of write access.
- **Locations:** `sdk/refs.go`, `runtime/fx/fx.go:88–102,310–366`, `runtime/execb` response paths, `wireschema`.
- **Depends / surface:** PH1-04 / public API + runtime behavior.
- **Verification / evidence:** over-sharing negative (extra field blocked), schema-compat test, tenant-scoped projection test.

**PH3-04 · Destination- and capability-scoped sharing metadata**
- **Why & security:** external agents must receive only what the task needs.
- **Expected behavior:** contract metadata names the caller/destination scope; MCP per-hop policy remains a restriction, not identity; test that a peer cannot obtain another capability's projection.
- **Locations:** `admit/agentcontract.go`, `mcp/framework.go` peer policy path (`engine`-analog: `mcp/server.go`).
- **Depends / surface:** PH3-03 / metadata.
- **Verification / evidence:** cross-capability sharing negative test.

**PH3-05 · Broker wiring into `studio serve` (or recorded deferral)**
- **Why & security:** credential custody is a library, not an end-to-end service today.
- **Expected behavior:** if R-6 approves, `serve` constructs the broker and leases credentials to approved callers; otherwise the deferral is recorded with its residual risk.
- **Locations:** `cmd/studio` serve path, `broker/`, `docs/broker.md`.
- **Depends / surface:** R-6 / runtime behavior.
- **Verification / evidence:** no plaintext token at rest or in logs; lease scope test; or an explicit deferral entry.

**PH3-06 · Budget envelope definition and storage**
- **Why & security:** ARD-11; limits must be server-side and tenant-scoped.
- **Expected behavior:** envelope fields (turns, tool calls, peer calls, fan-out, wall-clock, concurrency, tokens, spend, retries/recursion) map to `orch_budgets` (extend or add rows); defaults deny unbounded work; tenant aggregate rows.
- **Locations:** `store/migrations/000041_orch_budgets.up.sql` (new migration), `orch/budgets.go:17–30`.
- **Depends / surface:** none / DB schema.
- **Verification / evidence:** migration tests; atomic consume under concurrency; over-budget refusal.

**PH3-07 · Budget enforcement at the MCP/agent adapter and `fx`**
- **Why & security:** a status tool is not a limit; clients cannot be trusted.
- **Expected behavior:** the adapter refuses a turn/tool call before execution when the envelope is missing or exhausted; `fx` consumes a per-attempt budget handle; tenant aggregate cannot be bypassed; MCP `budget_status` remains read-only.
- **Locations:** `mcp/framework.go:170–185,844–860`, `server/plan.go:159–161`, `runtime/fx/fx.go`.
- **Depends / surface:** PH3-06 / runtime behavior.
- **Verification / evidence:** exhaustion tests (each dimension), no-provider-call-on-refusal, tenant isolation.

**PH3-08 · Role 2a ephemeral limits vs Class D durable budgets**
- **Why & security:** the two enforcement contexts differ and must be documented, not conflated.
- **Expected behavior:** a table of limit → enforcement location → lifetime (ephemeral sprite/turn vs durable workflow) with code references.
- **Locations:** `docs/architecture/`, `skills/catalog`.
- **Depends / surface:** PH3-07 / docs.
- **Verification / evidence:** doc reviewed against code paths.

### Phase 4 — Evidence and conformance (WS7, WS8)

**PH4-01 · Execution-evidence record and correlation**
- **Why & security:** ARD-12; operators must establish what happened, why, who authorized it, and the resulting state.
- **Expected behavior:** a documented record correlating operation ID, flow ID, event ID, tenant/principal, capability id/version, authorization decision, approval reference, effect outcome, revision, retries and readback; emitted from existing K8/K4/journal/receipt data.
- **Locations:** `receipts/receipts.go:49–68`, `runtime/fx`, `runtime/execb`, `mcp/`.
- **Depends / surface:** PH2-04, PH3-04 / runtime behavior (fields only).
- **Verification / evidence:** end-to-end test reconstructs a consequential operation from the record.

**PH4-02 · Sanitization allowlist and tests**
- **Why & security:** evidence must not leak secrets, credentials, private context or personal data.
- **Expected behavior:** allowlist-only detail keys; hostile strings; secretspan; no payload values by default; tests for each forbidden category.
- **Locations:** `receipts/receipts.go`, `secretspan`, `approve/display_hostile_test.go` pattern.
- **Depends / surface:** PH4-01 / runtime behavior.
- **Verification / evidence:** leakage negative tests per category.

**PH4-03 · Operator explanation report**
- **Why & security:** makes the evidence usable without exposing raw internals.
- **Expected behavior:** `studio` report renders operation → decision → approval → effect → revision → readback for an operation ID, with sanitized fields.
- **Locations:** `cmd/studio` or `runtime/operator`.
- **Depends / surface:** PH4-01 / developer workflow.
- **Verification / evidence:** golden report for a seeded operation.

**PH4-04 · Conformance: identity and authorization**
- **Why & security:** ARD-3/ARD-4.
- **Expected behavior:** missing, forged, caller-supplied identity; cross-tenant; least-privilege grant; revoked/expired grant; read-only write attempt.
- **Locations:** existing `runtime/*`, `store/*`, `mcp/*` test packages + e2e harness.
- **Depends / surface:** PH3-01/PH3-02 / tests only.
- **Verification / evidence:** each row green on Docker PG18; DB rows on narrow Neon lane.

**PH4-05 · Conformance: effect classification and approval**
- **Why & security:** ARD-6/ARD-7.
- **Expected behavior:** effect-manipulation attempt denied; approval by wrong principal; approval against changed payload or revision; approval replay; MCP cannot approve.
- **Locations:** `runtime/execb/approval_enforce_test.go`, `runtime/execa`, `mcp/approval_test.go`.
- **Depends / surface:** PH2-09 / tests.
- **Verification / evidence:** green and recorded.

**PH4-06 · Conformance: injection and malicious peer/tool output**
- **Why & security:** models and peer definitions are untrusted.
- **Expected behavior:** prompt-injection fixtures cannot smuggle tenant identity, authorization, effect reclassification or secret exfiltration through tool output; hostile display strings remain safe.
- **Locations:** `mcp/`, `approve/display_hostile_test.go`, agent-facing fixtures.
- **Depends / surface:** PH3-04 / tests.
- **Verification / evidence:** negative tests show the Core ignores injected claims.

**PH4-07 · Conformance: budgets and fan-out**
- **Why & security:** ARD-11.
- **Expected behavior:** each envelope dimension refuses at the limit; no provider call after refusal; tenant aggregate; recursion bounded.
- **Locations:** `orch`, `runtime/fx`, `mcp`.
- **Depends / surface:** PH3-07 / tests.
- **Verification / evidence:** table-driven per dimension.

**PH4-08 · Conformance: credential and private-context leakage**
- **Why & security:** ARD-5/ARD-12.
- **Expected behavior:** no token/secret/private projection in responses, receipts, audit, logs or traces; projection enforcement proves the negative.
- **Locations:** `broker`, `secrets`, `receipts`, `runtime/fx`, `runtime/execb`.
- **Depends / surface:** PH3-03/PH3-05 / tests.
- **Verification / evidence:** scan-based assertions with known sentinel values.

**PH4-09 · Conformance: idempotency, duplicates, concurrency, stale revisions**
- **Why & security:** ARD-8/ARD-10.
- **Expected behavior:** duplicate request replays; same key different payload conflicts; concurrent mutation has one winner; stale revision rejected; batch item resume; signal identity conflict.
- **Locations:** `runtime/execa`, `runtime/fx`, `kernel/minirun` tests, `runtime/execb/signals_test.go`.
- **Depends / surface:** PH2-02 / tests.
- **Verification / evidence:** green incl. race runs.

**PH4-10 · Conformance: durability, unknown outcomes, recovery, replay, versions**
- **Why & security:** ARD-9/ARD-10.
- **Expected behavior:** worker restart resumes; interrupted execution converges; timeout with unknown outcome never retries blindly; reconciliation + readback; duplicate/reordered signals; workflow/capability version mismatch holds; Class D replay.
- **Locations:** `t1/durable/recovery_test.go`, `runtime/execb`, `runtime/fx`.
- **Depends / surface:** PH2-07/PH2-08 if changed; otherwise existing / tests.
- **Verification / evidence:** green with recorded skips.

**PH4-11 · Conformance: evidence integrity and sanitization**
- **Why & security:** ARD-12.
- **Expected behavior:** receipt write-once, audit chain verifies, correlation fields complete, forbidden fields absent, tamper detection.
- **Locations:** `kernel/receipts`, `store/audit_chain.go`, `receipts`.
- **Depends / surface:** PH4-02 / tests.
- **Verification / evidence:** tamper test fails; sanitization scan passes.

**PH4-12 · Taskfile lanes for the new suites**
- **Why & security:** keeps verification Taskfile-first and avoids owner CLI work.
- **Expected behavior:** new targets (e.g. `admit:check`, `conformance:agent`) reuse Docker PG18 and the narrow Neon lane; no new infrastructure.
- **Locations:** `Taskfile.dev.yml`, `Taskfile.release.yml`.
- **Depends / surface:** PH4-04..PH4-11 / developer workflow.
- **Verification / evidence:** `task --list` shows the targets; a dry run passes.

**PH4-13 · Release gate update and evidence pack**
- **Why & security:** ensures the rules cannot regress after merge.
- **Expected behavior:** release/hermetic gates include `admit:check`, contract digest verify and the new conformance suites; evidence pack records each command and result; frozen-diff guard checks no unapproved kernel/t1 edits.
- **Locations:** `scripts/release/gates.sh`, `scripts/ci/hermetic-gate.sh`, `Taskfile.release.yml`.
- **Depends / surface:** PH4-12 / developer workflow.
- **Verification / evidence:** full gate log; intentional violation makes it red.

### Phase 5 — Interoperability and closeout

**PH5-01 · MCP interoperability exposure from the contract**
- **Why & security:** lets external agents consume approved capabilities without transferring authority.
- **Expected behavior:** MCP tools are generated from the same contract entries; invocation still passes Core authorization; the manifest is descriptive only.
- **Locations:** `mcp/contract.go`, `mcp/server.go`, `mcp/tools.go`.
- **Depends / surface:** PH4-13 / public API (agent-facing).
- **Verification / evidence:** an MCP client invokes the same operation as the UI; authorization denial still applies.

**PH5-02 · Publish the Agent-Ready and Durable Miniapp Standard**
- **Why & security:** consolidates the invariants and how to comply.
- **Expected behavior:** one standard document with ARD-1..ARD-13, required declarations, approval/idempotency/readback patterns and examples.
- **Locations:** `docs/architecture/` (or existing convention).
- **Depends / surface:** PH5-01 / docs.
- **Verification / evidence:** Owner review; cross-references verified.

**PH5-03 · AGENTS and skills updates**
- **Why & security:** coding agents must follow the new rules.
- **Expected behavior:** AGENTS guidance and `skills/catalog` entries updated to the standard; generated, not hand-diverged.
- **Locations:** `AGENTS.md`, `skills/catalog/*`.
- **Depends / surface:** PH5-02 / developer workflow.
- **Verification / evidence:** loader tests; consistency check with rules.

**PH5-04 · Final gate, evidence pack and Owner report**
- **Why & security:** closes the assignment honestly.
- **Expected behavior:** full hermetic + Docker gate run; report includes implementation summary, evidence, residual risks and any owner decisions still open.
- **Locations:** evidence directory.
- **Depends / surface:** all / none.
- **Verification / evidence:** complete logs with pass/fail/inconclusive labels.

---

## 10. Acceptance criteria and verification

Release-level acceptance (all must hold):

1. Every invariant ARD-1..ARD-13 maps to at least one executable row in `acceptance-matrix.md`; unmappable rows are explicitly justified.
2. `task release:gates:hermetic` is green, including `admit:check` and contract digest verification.
3. The Docker PG18 lane (`task dev:test`) is green for DB-backed rows; the narrow Neon lane (`task dev:test:neon`) proves the DB-specific changes after a matching Docker proof.
4. No unapproved diff under `kernel/`, `t1/` or the v3 contract text (frozen-diff guard).
5. Contract output is reproducible (same input → same digest) and never read on an authorization path.
6. Same-key/different-payload returns a conflict with zero state change on every mutation class.
7. Approvals for consequential operations are principal-, payload-, revision- and grant-bound, durable and Core-verified; MCP/model cannot approve.
8. Budget exhaustion refuses before any provider call; tenant aggregates are not client-bypassable.
9. Evidence records reconstruct every consequential operation and contain no forbidden data.
10. All planned work is either complete with evidence, or explicitly deferred with an Owner decision reference.

Verification is Taskfile-first. No raw owner CLI is required; the implementation agent runs the tasks and records evidence. A test result is never claimed without the corresponding task log.

---

## 11. Risks, rollback and recovery

| Risk | Impact | Mitigation | Rollback/recovery |
|---|---|---|---|
| Contract becomes a second registry | Authorization drift, bypass | Generate-only artifact; structural no-authz-import test; digest verify in release gate | Delete artifact and emitter flag; no runtime dependency |
| Payload-bound identity breaks replay compatibility | Duplicate or stuck effects | Versioned K6 namespace, dual-read compatibility, migration tests, UNKNOWN reconcile | Keep old namespace readable; revert namespace derivation behind a version switch |
| Class A approval mechanism grows into a parallel approval engine | Architecture violation | Reference policy only, Execb-equivalent invariants, Owner R-4 approval, no new runtime | Disable approval-required metadata; fall back to Class D Flow |
| Frozen-layer items blocked | Reduced integrity | Owner decisions F-1/F-2; runtime-layer guards first | Keep documented residual; no silent workaround |
| Admission rules too strict or parse-fragile | False rejections | Fixture pairs, staged warn→error, fail closed with clear findings | Revert individual rule IDs |
| Budget defaults break existing flows | Operational outage | Default to current envelope; explicit unlimited only by Owner; staged rollout | Restore previous envelope rows |
| DB-backed suites skip without DSN | False confidence | Honest skip accounting; narrow Neon lane required for DB changes | Evidence marks rows inconclusive, not pass |
| Check-then-act revocation window | Bounded security residual | ADR-0021 linearization for fx; documented residual elsewhere | Do not claim full closure; keep evidence |
| Scope inflation | Unfinished plan | Only material improvements; WS9 optional | Drop optional workstreams |

Recovery principles: operations remain idempotent and reconcilable by identity; no plan task may introduce a blind retry; any schema migration is forward-only with a tested restore path; any contract change is versioned and additive unless explicitly breaking.

---

## 12. Framework-growth and ADR implications

- **Ordinary extensions (no framework-growth decision):** `admit/` rules and contract types, `cmd/` emitters, `mcp/` metadata, `skills/` guidance, `runtime/` guards and tests, `Taskfile` lanes.
- **ADR candidates requiring Owner review:**
  - ADR-0022: Agent-Ready Capability Contract (descriptive, generated).
  - ADR-0023: Payload-Bound Effect Identity (runtime-layer; escalate if kernel semantics change).
  - ADR-0024: Agent Admission Rules (v3-only exposure, no Role 2a DB, no shadow authorization).
- **Frozen-layer decisions (ADR-0010 escalation):** F-1 durable step-row overwrite; F-2 version-adoption step reordering; F-3 only if payload binding cannot be achieved at the runtime layer. Each requires the T1/kernel authority process and an explicit Owner decision.
- **Existing decisions preserved:** role model 2a/2b; API v3 boundary; `fx` effect boundary; grants as sole authorization; Execb Flow approvals; SG-1/OD-1/OD-2/B1 decisions; PG18/Neon/Fly substrate.

---

## 13. Open questions and Owner decisions

All open items are recorded in `decisions.md`: R-1 emitter location, R-2 declaration extraction, R-3 payload-bound identity, R-4 Class A approval, R-5 budget enforcement location, R-6 broker wiring, and F-1/F-2/F-3 frozen-layer decisions. None blocks starting Phase 1; F-1/F-2 block only PH2-07/PH2-08, and R-4 blocks PH2-06.

---

## Appendix A — Source map

Primary Studio locations are listed in `source-inventory.md` §1. Agentic Web sources are in §4. The acceptance mapping is in `acceptance-matrix.md`. Task status is in `todo.md`. Decisions are in `decisions.md`.


---

## 14. Gate 1 remediation addendum (2026-12-20)

The independent Gate 1 adversarial review returned **BLOCKED** with 15 findings, all accepted by the Owner. Phase 2–5 expansion is paused; only remediation is authorized. The finding-level record is `todo.md` §0, and the acceptance rows are `acceptance-matrix.md` §5. This addendum records the architectural outcomes.

**Established conditions (Owner-approved):** R-7 type-aware extraction with `x/tools/go/packages` and the internal SDK dependency; R-8 versioned contract digest with explicit migration; R-9 runtime-profile resolution (Miniapp workspace wins, explicit deployment default, fail closed). The module graph was verified acyclic: `sdk` is a leaf, `runtime` already depends on `sdk`, and root→`sdk` adds no cycle.

**Corrected design positions**

1. **F01:** capability extraction is type-aware (`admit/capability_load.go`) and fails closed with `v3/capability-unresolved` rather than omitting shapes. Consistency is proven by parsing the same runtime fixture file that binds declarations through a real `Host`, comparing against `DeclaredCapabilities()` (runtime comparison on the Docker PG18 lane via `scripts/admit/consistency.sh`).
2. **F05:** `sdk.ValidateCapabilityDeclaration` is the one declaration validator; `runtime/execb.ValidateDeclaration` and admission both call it. Admission adds a separate named budget policy (`v3/declared-budget`) for mutating capabilities; it is not a second copy of §11.1–11.3.
3. **F02:** `admit.Verify` requires a finite runtime profile for Class A and records profile source and digest on the verdict; server and local validation share `ResolveRuntimeProfile`.
4. **F06:** capabilities are attested by a versioned `cap/v1` digest in the declared contract; a capable declaration without it is rejected with a migration message.
5. **F08:** `AdmitVersion` is 1.1.0; the admission profile schema is drift-tested against `sdk/policy.Profile` and rejects unknown fields.
6. **Role-scoped admission (RG-1)** remains deferred: grounding found no role marker at the base commit, so no role-scoped rule was made mandatory.

**Residual work:** G1R-F01's runtime comparison and G1R-F09's final gate run require the Docker PG18 lane; nothing is marked VERIFIED before the independent re-reviewer executes it.
