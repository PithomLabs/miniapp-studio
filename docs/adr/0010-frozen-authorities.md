# ADR-0010: Frozen Authorities in v2.2 Work (T0/T1/K1–K8)

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 builds on three frozen layers: T0 kernel/minirun + Miniapp
API v3, the locked T1 15-package catalogue, and kernel K1–K8
with its canonical pgstore. v2.2 work must consume them without
reopening them.

## Decisions

1. **No edits** to `kernel/minirun` semantics, `t1/` packages,
   or the v3 contract document during v2.2 MVP. Any required
   change is a frozen-architecture escalation (stop + owner
   decision), never a quiet edit.
2. **Extension points only:** new code lives in `mcp/`, `admit/`
   extensions, new SOS migrations, new validator/operator
   packages, skills, templates.
3. **`t1/evalkit` stays test helpers** (clocks, failers,
   adversarial strings); the `Verify` acceptance authority
   lives elsewhere per ADR-0013.
4. **Enforcement:** catalogue-lock + import-boundary checks run
   on every v2.2 change; violations fail the gate.

## Consequences

- Class C/D work stays blocked on SG-1/OD-1/OD-2 (unchanged).
- If v2.2 implementation genuinely needs a frozen-layer change,
  the phase stops and the owner decides — no workaround code.
