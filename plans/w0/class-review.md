# W0 Class-Review Record (A–D assignments reviewed)

Date: 2026-12-01. Status: reviewed table drafted; owner sign-off
at W0 exit. Rule applied per workflow: needs durable waits or
restart-surviving multi-stage progress → D; bounded batch with
per-record idempotency → C; one-shot background, idempotent →
B; sync bounded, no waits → A. Any reviewer may force an upgrade
by naming the wait or crash window; downgrades need the
eliminating evidence.

| Workflow | Class | Durable-wait / crash-window rationale |
|---|---|---|
| Webhook intake (Box/Slack/GitHub) | A | Verify + enqueue sync; no waits |
| Event normalization + prompt freeze | A | Single tx; bounded inputs |
| Plan validation | A | Deterministic checks; no waits |
| Approval Verify-before-effect | A | Sync recheck at dispatch |
| Merge verification (7 checks) | A | Bounded checks over fetched evidence |
| Spec/metadata validation | A | Closed-matrix + digest checks |
| Bridge poll tick | B | One-shot; cursor commit makes it effective-once |
| Slack outbound notify | B | One-shot + outbox retry |
| Handoff publish | B | One-shot fan-out; idempotent records |
| Evidence-bundle jobs | B | One-shot batch export |
| Orphan/stale sweeps | C | Bounded batch; per-record orphanhood proof |
| Build/test/evidence steps | C | Bounded steps; per-step outcome records |
| Adversarial eval batteries | C | Bounded attack sets; exact scoring |
| Poll schedule/cursor state | D | Durable, leased, reconciled (spine state) |
| Lifecycle controller ops | D | Journal + leases + UNKNOWN reconcile + multi-instance |
| Bridge provisioning/lifecycle | D | Long-lived ownership records |
| Clarification wait | D | Human wait = durable wait |
| Awaiting-approval / awaiting-merge | D | Durable waits + expiry + revocation |
| Implementation supervision (DAG) | D | Multi-stage, restart-safe, bounded concurrency |
| Deploy pipeline + health reconcile | D | Restart-safe; unknown-reconcile; no false-green |
| Staged rollout progression | D | Long-lived gated progression + rollback points |

Axes (declared alongside, per unit): placement (bridge sprite /
orchestrator machine / generator sprite); trust `confirm` on all
human decision surfaces; risk above read declares its G-01 path
at implementation time. W0P removal noted: no spec-change class
impact (deferred, finding E).

Reviewer checklist per row (applied): (1) name every wait —
human, lease, retry-backoff, provider-poll; (2) name the crash
window and the recovery record; (3) confirm the class covers
both or upgrade. No downgrades taken in this review.
