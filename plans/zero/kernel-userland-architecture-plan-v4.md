# Miniapp Studio Kernel Architecture — Plan v4

Targeted scope correction per prompt59 (Senior Director
recommendation + Project Owner decision). [v1](kernel-userland-architecture-plan-v1.md),
[v2](kernel-userland-architecture-plan-v2.md), and
[kernel-userland-architecture-plan-v3.md](kernel-userland-architecture-plan-v3.md)
preserved unchanged. Design-only; no implementation authorization.
Addresses `plans/adv_review_kernel_userland_connectors.md` at the
correct architectural layer (§8).

## 1. Purpose, scope, and binding architecture decision

**Purpose:** define the Studio Kernel — the platform's core
authority — with stable minimal contracts, explicitly bounded so it
neither absorbs userland complexity nor claims enforcement it does
not possess.

**Binding decision:** the kernel owns core platform authority
(§2). Provider connectors, Fly configuration, Composio design,
generic Miniapp clients, endpoint/egress policy, integration test
calls, canaries, quotas, Miniapp receipts, and runtime refresh
mechanics belong to the Miniapp implementation and its userland
architecture (§7). No section of this plan designs them; §7 names
the proofs userland owes instead.

## 2. Kernel responsibilities and explicit non-responsibilities

The kernel owns (each anchored to in-tree contracts verified
2026-12-02, or marked **[NEW]** as to-be-built):

- Identity and tenant boundaries: `server/middleware.go:TenantOf`
  (HTTP session identity), `store/tenant.go:TenantOf` (tx scope),
  RLS `app.tenant_id` policies, `studio.operators` / `studio.sessions`.
- Authentication of Studio actors and platform workloads: operator
  login sessions, service framework credentials, workload identity
  issuance (binding identities to tenants; see §3).
- Core authorization policy and decisions: deny-by-default
  evaluation over grant records (§3); unknown = refused.
- Platform-level grants and lifecycle: **[NEW]** grant schema
  (§3) — no Miniapp-capability grant table exists today
  (`capability_snapshots` is display-only by construction and
  grants nothing); revocation follows the broker pattern
  (`broker/store.go:Revoke`, versioned `markRevoked`).
- Admission and execution governance within Studio authority:
  deploy/provision-time checks (the `Admit` pattern); execution
  governance only over Studio-operated steps.
- Miniapp lifecycle and platform-controlled transitions:
  `fly/lifecycle.go` single-controller precedent (G13).
- Authoritative server-side audit: `receipts.Emitter.Emit/EmitTx`
  on trusted server paths; journal/lease spine (`orch/`).
- Security invariants within the kernel boundary: RLS FORCE,
  least-privilege role grants with parity tests, secret hygiene.

The kernel does **not** own: provider connectors, catalogs, or
credentials; Fly Connector configuration or enforcement mechanics;
Composio architecture or account isolation; generic Miniapp clients
(`Discover`/`Invoke`), capability mappings, or endpoint
restrictions; egress policy; integration test calls, health
canaries, quotas, or spend controls; Miniapp-side receipts or
telemetry; runtime authorization refresh mechanics. These are
Miniapp implementation responsibilities (§7).

## 3. Core contracts

Contracts are minimal, stable, and provider-agnostic. Field details
are illustrative; exact shapes land with implementation.

- **Identity:** the kernel issues authoritative platform identities
  for actors (operators, services) and workloads (Minis as platform
  principals, distinct from any provider/runtime identity), each
  bound to exactly one tenant at issuance. Bindings are recorded,
  auditable, and revocable. How a Miniapp maps platform identity to
  runtime/provider identity is userland's proof obligation (§7).
- **Tenancy:** tenant is the isolation boundary. All kernel state is
  tenant-keyed under RLS; every kernel check derives tenant from
  the authenticated identity, never from caller-supplied fields.
- **Authorization:** deny-by-default over grant records. A grant
  names subject (platform identity), object (opaque capability
  reference — the kernel attaches no provider semantics),
  operation names (opaque strings), optional expiry, and lifecycle
  state (`pending` → `active` → `revoking` → `revoked`; only
  `active` authorizes). Unknown/expired/non-active = refused.
