## Workload-specific decision: Miniapp Studio W1 durable waits

**Decision:** PILOT  
**Owner:** Project Owner (explicit owner authorization)  
**Decision date:** 2026-11-28  
**Workload:** W1 — Lead-to-Payment  
**Execution substrate:** Existing `executor/dbosexec` implementation, bounded to one Miniapp family.

### A. Business requirement

W1 is a multi-stage business process that must preserve progress across three multi-day waits: owner approval, customer acceptance, and payment status. The process must resume after process or Machine replacement, retain checkpointed progress and execution history, and support cancellation and recovery without repeating completed consequential operations.

### B. Execution characteristics

The pilot covers the three W1 waits, external-event resumption, human approval, restart-mid-wait recovery, checkpointed progress, cancellation/resumption, and execution history. The pilot is limited to the existing DBOS Go executor path; it does not authorize a general platform-wide workflow-engine rollout.

### C. Failure analysis

Failure can lose customer follow-ups or approvals, duplicate external actions, create inconsistent progress, or cause payment-related reconciliation and double-charge risk. The pilot must demonstrate safe recovery and idempotency rather than assume the durable substrate eliminates application-level correctness obligations.

### D. Existing alternatives

A custom implementation would require durable wait records, a sweeper, claims/fencing, execution history, version compatibility, and recovery logic. That would create a second workflow engine in substance and conflict with the platform's single-engine constraint. The framework-side River path is not currently wired as an executor and is not treated as an immediately available durable-wait alternative for this pilot.

### E. DBOS benefits to validate

Use the existing `executor/dbosexec` implementation to validate durable execution, checkpoint recovery, wait/resume behavior, execution identity, and version handling on the actual Studio stack. Do not assume a DBOS feature is available in the adopted open-source distribution: every used capability must be edition- and version-verified before use. In particular, any feature flagged enterprise-only in the project policy (including sleep-suspend) is excluded unless its availability is verified or an approved OSS-supported design is demonstrated.

### F. Accidental-complexity assessment

The recorded workload score is **13/14**. Gates 1–3 pass strongly. Gate 4 is conditional: DBOS is a strong candidate because the custom alternative would reproduce workflow-engine responsibilities, but the pilot must still demonstrate the applicable §7 obligations and acceptable operational cost. This conditional result justifies a bounded PILOT, not immediate ADOPT.

### G. Decision and pilot acceptance

**PILOT is authorized for W1 only**, subject to all of the following acceptance conditions:

1. Implement and demonstrate the three W1 waits: owner approval, customer acceptance, and payment status.
2. Prove restart-mid-wait recovery, including process/worker restart and resumption from durable progress.
3. Prove idempotency under event redelivery and retries; no duplicate consequential effects.
4. Demonstrate safe version draining and handling of in-flight executions across deployment versions.
5. Prove tenant scoping and isolation for workflow identity, events, state, and execution access.
6. Satisfy the applicable §7 obligations in this ADR's governing policy, including determinism, idempotency, transaction boundaries, identity, versioning, payload discipline, recovery, and operational cost.
7. Verify that every DBOS capability used by the pilot is available in the selected open-source edition and pinned version.
8. Measure operational cost and burden on the actual stack, including executor availability, resource use, database/connection-pool impact, recovery operations, and maintenance procedures.

### Deployment and authorization constraints

- Keep one always-available executor per Miniapp family for the pilot.
- Do not enable autostop or scale-to-zero for the workflow executor until the wake/recovery test proves the behavior safe.
- Use controlled provider sandboxes and non-production Connections; no live-money or production business effects are authorized by this decision.
- Preserve the existing platform authorization, Gate, Effect, Evidence, and tenant-isolation controls. DBOS does not acquire business authorization authority.
- The Increment 4 live-verification gate remains independent and mandatory before pilot work relies on its broker, invite, or capability changes.
- No custom durable-wait engine, no second workflow engine, and no inference of platform-wide DBOS adoption is authorized.

**Exit decision:** Passing the pilot acceptance conditions does not automatically change this decision to ADOPT. A separate owner-reviewed decision, supported by the pilot evidence, must record ADOPT, REJECT, or DEFER before broader adoption.


--- a/docs/adr/001-dbos-adoption.md
+++ b/docs/adr/001-dbos-adoption.md
@@ -31,3 +31,60 @@
 - §7 obligations (determinism, idempotency, tx boundaries, identity,
   versioning, payload discipline, recovery, operational cost) bind every
   adopted workflow.
