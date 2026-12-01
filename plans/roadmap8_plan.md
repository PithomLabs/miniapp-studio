# Implementation Plan: Roadmap8 as MVP

Target: [plans/roadmap8.md](/home/chaschel/Documents/go/miniapp-studio/plans/roadmap8.md)
(686 lines, 17 sections, Phases 0–6). MVP scope confirmed by owner:
the full roadmap, production bars, no demo shortcuts. Nothing is
implemented by this plan.

Class system (binding workspace definitions): execution classes from
`spec/types.go:84-94` — **A sync, B one-shot background, C bounded
batch, D durable workflow** — with independent risk/trust/placement
axes (prompt41 D5). Class D must earn durable orchestration per
ADR-001 (`docs/DBOS.md`: default do-not-use-DBOS); a durable wait
misclassified as A/B/C is a production incident (`plans/mode.md:67`).
Framework validates declared class against behavior and admission
rejects mismatches (`plans/mode.md:79-84`).

## Goal

Implement roadmap8 end to end as a minimum viable product: Box/Slack
intent → frozen prompt bundles → sprite coding agent plans → explicit
human approval → implementation → GitHub PR → human merge → Fly
Machines deploy → handoff — with every workflow classified A–D, every
roadmap8 phase gate enforced for real, and tenant isolation, evidence,
and adversarial bars held at production level from the first slice.

## Success Criteria

- Each roadmap8 phase (0–6) lands with its gate green on real paths:
  no skipped-DB, mock-as-live, or single-tenant-shortcut passes.
- Every new workflow carries an execution class plus risk/trust/
  placement axes, reviewed one-line-style (`plans/mode.md:81`) and validated
  by admission; any slice discovered to need durable waits is upgraded
  to Class D, never forced into A/B/C (prompt34 checkpoint 3).
- The 12 hard invariants (`roadmap8.md:640-651`) hold under the §14
  adversarial battery: zero unauthorized approvals/merges/deploys,
  zero cross-tenant access, zero secret leakage, UNKNOWNs quarantined
  — while valid intended flows pass (blocking everything is failure).
- Live Box/Slack/GitHub/Fly gates run owner-authorized with expected
  evidence stated up front; every result labelled live, scripted
  double, mock, skipped, or not run.

## Approach

### Sequencing: roadmap8's dependency order, foundations first

Phases land 0→6 as the roadmap mandates ("ordered by dependency"):
Phase 0 proves integrations read-only; Phase 1 closes the lifecycle
spine (rpt.md G1–G16) before any user-facing behavior; Phases 2–5
build intake → plan/approve → implement/PR → deploy/handoff on that
spine; Phase 6 hardens and rolls out. Rejected: vertical thin slice
first — it would build approval semantics on the unwired controller
and repeat G1–G3 at larger blast radius.

### Class D substrate: Postgres-native, DBOS only if earned

Roadmap8 §10.3 already prescribes the spine: durable operation
journal/outbox, idempotency keys, leases/fencing, provider Describe/
list reconciliation, UNKNOWN quarantine. That is a Postgres-native
Class D, consistent with ADR-001's presumption against DBOS. A DBOS
executor exists in-repo (`server/server.go:22` via the miniapp
framework, `w1pilot/`) and stays available: any slice may adopt it
only by passing ADR-001's five-question test in its design note, with
the Postgres path kept as the fallback.

### Execution-class assignment (the A–D application)