- **Admission:** deploy/provision-time verification that requested
  capabilities are granted and active; refusal is terminal for that
  deployment until grants change. Admission re-verifies, never
  caches across decisions.
- **Lifecycle:** platform-controlled Miniapp states with authorized
  transitions only (provision → admit → run → suspend → retire);
  each transition is an audited kernel decision; terminal states
  are irreversible.

## 4. Trust boundaries and enforcement guarantees

One distinction governs everything below:

**The kernel enforces only authority and actions that pass through
its own trusted enforcement boundary** — server-side code paths it
operates, over state it controls.

| Decision | Enforced by | Mechanism |
|---|---|---|
| Grant existence/scope/expiry/lifecycle | Kernel, per decision | Committed grant rows; no caching beyond request scope |
| Admission of a deployment | Kernel, at deploy/provision | `Admit`-style re-verification |
| Revocation of kernel authorization | Kernel, at record time | Durable deny (see §5), no provider dependency |
| Lifecycle transitions | Kernel controller | Single-controller state machine + audit |
| Audit completeness of the above | Kernel, server-side | Emitter/journal writes on the deciding path |

The kernel makes **no claim** over Miniapp-initiated external
provider calls, their authorization at the provider, their
credentials, or their effects. It issues identities, records
grants, and audits its own decisions; the Miniapp implementation
proves its runtime cannot bypass its own enforcement (§7).

## 5. Revocation, freshness, and audit within kernel scope

- **Revocation:** revoking a grant durably denies all subsequent
  kernel-authorized actions and admissions referencing it, effective
  at record-commit time, with **no dependency on any external
  provider being available**. State machine: `active` → `revoking`
  (denied immediately) → `revoked` (terminal). This guarantees
  nothing about an already-running Miniapp's external provider
  access — cutting that off is a userland enforcement obligation
  with its own proof (§7, demand 2).
- **Freshness:** kernel authorization reads committed grant state
  per decision; no grant cache may outlive its request scope; no
  stale snapshot may authorize. Maximum staleness of a kernel
  decision is therefore zero by construction (read-your-commit).
  Runtime-side refresh/caching mechanics are userland's (§7).
- **Audit:** every grant lifecycle change, admission verdict, and
  lifecycle transition emits a server-side record on the deciding
  path (Emitter/journal), containing decision, subject, object,
  policy version, and time — never credentials. Audit completeness
  is a kernel invariant tested per decision type. Miniapp-generated
  receipts are **self-reported telemetry**, not kernel audit, unless
  independently corroborated by a trusted path.

## 6. Kernel independence from userland integrations

§§1–5 above specify no connector, provider, Composio, endpoint,
label, canary, quota, or runtime-client mechanism — the only
occurrences of those words are the §1–§2 exclusion lists naming
what the kernel does not own. Deliberately.
The kernel architecture is valid with zero integrations present:
grants may exist with no consumer, admission may deny everything,
and revocation/audit/freshness hold vacuously. Integrations are
optional consumers of kernel contracts, never kernel dependencies.
Any future kernel change that requires a specific provider
integration to be coherent is by definition out of scope and must
be rejected or relocated to userland design.

## 7. Userland ownership boundary and deferred obligations

The Miniapp implementation owns all of the following. Each item is
OPEN until its named proof exists; nothing here is resolved by v4:

- Provider connectors, catalogs, credentials, and Fly Connector
  configuration/enforcement. Proof owed: enforcement mapping that
  cannot be bypassed, with negative tests per enforcement claim.
- Composio architecture and account isolation. Proof owed: account
  confusion impossible (wrong-account refused AND no direct-call
  path exists or is reachable).
- Generic clients, discovery, capability mappings, endpoint
  restrictions, egress policy, execution paths. Proof owed:
  bypass-impossibility for every restriction claimed.
- Runtime identity mapping (platform identity → runtime/provider
  identity). Proof owed: non-spoofable, non-self-attested binding.
- Cutting off a live Miniapp's external access on revocation.
  Proof owed: revocation effective within a stated bound, tested
  with a live Miniapp, including provider-outage behavior.
