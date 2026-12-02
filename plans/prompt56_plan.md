# Prompt56 Plan — W1 Durable Orchestrator Spine (P0–P7)

**Request:** implement `plans/prompt56.md` (autonomous W1 execution under asserted
Project Owner GO). **This turn:** planning only, saved here per explicit request;
no implementation until `go`. On `go`, prompt56's autonomy governs: run P0–P7
without routine pauses, stopping only for prompt56 §5 conditions.

## 1. Inputs (verified present, read-only)

- Prompt: `plans/prompt56.md` (88 lines). Objective: W1 spine; first produce
  `plans/w1-implementation-plan-v1.md`, then execute it autonomously with no
  separate plan approval. RT0 executable gate (§2) over five W0 envelopes;
  G1–G16 matrix before implementation (§3); priorities 1–8; PG18 authoritative;
  River/DBOS only where permitted; independent review (§6); final report contents.
- Roadmap: `plans/miniapp-studio-ultimate-roadmap-v2.1.md` §9.3 (W1 scope),
  §9.9 (W1 gated → this authorization lifts the gate on `go`), §10 substrate
  doctrine (A: Go+Neon tx; B: River+Neon; C: River first; D: DBOS
  default-reject, Postgres-native baseline; queues never substitute for
  authoritative records), RT0 row (sync envelope, classification, effect
  ledger, approvals, idempotency keys, trust modes, blast-radius).
- Review overlay: `plans/roadmap8_review_consolidated_plan.md` (gate delta:
  G-matrix pre-exists; G15 live proof; locking note) + `plans/roadmap8_review_consolidated.md`
  §F (G15 closure spec: live Attach/Tasks-hold proof, renewal before 30-min
  expiry, restart-safe owner-tied renewal, failure/detach/cancel/restart
  tests, observable expiry) and §G (matrix columns).
- W0 records: `plans/w0/` (six exit artifacts + contracts/threat/cost/class
  records) + `plans/w0/exit-report.md` (W0 EXIT DECLARED 2026-12-01; W1 entry
  requires separate GO — prompt56 + user `go` jointly satisfy this).
- Reconciliation anchors (spot-verified): `fly/lifecycle.go:243` constructs
  `NewLifecycle` but nothing wires it into a server runtime (Phase 1 item 1
  is greenfield); `store/migrations/000028_broker.up.sql` (`broker_leases`)
  and `000004/000016` (RLS) + `000013` (deduped ingest log) are reuse precedents in
  adjacent domains — no orchestrator journal/outbox/fencing tables exist;
  `w1pilot/` is the bounded DBOS pilot (one family, must not grow);
  framework `github.com/PithomLabs/miniapp` pinned in `go.mod:6`
  (`contract.Class*` home); `dbenv.WantPGMajor = 18` enforced.
- Precedents: prompt54 (independent-review mechanics); `task dev:bind` /
  `task dev:test` / `task dev:migrate` (owner-terminal Neon controls).

## 2. Key decisions

1. **Plan-to-autonomous-execution scoping.** This file plans prompt56; on `go`
   the agent produces `w1-implementation-plan-v1.md` and then executes it
   without pausing for plan approval, exactly as prompt56 orders. §5 stops
   (architectural conflict, boundary violation, unavailable external
   authorization, material cost/risk) and the P6 review gate still binds.
2. **G1–G16 must be derived, never invented.** Verified: the range is cited
   repeatedly but enumerated nowhere; only G15 is defined (review §F). The
   w1-plan must derive each G exclusively from cited sources (findings A–J +
   B.6/F/G/I, roadmap §9.3, `roadmap8.md` Phase 1 items 1–10 + Phase 1 gate);
   any G without a source citation is rejected in audit. Highest-risk step.
3. **RT0-gate reconciliation.** Prompt56 §2 titles an "RT0" gate but enumerates
   the five W0 envelopes (`studio-task/v1`, `studio-plan/v1`, approval
   commands, Slack envelope, receipt envelope) — those five, executable with
   strict validation + unknown-field rejection + version enforcement, ARE the
   mandatory first gate. Roadmap-RT0 remainder (effect ledger, trust modes,
   blast-radius, sync envelope) maps into G-matrix rows or explicit
   out-of-scope-with-reason. No silent expansion, no silent drops. Envelope
   changes take a new version + justification, never a quiet edit.
