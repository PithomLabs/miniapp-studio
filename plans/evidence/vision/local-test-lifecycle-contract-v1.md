# Local test resource lifecycle contract v1 (2026-12-08)

One contract for every active local-testing lane that creates Docker
containers. Implemented by `internal/testlifecycle` (shared primitive)
plus per-lane adoption. This document is normative; code and tests
must match it.

## 1. Identity

- A test run is identified by its owner process: pid + /proc starttime
  (field 22 ticks) + host boot id (`/proc/sys/kernel/random/boot_id`).
- Every managed container carries the exact label schema
  (`internal/testlifecycle` consts; the `devtest` prefix is historical):
  `studio.devtest.managed=true`, `.pid`, `.startns`, `.boot`,
  `.keep` (D3, debug-retained), `.lane` (creating lane).
- Shell lanes emit the same keys via `--label` flags.

## 2. Verdict rule (D2 — the only rule)

`ClassifyOwner` returns live / dead / unknown:

- pid absent (ESRCH) → dead. Pid present but starttime mismatch →
  dead (PID reuse). Pid + starttime match but boot mismatch → dead
  (reboot collision). All three match → live.
- EVERYTHING else → unknown, and unknown is ALWAYS kept in safe
  mode: unparseable/empty pid, EPERM, unexpected signal errors,
  empty or `"unknown"` start/boot, unreadable current facts, and
  any platform where `CanVerify()` is false (non-/proc).
- Zero value is unknown (fail-safe by construction). No lane may
  invent a second rule; `--force` is the only explicit escape.

Supported platform assumption: Linux with /proc and a readable
boot id for full verification. Elsewhere the contract degrades
to keep-everything (documented limitation, never a false claim).

## 3. Ownership and cleanup

- The owner process owns its containers from creation until its
  own death. Owner death is detected ONLY by the verdict rule —
  never by name matching, exit rumor, or timestamp heuristics.
- In-process cleanup (defer, traps, TestMain, signal handlers) is
  best-effort. The supported guarantee is precisely:
  **cleanup at the next reconciliation point** (a future run's
  preflight sweep or an explicit prune). There is no independent
  supervisor; SIGKILL'd owners leave orphans until the next
  reconciliation. No report may present this as immediate cleanup.
- Safe mode removes ONLY verdict-dead resources, never the
  caller's own container, never foreign/unlabeled resources.
  Legacy (unlabeled but Studio-prefixed) names require --force.
- Cleanup is bounded (per-removal timeout on a cleanup context
  independent of any cancelled test context), continues past
  individual failures, and reports removed/kept/failed; a failed
  cleanup yields a nonzero result, never a silent green.

## 4. Keep policy (D3)

- `--keep` (or lane equivalent) sets `.keep=true` at creation.
- Safe-mode reconciliation ALWAYS exempts keep-labeled resources
  (preflight and prune alike).
- Release paths, only: explicit `docker rm`, or `--force` prune.
  A kept container is never silently reaped by a later run.

## 5. Naming

- Per-run collision-resistant names (pid + random suffix).
- Creation fails closed on collision with a live foreign
  container. A same-named pre-existing container is removed
  ONLY after its verdict is dead (never by name alone).

## 6. Evidence

- Every reconciliation reports removed/kept/failed counts.
- Gate proofs record the sweep account; lifecycle regression
  tests assert resource state before AND after execution.
