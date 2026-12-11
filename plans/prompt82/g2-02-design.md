# G2-02 — Mint-caller design and Role 2b Effect-boundary wiring

**Status:** DESIGN (prompt9 §11–12). No code in this package is implemented
by this document. Every interface shown is **PROPOSED** unless marked
**(existing)** with a `file:line` citation.
**Baseline:** `vision/v02-impl` @ `8cd3729` (after R-01/R-06 `1596a3e`,
R-05 `f5baa7c`, R-02/R-03 `8cd3729`).
**Governing plan:** V3 (`plans/prompt82/v3_plan.md`) §§12–13, 19 cards
G2-02…G2-09. Handoff brief: `prompt9.md` §§11–12.

> **AMENDMENT (2026-12-11, prompt10 review `adv_review_prompt10.md`
> findings N-01/N-02 + owner safeguards at prompt11 adoption):**
> §B steps 5–9 re-placed — Mint/Consume move **inside
> `oneProviderTry`**, once per send, after `AuthorizeAttempt` +
> budget; §C.2 binding derivation pinned to `call.Cap.Ref().ID` /
> `call.Decl` / `tenantctx` (never request payloads); three Mint
> crash windows made explicit (§B/§F) with the invariant that
> lease consumption is never journal proof of provider contact;
> N-06/O-02 recorded as a binding implementation-card
> prerequisite (§H/§I). Focused independent re-review of this
> amendment is the prompt11 checkpoint before implementation.
> Original baseline text below is amended in place; pre-amendment
> wording survives in commit `bd47c04`.

## 0. Source-integrity note (missing evidence)

V3 §12 cites `c4-credentials-v1.log` as the full C4 source. **That file
does not exist in this repository** (verified: no path in any worktree,
`git log --all --full-history` empty). Verified substitutes used here:
V3 §12 text itself (`v3_plan.md:189-209`), originating requirement
`prompt4.md:330-350` (per-credential field list), prompt8 §G, and
prompt9 §§11–12. The 7-row matrix semantics below come only from those
texts; no per-row fields were invented from the missing log.

**C4 model (verified semantics, V3 §12:191-209):** principal ×
credential × target are distinct authorization dimensions. Rows:
(1) local test roles; (2) Neon 2b role; (3) 2a model Connector;
(4) 2b business Connections; (5) Connector mgmt creds — trusted
deployer ONLY; (6) Fly infra creds — deployer-only; (7) 2a callback
capabilities. Fly Connectors are preferred mediation only where
verified (Sprite verified; Machine GAP-1 assume-negative → 2b path =
grants/broker/secrets). Broker/grants/lease tables live in the
**Miniapp's own DB**; framework = shapes + store logic over injected
pool. Declaration ≠ grant: at invocation the trusted authority
resolves principal+tenant, then checks grant, resource scope,
expiry/revocation, budget, business authorization. No valid grant =
deny. No parallel registry.

---

## A. Current-state source audit (verified behavior)

### A.1 Broker (`broker/`) — credential authority, no caller

- **Mint (existing)** `broker/store.go:133`:
  `Mint(ctx, tenant, provider, capability, intentHash, ttl, singleUse)
  (leaseID, access string, expires, err)`. Validates non-empty
  tenant/provider/capability, `intentHash` hex64 **format only**
  (`store.go:23,137` — never tied to an Effect/request digest),
  `0 < ttl ≤ 1h`. **No principal/role, grant, target, connection,
  Effect/logical-key, or budget input.** Returns plaintext access
  token (in-memory); lease row finalized after exchange under
  credential-row lock (`store.go:172-198`); revocation/version
  change between exchange and finalize → `ErrCredentialSuperseded`,
  token discarded.
- **Resolution (existing):** `refreshFor` (`store.go:367-391`) exact
  match `WHERE tenant_id=$1 AND provider=$2` on
  `studio.broker_credentials` (PK `(tenant_id,provider)` —
  `broker/migrations/000001_broker.up.sql:27`). Sealed AES-256-GCM,
  AAD=`tenant\x00provider` (`crypto.go:62-86`). One credential per
  (tenant,provider); no scopes/capability/target on the row.
- **Exchange (existing):** single injected `Exchanger`
  (`exchange.go:20-22`); `HTTPExchanger` is one fixed
  endpoint+client for all providers (`exchange.go:28-119`, comment
  admits per-provider registry is future work). No production
  `HTTPExchanger{}` construction exists.
- **Consume (existing, optional):** `Consume(ctx,tenant,leaseID,
  capability,intentHash)` (`store.go:214-253`) — atomic single-use
  gate re-checking capability/intent/expiry/credential-version.
  Nothing forces a Mint caller to Consume.
- **Revoke/Enroll (existing):** `Revoke` (`store.go:260-296`) locks
  row, sets `revoked_at`, bumps version → future Mint refused,
  unconsumed leases die at Consume; **already-issued tokens and
  in-flight provider calls unaffected** (≤1h TTL residual, GAP-2/3).
  Rotation today = re-`Enroll` (upsert, version bump, un-revoke).
  Single KEK, no dual-read/re-seal (`kek.go`, `crypto.go`).
- **Callers: ZERO production.** Tests only (`broker/db_test.go`).
  `cmd/studio/devbroker.go:150,181,212` uses Enroll/Revoke/Leases
  with nil exchanger; header states "deliberately NO broker-mint
  verb". Canonical owner: the broker package itself; pool injected
  by host (app-owned DB, RLS forced).
