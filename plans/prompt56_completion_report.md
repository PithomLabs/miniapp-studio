# Prompt56 P7 Final Report — W1 Durable Orchestrator Spine

**Date:** 2026-12-02. **Authority:** Project Owner GO for autonomous P0–P7
(prompt56 §1). **Track:** `plans/prompt56.md`, plan
`plans/prompt56_plan.md`. **Head:** `8df9d32` ("prompt52"); all work
preserved uncommitted per §6. No commits, pushes, production changes,
or credential operations were performed.

## 1. Verdict

**W1 is COMPLETE.** Every mandatory exit criterion in prompt56 §§2, 3,
6 is proven by named tests and committed evidence:

- RT0 contract gate (§2): 57/57 envelope tests PASS, plus `-race`.
- G1–G16 matrix (§3): every row green on owner-terminal Neon
  (`plans/w1-g-matrix-v2.md`).
- Independent review (§6): three reviewer-separate rounds; final
  verdict APPROVED with "P7 final report may proceed"
  (`plans/adv_review_prompt_devtest_v3.md` §5).
- Evidence reproducible: Taskfile-first targets throughout
  (`task dev:*`, `task w1:*`); logs `plans/devtest3.log`,
  `plans/devtest4.log`, `plans/devtest5.log` plus live G15 JSON.

**W2 remains separately gated** and is not started by this report.

One post-approval delta is recorded honestly rather than hidden: the
int64-seconds hardening (§5.4) landed after the v3 APPROVED verdict.
The owner elected on 2026-12-02 to accept it as strengthen-plus-Neon-evidence
(`devtest5.log`, 3/3 PASS) documented in this report, in lieu of a
fourth review pass. The delta is type-level (the old defect is now
uncompilable) and behavior-proven live; no reviewer finding covers it
because no reviewer finding survives it — the reviewed helper it
replaces no longer exists.

## 2. G1–G16 coverage and verdicts

Matrix: `plans/w1-g-matrix-v1.md` (preserved), `plans/w1-g-matrix-v2.md`
(as-built test names + 3 added tests). Row rule honored throughout:
rows close only on named tests + evidence.

| G | Item | Verdict | Key evidence |
|---|---|---|---|
| G1 | Journal + outbox | PASS | devtest3: `TestJournalAppendListDB`, `TestOutboxClaimDB`, `TestJournalRecorderDB` PASS; devtest5 re-proves Claim paths post-int64 |
| G2 | Dedup + idempotency | PASS | devtest3/4: `TestDedupFirstWinsDB`, `TestDedupConcurrentDB`, `TestDedupKeyStable` PASS |
| G3 | Leases + fencing | PASS | devtest3/4: `TestLeaseAcquireFenceDB` (incl. fence/takeover), `TestLeaseConcurrentDB` (exactly-one-winner) PASS |
| G4 | Locking note + crash windows | PASS | `plans/w1-locking-note-v1.md`; windows pinned by G3/G9/hold/race tests |
| G5 | Revocation in-path | PASS | `TestCheckCredential` incl. reservation-ordering proof (spy: zero consults before check) |
| G6 | Freeze switches | PASS | `TestFreezeTenantDB` PASS; global scope pinned by static `TestFreezeGlobalPolicy` (DB leg impossible by RLS design — §7.4) |
| G7 | Budgets + caps | PASS | `TestBudgetConsumeDB` (scope independence), `TestValidUnit` |
| G8 | Reaper + recovery | PASS | `TestReaperDryRunPurgeDB` (genuine backdating), `TestReaperWindowValidation`, `TestResumePositionDB` (relative assertions) |
| G9 | Restart/replay | PASS | `TestRestartReplayDB` (relative seq; no loss, no dup) |
| G10 | UNKNOWN + quarantine | PASS | `TestUnknownRecordReconcileDB`; zero unsafe retries |
| G11 | Tenant isolation | PASS | `TestCrossTenantOrchNegativeDB`, `TestTenantReservation` (24 entries), `TestValidTenantID` |
| G12 | Bridge lifecycle | PASS | `TestBridgeRegisterCheckDB`, `TestBridgeGatewayOnly`, `TestBridgeEdgesTerminal`, `TestValidateAllowList` |
| G13 | Lifecycle wiring | PASS | `TestLifecycleWiredOnce` (exactly-one controller), server suite green |
| G14 | Identity mapping | PASS | `TestStudioID` (128-bit, determinism, negatives) |
| G15 | Hold renewal (live) | PASS | §4: five-verb live re-proof, `verified_renewed: true` |
| G16 | Execution hardening | PASS | Per-transition authz, deadlines, retry unwrap, power-observational, WriteFile checkpoint, no-generator-DB-import, hold-cancel |

## 3. RT0 schema-test results (§2)

