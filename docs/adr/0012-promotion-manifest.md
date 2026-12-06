# ADR-0012: SOS Promotion Manifest Schema

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

Local-first development with Neon production requires an
explicit, verifiable promotion (v2.2 §12, review O4). Ad-hoc
dump/restore is not acceptable: identity, audit continuity,
and conflict behavior must be specified before any cutover.

## Decisions

Manifest (versioned, checksummed) carries:

1. Source snapshot id + destination project/branch + schema
   revision (must match both ends or refuse).
2. Stable IDs, row counts, and checksums per table (verify
   after import; mismatch = failed promotion, never partial).
3. Idempotency keys: re-running an import converges, never
   duplicates.
4. FK expectations + conflict rules (explicit per-table:
   refuse / keep-destination / take-source-with-audit — no
   silent winner).
5. Cutover freeze: concurrent writers fenced during cutover;
   recovery procedure for interruption at each step.

## Consequences

- Phase 1 dry-run proves manifest mechanics only (preflight +
  build + verify, zero cutover) — never cited as cutover
  evidence (R3).
- Full rehearsal on a disposable branch precedes the first
  production cutover (V2P3-03); golden cutover is never first.
