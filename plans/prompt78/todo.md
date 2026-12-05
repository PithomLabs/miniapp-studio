# Prompt78 todo — live checklist

Target: `main` @ `9278e64` (dirty worktree; inventoried, never
cleaned). Single live tracker per `plans/prompt78/todo_plan.md`.
A box checks only when its evidence pointer exists on disk.
PLAN-ONLY track: no code, fixes, commits, tags, or deploys; only
sanctioned writes are `api/IMPLEMENTATION_PLAN.md` (+ README iff
needed), this tracker, `plans/evidence/api-plan/`, and
`plans/prompt78/prompt_adv.md`.

## P0 Baseline + non-interference inventory. Verdict: COMPLETE

- [x] [agent] Record git baseline (HEAD, branch, full worktree
  inventory incl. untracked evidence; confirm `api/` absent;
  confirm SB1/SB2 + prompt77 + release evidence untouched) —
  proven by header of
  `plans/evidence/api-plan/baseline-v1.log`
- [x] [agent] Confirm the design authority
  (`plans/interface_consolidated.md`: 392 lines, Claude-based
  maximal-engine/minimal-API decision) read and frozen — proven
  by the §P0 log above (digest + section map, no edits)

## P1 Design-authority study. Verdict: COMPLETE

- [x] [agent] Extract the target design (4 classes + A
  Query/Command split; minimal Spec[I]; 5 typed contexts;
  Load/Tx/Effect/Wait/Sleep; Start/Deliver; Capability
  Call/Reconcile/Classify; minimality + Go-limits doctrine) —
  proven by `plans/evidence/api-plan/design-v1.log`
- [x] [agent] Record genuine design flaws only (evidence +
  proposed correction each; no silent redesign) — recorded in
  the §P1 log above (empty list is an explicit statement)

## P2 Existing-architecture map. Verdict: COMPLETE

- [x] [agent] Map every proposed capability to its existing
  authority (K1–K8, D1, locked T1 catalogue, minirun B/C,
  River delivery/scheduling, K5–K8 effects, PG-native Class
  D / WU-RTD, evalkit, observe/lifecycle, Miniapp↔Studio
  handoff) with implemented/partial/planned/missing status
  each — proven by `plans/evidence/api-plan/archmap-v1.log`
- [x] [agent] Record the technology-boundary conformance
  (Go/PG/Neon, River+DBOS within approved decisions, Class D
  PG-native, verify-full; no Restate, no second authorities)
  — recorded in the §P2 log above

## P3 Module-boundary decision. Verdict: COMPLETE

- [x] [agent] Compare `api/` in-root-module vs separate go.mod
  on all 9 mandate axes (dependency direction, internal
  access, import cycles, versioning, local dev/replace,
  root-suite discovery, independent test runs, Studio
  consumption, Miniapp export independence) and recommend
  one with justification — proven by
  `plans/evidence/api-plan/module-v1.log`

## P4 Compatibility audit. Verdict: COMPLETE

- [x] [agent] Audit registration (Query/Command/Job/Batch/
  Flow, Spec[I], refs, identity/duplicates, Contract
  derivation, dispatch; Flow vs miniapp.Run collision) —
  proven by `plans/evidence/api-plan/compat-v1.log` §reg
- [x] [agent] Audit contexts + compile-time matrix
  (Reader/Writer/Task/Item/Run: Go-enforced vs runtime vs
  admission; no dynamic-type-change claims) — proven by
  the §P4 log §ctx
- [x] [agent] Audit Start/Deliver atomicity (active-tx use;
  map to outbox/approval/signal/checkpoint; atomicity
  proven, not assumed) — proven by the §P4 log §tx
- [x] [agent] Audit external effects (Capability/Effect/
  EffectID/classification/reconciliation/receipts/
  quarantine → K5–K8; no competing lifecycle; no
  universal exactly-once claims) — proven by the §P4
  log §fx
