# Implementation Plan: Approved Roadmap8 Review Amendments

Target: [plans/roadmap8_review_consolidated.md](/home/chaschel/Documents/go/miniapp-studio/plans/roadmap8_review_consolidated.md)
(240 lines, verdict: approved with amendments, W0 authorized, W1–W6
gated). Base: [plans/roadmap8_plan.md](/home/chaschel/Documents/go/miniapp-studio/plans/roadmap8_plan.md)
(W0–W6 + W0P). Insight source:
[plans/plan2_sprite.md](/home/chaschel/Documents/go/miniapp-studio/plans/plan2_sprite.md)
(Doppel I-D1–I-D12, SpriteGuard I-S1–I-S14; evidence in
[plans/doppel-main.md](/home/chaschel/Documents/go/miniapp-studio/plans/doppel-main.md) and
[plans/spriteguard-main.md](/home/chaschel/Documents/go/miniapp-studio/plans/spriteguard-main.md)).
Nothing is implemented by this plan.

How to read this plan: it is a delta overlay, not a rewrite. The base
plan's seven work units, class assignments, and production bars stand;
each section below adds the review's amendments (findings A–J), the
Doppel/SpriteGuard insight applications (cited by plan2 ID), and the
resulting gate deltas. Where review and base conflict, the review
wins — exactly one such conflict exists (W0P deferral, finding E).

## Goal

Incorporate the consolidated review's amendments A–J into the
roadmap8 implementation plan so W0 can proceed on its authorization
with complete design-note requirements, and W1–W6 inherit precise,
pre-approved gate deltas — with Doppel/SpriteGuard best practices
applied at every boundary they evidence, and roadmap8 §11.4's
corrections (no Box fallback downgrade, no honeytoken swap, no
serialization-as-isolation) respected throughout.

## Success Criteria

- Every finding A–J is traceable to work-unit design notes, code
  surfaces, tests, and gate criteria; no amendment is addressed by a
  broad statement (the G-finding rule applied to all ten).
- W0 exits with its five required design records (scheduler/bridge
  wake, policy/scope envelope, bundle/grouping/invalidation, W0P
  deferral, prompt-delivery transport) plus the original Phase 0
  gate — the W1 entry precondition.
- The G1–G16 coverage matrix exists before W1 implementation and is
  fully evidenced at W1 exit, G15 included with live renewal proof.
- The finding-J integrated acceptance scenario passes end to end at
  W6, including restart/duplication/mutation/ambiguity survival —
  with valid flows passing, not just attacks blocked.
- Authorization boundaries hold: W0 stays read-only (probes,
  contracts, redacted evidence); no migration, provisioning, spend,
  GitHub write, deployment, commit, or push happens on review
  authority alone.

## Approach

### Key decisions

- D1. Overlay, not rewrite (review §1 mandate). Work units keep the
  base plan's W0–W6 shape; this plan contributes per-unit deltas
  (ΔW0–ΔW6), new design-note requirements, and gate deltas. The
  traceability appendix maps findings → units → gates.
- D2. W0P deferred (finding E overrides base W0P). Prompt/plan/skill
  provenance stays in Postgres records + content-addressed
  artifacts; GitHub + deployment receipts carry the delivery trail.
  Revival requires a design note proving an external consumer need,
  with hash/validation/approval-compat/migration analysis. Parked
  in a deferred-decisions register, off W3's critical path.
- D3. Insight application by citation, evidence-first. Each applied
  Doppel/SpriteGuard practice cites its plan2 ID and the owning
  evidence file; practices that contradict roadmap8 §11.4 are
  explicitly excluded (Box path stays gateway-only fail-closed —
  the I-D1 ladder minus direct/local; no honeytoken sandbox; no
  shared-mutex-as-isolation).
- D4. Verdict vocabulary merged: roadmap8 §8.4 ALLOW/REVIEW/BLOCK
  ≡ plan2 ALLOW/WARN/BLOCK — REVIEW/WARN both mean "routed to a
  human, effect held" (I-S2 third-verdict model). Worst-wins
  aggregation (I-S3) and the PENDING routed state apply to REVIEW
  uniformly; deterministic code decides, model output never
  authorizes (I-S1).
