# K2 Re-review: Remediation Verification — Final Report

Independent re-review per `plans/prompt_k2_rereview.md`. Read-only;
no code executed beyond static inspection (no tests run, no Neon
touched, per brief). This verdict is not owner authorization to
commit, merge, deploy, or start K3.

## 1. Baseline and scope verification

- Branch `main`, HEAD `7136424eaf3833031a014709e8226cd759b36af2` —
  matches the stated baseline exactly.
- Tracked diff is exactly the 6 stated files with the stated hunk
  sizes (`dev.go` +1, `provision.go` +11/−3, `receipts.go` +12,
  `migrate_diag_test.go` +294, `privilege_parity_test.go` +25/−1,
  `provision_guard_test.go` +33). No other tracked file differs.
- Untracked K2 set: `grants/grant.go` (552 lines),
  `grants/grant_test.go` (1226 lines),
  `store/migrations/000053_ceremony_ledger.{up,down}.sql`,
  `store/migrations/000054_audit_append_only.{up,down}.sql`,
  plus evidence logs and review-track plans.
- `000052_capability_grants` content re-read in full; matches the
  K2-round record on every marker (table shape, CHECK set, RLS
  FORCE, app grants minus DELETE, definer with search_path, SET
  ROLE block, both postconditions). Caveat: the file is untracked
  so no byte-continuity proof exists; a recorded hash (s0-manifest
  treatment) is recommended for future gates.
- **Drift: none.** No unexplained change; the brief's inventory is
  complete and accurate. (One brief erratum: the no-PUBLIC loop
  holds 16 functions, not 14 — both ceremony functions included;
  code correct.)

## 2. Finding re-verdicts (all CLOSED)

**K2-H1 CLOSED.** The `ORDER BY (active AND unexpired) DESC,
(active) DESC, updated_at DESC, id ASC` is a true total order
(PK tail under fixed tenant — no flap possible). The 12-case
matrix pins existential allow plus the pending+expired⇒state
taxonomy and op-tuple exactness; `TestGrantDeterministicDB`
pins identical-timestamp stability via independently read audit
grant ids (not code paths). Pressure points: representative
identity observable ✓; taxonomy ✓; ties total ✓.

**K2-H2 CLOSED.** Ledger + single-use consume verified line by
line: `SELECT FOR UPDATE` + conditional `UPDATE` serializes
races correctly under READ COMMITTED (loser re-reads consumed
state); all six verdicts exact with tenant/grant/purpose
equality; tamper ⇒ full-tx rollback (test asserts ceremony
unconsumed AND grant pending); purpose gate exact-matches
`grant-activate` (read-only refused); registration is
owner-EXECUTE-only with PUBLIC revoked (privilege test asserts
all four denials + owner success); 8-way cross-grant race yields
exactly one winner. Fingerprint recompute is honest
defense-in-depth (SQL equality does the binding; constant-time
compare harmless). Lock ordering (ceremony→grant, single-row
elsewhere) is deadlock-free by inspection.

**K2-M1 CLOSED.** All mutating SELECTs discriminate
`ErrNoRows` vs operational failure; closed-pool test pins
NOT-ErrNotFound + preserved cause on all four paths; Evaluate
still fails closed (deny-on-error preserved by explicit design
comment; oracle errors propagate raw and distinguishable).

**K2-M2 CLOSED.** Actor gates fail fast on all four entries
(nil-pool proof); audit honesty verified (asserted/system kinds,
zero local-operator by query); created_by persisted and
non-empty enforced.

**K2-M3 CLOSED.** 000054 revokes app UPDATE/DELETE with
effective-privilege postconditions both directions; impact
analysis independently redone and confirmed (framework service
has only Record/InsertTx/Query — verified in module cache;
zero UPDATE/DELETE of audit_events in Go/SQL; every TRUNCATE
runs on owner pools — `RunDSN` returns maintainer credentials;
reaper touches orch tables only).

**K2-L1 CLOSED.** NULL-means-never-expires documented in code
and covered by matrix cases.

**K2-L2 CLOSED.** Revoke/Settle return full structs (test-
pinned field by field); expired activation refused on DB time
before ceremony verification (test uses an unregistered ref,
proving gate order).

## 3. Migration, privilege, and evidence verification

- Exactly two migrations added (000053 ceremony ledger, 000054
  audit append-only); 000052 untouched; downs safe (053 removes
  capability without granting; 054 intentionally non-operative
  with rationale — both correct, neither restores insecure access).
- RLS FORCE present on the ledger; definer runs as NOBYPASSRLS
  lookup with narrow TO-lookup policies; app has zero table
  privileges (parity-pinned) and only `ceremony_consume` EXECUTE.
- SET ROLE discipline: every function-ACL statement on a
  transferred function executes as its owner (000053 register
  block matches the 000051 shape, dynamic grant resolves
  session_user correctly post-RESET).
- Grandfather entries (13): structure verified (stale-entry
  failure, repair re-proof requiring in-role REVOKE/owner-
  targeted GRANT); sampled repairs confirmed live
  (000027 operator_upsert, 000051 dynamic binding_upsert,
  000031 invitation_accept); pre-existing repairs (000002,
  000009, 000029, 000047, 000050 remainder) accepted on the
  test's mechanical re-proof, which itself was verified.
  The out-of-scope carve-out (cross-file ownership, e.g.
  000026) was checked: that instance is an in-role statement
  misdescribed by a comment, not a live hole.
- k2-neon3.log: 23 PASS / 0 FAIL, including every new
  regression test and both DB-free suites; v53+v54 mark_clean
  present twice (store + grants run DBs). k2-neon.log and
  k2-neon2.log root causes match the report verbatim
  (PUBLIC-EXECUTE postcondition; 42501 misplaced dynamic
  grant). k1 logs unchanged since the K2 round (historical).
- NoProdDbenvImport: offender (`configcred.go` → dbenv) and
  test both untouched since the K2 round → failure
  necessarily identical; still pre-existing and unrelated.
- dbenv mirror, receipts keys, parity rows: exact vs live
  grants, verified hunk by hunk. K3 boundary holds: zero
  production references to `grants.Store` (repo-wide sweep).

## 4. Residual observations (non-blocking, no new findings)

1. `subjectOverlaps` has no LIMIT — correct for existential
   semantics (a limit could hide an authorizing row), at
   unbounded-read cost on pathological multi-grant data.
2. Boundary `<=` (expired-at-instant) unpinned by test;
   unobservable in practice.
3. Activate-bogus-with-valid-ceremony rollback relies on the
   same single-tx mechanism the tamper test proves; a direct
   test would pin it.
4. Canonicality test detects table-touching duplicates, not
   decision-override wrappers around `Evaluate` — accurately
   scoped in its comment; review discipline covers the rest.
5. `approval_ref` length-bounded in Go only (DB unbounded);
   trusted-role caveat, consistent with `created_by`.
6. K3 handoffs (unchanged): emitter attachment mandatory in
   production admission paths; caller-supplied tenant must be
   authenticated; `AuthorityAsserted` must graduate to
   authenticated identity per the binding gate comment.

## 5. Verdict

**APPROVED — K2 is ready for Owner approval.** All seven
remediation items verified closed in code, covered by green
Neon evidence (23/23 in k2-neon3.log), with no new findings
and no scope drift. The remaining items above are observations
only. No K3 authorization follows from this review.
