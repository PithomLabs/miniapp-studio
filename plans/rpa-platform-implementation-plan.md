# RPA Platform Implementation Plan (Prompt 38)

Canonical, dependency-ordered implementation plan for the Miniapp
Studio RPA Platform Grand Vision. Planning-only artifact: no code,
migrations, or infrastructure changes were made to produce it.
Companion: `plans/rpa-platform-consolidated-review.md` (finding
dispositions). Precedence: owner decisions → Ultimate Roadmap →
ADRs → this plan's frozen contracts → task prompts.

## 1. Executive implementation strategy

Build the smallest complete slice that proves the architecture,
while tracking the whole vision so nothing is lost. Concretely:

1. **Verify F0 is closed** (baseline verification + residual gaps
   only — remediation is implemented and live-verified at v32).
2. **Freeze thin R0 contracts** (semantics and invariants, not
   schemas): glossary, Automation lifecycle, triggers, webhook
   ingress, bounded control flow, agent-step boundary, version
   pinning, durable-wait semantics, minimum tenancy.
3. **Let W1 pull the runtime**: implement only generic machinery
   a concrete W1 stage requires (webhook ingress, dispatch,
   waits, evidence/query, discovery/validation).
4. **Compose W1** from business Miniapps, one provider set with
   real sandboxes, one Skill, one Automation — no new primitives.
5. **Prove generality with W2** (zero runtime changes), then
   productize R1–R8.

MVP-first, roadmap-complete: §21 maps every Grand Vision
requirement to a package, TODO, or explicit rejection.

## 2. Consolidated review disposition

Three source reviews reconciled (Z ≡ Claude counted once;
DeepSeek independent; owner consolidation governs ties). Full
matrix: `plans/rpa-platform-consolidated-review.md`. Net effect:

- Accepted: thin-freeze + W1-pull sequencing; bounded control
  flow; durable-wait contract + ADR-001 gate; version pinning +
  locks; agent-step contract + taint/provenance; first-class
  webhook ingress + generic poll source; minimum W1 tenancy;
  framework-owned evidence; B0 approvals for W1 gates; honest
  unavailable-capability handling; usage-event recording.
- Amended: no universal delivery-ID fallback (provider-specific
  declared strategies); Skills Markdown-first (DB catalog later).
- Rejected: max-class Automation rule (replaced by
  orchestration-boundary classification); framework-first build;
  P1–P14 as platform primitives; canonical business ontology.

## 3. Canonical glossary and architecture invariants

One term per concept (supersedes all prior variant lists):

Skill (versioned declarative knowledge, grants nothing) →
agent authors → Automation (tenant-owned, versioned,
immutable-per-version definition) → Steps invoke Capabilities
(typed, versioned contracts) → implemented by Miniapps, bound
per provider by Connectors → tenant Connection + brokered
lease → provider. Triggers (manual, API, schedule, internal
event, poll source, inbound webhook) start/resume Runs.
Gates bind approvals to material hashes. Effects are ledgered.
Evidence is append-only receipts, never remote truth.

Abstraction families (frozen): Automation, Step, Trigger,
bounded Control flow, Gate, Effect, Evidence. Webhook ingress
is a first-class Trigger submodel (endpoint, delivery,
verification, normalized event, routing, invocation). F0
services (identity, tenancy, secrets, broker, persistence,
scheduling substrate, observability) are infrastructure.

Invariants: tenant binding from trusted registration only;
leases short-lived and purpose-bound; UNKNOWN never blindly
retried; runs pin resolved versions for life; agents propose,
humans authorize, agents never self-approve; sandbox/live
never mixed (broker refuses); evidence hash-chained where
tamper claims are made.

### ADR: Centralized Control Plane, Distributed Agent Workspaces (addendum)

**Decision.** Fly Machines host the authoritative Miniapp
Studio control plane (UI, versioned HTTP API, webhook
ingress, identity, authorization, tenancy, execution,
evidence — one Go application initially). Fly Sprites host
coding agents plus a lightweight MCP bridge (stdio
default, Streamable HTTP only for remote clients); no
Sprite UI, public API, backend, database, or business
state. A future Machine-hosted remote MCP endpoint stays
optional, reusing the same services and authorization.

**Transport invariant.** UI, CLI, MCP, and HTTP API are
replaceable interface adapters over shared Studio
application services. They must enforce equivalent
authorization and governance; none owns independent
business logic or authoritative state. CLI and MCP need
not mirror every operation, but every authorized use case
must be reachable without bypassing policy. Deployment
changes presentation and transport, never business
semantics or security guarantees.

**CLI-first agent operations (addendum 2).** The Studio
CLI is the canonical operational interface for coding
agents (deterministic, scriptable, local or remote via
the authenticated API); MCP is complementary (discovery
and tool invocation). The CLI is location-independent:
same commands and contracts against local Studio, remote
Machines, or from inside a Sprite. It is not a Fly tool
and never duplicates business logic.

**Security-first invariant (addendum 2).** Security is a
cross-cutting requirement at every lifecycle stage and
trust boundary (workspace, agent, Sprite, Machine,
provider). No authority by co-location: sharing a Fly
org, Sprite, Machine, workspace, or tenant grants
nothing. Every material boundary carries negative,
failure-injection, and cross-tenant tests; undocumented
assumptions are risks, never guarantees.