4. **Reconciliation before proposal.** The w1-plan inventories existing
   surfaces (lifecycle, leases, outbox/journal, idempotency, freeze/revoke,
   reaper, UNKNOWN, isolation, Bridge, Attach/hold) against the target state
   and reuses where sound: broker-lease/dedup-log patterns, RLS/tenant
   scoping, gateway recover paths (assessed, not assumed). Greenfield is
   declared greenfield (journal/outbox, Postgres leases/fencing, reaper,
   freeze/revocation, UNKNOWN quarantine, Bridge lifecycle, G15 renewal).
5. **Substrate discipline is a gate, not guidance.** Class A: Go + Neon tx, no
   queue. Class B: River + Neon. No DBOS outside `w1pilot/`'s bounded scope;
   no new authority store, ever. The w1-plan's per-component substrate choice
   cites the doctrine line it follows; violations fail audit.
6. **Reviews are reviewer-separate acts.** Prompt56 §6 (implementer never
   reviews its own work) means the executing agent cannot self-clear: security
   review of the implementation + evidence runs as an independent review
   (prompt54 mechanics, versioned report), owner-scheduled. `go` authorizes
   the work, never its self-approval.
7. **Migrations + Neon stay owner-terminal.** Agent authors migration files
   and DB tests; application (`task dev:migrate`) and gate execution
   (`task dev:test`) run owner-side under existing controls. PG18 enforced.
8. **G15 live proof is designed-first, owner-executed.** Renewal design +
   fault-injection harness precede any live call; the live Attach/hold run is
   an explicit owner-terminal step with a pre-registered procedure. If live
   authorization/spend is unavailable, the w1-plan records a precise blocker
   per prompt56 §5/§6 instead of weakening G15.

## 3. Guardrails (prompt56 §4–§5 + standing boundaries)

- Root causes, bounded independently-verifiable changes; frozen R0/S1 and
  unrelated worktree changes preserved (stop-and-report on unexpected deltas,
  never revert).
- Taskfile-first for human CLI; builds to `/tmp` only; no secrets in prompts,
  logs, reports, or argv; no self-approval/self-merge.
- Version every new plan/report; never overwrite accepted artifacts
  (`prompt56_plan.md` verified absent before writing; W0 records untouched).
- Not authorized: production changes, protected-branch merges, deployment,
  unapproved provisioning/spend, credential create/rotate, frozen-architecture
  changes, MiniappSpec changes (§11 holds), growing `w1pilot/`. W2+ out of
  scope. Final tree stays uncommitted (no commit/push without a separate ask).

## 4. Phases

### P0 — Baseline and input lock

- Capture `git status --porcelain`, `HEAD`, tracked/untracked inventory;
  stop-and-report on unexpected deltas.
- Confirm §1 inputs present (prompt56, roadmap v2.1 §§9–10, overlay + review,
  W0 records + exit report, precedent files).
- Exit: baseline record; nothing reverted.

### P1 — Produce `plans/w1-implementation-plan-v1.md` (no approval pause after)

- Full reconciliation inventory per decision 4 (file:line evidence per
  surface: exists/reuse/greenfield + why).
- G1–G16 derivation per decision 2 (each G: source citations + G15 fixed).
- RT0-gate reconciliation per decision 3; substrate choices per decision 5.
- Work breakdown in prompt56 §3 priority order with per-item location,
  invariant, tests, evidence, acceptance; migration list (authored here,
  applied owner-side); G15 live procedure pre-registered; review points
  marked reviewer-separate.
- Exit: file written; self-audit against G1–G6 below; proceed to P2 on the
  same `go` (prompt56 orders no pause).

### P2 — RT0 executable gate (five W0 envelopes)

- Strict validators (unknown-field rejection, version enforcement,
  malformed-input suites) for `studio-task/v1`, `studio-plan/v1`, approval
  commands, Slack envelope, receipt envelope; compatibility with the frozen
  W0 records proven by test (goldens where shape matters).
- Exit: gate suite green; nothing downstream depends on a contract until its
  tests pass (prompt56 §2 rule enforced in P4 ordering).

### P3 — G1–G16 matrix completion

- Auditable table: per G → work item + owning package, regression or
  fault-injection test, live-verification yes/no, evidence artifact, exit
  criterion. G15 row carries the §F closure spec.
- Exit: matrix complete pre-implementation (gate-delta requirement); every row
  traced to P1 sources.

