# Miniapp Studio

Miniapp Studio is a **multi-tenant operating platform for governed
AI-assisted business work**. A business owner describes a business
process in ordinary language; Studio helps turn that requirement
into a working application, asks for clarification instead of
silently guessing, presents verifiable implementation evidence,
obtains human decisions where required, and eventually deploys an
approved application — all through one durable Studio conversation,
without managing terminals, coding-agent sessions, or cloud
infrastructure.

The intended customer value is not simply code generation. It is
the ability to create, inspect, govern, operate, and evolve
software that fits the customer's business process without having
to become a software engineer or surrender control to an opaque
agent.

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
execution state, and deployment authority live in Studio's own
records, not in MiniappSpec.

## Architecture and core concepts

One central **control plane** serves multiple tenants; each tenant
has application workspaces. Serving an application involves:

| Component | Owns |
|---|---|
| **Miniapp Studio** (this repo) | Tenant conversations, requirements, builds, approvals, artifacts, deployments, audit |
| **Miniapp framework** | Application framework, MiniappSpec interpretation, tool invocation, policy, audit boundaries |
| **Execution kernel** (`kernel/`, own Go module) | Primitives K1–K8: identity, tenancy, authz, audit, journal, idempotency, retry, receipts |
| **Builder Sprite** | One dedicated, long-lived development workspace per application; builds, tests, Agent Gateway |
| **Runtime Sprite** | Runs the approved Miniapp artifact only — no agent, no Gateway, no dev tools |
| **Agent Gateway** | Signed command handling, agent supervision, session bookkeeping, event translation, callback outbox |
| **Fly Connectors** | Controlled provider-call routing and credential custody |

Interfaces, per [AGENTS_PROTOCOL.md](AGENTS_PROTOCOL.md): the `studio`
CLI is the canonical operational interface; Studio MCP complements
it for agent tool discovery; a versioned HTTP API and a human UI
round out the four surfaces. All four share one set of application
services, domain rules, and authorization policies.

Two conversations exist: the **business conversation**
(user ↔ Studio — permanent, authoritative, tenant-owned) and the
**execution conversation** (Studio ↔ Gateway ↔ coding agent —
internal protocol state). The user never connects directly to a
Sprite terminal.

Data: Neon-first PostgreSQL (see [docs/dev-contract.md](docs/dev-contract.md)).
Tenant-owned tables require row-level security; provider
credentials stay at the connector boundary, never in Builders.

## Current capabilities

Per current trackers and evidence (see `plans/`):

- **Conversation infrastructure** (Phase A, accepted): tenant
  conversations, approvals, artifacts, secret sanitization,
  shutdown recovery — evidence in
  [docs/gateway-phase-a-evidence.md](docs/gateway-phase-a-evidence.md).
- **B/C runtime** (M5): the K1–K8 kernel with durable tick/batch
  cancellation, fencing, and redrive — 26/26 acceptance rows with
  Memory/PG16/PG18 race-enabled proof
  ([evidence](plans/evidence/wu-bc/rows-6-19-11-23-reverify.md)).
- **Real local agent loop** (M3): MCP/tool unit suites, live Neon
  agent-cycle legs, and a real local coding-agent loop
  ([evidence](plans/evidence/wu-mcp2/m3-closeout.md)).

## Limitations

- Class D durable execution (WU-RTD) is separately gated and not
  implemented.
- Operator session issuance (F1) and stale-`PENDING` ownership
  (G-01) remain open; consequential Miniapp business writes stay
  disabled until G-01 is fixed and accepted.
- Live Neon, Fly, and credential operations run only in the
  owner's terminal with explicit authorization — never from an
  unattended agent session.
- Database-backed development requires an owner-provisioned Neon
  branch binding (Neon-first; no self-hosted Postgres in this
  workflow).

## Prerequisites

- Go 1.27+ · [Task](https://taskfile.dev) (`task`) · Git · Docker
  (only for container-based Miniapp tracks)
- A Neon account with an owner-provisioned branch binding for any
  database-backed dev/test work
- A Fly.io account for Sprite-related work

## Quickstart

```sh
git clone https://github.com/PithomLabs/miniapp-studio
cd miniapp-studio
task --list            # every documented entry point

go build ./...         # root module
task kernel:test       # kernel T1: format + vet + full -race suite (no DB)
task mcp:test          # MCP/tool unit suites (live legs skip without a DB binding)

# Database-backed work (needs the owner-provisioned Neon binding):
task dev:setup         # preflight: metadata, endpoint, TLS, live version
task dev:doctor        # diagnose toolchain, endpoint, database, migrations
task dev:init          # ensure the shared dev database (idempotent)
task dev:test          # database-touching test packages, serially
```

`task kernel:test:db` runs the PG16/PG18 adapter legs against
owner-managed Neon branches (see `task kernel:db:check` and
[neon-branch-prerequisites](docs/architecture/neon-branch-prerequisites-v1.md)).
Run `task policy:check` before adding or changing any dependency.

## Repository layout

| Path | Contents |
|---|---|
| `cmd/studio/` | The `studio` CLI (`serve`, `migrate`, `gateway`, `dev`, `app`, `mcp`, …) |
| `kernel/` | Separate Go module: K1–K8 execution kernel + canonical Postgres adapter (`pgstore/`) + conformance suites (`kerneltest/`) |
| `mcp/`, `tools/` | Studio MCP server and agent tool implementations |
| `gateway/` | Agent Gateway (Sprite-side command handling, supervision, outbox) |
| `server/`, `store/` | Control-plane services and persistence |
| `admit/`, `approve/`, `grants/` | Admission, approvals, authorization |
| `dbenv/`, `secrets/`, `broker/` | Environment binding, credential registry, lease broker |
| `scripts/` | Executable operations (each area pairs scripts with Taskfile targets) |
| `e2e/` | End-to-end suites |
| `docs/` | Architecture, ADRs, contracts, evidence records |
| `plans/` | Work plans, trackers, and versioned evidence bundles |

## Docs index

- [docs/architecture/technology-boundary-policy-v1.md](docs/architecture/technology-boundary-policy-v1.md) — approved substrate (Go, Neon/pgx, River/DBOS matrix)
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