Package `envelope/`: 5 validators (studio-task/v1, studio-plan/v1,
approval commands, Slack event envelope, receipt envelope) with strict
validation, unknown-field rejection, version enforcement,
malformed-input suites, and golden files. **57/57 tests PASS** (fresh
run 2026-12-02, also green under `-race`). No runtime component depends
on an unproven contract: orch/bridge paths consume only validated
envelopes, and W2 is the first real caller — still gated.

Contract completions for areas the frozen records left silent are
explicit in code + goldens and flagged for architect confirmation;
`ESecret` was reused over a new code; `ValidTenantID` is enforced at
all 24 tenant entries.

## 4. G15 live proof (§3.8)

Owner-terminal five-verb sequence against sprite `studio-mgmt`
(`task w1:hold:attach|status|renew|status|detach`), re-proof run
2026-12-01T22:30Z under the fixed verified rule:

- attach → POST 201, GET 200, `verified_present: true`
  (`hold-attach-20261201T223021Z.json`).
- renew → DELETE 204 + POST 201, expiry advanced 23:00:20Z →
  23:00:25Z, `verified_renewed: true`
  (`hold-renew-20261201T223026Z.json`).
- status → 200, present, matching expiry
  (`hold-status-20261201T223027Z.json`).
- detach → DELETE 204, GET 404, `verified_absent: true`
  (`hold-detach-20261201T223029Z.json`).

Renewal semantics are delete+recreate: an earlier live POST-409
refuted re-assert renewal, and the matrix records it. Stub negative
legs (409-faithful refusal, stuck-hold case) are in-tree and green
via `task w1:check`. No blocker; G15 is closed with live evidence.

## 5. Findings and remediation status

### 5.1 Round 1 — CHANGES REQUIRED
(`plans/adv_review_prompt_devtest.md`, 262 lines; brief
`plans/prompt_devtest.md`)

1 P1 (hold-renew certified failure: ignored POST/DELETE statuses,
tie-on-no-op; stub POSTs never 409'd so the stub couldn't catch it),
1 P2 (`orch_leases` missing DELETE grant — `Release()` broken as
`studio_app`, masked by owner-privilege tests), 6 P3s (envelope
hardening, global namespace collision, reaper retention semantics,
bridge transitions, guard scope, comment overclaim). Implementer
remediated all 8 with regression tests: strict verified rule +
409-faithful stub + stuck case; migration pair 000044 + grant audit
with negative control; dup-walk + cap + adversarial cases; etc.

### 5.2 Round 2 — APPROVED WITH CONDITIONS
(`plans/adv_review_prompt_devtest_v2.md`, 188 lines; brief
`plans/prompt_devtest_rereview.md`)

All 8 round-1 remediations verified CLOSED (reviewer executed two
extra adversarial runs). Two new P3s: `CheckCredential` missing the
reservation check (fail-closed in practice), and sub-second reaper
windows truncating to purge-all (execution-proven). Blocking
conditions: the reservation one-liner, the in-flight Neon batch, and
the G15 live re-proof — all three have since closed (§4, §6.2).

### 5.3 Round 3 — APPROVED
(`plans/adv_review_prompt_devtest_v3.md`, 103 lines; brief
`plans/prompt_devtest_rereview2.md`)

Both round-2 findings verified CLOSED with adversarial proof
(reservation check precedes any source consult; fractional/edge
windows preserved). DB log fully green end-to-end, G15 re-proof
internally perfect. "P6 review requirements are satisfied and the P7
final report may proceed." Auth twins noted as a separate v4-track
item, absent by pattern — not a W1 gap.

### 5.4 Post-v3 delta — int64-seconds hardening (fail-closed by type)

`plans/devtest4.log` (2026-12-02) showed 15/16 orch green with one
FAIL: `TestOutboxConcurrentClaimDB`. Root cause: `Claim` took
`time.Duration` but bound it as seconds, so the test's bare `60`
meant 60 nanoseconds — claims expired instantly and both racers
re-claimed the same rows. Production's contract was ambiguous in the
same direction; the old `intervalSeconds` helper papered over reads
but could not stop a caller passing nanoseconds.

Fix (no SQL change, no migration): `Claim` and all four reaper
functions now take integer seconds (`claimTTLSeconds int64`,
`olderThanSeconds int64`); non-positive values are refused before
SQL; the helper and its test are retired. The defect class is now
unrepresentable — passing a `time.Duration` fails compilation.
`TestOutboxConcurrentClaimDB` was additionally hardened to 3 rounds
with fresh row sets per round. Verified: `plans/devtest5.log`
(`TestOutboxClaimDB`, `TestReaperDryRunPurgeDB`,
`TestOutboxConcurrentClaimDB` — 3/3 PASS on Neon, v44 run DB), plus
fresh local gates (§6.1). Review-coverage disposition: owner
decision 2026-12-02, recorded in §1.

