# Foundational Implementation Plan v1 — Kernel v4 and Next Critical Tasks

Planning task only (prompt60). No code, migrations, live operations,
commits, or pushes performed or authorized by this document. Binding
references: `plans/kernel-userland-architecture-plan-v4.md`
(authoritative kernel scope),
`plans/adv_review_prompt_w2.md` + `plans/prompt_w2_rereview.md`
(W2 review state), W0/W1 completion reports, and repository evidence
cited inline. Every status below was verified against files or logs
listed — nothing is taken on faith.

## 1. Executive decision and foundational-stage status

**Decision:** two independent workstreams, separately accepted.
Workstream A closes W2 (hardening verification + re-review; Box live
stays externally blocked). Workstream B implements Kernel v4 K0–K6.
They share no patch and no acceptance decision.

| Area | Status (verified 2026-12-02) |
|---|---|
| W0 | EXIT DECLARED 2026-12-01 (`plans/w0/exit-report.md`); closed, no contrary evidence |
| W1 | COMPLETE per P7 (`plans/prompt56_completion_report.md`); W1 review APPROVED; W1-F1/F2 hunks additive, suites green; closed |
| W2 code | Implemented + hardening patch present (24 files, 13 new regression tests verified by name); APPROVED WITH CONDITIONS (`adv_review_prompt_w2.md`); re-review briefed, report pending |
| W2 Neon | neon1→neon3 arc green (last full: 7/7); neon4 re-run IN PROGRESS (2/2 so far, log ends mid-run) |
| W2 Box live | BLOCKED EXTERNAL (5 evidence runs, gateway 403, owner levers exhausted); NOT RUN, correctly classified |
| W2 Slack live | Auth green; round-trip needs D1 + bindings (owner-scheduled) |
| Kernel v4 | Plan accepted as scope; implementation NOT STARTED (no kernel code beyond existing primitives) |
| Persistent branch | v44; W2 migrations 000045–049 proven on run DBs only; persistent migrate DEFERRED by owner decision |

## 2. Verified baseline and outstanding blockers

- **Baseline:** HEAD `94f5577` ("prompt56 completion report"),
  clean at W2 S0; current tree adds the W2 patch set only
  (D3 manifest `plans/w2/s0-baseline/w2-manifest.sha256`, 98
  entries; attribution log current through the hardening patch).
  No untracked work outside W2/plans scope was found.
- **Blockers (genuine, action-owning):**
  1. w2-neon4 incomplete (owner batch still running/aborted mid-log;
     27 of 29 tests without verdicts) — blocks re-review evidence.
  2. `adv_review_prompt_w2_v2.md` absent (re-review not yet run) —
     blocks W2 acceptance closure.
  3. Fly Box connector 403 (external) — blocks Box live legs only.
  4. D1 (Slack events/URL/scope) + actor bindings + folder
     confirmation unscheduled (owner actions) — block Slack
     round-trip and live poll legs.
  5. Persistent migrate v44→v49 deferred (owner decision) — blocks
     nothing until live Runner or W3 needs W2 tables on the dev DB.
- **Non-blockers (explicitly):** pre-existing
  `TestNoProdDbenvImport` (identical on pristine HEAD, out of scope);
  WU-3/RV-F2a/D6 (separate tracks); W3+ (not authorized by this plan).

## 3. Workstreams

### Workstream A — W2 hardening and closure (independent)

Gate A1 — patch presence: 24-file hardening set + 13 regression
tests verified present by name (done this session, §5 card W2A-1
re-verifies at execution time; never assume).
Gate A2 — production-intake conditions: P2-1/P3-3/P3-7 proven by
neon4 + re-review before any production intake.
Gate A3 — pre-W3 conditions: P3-1/P3-2 proven before W3 consumes or
acts on W2 answers (no W3 authorization flows from this plan).
Gate A4 — re-review: reviewer-separate execution of
`plans/prompt_w2_rereview.md` → `plans/adv_review_prompt_w2_v2.md`.
Box live stays NOT RUN until the external fix + green probe rerun;
no workaround (director ruling preserved).

### Workstream B — Kernel v4 implementation (K0–K6)

Built directly from v4 §§2–5; §4 of this plan (§7 in v4) lists what
is simultaneously *excluded*. Phase order with contract mapping:

- **K0 — Baseline and contract reconciliation.** Map v4 contracts to
  packages; mark Existing/Reusable/New/Unresolved; assign package
  ownership. No parallel implementations.
