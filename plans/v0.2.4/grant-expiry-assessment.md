# Grant-expiry assessment (V24-P1-06)

- **Owner disposition:** OD-24-03 / PH4-D3 - preserve the decision-layer decision unless executable evidence demonstrates an actual authorization bypass.
- **Baseline:** v0.2.3 (`754ed6a`), worktree `studio-v0.2.4-impl`.
- **Verdict: PH4-D3 PRESERVED.** No automatic bypass exists. One host-lifecycle residual is recorded.

## 1. What is enforced where

| Layer | Mechanism | Evidence |
|---|---|---|
| Canonical grants | Expiry enforced on database time at activation and evaluation; lapsed grants deny as `DeniedExpired` | `grants/grant.go` (`Activate`, `Evaluate`); `grants/migrations/000001_grants.up.sql:112` (`expires_at TIMESTAMPTZ`) |
| Effect authorization projection | `miniapp_effect_grants` carries `revoked_at` and `version`; **no expiry column** | `runtime/fx/migrations/000001_fx_authz.sql:12-20`; `runtime/fx/grantstore.go` (`checkTxVersioned` reads only `revoked_at`/`version`) |
| Owner decision | "KEEP AT THE DECISION LAYER. `miniapp_effect_grants` has no expiry field and none will be invented." | `plans/agent-ready-durable-miniapps/decisions.md` (PH4-D3, Owner 2026-12-21) |

## 2. Is there an executable bypass?

A bypass requires an automatic path by which an expired canonical grant keeps or renews authorization. There is none:

1. The projection is written only by explicit host calls - `GrantStore.Grant(tenant, subject, object, operation)` and `GrantStore.Revoke(...)` - which take no canonical grant ID and no expiry. No framework code copies `studio.capability_grants` into `miniapp_effect_grants`.
2. `fx` authorization reads only the projection row (`checkTxVersioned`), so it cannot see canonical expiry - but it also never claims to.
3. Therefore an expired canonical grant does not *automatically* authorize anything. The projection is a separate Miniapp-userland authority whose lifecycle the host owns.

## 3. What is genuinely residual

Once a projection row exists, its lifetime is independent of the canonical grant's expiry. A host that mints a projection and never revokes it can authorize work after the canonical grant lapsed. This is a **host-lifecycle obligation**, not a framework bypass, and the reference store is explicitly adoptable or replaceable (`runtime/fx/grantstore.go` header).

Residual **R-24-07**: effect-grant projection lifetime is host-owned; canonical expiry does not propagate. Mitigation for hosts: revoke projections when the canonical grant expires or is revoked, and never mint without a current canonical evaluation.

## 4. Why no code change now

Adding `expires_at` to the projection would reverse an explicit owner decision without the required evidence, and would not by itself close the host obligation (a host could still mint a projection with a far-future expiry). A future Growth Gate may propose an optional expiry parameter on `GrantStore.Grant`; that is a public-contract change and is not authorized in v0.2.4.

## 5. Executed evidence

`task dev:test:focused PKGS='./grants/...'` on disposable Docker PostgreSQL 18:

```
local gate: pass=22 fail=0 skip=0 pkgs=1 duration=5s
proof: plans/evidence/test-overhaul/localgate-20261222T103153Z-p189661/proof.json (exit 0)
```

Includes `TestGrantExpiryDB` (expired activation refused; lapsed active grant denies; future expiry allows) and the v0.2.4 authenticated-actor DB tests.