## 6. Build, vet, formatting, unit, race, integration evidence

### 6.1 Fresh local gates (2026-12-02, this tree)

- `gofmt -l` (repo, excl. vendor): clean.
- `go vet ./...`: clean. `go build ./...`: clean.
- `go test ./envelope/ ./orch/`: ok (57 envelope PASS by count).
- `go test -race ./envelope/ ./orch/`: ok.

### 6.2 Owner-terminal Neon batches

- `plans/devtest3.log`: fully green full-suite run — 38 named
  `--- PASS`, zero FAIL, zero SKIP; `orch` ok (249s) incl. both
  resume tests; store/server/tools all ok.
- `plans/devtest4.log`: full run at v44; store/server/tools ok;
  orch 15/16 with the single concurrent-claim FAIL that motivated
  §5.4. No other failure, no SKIP.
- `plans/devtest5.log`: scoped post-fix re-run (affected tests
  only, per standing principle) — 3/3 PASS (§5.4). No SKIP.

### 6.3 PASS / FAIL / SKIP / NOT RUN ledger

- PASS: everything in §6.1–6.2; G15 live set (§4); `task w1:check`.
- FAIL (pre-existing, untouched by W1, identical on pristine HEAD
  where checked): `TestNoProdDbenvImport` (store; offender
  `cmd/studio/configcred.go`, not a W1 file);
  `TestCheckAgentSpawnIdentity` flake (cmd/gateway; fails only under
  full-suite load, passes standalone and full-package).
- SKIP: none in any devtest log. No skipped test is claimed as pass.
- NOT RUN: WU-3 tests (blocked pending independent RV-F2a, separate
  track); global-freeze DB leg (replaced by static policy test by
  design, §7.4); server auth twins (v4-track gate, absent by
  pattern); any W2 intake (gated, not started).

## 7. Remaining limitations and risks

1. **WU-3 / RV-F2a / D6** remain blocked on their own tracks; W1
   assumes nothing about them.
2. **`TestJournalAppendListDB` absolute `s1 == 1` assertion** is
   green in every observed run but order-fragile (table-global
   `orch_journal.seq`). Follow-up: convert to relative like the
   resume tests. Non-blocking.
3. **Pre-existing failures** (§6.3) are environmental/legacy, owned
   outside W1; the dbenv guard and gateway flake need their own
   dispositions before CI can be fully green.
4. **Global-freeze DB leg** is untestable live (fresh run DBs + RLS
   design); the static policy test pins the intended behavior. Any
   future change to freeze DDL must revisit this.
5. **Scoped-test discipline**: devtest5 established the standing
   principle (affected tests only + stated justification); future
   batches should also weigh run-DB provision cost (~150s v1→v44),
   which dominates small-batch wall time.
6. **Contract completions** in envelope/ (silent areas made explicit)
   await architect confirmation; flagged, not hidden.

## 8. Changed files and working-tree status

HEAD `8df9d32`; **114 status entries, all uncommitted** (43 tracked
modified/deleted, 71 untracked paths). Full verbatim status is
Appendix A. W1-attributed set:

- **New packages:** `envelope/` (5 validators + goldens + tests),
  `orch/` (journal/outbox/leases/dedup/freeze/budgets/revoke/unknown/
  reaper/recover/bridge/identity/retry/lifecycle/hold + tests),
  `scripts/w1/` + `scripts/w1_test.go`, `Taskfile.w1.yml`,
  `fly/w1spine_test.go`.
- **New migrations:** `store/migrations/000036`–`000044`
  (journal/outbox/leases/dedup/freeze/budgets/unknown/bridge +
  leases-DELETE grant), each with down migration; v44 confirmed
  applied on Neon run DBs.
- **Modified shared files (W1 behavior):** `fly/sprites.go`
  (WriteFile ctx, checkpoint mutex), `server/server.go` (G13
  lifecycle wiring), `store/migrate.go` (MigrateOnce, actionable
  errors), `store/provision_guard_test.go` (3 guards),
  `cmd/studio/dev.go` (orch listing, 30m default, `--db-name`),
  `Taskfile.dev.yml`, `Taskfile.yml`, plus MigrateOnce test-switch
  updates across DB test files.
- **Plans/evidence:** `plans/w1-implementation-plan-v1.md`,
  `plans/w1-g-matrix-v1.md`, `plans/w1-g-matrix-v2.md`,
  `plans/w1-locking-note-v1.md`, `plans/w1/`,
  `plans/prompt_devtest*.md`, `plans/adv_review_prompt_devtest*.md`,
  `plans/devtest*.log`, this report.

The remainder of the uncommitted tree belongs to earlier tracks
(MiniappSpec v4 stages, WU-1/2/4/5, W0 records) and is preserved
untouched per authorization. Nothing in W1 modifies frozen R0/S1
contracts, renames MiniappSpec into an authority artifact, or
introduces an unapproved store (Neon PG18 authoritative; DBOS
confined to `w1pilot/`).

