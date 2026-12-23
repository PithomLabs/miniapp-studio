# Framework Growth Gate proposal GG-25-4 — domain authorization seam

- **Title:** Class A executor runs host-supplied domain authorization with the typed operation input
- **Proposer / date:** Studio implementation agent, 2026-12-23
- **Status:** APPROVED (Owner decision 2026-12-23, Option 2) — see §A
- **Target release / card:** Miniapp Studio v0.2.8 (post-v0.2.7); unblocks Oz R2 scope migration

## Criterion 1 — Generic framework responsibility

An API v3 operation's authorization can depend on the *resource named by its
input* (a scope, a tenant, a record), not only on the operation name. The
runtime's K3 permission has no input, so a Miniapp either duplicates its
authorization inside the handler (on a second connection, after the framework
gate) or flattens its authorization model. This proposal adds one narrow
extension point to the executor's own authorization phase: a host-supplied
domain authorizer that receives the validated typed input, the runtime-derived
identity and the executor's transaction.

What leaves Miniapps: the ordering, transaction and identity plumbing of the
domain check. What stays: the domain rules and the canonical grants they
evaluate.

ADR-0017 filter: framework authorization mechanics, not a business entity,
rule, workflow or approval.

## Criterion 2 — Evidence of repeated need

- Oz's scope authorization evaluates `oz:tenant/<t>:scope/<id>` and every
  ancestor for the *target scope* from the request input. A tenant-root-only
  runtime gate denies child-scope-only grants that the legacy guard allows
  (proven in the final R2 review).
- Any Miniapp whose authorization is resource-scoped has the same shape.
- The alternative (a handler-side check) runs on a second pool connection and
  can be omitted by a handler; both are worse.

## Criterion 3 — Existing-mechanism search

| Searched | Result |
|---|---|
| `kernel/authz.Policy` | Receives only a `Permission`; no operation input. |
| `fx.BusinessAuthorizer` (Effect boundary) | Exists for the **Effect** boundary (`fx.Driver.Business`), not Class A. |
| `runtime/execa.ApprovalPolicy` | Consumes an approval; it is not a domain-resource check. |
| Handler-level checks | Run after the framework gate, inside the handler, typically on another connection; cannot be enforced by the framework. |

No existing mechanism serves.

## Criterion 4 — Minimal public surface and explicit exclusions

Public surface (additive):

- `sdk.DomainRequest{Tenant, Principal, Kind, Strength, Operation, Input, DB Queryer}`.
- `sdk.DomainAuthorizer` interface and `sdk.ErrDomainDenied` sentinel.
- `execa.Config.Domain` plus `execa.Config.Refusals` (a refusal recorder is required whenever a domain authorizer is bound).
- `grants.EvaluateTx(ctx, tx, …)` and `grants.RefusalRecorder` (canonical `grant.refused` receipt in its own transaction).

Explicit exclusions: no grants database or ledger, no identity change, no
approval replacement, no way for Miniapp code to bind/replace the authorizer or
to convert a denial into an approval, no async (`execb`) wiring in this Gate
(deferred to its phase), no provider/Effect contact.

## Criterion 5 — Authority, enforcement and proof

- **Authority:** canonical `grants` remain the authorization authority; the
  host authorizer evaluates them (for Oz, the existing `access.Service`). The
  seam can only refuse.
- **Enforcement:** runs after the K3 check and the declared strength check,
  inside the executor's transaction, before the approval consume and the
  handler. A refusal maps to `ErrDenied`; any other failure maps to
  `ErrUnavailable` (fail closed). The identity handed to it is the runtime
  identity, never request text.
- **Affected EX policies:** none; no role/target/capability change.
- **Proof (`runtime/execa/business_test.go`, PG18):** the authorizer receives
  the typed input, the runtime identity and the executor's tenant-armed
  transaction; a refusal denies and the handler does not run; an
  infrastructure error holds; a K3 denial never consults the authorizer; on a
  Command, a refusal runs before the approval consume.
- **Receipts:** `EvaluateTx` writes no receipt (a read-only tx, or one that
  rolls back on denial, cannot own durable evidence). A denial is persisted by
  the required refusal recorder in its own transaction *after* the business
  transaction rolls back; the executor returns 403 only once that receipt
  commits, and 503 on receipt failure. The canonical recorder emits
  `grant.refused` through the one receipts ledger. Allow evidence is the K3
  policy store's own `grant.evaluated` receipt plus the committed business
  result.

## Criterion 6 — Correct placement

Contract in `sdk`; enforcement in `runtime/execa`; the domain implementation in
the host application (Oz). `kernel` and `t1` unchanged.

## Criterion 7 — Versioning, compatibility and rollback

- Additive `Config` field and new SDK types; existing constructors and call
  sites unchanged. SDK export golden regenerated deliberately.
- Tightening class: none (no operation is affected unless the host binds an
  authorizer).
- Rollback: leave `Config.Domain` nil; the executor behaves as before.

## Criterion 8 — Complete implementation plan

| Item | Location / status |
|---|---|
| SDK contract | `sdk/business.go` — DONE |
| Executor wiring | `runtime/execa/execa.go` (`authorizeDomain` in Query and Command) — DONE |
| Tests | `runtime/execa/business_test.go` (PG18) — DONE |
| Export golden | `sdk/testdata/exports.txt` regenerated deliberately |
| Docs | this proposal; release notes at v0.2.8 |
| Manifest | no framework-manifest digest input changes |
| Conformance registration | not a Capability; no `policy/conformance.json` row |
| Evidence | `plans/evidence/v0-2-8/gg-25-4-business-authorizer-v1.log` |

## §A Approval path

1. Proposal submitted UNDER-REVIEW (this document).
2. ADR: no new ADR; an additive executor extension under API v3.
3. Owner approval: **APPROVED** 2026-12-23 (Option 2) with the seven binding
   constraints recorded in the directive.
4. Implementation: `sdk` + `execa` + tests; independent review before it is a
   stable capability.
5. Post-merge: v0.2.8 release; Oz then integrates the published seam.
