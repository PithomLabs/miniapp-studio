# Broker Integration Deferral (PH3-05, R-6)

- **Status:** DEFERRED by the approved R-6 conditional (recorded 2026-12-21).
- **Scope:** whether `studio serve` constructs the existing credential broker now.

## 1. Current state (evidence)

| Item | State |
|---|---|
| Broker implementation | Library complete: KEK-sealed refresh tokens, tenant/provider-bound AEAD, lease mint/consume/revoke (`broker/store.go`, `broker/crypto.go`, `broker/kek.go`) |
| Documentation | `docs/broker.md` (tables, lifecycle, deliberate non-surfaces) |
| Server wiring | **Absent**: `studio serve` does not construct a broker |
| Alternative custody in use | Secrets registry/loader with 0600 files and redaction (`secrets/`); MCP keyring stores only hashes (`mcp/auth.go`); connector boundary keeps provider credentials out of agent code |

## 2. Decision

Defer server wiring. The approved R-6 option permits an explicit deferral with residual risk; no deployment currently requires broker-issued leases, and wiring it without a real consumer would create unverified security surface at the end of the Phase 3 scope.

## 3. Residual risk (explicit)

- There is **no end-to-end lease issuance, rotation or revocation service**; custody remains library-level plus the existing secrets path.
- Operators needing provider refresh-token custody must use the current secrets/connector mechanisms until the broker is wired.
- This deferral must be revisited before any deployment that depends on broker leases; it is not a permanent dismissal.

## 4. Non-claims

- This does not claim the broker is active.
- It does not claim provider credentials are broker-managed in production.
- What is true: no raw provider credentials are exposed to browser agents or Role 2a code through a broker path, because no such path exists; credential exposure remains governed by the secrets and connector boundaries already reviewed.

## 5. Next action if revisited

Wire the broker in the serve dependency graph, bind a KEK source through the approved secrets mechanism, add lease-scope and no-plaintext-at-rest tests, and run them on the PG18 lane. That is a separate approved change, not implied by this deferral.