**Authority invariant.** Sprite-issued calls authenticate
as short-lived, scoped, revocable workspace identities;
Machines enforce all consequential authorization. No
owner/Fly-org/DB/tenant-provider credential ever lands in
a Sprite. Tenant business path stays Automation →
Capability → Adapter → Connection → Broker → Provider.

**Connectivity baseline (verified 2026-11-28).** Sprite→
Machine over authenticated outbound HTTPS. Sprite
participation in org 6PN/`.internal` is UNVERIFIED in
inspected docs — private networking for this path is
adopted only after demonstrated support (TODO).

## 4. Current implementation/status inventory

Verified against the tree (base commit `340212b` **plus
uncommitted in-flight work** — attestations track: new
`000033_attestations.*`, `devattest*.go`, `attestations.md`,
`rpa-inc4-evidence.md`, `receipts/`, `attest/` plus edits to
broker/invite/capability/cmd/dbenv/store/Taskfile/docs;
authored outside this assignment and preserved untouched).
Statuses rechecked, not trusted from prose:

| Area | Status | Evidence |
|---|---|---|
| Framework MCP transport | Implemented + tested | `transport/mcp` (thin 5-tool adapter over `runtime.Service`, go-sdk); stdio demonstrated test-only via `spikeharness/mcpstdio` |
| Studio MCP bridge | Missing | To build (WP-R14); reuses framework transport |
| Studio CLI surface | Implemented, agent-operability partial | `cmd/studio` (stdlib flag; serve/migrate/provision/gateway/dev + ~20 dev verbs); file/env secrets, `--yes/--dry-run` precedent; JSON ad hoc (no unified `--output`), exit 0/1 + propagated codes; no remote API client auth yet |
| Studio HTTP app + UI | Live | `server/` handlers/templates/login/session; serve entry `cmd/studio/main.go` |
| Fly sprites/connectors SDK layer | Implemented + tested | `fly/` sprites-go v0.2.2 wrappers + fakes + parity/contract tests |
| Sprite→Machine private path | Unverified | Adopt only on demonstrated support (TODO) |
| F0 secrets (inc 1) | Implemented | `secrets/`, server adoption, Taskfile verbs |
| F0 broker (inc 2) | Implemented + live-verified | `broker/`, v32 gate green |
| F0 invitations + capability refresh (inc 3) | Implemented + live-verified | `invite/`, `capability/`, v32 gate green |
| F35-01…06 remediation + 000031/000032 | Implemented + live-verified | `docs/rpa-f0-remediation-evidence.md`, v32 |
| 000033 attestations ledger | In tree, UNCOMMITTED | Part of in-flight work; status TBD in WP-0 |
| Increment 4 work (contacts/intake/scheduling/Miniapps) | Unverified scope, uncommitted | WP-0 audit required before planning reuse |
| Approvals/effects/intent-hash/trust | Implemented (framework) | `contract/`, guidelines; reuse, don't rebuild |
| A/B/C/D taxonomy + ADR-001 gate | Specified + enforced | Guidelines + framework `docs/adr/001-*` |
| B0 approval handlers | Live (reported) | `server/` handlers; verify at W1 wiring |
| Webhook ingress platform contract | Missing | To build (WP-R series) |
| Automation definition/version/run | Missing | To build (WP-R series) |
| Durable-wait substrate decision | Open | ADR-001 gate WP-DW (evidence required) |
| Provider adapters/sandboxes for W1 | Missing | WP-W1X with sandbox verification gate |
| Grand-vision spec artifacts | Absent | `rpa-platform-grand-vision*.md` do not exist |

## 5. MVP definition and non-goals

**MVP:** one real tenant runs Lead-to-Payment end-to-end in
sandbox: inquiry → qualify → estimate → owner approval (B0) →
send → acceptance → schedule → invoice → sandbox payment →
review, with webhook/poll triggers, brokered credentials,
ledgered effects, durable waits across a restart, and queryable
evidence —composed from frozen abstractions with zero runtime
changes for W1's business semantics.

**Non-goals for MVP:** full R1 hierarchy (minimum tenancy only),
R2 catalog UI, R4 ops workspace, R5 promotion UI, R6 onboarding
UX, R7 billing (usage events only), R8 enterprise, parallel
fan-out, outbound delivery machinery, UI-RPA, marketplace,
visual canvas, multi-provider breadth beyond the W1 set.
Sprite MCP bridge + workspace bootstrap are Post-MVP Next
(W1 runs on local agents), as is remote MCP on Machines.
CLI agent-operability hardening (unified machine-readable
output, exit codes, non-interactive confirmation, remote
authenticated mode) is Post-MVP Next except the verbs the
S4 demo itself drives, which conform first (WP-R16).

## 6. F0 security and foundation prerequisites (S0)

- **WP-0.1 F0 baseline verification:** confirm remediation
  tree state, re-run affected suites + adversarial probes,
  reconcile evidence doc vs live v32 results; record residual
  gaps only. No re-implementation without contradictory
  evidence. (Foundation — Required now.)
