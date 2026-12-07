# ADR-0009: Skill Catalogue Home, Schema, and Governance

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 §7 requires ~20 versioned skills in a governed Git home
with fingerprints, compatibility rules, and review. The repo
owns a one-skill seed (`skills/catalog/studio-agent-worker/`
+ `skill.json`) served read-only over MCP.

## Decisions

1. **Home:** extend in-repo `skills/catalog/` (reversible;
   split to standalone repo only if scale demands).
2. **Schema:** extend `skill.json` with task type, framework/API
   versions, classes, capabilities, validators, budget/time
   limits, stop/escalation rules, fingerprint (sha256 over
   canonical bytes).
3. **Governance:** PR + human review + compatibility lint +
   explicit activation (never automatic on merge); unknown/
   withdrawn/incompatible versions fail closed where policy
   requires them.
4. **Validators are never skills** (enforced at validators,
   not by trust); skill instructions can never override API
   v3/T0/T1/K1–K8/contract/envelope.
5. **Build order:** meta-skill + lint (Phase 0) → intent/plan/
   repo (Phase 1) → scaffold/test/diagnose (Phase 2) → job/PR/
   deploy/handoff (Phase 3), each batch owner-reviewed.

## Consequences

- Compatibility lint modeled on `catalogue-lock.sh`; SOS
  holds catalogue metadata only, never skill code copies.
