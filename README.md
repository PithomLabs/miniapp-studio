# Miniapp Studio

Miniapp Studio is a **Go application framework plus toolchain and
conformance suite** — not a hosted control plane. A developer describes a Miniapp in MiniappSpec v4
(user intent) and implements it in Go against the framework:
typed SDK, K1–K8 kernel primitives, admission against the canonical
EX policy registry, and the durable Effect runtime, deployed as
Role 2a (Fly Sprite) and Role 2b (Fly Machine + app-owned Neon)
applications. Studio supplies contracts, enforcement, and
evidence shapes; each Miniapp owns its business domain.

The intended value is verifiable applications: every Miniapp is
admitted against canonical policy, executes through the durable
runtime with reconciled outcomes, and produces evidence its owner
can inspect — without surrendering control to an opaque agent or
hosted product. v0.2.12 status: the G-01 stale-`PENDING` ownership remediation
is prepared on a topic branch; the framework contract is frozen at v0.2.12 and
external providers are delivered through library extensions rather than new
core integrations. v0.2.12 keeps the v0.2.10 Go-native Agent Runtime: an
Eino-backed bounded agent engine with a six-provider model catalog, a
provider-agnostic voice layer (Deepgram live-proven 5/5, ElevenLabs REST
accepted, streaming deferred), and owner-terminal live gates with leak-checked
evidence. v0.2.9 closed the R25 production
safeguards: per-effect reservation settlement identity (database-enforced) with
a duplicate-hold recovery verb, and the credential-minter clearing invariant.
v0.2.8 added a domain-authorization seam to the Class A executor,
transaction-aware canonical grants evaluation (`EvaluateTx`) and durable
refusal receipts (`grant.refused`). v0.2.7 added
Class A authentication assurance and an enforced exact strength requirement
(GG-25-3). v0.2.6 completed the v0.2.5 line: release admission from the module
graph without a root import (GG-25-1) and runtime-verified invocation identity
in Class A SDK contexts (GG-25-2). v0.2.4 delivered governed host/
executor/credential constructors, budget-reservation reconciliation,
authenticated actor attribution, the Role 2a Sprite→Core turn
transport, governed Sprite checkpoint/restore/fork, and a
tamper-evident receipts chain with external signed checkpoints.
v0.2.5 was the corrected release carrying the post-v0.2.4 remediation.
Remaining production-activation items (deployed-host
adoption of the governed constructors, RG-1 package-level role admission,
kernel audit hash chaining, effect-grant projection expiry) are deferred and
listed in [docs/release-v0.2.10.md](docs/release-v0.2.10.md).

## Binding application invariant

> **Miniapp is the only application framework. Go is the only
> implementation language for Miniapp applications. MiniappSpec v4
> is the canonical user-intent record, and the Miniapp
> framework/runtime is the only application execution model.**

Every AI-generated Miniapp must be implemented in Go using the
Miniapp framework, pass Miniapp validation and admission, be built
and tested through the supported Go/Miniapp toolchain, and execute
through the Miniapp runtime. Python, JavaScript, TypeScript,
Node.js, React, Django, or any other stack must never become an
alternative way to implement or execute a Miniapp. This invariant
is enforced programmatically at validation, admission, build,
test, and deployment boundaries — agent instructions alone are
insufficient.

Note: MiniappSpec records what humans discussed and decided
(user intent). Tenant identity, authorization, scope, approvals,
execution state, and deployment authority live in the Miniapp's
own records (Role 2b Core), not in MiniappSpec.

## Architecture and core concepts

Miniapp Studio is a Go framework, not a hosted control plane.
Each Miniapp has exactly two application roles: Role 2a
(conversational runtime, dedicated Fly Sprite) and Role 2b
(deterministic authority + durable Core, Fly Machine +
app-owned Neon). Serving an application involves:

| Component | Owns |
|---|---|
| **Miniapp Studio** (this repo) | Framework contracts, checks, operator tooling, conformance, evidence shapes |
| **Miniapp framework** | Application framework, MiniappSpec interpretation, typed SDK, policy hooks, audit boundaries |
| **Execution kernel** (`kernel/`, own Go module) | Primitives K1–K8: identity, tenancy, authz, audit, journal, idempotency, retry, receipts |
| **T1 support** (`t1/`, own Go module) | Miniapp mechanics: HTTP ingress, durable workflows, River adapter, config, telemetry ([catalogue](docs/v0.1/t1-catalogue.md)) |
| **Reference Miniapp** (`PithomLabs/miniapps`) | Pinned checkout proving classes, UI, and Studio independence (see `.miniapps-pin`) |
| **Role 2a Sprite** | Dedicated conversational runtime — proposals only, no business authority, no production credentials |
| **Role 2b Machine** | Deterministic Core + durable state — validates, decides, executes, reconciles |
| **Fly Connectors** | Controlled provider-call routing and credential custody |

Agent-facing surfaces, per [AGENTS_PROTOCOL.md](AGENTS_PROTOCOL.md):
the `studio` CLI is the canonical operational interface; the
typed SDK, Skills, and admission diagnostics complete the set.
All surfaces agree on one set of contracts, policies, and evidence.

Two conversations exist: the **business conversation**
(user ↔ Miniapp — permanent, authoritative, tenant-owned, recorded
in MiniappSpec) and the **execution record** (Core ↔ Effects —
journaled dispatch, attempts, reconciliation). Users never connect
directly to a Sprite terminal.

Data: Neon-first PostgreSQL (see [docs/dev-contract.md](docs/dev-contract.md)).
Tenant-owned tables require row-level security; provider
credentials stay at the connector boundary, never in Miniapp runtimes.

Studio is domain-agnostic: it owns generic development
infrastructure, while each Miniapp owns its business
domain (see [ADR-0017](docs/adr/0017-domain-agnostic-studio.md)).

## v0.1.0 baseline (accepted history — not the v0.2.3 surface)

Per accepted trackers and evidence (see `plans/`); v0.2.0 G0
retired the hosted product surface below while keeping the
runtime/kernel core:

- **Conversation infrastructure** (Phase A, accepted; RETIRED in
  v0.2.0 G0 with Gateway/agent paths) — evidence in
  [docs/gateway-phase-a-evidence.md](docs/gateway-phase-a-evidence.md).
- **B/C runtime** (M5, retained core): the K1–K8 kernel with
  durable tick/batch cancellation, fencing, and redrive — 26/26
  acceptance rows with Memory/PG18 race-enabled proof.
  ([evidence](plans/evidence/wu-bc/rows-6-19-11-23-reverify.md)).
- **Real local agent loop** (M3, RETIRED in v0.2.0 G0 with
  mcp/tools): MCP/tool unit suites, live Neon agent-cycle legs,
  and a real local coding-agent loop
  ([evidence](plans/evidence/wu-mcp2/m3-closeout.md)).
- **v0.1.0 platform**: locked T1 catalogue, Class A–D Golden Path
  reference Miniapp (AI-disabled), eight-stage lifecycle
  acceptance, independence battery, and release gates
  ([evidence](plans/evidence/v0-impl/)). Reference Miniapps now
  live in `PithomLabs/miniapps` (pinned).

v0.2.3 direction: framework + toolchain + conformance; the v0.2.0
tracker remains the historical record of that construction
([v0.2.0 tracker](plans/miniapp-studio-v0.2.0/todo.md)).

## Limitations

- Class D durable execution runs in `t1/durable` + the
  reference Miniapp; DBOS-backed D remains a separately gated
  option, not the reference path.
- Operator session issuance (F1) remains open. G-01 stale-`PENDING`
  ownership is remediated in v0.2.12 through fenced K6↔K5 transitions and
  durable send permits; the declarative MiniappSpec read-only write gate
  remains a separate owner decision. See `docs/release-v0.2.12.md`.
- Live Neon, Fly, and credential operations run only in the
  owner's terminal with explicit authorization — never from an
  unattended agent session.
- Database-backed development is local-first: disposable Docker
  PG18 via `task dev:test` (no Neon needed). Neon branch bindings
  are only for hosted legs (`task dev:test:neon`, owner-terminal).

## Prerequisites

