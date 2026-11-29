# Miniapp Studio Engineering Delivery Baseline (CANDIDATE v2 — PROPOSED, unapproved)

> Candidate reconstruction for owner review. PROPOSED ONLY: nothing
> here is approved, and no item is actionable until the owner
> approves this baseline. Source documents: the Ultimate Roadmap
> (PROPOSAL with owner-approved Part II amendments), owner-gate
> results (W1 PILOT), the DBOS pilot evidence file, prompt40 review
> (recommendation, not a decision), and repository state at the
> verified commit. Item codes (G0/P0-P9/F0/U1/U2/R0-R8/X1) are
> stable dependency aliases; phases stay sequenced, tracks stay
> vocabulary, Roadmap A and B stay distinct.

## G0 Governance decisions (scoped; OPEN unless noted)

Closed record: D-3 milestone numbering B0–B5 is locked per owner rejection of B1–B6 (Ultimate Roadmap sections 4.1 and 13); no work remains and nothing depends on it.

### G0-D1 Tenancy topology ADR (OPEN decision)

- Role: task
Decide the Neon topology per tenant tier with cost and isolation
tradeoffs shown, closing the D-1 question. Source: Ultimate
Roadmap §7 §13 + PII.7 F0-1; requires the tenancy ADR packet first.

- Acceptance: a written ADR records shared-vs-dedicated topology per tier with cost/isolation evidence.
- Acceptance: the ADR is accepted by the owner in a recorded decision.
- Requires P1-2

### G0-D2 RPA scope confirmation (OPEN decision)

- Role: task
Confirm API-centric RPA now and UI-RPA deferred as a separate
future capability with its own security ADR. Source: Ultimate
Roadmap §2.3 §13.

- Acceptance: the owner records API-centric scope and the UI-RPA deferral explicitly.
- Acceptance: no miniapp scope claims browser-automation capability.

### G0-D4 Umbrella roadmap ratification (OPEN decision, scoped)

- Role: task
Ratify the umbrella roadmap under which existing streams and
B-milestones continue. Scope is the ratification act itself: it
gates NOTHING except scope explicitly conditioned on it, and no
independently authorized stream waits on it. Source: Ultimate
Roadmap §13.

- Acceptance: the owner records ratification with stated amendments, or records what remains open.
- Acceptance: no work item depends on this decision except by explicit source requirement.

### G0-D5 UI deployment topology (OPEN decision)

- Role: task
Decide one frontend with separate workspaces versus distinct
frontends for the two UI experiences, on evidence, with shared
backend regardless. Source: Ultimate Roadmap §13 + PII.7 F0-2.

- Acceptance: a written ADR records the topology with evidence.
- Acceptance: the ADR is accepted by the owner in a recorded decision.

### G0-W1 DBOS scope discrepancy (OPEN decision)

- Role: task
Reconcile the recorded W1 PILOT (owner-gate results, bounded,
PILOT-only) with the prompt40 ADOPT recommendation and its
evidence. Until resolved, the narrower PILOT scope governs and
nothing here authorizes platform-wide DBOS adoption or general
Class D workloads. Source: owner-gate results + DBOS pilot
evidence + prompt40 review.

- Acceptance: the owner records ADOPT, REJECT, or DEFER for W1 in a superseding decision.
- Acceptance: the recorded scope names exact workloads, families, and exclusions.

## P0 Phase 0 close-out (foundations)

### P0-1 D1 gateway verification

- Role: task
Verify the D1 gateway corrections (Local-only) with executable
proof. Source: Ultimate Roadmap §14; code under review in
`gateway/`.

- Acceptance: gateway verification checks pass on a clean checkout.
- Acceptance: evidence names the verified revision.

### P0-2 D2 clean-slate matrix (two passes)

- Role: task
Complete two consecutive clean-slate verification passes of the
restructured Boundary B matrix (Local-only). Source: Ultimate
Roadmap §14.