+
+## Workload-specific decision: Miniapp Studio W1 durable waits
+
+**Decision:** PILOT  
+**Owner:** Project Owner (explicit owner authorization)  
+**Decision date:** 2026-11-28  
+**Workload:** W1 — Lead-to-Payment  
+**Execution substrate:** Existing `executor/dbosexec` implementation, bounded to one Miniapp family.
+
+### A. Business requirement
+
+W1 is a multi-stage business process that must preserve progress across three multi-day waits: owner approval, customer acceptance, and payment status. The process must resume after process or Machine replacement, retain checkpointed progress and execution history, and support cancellation and recovery without repeating completed consequential operations.
+
+### B. Execution characteristics
+
+The pilot covers the three W1 waits, external-event resumption, human approval, restart-mid-wait recovery, checkpointed progress, cancellation/resumption, and execution history. The pilot is limited to the existing DBOS Go executor path; it does not authorize a general platform-wide workflow-engine rollout.
+
+### C. Failure analysis
+
+Failure can lose customer follow-ups or approvals, duplicate external actions, create inconsistent progress, or cause payment-related reconciliation and double-charge risk. The pilot must demonstrate safe recovery and idempotency rather than assume the durable substrate eliminates application-level correctness obligations.
+
+### D. Existing alternatives
+
+A custom implementation would require durable wait records, a sweeper, claims/fencing, execution history, version compatibility, and recovery logic. That would create a second workflow engine in substance and conflict with the platform's single-engine constraint. The framework-side River path is not currently wired as an executor and is not treated as an immediately available durable-wait alternative for this pilot.
+
+### E. DBOS benefits to validate
+
+Use the existing `executor/dbosexec` implementation to validate durable execution, checkpoint recovery, wait/resume behavior, execution identity, and version handling on the actual Studio stack. Do not assume a DBOS feature is available in the adopted open-source distribution: every used capability must be edition- and version-verified before use. In particular, any feature flagged enterprise-only in the project policy (including sleep-suspend) is excluded unless its availability is verified or an approved OSS-supported design is demonstrated.
+
+### F. Accidental-complexity assessment
+
+The recorded workload score is **13/14**. Gates 1–3 pass strongly. Gate 4 is conditional: DBOS is a strong candidate because the custom alternative would reproduce workflow-engine responsibilities, but the pilot must still demonstrate the applicable §7 obligations and acceptable operational cost. This conditional result justifies a bounded PILOT, not immediate ADOPT.
+
+### G. Decision and pilot acceptance
+
+**PILOT is authorized for W1 only**, subject to all of the following acceptance conditions:
+
+1. Implement and demonstrate the three W1 waits: owner approval, customer acceptance, and payment status.
+2. Prove restart-mid-wait recovery, including process/worker restart and resumption from durable progress.
+3. Prove idempotency under event redelivery and retries; no duplicate consequential effects.
+4. Demonstrate safe version draining and handling of in-flight executions across deployment versions.
+5. Prove tenant scoping and isolation for workflow identity, events, state, and execution access.
+6. Satisfy the applicable §7 obligations in this ADR's governing policy, including determinism, idempotency, transaction boundaries, identity, versioning, payload discipline, recovery, and operational cost.
+7. Verify that every DBOS capability used by the pilot is available in the selected open-source edition and pinned version.
+8. Measure operational cost and burden on the actual stack, including executor availability, resource use, database/connection-pool impact, recovery operations, and maintenance procedures.
+
+### Deployment and authorization constraints
+
+- Keep one always-available executor per Miniapp family for the pilot.
+- Do not enable autostop or scale-to-zero for the workflow executor until the wake/recovery test proves the behavior safe.
+- Use controlled provider sandboxes and non-production Connections; no live-money or production business effects are authorized by this decision.
+- Preserve the existing platform authorization, Gate, Effect, Evidence, and tenant-isolation controls. DBOS does not acquire business authorization authority.
+- The Increment 4 live-verification gate remains independent and mandatory before pilot work relies on its broker, invite, or capability changes.
+- No custom durable-wait engine, no second workflow engine, and no inference of platform-wide DBOS adoption is authorized.
+
+**Exit decision:** Passing the pilot acceptance conditions does not automatically change this decision to ADOPT. A separate owner-reviewed decision, supported by the pilot evidence, must record ADOPT, REJECT, or DEFER before broader adoption.
+