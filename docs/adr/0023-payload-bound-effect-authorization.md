# ADR-0023: Payload-Bound Effect Authorization

**Status:** Approved by the Owner for implementation on 2026-12-20
(decision R-3) as part of the Agent-Ready and Durable Miniapps plan.
Implementation evidence is recorded in
`plans/agent-ready-durable-miniapps/todo.md`; this ADR claims no test
result of its own. The independent reviewer verifies it.

**Date:** 2026-12-20.

**Target:** `planning/agent-ready-durable-miniapps` (base `87aa301`).

## Context

An effect's K6 idempotency identity is `(tenant, namespace, key)`
(`kernel/idempotency/idempotency.go:38-42`) and its `EffectID` composes
tenant/operation/logical key/record ID/site
(`runtime/internal/ids/ids.go`). Neither carries a digest of the request
payload. A caller that reuses the same business identity with different
input therefore receives the first outcome instead of a rejection: a
silent wrong result. The kernel is frozen (ADR-0010), so a kernel change is
not the first option.

The original plan suggested a "versioned K6 namespace" derivation. That is
rejected here: putting the digest in the key creates a *second effect
identity*, so a changed payload would execute a second provider call
rather than being rejected. It converts a wrong-outcome bug into a
duplicate-effect bug.

## Decision

1. **Canonical request digest.** `ids.RequestDigest(v)` hashes the JSON
   encoding of the request under the versioned domain
   `miniapp.effect-request.v1`, using the existing framed hash
   constructor. `encoding/json` is deterministic for Go values (struct
   field order, sorted map keys, shortest round-trip numbers). Values JSON
   cannot represent fail closed.
2. **Bind at the existing authorization linearization point.** The digest
   is passed to `fx.AuthorizeAttempt` and recorded in the runtime-owned
   `miniapp_effect_attempt_authz.request_digest` column (migration
   `runtime/fx/migrations/000005_request_digest.sql`, ADR-0021's table).
3. **Reject conflicts, never replay them.** Inside the authorization
   transaction, an existing non-empty digest for the same
   `(tenant, namespace, op_key)` that differs from the incoming digest
   denies the attempt (`ErrAttemptDenied`) before any provider call.
4. **Legacy rows stay readable.** Rows written before the column carry
   `''` and never conflict.
5. **Unencodable request = hold.** The driver records `tryUnknown` with
   zero-send evidence rather than sending an unbindable request.

## Intent vs letter

- The K6 key and `EffectID` are unchanged. The conflict is rejected by
  authorization evidence, not by inventing a new identity.
- The authz row still carries no lease, adopt, fence or result; K6 and the
  journal continue to gate execution. The new read is an authorization
  input inside the same transaction (grant rows are already locked there),
  not an ownership/lifecycle read of the kind ADR-0021 forbids without a
  new amendment. This ADR records the additional enumerated read purpose.
- Kernel and `t1/` authorities are untouched.

## Consequences

- Identical payloads replay the recorded outcome; different payloads under
  the same identity are rejected with zero provider calls.
- Existing journal/authz history remains readable.
- The property is proven on Docker PG18, including the `-race` lane.
- If evidence ever shows the runtime layer cannot close the gap, F-3
  escalates a kernel proposal with that evidence; it is not worked around.

## Rejected alternatives

- **K6 namespace/key change:** duplicates the effect instead of rejecting
  the conflict.
- **Kernel digest column or journal payload digest:** frozen; requires the
  ADR-0010 escalation process and demonstrated irreducible gap.
- **Accepting the residual:** a silent wrong outcome under a reused
  identity is not an acceptable durable-business guarantee.

## R5 amendment (2026-12-21): concurrency, legacy scope, digest contract

Independent review R5 found the sequential check non-atomic across
principals and the legacy exception open-ended. All three are corrected:

### R5-F01: identity serialization

The conflict check alone is racy: two principals with different grant rows
can authorize conflicting payloads concurrently. `AuthorizeAttempt` now takes
a transaction-scoped advisory lock on the identity
(`pg_advisory_xact_lock(hashtext(tenant||"\x1f"||namespace), hashtext(op_key))`)
**before** grant validation and the digest read, held until commit/rollback.
The grant-row `FOR UPDATE` remains the linearization point against revocation;
lock order is uniformly identity → grant. Hash collisions can only
over-serialize, never authorize a wrong payload.

### R5-F02: legacy compatibility is explicitly bounded

`legacy` marks rows created before payload binding, enforced by
`CHECK ((legacy AND request_digest = '') OR (NOT legacy AND request_digest <> ''))`.
A new attempt always carries a non-empty digest; an empty incoming digest is
denied and writes nothing. **Grandfathering is explicit:** a historical row's
original payload was never recorded, so full payload-conflict protection is
NOT claimed for those identities. They remain readable; new attempts bind
normally.

### R5-F03: what the digest identifies

The digest identifies **canonical JSON payload bytes, not Go type identity**.
This is intentional for the effect identity contract: schema and type
compatibility remain the contract/wireschema authority, not the request
digest. Consequences are documented rather than hidden:

- two distinct Go types with identical JSON share a digest (they are the same
  business payload);
- `nil` and an empty slice differ, which can produce a false conflict. This is
  the safe direction: it denies or conflicts, and can never record a wrong
  effect.
