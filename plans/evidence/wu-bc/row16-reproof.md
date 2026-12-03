# Row 16 re-proof — `TestItemSingleChargeMemory` flake root cause + fix

Date: 2026-12-03. Authorization: owner GO (flake fix + Row 16
re-proof). HEAD `0a2edca` reconfirmed; worktree preserved (84
entries, no resets).

## Failure signature (reproduced, not theorized)

Looping the focused test pre-fix: 3/30 fail (~10%, matching the
reported ~12%), every failure with the identical signature:

```
resumed={Total:1 Completed:0 Failed:0 ...} err=kernel: batch aborted
at "i-0": kernel: effect failed: previously failed (retry via
journal.Retry with no-effect evidence)
```

Run 1 always behaved (DriverConflict + undecided item K6 + exactly
1 charge); the resume aborted because the op journal already held
FAILED.

## Root cause: fence-caused error journaled as op outcome

Chain, each link verified in current source:

1. Run 1: item claimed; handler enters `DoEffect`; op claimed (gen
   1), journal `BeginAttempt` → ATTEMPTING; pre-call `Fence.Check`
   passes (Lookup + generation compare — no Renew, so the drill's
   Renew failures don't block the call); provider fires (charge 1);
   attempt waits `<-a.Done()`.
2. Two independent renewal loops tick at ~50ms (item + effect).
   RACE: if the ITEM renewal fails first, the item lease cancel
   cascades into `DoEffect`'s child lease ctx → `a.Done()` fires →
   attempt returns `context.Canceled`.
3. `DoEffect` (`kernel/minirun/effect.go` winner path): outcome =
   FAILED("context canceled") → `r.Stop()` → `r.Lost()` is FALSE
   (own renewal never ticked) → `recordDecision` → `DecideAtomic`:
   generation MATCHES (renewal failure is not adoption — nobody
   adopted) → journals FAILED. The executor (`runItem`) discards
   the outcome anyway (`DriverConflict` — its own renewal did
   fail), so the decision is pure poison with zero benefit.
4. Resume (healed): item adopts fine, but `DoEffect` finds journal
   FAILED → "previously failed" → `OnErrorAbort` → batch aborted.
   (FAILED is terminal-needing-Retry, but the op actually needed
   adopt-and-decide — and Retry would be dishonest here since the
   effect DID fire.)

Pass case (88%): the EFFECT renewal fails first → own `r.Lost()`
is true → stand down, journal stays ATTEMPTING → resume adopts →
CONFIRMED, single charge. The flake is which ~50ms ticker fires
first — scheduling-dependent, hence ~12%.

Invariant violated: a fenced worker records nothing. `DoEffect`
(and `AdoptAndDecideOwned`, identical shape/hole) treated
own-renewal liveness + generation match as sufficient to decide,
but ignored ANCESTOR-context cancellation (the execution fence).

## Fix (no sleeps, retries, or weakened assertions)

`kernel/minirun/effect.go`, both attempt-decide paths: after the
`r.Lost()` arm, stand down when the caller's ctx is canceled:

```go
if errors.Is(ctx.Err(), context.Canceled) {
    return idempotency.ErrFenced
}
```

- Canceled (fence loss, own or ancestor) → stand down, decide
  nothing; adopt-and-decide resumes past expiry; provider keys
  dedupe the re-fire. Both race orders now converge (effect-first
  via the old arm, item-first via the new arm).
- DeadlineExceeded keeps deciding (timeout semantics unchanged:
  known outcomes recorded; the runner maps timeouts separately).
- `quarantineAbandoned` deliberately untouched (caller-bug
  quarantine must land even fenced — standing down there would
  redrive a bug forever).

## Regression test (deterministic, red-then-green)

`ancestor-cancel-stands-down` subtest in `CheckDoEffectFences`
(`kernel/kerneltest/fences.go`, runs on Memory + PG16 + PG18):
channel choreography cancels the parent mid-attempt with healthy
own-renewal; asserts `ErrFenced` + journal ATTEMPTING + successful
adopt-and-decide redrive to CONFIRMED. No timing luck (even a
scheduled renewal tick succeeds — no adopter — so both orders are
covered by construction).

- RED (fix temporarily reverted, checksummed restore): `err=kernel:
  effect failed: fence-caused boom, want ErrFenced stand-down` —
  the exact poison mechanism.
- GREEN (fix restored): pass.

## Stability + gates

- `TestItemSingleChargeMemory`: 100/100 `-race`
  (`flake-loop-mem-v1.log`).
- `TestItemSingleChargePostgres`: 20/20 `-race` on PG16
  (`flake-loop-pg16-v1.log`) and 20/20 on PG18
  (`flake-loop-pg18-v1.log`).
- `task kernel:test` exit 0 (`flake-t1-v1.log`); `task
  kernel:test:db` exit 0 both versions (`flake-db-v1.log`); `task
  kernel:check` exit 0 (incl. module boundary).

## Row 16 verdict: COMPLETE (re-proved)

Per-item idempotency holds at item granularity on all legs:
fenced winners stand down without deciding (both renewal orders),
adopted redrives re-fire under the same provider key, key-honoring
providers charge exactly once. The rereeived gaps (item-level
key-honoring proof through a batch redrive; duplicate-delivery at
item granularity — the latter covered by `CheckDuplicateItemDelivery`,
green throughout) are closed with a stable suite.

## M5 recalculation: COMPLETE

- §10.5 functional rows: 26/26 COMPLETE (27/28 N/A).
- T1: stable green (`-race`, flake killed 100/100).
- T2: green both versions (`-race`).
- T3: N/A (unchanged, non-blocking per roll-up).

No blockers remain. M5 — B/C RUNTIME COMPLETE is met. Nothing moves
to WU-RTD from this track (WU-RTD still needs its own authorization).