- Acceptance: two consecutive clean-slate passes recorded with evidence.
- Acceptance: no pass reuses state from a prior run.

### P0-3 D3 reconciliation evidence

- Role: task
Reconcile role separation against the accepted U5.12 and U5.12.1
evidence. Source: Ultimate Roadmap §14.

- Acceptance: each role-separation claim cites accepted evidence or is marked open.
- Acceptance: conflicts are listed with resolutions, not silently dropped.

### P0-4 Commit plan approval

- Role: task
Approve the initial-commit plan after the D1–D3 evidence lands,
then grant implementation GO only after immutable-image
provenance and the B2/B3 dependency corrections land. Source:
Ultimate Roadmap §14.

- Acceptance: the owner records GO with the evidence reviewed.
- Acceptance: provenance and dependency corrections are present before GO.
- Requires P0-1, P0-2, P0-3

### P0-5 R-5 read-only inventory baseline

- Role: task
Deliver the read-only Fly/Neon inventory as the pre-Phase-4/6
baseline. Source: Ultimate Roadmap §14.

- Acceptance: inventory lists existing resources with identifiers.
- Acceptance: no cloud mutation was performed to produce it.

## P1 Contracts and tenancy design

### P1-1 Platform contracts freeze

- Role: task
Freeze platform contracts as code plus ADRs: sync-first
envelope, effect ledger protocol, approval table semantics,
idempotency identity and entity key rules, manifest schema,
trust modes, blast-radius limits. Source: Ultimate Roadmap
§9.2 Phase 1.

- Acceptance: each contract exists as an ADR plus enforcing code or validator.
- Acceptance: the admission validator rejects violating manifests with typed errors.
- Acceptance: the contract test suite including fault injection is green.

### P1-2 Tenancy ADR set

- Role: task
Draft the tenancy ADR packet: tenant model, Neon topology per
tier, credential inheritance and rotation, provisioning and
offboarding lifecycle, quotas. Source: Ultimate Roadmap
§7 §9.2 Phase 1 + PII.2.

- Acceptance: each listed topic has a written ADR or an explicit deferral.
- Acceptance: the packet is submitted as an owner review packet.

### P1-3 Staging and production ADR scheduling

- Role: task
Schedule the Gap 4 design deliverables: topology, migration
gating, release rehearsal, rollback drill. Source: Ultimate
Roadmap §9.2 Phase 1.

- Acceptance: each deliverable has an owner and a scheduled milestone.
- Acceptance: no implementation claims staging or production readiness first.

## P2 Class A/B substrate and initial Catalog

### P2-1 Class A handler path

- Role: task
Deliver the Class A handler-plus-transaction path with
authorization-before-dispatch, audit, and ledgered external
calls. Evidence in tree: `runner/` admission and interpreter
with tests; `spec/` MiniappSpec validation. Source: Ultimate
Roadmap §9.2 Phase 2.

- Acceptance: authorization runs before dispatch on every invocation path.
- Acceptance: external calls are ledgered with audit records.
- Acceptance: transaction and idempotency-replay tests pass.

### P2-2 Class B background substrate

- Role: task
Deliver transactional enqueue with unique keys, retry and
terminal policy, and dead-letter inspection, on the substrate
selected by the runtime evaluation. River is the stated
candidate and is NOT currently a dependency — substrate
selection is genuinely open. Source: Ultimate Roadmap
§9.2 Phase 2.

- Acceptance: enqueue is transactional with unique keys.
- Acceptance: retry, terminal, and dead-letter behavior are demonstrated by tests.
- Requires F0-4

### P2-3 Catalog scene v0

- Role: task
Render the manifest registry per tool per tenant (class,
trust, limits, digest). No catalog code exists today.
Source: Ultimate Roadmap §8 §9.2 Phase 2.

- Acceptance: the scene renders live manifests for the selected tenant.
- Acceptance: class, trust mode, limits, and digest are visible per tool.

### P2-4 Dogfood miniapps

