# ADR-0003: DBOS Selective Adoption for Miniapp Studio (ADR-001 Studio Adaptation)

| Field | Value |
|---|---|
| Status | RATIFIED 2026-12-03 (Owner "go"; DBOS exceptions evaluable under these gates) |
| Date | 2026-12-03 (UTC) |
| Adapts | `docs/DBOS.md` ("OpenLevel ADR-001", preserved unchanged as historical record) |
| Authority | Technology Boundary Policy v1 (PROPOSED) §3; implementation plan TB2 |
| Scope | Studio + Miniapp DBOS adoption decisions only. Does not adopt DBOS anywhere by itself. |

## 0. Why this adaptation exists

`docs/DBOS.md` contains sound qualification gates (Gates 1–4), a complexity score,
and a decision set (REJECT/DEFER/PILOT/ADOPT/RETIRE), but it is written for the
OpenLevel stack (Hono + pg-boss). Miniapp Studio's approved stack is Go + Neon
PostgreSQL + River, with minirun/K5–K8 as the execution-safety substrate. This ADR
adapts the gates to the Studio stack **without weakening any gate**: every
substitution below is stack-naming only; qualifying thresholds, evidence burdens,
and the default-reject posture are preserved verbatim in intent.

## 1. Substitution table (complete)

Every OpenLevel-stack reference in `docs/DBOS.md` maps as follows. No other text
changes carry normative force.

| `docs/DBOS.md` reference | Studio reading |
|---|---|
| OpenLevel (title, scope, §§4B, 10, final rule) | Miniapp Studio |
| Hono + domain services (§2 Class A, §10 diagram) | Go handlers + domain services + Neon PostgreSQL |
| pg-boss (§2 Class B, §8 coexistence, §9D, §10 diagram) | Riverqueue on Neon (the approved job mechanism); minirun/K5–K8 where the question is execution safety, not delivery |
| "existing job mechanism" (§2 Class C, §6.8) | River in Studio; evaluated before DBOS |
| "existing application infrastructure" (Gate 4 Alternative A) | Go handlers + Neon transactions + River + minirun/K5–K8 + Studio effect records, as applicable to the workload |
| "existing queue" (§6.8) | River |
| PostgreSQL (unqualified) | Neon PostgreSQL 18, `verify-full` TLS |

## 2. Governing principle (adapted, undiluted)

Miniapp Studio does not use DBOS by default. DBOS must earn its place through
demonstrated requirements. Use DBOS only when its durability, recovery,
orchestration, and transaction capabilities provide greater value than the
accidental complexity of adopting and operating it.

DBOS is never justified merely because a task is async, backgrounded, scheduled,
queued, multi-step, or "consistent". The five screening questions (§1 of source)
apply unchanged, with "existing background-job mechanism" read as River and
"ordinary application code, PostgreSQL transactions" read as Go handlers + Neon
transactions + minirun/K5–K8.

## 3. Class screening (adapted §2)

- **Class A** (ordinary operation): do not use DBOS. Go handlers + domain
  commands + Neon PostgreSQL.
- **Class B** (simple background job): prefer River. Do not introduce DBOS for a
  single asynchronously executed task.
- **Class C** (multi-step background operation): evaluate River first. Use DBOS
  only when recovery, checkpointing, concurrency, or lifecycle requirements are
  otherwise expensive to implement correctly. Multiple steps alone never suffice.
- **Class D** (durable business workflow): DBOS is the preferred *candidate* and
  must still pass Gates 1–4 plus the complexity assessment. Under the Technology
  Boundary Policy, the Class D default remains the PostgreSQL-native durable spine;
  this section names candidacy, not adoption.

## 4. Qualification gates (preserved)

**Gate 1 — Durable execution is a genuine requirement.** At least one of: recovery
after process termination; durable waits; checkpoint resumption; progress across
deployments; multi-stage execution; durable wait on external event or human
decision. Restart-from-scratch operations and mere scheduled jobs fail this gate.

**Gate 2 — Meaningful orchestration complexity.** At least two substantial
characteristics from the source list (independently committed stages; delays/waits;
external events/callbacks; human approval; dependent external services; inter-stage
retries; fan-out/concurrency; compensation; cancel/resume/intervention; history and
lifecycle visibility).

**Gate 3 — Failure has meaningful business consequences.** Human judgment only:
lost follow-ups, duplicates, incomplete onboarding, lost progress, incorrect
bookings, repeated payments, unrecoverable operations, forced manual intervention.
Harmless-and-retryable failures fail this gate. **Automation must never render the
Gate 3 verdict**; it may only check that a human verdict is recorded with evidence.

**Gate 4 — DBOS must reduce total complexity.** Compare complete implementations:
Alternative A (existing Studio infrastructure: Go handlers, Neon transactions,
River, minirun/K5–K8, Studio records — workflow state, checkpoints, timers,
reapers, claims, concurrency, retries, history, versioning, reconciliation as the
workload requires) vs Alternative B (DBOS capabilities actually needed + the
Studio-side remainder: business idempotency, provider reconciliation, authorization,
business rules, monitoring, recovery). Adopt only when B is genuinely simpler with
stronger guarantees. **The net-complexity verdict is human-only**, same rule as
Gate 3.

