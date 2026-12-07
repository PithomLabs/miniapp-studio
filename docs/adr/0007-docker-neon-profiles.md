# ADR-0007: Docker-Local Default with Neon Promotion Profiles

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 §12 requires local-first development (Docker PG18) with an
explicit, verifiable promotion path to Neon Postgres, across
local / production-connected / hosted-later profiles. The repo
owns both substrates (Docker local gate; Neon bindings + hosted
proofs) but no promotion operator.

## Decisions

1. **Docker PG18 is the dev default** (provision, migrate,
   backup/restore proven from empty volume in Phase 0).
2. **Promotion is manifest-driven and idempotent** (schema in
   ADR-0012); dry-run proves mechanics, never cutover.
3. **Authority rule (R3):** local Docker authoritative for the
   local lifecycle; after the first golden-path production
   cutover, Neon is the SOLE production SOS authority —
   `deploy.request` and all production gates read from Neon;
   local Docker must not remain a competing production writer.
4. **Profiles** per v2.2 §12.4; concurrent-writer fencing via
   leases where profiles overlap.

## Consequences

- Full cutover rehearsal on a disposable branch precedes the
  first production cutover (V2P3-03); the golden cutover is
  never the first real one.
