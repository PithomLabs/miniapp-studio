# Technical Writeup 8 — K1 Privilege Remediation Arc (neon1 → neon5)

Scope: the K1 workload-identity verification arc, from the first red
Neon batch through all-green. Each item: symptom with log evidence,
root cause at the mechanism level, fix with file pointers, and what
now prevents recurrence. No code was changed to produce this file.

## Dramatis personae (roles)

- `neondb_owner` — migrates, owns migrator-created objects.
- `studio_lookup` (NOLOGIN, non-superuser) — owns all SECURITY
  DEFINER identity functions; executes their bodies.
- `studio_app` — runtime role; least privilege + parity mirror.
- `PUBLIC` — implicit grantee on every fresh function until revoked.

## Problem 1 — Missing table verbs for the definer body (k1-neon1, 4 fails)

**Symptom:** all four seeding tests failed identically —
`UpsertWorkloadBinding: ERROR: permission denied for table
workload_bindings (42501)` (`k1-neon1.log`, one per test).

**Root cause:** 000050 granted `studio_lookup` only `SELECT` on
`workload_bindings`, but `workload_binding_upsert` executes
`INSERT...ON CONFLICT DO UPDATE`. The function runs as its owner
(`studio_lookup`, SECURITY DEFINER), so *its* table verbs govern —
and they were incomplete. Straightforward transcription miss
against the 000002 sessions precedent (which pairs each definer
body with exact verbs).

**Fix:** `GRANT INSERT, UPDATE ON studio.workload_bindings TO
studio_lookup` in 000051 (as the migrator-table-owner, outside
any SET ROLE block). Verified by the four seeds going green.

**Prevention:** none needed beyond the parity table rows (which
pin the *app* side); owner-side definer-body verbs remain a
review checklist item for every new definer function.

## Problem 2 — Silently ineffective function ACLs (k1-neon1, parity)

**Symptom:** `TestPrivilegeParity` failed only on
`workload_binding_upsert EXECUTE (live=true test=true, want
false)`; the ACL dump showed `{=X/studio_lookup,...}` (PUBLIC
retained) plus missing direct grants on all four workload
functions — and, previously unnoticed, the identical disease on
W2's `slack_binding_for_actor`.

**Root cause:** my 000047/000050 ran function-REVOKE/GRANT
statements as the migrating owner, which holds them only via
`INHERIT FALSE` membership in `studio_lookup`. Per the Card 001
mechanism already documented in `000027_function_acl_repair`
(lines 3–13): ownership checks *pass* via membership, but the
writes take *no effect* — clean migrations, zero errors. I had
transcribed 000002's statements without 000027's execution
context (`SET ROLE studio_lookup`). The parity rows passed
vacuously because `has_*_privilege` answers true through PUBLIC
inheritance.

**Fix:** 000051 re-issues all affected REVOKE/GRANT statements
under `SET ROLE studio_lookup`, with a postcondition that fails
the migration loudly on any PUBLIC remainder; parity gained an
explicit no-PUBLIC-EXECUTE loop over all 13 studio functions so
vacuous passes are now impossible.

**Prevention:** the standing invariant is now recorded in two
places (000027's header, K0 record §7): function-ACL statements
execute ONLY as the function owner. The parity no-PUBLIC loop
enforces it mechanically going forward.

## Problem 3 — Postcondition firing on `automations_freeze` (k1-neon2, 10 fails)

**Symptom:** 000051's own postcondition raised, leaving v51 dirty;
all 10 reds in k1-neon2 were that single failure plus dirty-
cascade (`Dirty database version 51`) across fresh run DBs.

**Root cause:** `automations_freeze()` (000034) was never
ownership-transferred, so it is still owned by `neondb_owner` —
unlike its sibling trigger, transferred to `studio_lookup` by
000031. My 000051 ran its REVOKE inside the SET ROLE block,
repeating the Card 001 disease in mirror image (lookup member
operating on an owner-owned object: permitted, ineffective).
Diagnosis took one iteration *only* because the enriched
postcondition named the offender, its raw ACL, and both role
identities — the original 000027 message would have left a
13-function blind search.

**Fix:** the `automations_freeze` REVOKE moved outside SET ROLE
(running as the migrating owner = object owner), everything else
byte-identical; postcondition kept at full 13-function coverage.
Justification for editing 000051 (never successfully applied
anywhere, persistent branch untouched at v44, run DBs rebuild;
a 000052 cannot run behind a dirty v51) is recorded in the
remediation plan, not repeated here.

**Prevention:** refined invariant — ACL statements execute as
the *object owner*, whichever role that is (SET ROLE when owner
and migrator differ, direct when identical). The naming
postcondition is now the house pattern for ACL repairs.

## Problem 4 — Tenant-unscoped audit writes (k1-neon4, 1 fail)

**Symptom:** `TestWorkloadRoundTripDB` failed with `new row
violates row-level security policy for table "audit_events"` —
the receipt emission inside `IssueWorkload`.

**Root cause:** my `workloadTx` helper duplicated `InTenantTx`
minus tenant scoping, so the audit insert ran with
`app.tenant_id` unset. The `broker` precedent (`store.InTenantTx`
around state+audit) sat one package away the whole time; I
reinvented instead of reusing. The other four workload tests
passed only because they attach no emitter — the audit path was
the tripwire, working as designed.

**Fix:** deleted `workloadTx`; `IssueWorkload` uses `InTenantTx`
(it has the tenant), `RevokeWorkload` resolves the tenant via
the definer lookup first (unknown tokens still succeed
silently), then scopes. `TestWorkloadRoundTripDB` is the
regression test. No migration changes.

## Verification close-out (k1-neon5)

All five workload tests + CLI usage test PASS; combined with
neon4: parity (incl. no-PUBLIC loop), both trigger safety nets
(invite reactivation ×3, automation immutability), and the ACL
dump verified clean across all 13 functions. Pre-existing
`TestNoProdDbenvImport` remains the only tree-wide red,
identical on pristine HEAD, untouched by this arc.

## Lessons worth keeping

1. **Ownership is per-object, not per-file.** A migration file
   routinely touches objects owned by different roles; each ACL
   statement must execute as *its* object's owner. Review
   migrations statement-by-statement against ownership, never
   file-by-file.
2. **Postconditions must name names.** A boolean "something is
   wrong" cost a full extra Neon cycle to decode the first time;
   the enriched version diagnosed in one iteration. Offender +
   raw ACL + both role identities, always.
3. **Silent-success tooling needs adversarial tests.** Both the
   parity suite (vacuous PUBLIC passes) and the migrate path
   (clean mark on ineffective statements) reported success
   while the invariant was violated. The no-PUBLIC loop and the
   naming postcondition close exactly those gaps.
4. **Reuse beats reinvention at boundaries.** Two of four
   problems (table verbs aside) were failures to reuse an
   adjacent precedent (`SET ROLE` execution context,
   `InTenantTx`). At security boundaries, the second
   implementation of a pattern is where the bug lives.
