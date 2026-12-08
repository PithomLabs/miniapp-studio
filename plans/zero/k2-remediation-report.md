# K2 Remediation Report (prompt61.1, plan v3)

Implementer report. Not an approval of my own work; readiness for
one bounded independent re-review is recommended in §F.

## A. Baseline and scope

- Branch: `main`, HEAD `7136424` ("writeup8.md").
- Initial working tree: 5 tracked files modified, all additive
  (+49/−0): `cmd/studio/dev.go` (+1), `dbenv/provision.go` (+3),
  `receipts/receipts.go` (+6), `store/privilege_parity_test.go` (+6),
  `store/provision_guard_test.go` (+33). Matches the v3 §0 snapshot.
- Untracked at R0: `grants/`, `store/migrations/
  000052_capability_grants.{up,down}.sql`, `plans/adv_review_k2.md`,
  `plans/k1-neon.log`, `plans/k1-neon6.log`, `plans/prompt61{,.1}.md`,
  `plans/prompt61.1_plan{,_v2,_v3}.md`, plus other-track plans
  (`decision_note_plane_boundary.md`, `roadmap8*`, `roadmap8.{1,2,3}*`)
  — read as context only, never modified or attributed to K2.
- Zero-production-caller sweep (R0): no Go file outside `grants/`
  imports `miniapp-studio/grants` or references `grants.New` /
  `grants.Store` (K2 tests are in-package). K3 boundary holds.
- Plan drift check: no unexplained working-tree changes since v3
  planning; the only delta is this remediation's own artifacts.

### Exact files changed (filled per-WU)

- R1 (H1): `grants/grant.go` (Evaluate), `grants/grant_test.go` (H1 tests)
- R2 (M1): `grants/grant.go` (error mapping), `grants/grant_test.go` (M1 tests)
- R3 (H2): `store/migrations/000053_ceremony_ledger.{up,down}.sql` (new),
  `grants/grant.go` (Activate), `grants/grant_test.go` (H2 tests),
  `dbenv/provision.go` + `store/privilege_parity_test.go` (ledger mirror/parity, if app role touches the ledger)
- R4 (M2): `grants/grant.go`, `receipts/receipts.go` (if authority kind added), `grants/grant_test.go`
- R5 (M3): `store/migrations/000054_audit_append_only.{up,down}.sql` (only if revocation proves safe) + parity updates, else comment-only claim narrowing
- R6 (L1/L2): `grants/grant.go`, `grants/grant_test.go`, migration-adjacent doc comment

Unrelated changes left untouched: all other-track plans, W0/W1/W2 code,
`cmd/studio/configcred.go` (pre-existing `TestNoProdDbenvImport` failure,
prompt52 track — not mine, not fixed here).

Final change inventory: 5 tracked files (+79/−3, all K2-attributed),
`grants/` + `000052` (K2 baseline, review-frozen content) +
`000053`/`000054` pairs (this remediation) untracked; `plans/`
additions are this report and the v1–v3 plan lineage.

## B. Finding-by-finding disposition

### K2-H1 — multi-grant evaluation (CLOSED, Neon PENDING)

- Root cause: `Evaluate` selected `ORDER BY updated_at DESC LIMIT 1`
  and decided on that single row, so a newer expired/pending/revoking
  row shadowed an older authorizing one; ties could flap.
- Correction: authorizing-first ordering — existential predicate
  first, then expired-actives (closest to authorizing), then
  `updated_at DESC, id ASC` (total order: PK + fixed tenant ⇒ no
  flapping). No-row ⇒ `no-grant`; non-active ⇒ `state`; expired ⇒
  `expired`; then subject gate. Same single `Evaluate`; RLS and
  deny-on-error preserved.
- Files: `grants/grant.go` (decide query + comment), `grants/grant_test.go`.
- Tests: `TestGrantMultiGrantDB` (12 overlap cases incl. NULL expiry,
  precedence pin `pending+expired ⇒ state`, op-tuple exactness),
  `TestGrantDeterministicDB` (5× repeated decisions, same winner via
  audit grant ids, allow + deny legs).
