# G2-07 Factor VIII — per-component bounds doctrine

**Status:** doctrine record (closes the VIII gap named in the
c1 matrix: "per-component bounds doctrine").
**Baseline:** `vision/v02-impl` @ `6c1306e`.

## Doctrine

Every framework component that can consume a shared finite
resource (connections, workers, retries, time, bytes, spend,
queue slots) MUST declare its bound at wiring time in exactly
one place, and the bound must fail closed (hold/deny/refuse)
rather than degrade silently. Unbounded-by-omission is a
defect at review. The inventory below is the current
enforced set; new components add their bound here in the
same change.

| Resource | Bound | Enforcement point |
|---|---|---|
| DB pool connections | `MaxConns` explicit or default 4 (`pgutil.NewPool`, `NewPoolChecked`); per-env limits via dbenv pool config | pool construction (both checked constructors) |
| Provider retries | `retry.Policy{MaxAttempts, InitialBackoff, Multiplier, MaxBackoff}` validated ≥1 attempt (`kernel/retry`); fx default policy 4 attempts, 1s→30s backoff (`runtime/fx/fx.go`) | `NewDriver` validation + K7 loop |
| Effect attempts | journal attempt numbering serialized by `BeginAttempt` row lock; F-02 re-call gate + retention windows (`runtime/fx`) | kernel journal + fx runAttemptLoop |
| Provider spend | hard budget per (tenant, capability): `CheckBudget` pre-send hold; `RecordSpend` post-applied (`broker/budget.go`, fx budget seam) | `oneProviderTry` gate |
| Concurrency (provider) | Declared limits acquired per send (`acquireLimits`: rate/conc/slots, `runtime/fx/limits.go`) | `Execute` entry |
| Result/body sizes | `MaxResultBytes` profile bound; Conn maxBody + 1MiB response cap (`runtime/fx/conn.go`) | fx envelope path, Conn.Do |
| Statement/lock timeouts | Class-A profile timeouts via `setupTx`/`setupTaskTx` (`statement_timeout`, `lock_timeout`) | execa/execb tx setup |
| Lease/TTL | broker `MaxLeaseTTL` 1h; idempotency lease TTL required-positive; fx `DefaultLeaseTTL` | broker Mint validation; K6 claim |
| Queue workers | River queue `MaxWorkers`/queue topology explicit in operator wiring (`runtime/operator`, execb sweep topology) | composition root |
| Sweep batches | `SweepBatchLimit` per sweep tick (`runtime/execb/sweep.go`) | sweep workers |
| Telemetry cardinality | exact key denylist + value scrubbing + 256-char truncation (Factor XI slice) | `t1/observe.sanitize` |
| Test containers | owner-label lifecycle + bounded cleanup/sweep (`AGENTS_CONTAINER.md`) | internal/testlifecycle |

## Rules for new work

1. A new pool, queue, retry loop, worker, cache, or fan-out
   ships with its bound in the same commit (constructor
   parameter with validated range, or named const with
   rationale) — never a magic unbounded default.
2. Bounds fail closed: exhaustion holds/denies with typed
   evidence (budget hold, fence hold, JobCancel), never
   silent drop or unbounded queueing.
3. Bounds are per-tenant where the resource is tenant-shared
   (budget scopes, limits slots, queue unique keys) so one
   tenant cannot starve others by construction.
4. Changing a bound is a reviewable change with evidence
   (pin/catalog updates where pinned), same as changing a
   policy.