- Go 1.27+ · [Task](https://taskfile.dev) (`task`) · Git · Docker
  (only for container-based Miniapp tracks)
- Docker (for the local PG18 test lanes; no Neon account needed
  for local development/testing)
- A Neon account with an owner-provisioned branch binding only
  for hosted legs, and a Fly.io account for owner-authorized
  hosted Sprite/Machine work

## Quickstart

```sh
git clone https://github.com/PithomLabs/miniapp-studio
cd miniapp-studio
task --list            # every documented entry point

go build ./...         # root module
task kernel:test       # kernel T1: format + vet + full -race suite (no DB)
# Reference Miniapp suites moved to PithomLabs/miniapps (P1-later):
#   task --dir <miniapps-checkout> mompop:test       # format + vet + full -race suite (DB legs skip)
#   task --dir <miniapps-checkout> mompop:host:test  # Docker-backed host suite
# (Studio CI pins the checkout via .miniapps-pin; see D-P1-08.)

# Database-backed work is local-first (Docker PG18, no Neon):
task dev:test          # complete local PG18 gate (self-provisioning)
task dev:setup         # hosted-leg preflight only: metadata, endpoint, TLS, live version
task dev:doctor        # diagnose toolchain, endpoint, database, migrations
```
Testing is local-first: `task dev:test` runs the complete gate on
disposable Docker PG18 (no Neon); `task dev:test:neon` runs the
narrow hosted proof owner-side after a green local proof.

`task kernel:test:db` runs the PG18 adapter leg against an
owner-managed Neon branch (see `task kernel:db:check` and
[neon-branch-prerequisites](docs/architecture/neon-branch-prerequisites-v2.md)).
Run `task policy:check` before adding or changing any dependency.

## Repository layout

| Path | Contents |
|---|---|
| `cmd/studio/` | The `studio` CLI (`dev`, `config`, `contract`, `flow`) |
| `kernel/` | Separate Go module: K1–K8 execution kernel + canonical Postgres adapter (`pgstore/`) + conformance suites (`kerneltest/`) |
| `t1/` | Separate Go module: Miniapp application-support catalogue (15 packages, locked) |
| `sdk/`, `runtime/` | Separate Go modules: v3 authoring SDK + execution runtime |
| `gateway/` | Supervisor process/Runner remnant (Studio-internal) |
| `grants/`, `broker/`, `receipts/` | Authorization, lease broker, audit ledger (per-package migration chains) |
| `pgutil/`, `dbenv/`, `testdb/` | Pool/migrate primitives, environment binding, test provisioning |
| `admit/`, `connector/`, `deploy/` | Admission, connection/capability contracts, trusted releaser |
| `secrets/`, `secretspan/` | Credential registry + span redaction |
| `spec/`, `flowtranslate/`, `wireschema/` | Intent record, flow translation, wire shapes |
| `fly/` | Fly Machine/Sprite lifecycle contracts + adapters, connector custody |
| `scripts/` | Executable operations (each area pairs scripts with Taskfile targets) |
| `docs/` | Architecture, ADRs, contracts, evidence records |
| `plans/` | Work plans, trackers, and versioned evidence bundles |

Reference Miniapps live in `PithomLabs/miniapps` (P1-later; pinned via
`.miniapps-pin`). The v1 control plane (`server/`, `store/`), agent
surface (`mcp/`, `tools/`, Gateway command handling), and `e2e/` suites
were retired in v0.2.0 G0.

## Docs index

- [docs/v0.1/t1-catalogue.md](docs/v0.1/t1-catalogue.md) — T1 package catalogue (locked)
- [docs/v0.1/golden-path.md](docs/v0.1/golden-path.md) — reference Miniapp guide
- [docs/v0.1/boundary.md](docs/v0.1/boundary.md) — Studio-vs-Miniapp boundary explainer
- [docs/v0.1/ops.md](docs/v0.1/ops.md) — prerequisites, build/test/release/migration/recovery
- [docs/v0.1/gates.md](docs/v0.1/gates.md) — release gates + go/no-go pack
- [docs/v0.1/release-notes.md](docs/v0.1/release-notes.md) — v0.1.0 notes + maintenance rules
- [docs/architecture/technology-boundary-policy-v2.md](docs/architecture/technology-boundary-policy-v2.md) — approved substrate (Go, Neon/pgx PG18, River/DBOS matrix; v1 preserved as historical text)
- [docs/architecture/api-v3-authoring.md](docs/architecture/api-v3-authoring.md) — API v3 authoring/admission contract + responsibility table
- [docs/architecture/ex-traceability.md](docs/architecture/ex-traceability.md) — generated LC×EX and Twelve-Factor×EX matrices
- [docs/architecture/growth-gate-template.md](docs/architecture/growth-gate-template.md) — Framework Growth Gate proposal template
- [docs/architecture/library-extensions.md](docs/architecture/library-extensions.md) — extension-only provider architecture
- [docs/architecture/provider-integrations.md](docs/architecture/provider-integrations.md) — provider inventory and migration plan
- [framework-contract/v0.2.12.json](framework-contract/v0.2.12.json) — frozen release-contract manifest (v0.2.12); [v0.2.11.json](framework-contract/v0.2.11.json), [v0.2.10.json](framework-contract/v0.2.10.json), [v0.2.9.json](framework-contract/v0.2.9.json), [v0.2.8.json](framework-contract/v0.2.8.json), [v0.2.7.json](framework-contract/v0.2.7.json), [v0.2.6.json](framework-contract/v0.2.6.json), [v0.2.5.json](framework-contract/v0.2.5.json), [v0.2.4.json](framework-contract/v0.2.4.json), [v0.2.3.json](framework-contract/v0.2.3.json) and [v0.2.0.json](framework-contract/v0.2.0.json) are preserved history
- [docs/release-v0.2.12.md](docs/release-v0.2.12.md) — v0.2.12 G-01 ownership release notes, compatibility, freeze status and limitations
- [docs/release-v0.2.11.md](docs/release-v0.2.11.md) — v0.2.11 release notes, migration guide, freeze status and limitations
- [docs/release-v0.2.9.md](docs/release-v0.2.9.md) — v0.2.9 release notes, ops pointers, migration guide and limitation disclosure
- [docs/release-v0.2.8.md](docs/release-v0.2.8.md) — v0.2.8 release notes (historical)
- [docs/release-v0.2.7.md](docs/release-v0.2.7.md) — v0.2.7 release notes (historical)
- [docs/release-v0.2.6.md](docs/release-v0.2.6.md) — v0.2.6 release notes (historical)
- [docs/release-v0.2.5.md](docs/release-v0.2.5.md) — v0.2.5 release notes (historical)
- [docs/release-v0.2.4.md](docs/release-v0.2.4.md) — v0.2.4 release notes (historical; tags preserved)
- [docs/release-v0.2.3.md](docs/release-v0.2.3.md) — v0.2.3 release notes (historical)
- [docs/release-v0.2.0.md](docs/release-v0.2.0.md) — v0.2.0 release notes (historical)
- [docs/architecture/freeze-guidance.md](docs/architecture/freeze-guidance.md) — freeze policy, change classes, agent workflow
- [docs/dev-contract.md](docs/dev-contract.md) — database-backed development contract
- [docs/adr/](docs/adr/) — architecture decision records (incl. `kernel/0001-txpolicy-cancel-authz.md`)
- [docs/roadmap-2026-11-25.md](docs/roadmap-2026-11-25.md) — historical phase roadmap snapshot
- [AGENTS_PROTOCOL.md](AGENTS_PROTOCOL.md) — agent-driven development and delivery protocol
- [PRINCIPLES.md](PRINCIPLES.md), [SKILLS.md](SKILLS.md) — engineering principles and operating constitution

## Contributing

Humans: pick up a tracked work item under `plans/`, keep evidence
with the work, and follow the repo's Taskfile-first convention
(repeatable operations ship as scripts behind `task` targets).

AI-assisted development: see [AGENTS.md](AGENTS.md) — it holds all
agent operating instructions (invariants, boundaries, workflows,
commands, evidence rules, autonomy, prohibitions).

## License

MIT