- **K1 — Platform identity and tenant binding.** Authoritative
  actor/workload identities, exactly-one-tenant issuance binding,
  issuance/persistence/authentication/revocation/audit paths.
- **K2 — Provider-agnostic grant model.** New schema + state machine
  `pending → active → revoking → revoked`; opaque subject/object/
  operations; expiry; tx/concurrency semantics.
- **K3 — Authorization and admission.** Deny-by-default per-decision
  evaluation over committed state; deploy/provision admission;
  tenant isolation at every entry point.
- **K4 — Revocation and lifecycle governance.** Record-commit
  durable deny without provider dependency; `revoking` denies at
  once; terminal `revoked`; single-controller lifecycle precedent.
- **K5 — Authoritative kernel audit.** Server-side emission on
  deciding paths; decision/subject/object/policy/time, no
  credentials; completeness as a tested invariant.
- **K6 — Isolation, security, acceptance.** RLS/tx tests,
  least-privilege + parity, cross-tenant/spoof negatives,
  state/expiry/revocation/admission/lifecycle negatives, audit
  completeness, no-cache proofs, integration-free kernel-validity
  proofs (zero userland present).

K0 contract map (verified this session):

| v4 contract | Repo anchor | Mark |
|---|---|---|
| HTTP session identity | `server/middleware.go:TenantOf` | Existing |
| Tx tenant scope | `store/tenant.go:TenantOf`, RLS `app.tenant_id` | Existing |
| Operator/service auth | `studio.operators/sessions`, service credentials, definer lookups | Existing |
| Approval ceremony | `approve/` (`Ceremony`/`Verify`/`Record`/`Owner`) | Reusable pattern |
| Spec admission | `runner/admission.go:Admit` (server-derived tenant) | Reusable pattern |
| Credential revocation | `broker/store.go:Revoke`, versioned `markRevoked` | Reusable pattern |
| Server audit emission | `receipts.Emitter.Emit/EmitTx` | Reusable |
| Journal/lease spine | `orch/` (Acquire/Verify, Append, outbox, dedup) | Reusable |
| Lifecycle precedent | `fly/lifecycle.go` transitions + G13 controller | Reusable |
| Budget primitive | `orch.TryConsume` (scope/unit keyed) | Reusable |
| RLS + grant parity | migrations + `store/privilege_parity_test.go` | Existing (extend) |
| Capability grant table | NONE (`capability_snapshots` grants nothing by design) | New (K2) |
| Workload identity issuance | NONE (no Miniapp-as-principal issuance) | New (K1) |
| Grant admission checks | NONE for capability grants | New (K3) |
| Duplicate kernel authz path | NONE FOUND (single session path + complementary service creds) | N/A (v4 §8 demand 7) |

## 4. Dependency graph and ordered milestones

```
W2A-1 (finish neon4) → W2A-2 (re-review v2) → W2 code acceptance
W2A-3 (Box live) ......... BLOCKED EXTERNAL (Fly), independent
W2A-4 (persistent migrate) . DEFERRED (needed by live Runner / W3)
D1 + bindings + D2 (owner) → Slack round-trip → R11 measurements
K0 (reconciliation) → K1 (identity) → K2 (grants) → K3 (authz/admit)
  → K4 (revocation/lifecycle) → K5 (audit) → K6 (acceptance)
```

Critical path: W2A-1 → W2A-2 (days, mostly owner/reviewer time),
then K0 → K1 → K2 (kernel foundation; K3–K6 follow mechanically).
W2A-3/D1/R11 run in parallel whenever unblocked; nothing in
Workstream B waits on them (v4 §6 independence). No W2/kernel
bundling at any milestone.

Milestones: M1 neon4 green → M2 re-review APPROVED (or CONDITIONS
with Box-live the only blocker) → M3 K0 map ratified → M4 K1+K2
land with gates → M5 K3–K5 land → M6 K6 acceptance green.

## 5. Detailed task cards

Naming: W2A-* (closure), K* (kernel). Each card states
prerequisites, scope, files, tests, evidence, exit criteria. No
card authorizes commits, pushes, migrations on the persistent
branch (owner-terminal only), credentials, or live ops beyond its
named owner-terminal batch.

### W2A-1 — Complete the neon4 affected-tests batch
- Prerequisites: hardening patch in tree (24 files + 13
  regression tests verified present by name this session).
- Scope: finish the 29-test affected run (16 selectors; plus 2
  DB-free fellow travelers, TestTickerValidation and
  TestAssembleManifestGolden, that ride the same prefixes);
  triage reds at root
  cause (code/test, never test-weakening).