## Appendix A — verbatim `git status --short` (2026-12-02)

```
M AGENTS_GUIDELINES.md
M Taskfile.dev.yml
M Taskfile.yml
D artifact/secrets.go
D artifact/secrets_test.go
M attest/attest.go
M attest/db_test.go
M automation/db_test.go
M availability/db_test.go
M broker/db_test.go
M capability/db_test.go
M cmd/studio/appcontract.go
M cmd/studio/dev.go
M cmd/studio/dev_test.go
M cmd/studio/migrate.go
M cmd/studio/studio_test.go
M deploy/bundle.go
M deploy/run.go
M deploy/run_test.go
M docs/taskfile.md
M e2e/boundary_b/provision_test.go
M fly/sprites.go
M invite/db_test.go
M plans/miniappspec_v3.md
M plans/w0/00-index.md
M plans/w0/cost-latency.md
D render/components.go
D render/doc.go
D render/render.go
D render/render_test.go
M sandbox/runner.go
M sandbox/store_test.go
M server/server.go
M server/server_test.go
M spec/validate.go
M store/migrate.go
M store/migrate_wiring_test.go
M store/provision_guard_test.go
M tools/registry_test.go
M tools/scrub.go
M tools/tools_test.go
M w1pilot/db_test.go
M w1pilot/drill_test.go
?? .agents/memory/miniapp-studio/rv-f2a-clarification.md
?? Taskfile.w1.yml
?? envelope/
?? fly/w1spine_test.go
?? orch/
?? plans/adv_review_prompt_devtest.md
?? plans/adv_review_prompt_devtest_v2.md
?? plans/adv_review_prompt_devtest_v3.md
?? plans/automation-patterns_z.md
?? plans/automation_jobs.md
?? plans/automation_patterns.md
?? plans/devtest.log
?? plans/devtest2.log
?? plans/devtest3.log
?? plans/devtest4.log
?? plans/devtest5.log
?? plans/miniapp-studio-ultimate-roadmap-v2.1.md
?? plans/miniapp-studio-ultimate-roadmap-v2.md
?? plans/miniappspec-v4-acceptance-remediation-plan-v1.md
?? plans/miniappspec-v4-acceptance-remediation-plan-v2.md
?? plans/miniappspec-v4-adversarial-review-report-v1.md
?? plans/miniappspec-v4-wu1-2-4-5-review-report-v1.md
?? plans/miniappspec_v4.md
?? plans/prompt53.md
?? plans/prompt53_plan.md
?? plans/prompt54.md
?? plans/prompt55-plan-v2.md
?? plans/prompt55.md
?? plans/prompt55_plan.md
?? plans/prompt56.md
?? plans/prompt56_plan.md
?? plans/prompt8_completion_report.md
?? plans/prompt8_plan.md
?? plans/prompt_devtest.md
?? plans/prompt_devtest_rereview.md
?? plans/prompt_devtest_rereview2.md
?? plans/roadmap-v2.1_pipeline.md
?? plans/w0/evidence/
?? plans/w0/exit-report.md
?? plans/w1-g-matrix-v1.md
?? plans/w1-g-matrix-v2.md
?? plans/w1-implementation-plan-v1.md
?? plans/w1-locking-note-v1.md
?? plans/w1/
?? scripts/w1/
?? scripts/w1_test.go
?? secretspan/
?? spec/v4.go
?? spec/v4_test.go
?? spec/v4io.go
?? spec/v4validate.go
?? store/migrations/000036_orch_journal.down.sql
?? store/migrations/000036_orch_journal.up.sql
?? store/migrations/000037_orch_outbox.down.sql
?? store/migrations/000037_orch_outbox.up.sql
?? store/migrations/000038_orch_leases.down.sql
?? store/migrations/000038_orch_leases.up.sql
?? store/migrations/000039_orch_dedup.down.sql
?? store/migrations/000039_orch_dedup.up.sql
?? store/migrations/000040_orch_freeze.down.sql
?? store/migrations/000040_orch_freeze.up.sql
?? store/migrations/000041_orch_budgets.down.sql
?? store/migrations/000041_orch_budgets.up.sql
?? store/migrations/000042_orch_unknown.down.sql
?? store/migrations/000042_orch_unknown.up.sql
?? store/migrations/000043_bridge_lifecycle.down.sql
?? store/migrations/000043_bridge_lifecycle.up.sql
?? store/migrations/000044_orch_leases_delete.down.sql
?? store/migrations/000044_orch_leases_delete.up.sql
?? tools/v4snapshot.go
?? tools/v4snapshot_test.go
```

(`git diff --stat`: 43 files, +451/−969. This report itself is
untracked and therefore absent from the listing above.)