- **Budget seam (existing):** `broker.CheckBudget` wired into fx
  pre-send (`runtime/fx/budget.go:45`, `fx.go:611`);
  `RecordSpend` has **zero production callers** ("lands with the
  G2 Mint path", `broker/budget.go:7-8`).

### A.2 Grants (`grants/`) — canonical, unwired to Mint

- `Store.Evaluate(ctx, tenant, subjectType, subjectID, object,
  operation)` (`grants/grant.go:474-545`): existential allow iff an
  `active`, unexpired (DB clock) `studio.capability_grants` row
  covers (subject, object, op) **and** the definer oracle
  `studio.grant_subject_check` passes (subject active, tenant-local;
  `service` subjects refused). Typed denials
  `no-grant|state|expired|subject` (`grant.go:56-61`).
- Lifecycle (existing): `Request` (pending, oracle-checked) →
  `Activate` (single-use ceremony) → `Revoke` → `Settle`
  (`grant.go:212-465`). `created_by` is asserted, not authenticated.
- **Mint never calls Evaluate; broker `capability` is never mapped
  to grant (object, operation); grant revoke does not retire
  leases and vice versa.** Zero production callers of any grants
  verb except migrations in `cmd/studio/devtestlocal.go:619,633,652`.
- Second vocabulary (existing): `fx.GrantStore` over
  `miniapp_effect_grants` (`runtime/fx/grantstore.go:49-103`) is the
  Effect-boundary gate actually wired in `fx.Execute`, tenant taken
  from trusted `tenantctx` (`grantstore.go:110`). G2-02 must
  reconcile, not merge silently (see §C.4).

### A.3 Connector / adapter surface — no registry, no injection

- `connector.Registry.Resolve(ctx,id)(Connection,error)`
  (`connector/registry.go:22-24`); **only implementation is
  `FakeRegistry`** (`registry.go:39-58`). Zero production callers.
  `Connection{ID,Provider}` metadata only, never credentials.
- `connector.Descriptor` (`descriptor.go:78-119`): data-only contract
  (ID, APIVersion, roles incl. `role-2a|2b|ui-edge|operator`,
  `Grants` string, `EffectClass`, `Targets`, outcomes/policy).
  Roles/Targets are **never consulted** at Mint/Consume today.
- `fly.ConnectorClient` (`fly/connectors.go:21-35`) is the Fly
  **management plane** (org Bearer token; `CreateCustomAPI` ships
  raw tokens *to Fly*). It is not a broker→adapter handoff and has
  no lease/expiry linkage → G2-04 territory, untouched here.
- Real provider transport: `sdk.Connection.Do` /
  `fx.Conn.Do` (`sdk/refs.go:157-190`, `runtime/fx/conn.go:86-155`):
  pinned origin, no redirects, caller credential headers blocked
  (`conn.go:75-78`), and explicitly **no credential injection**
  ("Credential INJECTION from tenant bindings is AP1-B scope",
  `conn.go:6-9`). Mint's access string currently has nowhere to go.
- Spec `connection` fields are opaque IDs validated non-secret
  (`spec/types.go:309-315`, `spec/validate.go:273-282`) resolving to
  nothing at runtime today.

### A.4 Effect boundary (`runtime/fx`, execa/execb) — the wiring point

- Effect identity (existing): `ids.EffectID(tenant, op, logicalKey,
  site, recordID)` (`runtime/internal/ids/ids.go:119-125`, framed
  SHA-256 `miniapp.effect.v1`); captured from Job `Spec.LogicalKey`
  at `runtime/execb/execb.go:283-313`, resolved per-invoke `:359`.
- Dispatch certainty (existing): `fx.Execute` → `dispatchGate`
  (`fx.go:215`, `dispatch.go:308-337`) claims `not_dispatched →
  dispatching` via CAS before engine handoff; `finishDispatch`
  (`dispatch.go:345-358`) marks `dispatched`, or `unknown` on mark
  error. Journal effect keyed by same triple
  (`kernel/minirun/effect.go:98-137`; states
  `kernel/journal/journal.go:36-40`).
- Reconciliation (existing, no production caller):
  `ReconcileDispatch` (`dispatch.go:390-456`) journal-verdict exits;
  Dispatching hold self-edge landed R-05 (`f5baa7c`). Production
  wiring remains G4 (D-02).
- Trusted principal source (existing): `tenantctx.Install(ctx,
  tenant, principal)` (`runtime/internal/tenantctx/tenantctx.go:29`),
  verified at Execute entry (`fx.go:175-178`). The **host** (Role 2b
  process) installs it from its authenticated ingress; today the
  executing host code is the Miniapp's own 2b binary built by the
  app author against execa/execb Hosts. Agents never install it.
- Budget check pre-send exists (`fx.go:611`); spend recording does
  not (A.1).

### A.5 Configuration secrets ≠ broker credentials (O-01, resolved)

`t1/config` `Snapshot.Ref()` returns the **raw loaded env value**
(`config.go:135-137,253-256`), post-R-01/R-06 wording corrected
(`1596a3e`). It is not resolvable by the broker, must never be
logged/serialized (formatters now Redacted-only), and plays no
role in Mint resolution. Config *does* legitimately supply
non-secret binding inputs (provider/connection IDs, capability
IDs) via declared fields — those are identifiers, not credentials.

### A.6 Gaps summary (design must close or defer explicitly)

1. No trusted-caller type; tenant is a raw string to Mint.
2. Mint↔grant check unwired; capability unchecked against scopes.
3. Credential selection `(tenant,provider)` only; no connection/
   target/scope binding; `intentHash` unbound to Effect.
4. No Effect association, ordering, or fencing in Mint; Mint is
   non-idempotent (fresh exchange per call, no intent uniqueness).
5. No adapter custody path (no injection hook; raw token returned
   to caller).
6. Single-exchanger provider selection; no real `Registry`.
7. Revocation gaps: grant ⊁ lease; in-flight unaffected; KEK
   rotation unsupported; Exchange discards provider-rotated
   refresh tokens (next Mint may spuriously auto-revoke,
   `store.go:152-161`).
8. Audit: success receipts atomic but attribution hard-coded
   (`local-operator`, `store.go:69`); most Mint failures emit none.
9. Mint path budget: `RecordSpend` never called in production.

---

## B. Trust-boundary sequence (PROPOSED wiring, existing primitives)

```
Role 2a (Sprite)                Role 2b Core (Machine)              Broker (in-DB)        Provider
      │  API v3 request              │                                    │                    │
      │─────────────────────────────▶│ 1. ingress: host authenticates    │                    │
      │   (proposal only; no creds,  │    principal; tenantctx.Install    │                    │
      │    no Mint authority,        │    (trusted host code only)        │                    │
      │    no target/grant choice)   │ 2. resolve operation from         │                    │
      │                              │    registered site (admission-     │                    │
      │                              │    checked declaration)            │                    │
      │                              │ 3. binding derivation (N-02):   │
      │                              │    CapabilityID :=               │
      │                              │    call.Cap.Ref().ID (canonical; │
      │                              │    call.CapID must match if set),│
      │                              │    Operation := call.Decl.Name,  │
      │                              │    provider/target := approved   │
      │                              │    engine-side binding or FAIL   │
      │                              │    CLOSED (→ G2-08); tenant/     │
      │                              │    principal := tenantctx        │
      │                              │ 4. grants.Evaluate(tenant,        │
      │                              │    principal, capability, op)    │
      │                              │    + fx.GrantStore gate (inner,  │
      │                              │    AuthorizeAttempt per try)     │
      │                              │ 5. dispatchGate CAS claim       │
      │                              │    (existing, Execute entry,    │
      │                              │    fx.go:215 — durable BEFORE    │
      │                              │    attempt loop; NOT re-entered  │
      │                              │    per send)                     │
      │                              │    ┌─ per send: oneProviderTry ─┐│
      │                              │    │ (fx.go:583) after seq +      ││
      │                              │    │ AuthorizeAttempt:596 +       ││
      │                              │    │ budget:611; last gate        ││
      │                              │    │ before Cap.Call:616          ││
      │                              │ 6. intentHash := digest(EffectID,│
      │                              │    seq, tenant, principal,       ││
      │                              │    provider, capability, target, ││
      │                              │    grantVer)                     ││
      │                              │ 7. Mint(tenant, provider,        │
      │                              │    capability, intentHash,       │
      │                              │    ttl, singleUse=true)          │
      │                              │───────────────────────────────────▶│ exchange+finalize   │
      │                              │◀── access token (2b memory only) ──│                    │
      │                              │ 8. Consume(leaseID, capability,  │
      │                              │    intentHash) — same try,       │
      │                              │    immediately before send       │
      │                              │ 9. fx.Conn injects token as     │
      │                              │    trusted header (never caller- │
      │                              │    supplied) ────────────────────┼───────────────────▶│
      │                              │    └─ end per-send ─────────────┘│
      │                              │10. journal outcome +            │                    │
      │                              │    finishDispatch + receipt    │                    │
      │◀── result/receipt (no token, │    (leaseID+credVersion only)   │                    │
      │    no lease authority)       │11. ambiguous → Unknown/hold;    │                    │
      │                              │    ReconcileDispatch (G4-wired) │                    │
```

Trust crossings marked: 2a→2b (proposal crosses; authority does
not), 2b→broker (credential resolution inside 2b trust domain),
2b→provider (authenticated call; token exists only in 2b process
memory between steps 7–9). **Role 2a never receives raw material,
a lease ID, or Mint authority at any step.**

Check placement (prompt9 §11): *admission-time* — declaration,
descriptor role/target/effect-class, site identity (existing admit
+ connector validation). *Runtime, pre-Effect* — steps 2–4
(binding derivation, grant): repeated at invocation, never
inherited from admission. *Existing per-try gates* —
`AuthorizeAttempt` (`fx.go:596`) and budget (`fx.go:611`) run
inside every `oneProviderTry` before any send, retries included.
*Immediately pre-effect* — steps 6–9 **inside `oneProviderTry`,
after those gates, once per send** (N-01): intent binding, Mint
finalize, Consume, injection — the last exits before
`Cap.Call` (`fx.go:616`); any failure here holds with no
provider call for that send. `dispatchGate` (step 5) is
**not** per-send: it claims once at `Execute` entry
(`fx.go:215`), before the attempt loop, exactly as today.

**Per-try / redelivery lease rules (N-01, binding):**

- Each *send* (each `oneProviderTry` reaching step 6) Mints a
  fresh single-use lease and Consumes it in the same try. A
  `tryRetryable` second try follows a definitive
  `OutcomeNotApplied` verdict by construction
  (`fx.go:619-622`, loop continues only on `tryRetryable`
  `:470-472`) — so a fresh Mint for try #2 is safe, and reusing
  try #1's consumed lease is forbidden.
- Redelivery of a held record: reconciled-**NotApplied** exit →
  new lease permitted (new seq, new intentHash). Held
  (Dispatching incl. R-05 hold / Unknown) → **no re-Mint**;
  reconcile/operator verdict first. F-02 re-call gate
  (`fx.go:422-451`) and retention gate (`fx.go:454-460`) run
  before any try and are untouched by this design: a keyless
  possible-prior-send still refuses outright.
- Crash between Mint-finalize and send: see crash windows
  below. Unused leases expire by TTL (single-use rows,
  `broker_leases.expires_at`); no cleanup job is required or
  proposed — expiry + supersede-on-rotation are the whole
  lifecycle. An unused lease is **not** proof of no-send
  (the authz attempt row + F-02 gate are the send evidence).

**Mint crash windows (explicit; journal owns certainty):**

| Failure point | Required behavior |
|---|---|
| Mint succeeded, lease not consumed | Lease expires unused (or supersedes on revoke/rotation); **no provider send**; redelivery governed by F-02/journal, fresh Mint only via reconciled-NotApplied exit |
| Lease consumed, provider call not confirmed | **Hold as uncertain** (`tryUnknown`/Unknown); no automatic Mint or redispatch |
| Provider may have received request | **UNKNOWN**; reconcile before any new attempt |

Invariant: `Consume` proves authorization-to-send only. It is
never journal evidence that the provider was contacted, and
never proof that it was not. Dispatch certainty is decided
solely by journal state + dispatch machine (existing semantics,
R-05 hold leg included).

---

## C. Typed interface proposal (PROPOSED; minimal, existing names reused)

Principle: one canonical caller path inside `runtime/fx` (the
existing Effect boundary). Broker and grants signatures unchanged
in G2-02 scope; enforcement hardening inside Mint is G2-03.

### C.1 Trusted Role 2b Mint caller — `runtime/fx` (new, internal seam)

```go
// PROPOSED (runtime/fx). Implemented by an unexported adapter over
// broker.Broker + grants.Store; constructed ONLY by Role 2b host
// code (execb/execa Host wiring). Never exported to Role 2a:
// the fx package is framework-internal execution machinery and
// admission already denies agent-side imports of broker/fx
// internals (deniedTop, admit/admit_test.go).
type CredentialMinter interface {
    MintForEffect(ctx context.Context, req MintRequest) (MintedLease, error)
}
```

Host wiring: `Driver` gains an optional `Minter CredentialMinter`
field (nil = credentialed classified effects fail closed; safe
synchronous ops unaffected). This mirrors the existing optional
`Grants *GrantStore` / `Budgets` seams (`fx.go:82,125`).

Invocation point (N-01): `MintForEffect` is called **only** from
inside `oneProviderTry` (`fx.go:583`), after `AuthorizeAttempt`
(`fx.go:596`) and the budget gate (`fx.go:611`), once per send.
The same internal helper that Mints also Consumes (§C.3) and
hands the token to injection (§C.5) — no other caller exists,
and no authorized `Mint` result is ever returned to handler or
host code (see §C.2 negative space).

### C.2 Binding types (PROPOSED, `runtime/fx`)

```go
// PROPOSED. MintRequest is assembled INSIDE fx (in oneProviderTry)
// from the bound Call — never by host code, never from request
// payloads. Tenant/principal are READ from tenantctx (installed
// and verified at Execute, fx.go:175-178) and are not fields at
// all. Derivation pinning (N-02):
type MintRequest struct {
    EffectID     string // = call.Key (ids.EffectID, host site registry)
    Seq          int    // per-try attempt seq (nextAttemptSeq, fx.go:589)
    Provider     string // approved engine-side binding only (see below)
    CapabilityID string // = call.Cap.Ref().ID — CANONICAL identity
    Operation    string // = call.Decl.Name (bound declaration)
    Target       string // Decl/host approved binding member only
    ConnectionID string // spec connection opaque ID (identifier, never a secret)
    TTL          time.Duration
}
```

**Authoritative derivation (N-02, binding):**

- `CapabilityID := call.Cap.Ref().ID` — the canonical capability
  identity (already the budget scope at `fx.go:611` and the
  `checkUses` authority at `fx.go:718-729`). `call.CapID` is a
  secondary provenance copy (`fx.go:119-121`): where present it
  **must equal** `Ref().ID`, else fail closed at `Execute`
  entry — no two competing authorities. Empty `CapID` (bare
  driver tests) derives from `Ref().ID`.
- `Operation := call.Decl.Name` (bound declaration,
  `sdk/refs.go:141-148`); `checkDecl` (`fx.go:733-741`) already
  enforces mutating kind + non-empty name at entry.
- `Provider`/`Target`: `CapabilityDeclaration` carries **no**
  provider or target fields (verified, `sdk/refs.go:141-148`).
  Provider identity therefore derives only from the approved
  engine-side binding the host configured for the `Conn`
  (engine-constructed, tenant-bound transport,
  `sdk/refs.go:150-159` → `fx.NewConn`). **Where no approved
  authoritative provider/target binding exists for the bound
  capability, fail closed** — descriptor semantics are deferred
  explicitly to G2-08 (§H), not improvised here.
- Tenant/principal: `tenantctx` only (`fx.go:175-178`,
  `VerifyInstall` against `call.Tenant` before install).
- Request-supplied security identifiers are never trusted for
  any dimension (capability, provider, target, tenant, grant,
  operation).

type MintedLease struct {
    LeaseID           string    // recordable metadata (audit/receipt)
    CredentialVersion int64     // recordable metadata (rotation fencing)
    ExpiresAt         time.Time
    // access token: deliberately NOT a field. It stays inside the
    // fx credentialed-dispatch helper that immediately Consumes
    // and hands it to Conn injection (C.5). No API returns it.
}
```

Negative space, deliberate: no `Tenant`, `Principal`, `GrantID`,
`AccessToken`, or raw-credential fields anywhere in the request/
response — and no setter path by which host or agent code can
supply the derived fields above. Substitution attacks (wrong
tenant/provider/target/capability) fail because every dimension
is re-derived inside fx from `Call` + `tenantctx` at send time:
tenant/principal from `tenantctx`, EffectID from `call.Key`,
capability from `call.Cap.Ref().ID`, operation from
`call.Decl.Name`, provider/target from the approved engine-side
binding or fail-closed. `MintedLease` (below) carries no token
field for the same reason.

### C.3 Intent binding (PROPOSED helper, `runtime/fx`)

```go
// PROPOSED. Binds broker's existing intentHash input to the
// durable Effect AND the per-send attempt sequence, so a lease
// is usable for exactly one send of exactly one try.
func mintIntentHash(effectID string, seq int, tenant, principal,
    provider, capabilityID, target string, grantVersion int64) string {
    // framed SHA-256 (ids-style domain separation, e.g.
    // "miniapp.mint.v1"), hex-encoded — satisfies broker rxHex64.
    // seq = nextAttemptSeq result already used by
    // AuthorizeAttempt in this try (fx.go:589,596): one seq,
    // one send, one lease.
}
```

Placement (N-01): computed inside `oneProviderTry` per send.
The credentialed helper then calls the **existing**
`Broker.Mint(..., singleUse=true)` and — in the same try,
immediately before `Cap.Call` (`fx.go:616`) — the **existing**
`Broker.Consume(leaseID, capability, intentHash)`. Lease reuse
across sends/redeliveries is prevented structurally: every send
gets a fresh `(EffectID, seq)` intent; a redelivery re-enters
`dispatchGate` first and replays/holds without Minting; a
held→NotApplied reconcile exit permits a new seq-scoped Mint;
a `tryRetryable` in-loop retry follows a definitive
NotApplied verdict and Mints fresh (§B rules). A consumed lease
is never presented twice (single-use, broker-enforced).

### C.4 Grant binding (existing evaluator, PROPOSED mapping)

Reuse `grants.Store.Evaluate` unchanged behind a local seam:

```go
// PROPOSED seam in runtime/fx; satisfied by grants.Store.
type grantEvaluator interface {
    Evaluate(ctx context.Context, tenant, subjectType, subjectID, object, operation string) error
}
```

Mapping pinned for implementation (G2-03 may refine the
grant→Connector runtime check semantics, not this round):
`object = CapabilityID` (descriptor ID), `operation = Operation`
(descriptor operation name). Subject/principal from `tenantctx`
(subject type/id installed by 2b host ingress). `fx.GrantStore`
(inner Effect gate) stays as-is and is **not** merged into this
check in G2-02; the two vocabularies are reconciled by G2-03
(grant→Connector) and G2-08 (Capability authorization). Both must
pass; neither substitutes for the other. Denial at either = deny,
no Mint, no provider call, denial receipt recorded (§D).

### C.5 Adapter custody (PROPOSED injection point; NOT implemented here)

`fx.Conn.Do` gains a host-configured trusted injection: the
credentialed helper (same function that called Mint) passes the
access token through a context-scoped, unexported carrier to
`Conn.Do`, which sets the provider auth header itself. Caller-
supplied credential headers remain blocked (`conn.go:75-78`
unchanged). Handler/`sdk.ProviderRequest` never carries the
token; the token's lifetime is one dispatch attempt inside the
2b process. This hook is execution-adapter work: designed here,
implemented under the G2-02 implementation card / G2-09, not in
this design round (owner boundary: no `fx.Conn` change now).

**Boundedness (owner safeguard, prompt11 adoption):** when
implemented, the hook is a minimal internal seam for the
`CredentialMinter` — not a broad execution-API redesign.
Missing required credential authority (no minter configured, no
approved provider binding, Mint/Consume refusal) fails closed
before send. Existing `Conn` behavior for non-credentialed
calls is preserved unchanged.

### C.6 Errors (PROPOSED classification, existing typed errors reused)

Caller maps failures onto the existing broker typed errors
(`broker.go:17-32`: notfound/revoked/superseded/…) and grants
denial kinds (`grant.go:56-61`) into three fx outcomes:
`deny` (authorization/binding failure — terminal, receipt,
no retry), `hold` (uncertain provider outcome / lost CAS —
persist evidence, reconcile-first), `transient` (Mint exchange
failure before any provider contact — safe to re-attempt under a
*new* Effect attempt only via normal redelivery rules; never
blind-replay a consumed lease). No error string may contain a
token, refresh material, or `Snapshot.Ref()` output.

### C.7 Package ownership

| Type/hook | Package | Status |
|---|---|---|
| `Broker.Mint/Consume/Revoke`, tables | `broker/` | existing, unchanged |
| `Store.Evaluate`, ceremonies | `grants/` | existing, unchanged |
| `CredentialMinter`, `MintRequest`, intent digest, `grantEvaluator` seam | `runtime/fx` | PROPOSED (impl card) |
| injection carrier + `Conn.Do` header set | `runtime/fx/conn.go` | PROPOSED (impl/G2-09) |
| `Descriptor` | `connector/` | existing; real `Registry` impl = later card |
| `fly.ConnectorClient` custody | `fly/` | G2-04, this design does not touch |
| `tenantctx` principal install | `runtime/internal/tenantctx` | existing |

No provider SDK enters framework core (`task policy:check` gate
applies to the implementation card; this design adds no dependency).

---

## D. Persistence and transaction boundaries

**App-owned only** (Miniapp Neon via `dbenv.Pool`; framework ships
shapes + store logic, no hosted service — V3 §12 hosting rule):

| Record | Owner | Key contents |
|---|---|---|
| `studio.broker_credentials` | broker tables in app DB | sealed refresh ct, kek_id, version, revoked_at |
| `studio.broker_leases` | broker tables in app DB | lease id, provider, capability, intent_hash, single_use, expiry, credential_version |
| `studio.capability_grants`, ceremonies | grants tables in app DB | subject, object, operations, state, expiry, version |
| `miniapp_fx_dispatch`, journal effects | fx/kernel in app DB | EffectID triple, state, owner, evidence, journal state |
| receipts | kernel receipts in app DB | grant.evaluated / mint outcomes (metadata only) |

**Persistable references:** lease ID, credential version, provider,
capability ID, target identity, grant ID/version, EffectID,
intent_hash, expiry. **Never persisted:** access tokens, refresh
tokens, KEK material, `Snapshot.Ref()` values, provider auth
headers — in Effect payloads, journal entries, dispatch evidence,
receipts, logs, evidence files, or agent-visible responses.

**Ordering (no distributed atomicity claimed):** broker exchange
(provider network) and Neon writes cannot be one transaction.
Durable sequence instead: (1) dispatch claim CAS commits first
(existing `dispatchGate` at `Execute` entry, §B step 5) — the
Effect exists durably before the attempt loop; (2) **inside the
send's `oneProviderTry`** (§B steps 6–9): Mint exchange+finalize
(broker-internal row lock makes revocation linearizable against
finalize); (3) Consume CAS commits; (4) provider call;
(5) journal + finish-mark. Crash between any two steps leaves a
held record whose journal verdict decides replay-vs-redispatch
(`ReconcileDispatch` exits, R-05 hold leg included) — never a
silent double-effect. **Lease lifecycle:** unused single-use
leases expire by their TTL row (`broker_leases.expires_at`),
supersede on credential rotation/revoke at Consume, and need no
cleanup job; expiry is recorded state, not a silent deletion.
`Consume` commits authorization-to-send only — it is not
journal evidence of provider contact (§B crash windows).
**Idempotency:**
EffectID uniqueness (existing) + single-use lease + intentHash
binding; duplicate requests converge at `dispatchGate`, not at
the provider. **Concurrency/fencing:** dispatch CAS state guard +
credential version on lease rows + generation fencing in fx
(existing); a stale-generation caller loses its CAS and holds.

**Audit (design):** every Mint/Consume/grant-denial writes a
receipt in the same tx where the store supports it (grants
emitter exists; broker success receipts exist). Proposed
implementation duty: emit receipts for Mint *failures* too, with
attribution = `tenantctx` principal (replacing hard-coded
`local-operator` on this path — broker-internal change scoped to
the implementation card, flagged here as required, not designed
away). Receipts carry lease ID + credential version + outcome
class; never token material.

---

## E. Authorization matrix

Decision point = invocation-time checks (§B steps 2–9, with 6–9 per-send inside `oneProviderTry`). "Provider
call" is the permission being decided. Evidence = persisted record.

| # | Case | Decision | Enforcement point | Persisted evidence | Provider call? |
|---|---|---|---|---|---|
| 1 | Role 2a requests operation via API v3 | evaluated as proposal only; 2b decides | 2b ingress + steps 2–9 | dispatch record (if admitted to Effect) | only if all pass |
| 2 | Role 2a attempts direct Mint / import of broker | deny (no reachable surface: no caller type outside fx; admission deniedTop for agent packages) | admission + package boundary | admission finding | **no** |
| 3 | 2b principal, no grant | deny | `grants.Evaluate` → `no-grant` | denial receipt | **no** |
| 4 | 2b, expired/revoked grant | deny | Evaluate expiry/state (DB clock) | denial receipt | **no** |
| 5 | Credential of different tenant | deny (`broker_credentials` PK miss; tenant from tenantctx, never request — §C.2 derivation) | Mint lookup (tenantctx tenant) | mint-failure receipt | **no** |
| 6 | Wrong provider for capability | deny | provider re-derived from approved engine-side binding in-try (§C.2); no authoritative binding → **fail closed** (descriptor semantics → G2-08); exact-row miss at Mint | denial/failure receipt | **no** |
| 7 | Credential lacks capability/scope | deny | CapabilityID := `call.Cap.Ref().ID` (canonical; `CapID` mismatch fails closed) vs grant object (§C.4); lease capability recorded; Consume re-check | lease row (if minted) / denial receipt | **no** |
| 8 | Wrong/unauthorized target | deny | target from approved Decl/host binding only (§C.2; absent → fail closed → G2-08); bound into intentHash (§C.3) | denial receipt | **no** |
| 9 | Valid principal×credential×grant×target | allow | all steps | dispatch + lease + journal + receipt | yes |
| 10 | Revoked credential mid-flight | in-flight call completes on already-issued token (≤TTL residual); new Mint/Consume denied | broker Revoke linearization | lease superseded at Consume; audit notes version | already dispatched only |
| 11 | Stale generation / fenced caller | hold/deny at CAS | dispatch CAS state guard; fx generation fencing | dispatch evidence (winner stands) | **no** (loser) |
| 12 | Missing/ambiguous provider outcome | hold as Unknown; reconcile, never blind-redispatch | finish-mark error → Unknown; journal verdict exits | dispatch evidence + journal | **no** until reconciled |

---

## F. Failure and uncertainty matrix

Classification: **deny** = terminal authorization failure;
**hold** = durable park, reconcile-first; **transient** = safe
retry only through normal redelivery (new dispatch attempt, new
lease); **terminal** = recorded final failure.

| Failure | Class | Behavior |
|---|---|---|
| Mint failure (exchange error) | transient | No provider contact yet (failure inside `oneProviderTry` before send → `noSendMarker` class); dispatch record holds Dispatching; redelivery re-enters gate (journal absent → NotApplied exit → safe re-Mint with new seq). Never reuse a half-minted lease. |
| Crash: Mint succeeded, lease not consumed | expire/hold | Lease expires unused by TTL (or supersedes at Consume after rotation); **no provider send occurred via this lease**. Send-evidence question is governed by authz attempt row + F-02 gate + journal, NOT by lease state (§B). Fresh Mint only via reconciled-NotApplied exit. |
| Crash: lease consumed, call unconfirmed | hold (Unknown) | Consumed ≠ contacted: journal ATTEMPTING/UNKNOWN holds; **no automatic Mint or redispatch**. Reconcile verdict decides. |
| Provider may have received request | hold (Unknown) | E.12. Reconcile before any new attempt; new send requires new seq + fresh lease only after exit verdict permits. |
| Missing Connection (no credential row) | deny-config | `ErrNotFound`-class; operator-visible config error, receipt; no retry storm — fix enrollment. |
| Missing credential / wrong provider | deny | As E.5/E.6. |
| Invalid/revoked grant | deny | E.3/E.4. No Mint attempted. |
| Provider auth failure (401-class post-dispatch) | terminal-or-hold per journal | Provider *answered* → journal decides CONFIRMED/FAILED; FAILED replays surface outcome. Auth failure response is evidence, not uncertainty. |
| Provider rate limit (429 post-dispatch) | journal-decided | If attempt recorded → normal journal semantics; retry policy applies at redelivery, budget-checked. Never Mint-spam: each attempt still single-use. |
| Timeout before dispatch certainty | hold | Mark→Unknown path; `ReconcileDispatch` journal verdict decides. |
| Timeout after request may have reached provider | hold (Unknown) | E.12. Blind redispatch forbidden; operator/reconciler resolves. |
| Duplicate worker | CAS loser holds | dispatchGate/CAS `won=false`; journal-keyed idempotence converges. |
| Stale generation | hold/deny | E.11; generation fencing at fx layer. |
| Worker cancellation | hold | Cancel before Consume → lease expires unused (single-use, TTL); cancel after provider send → journal-decided. |
| Process restart (2b) | hold → reconcile | Dispatching record + journal survive in Neon; restart resumes via gate/reconcile, leases in DB rows. |
| Sprite suspend/wake (2a) | n/a to authority | 2a holds no state that matters; proposal redelivery is safe by EffectID/journal idempotence. |
| Neon tx failure | fail-closed hold | No commit → no claim → no provider call. Errors surface as hold with cause (never treated as success). |
| Unknown provider outcome | hold | E.12; R-05 hold leg persists evidence (owner+verdict). |
| Credential rotation/revocation during execution | version-fenced | Mint finalize + Consume check `credential_version` (existing); in-flight provider call residual ≤ TTL (E.10, GAP-2/3 → G2-05). Rotation = re-Enroll bumps version; old unconsumed leases supersede. |

Retry invariant stated once, binding everywhere: **Unknown never
means retry immediately** — it means hold until a journal verdict
or operator decision exits it (existing machine semantics).

---

## G. Test plan (implementation card; lanes per AGENTS_TODO §2.2)

**Hermetic (unit, fake minter/grants/exchanger):**
correct binding happy path; wrong tenant/provider/target/capability
substitution (each dimension independently); `CapID`≠`Ref().ID`
mismatch fails closed; missing-approved-provider-binding fails
closed (G2-08 deferral pin); missing/expired/
revoked grant denials; Role 2a direct-Mint surface absence
(admission fixture); token never in handler-visible request,
error strings, logs, or Snapshot renderings (sentinel pattern,
cf. R-01/R-06 suite); intentHash determinism + tamper-evidence
(incl. seq uniqueness per send); per-try placement assertion —
Mint/Consume occur after `AuthorizeAttempt`+budget and before
`Cap.Call`, exactly once per send, and a `tryRetryable` second
try Mints fresh (never reuses the consumed lease);
duplicate request → single dispatch claim; stale generation CAS
loss; Mint failure → no provider call; Consume-before-dispatch
ordering assertion (fake Conn records header injection only via
trusted carrier).

**PG18 integration (`task runtime:test:db` lane, disposable
Docker PG18 — never bare `go test` claims):**
concurrent Mint vs Revoke linearization (finalize/supersede);
concurrent duplicate Execute → one provider call; rotation
(re-Enroll) during in-flight Effect → old lease superseded at
Consume, in-flight completes, new Mint sees new version;
restart recovery (kill between Mint and dispatch → hold →
reconcile verdict); **Mint crash-window legs (§B/§F):**
crash after Mint-before-Consume → lease unused/expired, F-02 +
journal govern redelivery (no proof-of-no-send from lease);
crash after Consume-before-outcome → Unknown hold, no re-Mint;
dispatch+ATTEMPTING/UNKNOWN hold legs already
landed (R-05) reused as regression base; grant expiry race at
Evaluate boundary (DB clock); N-06 guard leg (strict load with
nil keys fails closed) in `t1/config` PG18-independent hermetic
suite.

**Hosted (Fly/Neon): NOT RUN in this program phase** — owner-
terminal G6 legs only, endpoint-attributed transcripts required;
local green proves nothing hosted (AGENTS_TODO §2.1).

Acceptance for the implementation card: new tests red-before-green
against `8cd3729` baseline behavior (substitution cases must fail
against today's raw-`Mint` call path), pinned-task gates green
(`runtime:test`, `runtime:test:db`, `t1:test` unaffected,
`policy:check` if deps touched — none planned), counts curated
deliberately.

---

## H. Dependency and card map (V3 §19)

This design (G2-02 design half) is complete at this document
**as amended** (see amendment note at top). Implementation of
§B–C is the next card ("G2-02 implementation"), gated **only**
by the focused independent review checkpoint of this amendment
(prompt11 §4/§6.3): on PASS it proceeds automatically under
the standing mandate (AGENTS.md §6) with no further owner
go-ahead; on bounded findings it remediates + focused
re-review; on a structural blocker it escalates.
Prerequisites already landed:
**R-01/R-06** (`1596a3e`, typed-secret safety the caller path
inherits), **R-05** (`f5baa7c`, hold leg the sequence relies on;
production reconciler wiring still G4/D-02), **R-02** (`8cd3729`,
legacy loaders forbidden in Miniapps — caller must use strict
config), **R-03** landed same commit (ui-edge authority rejection;
D-01 G4 manifest binding still deferred). R-04 tracked only.

**Binding implementation prerequisite — N-06/O-02 (low):** the
G2-02 implementation card MUST close the strict-load nil-keys
hole before relying on strict config: `LoadSpec` with nil/empty
`keys` must fail closed (error), or — if a compat reason to keep
accepting nil is found in-code — a pinned test + doc line at
`LoadSpec` proving complete-keys is the only supported strict
invocation. Recorded tracked-only until then is no longer
acceptable (adv_review_prompt10 N-06).

| Card | Relationship to this design |
|---|---|
| G2-02 impl | Implements §B sequence + §C seams in `runtime/fx` (per-try placement, §C.2 derivation, minimal §C.5 injection hook — fail-closed, compat preserved); Mint-failure receipts + principal attribution (§D) scoped here; **N-06 guard lands here first**. |
| G2-03 | Grant→Connector runtime checks + Grant type split: hardens/replaces the fx-side `Evaluate` mapping (§C.4); moves/augments enforcement toward Connector runtime. Design must not pre-empt its type-split decision. |
| G2-04 | `fly.ConnectorClient` custody/token minimization: management-plane tokens; orthogonal to broker leases; untouched by §C. |
| G2-05 | GAP-2/3 residuals: in-flight revocation residual (E.10), provider refresh-token rotation discarded by Exchange (A.6.7), audit completeness. Design records residuals; guarantees land here. |
| G2-06 | Neon enforcement (roles/RLS/pools) + rotation execution incl. KEK rotation path (unsupported today, A.1). |
| G2-08 | Capability authorization boundary: declaration≠grant, trusted workload identity binding — consumes §C.4 mapping + §E matrix as input. |
| G2-09 | Capability execution adapters/lifecycle: the §C.5 injection hook's adapter home; deadlines/cancellation/cleanup contracts for credentialed calls. |
| G4 (D-01/D-02) | Role manifest supplies principal/role authoritatively to admission + host install; production `ReconcileDispatch` wiring (sweeper/operator). This design assumes neither. |

Out of G2-02 scope explicitly: real `connector.Registry`
implementation, per-provider exchanger registry, KEK rotation,
grant type split, `fly.ConnectorClient` changes, any `fx.Conn`
code change (design-only this round).

---

## I. Open questions

**Locked by architecture (not open):** two-role authority split;
broker as sole credential authority; existing Effect protocol as
sole dispatch authority; app-owned DB hosting rule; C4 binding
dimensions; declaration≠grant; UNKNOWN≠retry; PG18-only lanes;
Ref()≠broker reference (O-01).

**Engineering decisions taken in this design (reversible within
contract):** caller seam lives in `runtime/fx` (existing Effect
boundary) rather than a new package; intentHash bound at the fx
layer over EffectID+seq+dimensions (broker signature unchanged);
`Evaluate` mapping object=CapabilityID; Mint-failure receipts +
principal attribution assigned to the implementation card;
`fx.GrantStore` left unmerged pending G2-03/G2-08.

**Owner decisions required before/during implementation:**
(1) ~~authorize G2-02 implementation card~~ — **superseded**:
under the standing mandate (AGENTS.md §6, adopted 2026-12-11)
implementation is authorized upon focused-review PASS, no
separate go-ahead; (2) G2-03 grant↔capability mapping
ratification if it wants a different object/operation
vocabulary; (3) whether provider refresh-token rotation
handling (Exchange contract extension) joins G2-05 or the
G2-02 impl card — affects A.6.7 residual severity.

**Tracked observations (no action this round):** N-03 — R-05
self-edge restriction is convention + sole-caller discipline,
not API enforcement; revisit at G4 reconciler wiring review.
N-04 — `config/no-legacy-load` qualifier suffix-match edges;
safe-direction false-positive class + documented O-03 alias
residual.

**Source-resolvable (answered above, listed for audit):** Mint
callers (zero), grant wiring (none), C4 canonical text (V3 §12,
log missing), `fx.Conn` injection state (none), Registry reality
(Fake only), budget recording state (unwired).

**Residual risks carried honestly:** in-flight token validity
after revoke (≤1h, GAP-2/3 → G2-05); static-analysis alias class
(O-03) bounds admission claims; reconciler has no production
caller until G4 (holds are durable but operator-redelivered);
host-installed principal trust rests on 2b host ingress
authentication being correct in each Miniapp (framework supplies
the install/verify mechanism, apps supply the authenticator).
