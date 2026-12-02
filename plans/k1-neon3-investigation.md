# K1-neon3 Investigation — Sole Postcondition Offender: automations_freeze

Read-only provenance investigation per authorization (no migration
edits, ACL changes, grants, or other mutations — this report file is
the only write). Evidence: `plans/k1-neon3.log:190`, migration sources,
`000027_function_acl_repair`, Card 001 (`plans/cards/001-suite-green-neon.md:141-170`).

## 1. Exact identity

- Schema-qualified: `studio.automations_freeze()` (zero arguments).
- OID: not directly observed (no live DB access in this session);
  resolvable owner-side via
  `SELECT oid FROM pg_proc WHERE pronamespace='studio'::regnamespace
  AND proname='automations_freeze';`
  (k1-neon1 dump showed oid 435258 on that run's database; OIDs are
  per-database and must be re-read, not trusted across runs).
- Signature: `RETURNS trigger`, `LANGUAGE plpgsql`, no `SECURITY
  DEFINER` marker. Invoked exclusively as the `automations_freeze`
  `BEFORE UPDATE` trigger on `studio.automations`; not directly
  callable with meaningful effect (trigger-record argument).

## 2. Owner, ACL, grantor, prokind, prosecdef, config

- Owner: `neondb_owner` (migrating role; 000034 contains no
  `SET ROLE` and no `ALTER ... OWNER TO` — verified by grep).
- Raw ACL at failure: `{=X/neondb_owner,neondb_owner=X/neondb_owner}`
  (from the enriched postcondition error): PUBLIC holds EXECUTE
  (default, never revoked), granted by the creating role.
- `prokind`: `f` (plain function used as trigger; not procedure,
  not aggregate).
- `prosecdef`: false (no `SECURITY DEFINER` clause).
- Function config: none (`SET search_path` absent — irrelevant for
  a trigger body with no object references outside `NEW`/`OLD`).

## 3. Creating mechanism

`store/migrations/000034_automations.up.sql` (~line 20):
`CREATE OR REPLACE FUNCTION studio.automations_freeze() ...` plus
`CREATE TRIGGER automations_freeze BEFORE UPDATE ON
studio.automations`. No role switching, no ownership transfer, no
ACL statements anywhere in that file (verified by grep).

## 4. Pre-existence and ownership class

Pre-existed 000051 (v34 << v51; present with identical ACL in the
k1-neon1 dump). It is a **Studio-owned application object**: created
by a repository migration, implementing a documented product
invariant (immutable automation-version columns). Not an extension
(no `CREATE EXTENSION` in any migration), not platform-managed
infrastructure. (Contrast: its sibling trigger
`invitation_reactivation_revoke` was transferred to `studio_lookup`
by 000031:122 — which is exactly why my repair worked on one and
not the other.)

## 5. Scope verdict: IN SCOPE (with a corrected understanding)

The offender is within 000051's intended prohibition, but the
reason is narrower and more precise than "all studio functions":
it is a Studio-owned function carrying default PUBLIC EXECUTE
that no prior migration ever revoked. The postcondition fired
correctly. The defect is not over-broad scope — it is that my
repair ran the REVOKE under the wrong role context (see §6).

## 6. Authority analysis (the root cause)

`REVOKE ... FROM PUBLIC` on `automations_freeze` must execute AS
`neondb_owner` (its owner), not under `SET ROLE studio_lookup`.
My 000051 ran it inside the SET ROLE block, where it was
permitted-but-ineffective — the mirror image of the Card 001
disease (there: migrating owner operating on `studio_lookup`
objects; here: `studio_lookup` operating on a migrating-owner
object). Corroborating evidence, all consistent, none
contradicted:

- `reactivation_revoke` (transferred to `studio_lookup` by
  000031) is NOT named: same SET ROLE REVOKE worked there.
- All four workload functions + slack resolver (transferred to
  `studio_lookup` by their creating migrations) are NOT named:
  same reason.
- `automations_freeze` (never transferred, owner still
  `neondb_owner`) IS named: the only object in the file whose
  owner differs from the SET ROLE target.
- No error preceded the postcondition, consistent with the
  documented permitted-but-ineffective behavior (clean run,
  zero errors — the same signature Card 001 records).

Refined standing invariant (extends 000027, contradicts nothing):
**ACL statements execute ONLY as the object owner — `SET ROLE`
when owner and migrator differ, direct execution when they are
the same.** `studio_lookup` has NO legitimate authority over
this object's ACL; `neondb_owner` (migrating owner) does.

## 7. Why the postcondition includes it

The predicate (`pg_proc` in `studio` + `has_function_privilege(
'public', oid, 'EXECUTE')`, copied from 000027) is object-
agnostic by design: it asks "does PUBLIC execute anything here?"
rather than checking a name list. It included `automations_freeze`
for exactly the right reason — PUBLIC EXECUTE was genuinely
present (proven by the raw ACL in the error). The predicate needs
no change; the repair needs correct role context per object owner.

## Conclusion: genuine in-scope defect (of the repair mechanics)

- The vulnerable state is real: PUBLIC EXECUTE on a Studio-owned
  function, reachable by any authenticated role. (Practical
  exploitability is low — trigger-only arity — but the invariant
  "no PUBLIC EXECUTE on studio functions" exists precisely so no
  one must reason case-by-case, and the parity test now pins it.)
- The defect is MINE, in 000051's role handling — not in scope,
  not in the postcondition, not in Postgres behavior. Fix shape
  (for the repair authorization, NOT executed here): revoke on
  `automations_freeze` as the migrating owner OUTSIDE the
  SET ROLE block (same block as the table grant, which is also
  migrator-owner work), keeping everything else identical.
- No scope correction is needed or proposed: coverage of every
  Studio-owned function stands, and the enriched postcondition
  (naming offenders + role context) is what made this diagnosis
  possible in one iteration — preserve it permanently.
