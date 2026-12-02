# K1-neon1 Remediation Plan v1 — Privilege Failures, Root Causes Only

Planning task (no code changed by this document). Trigger: 6 reds in
`plans/k1-neon1.log` — `TestPrivilegeParity` + 4 workload tests fail;
`TestWorkloadDefinerOnlyDB` passes. No band-aids authorized herein.

## 1. Evidence (read, not assumed)

- Parity dump (`k1-neon1.log:190-211`) is the decisive artifact:
  - `operator_upsert` (000002): `{studio_lookup,neondb_owner}` —
    PUBLIC revoked, session_user granted. Correct.
  - `workload_binding_upsert` (000050): `{PUBLIC,studio_lookup}` —
    PUBLIC retained, session_user grant missing. Broken.
  - All three workload runtime fns: PUBLIC retained, `studio_app`
    grant missing (test role present only via the dbenv mirror).
  - `slack_binding_for_actor` (000047, W2): SAME disease —
    PUBLIC retained, `studio_app` missing.
  - Migrations ran clean (v1→v50, `mark_clean`, zero logged
    errors) on a FRESH run DB — no baseline/template skew.
- Workload seeds fail `42501 permission denied FOR TABLE
  workload_bindings` — i.e. execution REACHES the definer body
  (via the PUBLIC EXECUTE backdoor) and dies on the missing table
  grant for `studio_lookup`.

## 2. Root cause #2 (PINNED): missing table grants in 000050

`workload_binding_upsert` does `INSERT...ON CONFLICT DO UPDATE`,
but 000050 grants `studio_lookup` only `SELECT` on
`workload_bindings`. The 000002 precedent pairs each definer body
with exact table verbs; transcription dropped `INSERT, UPDATE`.
Fix is a grant delta, nothing else. (The 42501 naming the TABLE
rather than the function is consistent: PUBLIC EXECUTE admits the
call, the table check refuses it.)

## 3. Root cause #1 (NARROWED, not yet pinned): function ACL
## statements ineffective on 000047 + 000050

Established: `REVOKE ALL ... FROM PUBLIC`, direct `GRANT EXECUTE`,
and the `DO`-block session_user grant in 000047/000050 had no
effect, while textually-identical statements in 000002 hold — same
fresh DB, same migrate call, zero logged errors. Ruled OUT: stale
builds (tables exist), branched baselines (v1→v50 live), PUBLIC
grant elsewhere, signature mismatch, search_path, superuser
asymmetry (would affect 000002 equally).

Ranked hypotheses, each with a discriminating check (investigate
BEFORE writing any repair — a repair authored blind is itself a
band-aid):

- **H1 — migrate-adapter statement handling.** The bounded
  `migratedb` adapter may split, filter, or error-swallow
  `REVOKE`/`GRANT ... ON FUNCTION`/`DO` shapes. Read: adapter
  statement execution + error policy. Discriminator: adapter code
  path for these shapes; confirm whether any error can pass
  silently to `mark_clean`.
- **H2 — role/ownership semantics.** `REVOKE`/`GRANT` after `ALTER
  OWNER TO studio_lookup`, executed as non-superuser owner, may
  fail (grantor/ownership rules) with the failure swallowed per
  H1. Discriminator: H1's error-policy finding + a scratch
  function migrated through the same adapter asserting each ACL
  transition step-by-step.
- **H3 — session-state accumulation.** A leaked `SET ROLE` (or
  equivalent) from an earlier migration changes the effective
  role by v47+. Discriminator: log `session_user`/`current_user`
  at 000002 vs 000050 execution (temporary instrumented run, or
  code read if the adapter pins roles per file).

Whichever hypothesis wins, the fix follows the evidence (adapter
fix, statement reorder/restructure, or role handling) — never a
compensating hack elsewhere.

## 4. Security note (drives sequencing, not panic)

On run DBs only (persistent branch is v44, pre-W2): PUBLIC holds
EXECUTE on the slack resolver + all four workload functions.
Impact if this shape ever reached a real branch: binding
enumeration aid (slack) and, worse, PUBLIC workload-identity
issuance for any provisioned binding (privilege escalation).
Mitigations already true: run DBs are disposable; nothing
persistent is affected. Requirements flowing from this:
(a) the repair MUST be verified by ACL inspection, not just
green tests (parity passed vacuously on these functions via
PUBLIC — see §6); (b) no workaround that normalizes PUBLIC
EXECUTE anywhere.

## 5. Remediation sequence (ordered, gated)

1. **Investigate H1–H3** (read-only: adapter, DSN/session
   handling; one scratch-function experiment at most, run-DB
   only). Stop rule: do not proceed until the 000002-vs-000047
   asymmetry is explained in writing.
2. **Fix the mechanism** found in (1) if it is shared tooling
   (adapter/role handling) — with its own regression proof —
   else proceed.
3. **Forward repair in migration 000051** (never edit 000047/
   000050 — applied-run history stays immutable): re-issue the
   ineffective REVOKEs/GRANTs for 000047 + 000050 function sets,
   add the missing `INSERT, UPDATE ON workload_bindings TO
   studio_lookup`, plus down migration. Rationale for forward-
   only: it proves the repair path through the same adapter
   that must execute it; if H1 implicated the adapter, this
   step re-verifies the fix rather than assuming it.
