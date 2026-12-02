# Independent Adversarial Review — W1 Spine Implementation (P6)

You are the independent senior security and Go architecture reviewer. The
implementer cannot review its own work: review the W1 implementation in the
current working tree as a separately scheduled session.

Read:
- `plans/prompt56.md` (authorization + scope) and `plans/prompt56_plan.md`.
- `plans/w1-implementation-plan-v1.md`, `plans/w1-g-matrix-v1.md`,
  `plans/w1-locking-note-v1.md`.
- `plans/devtest.log` (pre-fix DB failures U1–U5 remediate).
- `plans/w1/evidence/` (G15 live hold runs).
- All W1 source, test, migration, script, and Taskfile changes below.

## Review scope (W1 only — v4, WU-1/2/4/5, and W0 have their own reports)

New: `envelope/` (5 validators + goldens), `orch/` (spine + tests),
`store/migrations/000036–000043` (up/down), `scripts/w1/` + `scripts/w1_test.go`,
`Taskfile.w1.yml`, `fly/w1spine_test.go`, the three W1 plan docs.
Modified: `fly/sprites.go` (WriteFile ctx, checkpoint mutex),
`server/server.go` (lifecycle wiring), `store/migrate.go` (MigrateOnce,
error text), `store/provision_guard_test.go` (2 guards),
`cmd/studio/dev.go` + `dev_test.go` (orch listing, 30m default),
`Taskfile.yml` + `Taskfile.dev.yml`, 14 test files (Migrate→MigrateOnce).

Independently verify; do not accept implementation reports as proof. Focus:

1. Envelope validators: strictness, version enforcement, and every
   COMPLETION comment — is each draft-silent rule justified, or does any
   alter approved contract content?
2. Orch SQL: lease acquire/verify/release races, outbox claim exactness,
   dedup first-wins, fenced-transition enforcement, RLS coverage, grant
   minimality, down-migration correctness. Especial attention: the
   `make_interval` conversions and the freeze-table global design.
3. `MigrateOnce` safety: DSN-keyed Once semantics vs version-staging tests;
   any caller that needed a fresh check.
4. G13 wiring: exactly-one construction, nil handling, pool/token flow,
   JournalRecorder failure modes (sync interface, logged errors).
5. G16 fixes: WriteFile cancellation, checkpoint serialization, power
   observational claims, per-transition authz gate, generator-DB invariant.
6. Hold renewal: delete+recreate crash windows, tie semantics, script exit
   codes, evidence redaction, stub fidelity (the stub previously masked a
   transport bug — verify it cannot again).
7. `dev test` 30m default: correct scoping (DB-only), override intact.
8. Secret hygiene: no credential material in code, tests, scripts, evidence,
   or reports; Taskfile-first compliance for human procedures.

## Explicit outstanding conditions

- Orch DB tests were written blind (no agent DB path); the owner re-run is
  pending — treat DB behavior as unverified until that evidence lands.
- Migrations 000036–043 applied only in run DBs (per devtest.log); the
  persistent branch application is pending.
- G15 live evidence covers create/observe/renew/delete/expiry; confirm the
  proof table in the evidence files matches the claimed closure.
- `store.TestNoProdDbenvImport` fails identically on pristine HEAD
  (pre-existing, unrelated). Do not misattribute it.
- Server DB-suite slowness (56–240s/test over Neon latency) is recorded
  follow-up, not part of this review's verdict.

## Operating boundaries

- Read-only review. Do not change source code, tests, documentation, or plans.
- Do not commit, push, migrate, or perform remote operations.
- Do not read, request, expose, or rotate credentials.
- Do not run database tests unless an owner-authorized disposable Neon
  environment is already explicitly available.
- Preserve all existing working-tree changes and untracked files.
- No `git reset`, `git restore`, `git clean`, or destructive cleanup.
- All builds must use disposable output paths under `/tmp`; never write a
  binary to the repository root.
- Distinguish code-inspection evidence, executed test evidence, race-tested
  evidence, live verification, skipped, and not-run results.

## Deliverable

Produce a versioned review report:

`plans/w1-adversarial-review-report-v1.md`

Include:
- Baseline commit and exact working-tree scope reviewed.
- Finding ID, severity, affected files, exploit/failure scenario, root cause.
- Reproduction evidence or why reproduction is unavailable.
- Required invariant and regression test for each finding.
- Findings classified P0–P3.
- Explicit review of the G15 live evidence and the devtest remediation (U1–U5).
- A final verdict: APPROVED, APPROVED WITH CONDITIONS, or CHANGES REQUIRED.
- A precise list of work that remains blocked.

Do not implement fixes. Stop after delivering the report.
