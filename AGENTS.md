# AGENTS.md — AI-agent operating instructions for Miniapp Studio

This file is the single entry point for AI-assisted development in
this repository. Human readers start at [README.md](README.md).

> **Agents must follow both this file and
> [AGENTS_ZERO_CLI.md](AGENTS_ZERO_CLI.md).** This file covers
> repository guidance (invariants, boundaries, navigation,
> workflows, commands); AGENTS_ZERO_CLI.md covers the
> zero-CLI operating model (autonomous execution, credential
> handling, blocker handoffs, verification honesty, human
> authority). Neither stands alone.

Precedence: the explicit task instruction wins; then governing
plans, ADRs, and phase gates; then this file; then the general
standards below. On any genuine conflict, stop and report it —
never silently reinterpret frozen architecture.

Authoritative companion standards (normative, not duplicated
here): [AGENTS_GUIDELINES.md](AGENTS_GUIDELINES.md) (engineering
contract, security pre-flight, testing standard, sign-off
checklist), [AGENTS_TODO.md](AGENTS_TODO.md) (todo workflow:
todo plan, live tracker, evidence, review prompts),
[PRINCIPLES.md](PRINCIPLES.md) (root-cause-first
investigation), [SKILLS.md](SKILLS.md) (operating constitution),
[AGENTS_PROTOCOL.md](AGENTS_PROTOCOL.md) (agent development
protocol), and the [`studio-ops` skill](.agents/skills/studio-ops/SKILL.md)
(Taskfile-first delivery, versioned evidence, affected-only
testing, one tracker).

## 1. Architectural invariants (do not violate)

- **Miniapp/Go exclusivity:** Miniapp is the only application
  framework; Go is the only implementation language; MiniappSpec
  v4 is the user-intent record only (never an execution
  specification); the Miniapp runtime is the only execution
  model. Enforce programmatically at validation/admission/build/
  test/deploy boundaries.
- **Kernel K1–K8** (`kernel/`, separate Go module): identity,
  tenancy, authz, audit, journal, idempotency, retry, receipts.
  No ninth primitive. One canonical Postgres adapter
  (`kernel/pgstore`); no second store, no DBOS/River inside the
  kernel (see `docs/adr/0003-dbos-adoption-studio.md` for the
  evaluated boundary).
- **Authority/execution separation:** each Miniapp's durable
  records (Role 2b Core) are the source of truth; Sprite files,
  sessions, and dispatch records are execution state reconciled
  with them. Tenant-owned tables require RLS enabled and forced.
- **Trust boundaries:** Miniapp runtimes never hold production
  connector credentials (scoped refs only; custody stays at the
  connector/operator boundary); agents never self-approve;
  clarification, proposal, and authorization stay distinct
  operations.
- **Open decisions:** F1 (operator sessions) and G-01 (stale
  `PENDING` ownership) stay open — no consequential business
  writes, no F1/G-01 bypass. Class D (WU-RTD) is separately
  gated; do not start it from unrelated work.
- **Domain-agnostic Studio:** Studio owns generic
  development infrastructure only (intent/contracts, API
  v3/classes, skills, capabilities/authorization,
  lifecycle/isolation, validation/evidence/audit,
  budgets, provider mechanisms, deploy). Business
  entities, rules, schemas, workflows, and approvals
  belong in each Miniapp. Never add domain concepts
  (`Invoice`, `PayrollRun`, …) to Studio core; see
  `docs/adr/0017-domain-agnostic-studio.md`. Apply its
  A–E filter before adding any abstraction.

## 2. Technology boundaries

Approved substrate (authoritative:
[technology-boundary-policy-v1.md](docs/architecture/technology-boundary-policy-v1.md)):
Go 1.27, Neon PostgreSQL via pgx (PG18 gate per amended ADR-004),
River/DBOS only per the Class A–D matrix, MCP Go SDK,
`sprites-go`. Provider SDKs live in Miniapp application packages
only — never in framework core (`kernel`, `server`, `store`,
`admit`, `approve`, `dbenv`, `secrets`, `broker`). Direct
`dbos-inc/*` / `riverqueue/*` imports belong only in centralized
adapter packages. **Run `task policy:check` before adding or
changing any dependency**; a new database, queue, engine, or
provider needs explicit Owner approval in a new policy version.

## 3. Repository navigation

- Two Go modules: root (`github.com/PithomLabs/miniapp-studio`)
  and `kernel/` (`github.com/PithomLabs/miniapp-studio/kernel`).
  `kernel:check` enforces the module boundary (kernel never
  imports the parent).
- `cmd/studio/` — CLI (`dev`, `config`, `contract`, `flow`;
  note: no `--help` flag — it errors with the command list).
  `grants/`, `broker/`, `receipts/` — authorization, lease
  broker, audit ledger (per-package migration chains).
  `pgutil/`, `dbenv/`, `testdb/` — pool/migrate primitives,
  environment binding, test provisioning. `admit/`,
  `connector/`, `deploy/` — admission, connection/capability
  contracts, trusted releaser. `gateway/` — supervisor
  proc/Runner remnant (Studio-internal). `sdk/`, `runtime/`,
  `t1/` — v3 authoring SDK, execution runtime, application
  catalogue (separate modules). `scripts/<area>/` — executable
  ops paired with Taskfile targets. (v0.2.0 G0 retired the v1
  control plane: `server/`, `store/`, `mcp/`, `tools/`,
  Gateway command handling, `approve/`, `e2e/`.)
- `docs/` — architecture, ADRs, contracts (`dev-contract.md`),
  evidence records. `plans/` — work plans, per-execution
  trackers, and versioned evidence bundles (`plans/evidence/`).