4. **Harden parity**: add explicit no-PUBLIC-EXECUTE assertions
   for all `studio_*` lookup/issue/revoke/upsert functions so a
   future PUBLIC regression fails loudly instead of passing
   vacuously.
5. **Re-run**: `TestWorkload*` + `TestPrivilegeParity` (affected
   scope) owner-terminal → `plans/k1-neon2.log`. Exit: 6/6
   green with the ACL dump re-inspected by a human (not just
   PASS lines).

## 6. Explicitly forbidden band-aids

- Re-issuing grants from Go code, tests, or Taskfiles (grants
  live in migrations, verified by parity, nowhere else).
- Weakening the parity test (dropping rows, narrowing to
  upsert-only, or accepting PUBLIC-mediated passes).
- Relying on PUBLIC EXECUTE as the access path for any caller.
- Editing 000047/000050 in place.
- Marking K1 green on re-run PASS lines alone — the ACL dump
  must show `{owner + grantee, no PUBLIC}` for every new
  function, matching the 000002 shape.

## 7. Investigation record (executed 2026-12-02, read-only + log evidence)

**Winner: H2 (role semantics), with the twist documented in-repo.**
`000027_function_acl_repair.up.sql` lines 3–13 record the proven
2026-11-27 root cause: ACL statements on `studio_lookup`-owned
functions are *permitted but ineffective* when executed by the
migrating owner as a mere member (`INHERIT FALSE`) — clean
migrations, zero errors, PUBLIC retained, direct grants vanished.
My 000047/000050 repeated the exact pre-000027 mistake (no
`SET ROLE studio_lookup` around function ACLs). Discriminating
evidence: (a) the k1-neon1 ACL dump shows `{=X/studio_lookup}`
(PUBLIC) + missing direct grants on exactly the 5 agent-authored
functions, while 000002/000029/000031 functions repaired/authored
under `SET ROLE` show correct ACLs; (b) table grants in 000045/
000046 hold, because the migrator owns those tables (ownership is
what makes direct ACL statements effective); (c) fresh-DB full
v1→v50 application rules out baselines/staleness.

**H1 (adapter) EXONERATED:** `migratedb/ops.go:Run` ships the file
untouched for server-side execution with no filtering and no
error swallowing (`mark_clean` only on success). No adapter fix
needed; step 3 of §5 is N/A by evidence, not by assumption.
**H3 (session-state leak) not needed:** H2 fully explains the
asymmetry, including why 000002 holds (repaired under SET ROLE
by 000027) while 000047/000050 don't.

Standing invariant (now understood, to be honored forever):
function-ACL statements execute ONLY as the function owner
(`SET ROLE studio_lookup` ... `RESET ROLE`); table ACLs stay with
the migrator-table-owner outside the SET ROLE block (000031
pattern). My original error was transcribing 000002's statements
without 000027's execution context.

## 8. k1-neon2 findings: 000051 postcondition fires (2026-12-02)

All 10 reds collapse to ONE failure: 000051's own postcondition
(`PUBLIC EXECUTE remains`) raises, leaving v51 dirty; the other 9
are dirty-cascade (`Dirty database version 51`) across fresh run
DBs. Established by elimination:

- The file RAN (sha matches; error is its own RAISE, so every
  prior statement — SET ROLE, 7 REVOKEs, GRANTs — executed without
  error; simple protocol skips everything after the first error).
- Enumeration is complete: 13 studio functions, no overloads,
  no aggregates, no dynamic creation, case-insensitive grep.
- The 6 non-remediated functions were PUBLIC-free in the k1-neon1
  dump; the 7 remediated ones are revoked by the file itself.
- Therefore the postcondition observes something my static
  analysis cannot see — and it names NOTHING (copied 000027's
  message verbatim). That information gap IS the next defect.

Two surviving hypotheses, both cheaply decidable: (H-A) an
offender outside the enumerated 13 (proves my enumeration
method wrong — decide by naming names); (H-B) one of my 7
REVOKEs silently ineffective despite running clean (decide the
same way). SET ROLE failure is RULED OUT (it would abort before
the postcondition).

Remediation (ordered):
1. Edit 000051's postcondition ONLY (justified: the migration
   has never succeeded anywhere — every application errors, the
   persistent branch is untouched at v44, run DBs rebuild — so
   no applied history exists to preserve; a 000052 cannot run
   behind a dirty v51, making edit the only coherent option):
   (a) report the offending function name(s) + raw ACL in the
   RAISE message; (b) include `current_user`/`session_user` to
   prove SET ROLE state at check time.
2. Re-run a single DB test (any package — full migration cost
   dominates equally) to read ground truth from the error.
3. Write the real fix from evidence (targeted REVOKE of the
   named offender, or role-handling correction), keeping the
   naming postcondition permanently.
4. Re-run the affected scope (workload + parity + trigger
   safety-net); acceptance per §8 (previous numbering) stands,
   plus: postcondition failures must always name offenders.

Explicitly NOT authorized by this appendage: weakening the
postcondition, narrowing it to named functions to force green,
or editing 000047/000050.

## 9. Acceptance for this remediation

- H1–H3 resolved in writing with the discriminating evidence.
- 000051 (+ down) applied clean; ACL dump shows intended state
  on all 5 functions (1 slack resolver + 4 workload), no PUBLIC.
- Parity + 5 workload tests green on Neon; definer-only test
  still green (no over-grant).
- No other test, file, or track touched (verify via diff).