- **WP-0.2 Increment-4 audit:** map delivered vs planned
  (contacts, intake, scheduling, business Miniapps,
  attestations usage); convert verified deliverables into
  reuse inputs, gaps into S2/S3 packages. (Foundation.)
- **WP-0.3 F35-08 full routing:** Registry.Load for devDSN —
  needs explicit owner GO (conflict-fail may break working
  setups); until then secure audited reads stand.
  (Owner decision; not MVP-blocking.)
- **WP-0.4 Evidence gap review:** remediate any drift between
  remediated code and its evidence claims found during WP-0.1.
  (Foundation, only if gaps exist.)

## 7. R0 thin contract-freeze work (S1)

Contracts as versioned specs + contract tests; schemas stay
evolvable under drift tests. One package per contract family:

- **WP-R0.1 Glossary + artifact relationships + Automation
  lifecycle** (draft → validated → active → suspended →
  deprecated → retired; immutable versions; content hashes).
- **WP-R0.2 Capability contract grammar + versioning +
  availability states** (registered/connected/supported/
  credentialed/attested/deprecated/revoked) + deprecation
  policy + drift/compatibility tests.
- **WP-R0.3 Trigger taxonomy + tenant binding rules** (manual,
  API, internal event, schedule, poll source, webhook) +
  idempotency-key derivation per source.
- **WP-R0.4 Webhook ingress contract** (endpoint lifecycle,
  raw-byte verification, size bounds, persist→ack→async
  dispatch, delivery identity per provider strategy, replay
  window, out-of-order policy, quarantine, rotation overlap,
  per-endpoint rate limits, environment scoping).
- **WP-R0.5 Bounded control flow + composition/error
  semantics** (sequence, typed branch over validated outputs,
  durable wait + timeout, terminals; invalid inputs fail
  closed; iteration/parallel/compensation deferred with
  admission criterion).
- **WP-R0.6 Agent-step contract** (declared I/O schemas,
  validated structured outputs, principal separation,
  taint/provenance labels, budget bounds, replay persistence
  policy) + authoring validation + definition-diff rendering
  rules.
- **WP-R0.7 Gate/Effect/Evidence reuse boundaries** (what the
  framework owns vs what Automations declare; material-hash
  revalidation at effect time; non-reconcilable policy;
  one-effect-per-write rule).
- **WP-R0.8 Minimum W1 tenancy + hierarchy semantics**
  (scoping key, delegation/inheritance decisions,
  connection ownership; flat implementation allowed, hierarchy
  contradictions forbidden) + environment dimension.
- **WP-R0.9 API boundary responsibilities** (nine surfaces
  from §10 of the vision; paths/schemas deferred to later
  ADRs) + promotion/rollback principles.
- **WP-R0.10 Deployment + identity contracts** (Machine
  control-plane profile, Sprite workspace profile, MCP
  bridge scope, six identity classes, workspace-identity
  issuance/validation/revocation rules, HTTPS baseline,
  worker/autostop lifecycle rules, Fly secrets + rollback
  discipline). Long-running workers and durable
  orchestration must not hide inside an autostopped UI
  server scope.
- **WP-R0.11 CLI contract** (command taxonomy on existing
  stdlib-flag conventions — no new framework; unified
  machine-readable output + exit codes; non-interactive
  confirmation rules; remote authenticated mode; secret
  handling per F0). New CLI surface must follow it.

Exit: contract tests green; every freeze item has an
acceptance scenario; unresolved items move to §16 with
defaults.

## 8. W1-pulled runtime and webhook work (S2)

Each package justified by a concrete W1 stage; cut anything
else. All Foundation-Minimal unless noted.

- **WP-R1 Automation definition store + version pinning +
  activation validation** (lock resolution, attestation
  checks, immutable versions). Justified by: composition.
- **WP-R2 Capability discovery/registry + tenant
  availability resolution** (typed outcomes incl.
  honestly-unavailable). Justified by: authoring + steps.
- **WP-R3 Trigger registration + invocation + dispatch**
  (all six sources; tenant binding from trusted source).
  Justified by: stages 1, 6, 8, 10.
- **WP-R4 Webhook ingress implementation** (WP-R0.4 contract,
  per-provider delivery-identity strategies, quarantine
  surface minimal). Justified by: stages 1, 6.
- **WP-R5 Poll source implementation** (cursor/dedupe/overlap
  lock + flood control; mailbox provider TBD). CONDITIONAL:
  proceeds only if the selected W1 intake provider lacks
  usable webhooks; otherwise deferred to T-POLLFLEET.
  Justified by: intake where webhooks unavailable.
- **WP-R6 Run engine (thin state machine)** (run/step
  records, dispatch to classified substrates, timeout
  enforcement, terminal outcomes). Must not grow an
  interpreter; predicate subset enforced.
- **WP-R7 Durable wait/resume** (persisted subscription +
  correlation + timeout + resume trigger) on the ADR-001
  substrate (see §10). Justified by: stages 4, 6, 9.
