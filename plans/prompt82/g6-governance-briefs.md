# G6 governance briefs — owner decisions (agent-prepared, unsigned)

## Brief 1: PG18-only charter amendment (14 clauses)

**Draft:** `plans/prompt82/charter-v0.2.0-amendment-pg18-v1.md`
(charter file itself untouched). **Decision requested:** sign
APPROVED / APPROVED WITH AMENDMENTS / REJECTED in its block.

What it changes: every PG19-bearing charter clause (14 sites,
lines 37/236/246/248/250/265/286/292/331/337/468/486/488/508)
to the already-governing reality — Docker PG18 sole local lane,
Neon PG18 hosted, PG19 deferred post-v0.2.0 (no lane/digest/
claim). Plus 3 insertions completing G0-09 scope: Capability
System clause, freeze clause, Growth Gate clause. Zero-hit
verification uses the broad pattern
(`PG19|PostgreSQL 19|postgres:19|19-alpine`, case-insensitive).

If approved: amendment joins the governing charter set at the
G6 charter cut. If rejected: charter text stands as-is; gates
already enforce PG18-only regardless (engineering reality does
not change; the contradiction remains on record until a later
amendment).

## Brief 2: Technology Boundary Policy v2 (6 amendments)

**Draft:** `docs/architecture/technology-boundary-policy-v2-DRAFT.md`
(status DRAFT, NOT governing). **Decision requested:** approve /
approve-with-amendments / retain v1, in its approval block.

Amendments: (1) PG18-only standardization; (2) forced-RLS +
Managed-Postgres admission denial; (3) R-TB7-1 pool discipline
(dbenv.Pool/NewPoolChecked, OpenWithPool, Open lint ban);
(4) EX registry as substrate companion (digest-bound);
(5) machines-fence allowlist incl. G4 fly/deploy importers;
(6) runtime dependency record (t1 direct + OTel indirects,
recorded in G3).

If approved: v2 becomes governing on recorded transition;
policy:check inventory/gates updated in the same change set.
If rejected or deferred: v1 remains governing (its gates are
what policy:check enforces today — including the G2/G3/G4
additions landed as code, recorded here as policy text debt,
not enforcement debt).

Neither brief authorizes anything by itself. Signatures are
the owner's; the agent does not sign, edit governing files, or
fill approval blocks.
