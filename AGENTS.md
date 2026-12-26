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
- **Open decisions:** F1 (operator sessions) stays open — no F1 bypass.
  G-01 (stale `PENDING` ownership) is remediated in v0.2.12 with fenced
  K5/K6 ownership and durable send permits; preserve its evidence and
  the remaining MiniappSpec read-only gate unless separately authorized.
  Class D (WU-RTD) is separately gated; do not start it from unrelated work.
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
[technology-boundary-policy-v2.md](docs/architecture/technology-boundary-policy-v2.md)):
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
- Current program state: `plans/v0.2.10/todo.md` (v0.2.10
  implementation tracker, one live tracker per execution;
  versioned step evidence under `plans/evidence/agent-runtime/` and
  `plans/evidence/v0-impl/`). The
  v0.2.4-v0.2.9 trackers and evidence remain historical records.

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

## 6. Standing execution mandate (adopted 2026-12-11, prompt11)

The owner delegates **execution, not architectural sovereignty**.
This section is the standing authorization for ordinary work;
explicit task instructions still win on conflict (precedence,
top of file). Everything in §§1–5 and §7 remains binding under
this mandate — autonomy never overrides an invariant.

### 6.1 Continuous execution

- Implementation Plan V3, approved ADRs, locked architecture,
  and the canonical tracker (§3) are standing authorization for
  work within their scope. Routine engineering details,
  bounded remediation, and progression to the next unblocked
  card need **no** per-card owner approval.
- Per card: implement → test (pinned tasks, honest labels) →
  versioned evidence → tracker update → focused commit →
  select and start the next unblocked card. A completed card
  is a reason to advance, not to stop or request a new prompt.
- Document assumptions in evidence/tracker; preserve
  reversibility. Never ask about facts discoverable in the repo.

### 6.2 Autonomous remediation

When a defect, failure, or review finding appears: determine
root cause (root-cause standard, §4); if the correction fits
the approved architecture and card scope, implement the
smallest sound fix at the owning component, add red-then-green
regression tests, run relevant gates, record evidence, and
continue. Bounded findings at review checkpoints are fixed
autonomously and re-reviewed where the boundary warrants it —
not escalated for routine approval.

### 6.3 Independent adversarial review checkpoints

Mandatory independent reviews (reviewer independent of the
implementation author where possible; inspect source, call
paths, tests, evidence — never summaries):

- G2-02 credential Mint / Effect boundary (focused review of
  the design amendment before implementation);
- integrated G2 (grants, Connector custody, broker, Effect,
  Capability);
- post-G3 framework enforcement integration;
- pre-G6 release readiness.

Additional reviews only for a newly introduced trust boundary,
authority mechanism, persistence guarantee, public contract, or
durable invariant that materially increases risk — never per
ordinary card. On PASS, execution resumes/continues
automatically. On bounded findings, fix + focused re-review
and continue. On a structural blocker, stop that workstream,
preserve the tree, document the conflict with evidence, and
escalate (§6.4).

### 6.4 Stop conditions (only these)

Stop claiming progress and escalate **only** for:

1. **Structural blocker** — the approved architecture cannot
   safely satisfy a required guarantee; an authority/ownership/
   trust-boundary source is genuinely undefined or
   contradictory; the only sound solution changes a locked
   ADR, approved scope, or product direction; the Effect model
   cannot safely support required behavior.
2. **Owner-reserved decision** — new architecture/scope
   decision, product-direction change, destructive data or
   infrastructure operation.
3. **Privileged/live operation** — credentials or access
   missing; live Neon/Fly operations; push, merge, release,
   production deploy (see §7).
4. **Mandatory review checkpoint** (§6.3) awaiting independent
   review, or fallen at a structural blocker.

Before escalating: exhaust agent-side investigation (repo, V3,
ADRs, implementation) — never escalate a question governing
documents already answer. Failed tests and ordinary
uncertainty are engineering work, not escalation triggers. A
claimed success you did not observe is not done — re-run or
mark unverified/SKIP/NOT RUN honestly.

### 6.5 Complete V3 delivery is the assignment

The assignment is the **entire approved V3 (G0–G6)**, not the
current card or workstream. This includes all remaining cards
and dependencies, the three-layer Capability System, API v3 +
agent enforcement, config/credentials/authorization/broker/
Connector, durable Effects/fencing/reconciliation, Fly
Machine/Sprite lifecycle, PG18/Neon requirements, Skills/
admission/provenance/conformance/manifest/freeze, DX/docs/
scaffolding, and all acceptance/evidence/release gates —
including **all non-owner-controlled G6 work** (release-
candidate verification, freeze checks, acceptance evidence,
final release readiness). Stop in G6 only where live hosted
operations, explicit approvals, or release authority belong to
the owner.

- **Scope completion:** a workstream is done only when source
  exists, acceptance passes, positive+negative tests pass,
  relevant integration/concurrency/failure cases are covered,
  required enforcement is present, docs/Skills/scaffolding are
  aligned, evidence is reproducible, deferred limitations are
  honest, and required independent review has passed. The V3
  acceptance matrix is final authority.
- **Preserve completed work:** verify, don't repeat. Reopen
  only on concrete evidence of regression, invalid acceptance,
  or structural defect. The tracker records progress; it never
  silently redefines or reduces approved V3 scope.
- **No scope reduction:** never omit/postpone/downgrade a V3
  deliverable because it is absent from the current prompt,
  inconvenient, superficially similar to existing code, or
  past the first green milestone. Defer only where V3 permits,
  a documented dependency blocks, or an owner decision is
  required. Missing generic capability → Framework Growth
  Gate (§1/ADR-0017 filter), never a private workaround.

### 6.6 Communication

Milestone reports, not routine interruptions: completed work
+ SHAs, gate/evidence results, significant in-authority
decisions, remaining dependencies, checkpoint verdicts, and
genuine blockers/owner-only actions. Do not stop to ask what
is next when the approved plan already determines it.
**Default: continue execution autonomously.**

## 7. Prohibited changes

- Commits are authorized under the standing mandate (§6) as
  focused per-card commits following repository conventions.
  No pushes, tags, merges, releases, deploys, branch
  operations, or history rewrites without explicit owner
  authorization. (This amends the commits item in
  AGENTS_ZERO_CLI.md §5 under the owner-approved mandate of
  2026-12-11; every other human-authority boundary there is
  unchanged. The mandate is the explicit authorization the
  companion standards refer to.)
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

## 8. Agent-Ready and Durable Miniapp Standard

Normative external-agent guidance:
[docs/architecture/agent-ready-durable-miniapp-standard-v1.md](docs/architecture/agent-ready-durable-miniapp-standard-v1.md)
(ARD-1..ARD-13 re-anchored to the current architecture). The
interoperability surface is
[docs/architecture/framework-interoperability-v1.md](docs/architecture/framework-interoperability-v1.md):
the digest-verified contract artifact plus API v3, not an MCP server.

When building or reviewing a Miniapp: API v3 is the only operation
boundary; tenant/principal come from trusted ingress; capability
kind/effect is declared and cannot be reclassified; consequential
work uses a durable approval; unknown outcomes reconcile or hold;
budgets reserve before a provider send and fail closed without a cap
row; evidence is sanitized.