- **WP-R8 Approval integration** (existing machinery + B0
  handlers; material-hash revalidation). Justified by:
  stages 4, 7, 8, 11.
- **WP-R9 Effect integration** (ledger reuse, reconcile
  sweeper wiring, quarantine surfacing minimal). Justified
  by: stages 5, 8, 11.
- **WP-R10 Evidence write/query path** (receipt store,
  retention classes, query API for runs/effects/deliveries;
  redaction + PII minimization). Justified by: stage 13 +
  every gate.
- **WP-R11 Connector binding + lease flow** (connection
  model with sandbox/live mode; broker enforcement of
  environment pairs; revocation propagation). Justified by:
  stages 5, 8, 11.
- **WP-R12 Run status + exception visibility (demo
  minimum)** (run/step states, UNKNOWN list, quarantine
  list; full R4 workspace explicitly out). Justified by:
  stage 13 demo.
- **WP-R13 Causality + budgets + stops (MVP minimum)**
  (origin propagation, per-Automation/tenant budgets,
  depth limit, breaker, tenant/Automation/Connection
  stops). Security prerequisite, not optional.
- **WP-R14 Studio MCP bridge (Post-MVP Next).** Thin
  adapter over Machine services (stdio default, optional
  Streamable HTTP); curated tool catalog derived from
  workflow requirements; no business logic, no DB access,
  no raw credentials. Off the W1 critical path.
- **WP-R15 Workspace bootstrap (Post-MVP Next).**
  Idempotent provision/configure/verify flow (Sprite +
  agent + bridge + Skills + scoped identity); status in
  Studio UI. Off the W1 critical path.
- **WP-R16 CLI agent-operability (Post-MVP Next; S4-demo
  verbs first).** Conform existing verbs to WP-R0.11
  (JSON output, exit codes, confirmations, remote auth);
  S4 demo-driving verbs conform before the demo, full
  catalog after. No new CLI framework. Off the W1
  critical path except demo-driven conformance.

### 8.6 Integration architecture track (first-class)

Four planes with independently specified identity,
authorization, credential ownership, and execution context:
(1) coding-agent integrations (MCP/Skills/plugins/hooks);
(2) Fly infrastructure (MCP/API/CLI/SDK, narrowly scoped);
(3) Sprite API gateway (org-managed credentials, Sprite
identity auth, deny-by-default policies — verified against
current official Fly docs, gateway at
`api.sprites.dev/v1/gateway/<provider>/<connection>/<path>`);
(4) Miniapp business integrations (Go adapters, tenant
Connections, F0 broker). Business Automations always use
plane 4 with Effect + Evidence records; coding-agent tool
use never implies business authorization. The older
route-everything-through-`runtime.Service` proposal is
explicitly bounded to compatible cases, not adopted as the
universal architecture. Each integration declares provider
identity, credential sharing scope, downstream reach,
control bypasses, restrictability, risk class, and
permitted environments. Studio MCP/API: audit and reuse
the existing framework MCP transport; same domain services
as UI/API; agents can propose/operate, never self-approve
or read raw credentials. Acceptance: the eight mandated
scenarios (cross-plane separation, no implied
authorization, per-tenant isolation, undeclared-op
rejection, raw-credential denial, governed writes,
fail-closed revocation, broad-authority surfacing) + agent
compatibility matrix (Claude Code, Codex, OpenCode+).

Verified 2026-11-28 against official sources:
`docs.fly.io/sprites/concepts/connectors`
(gateway shape, deny-by-default, org credential storage),
`docs.fly.io/sprites/integrations` (agent plugin matrix),
`fly.io/changelog/new-fly-mcp` (unified MCP beta,
Sprites MCP unchanged), `docs.fly.io/reference/fly-proxy`
(routing, Flycast, autostop/autostart on traffic),
`docs.fly.io/networking/private-networking` (org 6PN,
`.internal` DNS, running-Machines-only AAAA). Sprite
participation in org 6PN is not established by these
sources — hence the HTTPS baseline and TODO below.

Agent compatibility (from `docs.fly.io/sprites/integrations`,
verified 2026-11-28; status = documented, NOT demonstrated
end-to-end — verification belongs to T-BRIDGE):

| Agent | Shell/CLI invocation | MCP path | Notes |
|---|---|---|---|
| Codex | Terminal-native; Studio CLI directly | Plugin + hosted MCP | Per agent-plugins guide |
| Cursor | Terminal-native; Studio CLI directly | Marketplace plugin + hosted MCP | Per agent-plugins guide |
| Antigravity | Terminal-native; Studio CLI directly | Git-installed plugin + hosted MCP | Per agent-plugins guide |
| OpenCode | Terminal-native; Studio CLI directly | Source-installed plugin + hosted MCP | Per agent-plugins guide |
| Grok Build | Assumed terminal-native (verify) | Git-installed plugin + hosted MCP | Confirm shell access at T-BRIDGE |
| DeepSeek Harness | Assumed terminal-native (verify) | GitHub bundle + local OAuth bridge | Non-standard path |
| Pi / Hermes Agent | Assumed terminal-native (verify) | Sprites API tokens (not MCP) | CLI is the primary Studio path |
| Herdr | Assumed terminal-native (verify) | Sprites CLI (not MCP) | CLI is the primary Studio path |
| Claude Code | Terminal-native; Studio CLI directly | `mcp.fly.io` unified MCP (beta) or remote MCP | Not in plugin table; Anthropic platform connector exists; verify at implementation |

