# K2 Neon2 Remediation Plan v1 (k2-neon2.log)

Plan-only deliverable. No code, migration, test-execution, Neon,
credential, commit, or push authorization is granted by this file.

Target evidence: `plans/k2-neon2.log` (re-run batch).
Supersedes on one point: `plans/k2-neon-remediation-plan-v2.md` §3
(the SET ROLE fix direction was right; its DO-grant placement note
was backwards — corrected in §3 below). All other v2 boundaries
preserved.

## 1. Log verdict

One root failure, total cascade (same shape as k2-neon.log, new error):

- First DB test in each package: `Migrate: ... version 53 ...
  ERROR: permission denied for function ceremony_register
  (SQLSTATE 42501)`; all later tests report dirty v53.
- Green and unaffected: canonical guard, both pre-existing
  `TestGrant*` namesakes (testdb/orch), all 4 DB-free grant tests.
- Progress vs k2-neon.log: the v53 postcondition no longer fires —
  PUBLIC EXECUTE is gone, so the SET ROLE REVOKE fix worked. The
  failure moved to the next statement in the block.

Score: migration still blocked at v53; still zero signal on H1–L2
remediation correctness.

## 2. Root cause (evidenced)

The `DO format('GRANT EXECUTE ... TO session_user')` block runs as
the bare migrator (outside SET ROLE). On a `studio_lookup`-owned
function, a non-owner GRANT fails loudly with 42501 now that PUBLIC
no longer masks it.

Why this wasn't caught by precedent reading: 000050's identical
outside-placement applied clean — but only because its bare REVOKE
had silently failed, leaving PUBLIC EXECUTE in place to mask the
equally ineffective GRANT. 000051 then repaired BOTH halves by
re-running them inside SET ROLE (REVOKEs lines 30–35, static GRANTs
36–39, dynamic GRANT lines 42–44 — all inside the line-29/line-74
role block). My v2 §3 note ("session_user GRANT stays OUTSIDE ...
would mis-grant") inverted the precedent: 000051's own comment says
SET ROLE does not change session_user, which is exactly why INSIDE
is correct — the grant executes AS the owner while still TARGETING
the migrator.

Complete empirical rule (now triply proven across 000027 / 000031 /
000051 / k2-neon / k2-neon2): EVERY function-ACL statement — REVOKE
and GRANT, static and dynamic — on a transferred function must
execute inside `SET ROLE <owner>`. Bare REVOKE fails silently;
bare GRANT fails loudly (42501) once PUBLIC is gone.

## 3. Correction (single block, 000053 only)

Reorder the register ACL block to the exact 000051 shape:

```sql
ALTER FUNCTION studio.ceremony_register(...) OWNER TO studio_lookup;
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_register(...) FROM PUBLIC;
-- Dynamic grant INSIDE the role block (000051 lines 40–44): executes
-- as the owner (effective), targets session_user (still the migrator).
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ON FUNCTION studio.ceremony_register(...) TO %I', session_user);
END $$;
RESET ROLE;
```

Plus one postcondition addition in the same file (000027 spirit:
a fix asserts itself): verify the migrating owner actually holds
register EXECUTE — `has_function_privilege(session_user,
'studio.ceremony_register(...)', 'EXECUTE')` must be true
(postcondition runs as migrator, so `session_user` is correct
there). Without this, a silently ineffective GRANT would surface
only later as a 42501 inside `RegisterCeremony` tests.

No change to the function bodies, ledger schema, consume block,
existing postcondition checks, down migration, Go code, mirror, or
parity rows. 000053 still never applied anywhere durable (dirty run
DBs only; persistent branch at v44) — edit-authorized under the
standing 000051 dispensation.

## 4. Guard extension (same test, closed hole)

`TestMigrationFunctionOwnerACLDiscipline` explicitly excluded DO
bodies ("dynamic session_user grants are a separate, proven
mechanism") — and the dynamic grant is exactly what broke. Extend
the SAME test (no new file, no scope creep):

- Scan DO-block bodies for the dynamic pattern
  `GRANT ... ON FUNCTION <fn> ... TO %I', session_user`
  (the `EXECUTE format(...)` idiom).
- Apply the identical invariant: if `<fn>` was transferred earlier
  in the file, the DO block must sit inside the matching
  `SET ROLE <owner>` span.
- Extend the pinned pre-fix fixture with the misplaced DO block and
  assert the guard flags BOTH the bare REVOKE and the misplaced
  dynamic GRANT; assert the corrected (000051-shaped) block passes.
- Re-run the full-tree scan: the 11 historical grandfather entries
  must still be exactly complete (000050's dynamic grant sits
  outside SET ROLE — it must now ALSO flag as a 12th pair
  grandfathered to 000051 lines 42–44, which the repair re-proof
  step verifies the same way as the other ten).

## 5. Verification

1. Local: `gofmt`, `go vet` (store), `go build ./...`, the extended
   guard (must PASS), existing diag tests, canonical guard, grants
   suite (DB legs SKIP).
2. Owner-terminal Neon, affected-tests-only, NEW versioned log per
   the standing evidence principle (`k2-neon.log`, `k2-neon2.log`
   preserved as history):
   `task dev:bind`
   `task dev:test -- -run 'TestGrant|TestPrivilegeParity' -count=1 -v 2>&1 | tee plans/k2-neon3.log`
3. Reconcile: v53+v54 apply clean (v54 leg conditional per v2 §5);
   parity green (ledger + audit rows, 16-fn loop); all grant DB
   tests green — the first true signal on the H1–L2 corrections.

## 6. Boundaries

- Exactly two changes authorized: (a) the §3 000053 register-block
  reorder + owner-EXECUTE postcondition line; (b) the §4 guard
  extension in `store/migrate_diag_test.go`. No other migration
  edits, no other Go/test changes — a second distinct failure means
  stop-and-report.
- No commits, pushes, persistent-branch migration, production work,
  or K3. Standing principles apply (Taskfile-first with versioned
  `tee` logs, SKIP≠PASS, stop on unexpected deltas).