## 5. Complexity score, decision set, engineering constraints (preserved)

- **Score** (source §4): seven dimensions × 0–2 (lifetime, stages, waiting,
  recovery, external effects, coordination, human involvement); bands 0–4
  ordinary code/job, 5–7 evaluate River+DB first, 8–10 strong candidate +
  architectural comparison, 11–14 very strong candidate + justify-any-custom
  alternative. Advisory only: high scores don't mandate DBOS, and a critical
  multi-day wait can qualify on a low score. Gates decide, not the number.
- **Decision set** (source §9G): REJECT / DEFER / PILOT / ADOPT / RETIRE, one per
  evaluation, recorded with the §9A–G answers. No silent consideration-to-adoption.
- **Engineering constraints** (source §7, binding on any PILOT/ADOPT):
  deterministic workflow execution (§7.1); idempotent side effects + stable
  business-operation identity + UNKNOWN quarantine (§7.2); transactional
  boundaries verified, never assumed (§7.3); intentional stable workflow identity
  (§7.4); versioning/draining strategy (§7.5); payload discipline — identifiers
  only, never credentials/records/DSNs (§7.6); recovery/observability policy
  (§7.7); operational cost review incl. DBOS Transact Go edition verification
  (§7.8).
- **Coexistence** (source §8, River-substituted): River and DBOS may coexist only
  as an intentional, inventoried state with one authoritative execution owner per
  workload; never dispatch one operation to both; no second outbox/scheduler
  without a specific reason; target is the simplest reliable architecture.

## 6. Studio evidence rules (new, required by the governing stack)

- Evidence links in a DBOS evaluation must name the Neon project/branch carrying
  them; localhost/Docker/Testcontainers evidence is inadmissible for adoption
  verdicts (pilot *mechanics* may be exercised locally, but the ADOPT verdict
  requires Neon-branch evidence).
- Evaluations cite pinned versions: `dbos-transact-golang` version, framework
  `miniapp` version, Go toolchain, Neon PG major.
- The evaluation record lives with the workload's task/policy records (per-operation,
  matching Class assignment), not in MiniappSpec.

## 7. Worked example: w1pilot backfilled evaluation (PILOT, pre-existing decision)

The W1 pilot (owner PILOT decision 2026-11-28; `w1pilot/`, three Class D waits:
owner approval, customer acceptance, payment status) predates this adaptation.
Backfilled §9A–G answers — a worked example, not a retroactive violation:

- **A. Business requirement:** waits up to 31 days (`MaxTimeoutSecs`) for human/
  external signals, resumable across restarts, exactly-once signaled,
  tenant-isolated. Pilot bound: wait mechanics only, no credentials in workflow
  state, no live-money effects (`w1pilot.go` package doc).
- **B. Execution characteristics:** single Recv + one transaction step per wait
  (`waitWorkflow`: `dbos.Recv` on `w1.<kind>` topics with timeout, then
  `RunAsTransaction` outcome write); deterministic (no time reads/randomness/IO
  outside the step); resumes after restarts/deployments; versioned registry
  (`CompatVersion` + drain test); cancelable with terminal-state reporting.
- **C. Failure analysis:** crash before resolve replays to Recv; ambiguous
  outcomes recorded visibly (`error` outcome, never stuck-registered); duplicate
  submits attach via deterministic `RunIDFor` (tenant/entity/wait/idemkey);
  conflicting registrations refused (`ErrWaitState`); operator surface
  (Status/Cancel) is tenant-scoped.
- **D. Existing alternatives:** plain PG tx cannot wait days; a River job would
  need a polling loop plus a custom wait-state machine, signal routing, reaper,
  and version draining — i.e., reimplementing Recv; hence the pilot.
- **E. DBOS benefits used:** Recv-with-timeout, workflow identity/dedup
  (`WithWorkflowID`), transactional outcome step, versioned registry, Signal/
  Cancel. Explicitly unused: durable sleep, queues, history UI.
- **F. Accidental complexity:** `dbos-transact-golang` dependency + system schema
  (`BootstrapSystemDB` owner bootstrap; deliberately broad grants documented as
  pre-production follow-up); single-DB `DataSource` aliasing caveat (documented
  revisit for multi-DB topologies); registration-dedup workaround
  (`registeredCtxs`, live `ConflictingRegistration`); pilot scope cap (one
  family, one version).
- **G. Decision: PILOT** (recorded 2026-11-28) with measurable criteria:
  wait/resume, restart recovery, idempotency, version draining, tenant isolation.
  ADOPT requires a fresh evaluation under this adapted ADR with Neon-branch
  evidence. **This backfill grants no ADOPT.**

## 8. Ratification effect

On Owner ratification: DBOS exceptions become evaluable under these gates;
`studio app validate` may accept an ADR reference in this shape (TB6); the
w1pilot backfill stands as the format precedent. Until ratification, every DBOS
use fails closed at admission. Ratification adopts no workload — each workload
still needs its own PILOT/ADOPT evaluation with human Gate 3/4 verdicts.