- [x] [agent] Audit Class D durability (Load/Tx/Effect/
  Wait/Sleep over PG-native engine; replay/ckpt-atomicity/
  signals/timers/cancel/versioning/recovery; WU-RTD
  dependency stated) — proven by the §P4 log §d
- [x] [agent] Audit Batch (→ minirun cursor/claim; source
  identity, re-derivation, digest, record identity,
  progress, partial failure, resume; no second engine) —
  proven by the §P4 log §batch

## P5 Canonical plan assembly. Verdict: COMPLETE

- [x] [agent] Assemble `api/IMPLEMENTATION_PLAN.md` (§§A–K:
  design decision + illustrative listing; isolation
  architecture; current→target map; public contract;
  four-class design; dependency-ordered phases with
  concrete work units; conformance; Docker-first
  strategy; Studio boundary; risks/blockers/gates;
  completion criteria) — file on disk is the proof
- [x] [agent] Write `api/README.md` iff needed (track
  pointer only) — file on disk or explicit omission
  note in the §P0 log re-check

## P6 Review prompt + closeout. Verdict: COMPLETE (ratified; implementation NOT authorized)

- [x] [agent] Write `plans/prompt78/prompt_adv.md` per
  AGENTS_TODO.md §6 (hostile reviewer, exact scope,
  load-bearing attack checklist, APPROVE / NEEDS-REWORK /
  REJECT) — file on disk is the proof
- [x] [agent] Completion report (mandate §9: 9 items incl.
  untouched-codebase confirmation + exact plan path) —
  `api/IMPLEMENTATION_PLAN.md` §Completion report section
  (in-file, prompt77 precedent)
- [x] [owner] Ratify the canonical plan (review gate).
  No command — reply with APPROVED / amendments. API
  implementation stays FORBIDDEN until v0.1.0 remediation
  reaches its own approved completion state. → APPROVED
  2026-12-04 (NO STRUCTURAL BLOCKERS); 2 bounded spec
  corrections reconciled in-plan (Job LogicalKey in §A
  listing, Start execID return + Deliver use in §D);
  OD-1/OD-2 remain prerequisites for PH6; implementation
  NOT authorized (gates G0–G5 stand).

## Activity log (append-only, one line each)

- 2026-12-04: prompt78 tracker created (todo.md + todo_plan.md per
  todo skill, prompt77 pattern); awaiting GO.
- 2026-12-04: GO (P0–P6, planning-only); P0 done (163-entry
  worktree snapshotted, api/ absent, authority digested).
- 2026-12-04: P1 done (design extracted; 1 flaw F-D1 +
  6 plan-must-specify gaps F-D2..F-D7, no redesign).
- 2026-12-04: P2 done (21-capability map: 2 structural GAPs —
  Flow-function replay, durable-tx — rest DONE/PART/ADAPT).
- 2026-12-04: P3 done (separate-module recommended, 9 axes;
  R1/R2 root-touching needs resolved without root imports).
- 2026-12-04: P4 done (6 audits: GAP-1 Flow-function, GAP-2
  durable-tx, relayed D-continuations, sequential-v0 bound,
  package-name collision R1, F-D8 int-version mapping).
- 2026-12-04: P5 done (IMPLEMENTATION_PLAN.md §§A–K + README;
  OD-1/OD-2 gate D; 6 INT items listed as future work).
- 2026-12-04: P6 agent legs done (prompt_adv.md + §9 report;
  worktree diff identical except api/). Awaiting ratification.
- 2026-12-04: Plan RATIFIED (no structural blockers); 2 spec
  corrections reconciled; track COMPLETE, implementation gated.
- 2026-12-04: FINAL APPROVAL recorded (revised plan accepted, no
  further revisions); OD-1/OD-2 + v0.1.0 + impl-auth gates stand.
- 2026-12-04: implementation-safety assessment delivered
  as assessment.md (verdict: NOT SAFE YET, 6 flip
  conditions); track state unchanged, no code touched.