- Role: task
Ship Studio's own internal automations as the first real
miniapps, each classified lowest-sufficient with probes.
Source: Ultimate Roadmap §9.2 Phase 2.

- Acceptance: each miniapp carries a recorded lowest-sufficient classification.
- Acceptance: probes demonstrate each automation end to end.

## P3 Effects and capability boundary

### P3-1 Capability proxy

- Role: task
Deliver the proxy so credentials never appear in payloads,
logs, or checkpoints. No proxy component exists today.
Source: Ultimate Roadmap §9.2 Phase 3.

- Acceptance: a traced call proves credentials absent from payload, log, and checkpoint.
- Acceptance: unapproved capability invocation is refused with a typed error.

### P3-2 Credential broker

- Role: task
Tenant credential brokerage exists: `broker/` mints
short-lived tenant-scoped tokens with refresh material held
encrypted. This item covers verification and hardening of
that path. Source: Ultimate Roadmap §9.2 Phase 3; code in
`broker/`.

- Acceptance: refresh material never leaves broker memory in any trace.
- Acceptance: token scope binds tenant, provider, capability, and execution intent.
- Acceptance: lease rows record issue and use without token material.

### P3-3 Effect ledger with UNKNOWN quarantine

- Role: task
Deliver effect state tracking with UNKNOWN quarantine. No
ledger component exists today. Source: Ultimate Roadmap
§9.2 Phase 3.

- Acceptance: crash-after-send yields UNKNOWN plus quarantine, never silent duplication.
- Acceptance: quarantined effects are listed with reconcile actions.

### P3-4 Reconciler sweeper

- Role: task
Deliver the periodic reconciler over the effect ledger.
Depends on the ledger existing first. Source: Ultimate
Roadmap §9.2 Phase 3.

- Acceptance: the sweeper reconciles UNKNOWN effects on schedule.
- Acceptance: reconciliation is idempotent under re-runs.
- Requires P3-3

### P3-5 Kill switch

- Role: task
Deliver a kill switch effective without redeploy. No such
control exists today. Source: Ultimate Roadmap §9.2 Phase 3.

- Acceptance: flipping the switch stops new effects without a deploy.
- Acceptance: in-flight effects resolve to a terminal state, never limbo.

### P3-6 Tenant and principal limits

- Role: task
Enforce per-tenant and per-principal limits with blast-radius
containment. Partially present via tool limits; enforcement
points need verification. Source: Ultimate Roadmap §9.2
Phase 3.

- Acceptance: tenant A cannot touch tenant B effects in a negative test.
- Acceptance: limit breaches refuse with typed errors, never silent drops.

## P4 CI as the third proof

### P4-1 CI controller on Fly Machine

- Role: task
Deliver webhook verification, dedupe, durable execution
requests, and concurrency and spend caps. No controller
exists today. Source: Ultimate Roadmap §9.2 Phase 4.

- Acceptance: duplicate and out-of-order webhooks collapse without double execution.
- Acceptance: controller restart loses no queued validation work.

### P4-2 Per-run Neon branches

- Role: task
Validate each run against a fresh child branch of the
synthetic-data parent with migrations applied, credentials
rotated, branch deleted after, and reconciliation for
abandoned branches. Test-only branch machinery exists in
`testdb/`; CI-operated branches do not. Source: Ultimate
Roadmap §9.2 Phase 4.

- Acceptance: one commit SHA validates against a clean branch and the branch is deleted after.
- Acceptance: an abandoned branch is found and reclaimed by reconciliation.

### P4-3 GitHub checks and branch protection

- Role: task
Publish results as GitHub checks with required checks and
branch protection configured; failed or skipped checks never
report green. Source: Ultimate Roadmap §9.2 Phase 4.

- Acceptance: a failing run reports a failing check.
- Acceptance: a skipped run never reports success.

## P5 Resident agent and handoff

### P5-1 Builder Sprite live runbook