- Verification: local suites green (DB legs SKIP honestly); Neon PENDING (R7 batch).
- Limitation: literal `expires_at = now()` equality is unobservable
  across the wire; both sides (past-denies/future-allows) are pinned
  and the `<=` predicate is review-visible in SQL.

### K2-H2 — ceremony binding (CLOSED, Neon PENDING)

- Root cause: activation checked `ceremony_ref` for non-empty shape
  only; any string activated any grant, replayable everywhere.
- Correction: privileged ledger + atomic verify-and-consume.
  `000053` creates `studio.grant_ceremonies` (id, tenant, grant,
  actor, purpose, fingerprint, approval_ref, consumed_at) with FORCE
  RLS, narrow `studio_lookup` policies, and two definers mirroring
  `000050`: owner-only `ceremony_register` (GRANT EXECUTE TO
  session_user) and app-executable `ceremony_consume` returning
  `ok:<fingerprint>` or a machine verdict
  (unknown/consumed/tenant/grant/purpose). `Activate` consumes in-tx,
  recomputes the SHA-256 binding fingerprint
  (`k2-ceremony-v1|grant-activate|tenant|grant`), constant-time
  compares, and rolls everything back on any failure. Purpose is
  caller-chosen at registration (ledger reusable); only
  `grant-activate` consumes. Registration-authority choice (definer +
  owner invocation) follows the `workload_binding_upsert` precedent;
  rationale recorded here per v3 R3.
- Files: `store/migrations/000053_ceremony_ledger.{up,down}.sql`
  (new), `grants/grant.go` (`RegisterCeremony`, `CeremonyError`,
  `Activate` rework), `grants/grant_test.go`, `dbenv/provision.go`
  (consume mirror), `store/privilege_parity_test.go` (consume +,
  register −, ledger table −−−−, no-PUBLIC now 16 fns).
- Tests: `TestGrantCeremonyValidationDBFree` (registration gates,
  green locally); `TestGrantCeremonyDB` (9 verdict shapes incl.
  tamper⇒rollback-atomicity proof); `TestGrantCeremonyTenantDB`
  (cross-tenant substitution); `TestGrantCeremonyPrivilegeDB`
  (app-role register/insert/update/delete/select all refused BY
  PRIVILEGE, owner path works); `TestGrantCeremonyRaceDB` (8-way
  cross-grant race, exactly one winner). All pre-existing `Activate`
  sites converted to registered ceremonies (incl. shared-ceremony
  concurrency race).
- Verification: DB-free green locally; Neon PENDING. STOP GATE never
  triggered — no Owner decision needed.
- Limitation: none open; re-review should confirm the threat model
  (owner-compromise out of scope, as K1).

### K2-M1 — error classification (CLOSED, Neon PENDING)

- Root cause: transition lookups mapped every DB error to
  `ErrNotFound`, hiding outages as "nothing to revoke".
- Correction: `notFoundOr` helper — only `pgx.ErrNoRows` ⇒
  `ErrNotFound`, all else propagates with cause. `Evaluate` keeps
  deny-on-error (explicitly excluded).
- Files: `grants/grant.go` (3 lookup sites + helper), `grants/grant_test.go`.
- Tests: `TestGrantErrorClassificationDBFree` (closed pool ⇒ NOT
  `ErrNotFound` with cause preserved on all four mutating paths;
  closed-pool `Evaluate` still denies) — green locally. Existing
  bogus-id triplet re-proves `ErrNotFound` on Neon.
- Verification: DB-free green; Neon PENDING (illegal-transitions +
  concurrency suites).

### K2-M2 — actor attribution (CLOSED, Neon PENDING)

- Root cause: `AuthorityID` hardcoded `local-operator`; `created_by`
  unvalidated free-form.
- Correction: `created_by` required + shape-validated; `Activate` /
  `Revoke` / `Settle` take an explicit validated `actor`; receipts
  record kind `asserted` (new `receipts.AuthorityAsserted`) — never
  authenticated, never invented; `grant.evaluated` is attributed to
  the engine (`system`/`studio-grants`). No trusted server identity
  contract exists to reuse (`approve/owner.go` is workspace-file
  based); the production adapter owning authenticated identity is a
  recorded binding K3 gate.
