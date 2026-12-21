# Class A Consequential Approval Policy (PH2-05)

- **Status:** DESIGN (implementation follows as PH2-06/PH2-09; nothing here claims a test result).
- **Authority:** Owner decision R-4 (2026-12-20) and the PH2-05/06/09 constraints.
- **Invariant:** ARD-7.

## 1. Decision

A consequential Class A Command requires a **durable approval reference** validated inside the command transaction. The mechanism reuses the invariants already proven by `runtime/execb` Flow approvals; it does not introduce a second approval engine.

If a Class A operation cannot present and validate such a reference safely, it must be modeled as a **Class D Flow** and use the existing Execb approval machinery (the approved fallback).

## 2. Why not a new engine

`runtime/execb` already implements: subject ID + revision + digest binding, `FOR SHARE` revalidation, compare-and-accept, one-time consumption, and an apply-time re-check inside the applying transaction (`deliver.go:198–303`, `approval_lock.go:152–176`, `taskverbs.go:384–434`). A Class A path needs the same invariants against a Miniapp-owned approval record; re-implementing them in a new subsystem would create the parallel authority the Owner prohibited.

## 3. Reference record (Miniapp-owned)

The reference approval table (migration shipped as a reference, like `runtime/fx/grantstore.go`):

| Column | Rule |
|---|---|
| `tenant_id` | RLS-forced; must equal the resolved tenant |
| `approval_id` | Stable identity |
| `principal` | The authenticated approver |
| `subject_id` | The operation/resource being approved |
| `revision` | The business revision approved |
| `digest` | Canonical digest of the exact payload approved |
| `permission` | The grant checked at approval time |
| `consumed_at` | NULL until consumed; one-time |
| `created_at`, `expires_at` | Bounded lifetime |

## 4. In-transaction protocol (Class A)

All steps in the command's single transaction, in order:

1. Resolve tenant/principal at the trusted boundary (no caller-supplied identity).
2. `SELECT … FOR SHARE` the approval row by `(tenant_id, approval_id)`.
3. Verify: row exists, not expired, not consumed, `principal` == authenticated principal, `subject_id` == operation identity, `revision` == expected revision, `digest` == canonical request digest, permission currently granted.
4. Consume once (`UPDATE … SET consumed_at = now() WHERE consumed_at IS NULL`) and require one row.
5. Re-check the grant at apply time (same transaction).
6. Perform the business write and record the result row.
7. Any failure rolls back everything: no consumption, no business write.

Denial returns an explicit refusal and mutates nothing. A timeout after commit is an UNKNOWN outcome handled by the existing idempotency/readback rules, never a blind retry.

## 5. What the model or MCP may not do

- Create, modify or complete an approval.
- Supply tenant or principal identity.
- Change the effect classification or downgrade an approval requirement.

MCP already cannot complete approvals (`mcp/approval_test.go`); the Class A path must preserve that.

## 6. Fallback

Consequential operations whose approval cannot be validated in-transaction are modeled as Class D Flows using the existing Execb approvals. This is a design constraint, not a failure: the class follows the business/execution requirement.

## 7. Conformance rows (PH2-09)

| Case | Expected |
|---|---|
| Valid approval, matching principal/subject/revision/digest/grant | Command executes once; approval consumed |
| Wrong principal / tenant | Denied; no mutation; no consumption |
| Changed payload digest | Denied |
| Changed revision | Denied |
| Expired / revoked grant | Denied |
| Replayed approval | Denied (one-time) |
| MCP/model attempts approval | No path exists |
| Denied attempt | Zero provider calls, zero business writes |

## 8. Implemented hook (PH2-06)

- `execa.Config.Approval ApprovalPolicy` (optional; nil keeps prior behavior).
- `execa.CommandOp.ApprovalBinding func(I) ApprovalBinding` names the durable approval and the exact business revision; required when a policy is configured (fail closed).
- The executor calls `Authorize` inside the command transaction, after the identity lock and dedup read and before the handler, and revalidates the grant immediately before the write. A denial aborts with the deferred rollback: no consumption, no business write.
- `execa.ReferenceApprovalPolicy` validates the reference `miniapp_approval_records` table (migration `runtime/execa/migrations/000007_approval_records.sql`) with `FOR SHARE`, one-time consumption, and principal/subject/revision/digest/permission binding.
- No `kernel/` or `t1/` change. Execb Flow approvals remain the Class D authority.