- Role: task
Execute the staged Part 2 runbook on the real Builder
Sprite after gateway verification and per-operation owner
authorization: provision/attach, holds, pause/wake,
checkpoint/restore, single-writer lease, handoff receipts,
evidence return. Gateway and session machinery exist;
live proof is pending. Source: Ultimate Roadmap §9.2
Phase 5.

- Acceptance: one real task dispatches Studio to Sprite and back with evidence.
- Acceptance: checkpoint-failure recovery is demonstrated, not asserted.
- Acceptance: Workspace Preview is shown labeled as workspace preview only.

## P6 Per-PR Application Preview

### P6-1 Preview controller

- Role: task
Deliver per-PR Fly app plus Machines plus Neon PR branch
with synthetic fixtures, migrations, credential rotation
versus branch inheritance, serialized deploys per PR with
SHA fencing, update-on-push, destroy-on-close plus
scheduled reconciliation GC, cost caps, PR comments with
URL and health, and agent read-only diagnostics without
org credentials. Dry-run fixtures exist; no controller.
Source: Ultimate Roadmap §9.2 Phase 6.

- Acceptance: two simultaneous PRs never share mutable DB state.
- Acceptance: a stale deploy cannot overwrite a newer commit.
- Acceptance: PR close destroys everything, verified by reconciliation sweep.
- Acceptance: unmerged code cannot reach staging or production.

## P7 Class C/D and Runs UI

### P7-1 Class C framework

- Role: task
Deliver progress records, per-record idempotency, bounded
concurrency, and partial-failure policy. No Class C
machinery exists today. Source: Ultimate Roadmap §9.2
Phase 7.

- Acceptance: kill-and-resume passes without replaying completed records.
- Acceptance: per-record idempotency holds under duplicate delivery.

### P7-2 W1 DBOS integration follow-ups

- Role: task
Complete the bounded W1 integration on the existing pilot:
authoritative approval-state rechecks, the external-write
gate, and the production bootstrap and deployment
procedure, keeping the always-available executor
requirement. Scope stays PILOT-bounded until the owner
records otherwise. Source: prompt40 review follow-ups +
DBOS pilot evidence.

- Acceptance: approval-state rechecks read authoritative state before acting.
- Acceptance: the external-write gate refuses unauthorized writes.
- Acceptance: the bootstrap procedure runs without manual database surgery.

### P7-3 Runs scene v1

- Role: task
Deliver progress display, workflow status with
operator-checked signal and cancel, approval inbox, and
quarantine and reconcile views. No Runs scene exists
today. Source: Ultimate Roadmap §8 §9.2 Phase 7.

- Acceptance: Class C progress shows processed, failed, and remaining counts.
- Acceptance: Class D status, signal, and cancel are operator-checked.
- Acceptance: the approval inbox lists confirm-mode invocations with expiry.
- Requires P7-1

## P8 Staging

### P8-1 Staging environment

- Role: task
Deliver the persistent staging Fly app plus persistent
Neon staging branch with same-digest promotion from a
Preview-passed candidate, migration rehearsal,
restart/recovery drills, and representative
non-production data policy. Policy only today. Source:
Ultimate Roadmap §9.2 Phase 8.

- Acceptance: a candidate promotes Preview to Staging with identical digest.
- Acceptance: release and rollback are rehearsed with recorded evidence.
- Requires P6-1

## P9 Production

### P9-1 Production release

- Role: task
Deliver protected production Machines plus protected Neon
production branch with explicit owner approval naming
digest plus migration set, deploy, health verification,
release history, preserved rollback, and the incident
loop. Policy only today. Source: Ultimate Roadmap §9.2
Phase 9.

- Acceptance: one real Studio release carries full provenance from commit to health.
- Acceptance: the six-step demo direction is fully demonstrable.
- Requires P8-1

## F0 Domain core

### F0-1 Tenancy model implementation