- D5. fetch_artifact direction verified by code read (finding H.4
  research, done): Studio sends `fetch_artifact` command rows and
  the sprite gateway responds with artifact bytes
  (`gateway/server.go:27,418`, `server/sender_fetch.go:61`,
  `server/gateway_callback.go:14`) — Sprite-to-Studio egress. W0
  must therefore design a Studio-to-Sprite delivery command (or a
  gateway-side authenticated fetch from Studio), not reuse the
  existing path unchanged.
- D6. Class assignments from the base plan stand. Deltas: the
  durable poll schedule/cursors are Class D spine state owned by
  the orchestrator while each bridge poll tick stays Class B
  one-shot; bridge provisioning/lifecycle is Class D (finding B.6
  in W1); scope-envelope checks are Class A; awaiting-clarification
  stays Class D.
- D7. Locking hierarchy fixed now (finding I): Postgres leases +
  monotonic fencing epochs are authoritative cross-instance;
  per-Sprite in-process mutex is contention optimization only (no
  global mutex); every journal transition verifies lease + epoch;
  provider idempotency keys used where Fly supports them, with the
  unsupported remainder honestly documented; UNKNOWN-quarantine
  semantics; exact language (journal exactly-once where
  constraints enforce it, provider effects effectively-once only
  where proven).

## Steps

### ΔW0 — Contracts + five design records (base W0)

Authorizations: read-only probes, contract/design work, redacted
evidence. Incorporates findings A, B (spec), C (contract), D
(semantics), E (deferral), H (transport decision); feeds J (scenario
defined as the W6 target).
- A: freeze the software-factory product decision as a W0 record
  (orchestrator/devops scope, responsibility ends at handoff);
  scrub or qualify any "hands"/business-runtime wording in
  touched docs.
- B: specify the durable scheduler model — orchestrator owns
  schedule, per-connection/folder cursors, leases, dedup, retry
  state; bridge poll is a dispatched job with wake-on-invoke (tick
  pattern per I-D7: busy-guard, bounded history, external wake);
  transactional cursor+events commit; bridge separation + gateway-
  only read-only folder scope (I-D1 ladder minus direct/local per
  §11.4); poll interval as a measured default, not a guarantee.
- C: freeze the scope-envelope + policy contract — the 8 bindings
  (tenant/project/repo/base-SHA, task/prompt digests, paths/tools/
  ops, branch/worktree + GitHub actions, network/dependency rules,
  skill IDs/versions/digests/trust, budgets + expiry, approval
  granularity + target); 3 policy inputs with explicit precedence:
  platform invariants (non-overridable) > persistent user policy
  > task instructions, where task instructions may only add
  restrictions, never widen scope or weaken policy; ambiguity
  pauses for a human decision, never grants authority.
  Coarse/fine approval granularity; agent MAY
  branch/commit/push-authorized/open-PR, MUST NOT merge.
  Deterministic checks use worst-wins (I-S3) with a routed REVIEW
  state (D4); any model-adjacent assessment is explanation-only
  (I-D5). Exact representation rules (I-S6): integer/fixed-point
  budget values in canonical units, string-exact digest
  comparisons — no float thresholds in any gate.
- D: define immutable content-addressed bundle semantics (Box file
  IDs, versions/etags, digests, attachments, policy/skill refs),
  grouping inputs (references, folders, numbering, language —
  agent interprets, Studio records the exact snapshot), settling
  window as grouping aid only, and invalidation rules (post-
  approval change → stale/pause/replan; new files → new intake;
  move/rename/delete ≠ commands unless explicitly configured +
  authenticated). Bundle integrity follows Merkle/parity
  discipline (I-D4).
- E: remove W0P from the critical path; write the deferred-
  decision register entry (revival bar: external consumer +
  hash/validation/compat/migration note).
- H: record the transport decision — content-addressed Studio
  artifact store, dispatch of manifest ID/digest + expiring
  authenticated fetch reference, generator digest-verify-before-
  use (I-D4); new Studio-to-Sprite command given D5's direction
  finding; receipts/logs carry IDs/digests/redacted metadata only,
  never prompt contents (I-S5 receipt discipline, I-S14).
- J (define now, execute at W6): freeze the 10-step acceptance
  scenario, including its chaos set, as the MVP exit target.
- Insight cross-cuts: mode labels on every probe result (I-D2);
  what-is-real table for W0 evidence (I-S14); runbook-shaped
  probe procedures with known answers (I-S9).
- Gate delta: original Phase 0 gate PLUS the five design records
  (scheduler/bridge, policy/envelope, bundle/invalidation, W0P
  deferral, transport) and the frozen J scenario. No W1 without
  all six.