- Files: `grants/grant.go`, `receipts/receipts.go`, `grants/grant_test.go`
  (all call sites + 2 new tests).
- Tests: `TestGrantActorValidationDBFree` (empty/NUL gates, green
  locally); `TestGrantActorAuditDB` (per-operation distinctive actors,
  kind checks, zero `local-operator`, `created_by` persisted).
- Verification: DB-free green; Neon PENDING. Production code contains
  zero `local-operator` references (grep-verified; only test assertions remain).

### K2-M3 — audit UPDATE/DELETE (CLOSED via revocation, Neon PENDING)

- Root cause (pre-existing, not K2): app role held UPDATE/DELETE on
  `app.audit_events`, so K2's append-only emission could not imply
  store immutability.
- Impact analysis (evidence, not assumption): the ONLY production
  writer is the framework `audit.Service` (`Record`/`InsertTx` INSERT,
  `Query` SELECT — no Update/Delete methods exist); test seeds use
  the owner pool; test TRUNCATEs use the owner pool (TRUNCATE needs
  ownership regardless); the W1 reaper purges `orch_outbox` /
  `orch_dedup` only; repo-wide grep finds zero UPDATE/DELETE of
  `audit_events` in Go or SQL. Revocation breaks nothing.
- Correction: `000054` revokes UPDATE+DELETE FROM `studio_app` with
  an effective-privilege postcondition (S/I must hold, U/D must not);
  down migration intentionally non-operative (000051 precedent);
  dbenv mirror narrowed to SELECT+INSERT; parity split (S/I true,
  U/D false).
- Files: `store/migrations/000054_audit_append_only.{up,down}.sql`
  (new), `dbenv/provision.go`, `store/privilege_parity_test.go`.
- Tests: `TestPrivilegeParity` rows ARE the effective-privilege proof
  (no code-path test can prove a privilege).
- Verification: Neon PENDING (parity suite).

### K2-L1 — NULL expiry docs (CLOSED, no Neon needed)

- Documented `expires_at IS NULL` = never expires on `Grant.ExpiresAt`,
  `Request`, and (pre-existing) `Evaluate` comments. No behavior change.
  (000052 frozen, so no migration-text change; Go comments are the
  authoritative statement.)

### K2-L2 — API smoothing (CLOSED, Neon PENDING)

- (a) `Revoke`/`Settle` SELECT the full row and return complete
  authoritative structs (proves: `TestGrantLifecycleShapesDB`).
- (b) `Settle` on revoked is idempotent success: current row back, no
  version bump, no duplicate audit (proves: illegal-transitions tail —
  version pinned at 4, single `grant.settled` row).
- (c) `Activate` refuses already-expired grants with `ErrExpired` on
  DB time (same predicate as `Evaluate`), checked BEFORE ceremony
  verification so no ceremony is wasted (proves: expiry test with an
  UNREGISTERED ref ⇒ `ErrExpired`). Tests needing active-but-expired
  rows now activate-then-lapse via `expireGrant` (owner UPDATE, same
  idiom as broker/invite tests).
- Files: `grants/grant.go`, `grants/grant_test.go`.
- Verification: local green; Neon PENDING.

## C. Security and architecture confirmation

- No parallel grant model or alternate `Evaluate`: the H1 fix modified
  the single `decide` closure; `TestGrantEvaluationCanonical` green;
  tree-wide sweep finds zero `grants` imports outside `grants/`.
- No tenant-isolation or privilege regression: RLS untouched on
  `capability_grants`; new ledger is definer-only with narrower-than-
  workload posture; parity extended (never narrowed except the M3
  revoke, which is the fix); no-PUBLIC loop now covers 16 functions.
- Audit attribution and atomicity: per-operation asserted actors +
  system-attributed evaluations; emission still in-tx atomic;
  secret-substring audit retained and extended (actor fields carry
  identities only).