- Role: task
Implement the PII.2 tenancy organization: scopes,
workspaces, membership, delegation, company and agency
patterns, tenant identity propagation, provisioning,
offboarding, quotas. Exists today: tenant-bound
envelopes (`artifact/`), tenant-scoped call contexts
(`tools/`), isolation mechanics and tests. Missing:
provisioning and offboarding flows, quota model, and the
topology decision itself. Source: Ultimate Roadmap
PII.2 §7.

- Acceptance: tenant provisioning, suspension, and offboarding flows exist with tests.
- Acceptance: per-tenant quotas and credential boundaries hold in negative tests.
- Requires G0-D1

### F0-2 Automation entity

- Role: task
Deliver the first-class Automation entity with versions,
workflows, runs, and deployment targets. The versioned
immutable definition store exists (`automation/`);
lifecycle, versioning, and run bindings need verification.
Source: Ultimate Roadmap PII.2.

- Acceptance: draft through retired lifecycle transitions are tested.
- Acceptance: promoted versions are immutable and content-addressed.

### F0-3 Domain types gate

- Role: task
Freeze the R0 thin contracts (artifact vocabulary,
lifecycles, policy rules) as Go types with validation.
Exists as semantics-only package `r0/`. Source: Ultimate
Roadmap PII.5.

- Acceptance: the package compiles with no storage, transport, or UI imports.
- Acceptance: validation rejects malformed artifacts with typed errors.

### F0-4 Runtime substrate evaluation

- Role: task
Evaluate runtime substrates against R3 requirements per
governing decision 14 (River candidacy, DBOS boundaries,
Go handler scope) and record the selection. No evaluation
record exists today. Source: Ultimate Roadmap PII.7 F0-3.

- Acceptance: each candidate has a written evaluation against R3 requirements.
- Acceptance: the selection names what each substrate must and must not do.

## U1 Roadmap A areas (Focus Console, B0–B5)

### U1-B0 Conversations, questions, approvals

- Role: task
Accepted scope: handlers and templates live. Verify
against the B0 definition. Source: Ultimate Roadmap
PII.4.

- Acceptance: conversation, question, and approval flows work end to end.
- Acceptance: the scope matches the accepted B0 definition, nothing implied beyond it.

### U1-B1 Apps, spec, deploy pages

- Role: task
Accepted scope: CRUD, validate, preview, deploy, and
retire handlers with templates live. Verify against the
B1 definition. Source: Ultimate Roadmap PII.4.

- Acceptance: app lifecycle pages work end to end.
- Acceptance: the scope matches the accepted B1 definition, nothing implied beyond it.

### U1-B2 Agent console and connectors

- Role: task
Controls live; B2-01A accepted; live proofs pending.
Genuine-connector proof pending. Source: Ultimate
Roadmap PII.4.

- Acceptance: attempts, checkpoints, kill, and resume work against a live backend.
- Acceptance: one genuine connector completes list, wizard, test, and create.

### U1-B3 Preview scenes

- Role: task
Deploy pages exist; no preview controller. Planned.
Source: Ultimate Roadmap PII.4.

- Acceptance: scenes render only states the backend supports, badged honestly.
- Acceptance: no control implies an unsupported preview operation.
- Requires P6-1

### U1-B4 Incident and recovery area

- Role: task
No incident routes; activity feed is not incident
management. Planned. Source: Ultimate Roadmap PII.4.

- Acceptance: incident list, RCA workflow, and recovery execution exist with tests.
- Acceptance: the activity feed is not presented as incident management.

### U1-B5 Staging, production, release area

- Role: task
No routes; policy only. Planned. Source: Ultimate
Roadmap PII.4.

- Acceptance: staging, production, release, and rollback views exist with tests.
- Acceptance: every release control names its required owner authorization.
- Requires P8-1

## U2 Roadmap B (separate experience, planned)

### U2-1 Operations workspace IA

- Role: task
Design the 14-area operations information architecture
for operators, QA, and management with role-scoped
views. No code exists; design now, implement behind
domain and runtime gates. Never shares IA with Roadmap
A; shares design system, identity, contracts, and audit
services. Source: Ultimate Roadmap PII.4.

