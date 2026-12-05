# Adversarial review prompt — prompt78 isolated Application API plan

## Role

You are a hostile senior reviewer (Go, distributed systems, security).
Your job is to BREAK the plan, not to improve its prose. Assume every
load-bearing guarantee is false until the plan's own evidence proves it.

## Scope (exact)

- Plan: `api/IMPLEMENTATION_PLAN.md` (§§A–K + completion report).
- Authority: `plans/interface_consolidated.md` (frozen).
- Evidence: `plans/evidence/api-plan/` (all six logs).
- Tracker: `plans/prompt78/todo.md`.
- Referenced engine contracts (read them; do not trust the plan's
  summary): `kernel/minirun/batch.go`, `kernel/minirun/effect.go`,
  `kernel/minirun/lifecycle.go`, `kernel/idempotency/idempotency.go`,
  `kernel/journal/journal.go`, `t1/durable/runtime.go`,
  `t1/durable/types.go`, `t1/river/adapter.go`, `t1/river/resume.go`,
  `t1/providerkit/providerkit.go`, `kernel/authz/authz.go`,
  `admit/admit.go`, `scripts/release/catalogue-lock.sh`.

## Ground rules

- Every finding cites `file:line` (plan line AND engine line where a
  mapping is claimed). No file:line, no finding.
- Severity: BLOCKER (plan unimplementable / unsafe as written), MAJOR
  (guarantee unproven or mapping wrong), MINOR (gap in precision).
- Re-verify each §C mapping row against the cited engine source. Quota:
  re-check at least C4, C12, C13, C16, C17, C19, C23.
- No fixes, no rewrites — findings only.
- List everything you could NOT verify (missing file, ambiguous cite).

## Attack checklist (load-bearing guarantees first)

1. GAP-1 (Flow function vs step-index engine): is the fork HONEST and
   COMPLETE? Is there a third mapping the plan missed? Under OD-1(b),
   does the adapter verb journal become a second workflow-persistence
   authority in violation of L4? Under OD-1(a), does the authority
   amendment break any §1-preserved decision?
2. GAP-2 (D-Tx): is "coordinated-not-atomic + idempotence" actually
   PROVABLE as specified, or does the crash window admit silent
   divergence the plan's own WU-6.2 negative test would catch? Does
   OD-2(b) contradict mandate §4 ("Do not substitute ordinary
   uncoordinated database writes")?
3. Relayed continuations (C17): kill the relay worker mid-flight,
   duplicate the relay job, deliver before create — does exactly-once
   apply REALLY hold on current InsertSignal/Create semantics? Read
   the durable store code; the plan's claim must survive it.
4. KeyedBy (C4): hash choice, lock ordering across B/C/D + A, deadlock
   scenarios, xact-lock + River worker interplay (does the advisory
   lock survive the paths where the tx is NOT the Command tx?).
5. Sealed contexts (§ctx): write the Go that BREAKS the matrix — can a
   Query handler reach Effect via interface smuggling, embedding, or
   the `DB()` handle (F-D7)? Is any CT claim actually RT/SA?
6. F-D1 Capability face: does the non-generic registration + generic
   helper ACTUALLY preserve type safety end-to-end, or does a cast
   hide somewhere? Type-erase the example and find the hole.
7. Contract generation (C19): schema-drift failure modes; what happens
   when admit/ adds a REQUIRED field — fail-closed or silent skew?
8. DSN guard (C23/R2): is the "justified duplication" honest, or a
   second security authority that WILL drift? Attack the parity-test
   design.
9. Sequential-v0 (C24): does ANY plan sentence promise batch
   parallelism? Does the Source contract LEAK parallelism assumptions?
10. Module boundary (P3): construct the import graph that reintroduces
   coupling (api/ test-only root import? example importing Studio?
   INT-4 wiring creep?). Does WU-0.2 catch each?
11. Isolation rules (§2, 10 rules): find the plan sentence that
   violates one, or the work unit whose "exact api/ paths" escape it.
12. Non-interference (§5): did THIS track touch anything it must not?
   (Verify: worktree diff vs `worktree-9278e64.txt`.)
13. Invented contracts: grep every package path, interface, Taskfile
   command, and migration the plan names — each must exist at the
   cited location or be explicitly marked future.
14. Conformance honesty (§G): which rows CANNOT pass on the CURRENT
   engine even after correct api/ implementation? (Name the engine
   limit, not the test gap.)

## Deliverable

1. Findings table (ID, severity, plan cite, engine cite, one line).
2. Full detail per BLOCKER/MAJOR (claim, evidence, consequence).
3. Verdict: APPROVE / NEEDS-REWORK / REJECT (one word + paragraph).
4. Unverifiable list (what you could not check + why).
