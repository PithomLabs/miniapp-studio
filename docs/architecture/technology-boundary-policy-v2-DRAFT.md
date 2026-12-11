# Technology Boundary Policy v2 — DRAFT

| Field | Value |
|---|---|
| Document ID | `technology-boundary-policy` |
| Version | **v2 (DRAFT)** |
| Date | 2026-12-11 (UTC) |
| Status | **DRAFT — awaiting Owner approval; NOT enforceable until approved. v1 remains the governing approved policy until then.** |
| Supersedes | `technology-boundary-policy-v1.md` (upon Owner approval only) |
| Source | v1 (transcribed) + G2/G3/G4 amendments recorded below with evidence references |

> This draft follows the §16 versioning rule: v1 stays immutable;
> v2 takes effect only on recorded Owner approval. Until approval,
> `task policy:check` continues to enforce the v1-derived gates.

---

## 1. The invariant (unchanged from v1)

Miniapp Studio is technology-agnostic for business application
integrations and implementation choices, around a closed
infrastructure substrate: Go (framework language); PostgreSQL 18
on Neon with `verify-full` TLS (sole database); River and DBOS
only per the Class A–D matrix; Fly.io as sole PaaS/compute;
Docker PostgreSQL 18 as the sole local test database.

## 2. Amendments from v1 (evidence-backed deltas)

1. **PG18-only standardization.** PG19 is deferred post-v0.2.0:
   no PG19 lane, digest, CI job, or compatibility claim anywhere
   in gates or acceptance. Local verification is Docker PG18
   (digest-pinned, three copies pinned equal by test); hosted
   verification is Neon PG18, owner-terminal (G6). [Evidence:
   g502-pg18-v1.log; instruction-drift guard.]
2. **Forced RLS + Managed exclusion enforcement.** Tenant-owned
   tables require RLS enabled and forced across kernel/runtime/
   t1 chains (G2-06, Prompt14/15 approved). Fly Managed Postgres
   is denied by name at admission (`config/no-managed-postgres`,
   `dbenv` suffix deny); re-evaluation needs a policy amendment
   + Owner approval (ADR-004 as amended).
3. **Pool construction discipline (R-TB7-1).** Production pools
   only via `dbenv.Pool`/`pgutil.NewPoolChecked`; kernel store
   access only via `pgstore.OpenWithPool`; `pgstore.Open` banned
   in production code by policy lint. Endpoint policy is checked
   before any store opens.
4. **EX policy registry as substrate companion.** The canonical
   EX-01..EX-13 registry (`policy/exregistry.json`, G3-01) is the
   machine-readable enforcement record for substrate invariants
   (egress, credential mediation, role/target binding, cleanup,
   provenance). Registry changes follow tightening semantics
   (G3-05); digest binds into the framework manifest.
5. **Machines import fence extension.** `fly/machines` full
   surface importers allowlisted with recorded justifications:
   secrets wrapper, OD-5 probe, and G4 deploy paths (`fly`,
   `deploy`) under LiveProof-gated live client. Secrets surface
   remains confined to `deploy/creds`.
6. **Runtime dependency additions recorded.** `runtime` module
   direct `t1` require + OpenTelemetry indirects (via
   `t1/observe`) landed in G3 (policy-clean, manifest-recorded);
   provider SDKs remain banned from framework core packages
   (`kernel`, `server`-remnant, `store`-remnant, `admit`,
   `approve`-remnant, `dbenv`, `secrets`, `broker` per v1 list
   as updated by G0 retirements).

## 3. Class A–D execution matrix (unchanged from v1)

(Identical to v1 §3, including the ruled River/minirun composition
and DBOS qualification gates. DBOS remains DEFERRED in v0.2.0 with
gates in place and no runtime imports.)

## 4. Technology-agnostic application boundaries (unchanged)

(Identical to v1 §4: CRM/ERP/AI/frontend/domain libraries remain
application-owned; provider SDKs only in Miniapp application
packages, never framework core.)

## 5. Precedence (unchanged from v1)

(Identical to v1 §5.)

## 6. Expansion rule (unchanged from v1)

No convenience, individual Miniapp requirement, or coding-agent
recommendation can silently expand the approved substrate.
Expansion requires explicit Owner approval recorded in a new
version of this policy.

## Approval block (owner completes)

- [ ] APPROVED by owner (name/date): ______________
- [ ] APPROVED WITH AMENDMENTS (record amendments): ______________
- [ ] REJECTED — v1 remains governing: ______________

On approval: rename/transition this draft to the governing v2,
update `task policy:check` inventory references if any, and
regenerate the framework manifest digests in the same change.
