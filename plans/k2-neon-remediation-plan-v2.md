# K2 Neon Remediation Plan v2 (k2-neon.log)

Plan-only deliverable. No code, migration, test-execution, Neon,
credential, commit, or push authorization is granted by this file.

Supersedes: `plans/k2-neon-remediation-plan-v1.md` (v1, preserved
unchanged). Amendments in v2: (1) §4 guard enforces the actual
object-owner execution invariant instead of a blanket SET ROLE rule;
(2) §4 accounts for the known 000050 defect with an explicit,
justified grandfather entry — no silent exemption; (3) §4/§6
reconciled to authorize exactly two changes, and the 000054
verification leg conditioned on M3 having produced that migration.
All other boundaries preserved.

Target evidence: `plans/k2-neon.log` (19:54 batch).
Prior frozen plan: `plans/prompt61.1_plan_v3.md` (unchanged; this plan
covers only the new log's failures).

## 1. Log verdict

One root failure, total cascade:

- `TestPrivilegeParity`: FAIL — `Migrate: ... version 53 ... ERROR:
  postcondition failed: PUBLIC EXECUTE on ceremony_register`.
- Every `grants` DB test: FAIL — same v53 dirty-database cascade
  (first test reports the postcondition; the rest report dirty v53).
- Green and unaffected: `TestGrantEvaluationCanonical`,
  `TestGrantRefusesNonRunDB` (testdb, pre-existing),
  `TestGrantCoverage` (orch, pre-existing), all 4 DB-free grant tests.
- `TestPrivilegeParity` and grant suites prove nothing beyond the
  migration failure; no test reached the H1–L2 corrections.

Score: migration blocked at v53; zero signal on remediation
correctness. The postcondition worked as designed (loud failure at
migrate time, not silent privilege hole).

## 2. Root cause (evidenced, not inferred)

`000053_ceremony_ledger.up.sql` runs the `ceremony_register` ACL block
as the migrator without `SET ROLE`:

```sql
ALTER FUNCTION studio.ceremony_register(...) OWNER TO studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_register(...) FROM PUBLIC;  -- ineffective
```

After `ALTER OWNER`, a bare-migrator `REVOKE` does not remove the
default PUBLIC EXECUTE (k1-neon1 mechanism, re-proven here). I copied
the shape from `000050`'s `workload_binding_upsert` block — which
looked Neon-proven but was NOT: `000051` line 35 re-revoked
`binding_upsert` under `SET ROLE studio_lookup`, silently repairing
000050's equally ineffective bare REVOKE. 000053 copied the broken
half of the precedent without the repair half, and 000053's own
postcondition (correctly) refused to let it slide.

The `ceremony_consume` block in the same file already uses
`SET ROLE studio_lookup` and is NOT implicated (the postcondition
failed on register first; the full postcondition re-verifies consume
after the fix).

## 3. Correction (single, minimal)

Edit ONLY the register ACL block in `000053_ceremony_ledger.up.sql`:

```sql
ALTER FUNCTION studio.ceremony_register(...) OWNER TO studio_lookup;
SET ROLE studio_lookup;
REVOKE ALL ON FUNCTION studio.ceremony_register(...) FROM PUBLIC;
RESET ROLE;
DO $$ BEGIN
  EXECUTE format('GRANT EXECUTE ... TO %I', session_user);
END $$;
```

Notes:
- `SET ROLE` does not change `session_user`, so the dynamic
  owner-grant keeps working outside the role block (000051 lines
  40–43 precedent).
- The `DO format(...)` grant must stay OUTSIDE `SET ROLE` (granting
  to the migrator while role is studio_lookup would mis-grant).
- No change to the function body, ledger schema, consume block,
  postcondition (it stays as-is — it caught the bug), down
  migration, Go code, tests, mirror, or parity rows.

Edit authorization: 000053 has NEVER applied successfully anywhere —
dirty on disposable run DBs only; the persistent branch remains at
v44. Same dispensation as the authorized 000051 postcondition edit
and the 000052 `chr(0)` fix. 000052 stays frozen; no new repair
migration is needed (nothing to repair — the hole never persisted).

## 4. Durable guard (this pattern bit twice)

k1-neon1 and now k2-neon are the SAME bug: ACL executed by a role
that is not the object owner. The guard enforces the actual
invariant — not a blanket "always SET ROLE" rule:

- For each function ACL statement (`REVOKE`/`GRANT ... ON FUNCTION`)
  in an up-migration, determine the function's owner at that point
  in the file: the migrator by default, or role X if an
  `ALTER FUNCTION ... OWNER TO X` precedes it.
- If the migrator IS the owner, direct ACL execution is allowed.
- If the owner DIFFERS (e.g. `studio_lookup`), the statement must sit
  inside the matching `SET ROLE <owner> ... RESET ROLE` block.
- Table-owner operations (triggers, table grants/revokes) must stay
  OUTSIDE role blocks (existing 000029/000031 assertions keep that).

Known grandfathered defect (explicit, never silent): `000050`'s
`workload_binding_upsert` bare REVOKE violates this invariant and was
repaired in place by `000051` line 35 (evidenced in §2). Historical
migrations are preserved untouched, so the test carries ONE named
allowlist entry — `{000050, workload_binding_upsert, repaired-by:
000051}` with this rationale inline. Any other violation in any
migration (past or future) fails the suite; the allowlist must never
grow without an evidenced repair migration named beside it.

Implement as an extension of
`TestMigrationFunctionOwnershipDiscipline` or a focused sibling test.
Keep it syntactic and narrow (function ACLs only). Prove it detects
the bug: assert it FAILS on the pre-fix 000053 register text (pinned
regression copy as an inline fixture or testdata file) and PASSES on
the corrected file.

## 5. Verification

1. Local: `gofmt`, `go vet` affected packages, `go build ./...`,
   DB-free grant tests, canonical guard, migration diag tests
   (incl. the new §4 guard — must pass).
2. Owner-terminal Neon, affected-tests-only (same batch as before —
   nothing in it has yet produced signal):
   `task dev:bind`
   `task dev:test -- -run 'TestGrant|TestPrivilegeParity' -count=1 -v`
   into a NEW log file; `k2-neon.log` preserved as history.
3. Reconcile: v53 applies clean; v54 applies clean IF M3 produced
   that migration in the cycle under test (it did in this cycle —
   `000054_audit_append_only` is in-tree — so the v54 leg is required
   here; a cycle whose M3 disposition is scoped-claim instead of
   revoke has no v54 leg to verify). Parity green (incl. new ledger +
   audit rows, 16-fn no-PUBLIC loop); all grant DB tests green.

## 6. Boundaries

- Exactly two changes are authorized: (a) the §3 000053 register ACL
  correction (SET ROLE wrap of the register REVOKE only); (b) the §4
  targeted Go migration-ownership regression test. No other migration
  edits, no other Go/test changes — if the Neon re-run reveals a
  second, distinct failure, stop-and-report first.
- No commits, pushes, persistent-branch migration, production work,
  or K3. Standing principles apply (Taskfile-first, SKIP≠PASS,
  stop on unexpected deltas).
