# BUG-C bounded implementation mandate (v1 — PROPOSED, awaiting owner GO)

Source: VA-follow-up investigation (this file is planning only — no
implementation authorized until the owner issues GO on this mandate).

## 1. Violated invariant (precise)

An effect op whose journal holds PENDING (or nothing) with an expired,
undecided K6 claim never recovers: every DoEffect/ResumeEffect call
reports `EffectInProgressError` ("duplicate in flight") though no
worker flies. Crash or fence-loss between K6-claim and Open, or
between Open-commit and Begin, wedges the op permanently — no adopt
path, no reaper, no TTL covers it.

## 2. Evidence (source of truth)

- Memory repro (deterministic, since deleted as a throwaway probe):
  PENDING+expired → InProgress, InProgress; NOROW+expired →
  InProgress, InProgress; ATTEMPTING+expired control → nil
  (adopts + runs). Backend-independent by construction.
- PG production rows (phase-2 proxy run): `kernel_effects`
  `t|chg-prefenced-pg-fx|chg-1|PENDING|1` with K6 gen-1
  undecided-expired; every resume → `DriverConflictError`
  ("held by another driver") forever.
- Code: `doEffectUnheld` (`kernel/minirun/effect.go:212-234`)
  returns InProgress for NoEffect (L215) and PENDING (L229) without
  consulting the K6 lease. `ResumeEffect` (`lifecycle.go`) sends
  PENDING to DoEffect, which loops back to InProgress.
  `DoResume` refuses non-ATTEMPTING. No kernel reaper exists
  (grep-verified). Adopt (K6, both backends) already implements
  exactly the needed gate: expired→adopt+regen,
  live→ErrLeaseHeld, decided→ErrAlreadyDecided, missing→ErrNoClaim.
- Safety keystone (verified both backends): Attempts:0 ⟺ Begin
  never ran ⟺ the attempt fn never invoked (Begin strictly
  precedes the call) ⟹ adoption cannot double-fire — there is
  nothing to duplicate.

## 3. Required work (in order)

1. BW-RED: deterministic RED regression tests FIRST (must fail on
   current code): (a) white-box memory test constructing
   PENDING+expired and NOROW+expired, asserting adopt-and-run;
   (b) PG proxy test pinning the crash-window shape end to end.
2. BW-FIX: adopt-if-expired in the PENDING/NoEffect branches of
   `doEffectUnheld`: attempt K6 Adopt — adopted ⟹ proceed as
   winner through the shared Open→Begin→attempt→decide body
   (reusing `AdoptAndDecideOwned` shape); lease-held ⟹ keep
   InProgress (genuine in-flight duplicate preserved);
   decided ⟹ replay via existing mapping. Authz policy
   re-verified at decide exactly like the ATTEMPTING adopt path.
3. BW-PROOF: RED→GREEN on (a)+(b); full kernel memory suite +
   race; full pgstore Docker suite + race; complete `dev:test`
   + `dev:check` gates green.
4. BW-ADV: focused adversarial review of the fencing/ownership
   semantics (adopt-vs-live-winner races, generation binding,
   double-fire impossibility, policy re-verification, single-
   winner expiry gating on both backends). Fix blockers only.
5. BW-HOST: hosted H-leg on `performance-2x` (3 sequential greens
   if the change touches executed paths — it does). Reuse the
   runner verbatim; no harness changes.

## 4. Explicit non-goals / boundaries

- Do NOT reopen BUG-A or BUG-B; do not alter their tests except
  to keep them green (any such change needs its own justification).
- No K1–K8 contract changes (Adopt/Open/Begin/Decide already
  exist with the needed semantics), no new primitives, no T1
  expansion, no migrations, no reaper (out of scope — the adopt
  path is the fix), no timeout/lease inflation.
- Minimal diff: `doEffectUnheld` + tests + evidence + tracker.
  Shared winner body over duplication (no forked decide path).
- Commit/push only via `release-v0.1.0-closeout`; no merge, tag,
  deploy, or promotion. Release stays BLOCKED until BUG-C +
  MCP T2 both close.

## 5. Authorization requested

On owner GO: implement BW-RED→BW-HOST autonomously, run all gates
(including owner-approved bounded Fly spend for BW-HOST on the
qualified `performance-2x` size, same secret hygiene + ceilings),
file evidence append-only, and report. Stop only for a genuine
structural blocker (e.g., the safety keystone fails under review,
or the fix requires a contract change).
