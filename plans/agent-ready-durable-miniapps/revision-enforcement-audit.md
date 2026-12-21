# Revision / Fencing Enforcement Audit (PH2-04)

- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Scope:** every consequential mutation path must have a revision/fencing authority, and the agent contract must not claim consequence without one.
- **Result:** no path was found that lacks a revision/fencing authority. No frozen-layer change is proposed.

## 1. Authorities by path

| Path | Revision/fencing mechanism | Evidence |
|---|---|---|
| Effect attempt (all classes) | Journal attempt fencing; K6 generation | `kernel/journal/journal.go:105–109,216–218`, `kernel/pgstore/effects.go:121–157`, `kernel/idempotency/idempotency.go:100–104`; tests `kernel/kerneltest/fences.go:46–179` |
| Class A Command | K6 key + input fingerprint + result row | `runtime/execa/execa.go:223,275–296`; tests `execa_test.go:126,187` |
| Class B Job / C Batch | K6 step namespace; batch cursor version | `runtime/execb/steps.go:33–41`; `kernel/pgstore/cursors.go:79–83` |
| Class D Flow | Durable fence install is the linearization point; every mutation verifies the generation | `t1/durable/runtime.go:281–345`, `t1/durable/pgstore.go:126–232` |
| Flow approval | Subject ID + revision + digest pinned, `FOR SHARE` revalidated, re-checked at apply time | `runtime/execb/deliver.go:198–303`, `runtime/execb/approval_lock.go:152–176`, `runtime/execb/taskverbs.go:384–434`; tests `approval_enforce_test.go:344,385,421,480` |
| Deploy-skew rebind | Deployment generation seam; same-generation conflicts rejected | `runtime/execb/execb.go` (`capabilityRebind`, `beginDeployment`), `runtime/execb/schema_compat_test.go` |
| Payload identity | Request digest bound at the authorization linearization point; identity advisory lock | `runtime/fx/authorize.go`, `runtime/fx/migrations/000005_request_digest.sql`, `000006_legacy_digest_marker.sql`; `TestAuthorizeAttempt*` on PG18 |
| Version pinning | Workflow version HELD + explicit `AdoptVersion` after review | `t1/durable` runtime; `runtime/execb/adopt.go` |

## 2. Contract invariants added

`AgentContract.Validate` now rejects:

- `approval != none` with `revision == none` (an approval must bind a business revision);
- `effect == consequential` with `revision == none` (a consequential claim must be revision-checked).

The operation mapping supplies `expected` for A/B/C and `fenced` for D; provider entries carry `none` because a provider call is not an approvable operation.

## 3. Residuals (documented, not hidden)

- Decide-boundary revocation is check-then-act; the window is bounded and documented (`kernel/minirun/effect.go:79–88`). ADR-0021's authorization tx is the mitigation for the provider-call path.
- A response-schema change is replay compatibility, not build identity (Gate 1 R3 lesson); build identity is the deployment generation.

## 4. Conclusion

Metadata and enforcement agree on the audited paths. PH2-04 is a metadata/invariant change only; no runtime behavior changed in this task.
