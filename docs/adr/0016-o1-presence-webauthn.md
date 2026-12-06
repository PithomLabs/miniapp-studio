# ADR-0016: O1 User-Presence Mechanism (WebAuthn Primary)

**Status:** Decided (v2.2 `plan2.md` V2P0-09 spike verdict).
**Date:** 2026-12-06. **Target:** branch `vision-v2.2`.

## Context

Approval integrity (O1) requires proof that a human owner —
not a scripted agent sharing the owner's UID — authorized
each consequential operation. The v0.1.0 ceremony (TTY
presence + OS UID + typed fingerprint) was suspected
insufficient. The Phase 0 spike compared WebAuthn platform
flow (a), OS-native prompt (b), and companion-device
fallback (c) against a same-user-privilege red-team.

## Evidence

`task vision:o1:spike` (`plans/evidence/vision/p0-o1-v2.log`;
report `p0-o1-spike-v1.md`):

- P1: current ceremony AUTOMATED via pty (~30 lines).
- P2: no usable polkit agent headless; prompt unanswerable.
- P3: localhost+button AUTOMATED via plain HTTP POST.

## Decision (binding)

1. PRIMARY presence proof is the WebAuthn
   platform-authenticator flow served from localhost
   Studio: per-approval challenge bound to the exact
   intent/plan/permission/budget digests + origin; the
   agent's possession of the approval URL alone never
   authorizes.
2. FALLBACK is companion-device confirmation, for hosts
   without a platform authenticator. Documented, drilled,
   never silent.
3. REJECTED as presence proof: TTY+UID ceremony
   (P1-defeated), localhost+button (P3-defeated), OS-native
   prompt as sole mechanism (headless DoS + auth-caching
   hole). OS prompts may add defense-in-depth on
   interactive desktops; they never satisfy the O1 gate.
4. Phase 1 must supply live proof (real browser ceremony,
   red-team refusal transcript, digest binding) before any
   production approval rides this path. This ADR records
   the DECISION, not the proof.

## Consequences

Phase 1 builds the WebAuthn approval endpoint + ceremony;
`approve/` records gain presence-assertion fields; the
legacy TTY ceremony remains for owner-CLI convenience but
confers no O1 satisfaction.
