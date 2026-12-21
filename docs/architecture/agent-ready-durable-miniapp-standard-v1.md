# Agent-Ready and Durable Miniapp Standard v1

Status: published 2026-12-21 for the current architecture
(`origin/main` `aa4ff613` + the Phase 1-4 integration). It is descriptive:
it states where each invariant is enforced today and where it is not.

The thirteen invariants (ARD-1..ARD-13) come from
`plans/agent-ready-durable-miniapps/implementation-plan-v1.md`. The
implementation of several of them moved when the v1 control plane was
retired (`9755163`); this document re-anchors them rather than restating the
old design.

Legend: **ENFORCED** (a deterministic layer refuses), **PARTIAL** (some
paths only), **NOT APPLICABLE** (the mechanism was retired and has no
successor), **DEFERRED** (Owner decision or scope).

## ARD-1 · One operation boundary

Every Miniapp business operation is an API v3 Query/Command/Job/Batch/Flow.
Enforced by `sdk/` types, `admit/` admission and the `runtime/` executors
(`execa`, `execb`, `ingress`). There is no separate agent implementation.
**ENFORCED.** Workflow role/target declarations are enforced
(`admit/roletarget.go`); RG-1's package-level role declaration for
exposed business code remains deferred.

## ARD-2 · Descriptive capability contract

`studio contract emit` generates the contract from existing declarations;
`contract verify`/`check` validate its digest and freshness. The contract
carries no authorization authority and no runtime path reads it for a
decision (`admit.AgentContract`, `cmd/studio/contract.go`).
**ENFORCED** as descriptive: no runtime or authorization path reads it
(reference-verified; no structural test yet). The MCP tool section was
retired with the MCP adapter.

## ARD-3 · Trusted identity

Tenant and principal are resolved at trusted ingress
(`runtime/ingress.IdentityResolver`), verified against the ambient channel
(`runtime/internal/tenantctx.VerifyInstall`), and never taken from a payload.
MCP callers cannot supply them (the MCP surface is retired). RLS backs the
database boundary. **ENFORCED** at ingress and each executor entry.

## ARD-4 · Core authorization

`kernel/authz` is default-deny; `grants/` and `broker/` are the authorization
records; `fx.AuthorizeAttempt` commits one authorization per effect attempt in its
own authorization transaction (ADR-0021), before the provider call. Peer/origin policy and schema validation are
not treated as authorization. **ENFORCED.**

## ARD-5 · Separate read and write authority

Grants distinguish read and write; execb binds read capabilities separately
(`BindReadCapability`, `loadReader`) from effect capabilities; response
projections are closed and enforced at bind and replay (`wireschema`).
**PARTIAL**: read-path bind is enforced by the runtime interface, and
projection minimality remains a review judgment.

## ARD-6 · Declared consequences

Effect class comes from typed declarations (`sdk.CapabilityDeclaration.Kind`),
validated once (`sdk.ValidateCapabilityDeclaration`) and bound by the host.
A caller cannot reclassify: cross-type rebind is refused, per-site capability
pinning holds, and the bound declaration is passed to `fx`.
**ENFORCED** on the model-facing path.

## ARD-7 · Durable approvals

The Execb Flow approval engine is the authority: bind, park, deliver with
subject/revision/digest revalidation, immutable accept, apply-time revalidation
(including the Owner-approved grant recheck). Class A Commands may use the
reference approval policy in `runtime/execa` with the same invariants.
**PARTIAL**: the Class A policy is implemented and tested but not activated by
an in-repo host; approvals cannot be manufactured by an agent (no MCP surface).

## ARD-8 · Stable identity with payload binding

`runtime/fx` binds a canonical request digest to the attempt authorization,
rejects the same identity with a different payload on the attempt path and on
the replay path (`fx.CheckReplayPayload`), and keeps effect identity
tenant/operation/key/site-scoped. execa fingerprints Command/Start/Batch/Signal.
**ENFORCED** for the effect and command identity paths.

## ARD-9 · Unknown is not failure

`fx` records UNKNOWN and reconciles or holds; it never blind-retries. Held work
is redriven past leases. Authoritative readback is the recorded response,
schema-checked before replay. **ENFORCED** with documented residuals.

## ARD-10 · Version pinning

Durable workflows pin kind/version and hold on mismatch (`t1/durable`,
`execb` VersionHoldSnooze); adoption is explicit and audited; capability schema
skew holds rather than reinterprets. **ENFORCED.**

## ARD-11 · Bounded execution

- Budget authority: `studio.broker_budgets` (one row per tenant/scope cap and
  spend). `fx` reserves atomically **before** every provider send, settles
  exactly once on apply, releases on a confirmed no-send, and retains the hold
  on an unknown outcome. A missing cap row fails closed.
- Retry/time bounds: K7 `kernel/retry.Policy`, River `MaxAttempts`, durable
  `Definition.MaxAttempts`.
- Provider rate/concurrency: `runtime/fx/limits.go`.
**PARTIAL**: there is no turn/tool/peer/fan-out/token/wall-clock envelope on
this architecture (the MCP adapter that would charge it is retired). A
production host must bind `fx.Budgets`; the activation ratchet in
`admit/fxbudget_activation_test.go` guards that. Reservation leftovers after a
crash require operator reconciliation (no settle/release CLI yet).

## ARD-12 · Durable, sanitized evidence

`runtime/operator` exposes one read-only `Evidence` record (single snapshot,
explicit correlation, separate approval representations, distinct
absent/denied/incomplete/unknown verdicts) and a deterministic `Report`.
Disclosure is a structural allowlist; payloads are never emitted (byte counts,
digests and response-schema fingerprints only). `VerifyReceipts` recomputes
effect digests, checks K4 cross-links, attempt continuity, journal outcome and
credential spans. **PARTIAL**: the Studio hash-chained audit was retired with
`store/`; kernel audit has no hash chain, so a coordinated multi-row rewrite is
undetectable. Effect correlation is namespace-scoped without the deployed
source.

## ARD-13 · Layered admission

Rules are enforced at the strongest deterministic layer: Go types and package
boundaries (`policy` boundary/machines fences), admission rules (`admit`),
runtime checks, database constraints/RLS, conformance suites, and the release
gates (`scripts/release/gates.sh`, including frozen-diff, admit-check and
catalogue-lock). **ENFORCED** as a pipeline; a prompt is never the only
enforcement.

## Compliance for external coding agents

1. Define business operations with the API v3 SDK; never add a parallel path.
2. Never accept tenant or principal from input; use the ingress/executor values.
3. Declare capability kind, idempotency, retention, limits and response type;
   bind a closed response projection.
4. Model consequential work as a Class D Flow approval or a Class A Command
   with an approval policy; never self-approve.
5. Treat unknown outcomes as unknown: reconcile or hold, never blind-retry.
6. Emit no secrets or private context into evidence, logs or receipts.
7. Keep `kernel/` and `t1/` untouched; satisfy limits through declared
   mechanisms, not prompt instructions.
