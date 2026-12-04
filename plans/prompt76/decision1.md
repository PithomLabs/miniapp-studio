Approved. These are my decisions and MVP implementation instructions. Work only on the RT track and WU-RTD described below. I will handle Neon provisioning and the other outstanding owner tasks.

## 1. RT track — River adapter: GO

1. **Worker hosting:** Approved — embed River workers in the existing server process for MVP, behind a clean run interface. Design the interface so a separate worker process can be introduced later without changing business execution contracts. No separate Sprite or deployment topology for now.

2. **Tenancy:** Approved — shared queues with `tenant_id` in job arguments and a tenant-scoped, K6-fenced worker context. The job argument alone is not authority: validate tenant ownership against authoritative records, bind claims and idempotency to tenant identity, and prevent context leakage across jobs. Add explicit cross-tenant and forged-tenant regression tests. No per-tenant queues for MVP.

3. **Migration ownership:** Approved — Studio's migrator owns River's system migrations. Use River's actual version-pinned migration set through the existing migration path. No independent River migration process or automatic schema migration during worker startup.

4. **Dependency pin:** Do not pre-approve an arbitrary version. Select the latest stable compatible River, `riverpgxv5`, and `rivertest` versions available at implementation time. Pin exact versions and show the dependency diff, release/API references, and pgx v5.13 compatibility evidence for review. No unpinned dependencies.

5. **Scope:** Minimal River adapter:
   - Transactional enqueue.
   - Worker execution and bounded concurrency.
   - Periodic scheduling.
   - Run interface and graceful shutdown.
   - Tenant-scoped execution and fencing.
   - Migration integration.
   - Deterministic test harness and conformance tests.

   No River UI or dashboard.

**Neon:** I will provision the live-test branch. Proceed with implementation and hermetic tests without it, but mark live integration legs BLOCKED until I provide the Neon environment. No Docker, local PostgreSQL, or Testcontainers fallback.

## 2. WU-RTD — PG-native Class D: GO, userland-first

**Architecture decision:** Implement the runtime as a versioned T1/userland Go library using the existing K5/K6/K8 contracts. Do not extend the frozen kernel. Its workflow-specific persistence belongs in the userland application database, not in new kernel tables or contracts.

Only propose kernel changes later if actual implementation evidence demonstrates an irreducible security or correctness gap under the kernel-growth doctrine. Do not presume one.

**MVP capability boundary:**

INCLUDE:
- Durable workflow identity and creation.
- Sequential named business steps.
- Durable step checkpoints; completed steps must not execute again after recovery.
- Durable waits for external signals or one-shot timers.
- Resume after process crash/restart.
- Explicit cancellation with safe fencing and recovery semantics.
- Immutable workflow version identity; refuse unsupported versions rather than silently executing incompatible code.
- Minimal durable status/step history using existing evidence and receipt mechanisms.
- External effects through K5/K6, preserving idempotency, UNKNOWN outcomes, and reconciliation.

River remains the delivery, scheduling, and queue-retry authority. The PG-native runtime owns workflow state and checkpoint semantics. Minirun/K5–K8 own execution safety. No competing scheduler or queue.

DEFER:
- Generic workflow interpreter or visual workflow builder.
- Parallel DAG execution and arbitrary branching.
- Saga/automatic compensation.
- General-purpose cron/scheduling engine.
- Multi-version live workflow migration machinery.
- Workflow history UI and advanced observability dashboards.

Do not promise exactly-once external effects or automatic rollback of external actions.

## 3. Existing DBOS pilot

Keep `w1pilot` intact as its bounded, previously approved DBOS pilot. It may coexist temporarily with the new PG-native runtime.

Do not expand the DBOS pilot or silently migrate its workflows. Once the PG-native runtime passes its acceptance tests, it becomes the default for new Class D workloads. Any migration of existing pilot workflows requires a separate migration plan and my approval.

## 4. Order and live verification

RT first. Complete its contract tests and Neon-backed live legs before using its delivery layer in WU-RTD.

Then implement the limited PG-native Class D slice and prove:
- Process termination and restart recovery.
- No replay of completed steps.
- Durable timer and signal wakeups.
- Cancellation and concurrent-worker fencing.
- Tenant isolation.
- Effect idempotency and UNKNOWN reconciliation.
- Memory/Neon PostgreSQL behavior consistency where applicable.

I will provision the required Neon branches and perform owner-environment execution. Until then, report hermetic results separately from BLOCKED live results. Never label an unexecuted live test PASS.

Keep work focused on these two deliverables. Update `plans/prompt76/todo.md` when evidence changes a task's status. Preserve all existing work, follow Taskfile-first execution, and retain the red-then-green and versioned-evidence discipline.

Proceed autonomously within this authorization. Stop only for a genuine structural blocker or a decision explicitly reserved for me.