- Files: none (execution only).
- Tests (exact scope — no duplication of green tests):
  `TestTick|TestCommitPage|TestPollOnce|TestFreezeBundleDB|
  TestServeFetchDB|TestDeliverOnce|TestAssemble|TestSecretAbsenceDB|
  TestSlackCanary|TestJourney|TestIngestEvent|TestClarifyOnceSkips|
  TestPostOnceDB|TestIntakeFetchRoundTrip|TestSlackEventsIngest|
  TestSlackEventsAmbiguous` → append/complete `plans/w2-neon4.log`
  (current log ends mid-run at 2/2 PASS — rerun the full scope;
  per-test provisions make resume-by-subset unreliable).
- Evidence: full log, 29/29 named DB PASS (+2 DB-free), zero FAIL/SKIP-in-scope.
- Exit: neon4 complete-green; any red restarts this card, not the
  review.

### W2A-2 — Independent re-review execution
- Prerequisites: W2A-1 green.
- Scope: reviewer-separate session executes
  `plans/prompt_w2_rereview.md` over the patch set.
- Files: produces `plans/adv_review_prompt_w2_v2.md` only.
- Tests: reviewer re-runs DB-free suites + adversarial battery.
- Evidence: the v2 report with per-finding CLOSED/OPEN.
- Exit: P2-1/P3-3/P3-7 CLOSED (production-intake), P3-1/P3-2
  CLOSED (pre-W3), or new CONDITIONS with precise scope.

### W2A-3 — Box live closure (BLOCKED EXTERNAL)
- Prerequisites: Fly connector fix; owner re-runs
  `task w2:probe:box` green, then the S8 live legs + R11 sampling.
- Scope: probe evidence only; NO workaround design or code.
- Exit: live Box legs PASS with evidence; status flips NOT RUN →
  PASS. Until then this card stays open and blocks nothing else.

### W2A-4 — Persistent migrate v44→v49 (DEFERRED)
- Prerequisites: owner decision that live Runner or W3 needs W2
  tables on the dev DB.
- Scope: single owner-terminal `task dev:migrate`; expect clean
  forward apply (run-DB proof exists for all five).
- Exit: `CurrentVersion` = 49 on the dev branch, logged.

### K0 — Contract reconciliation (ratification card)
- Prerequisites: v4 accepted as scope.
- Scope: confirm/adjust the §3 map; assign package ownership
  (new `kernel/` vs existing homes — decision with rationale,
  default: extend in place, no parallel authz); enumerate the
  exact grant-table columns and state machine events.
- Files: this plan (amend map) + a K0 record note; no code.
- Tests: none (review artifact).
- Evidence: ratified map with owner sign-off on package homes.
- Exit: every v4 contract has an owner package and a
  Existing/Reusable/New mark; unresolved list is explicit.

### K1 — Platform identity and tenant binding
- Prerequisites: K0 ratified.
- Scope: actor/workload identity issuance (exactly-one-tenant
  binding at issuance), persistence, authentication and
  revocation paths, identity audit events. Reuse sessions/
  operators/service-credential precedents; build workload
  issuance new. Tenant derived from authenticated identity at
  every check — add negative tests for caller-supplied tenant.
- Files: TBD by K0 (likely `store/` migration + `server/`
  issuance/verification + `approve/` ceremony binding).
- Tests: issuance/binding round-trip, cross-tenant negatives,
  spoof negatives (forged/self-attested identity refused),
  revocation-of-identity tests, RLS-backed isolation tests.
- Evidence: owner-terminal Neon suite log for the touched
  packages (affected-tests-only scoping).
- Exit: identities issuable, bound, revokable, audited; all
  negatives green; no caller-supplied tenant accepted anywhere
  in the new paths.

### K2 — Provider-agnostic grant model
- Prerequisites: K1 (subject identities exist).
- Scope: new grant schema (subject, opaque object, opaque
  operation names, expiry, lifecycle state); state machine with
  `pending/active/revoking/revoked` and deny-unless-active;
  tx/concurrency semantics (claim-once transitions, no lost
  updates); approval-ceremony binding for grant/deny decisions.
- Files: new migration + grant package (K0-assigned home).
- Tests: CRUD round-trip, state-transition table (legal/illegal),
  expiry-denies, concurrency (double-activate/double-revoke),
  migration up/down, RLS isolation.
- Evidence: Neon log + state-transition matrix in the K2 record.
- Exit: grants issuable/lifecycle-managed with all negatives
  green; zero provider semantics in schema or code (grep gate).

