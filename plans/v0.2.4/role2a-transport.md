# Role 2a Sprite→Core turn transport — design note (V24-P2-01 / GG-24-3 draft)

- **Status:** design for v0.2.4; generic channel-adapter contract NOT approved (OD-24-06).
- **Owner packages:** Core side `runtime/agentchannel` (runtime module); Sprite side: none (opaque HTTP).
- **Growth Gate:** GG-24-3 remains a draft. This note defines the narrow Sprite turn transport only; it is not the Slack/API/CLI/MCP channel contract.

## 1. Trust model

| Party | Holds | Never holds |
|---|---|---|
| Core (Role 2b) | Signing keyring, tenant/principal resolution, grants, `fx`, approvals, receipts | - |
| Sprite (Role 2a) | One opaque turn token, its scoped task inputs | Signing key, DB handle, provider credentials, business authority |

The Core **mints** the token before dispatching a turn. The Sprite only **presents** it back on its callback. A compromised Sprite can replay or leak its own token (bounded by expiry, audience and one-time use); it cannot mint one. This is deliberately weaker on the Sprite side than a signing client would be, and stronger overall.

The token is delivered out-of-band per turn (managed session / projected environment via `agentenv`), never in a request body and never from model output.

## 2. Token

Compact format: `v1.<kid>.<base64url(claims)>.<base64url(HMAC-SHA256(secret, "v1.<kid>.<claims>"))>`.

Claims: `v`, `jti`, `tenant`, `principal`, `aud`, `sprite`, `operation`, `auth_strength`, `iat`, `exp`.
Validation: version, non-empty identity fields, `now < exp`, bounded TTL (max 10m), clock skew 60s, exact audience match, sprite non-empty.

Keyring: one current key plus previous keys for rotation; verification selects by `kid` and compares in constant time. Unknown `kid` fails.

## 3. Core verification

1. Parse the strict `Authorization: Bearer` header (no query parameter, no body identity).
2. Verify signature/expiry/audience/claims.
3. Claim the `jti` through K6 (`kernel/idempotency`, namespace `agentchannel/turn`, tenant-scoped, short TTL): a second presentation is refused as a replay. No second replay store.
4. Return `(tenant, principal)` from verified claims only. `runtime/ingress.IdentityResolver` consumes it; `grants`/`fx` still decide authorization afterwards. The token is authentication, not authorization.

## 4. Explicit exclusions

- No approval-delivery mechanism (deferred with GG-24-3).
- No Slack/API/CLI/MCP adapters.
- No scope/audience entitlement algebra (GG-24-2 draft).
- No signing key in Role 2a code; no new SDK import for Role 2a Miniapps.
- No second identity store, no new kernel primitive, no `t1/` change.

## 5. Verification matrix

| Row | Requirement | Test |
|---|---|---|
| V24-T01 | Mint→verify round trip preserves claims | hermetic |
| V24-T02 | Tampered payload/signature refused | hermetic |
| V24-T03 | Expired / future-issued refused | hermetic |
| V24-T04 | Wrong audience refused | hermetic |
| V24-T05 | Missing identity/`jti`/sprite refused | `TestMintRefusesMissingIdentity`, `TestClaimsRequireTokenID` |
| V24-T06 | Previous key verifies during rotation; unknown kid refused | `TestKeyRotationAndUnknownKid` |
| V24-T07 | Second presentation refused (replay) | `TestReplayRefusedOnce` (memory) + `TestKernelReplayClaimsOnceDB` (PG18 K6) |
| V24-T08 | Resolver ignores body identity and requires bearer | `TestResolverIgnoresBodyAndLoop`, `TestBearerTokenStrict` |
| V24-T09 | Denied by grants after valid token (authn ≠ authz) | Existing proof: `runtime/fx` identity conformance + grants suites. The transport returns identity only and adds no authorization path, so no new row. |
| V24-T10 | Reference loop: N turns propose→call→observe | `TestResolverIgnoresBodyAndLoop` |

## 6. Freeze and governance impact

`runtime/export_freeze_test.go` lists the frozen public runtime packages. `./agentchannel` was added deliberately in v0.2.4 (the golden was regenerated and every hunk reviewed): it is the minimal Sprite turn transport, not the general channel contract. Any further public surface needs the same deliberate amendment, recorded in the v0.2.4 release notes and framework contract.

## 7. Residuals

- Hosted Sprite proof is owner-terminal (NOT RUN until executed).
- Approval delivery is not implemented.
- The Sprite-side loop is a reference harness, not a production agent product.
- Signing-key custody (KEK/secret source) is a deployment concern; the framework only requires a 32-byte secret from the approved secrets mechanism.
