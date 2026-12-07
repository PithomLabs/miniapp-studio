# ADR-0008: SOS vs Miniapp Business Data Separation

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 §9/§12 route all Studio orchestration state through SOS
(Postgres) while Miniapp business rows live in per-Miniapp
databases. The repo owns 54 Studio migrations; v2.2 adds
project/intent/plan/skill/snapshot/validation/PR/promotion/
handoff state.

## Decisions

1. **SOS holds orchestration facts only** (identities, digests,
   approvals, validations, deployments, audit). It never holds
   Miniapp business rows.
2. **SOS never holds K5–K8 effect state** (journal/leases/
   receipts stay Miniapp-owned via kernel pgstore).
3. **New tables reuse patterns, never duplicate authorities:**
   approvals, deployments, capability grants, orch budgets,
   artifacts/audit shapes are extended, not forked.
4. **Large evidence is content-addressed** (digests in rows,
   bytes in `artifact_blobs` or equivalent); every migration
   reviewed for ownership before landing.

## Consequences

- Each SOS migration names its owner + retention + what it
  must never store; review checklist in Phase 0–1.
- Miniapp data migration stays a separate explicitly
  authorized operation (never implied by SOS promotion).