- Ceremony replay/substitution protection: single-use ledger,
  FOR UPDATE-serialized consume, exact (tenant, grant, purpose)
  binding, fingerprint tamper check with rollback; negative privilege
  tests prove forgery fails by privilege.
- No K3 production callers or scaffolding: re-swept at R7 — zero
  imports, zero references outside `grants/` + tests. `RegisterCeremony`
  is an owner-pool helper (test + future owner-terminal use), not a
  production admission path.
- No unauthorized live infrastructure action: zero Neon/credential
  operations from this session; migrations applied nowhere yet.

## D. Test evidence

Local (observed this session, all green):
- `gofmt -l` on grants/store/dbenv/receipts/cmd: clean.
- `go vet` on affected packages + `go build ./...`: clean.
- `go test ./grants/ ./dbenv/ ./receipts/ -count=1`: ok (DB legs SKIP honestly without Neon).
- DB-free grant tests (4/4 PASS): `TestGrantRejectsNulDBFree`,
  `TestGrantErrorClassificationDBFree`, `TestGrantActorValidationDBFree`,
  `TestGrantCeremonyValidationDBFree`.
- `TestGrantEvaluationCanonical`, `TestMigrationDigestMatchesDisk`,
  `TestMigrateDbenvSymbolRestriction`, `TestLocateStatement`,
  `TestDiagnoseMigrateErr`: PASS. (`TestMigrationFunctionOwnershipDiscipline`
  covers 000029/000031 only — passes vacuously w.r.t. 000053/000054;
  no static SQL checker exists for the new migrations; their proof is
  Neon application + postconditions.)
- Pre-existing, untouched, still failing: `TestNoProdDbenvImport`
  (prompt52 `cmd/studio/configcred.go` — other track, out of scope).

Neon (PENDING — owner-terminal batch per v3 R7; see §E):
- Affected scope (everything touching edited code paths): full
  `TestGrant*` set in `grants/` + `TestPrivilegeParity` in `store/`.
- New/affected names: MultiGrant, Deterministic, Ceremony,
  CeremonyTenant, CeremonyPrivilege, CeremonyRace, ActorAudit,
  LifecycleShapes, plus re-proof of Lifecycle, IllegalTransitions,
  Expiry, Concurrency, CrossTenant, Refused, AuditClean.
- Historical `k1-neon.log` / `k1-neon6.log` preserved untouched; new
  evidence must land in new files. No database verification is claimed
  until the owner's log lands.

## E. Remaining blockers

1. Owner-terminal Neon batch (owner action): run the §D scope via
   Taskfile-first `task dev:bind` + `task dev:test -- -run
   'TestGrant|TestPrivilegeParity' -count=1 -v` on disposable run DBs.
   Escalation record per v3 R7: the agent-side Taskfile path is
   established as unavailable — not by technical denial but by the
   standing credential boundary (agent never handles owner
   credentials; Neon/migration execution is owner-terminal by policy
   across all prior W1/W2/K1/K2 cycles). No manual SQL or
   hand-assembled commands are authorized; paste the resulting log
   back for reconciliation.
2. One bounded independent re-review (reviewer action): scope is this
   patch's corrected hunks + new tests + the §D Neon log. The
   implementer does not approve his own work.

Nothing else is open: all seven findings have code-complete,
locally-gated corrections with regression tests.

## F. Readiness recommendation

**Not ready for owner approval yet — ready for the bounded re-review
step only after the §E.1 Neon log lands green.** The code corrections
for all seven findings are complete and locally verified, but H1/H2/
M3/M2/L2 all rest on database behavior (new SQL, new migrations, new
privileges) that only Neon execution can prove. If the Neon batch is
fully green, the patch is ready for one bounded independent re-review;
if any test fails, remediate with regression tests and re-run the
affected scope. Owner approval is NOT declared here.

## G. k2-neon cycle addendum (post-§E.1 batch)

- The §E.1 batch ran as `plans/k2-neon.log`: v53 postcondition fired
  (`PUBLIC EXECUTE on ceremony_register`), dirtying the run DB —
  every DB test failed without reaching remediation code. DB-free
  tests and the canonical guard stayed green.