### K3 — Authorization and admission
- Prerequisites: K2.
- Scope: deny-by-default per-decision evaluation over committed
  state (no cross-request cache); deploy/provision admission
  checks; tenant isolation + fail-closed at every entry point.
- Files: K0-assigned authorization package + admission call
  sites (extend `runner.Admit` pattern, do not fork it).
- Tests: unknown/expired/non-active deny; stale-snapshot
  cannot-authorize; admission accept/refuse table; entry-point
  sweep (every public entry resolves tenant from identity).
- Evidence: Neon log + entry-point inventory.
- Exit: all negatives green; no cache authorizes beyond request
  scope (proven, not asserted).

### K4 — Revocation and lifecycle governance
- Prerequisites: K2 (states), K3 (decisions read states).
- Scope: record-commit durable deny; `revoking` denies at once;
  `revoked` terminal; lifecycle transitions on the
  single-controller precedent; irreversible terminal states.
- Files: grant lifecycle transitions + lifecycle wiring.
- Tests: revoke-then-act denied (same-tx and cross-tx),
  revoking-denies, revoked-terminal, illegal-transition table,
  revocation-during-provider-outage simulation (kernel deny
  holds with provider stubbed down).
- Evidence: Neon log.
- Exit: revocation effective at commit with zero provider
  dependency, proven by test.

### K5 — Authoritative kernel audit
- Prerequisites: K2–K4 (decisions exist to audit).
- Scope: server-side emission on deciding paths (reuse
  Emitter/journal); decision/subject/object/policy/time, never
  credentials; completeness as a tested invariant.
- Files: audit call sites on grant/admission/lifecycle paths.
- Tests: per-decision-type emission proofs; tamper/omission
  negatives; no-credential scan over emitted rows.
- Evidence: Neon log + completeness matrix.
- Exit: every kernel decision type emits exactly-once
  complete records; gaps fail tests.

### K6 — Isolation, security, acceptance
- Prerequisites: K1–K5.
- Scope: the v4 acceptance battery — RLS/tx tests,
  least-privilege + parity extension, cross-tenant/spoof
  negatives, state/expiry/revocation/admission/lifecycle
  negatives, audit completeness, no-cache proofs, and
  integration-free kernel-validity proofs (full suite green
  with zero userland integrations configured).
- Files: tests + parity rows only (no new product code
  expected; defects found here reopen their home card).
- Tests: the battery itself, owner-terminal Neon.
- Evidence: single acceptance log + gate record.
- Exit: all green; kernel accepted independent of userland.

## 6. Acceptance gates (separated, never bundled)

- **W2 code acceptance:** W2A-2 verdict APPROVED (or CONDITIONS
  with only Box-live + scheduled items outstanding). Independent
  of kernel work.
- **W2 production-intake readiness:** P2-1/P3-3/P3-7 CLOSED +
  neon4 green. Independent of Box live.
- **W2 external live closure:** W2A-3 green post-Fly-fix. Blocks
  nothing except live-intake claims.
- **Kernel acceptance:** K6 battery green + v4 §§1–6 still
  connector-free (mechanical grep + read-through at K6).
- **Explicit non-gates:** persistent migrate timing (W2A-4),
  D1/bindings/R11 (owner-scheduled), W3 (unauthorized here),
  pre-existing dbenv failure (out of scope unless it touches new
  grants — re-check at K6).

## 7. Risks, unresolved design decisions, stop conditions

- Risks: reviewer availability (W2A-2); Fly fix schedule (W2A-3,
  external); grant-schema churn if K0 finds a better home;
  Neon latency dominating K-phase verification (mitigate with
  affected-tests-only scoping, standing rule).
- Unresolved (genuine owner/architect decisions, not padding):
  package home for kernel grant code (K0 proposes, owner
  ratifies); evidence retention windows (carried from v1, still
  open); grant administration surface (CLI-only vs console).
- Stop conditions (stop and report, do not work around): any
  phase requiring provider semantics in kernel code; any
  migration touching the persistent branch outside owner-
  terminal; any live Fly/connector/Composio operation; any
  credential handling by agent; any red that suggests weakening
  a test instead of fixing code; any request to bundle W2 and
  kernel acceptance.

## 8. Recommended next single active task

**W2A-1: complete the w2-neon4 affected-tests batch** (owner-
terminal; the 29-test command from the hardening handoff — the
current log ends mid-run at 2/2 PASS). It unblocks W2A-2, costs
no design, and retires the largest verification debt on the
board. Kernel work (K0) starts after M1 or in parallel if a
second owner window opens — never ahead of it as the *single*
next task.