MVP: bridge speaks standard MCP (stdio first); no
per-agent custom protocol. Per-agent bootstrap verification
is part of T-BRIDGE acceptance, after S4.

## 9. W1 Miniapps, connectors, Skill, and Automation (S3)

Business capabilities as Miniapps (Go, classified per tool,
domain core + shell). Default provider set (evidence-gated,
revisable): **Stripe test mode** (payment links/invoices,
idempotency keys, test clock, webhooks), **email via a
sandbox-capable provider** (intake + send; exact provider
pending sandbox verification gate), calendar via an
adapter-backed provider TBD at WP-W1.5. Enrollment and
credentials are owner-performed; no live money.

- **WP-W1.1 Contacts Miniapp** (Party: upsert/lookup/dedupe,
  consent state) + deterministic qualification support.
- **WP-W1.2 Estimate Miniapp** (Commercial: deterministic
  pricing kernel from rate card; assumptions surfaced).
- **WP-W1.3 Invoice + payment Miniapps** (Commercial) +
  Stripe adapter (links, invoices, refunds, disputes,
  test/live separation) + money gates.
- **WP-W1.4 Messaging Miniapp + adapter** (Engagement: send
  with compliance gates, review request, report-back).
- **WP-W1.5 Calendar/job Miniapp + adapter** (explicit
  calendar capability contract; provider TBD by sandbox
  gate) + workforce job records.
- **WP-W1.6 Intake adapters** (webhook receiver config +
  poll adapter for the chosen mailbox; watermark/flood
  control per contract).
- **WP-W1.7 W1 Skill** (Markdown-first, versioned;
  process knowledge + capability references + checklists).
- **WP-W1.8 W1 Automation** (versioned definition using
  only frozen abstractions; validation + activation
  through WP-R1/R2; authoring provenance recorded).

Each Miniapp package records: owning Miniapp, neutral
contract, adapter, I/O schemas, auth/trust, class,
idempotency/effects, sandbox proof, evidence emitted.

## 10. Durable-wait and ADR-001 gate

Gate (blocks WP-R7 and any W1 long-lived wait): run the
ADR-001 Gates 1–4 + complexity score against W1's actual
wait pattern (approval wait + customer-acceptance wait +
payment-status wait), comparing smallest-safe persisted
state/queue/signal design vs DBOS. Decision record
(REJECT/DEFER/PILOT/ADOPT) with owner + date; no in-memory
timers, no fire-and-forget jobs, no custom engine.

**Orchestration-boundary rule (resolves the max-class
dispute):** capability invocations keep their declared
A/B/C/D classes; the Automation run layer is classified by
its own failure/recovery promise (durable waits ⇒ durable
contract for the run layer). No mixed-class substrate is
invented: classified steps dispatch to existing substrates;
the run layer owns records, waits, resumption, and receipts.

## 11. W1 demo readiness and acceptance (S4)

Demo script (sandbox only; stubs labeled, never presented
as real): (1) inquiry arrives via webhook (duplicate
delivery shown collapsing); (2) agent qualifies with Skill
cited; (3) estimate computed deterministically; (4) owner
approves exact material in B0; (5) send executes as ledgered
effect; (6) process restarts mid-wait, acceptance webhook
resumes it; (7) job scheduled; (8) invoice + sandbox payment
under gates with reconciled UNKNOWN drill; (9) review
requested under policy; (10) evidence trail shown: runs,
approvals, effects, deliveries, versions.

Acceptance = §27 demo checklist (16 proofs) + evidence
artifacts persisted (run IDs, receipts, approval hashes,
effect outcomes, quarantine drill log).

## 12. W2 process-agnosticism acceptance test (S5)

Build Missed-call-to-Booked-Job from new Skill + Automation
+ Miniapp capabilities + adapters only. **Zero platform
runtime changes, zero new abstractions** — verified by diff
of platform packages (empty) plus the §16 scenario tests.
Any genuine gap triggers the anti-bloat test: record,
contract-revise with evidence, rerun. Further examples
(onboarding, fulfillment, campaigns, reporting) stay
scenario tests, not MVP scope.

## 13. Roadmap A B0–B5 dependency mapping

W1 critical path needs **B0** (approval handlers for gates)
and **B1** (local loop + dev contracts). **B2** only if the
demo needs remote Sprite execution/handoff — not a default
dependency. **B3/B4/B5** are explicitly NOT W1 prerequisites
and continue in parallel on capacity. No Roadmap B work may
duplicate Roadmap A backend services (shared engines,
release managers, authorization stay single-implementation).
WP-R14/R15 attach to B2-adjacent agent tooling as consumers
of the same backend, never as competing runtimes. WP-R16
conformance work is A-side CLI surface work under the same
rule (no new framework, no duplicated logic).

## 14. Roadmap B R0–R8 implementation mapping

Numbering and scope preserved (no renames/reorders):