- Current program state: `plans/miniapp-studio-v0.2.0/todo.md`
  (v0.2.0 implementation tracker, one live tracker per execution;
  versioned step evidence under `plans/evidence/v0-2-0-impl/`).

## 4. Implementation workflow

- **Root-cause standard** (brief form; full text in
  [AGENTS_GUIDELINES.md](AGENTS_GUIDELINES.md) §§1, 7–8 and
  [PRINCIPLES.md](PRINCIPLES.md)): reproduce on the unmodified
  baseline, identify the violated invariant and mechanism, fix at
  the owning component, add a red-then-green regression test,
  exercise concurrency/crash/malformed/unauthorized paths, and
  state residuals. Never weaken a test to pass; never claim a
  fake-backed test proves a live capability (label evidence:
  code-verified / unit / integration / live / unverified).
- **Taskfile-first, zero-CLI** (per `studio-ops` skill): any
  repeatable human operation ships as a repo-owned script under
  `scripts/<area>/` exposed through a Taskfile target FIRST.
  Owner runs `task <name>`, never assembles shell — see
  [AGENTS_ZERO_CLI.md](AGENTS_ZERO_CLI.md) §§1–3 for the full
  operating model. Follow each area's `lib.sh` (exit codes,
  redaction, never-overwrite logs) and script gates (`bash -n`,
  no `set -x`/xtrace near secrets, `chmod +x` new scripts —
  `write_file` doesn't set it).
- **Evidence:** every evidence-producing terminal command lands
  in a versioned `<stem>-vN.log` under the work unit's evidence
  dir (first free N, never overwrite), with command, exit code,
  and target SHA in the header. Secrets never reach stdout,
  logs, or Git — redact against a 0600 patterns file, verify
  absence after, refuse (delete the artifact) on leak.
- **Testing:** affected-only — run what the change requires and
  justify each run; carry prior greens forward; a test that
  cannot run is NOT RUN or BLOCKED, never PASS. Deterministic
  barriers/fault seams over sleeps and `-count` inflation.
- **Tracking:** one common tracker per execution (see
  `plans/prompt74/todo.md` pattern); update at every phase
  boundary, stop, or blocker. Never scatter status ad-hoc.
- **Skills:** when a reusable pattern recurs (operations bundle,
  review protocol, debug loop), write/update a validated agent
  skill and use it.

## 5. Commands and gates

Discover via `task --list`. Tasks orchestrate `studio`/`go`
commands; they never reimplement application logic.

| Need | Command |
|---|---|
| Kernel T1 (format+vet+full `-race`, no DB) | `task kernel:test` |
| Kernel T2 (Neon PG18 branch) | `task kernel:db:check`, `task kernel:test:db` |
| Kernel static gate (format+vet+module boundary) | `task kernel:check` |
| Dev DB setup/doctor/test | `task dev:setup`, `dev:doctor`, `dev:test` |
| Secrets sync/activate (staging vs activation split) | `task dev:secrets-sync`, `dev:secrets-activate` |
| Test gates (P7: local-first) | `task dev:check` (static), `task dev:test` (local Docker PG18 gate), `task dev:test:focused`, `task dev:test:neon` (owner-terminal narrow hosted proof), `dev:test:release` (sequence) |
| Dependency policy gate | `task policy:check` |
| Script suites | `go test ./scripts/ -run 'Test<Area>'` |

Standard Go gates: `gofmt -l .`, `go vet ./...`, `go build ./...`,
`go test -p 1 ./...`, plus `-race` on the touched packages. DB
verification follows [docs/dev-contract.md](docs/dev-contract.md):
Neon-first, PG18 gate, disposable run databases, production
refused. Note: this supersedes the PG19/`127.0.0.1:5434` baseline
in `AGENTS_GUIDELINES.md` §8.3 per the amended ADR-004 owner
decision; kernel adapter tests use an owner-managed Neon PG18
branch (the Docker flow is retired per TB8).

## 6. Autonomy rules

- Work autonomously while the next step is clear: routine reads,
  edits, tests, and verification need no confirmation.
- Ask the owner only for genuine product/authorization decisions
  (scope, credentials/MFA/access grants, dashboard-only config,
  explicit GO). Never ask about facts discoverable in the repo.
- Stop (report, don't work around) for: genuine
  structural/security/frozen-architecture violations, auth or
  policy-gate refusals, operations outside authorization, or a
  review gate awaiting owner inspection. A claimed success you
  did not observe is not done — re-run or mark unverified.
- Outward-facing actions (tasks, messages, publishes, deploys)
  need the user's own ask. A review gate ("I'll check before you
  continue") defers everything past it until explicit approval.

## 7. Prohibited changes

- No commits, pushes, tags, deploys, branch operations, or
  history rewrites without the exact requested write in-session.
- No live Neon/Fly mutations, provisioning, credential operations,
  or model spend outside explicitly authorized owner-terminal
  runs. No production database operations, ever, from an agent
  session.
- No edits to frozen plans, ratified ADRs, accepted reviews, or
  locked contracts without explicit instruction (versioned
  amendment with a recorded decision instead).
- No new kernel primitives, persistence adapters, workflow
  engines, frameworks, or Miniapp bypasses.
- No secrets, credentials, tokens, or DSNs in chat, code, logs,
  configs, or commit messages.
- No test weakening (skips, narrowed runs, deleted/edited
  assertions) to obtain green; no `git stash`/`reset --hard`/
  `clean` to hide state; no narrowing a failing run to pass it.
- No second scheduler/runtime/client invented beside an existing
  seam; no scope expansion beyond the authorized work unit.
