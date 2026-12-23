# QM-inspired extraction dispositions (V24-P3-03)

- **Owner decisions:** OD-24-05 (GG-24-1 approved; GG-24-2 draft only), OD-24-06 (channel/watch/memory/approval-card not approved).
- **Rule:** a candidate is admitted only with demonstrated cross-Miniapp reuse, a minimal contract, security analysis, tests, and a Growth Gate approval. QM is a TypeScript product; only patterns are considered, never code or product UX.
- **Verdict legend:** PROPOSE (Growth Gate submitted) · DRAFT (design only) · DEFER (revisit with evidence) · REJECT (not for v0.2.4).

## 1. Scope/context abstraction (GG-24-2) - DRAFT

| Aspect | Record |
|---|---|
| QM pattern | Mint-only tenant token, `kind:ref` scope algebra, `Principal`, audience-entitlement intersection, `Resolution` context package (`src/tenants`, `src/types.ts`, `src/resolution`, `src/acl`) |
| Studio today | `runtime/internal/tenantctx` (trusted tenant/principal install/verify), `pgutil.InTenantTx`, `grants` objects, `t1/identity`, `kernel/tenant` (K2), `admit/roletarget.go` role vocabulary |
| Reuse evidence | Oz implements `app.oz_scopes` itself; Role 2a needs an audience/provenance carrier. Two candidate consumers, no shared implementation yet |
| Proposed minimal contract (draft) | A read-only `sdk.Scope` value (`Tenant`, `Principal`, `Audience`, `Provenance`) plus ingress construction. **No** grant/policy methods, no tenant minting outside trusted ingress, no new identity store |
| Security analysis required | Prove it cannot become a second authorization authority; audience must not imply entitlement; tenant must come only from ingress |
| Verdict | **DRAFT.** Implement only if two Miniapps confirm need and the owner approves. Grants remains the sole authorization authority |

## 2. Channel adapter contract (GG-24-3) - DEFER until Role 2a proves the seam

| Aspect | Record |
|---|---|
| QM pattern | `Surface` contract + `SurfaceTransport` + turn driver/flow queue + durable delivery with idempotency/provenance + signed-capability envelope + route auth/actor/tenant metadata + approval delivery (`src/surfaces`, `src/delivery`, `src/auth`, `src/api`) |
| Studio today | `runtime/ingress.IdentityResolver` (HTTP only), `grants`, `fx`, Execb approvals, receipts |
| Reuse evidence | Oz wrote its own ingress envelope and Slack adapter; Role 2a transport is the second potential adapter. No shared contract exists |
| Minimal contract direction | Verify (signature/token), map principal, resolve tenant, classify audience, idempotency key, auth strength, approval delivery. A declaration is never a grant |
| Security analysis required | Actor injection by route/body, replay, audience confusion, tenant spoofing, approval delivery spoofing |
| Verdict | **DEFER.** V24-P2 builds the Sprite channel as the first concrete adapter; extract the generic contract only when a second adapter consumes it |

## 3. Sprite lifecycle (GG-24-1) - PROPOSE (implemented behind approval)

See `plans/v0.2.4/gg-24-1-sprite-lifecycle.md`. QM's sandbox-provider boundary confirms the pattern; Studio's existing `fly.Lifecycle`/`SpriteContract` is the owner. Implemented in `fly/lifecycle_checkpoint.go` with pre-effect isolation attestation. **Approved (OD-24-05).**

## 4. Watch triggers (GG-24-4) - REJECT for v0.2.4

| Aspect | Record |
|---|---|
| QM pattern | Durable monitor record + poller, deterministic fire keys via idempotency, wake envelope, trigger → one run queue, leader lease, literal-only pattern matcher (`src/monitors`, `src/triggers`, `src/wake`) |
| Studio today | Class D Flows (`t1/durable` + `t1/river`), signals, waits, timers, K6 idempotency |
| Why reject now | A watch is expressible as a Class D Flow: timer wait → condition step → signal. A reusable helper needs two Miniapps demonstrating it. Adding a `t1` package would also require the locked-catalogue process |
| Revisit conditions | Two Miniapps implement the same watch shape; then propose `sdk` sugar or a runtime helper over existing Flows - never a second scheduler or queue |
| Security notes for any future work | Fire-key idempotency, authority recheck on every fire, untrusted output envelope, no regex language |

## 5. Memory revision abstraction (GG-24-5) - REJECT for v0.2.4

| Aspect | Record |
|---|---|
| QM pattern | `MemoryService` provider seam, provenance (sensitivity + sources + unknown), disclosure algorithm, versioned registry/CAS (`DurableMap`), session WAL. QM's documented `memory_revisions` design is **not present in the code** |
| Studio today | Nothing generic; tenancy/grants/RLS provide the substrate |
| Why reject now | Assistant-shaped only, no Miniapp demonstrates it, and memory policy/disclosure is application-specific and privacy-sensitive. A premature framework abstraction would be hard to un-ship |
| Revisit conditions | Two assistant-shaped Miniapps need the same append-only revision + CAS store; then a library proposal with a disclosure threat model. Never a Studio product feature |

## 6. Approval-card convention (GG-24-6) - DEFER UI; document only

| Aspect | Record |
|---|---|
| QM pattern | Durable pending record + atomic take, exact-request binding, requester-only decision, expiry sweep, grant modes, card as a projection with shown-set hash, stale detection, redaction (`src/core/orchestrator/approvals.ts`, `src/surfaces/approval-cards.ts`) |
| Studio today | Execb Flow approvals + Class A reference policy; `runtime/operator` evidence already exposes approval metadata; Studio has no UI surface |
| Why no code | A card is a presentation of an existing durable record. Adding UI components or a second approval path would violate the canonical-mechanism rule. The useful convention is documentation: show digest, risk, policy, expiry and satisfied controls, and never let the card decide |
| Verdict | **DEFER.** Document the convention; revisit only when a UI-bearing Miniapp needs shared metadata types |

## 7. Summary

| Candidate | Verdict | Growth Gate |
|---|---|---|
| Sprite lifecycle | PROPOSE → approved, implemented | GG-24-1 APPROVED |
| Scope/context | DRAFT | GG-24-2 not submitted for implementation |
| Channel adapter | DEFER after Role 2a | GG-24-3 not submitted |
| Watch triggers | REJECT v0.2.4 | GG-24-4 not submitted |
| Memory revisions | REJECT v0.2.4 | GG-24-5 not submitted |
| Approval-card convention | DEFER UI; document | GG-24-6 not submitted |