| Phase | MVP scope | Later |
|---|---|---|
| R0 | Thin contract freeze (WP-R0.*, incl. WP-R0.10 deployment/identity) | — |
| R1 | Minimum tenancy (WP-R0.8); hierarchy semantics decided, flat allowed | Full lifecycle post-W1 |
| R2 | Activation-time validation + locks (WP-R1/R2); no catalog UI | Catalog/search/version UI |
| R3 | W1-pulled runtime subset (WP-R3…R13) | Scheduling fleet, full orchestration |
| R4 | Demo-minimum status views (WP-R12) | Full ops/QA workspace |
| R5 | Version pinning principles | Per-Automation promotion machinery |
| R6 | One provisioned demo tenant | Onboarding flows + invitation UX |
| R7 | Usage-event emission | Metering/quotas/billing |
| R8 | Nothing | Enterprise scale/governance |

## 15. Full future TODO register

Each entry: why it matters / why not MVP / dependency /
milestone / start condition / kind. Tracked, not prose:

- **T-R1FULL** Full org/workspace/delegation lifecycle. R1.
  Kind: implementation. Start: after S4.
- **T-SKILLCAT** Tenant Skill catalog + advanced discovery.
  R2/R6. Implementation. Start: second tenant authoring
  need.
- **T-CATUI** Automation catalog/search/version UI. R2.
  Implementation. Start: >3 Automations or owner request.
- **T-AVAILMGMT** Expanded availability management UI.
  R2/R4. Implementation. Start: with T-CATUI.
- **T-DEPRECATE** Deprecation/migration tooling. R2/R5.
  Implementation. Start: first breaking capability change.
- **T-WEBADMIN** Full webhook administration (provider
  breadth, rotation UX, advanced routing). R3/R4.
  Implementation. Start: second webhook provider.
- **T-POLLFLEET** Generalized polling adapters + scheduler
  fleet. R3. Implementation. Start: second poll provider.
- **T-FANOUT** Parallel fan-out semantics. R3. Decision +
  implementation. Start: evidenced process need + ADR.
- **T-FLOWEXT** Advanced control flow (loops, compensation
  engine). R3. Decision first. Start: §4 admission
  criterion met.
- **T-SYNTEST** Synthetic Automation testing + fixtures.
  R4. Implementation. Start: post-W1 hardening.
- **T-OPSWKS** Full run/ops/QA/exception workspaces. R4.
  Implementation. Start: S5.
- **T-PROMO** Per-Automation preview/staging/promotion/
  rollback. R5. Implementation. Start: S5 + B5 gates.
- **T-ONBOARD** Full onboarding + invitation UX. R6.
  Implementation. Start: S5.
- **T-METER** Metering/quotas/billing-compatible events
  productization. R7. Implementation. Start: S6.
- **T-ENTERPRISE** Capacity/resilience/governance/SLOs.
  R8. Mixed. Start: S6.
- **T-PROVIDERS** Additional provider connectors. Ongoing.
  Implementation. Start: per vertical need.
- **T-OUTBOUND** Outbound delivery machinery. Deferred.
  Decision first. Start: real consumer justifies it.
- **T-UIRPA** UI-RPA/screen scraping. Deferred, separately
  gated. Start: own security ADR + owner approval.
- **T-D5** Two-UI deployment topology. Deferred. Decision.
  Start: by S5 with evidence.
- **T-AGENTCAT** Agent/Skill catalog or proprietary
  runtime. Deferred. Start: demonstrated need only.
- **T-MARKETPLACE** Prebuilt-automation marketplace.
  Deferred product. Start: post-R6 demand.
- **T-BRIDGE** Studio MCP bridge implementation. Post-MVP
  Next. Implementation (WP-R14). Start: after S4.
- **T-BOOTSTRAP** Workspace bootstrap flow. Post-MVP Next.
  Implementation (WP-R15). Start: after S4.
- **T-REMOTEMCP** Machine-hosted remote MCP endpoint.
  Deferred. Decision first. Start: external-agent demand.
- **T-SPRITENET** Sprite→Machine private-path verification.
  Deferred probe. Start: before any private-networking
  adoption; HTTPS baseline stands until then.
- **T-CLIFULL** Full CLI catalog conformance (WP-R0.11
  contract across all verbs). Post-MVP Next.
  Implementation. Start: after S4; demo-driving verbs
  conform first (WP-R16).

## 16. Structural blockers and owner-decision register

**Method:** each candidate from §23 investigated against the
tree; only evidenced blockers listed. Verdict: **no
unresolved structural blocker prevents S0/S1 from starting.**
Gated prerequisites below.

| # | Item | Kind | Evidence | Resolution | Blocks |
|---|---|---|---|---|---|
| B-F0 | F0 residuals (F35-08 routing, parent-dir, alias-scan) | Gated prereq | Remediation evidence + tree | WP-0.1 verdict; F35-08 needs owner GO | S2 broker/invite-dependent packages |
| B-DW | Durable-wait substrate undecided | Gate | No ADR-001 record for waits in tree | §10 gate before WP-R7 | WP-R7, W1 waits |
| B-WEBID | Per-provider delivery identity | Gated prereq | No adapters yet | Declared per provider in WP-R4/W1.6 | Webhook stages |
| B-PROV | W1 sandbox provider set | Gated prereq | Stripe test known-good; email/calendar TBD | Sandbox verification gate in WP-W1.* | W1 stages using them |
| B-STATE | Increment-4 delivered scope | Gated prereq | Uncommitted in-flight work (000033, attest/devattest, related edits); rest unaudited | WP-0.2 audit as-found | Reuse claims in S2/S3 |