| Workflow (roadmap8 ref) | Class | Why |
|---|---|---|
| Webhook intake: Box/Slack/GitHub (§6.2, §9.2) | A | Sync: verify signature, validate, enqueue; no waits |
| Event normalization + prompt freeze (§5.2, §6.3) | A | Single transaction, bounded inputs |
| Plan validation (§3.2, Phase 3.5) | A | Deterministic checks over fetched evidence |
| Approval Verify-before-effect (§5.5, §8.4) | A | Sync recheck of digests/policy at dispatch |
| Merge verification (§9.2 checks 1–7) | A | Bounded checks over webhook + API evidence |
| Spec planning-metadata validation (W0P) | A | Closed-matrix + digest checks, no waits |
| Box bridge poll tick (§6.2) | B | One-shot periodic job, idempotent by event identity |
| Slack outbound notify (§4.2) | B | One-shot with outbox retry (sender pattern) |
| Handoff publish (§9.3) | B | One-shot fan-out to Box + Slack, idempotent records |
| Orphan/stale sweeps (§3.2, §10.3.7) | C | Bounded batch, per-record orphanhood proof |
| Build/test/evidence steps (Phase 4.4) | C | Bounded steps, per-step pass/fail/skip/not-run |
| Adversarial eval batteries (§14) | C | Bounded attack sets, exact scoring |
| Lifecycle controller ops (§10.3, Phase 1) | D | Journal, leases, UNKNOWN reconcile, multi-instance |
| Clarification wait (Phase 2.5) | D | Human waits are durable waits (plans/mode.md rule) |
| Awaiting-approval / awaiting-merge (§10.1) | D | Durable waits with expiry + revocation |
| Implementation supervision (§7.3, Phase 4) | D | Multi-stage DAG, bounded concurrency, restart-safe |
| Deploy pipeline (§9.2, Phase 5) | D | Restart-safe, unknown-reconcile, no false-green |
| Staged rollout (Phase 6.6) | D | Long-lived gated progression with rollback points |

Axes ride along: placement puts the bridge on sprite, orchestrator on
machine, generator on sprite (`spec/types.go:106-110`); trust stays
`confirm` for every human decision surface (autonomous only where
risk is none/read, per `spec/validate.go` autonomous gate); risk
above read needs its G-01 admission path — declared at the W0
classification review for every affected unit.

### Reuse map (what exists vs greenfield)

