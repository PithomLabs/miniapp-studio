Implement the fixes from `adv_review(20261204-044146).md`. The verdict is NEEDS-REWORK, not REJECT: preserve the architecture and address the underlying correctness, liveness, isolation, and security defects. Work autonomously within the approved scope.

### 1. Fix both MAJOR findings first

**F1 — Durable turn fencing and overlapping execution**

Fix the root cause: a turn can outlive its claim, another turn can adopt the workflow, and the stale turn can continue mutating shared state.

- Establish reliable claim renewal for long-running turns.
- Verify the current claim generation/fence before every durable mutation, including checkpoint, signal consumption, wait parking, and status transitions. Verification and mutation must be atomic where required.
- Make checkpoint advancement conditional on the expected prior step; stale turns must never regress the pointer.
- Ensure signal consumption cannot be lost between consumption and checkpointing.
- Make Memory and PostgreSQL backends enforce equivalent fencing semantics.
- Stand down cleanly on lost ownership; never let stale turns overwrite newer state or produce duplicate business effects.

Add deterministic, race-tested interleaving tests for lease expiry, redelivery, stale writes, signal consumption, checkpoint races, and claim renewal. Test both backends.

**F2 — River attempt exhaustion and stranded workflows**

Enforce the River-versus-durable retry budget obligation in actual configuration, not comments.

- Explicitly configure River `MaxAttempts` with justified headroom over the durable attempt budget, accounting for failures that consume River attempts without incrementing durable attempts.
- Add configuration assertions and regression tests proving the effective values.
- Establish how exhausted jobs are detected and recovered. Do not leave a non-terminal RUNNING workflow without a driver merely because River discards its job.
- Preserve River as the delivery/retry authority; do not introduce a competing scheduler or retry engine in `durable/`.
- Update the operational runbook with the real configuration and recovery procedure.

### 2. Resolve all eleven MINOR findings

Address each finding with a root-cause fix and regression coverage:

1. **EffectKey collisions:** replace ambiguous slash concatenation with an unambiguous encoding.
2. **PostgreSQL deadline precision:** make rounding/truncation consistent with the documented contract and Memory backend.
3. **Timer arrival crash window:** preserve the original deadline/wake intent across a crash before checkpointing; redelivery must not silently re-park with a later deadline.
4. **ADR reference validation:** prevent intermediate-symlink escapes and bound file reads; preserve repository confinement.
5. **Down migrations:** make down/up behavior correct and test it, including migration-version bookkeeping.
6. **Dot imports:** prevent dot-imported `minirun.Tick`/`RunBatch` from evading class-binding checks.
7. **DBOS class markers:** require positive, symmetric substrate markers for C/D DBOS declarations and reject over-declaration.
8. **Permanent River misconfiguration:** classify permanent precondition/configuration errors as non-retryable, including sweep preconditions; retain retries for genuine transient failures.
9. **Audit guarantees:** resolve the loss of cancellation actor/reason during audit outages. Persist required attribution durably or explicitly narrow the guarantee. Do not misrepresent effect receipts as covering lifecycle audit events.
10. **AdoptVersion:** enforce compatibility before adopting a workflow version; incompatible adoption must fail closed with an explicit outcome.
11. **Kernel ADR header:** reconcile the stale PROPOSED status with its ratified/implemented status.

Do not mechanically patch symptoms. Inspect callers, state transitions, transaction boundaries, and contracts to ensure the fixes hold across every affected path.

### 3. Verification and constraints

- Follow red-then-green TDD. Tests must reproduce each defect before its fix and assert the invariant, not merely exercise the code.
- Run race tests, durable and River suites, admission convergence, `task policy:check`, and relevant migration tests.
- Run Neon live legs and PG16/PG18 coverage when the required branches and credentials are available. Never count skipped or unavailable live tests as passing.
- Inspect all affected callers and update documentation/runbooks where behavior or operational obligations change.
- Update `plans/prompt76/todo.md` and append reproducible evidence. Distinguish PASS, BLOCKED, and NOT RUN.
- Preserve existing uncommitted work and unrelated evidence.

### 4. Frozen boundaries

No changes to `kernel/` or `w1pilot/`. No new Kernel primitives, framework fork, DBOS expansion, or UI work. Preserve the D1 authority split: River owns delivery and retries; minirun/K5–K8 own execution safety. Do not add a scheduler or queue/retry engine to `durable/`.

Complete all in-scope findings rather than stopping after the two MAJOR fixes. Stop only for a genuine structural blocker, missing Owner authority, or unavailable credentials after completing all agent-side work. Deliver one consolidated report mapping every finding to its fix, regression test, and verification evidence, with any remaining limitations stated explicitly.