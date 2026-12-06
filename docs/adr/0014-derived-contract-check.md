# ADR-0014: Derived-Contract Check — Build New (D8 Verdict)

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 requires comparing declared Spec vs derived-from-source
contract (`miniapp contract --check`). Candidate for reuse:
`cmd/studio/appcontract.go`.

## Decisions

1. **BUILD new.** Inspected `appcontract.go` (186 lines): it is
   the CLI *output envelope* contract (exit codes, JSON shape,
   frozen error strings, `next_action`) — it contains no
   source-derivation or Spec-comparison logic. Reuse is
   inapplicable; the superficial name match is recorded here
   so nobody re-litigates it.
2. **New check** compares declared Spec against the contract
   derived from the registered snapshot; mismatch refuses with
   a diff-bearing verdict. It SHOULD reuse `appcontract.go`'s
   frozen error-code discipline for its own reporting.
3. Lives beside the Verify authority (`admit/`, ADR-0013);
   built in V2P2-02 before any template work (R10 ordering).

## Consequences

- No changes to `appcontract.go`; no frozen-surface impact.