Reuse: sender durable dispatch, gateway signed protocol, approve
ceremony + Verify + broker pattern, ConnectorClient (Box list/custom
API; GatewaySnippet currently unconsumed), lifecycle contract + tests
(wire, don't redesign), deploy receipt/consume patterns, DBOS
executor + w1pilot (if a D slice earns it). Greenfield: GitHub
adapter (App/webhooks/PR/merge events — repo has no adapter, only
import paths and no-network comments), Slack adapter (only a secret-
scrub reference exists), Fly Machines deploy backend (only the sprite
backend exists), Box bridge sprite, skills catalog + trust labels,
plan/approval/envelope contracts, leases/fencing, reaper.

## Steps

Each work unit W0–W6 mirrors a roadmap8 phase. Classes, surfaces,
tests, and the phase gate travel together; a unit is done only when
its gate is green on real paths.

### W0 — Integration probes + frozen contracts (roadmap8 Phase 0)

Classes: A (probe handlers are sync read-only checks). No live
writes, provisioning, spend, or migration.
- Prove from a Sprite-originated context: Box connection ID, snippet
  shape, folder list/read/download, versions/etags, pagination,
  rate limits, webhook availability; record off-sprite 401 as
  expected. Same discipline for Slack (scopes, signatures, retries,
  thread mapping, identity), GitHub (App/OAuth scopes, webhooks,
  protection/check APIs), Fly (identity, targets, provenance,
  health, rollback, secret ownership).
- Freeze `studio-task/v1`, `studio-plan/v1`, approval/Slack/receipt
  envelopes: flexible content, strict normalized control events.
- Threat-model delta for the Phase 0 item-8 list (malicious
  prompts, injection, forgery, replay, drift, confusion,
  cross-tenant); cost/latency envelope with
  byte/token ceilings where pricing is unknown (never invented
  dollars).
- Classify every W1–W6 workflow A–D in a reviewed table (this plan's
  table is the draft); any chain of human waits defaults to D.
- Tests: contract schema tests; probe scripts with redacted evidence;
  threat-model review record. Gate: roadmap8 Phase 0 gate — no W1
  until probes + boundaries are evidenced.

### W0P — MiniappSpec planning-metadata overhaul (part of W0)

Scope-locked: add plans + prompts planning metadata to MiniappSpec
and nothing else, unless a foundational/structural blocker is
demonstrated (defined narrowly: breaks content hashing, validation
soundness, or approval binding — each such touch needs a design note
and owner review). Depends on the W0 envelope freeze; must land
before W3 plan generation.
- Add one optional top-level `Planning` section (references by
  digest, never inline content): plan ref (id/revision/digest),
  prompt-bundle ref (digest + file refs), task ref, generator
  identity, skill refs (id/version/digest), schema version pin.
  No existing section is restructured.
- Validation follows the closed-matrix precedent (`Component`/`Step`:
  anything else present is rejected): digest formats, version
  compat, cross-ref consistency against the fetched plan.
- ContentHash covers the new section; specs without it hash and
  verify exactly as before (absent = empty). Assess `approve`
  ToolVersion impact: none expected (binding semantics unchanged;
  old records stay valid) — proven by round-trip tests, not by
  assertion.
- Tests: matrix tests (present/absent/unknown-field rejection),
  hash-stability goldens, approve round-trip with and without the
  section, admission interplay (planning metadata never changes
  execution class). Publishes with W0.

### W1 — Durable orchestrator spine (roadmap8 Phase 1)

Classes: D (controller, journal/outbox, leases, reconcile, reaper
supervision); A (transition checks, revocation recheck).
- Wire exactly one production `NewLifecycle` (server wiring, real
  adapter) over a Postgres-backed operation journal/recorder +
  outbox; restart-safe, observable (slog + provider request IDs).
- ≥128-bit project/task→Sprite identity with explicit empty-scope
  namespace + migration/alias plan for `studio-bld-*` names.
- DB leases/fencing for Sprite + worktree ops; multi-instance safe.
- Reconcile from journal + Describe/list; UNKNOWN quarantine, never
  blind retry of possibly-non-idempotent effects.
- Per-transition authorization + revocation inside the execution
  path; persisted owner/tenant freeze switch.
- Power stays observational; no `degraded` without a sourced
  definition + migration. Deadlines everywhere; typed Retry-After
  retry; WriteFile ctx fix; checkpoint-ID race fix; destroy-on-
  failure + dry-run-first reaper. No generator-to-Postgres path.
- Tests: restart/replay, same-key no-double-effect, revocation,
  cancel/timeout, failure-injection, tenant-isolation negatives,
  refusal receipts. Gate: roadmap8 Phase 1 gate.

### W2 — Box + Slack intake (roadmap8 Phase 2)

Classes: A (webhook intake, normalization, freeze); B (bridge poll
tick, outbound notify); D (clarification wait).
- Box bridge adapter in a Sprite: gateway-only, least-privilege,
  read-only, folder-scoped list/read, version/digest capture,
  bounded ~30s polling + webhooks if W0 proved them. No broad Box
  credential leaves the bridge; the generator gets frozen bundles.
- Durable normalization: Box + Slack events → typed commands
  (`APPROVE_PLAN`, `REJECT_PLAN`, … per §5.3) deduped by provider
  event IDs + immutable Box file identity/version. No approval from
  casual filenames; no cancellation from deletion; configured
  move/rename conventions bind to exact targets only.
- Slack two-way: signature verify, replay protection, actor authz,
  rate limits, receipts; clarification loop (ask → Slack + Box
  record → resume with immutable added context).
- Tests: replay/idempotency (poll∩webhook overlap → one task),
  negative authz, ambiguity-never-executes, mode labels on every
  gateway result, secret-absence audits. Gate: roadmap8 Phase 2 gate.

### W3 — Plan generation + approval (roadmap8 Phase 3)

Classes: A (plan validation, approval Verify); D (awaiting-approval
wait); B (plan publish notify).
- Platform skill catalog (versioned, provenance) + user-skill
  ingestion from Box with trust labels; skills guide reasoning,
  never widen scope or grant tools; injection isolation + asset
  validation.
- OpenCode as first generator harness on the persistent project
  Sprite behind a provider-neutral harness interface; frozen prompt
  package in, versioned plan + questions out.
- Studio validates envelope/scope/target/budgets/digests/policy and
  publishes plan to Box + Slack summary; accepts Box/Slack approve/
  reject/revise/cancel/pause into Postgres records. Approval binds
  prompt digest + plan digest + repo + base SHA + actions + skills +
  permissions + budget + expiry; any drift voids it.
- Tests: §14 approval-attack subset (injection, forged/replayed
  Slack, ambiguous/wrong-revision approval, plan/prompt mutation,
  skill poisoning, cross-tenant, self-approval) with zero
  unauthorized dispatches and working valid approvals. Gate:
  roadmap8 Phase 3 gate.

### W4 — Implementation + PR (roadmap8 Phase 4)

Classes: D (implementation supervision, DAG, concurrency); C
(test/evidence batches); A (scope-drift check at each step).
- Post-approval dispatch into isolated task worktrees; agent acts
  inside the §8.3 scope envelope; scope expansion/new targets
  blocked and routed to a new plan revision + approval.
- Dependency-aware parallelism: bounded concurrency, quotas,
  isolated worktrees, DAG ordering, integration branches for
  shared surfaces; project mutex only for shared lifecycle
  mutations, never as isolation substitute.
- Required tests/format/lint/security/dependency/build checks with
  executed-passed/failed/skipped-with-reason/not-run evidence;
  PRs carry plan/task IDs, digests, SHAs, skills, evidence,
  limitations. Agent never merges; in-scope review changes loop
  back, material changes need a new revision + approval.
- Tests: branch/PR permission negatives, protected-branch
  invariant, worktree isolation under concurrency, DAG ordering,
  evidence integrity, drift refusal. Gate: roadmap8 Phase 4 gate.

### W5 — Merge → deploy → handoff (roadmap8 Phase 5)

Classes: A (merge + gate verification); D (deploy pipeline,
health reconciliation); B (handoff publish).
- Signed GitHub merge events reconciled against the API (never
  webhook-alone); verify human merger, approved PR lineage,
  intended SHA, required checks actually passed, bound target,
  valid policy, recorded provenance.
- Build/deploy the exact merged commit to the mapped Fly app with
  immutable artifact digest + receipt; distinguish started/
  deployed/health-verified/failed/unknown; stop-and-notify on
  failure; auto-rollback only under an explicit deterministic
  policy.
- Handoff packet to Box + Slack (commit, PR, digest, target,
  result, health evidence, config/secret needs, limitations,
  operator docs, human next steps); Studio responsibility ends.
- Tests: forged/unmerged/wrong-repo/wrong-SHA/unauthorized-PR
  rejection, protection respected, deploy idempotency,
  failure/unknown reconciliation, handoff completeness, no
  post-handoff business ops. Gate: roadmap8 Phase 5 gate.

### W6 — Hardening + rollout (roadmap8 Phase 6)

Classes: C (adversarial batteries, chaos passes); D (staged
rollout progression); B (evidence-bundle jobs).
- One command per phase producing a timestamped evidence bundle.
- Full §14 adversarial suite through production policy/approval
  code paths; chaos pass (restart, duplicates, overlap, retries,
  loss, limits, stale cursors/leases, crashed agent, orphans,
  mutations, interrupted deploy).
- Tenant isolation verified across Box/Slack/GitHub/Postgres/
  Sprite/Fly surfaces; cost/latency envelopes honored; freeze
  switches, rotation, runbooks, offboarding documented.
- Rollout: internal workspace → one pilot tenant → broader, each
  with entry/exit predicates on observed evidence.
- Gate: roadmap8 Phase 6 gate — the six zeros (unauthorized
  approvals/merges/deploys, cross-tenant, secret leakage,
  unquarantined unknowns) with valid flows passing.

## Validation Plan

Per-unit commands run from the repo root; DB-backed tests use local
Postgres, never a duplicated store. Every result labelled live,
scripted double, mock, skipped, or not run — never mock-as-live.

- W0: probe scripts green with redacted evidence files; contract
  schema tests; threat-model review signed. Highest-risk validation:
  **Box snippet/download + webhook-availability probes** — a negative
  reshapes W2's intake design (poll-only, cursor discipline).
- W0P: `go test ./spec/ ./approve/` (matrix, hash goldens, approve
  round-trip both directions, admission interplay).
- W1: `go test ./fly/ ./store/ ./server/ ./tools/` (journal, leases,
  reconcile, reaper, revocation, restart/replay, multi-instance);
  `go vet ./...`; migration up/down + verify queries on scratch DB.
- W2: `go test` on the new intake packages + `./server/` (replay/
  dedup, negatives, mode labels); secret-absence grep audits; live
  Box/Slack gates owner-authorized via live-verify runbooks with
  expected evidence stated up front.
- W3: `go test` on contracts/skills/approval packages + `./gateway/`
  (approval-attack battery, drift-void axes, role-split negatives);
  live ceremony gate owner-authorized.
- W4: `go test` on worktree/DAG/PR packages + concurrency isolation
  tests; branch-protection negatives; evidence-integrity checks.
- W5: `go test` on merge-verify/deploy/handoff packages + idempotency
  and unknown-reconciliation tests; live deploy gate on a scratch Fly
  app, owner-authorized, before any tenant target.
- W6: evidence-bundle commands per phase; full §14 battery through
  production paths; tenant-isolation matrix; rollout entry/exit
  checklists with observed evidence.
- Cross-cutting: each unit re-verifies its class assignment at
  review time (behavior vs declared class; upgrade on mismatch);
  every phase reports per PRINCIPLES.md with fake-vs-real labeled.

## Risks / Open Questions

- RISK: Class D substrate regret (Postgres journal vs DBOS). Default
  is Postgres per §10.3 + ADR-001; mitigation is the per-slice
  ADR-001 five-question test with the Postgres path kept as fallback.
  Escalation: if two or more D slices independently earn DBOS, revisit
  the default once with measured evidence.
- RISK: Webhook support unproven for Box (and Slack/GitHub app setup
  lead time). Mitigation: W0 probes decide; W2 is poll-correct
  regardless; owner-tracked app approvals start at W0, not W2.
- RISK: Gateway-origin constraint (Sprite-only Box access) complicates
  the always-on orchestrator. Mitigation: bridge-sprite design is the
  default; W0 records it as proven or finds the supported path.
- RISK: Scope size — seven MVP phases with production bars.
  Mitigation: strict phase gates (no phase starts green on skipped
  coverage); each phase independently reviewable and shippable behind
  its gate.
- RISK: Human-wait durability underestimated (prompt34 checkpoint 3).
  Mitigation: waits default to Class D; the W0 classification review
  and per-unit re-verification enforce honest upgrades.
- OPEN (adopted as assumptions from roadmap8 §15 unless W0 overturns):
  hybrid Box intake with ~30s poll default; Postgres authority with
  Box/Slack as command surfaces; explicit-in-thread Slack approval
  semantics; multi-file bundles in the first iteration; persistent
  project Sprite with thread-scoped sessions; single-workspace live
  proof with full tenant scoping; explicit project config for repo
  selection; no auto-rollback without a deterministic policy.
- Non-goals (roadmap8 §2.2, restated): no post-handoff business
  operations; plans are DevOps plans, not capability compositions; no
  self-approve/merge/deploy; Box never replaces GitHub for code; no
  rigid filename schemes; no UI dependence; model output is never
  authorization; no opaque-session-memory continuity.

If publish is later requested, each work unit W0–W6 is one publication
unit, in order (W0P rides with W0); files spanning units split at the
hunk level to the earliest unit they serve.
