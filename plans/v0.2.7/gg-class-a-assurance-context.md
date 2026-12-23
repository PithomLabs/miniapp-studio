# Framework Growth Gate proposal GG-25-3 — Class A assurance context

- **Title:** Class A invocation identity carries authentication assurance
- **Proposer / date:** Studio implementation agent, 2026-12-23
- **Status:** APPROVED (Owner decision 2026-12-23) — see §A
- **Target release / card:** Miniapp Studio v0.2.7 (post-v0.2.6; extends GG-25-2); unblocks Oz R2 Command assurance

## Criterion 1 — Generic framework responsibility

GG-25-2 gave `Reader`/`Writer`/`Task`/`Item` the runtime-verified tenant and
principal. It did not carry the **assurance** attributes the channel adapter
already established (`Caller.Kind`, `Caller.Strength`): whether the caller is a
human, workload or agent, and how strongly it authenticated (OIDC, session,
API key, MCP, turn token). Consequential operations must be able to require
them without each Miniapp inventing a parallel mechanism.

What leaves Miniapps: assurance propagation into the SDK invocation context.
What stays: which assurance an operation requires, and all business rules.

ADR-0017 filter: framework execution-context mechanics, not a business entity,
rule, workflow or approval.

## Criterion 2 — Evidence of repeated need

- Oz's legacy boundary already gates on them: agent proposals require
  `Kind == "workload"` and approval decisions require OIDC strength
  (`internal/server/server.go`). The runtime path loses both.
- Any Miniapp migrating a consequential Command to API v3 needs the same
  information; without it the runtime path is strictly weaker than the legacy
  one.
- The owner's F9 finding (Oz R2 review) records this as a required resolution
  before consequential Commands.

## Criterion 3 — Existing-mechanism search

| Searched | Result |
|---|---|
| `sdk.InvocationIdentity` (GG-25-2) | Tenant/principal only. |
| `t1/identity.Identity` | Tenant/principal/workload/execution/delegation; no assurance. |
| `authn.Caller` (Oz) | Carries `Kind` and `Strength`, but is Oz-specific and not part of the runtime contract. |
| `ingress.IdentityResolver` | Returns only `(tenant, principal)`. |
| `ingress.Envelope` (Oz) | Carries `AuthStrength` for the application's own envelope, not the runtime. |

No existing framework mechanism carries assurance to the handler.

## Criterion 4 — Minimal public surface and explicit exclusions

Public surface (additive):

- `sdk.InvocationIdentity` gains `Kind` and `Strength` strings (empty =
  unknown); `Present()` still means tenant+principal.
- `runtime/ingress.Identity{Tenant, Principal, Kind, Strength}` and
  `IdentityResolverV2`, plus `HandleQueryWithIdentity` /
  `HandleCommandWithIdentity`. The existing `IdentityResolver`, `HandleQuery`
  and `HandleCommand` remain, adapted through `LegacyResolver` (unknown
  assurance).
- `sdk.Spec.RequiredStrength` (exact token; empty = none), copied unchanged
  into `sdk.Registration`. The executor enforces it before the handler: a
  non-empty requirement with missing or unequal invocation strength is denied
  through the existing authorization-refusal path. A hand-built Spec that
  weakens the registered requirement is an internal wiring error, never a
  bypass.

Explicit exclusions: no setter, no second identity store, no authorization
decision, no kernel change, no change to `t1/identity`, no widening of the
Miniapp handoff boundary, no assurance on `Task`/`Item` (async intake owns its
own trust context; their constructors are unchanged).

## Criterion 5 — Authority, enforcement and proof

- **Authority:** the channel adapter (ingress) establishes assurance from its
  own authentication; the runtime installs it into the invocation context; the
  Miniapp reads it. `grants` remains the authorization authority.
- **Affected EX policies:** none. No role/target, capability or boundary
  change.
- **Proof:** assurance reaches the handler through the real executor and
  ingress; the legacy resolver yields empty assurance (never invented); the
  body cannot supply it; the internal context key is unimportable by Miniapp
  code; a contradicting ambient principal still denies (GG-25-2). A Query and
  a Command registered with `RequiredStrength: "oidc"` execute with OIDC
  assurance and are refused with `session` or unknown assurance; the grant
  check still runs independently.
- **Negative/fail-closed:** assurance is optional and distinguishable; a
  non-empty `RequiredStrength` refuses when it is empty or unequal. No
  ordering is inferred between strength tokens.

## Criterion 6 — Correct placement

The accessor belongs to `sdk`; the resolver contract to `runtime/ingress`; the
assurance carrier to `runtime/internal/tenantctx` (internal by construction);
construction to `runtime/execa`. `kernel` is unchanged.

## Criterion 7 — Versioning, compatibility and rollback

- Additive. Existing ingress resolver and handlers keep working with empty
  assurance. Export goldens (`sdk`, `runtime`) are regenerated deliberately.
- Tightening class: none; operations that require assurance enforce it in
  their own policy.
- Rollback: revert; handlers fall back to unknown assurance.

## Criterion 8 — Complete implementation plan

| Item | Location / status |
|---|---|
| SDK identity fields + validation | `sdk/db.go` — DONE |
| Internal assurance carrier | `runtime/internal/tenantctx` — DONE |
| Ingress v2 resolver + handlers | `runtime/ingress/ingress.go` — DONE |
| Runtime projection into SDK contexts | `runtime/execa/execa.go` — DONE |
| Strength requirement in the contract and executor | `sdk/sdk.go` (`Spec`/`Registration`), `runtime/execa/execa.go` (`checkOp`, `requireStrength`) — DONE |
| Tests | `sdk/identity_ctx_test.go`, `runtime/internal/tenantctx/tenantctx_test.go`, `runtime/ingress/ingress_test.go`, `runtime/execa/identity_test.go` |
| Export goldens | `sdk/testdata/exports.txt`, `runtime/testdata/exports.txt` regenerated deliberately |
| Docs | this proposal; v0.2.6 release notes |
| Conformance registration | not a Capability; no `policy/conformance.json` row |
| Evidence | `plans/evidence/v0-2-6/gg-25-3-assurance-v1.log` |

## §A Approval path

1. Proposal submitted UNDER-REVIEW (this document).
2. ADR: no new ADR; additive context projection under API v3.
3. Owner approval: **APPROVED** 2026-12-23 ("go" after the F9 escalation),
   with the constraint that no Oz-specific parallel identity mechanism is
   introduced.
4. Implementation: `sdk` + `runtime/ingress` + `runtime/execa` + tests.
5. Post-merge: the next release manifest is regenerated; Oz consumes it for the Command and
   the `/v1/whoami` flip.