### ΔW1 — Spine + matrix + G15 + locking (base W1)

Incorporates findings B.6, F, G, I; inherits D6/D7. Gated by ΔW0.
- G first: write the G1–G16 coverage matrix before implementing —
  per gap: work item + owning package, regression/fault-injection
  test, live-verification needed (yes/no), evidence artifact, exit
  criterion. G15 has its own row (F below). The matrix is the W1
  tracking surface; broad "hardening" claims reference rows.
- I: locking-hierarchy design note before wiring production calls —
  lease table + fencing epochs, per-transition lease/epoch verify,
  per-Sprite mutex as optimization (I-D10 scope rule; no global
  mutex), Fly provider-idempotency audit (which calls accept keys,
  which don't — documented, not assumed), UNKNOWN-record/reconcile
  paths, crash-window tests, exact guarantee language. Journal
  records executed-only effects post-effect (I-S13: decided ≠
  executed); refusals/cancellations/voids receipted (I-S5).
- F (G15 closure): owner-authorized live Attach/Tasks-hold proof on
  a real Sprite; renewal before 30-minute expiry, restart-safe and
  tied to the durable project/task owner record; renewal-failure,
  detach, cancel, restart, and long-session tests; hold extension
  only on measured evidence; expired hold observable and never
  implying health. Live portion follows a runbook (I-S9 shape:
  prereqs, exact commands, expected outputs, known answers).
- B.6: bridge provisioning/ownership/lifecycle — dedicated bridge
  identity per tenant/workspace/connection boundary, isolated
  bridge Sprite (never cross-tenant, never per-task); exact
  provisioning point recorded; bootstrap modeled on a setup
  script + zero-secret check (I-D11); per-connection allow-listing
  verified, never allow-all.
- Base W1 remainder (journal/outbox, ≥128-bit identity, reconcile,
  revocation, freeze switch per I-S12, budgets, reaper) unchanged.
- Gate delta: original Phase 1 gate PLUS matrix fully evidenced,
  live G15 renewal proof, locking note + crash-window tests green,
  bridge lifecycle recorded. W1 cannot exit with G15 "covered by
  leases."

### ΔW2 — Intake on the durable spine (base W2)

Incorporates findings B (implement), D (snapshot proof), H (delivery
proof). Gated by ΔW1.
- Durable scheduler + poll cursor per the ΔW0 model: orchestrator-
  owned schedule state, dispatched bridge poll jobs (Class B
  ticks), transactional cursor+normalized-events commit;
  pagination/rate-limit/transient/restart/overlap correctness;
  webhook acceleration only where W0 proved support, poll/
  reconciliation always the correctness path. Poll results carry
  mode labels (I-D2); Box paths pre-filled from proven-live
  evidence (I-S11); off-sprite 401 recorded as expected (I-S10).
- Snapshot capture proven: frozen bundle written to the
  content-addressed store with manifest + digest; generator
  retrieval over the ΔW0 transport with digest-verify-before-use;
  Generator-visible material contains frozen bytes only — no
  snippet bytes, credentials, or secret-bearing paths (finding
  H.5 + I-S14).
- Slack two-way: signature verify, replay protection, actor authz,
  rate limits, receipts (auth ladder discipline per I-D8:
  timing-safe compare, loopback distrust on managed infra,
  fixed-input allowlist, per-client limits); clarification loop
  asks over Slack + Box record, resumes with immutable added
  context.
- Clarification wait runs on the D spine with durable state;
  ambiguous grouping/dependency routes to Slack + Box record.
- Gate delta: original Phase 2 gate PLUS cursor-crash tests
  (kill mid-poll → no loss/dup), end-to-end bundle digest
  verification by the generator, secret-absence audits on
  receipts/logs/store.

### ΔW3 — Envelope-bound plans + approvals (base W3)

Incorporates findings C (bind), D (snapshot→approval), skills
trust. Gated by ΔW2.
- Approvals bind the ΔW0 envelope: every check in the
  deploy/broker.go-style broker Verify is deterministic code (I-S1),
  aggregates worst-wins (I-S3) over scope/policy/target/
  budget/digest axes with a routed REVIEW outcome (D4); plan
  release enforces named invariants in the C-01..C-05 style —
  no secrets, paths-only, digest integrity, approval-valid
  (I-D6); ingested plans pass quarantine-before-release with
  deterministic validation (I-D9 quarantine pattern only —
  honeytoken/canary mechanisms excluded per §11.4). Budget and
  digest comparisons follow the I-S6 exact-representation rules
  (integers in canonical units, string-exact digests).
- Scope validation per the frozen contract: precedence enforced,
  conflicts/ambiguity/expansion attempts pause-and-ask (never
  silent broaden); granularity honored (plan-wide vs boundary
  approvals); agent recommendations stay proposals.
- Skills: catalog + Box ingestion with trust labels; poisoning
  negatives; skills never widen scope/grant tools (base).
- Gate delta: original Phase 3 gate PLUS invariant-by-invariant
  release evidence, REVIEW-routing proof (ambiguous → human,
  effect held), granularity tests at both coarse and fine
  settings, drift-void axes (prompt/plan/target/permission/
  policy) each demonstrated.

### ΔW4 — Envelope enforcement + mutation semantics (base W4)

Incorporates findings C (enforce), D (mid-run mutation). Gated
by ΔW3.
- Scope envelope enforced at every material execution boundary:
  step-level checks against allowed paths/tools/targets/budgets;
  unknown/unparseable effects route to the human fail-closed
  (I-S4) with the precision work budgeted (document the
  false-positive-avoidance cases, SpriteGuard-review style).
- Mid-run invalidation: prompt/policy/base-SHA/target drift →
  pause signal to the agent, no further authorized steps,
  partial-work record, return to planning for a new revision +
  approval; new files never mutate the running task. Proven by
  mutation-during-active-run tests.
- Worktree isolation + DAG parallelism per base; worktree
  snapshots note the two-tier discipline (cheap reversible
  per-task snapshots vs whole-machine native checkpoints with
  restart semantics, I-D3); PR-only delivery, agent never merges.
- Gate delta: original Phase 4 gate PLUS boundary-check evidence
  per material step class, live mutation drill (approved run +
  mid-run prompt edit → paused, re-planned, re-approved),
  contamination/ordering proofs under concurrency.

### ΔW5 — Merge/deploy under honest semantics (base W5)

Incorporates finding I (semantics/language); inherits the base W5
merge-verify + deploy + handoff design. Gated by ΔW4.
- Deploy pipeline honors D7 exactly: lease + epoch verified at
  every journal transition; provider idempotency keys where the
  Fly API accepts them; ambiguous build/deploy/health outcomes
  recorded UNKNOWN and reconciled (never blind-retried);
  receipts record executed-only effects post-effect (I-S13).
- Deploy steps carry mode labels (live/scripted-double/mock per
  I-D2); the "no false-green" bar distinguishes started/
  deployed/health-verified/failed/unknown as base requires.
- Gate delta: original Phase 5 gate PLUS an UNKNOWN-drill (forced
  ambiguous deploy outcome → quarantined → reconciled with
  provider evidence, no duplicate effect), idempotency proof on
  the deploy path, and handoff completeness against the ΔW0
  frozen content list.

### ΔW6 — J scenario + full battery (base W6)

Incorporates finding J (integrated acceptance); inherits the base
W6 hardening/rollout design. Gated by ΔW5.
- Execute the frozen 10-step J scenario end to end on real
  surfaces (owner-authorized live portions): flexible multi-file
  Box intent → detect/freeze → OpenCode investigates + plans →
  Box plan + Slack summary → digest-bound approval → scoped
  implementation + PR → human merge → verified deploy → health +
  handoff, then the chaos set (restart, duplicate/overlapping
  events, interrupted agent, prompt mutation, ambiguous deploy)
  with zero unauthorized actions and zero false-green.
- Attack steps inside J and the §14 battery follow the adversary-
  eval methodology (I-S7): production policy/approval code paths,
  exact scoring, attacker-take metric (unauthorized executions =
  0), legit controls that must pass, JSON evidence, hard asserts.
- Evidence bundles ship one command per phase (I-S8); live
  portions run from runbooks with known answers (I-S9); long-run
  monitoring distinguishes content churn from behavior drift
  (I-D7) so nuisance never reads as compromise.
- Gate delta: original Phase 6 gate (six zeros + valid flows)
  PLUS the J scenario green as a whole — phase gates alone do
  not exit W6.

## Validation Plan

Base validation commands stand (`go test` per unit, vet,
migrations, live gates owner-authorized, PRINCIPLES reporting).
Amendment-specific additions:

- ΔW0: five design records reviewed + frozen; wording scrub
  verified by grep audit ("hands"/business-runtime language
  gone or qualified); J scenario frozen and referenced by W6.
- ΔW1: G1–G16 matrix exists pre-implementation and is fully
  evidenced at exit; locking note reviewed; crash-window +
  fencing tests green; live G15 renewal runbook executed with
  recorded evidence; bridge lifecycle + bootstrap recorded.
- ΔW2: cursor-crash drill; generator digest-verify proof;
  mode-label coverage on poll/fetch paths; secret-absence audit.
- ΔW3: invariant-by-invariant release evidence; REVIEW-routing
  proof; granularity matrix (coarse + fine); five drift-void
  axes each demonstrated; quarantine tests; I-S6 representation
  checks (no float comparisons in gates).
- ΔW4: boundary-check evidence per step class; live mutation
  drill; fail-closed precision cases documented + tested.
- ΔW5: UNKNOWN drill; deploy idempotency proof; handoff
  completeness checklist.
- ΔW6: J scenario green end to end; adversary battery with
  attacker-take = 0 and controls passing; evidence bundles
  per phase; tenant-isolation matrix.
- Highest-risk validation overall: **the J scenario's live
  portions** (real Box/Sprite/GitHub/Fly chain) — the first
  moment all integrations must hold simultaneously.

## Risks / Open Questions

- RISK: W0P revival pressure. Mitigation: finding E's bar holds —
  no revival without a design note proving an external consumer
  plus hash/validation/compat/migration analysis. The register
  entry, not hallway consensus, governs.
- RISK: New Studio-to-Sprite delivery command (D5) underestimated.
  Mitigation: ΔW0 designs it with threat model (expiry, scope,
  replay, secret exclusion); ΔW2 proves it before any production
  prompt flows through it.
- RISK: Bridge-per-boundary cost/latency at scale. Mitigation:
  measured in W0 (limits/cost envelope) and W2 (observed); one
  bridge per security boundary is the floor plan, not per task.
- RISK: "30 seconds" poll default calcifies. Mitigation: ΔW0
  records it as probe-only; production value set from measured
  limits with a config knob + runbook note.
- RISK: Attach-hold vendor behavior surprises (G15). Mitigation:
  live proof before reliance; no speculative expiry changes;
  expired-hold observability from day one.
- RISK: Scope-envelope over/under-fit (too coarse voids nothing,
  too fine blocks everything). Mitigation: granularity honored
  per policy; W6 valid-flows-passing is the counterweight to
  over-blocking; precision cases documented (I-S4).
- OPEN: none beyond the base plan's §15 adoptions and the
  review's deferred list (webhooks, grouping heuristics,
  transport details, W0P, DBOS, poll costs, hold duration) —
  each owned by its W0 probe/design record, not by this plan.