- Acceptance: all 14 areas are specified with role scoping rules.
- Acceptance: the spec names every shared backend contract it reuses.

## R0-R8 productization gates (attach, never renumber)

### R0 Domain architecture gate

- Role: task
Settle tenancy, Automation contract, category rules, and
the operating model. Gate: F0 design inputs. Source:
Ultimate Roadmap PII.5.

- Acceptance: each R0 commitment is recorded decided or open with owner.
- Acceptance: no single-tenant shortcut catalog exists.
- Requires P1-1

### R1 Multi-tenancy and lifecycle gate

- Role: task
Deliver hierarchical multi-tenancy plus tenant lifecycle
on the decided topology. Gate: R0 plus the D-1 Neon
topology ADR. Source: Ultimate Roadmap PII.5.

- Acceptance: provisioning, suspension, and offboarding run against the decided topology.
- Acceptance: tenant lifecycle events are auditable per tenant.
- Requires R0, G0-D1

### R2 Catalog gate

- Role: task
Deliver automation catalog, definitions, and versioning
on approved tenancy. Gate: R1. Source: Ultimate Roadmap
PII.5.

- Acceptance: the catalog lists versioned definitions per tenant scope.
- Acceptance: definition versions are immutable once promoted.
- Requires R1

### R3 Runtime and engine gate

- Role: task
Deliver scheduling, orchestration, and execution runtime
on the evaluated engine. Gate: R2 plus the engine
decision. Source: Ultimate Roadmap PII.5.

- Acceptance: scheduled and dependency-driven executions run with recorded evidence.
- Acceptance: the engine selection matches the recorded evaluation.
- Requires R2, F0-4

### R4 Operations workspace gate

- Role: task
Deliver the operations, QA, and management workspace on
the runtime plus observability contracts. Gate: R3.
Source: Ultimate Roadmap PII.5.

- Acceptance: operators monitor runs, approvals, and health without source access.
- Acceptance: QA results and SLA views read live runtime state.
- Requires R3

### R5 Promotion pipeline gate

- Role: task
Deliver per-automation preview, staging, promotion, and
rollback on catalog plus environment gates. Gate: R2
plus Phase 8-9 gates. Source: Ultimate Roadmap PII.5.

- Acceptance: one automation promotes preview to staging to production with evidence.
- Acceptance: rollback restores the prior version with history preserved.
- Requires R2, P8-1

### R6 Onboarding gate

- Role: task
Deliver tenant onboarding plus administration on
tenancy and promotion. Gate: R1 plus R5. Source:
Ultimate Roadmap PII.5.

- Acceptance: a new tenant onboards through the administered flow.
- Acceptance: tenant admins manage only their own scope.
- Requires R1, R5

### R7 Metering model gate

- Role: task
Deliver the metering, quota, and model-compatible event
schema on onboarded tenants. Billing and invoicing stay
DEFERRED by non-goal; the model must not block them.
Gate: R6. Source: Ultimate Roadmap PII.5.

- Acceptance: quota usage is metered per tenant with recorded events.
- Acceptance: no billing or invoicing capability is claimed.
- Requires R6

### R8 Enterprise scale gate

- Role: task
Deliver capacity, resilience, and governance at
enterprise scale. Enterprise stage, not an immediate
commitment. Gate: R7 plus production release
management. Source: Ultimate Roadmap PII.5.

- Acceptance: capacity and resilience targets are recorded and evidenced.
- Acceptance: governance controls hold at the target scale.
- Requires R7

## X1 Threat model completion

### X1-T1 Full threat treatment per surface

- Role: task
Complete the STRIDE-per-surface treatment building on
the existing lifecycle threat model. The lifecycle
document exists; the per-surface expansion is pending.
Source: Ultimate Roadmap PII.6 PII.7 T1.

- Acceptance: every trust surface has a written STRIDE treatment.
- Acceptance: each finding names controls or explicit residual risk.