Owner decisions (with defaults): F35-08 routing GO (default:
defer, keep audited reads); approval expiry windows (24h/1h
money); poller intervals per intake; delegation scope for W1
(none); usage-event schema ADR at S1; W1 provider set
confirmation; live-enable sign-off; MCP bridge scope +
supported agent set for T-BRIDGE (default: smallest tool
catalog covering task/artifact/evidence/approval flows for
verified agents only); workspace-identity mechanism
(default: short-lived brokered tokens, mechanism chosen at
implementation from verified platform capabilities);
CLI conformance breadth for S4 (default: demo-driving
verbs only, full catalog post-MVP). Routine engineering
choices were decided autonomously in the packages.

## 17. Work-package specifications

Packages WP-0.* (§6), WP-R0.* (§7), WP-R* (§8), WP-W1.*
(§9) above are the specification index. Each carries, by
reference to its section: unique ID, name/objective, MVP
classification, architecture requirement, reuse list,
scope/non-scope, dependencies, deliverables, security +
tenant-boundary requirements, acceptance criteria, test
strategy (unit + contract + failure-injection +
adversarial where marked), evidence for completion,
migration/rollback notes, blockers/owner actions, and
definition of done. Cross-cutting test strategy: contract
tests at R0 freeze; red-before/green-after per package;
duplicate-delivery, crash-mid-wait, UNKNOWN-reconcile, and
cross-tenant negative drills for runtime packages; canary
secret-leak tests wherever credentials flow.

## 18. Dependency graph and critical path

```mermaid
flowchart TD
    F0[WP-0 F0 baseline + Inc4 audit] --> R0[WP-R0 thin freeze]
    R0 --> DW[§10 ADR-001 wait gate]
    R0 --> R134[WP-R1/R2/R3 definitions+triggers]
    DW --> R7[WP-R7 waits]
    R134 --> R68[WP-R4/R5 ingress+poll]
    R134 --> R6[WP-R6 run engine]
    R6 --> R8910[WP-R8/R9/R10 gates+effects+evidence]
    R68 --> R11[WP-R11 binding+leases]
    R7 --> W1A[WP-W1 Miniapps+adapters]
    R8910 --> W1A
    R11 --> W1A
    W1A --> W1B[WP-W1.7/8 Skill+Automation]
    W1B --> S4[S4 W1 demo]
    S4 --> S5[S5 W2 generality test]
    R6 --> R1213[WP-R12/R13 visibility+stops]
    R7 --> R1213
    R1213 --> S4
    B0B1[B0/B1 existing] --> S4
    S4 --> R1415[WP-R14/R15 bridge+bootstrap, post-MVP]
    S4 --> R16[WP-R16 CLI conformance, post-MVP]
```

**W1 critical path:** WP-0 → WP-R0 → {ADR-001 gate, WP-R1/R2/
R3} → WP-R4/R6/R7/R8/R9/R10/R11 → WP-W1.* → S4 demo, with
WP-R12/R13 (visibility + stops) feeding S4 in parallel once
WP-R6/R7 land.
Parallelizable: WP-R0.* among themselves after glossary;
WP-W1 Miniapps among themselves after contracts; R4–R8
design after S1. Sequential: freeze before runtime;
runtime before Miniapps; Miniapps before Automation;
Automation before demo. External deps: provider sandboxes
(WP-W1.*), owner OAuth/enrollment, owner live-enable
sign-off. No two parallel packages share contract, DB, or
lifecycle surfaces.

## 19. Security, migration, and testing gates

- Security gates: contract freeze review; B-F0 verdict;
  §10 ADR-001 gate; pre-demo adversarial pass on ingress +
  waits + money paths; live-enable sign-off.
- Migration gates: corrective-migration discipline only
  (never rewrite applied migrations); expand/contract on
  shared tables; dirty-flag protocol; per-environment
  application order.
- Testing gates: contract tests at freeze; package-level
  red/green + failure injection; cross-tenant negatives;
  secret canaries; duplicate-delivery + crash-mid-wait +
  UNKNOWN drills; W2 zero-diff proof; Neon live runs for
  DB-touching packages (owner terminal).
- Deployment acceptance scenarios (addendum §9, each mapped
  to WP-R14/R15 or an explicit TODO; failure-injection +
  cross-tenant negatives where applicable): agent launch
  with zero manual MCP config; stdio tool discovery;
  authorized API operation via bridge; HTTP/MCP
  authorization equivalence; cross-workspace/tenant denial;
  expired/revoked credential fail-closed; raw-credential
  non-retrieval; no self-approval; no direct Sprite→DB
  with platform credentials; infra/business tool boundary
  separation; connector access ≠ business authorization;
  tenant Connection + lease path with Effect/Evidence;
  Sprite replace loses no authoritative state; Machine
  restart consistency; no public Sprite listener/backend
  by default; workspace revocation immediacy with
  documented in-flight semantics.