### P4 — Spine implementation (prompt56 §3 priorities 1–7)

- Journal + transactional outbox; dedup/idempotency; Postgres leases +
  monotonic fencing epochs (authoritative; mutexes optimization-only, no
  global mutex); revocation/freeze/budgets; restart-safe recovery + reaping;
  UNKNOWN quarantine + reconciliation; tenant isolation + Bridge lifecycle.
  Locking-hierarchy note before wiring production calls (overlay §I).
- Migrations authored here, applied owner-terminal; lease/fencing crash tests;
  multi-instance + restart/replay proof per Phase 1 gate.
- Exit: priority 1–7 suites green incl. race + fault-injection; evidence
  collected; no DBOS/River outside doctrine (audit per decision 5).

### P5 — G15 live closure

- Renewal design (before 30-min expiry; restart-safe; owner-record-tied;
  observable expiry; longer hold only on measured justification) +
  fault-injection tests (renewal failure, detach, cancel, restart, long
  session) runnable without live access.
- Owner-terminal live run per the P1 pre-registered procedure — or a precise
  blocker (missing authorization/spend/surface + safest next action).
- Exit: live renewal proof evidenced, or blocker documented; "covered by
  leases" never claimed.

### P6 — Independent review + remediation

- Reviewer-separate adversarial review of the actual implementation and
  evidence (prompt54 mechanics: read-only, evidence classes, P0–P3 findings,
  verdict scale, versioned report). Covers security-sensitive and
  cross-package changes.
- Remediate each finding with a regression test; re-review as the verdict
  requires. Executing agent implements fixes; never approves them.
- Exit: review verdict APPROVED / APPROVED WITH CONDITIONS (conditions
  recorded + closed or owner-accepted).

### P7 — Final report + tree status

- Report per prompt56 §6 (G1–G16 verdicts, RT0 results, build/vet/fmt/unit/
  race/integration evidence, G15 proof-or-blocker, findings + remediation,
  limitations/risks, exact changed files + working-tree status) with
  PASS/FAIL/SKIP/NOT RUN discipline (SKIP≠PASS). Versioned, new file.
- Exit: report delivered; tree uncommitted; stop for Project Owner review.
  W2 stays separately gated.

## 5. Validation gates

- G1 Traceability: prompt56 §2/§3 items map 1:1 to phases; roadmap/overlay
  requirements map to G rows or explicit out-of-scope.
- G2 G-derivation audit: every G1–G16 cites its source section; G15 matches
  review §F verbatim in scope; no invented gaps.
- G3 Contract fidelity: W0 envelopes byte-compatible unless a new version +
  justification exists; §2 gate green before any dependent work.
- G4 Evidence discipline: PASS/FAIL/SKIP/NOT RUN with SKIP≠PASS; redacted
  evidence; `/tmp` builds; Taskfile-first human procedures.
- G5 Tree hygiene + versioning: `git status` shows only specified files; new
  plans/reports versioned; accepted artifacts untouched.
- G6 Independence: review report names a reviewer distinct from the
  implementer; no self-approval anywhere in the chain.

## 6. Risks

- G-invention (mitigated: G2 derivation audit; uncited G rejected).
- Scope creep into W2/RT-track build-out (mitigated: decision 3 mapping;
  out-of-scope requires a reason, not silence).
- `w1pilot/` growth or DBOS/River misapplication (mitigated: decision 5
  per-component citation; audit fails violations).
- Migration/Neon routing confusion (mitigated: agent-authors/owner-applies
  split; PG18 enforced; unapproved provisioning refused).
- G15 live authorization/spend unavailable (mitigated: designed-first;
  precise blocker per §5 instead of weakened proof).
- Review logistics (mitigated: reviewer-separate acts owner-scheduled; `go`
  never self-authorizes review).

## 7. Open questions

None — all grounding facts verified in-tree (authorization chain, W0 exit
state, G15 spec, substrate doctrine, reconciliation anchors, Neon controls,
review precedent). Assumptions: (1) user `go` endorses prompt56's no-pause
autonomy for P0–P7 with §5 stops intact; (2) W1-entry GO is satisfied jointly
by prompt56's asserted Project Owner GO plus that `go`; (3) `task dev:*`
owner-terminal controls remain the Neon path. If any assumption is wrong, say
so before `go` and the plan will be revised.