- Non-goals: unchanged from base (roadmap8 §2.2); plus no
  platform rewrite — amendments stay bounded per review §6.

## Appendix — Finding traceability

| Finding | Work units | Gate artifact |
|---|---|---|
| A product boundary | ΔW0 | Frozen decision + scrub audit |
| B scheduler/bridge/wake | ΔW0 (spec), ΔW1 (B.6 lifecycle), ΔW2 (implement) | Design record; lifecycle record; cursor-crash proof |
| C scope/policy/granularity | ΔW0 (contract), ΔW3 (bind), ΔW4 (enforce) | Frozen contract; invariant evidence; boundary evidence |
| D bundle/invalidation | ΔW0 (semantics), ΔW2 (snapshot), ΔW3 (bind), ΔW4 (mutation) | Semantics record; digest-verify proof; mutation drill |
| E W0P deferral | ΔW0 | Register entry; W3 unblocked |
| F G15 attach/renewal | ΔW1 | Live runbook evidence + failure tests |
| G G1–G16 matrix | ΔW1 | Matrix pre-exists; fully evidenced at exit |
| H prompt transport | ΔW0 (decision), ΔW2 (prove) | Transport record; E2E digest-verify proof |
| I locking/fencing/semantics | ΔW1 (note + audit), ΔW5 (honor) | Locking note; crash-window tests; UNKNOWN drill |
| J acceptance scenario | ΔW0 (freeze), ΔW6 (execute) | Frozen scenario; green E2E run |

If publish is later requested, each work unit ΔW0–ΔW6 is one
publication unit, in order (amendments to shared base files split
at the hunk level to the earliest unit they serve).