- CLI/API/MCP parity scenarios (addendum 2): identical
  operation via CLI and MCP yields identical authorization
  outcomes; CLI output is stable machine-readable JSON
  with documented exit codes; non-interactive runs never
  block on prompts; malformed/oversized CLI input fails
  closed; no secret material in CLI output, errors, or
  process listings (canary tests).
- Security-first scenarios (every boundary/lifecycle
  stage): co-location grants nothing (org/Sprite/Machine/
  workspace/tenant); expired/revoked identities fail
  closed at each interface; cross-tenant access denied via
  CLI, MCP, and API alike; provider credential non-
  retrieval from agent contexts; approval cannot be
  self-issued through any transport; revocation
  propagates with documented in-flight semantics.

## 20. Completion criteria and evidence requirements

S0 done: F0 verdict confirmed, Inc4 audit recorded. S1
done: contracts frozen + tests green. S2 done: runtime
packages pass contract + drill suites. S3 done: W1
composition validated + activated in sandbox. S4 done:
§11 demo + 16 proofs evidenced. S5 done: W2 zero-diff
proof recorded. Every gate closure persists artifacts
(run IDs, receipts, hashes, drill logs) — agent claims
never turn a stage green.

## 21. Traceability matrix

Each Grand Vision requirement → package(s) → class →
phase → status:

| Requirement | Package | Class | Phase | Status |
|---|---|---|---|---|
| Glossary + artifact model | WP-R0.1 | Foundation | S1 | New |
| Automation lifecycle/versions | WP-R0.1/R1 | Foundation | S1/S2 | New |
| Skill model + provenance | WP-R0.6/W1.7 | Minimal | S1/S3 | New |
| Capability grammar/versioning | WP-R0.2 | Foundation | S1 | New |
| Availability states | WP-R0.2/R2 | Minimal | S1/S2 | New |
| Trigger taxonomy + binding | WP-R0.3/R3 | Minimal | S1/S2 | New |
| Webhook ingress contract+impl | WP-R0.4/R4 | Minimal | S1/S2 | New |
| Poll source | WP-R5 | Minimal | S2 | New |
| Bounded control flow | WP-R0.5/R6 | Minimal | S1/S2 | New |
| Agent-step contract | WP-R0.6 | Foundation | S1 | New |
| Gate reuse + B0 wiring | WP-R0.7/R8 | Minimal | S1/S2 | Reuse+wire |
| Effect reuse + UNKNOWN policy | WP-R0.7/R9 | Minimal | S1/S2 | Reuse+wire |
| Evidence write/query | WP-R10 | Minimal | S2 | Extend |
| Version pinning + locks | WP-R1/R2 | Foundation | S2 | New |
| Minimum tenancy | WP-R0.8 | Foundation | S1 | Reuse+decide |
| API boundaries | WP-R0.9 | Foundation | S1 | Concept only |
| Promotion principles | WP-R0.9 | Foundation | S1 | Concept only |
| Durable waits + substrate | §10/WP-R7 | Gate+Minimal | S1/S2 | New |
| Integration four planes | §8.6 | Foundation | S1/S2 | New |
| Deployment profiles + identity | WP-R0.10 / ADR §3 | Foundation | S1 | New |
| MCP bridge + bootstrap | WP-R14/R15 | Post-MVP next | post-S4 | New |
| Agent compatibility matrix | §8.6 | Foundation | S1 | Documented |
| CLI contract + conformance | WP-R0.11/R16 | Foundation/Post-MVP | S1/post-S4 | New |
| Security-first propagation | §3 invariants + §19 | Foundation | S1 | Requirement |
| W1 composition + demo | WP-W1.* | Demo critical | S3/S4 | New |
| W2 generality proof | S5 | Post-MVP next | S5 | Test |
| Catalog/runs/ops UI | T-CATUI/T-OPSWKS | TODO | R2/R4 | Deferred |
| Full hierarchy/delegation | T-R1FULL | TODO | R1 | Deferred |
| Metering/billing | T-METER | Deferred | R7 | Deferred |
| Outbound machinery | T-OUTBOUND | Deferred | — | Deferred |
| UI-RPA | T-UIRPA | Deferred | — | Deferred |

## 22. Explicitly superseded ideas

Must not reappear: P1–P14 as platform primitives;
canonical business ontology in the core; framework-first
(R0–R4 before W1) sequencing; max-class Automation rule;
universal webhook delivery-ID fallback; Skills-in-Evidence
as default storage; all-Sprite-agent-calls-through-
`runtime.Service` as universal architecture; single-tenant
W1 shortcuts; silent conflict resolution anywhere;
second Studio backend per Sprite; Sprite-held owner/DB/
tenant credentials; universal agent-plugin assumption;
unverified Sprite↔Machine private networking; MCP-only
agent story (CLI is canonical); per-transport
authorization reimplementations; co-location as authority.