- Root cause: 000053's register REVOKE ran as the bare migrator after
  ALTER OWNER (silently ineffective — 000027 Card 001 mechanism). The
  shape was copied from 000050's `binding_upsert` block, which only
  looked proven: 000051 line 35 had silently repaired it under
  SET ROLE. Remediation plan: `plans/k2-neon-remediation-plan-v2.md`
  (APPROVED, GO issued).
- Fix applied (this cycle, uncommitted): 000053 register REVOKE
  wrapped in `SET ROLE studio_lookup` (session_user grant stays
  outside, per 000051); new `TestMigrationFunctionOwnerACLDiscipline`
  enforces the owner-execution invariant across all up-migrations
  with 11 evidenced grandfather entries (repairs in 000027/000031/
  000051, each re-proved every run) plus a pinned pre-fix fixture
  proving detection. 000053 never applied anywhere durable, so the
  edit carries no history risk.
- Local gates green: gofmt/vet/build clean; new guard + existing diag
  tests + canonical guard PASS; grants suite ok (DB legs SKIP).
- Next: owner-terminal Neon re-run of the §D scope into a NEW log
  file (`k2-neon.log` preserved as history). Re-review remains gated
  on a green batch.

## H. k2-neon2 cycle addendum

- The re-run batch ran as `plans/k2-neon2.log`: v53 postcondition now
  satisfied (PUBLIC gone), but migration died on the next statement —
  `permission denied for function ceremony_register (42501)`. The
  dynamic `GRANT ... TO session_user` ran as the bare migrator
  outside SET ROLE. Remediation plan:
  `plans/k2-neon2-remediation-plan-v1.md` (APPROVED, GO issued).
- Correction notes: v2 §3's "GRANT stays OUTSIDE" note was backwards
  (000051 runs its dynamic grant INSIDE the role block — SET ROLE
  doesn't change session_user, so inside executes as owner while
  still targeting the migrator). Complete rule, now triply proven:
  every function ACL on a transferred function executes as the
  owner; bare REVOKE fails silently, bare GRANT fails loudly once
  PUBLIC is gone.
- Fix applied (this cycle, uncommitted): 000053 DO-grant moved inside
  the SET ROLE block (exact 000051 shape) + postcondition line
  proving the migrating owner holds register EXECUTE; guard extended
  to dynamic owner-grants with kind-aware ("direct"/"dynamic")
  violations, a 2-violation fixture proof, and 13 evidenced
  grandfather entries (000002's dynamic grant surfaced by the
  extended scan, repaired by 000027 line 28). Repair re-proof is
  kind-aware (REVOKE for direct, exact owner-targeted GRANT for
  dynamic). Offset safety of the scanner proven (index-preserving
  blanking; zero length-shifting Unicode in-tree).
- Local gates green: gofmt/vet/build (whole repo) clean; extended
  guard + diag tests + canonical guard PASS; grants/dbenv/receipts
  suites ok. Other-track `server/`/`e2e/` cleanup continued around
  this cycle — untouched per standing orders; K2 files intact.
- Next: owner-terminal Neon re-run into `plans/k2-neon3.log`
  (versioned-log principle; k2-neon.log/k2-neon2.log preserved).

## I. k2-neon3 closing addendum (batch GREEN)

- `plans/k2-neon3.log`: ZERO failures. v53+v54 `mark_clean`;
  `TestPrivilegeParity` PASS (425s, incl. ledger + audit rows and
  the 16-function no-PUBLIC loop); all 15 grants DB tests PASS
  (Lifecycle, IllegalTransitions, Expiry, Concurrency, CrossTenant,
  Refused, MultiGrant, Deterministic, LifecycleShapes, ActorAudit,
  Ceremony, CeremonyTenant, CeremonyPrivilege, CeremonyRace,
  AuditClean); all 4 DB-free tests PASS; canonical guard PASS.
- Per §F: the corrected K2 patch is now READY for one bounded
  independent re-review (scope: corrected hunks + new tests +
  k2-neon3.log). Owner approval remains NOT declared here — it is
  the re-reviewer's and Owner's decision.