- Runtime authorization refresh/forced-update. Proof owed:
  maximum-staleness bound with downgrade analysis.
- Enforcement canaries, test-call contracts, quotas/spend
  controls. Proof owed: canary coverage per connector; per-class
  test-call safety (sandboxing, idempotency, cleanup, cost);
  quota enforcement with noisy-neighbor tests.
- Receipt corroboration. Proof owed: gateway- or provider-side
  cross-check, or receipts stay labeled self-reported telemetry.
- Operational note (accurate characterization): the observed Fly
  Box 200→403 behavior change is an **availability/compatibility
  and enforcement-stability concern**, not evidence of unauthorized
  access. Its monitoring and mitigation belong to the userland
  implementation that consumes the connector.

## 8. Review-demand disposition matrix

All ten demands from `plans/adv_review_kernel_userland_connectors.md`:

| # | Demand | Class | Handling |
|---|---|---|---|
| 1 | Enforcement canary | Miniapp impl | Kernel requires tests/verification of kernel invariants (§9); connector canaries deferred (§7). |
| 2 | Outage-proof revocation; reconcile-most-restrictive | Split | Kernel: durable deny of kernel-authorized actions without provider (§5). Fly-policy writer, drift job, reconcile direction: userland obligations (§7). |
| 3 | Label issuance authority | Split | Kernel: platform identity + tenant binding issuance (§3). Runtime/provider identity mapping proof: userland (§7). |
| 4 | Receipt corroboration | Split | Kernel: server-side audit of kernel decisions (§5). Miniapp receipts = self-reported telemetry; corroboration design: userland (§7). |
| 5 | Quotas/budgets | Split | Kernel: platform admission/resource governance. Provider quotas/spend: userland (§7). |
| 6 | All-no base case | Kernel | Resolved structurally: §§1–6 are connector-free (§6). |
| 7 | Legacy sunset | N/A — no evidence | P1 inspection found no duplicate/legacy kernel authorization path (single session path + complementary service credentials for distinct actors). No sunset invented. Rule recorded: any future duplicate must name its sunset at introduction. |
| 8 | Forced-update/staleness | Split | Kernel: zero-staleness per-decision reads (§5). Runtime refresh mechanics: userland (§7). |
| 9 | Test-call safety | Miniapp impl | Deferred wholesale (§7); kernel grants may carry opaque verification-evidence references with no kernel semantics. |
| 10 | Rename a gateway | Kernel | v4 uses unambiguous Studio-core names throughout and introduces no gateway architecture. "Sprites gateway" appears only in §7/§10 as the external surface userland consumes. |

## 9. Acceptance criteria and future-design conditions

v4 is accepted when: (a) §§1–6 contain no connector/provider/
Composio/endpoint/label/canary/quota design (mechanical grep +
  read-through); (b) every §2 responsibility traces to a §3–§5
  contract or is explicitly marked to-be-built; (c) §5 guarantees
  are falsifiable (deny semantics, freshness bound, audit
  completeness per decision type); (d) §8 covers all ten demands;
  (e) v1–v3 byte-identical.

Any future Miniapp implementation design is accepted only when,
for every §7 item it consumes, it presents the named proof —
adversarially reviewed, with negative tests — and records residual
risks it accepts. Deferred items stay deferred until then.

## 10. Migration and carry-forward notes

- v1 §§1–4 (evidence), §12 (won't-build), §16 (additive migration):
  stand as historical context; the "won't-build" list remains the
  best statement of what neither layer should grow.
- v2 discovery-model correction (S1/S2/S3): carried as context for
  §7 implementers (know which Fly surface you are consuming), not
  as kernel content.
- v3 honesty fixes (operation-subset correction, bypassable-backend
  admission, in-Sprite proof burden, split-brain analysis): carried
  as rationale; their mechanisms moved to §7 as proof obligations.
- The v1 §6.3 grant record shape is superseded by §3's provider-
  agnostic grant contract (opaque object/operation labels, explicit
  lifecycle states).
- All-no scenario is the base case going forward: kernel work
  proceeds with zero integrations; userland tracks attach when
  their proofs land.
