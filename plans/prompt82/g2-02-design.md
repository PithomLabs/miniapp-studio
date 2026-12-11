# G2-02 — Mint-caller design and Role 2b Effect-boundary wiring

**Status:** DESIGN (prompt9 §11–12). No code in this package is implemented
by this document. Every interface shown is **PROPOSED** unless marked
**(existing)** with a `file:line` citation.
**Baseline:** `vision/v02-impl` @ `8cd3729` (after R-01/R-06 `1596a3e`,
R-05 `f5baa7c`, R-02/R-03 `8cd3729`).
**Governing plan:** V3 (`plans/prompt82/v3_plan.md`) §§12–13, 19 cards
G2-02…G2-09. Handoff brief: `prompt9.md` §§11–12.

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
      │                              │ 3. descriptor checks: role=2b,    │                    │
      │                              │    effect class, target ∈        │                    │
      │                              │    Descriptor.Targets, provider  │                    │
      │                              │ 4. grants.Evaluate(tenant,        │                    │
      │                              │    principal, capability, op)    │                    │
      │                              │    + fx.GrantStore gate (inner)  │                    │
      │                              │    + budget CheckBudget          │                    │
      │                              │ 5. EffectID + dispatchGate CAS   │                    │
      │                              │    claim (durable BEFORE any     │                    │
      │                              │    external contact)             │                    │
      │                              │ 6. intentHash := digest(EffectID,│                    │
      │                              │    tenant, principal, provider,  │                    │
      │                              │    capability, target, grantVer) │                    │
      │                              │ 7. Mint(tenant, provider,        │                    │
      │                              │    capability, intentHash,       │                    │
      │                              │    ttl, singleUse=true)          │                    │
      │                              │───────────────────────────────────▶│ exchange+finalize   │
      │                              │◀── access token (2b memory only) ──│                    │
      │                              │ 8. Consume(leaseID, capability,  │                    │
      │                              │    intentHash) immediately       │                    │
      │                              │    before dispatch               │                    │
      │                              │ 9. fx.Conn injects token as     │                    │
      │                              │    trusted header (never caller- │                    │
      │                              │    supplied) ────────────────────┼───────────────────▶│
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
(principal/tenant resolution, descriptor runtime re-check, grant,
budget): repeated at invocation, never inherited from admission.
*Immediately pre-effect* — steps 5–8 (dispatch claim, intent
binding, Mint finalize, Consume): the last exits before external
contact; any failure here holds terminally (no provider call).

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

### C.2 Binding types (PROPOSED, `runtime/fx`)

```go
// PROPOSED. Tenant/principal are READ from tenantctx inside
// MintForEffect — MintRequest carries no tenant/principal fields
// an agent payload could set. The host passes only values already
// resolved from the registered operation site.
type MintRequest struct {
    EffectID     string // ids.EffectID(...) computed by exec host
    Provider     string // descriptor/provider from host connection config
    CapabilityID string // connector.Descriptor.ID
    Operation    string // grant operation name binding (see C.4)
    Target       string // Descriptor.Targets member / connection target identity
    ConnectionID string // spec connection opaque ID (identifier, never a secret)
    TTL          time.Duration
}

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
response. Substitution attacks (wrong tenant/provider/target) fail
because the moved dimensions are not caller-settable: tenant/
principal come from `tenantctx`, EffectID from the host site
registry, provider/capability/target from the descriptor binding.

### C.3 Intent binding (PROPOSED helper, `runtime/fx`)

```go
// PROPOSED. Binds broker's existing intentHash input to the
// durable Effect so a lease is usable for exactly one dispatch
// attempt of exactly one authorized operation.
func mintIntentHash(effectID, tenant, principal, provider,
    capabilityID, target string, grantVersion int64) string {
    // framed SHA-256 (ids-style domain separation, e.g.
    // "miniapp.mint.v1"), hex-encoded — satisfies broker rxHex64.
}
```

Mint then calls the **existing** `Broker.Mint(..., singleUse=true)`
and, immediately before provider dispatch, the **existing**
`Broker.Consume(leaseID, capability, intentHash)`. Reuse of Mint
across redeliveries is prevented structurally: a redelivery
re-enters `dispatchGate` first and replays/holds without Minting;
a *new* Effect gets a new intentHash.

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
(step 5) — the Effect exists durably before any external contact;
(2) Mint exchange+finalize (broker-internal row lock makes
revocation linearizable against finalize); (3) Consume CAS
commits; (4) provider call; (5) journal + finish-mark. Crash
between any two steps leaves a held record whose journal verdict
decides replay-vs-redispatch (`ReconcileDispatch` exits, R-05
hold leg included) — never a silent double-effect. **Idempotency:**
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

Decision point = invocation-time checks (§B steps 2–8). "Provider
call" is the permission being decided. Evidence = persisted record.

| # | Case | Decision | Enforcement point | Persisted evidence | Provider call? |
|---|---|---|---|---|---|
| 1 | Role 2a requests operation via API v3 | evaluated as proposal only; 2b decides | 2b ingress + steps 2–8 | dispatch record (if admitted to Effect) | only if all pass |
| 2 | Role 2a attempts direct Mint / import of broker | deny (no reachable surface: no caller type outside fx; admission deniedTop for agent packages) | admission + package boundary | admission finding | **no** |
| 3 | 2b principal, no grant | deny | `grants.Evaluate` → `no-grant` | denial receipt | **no** |
| 4 | 2b, expired/revoked grant | deny | Evaluate expiry/state (DB clock) | denial receipt | **no** |
| 5 | Credential of different tenant | deny (`broker_credentials` PK miss; tenant from tenantctx, never request) | Mint lookup | mint-failure receipt | **no** |
| 6 | Wrong provider for capability | deny | descriptor/provider binding check + exact-row miss | denial/failure receipt | **no** |
| 7 | Credential lacks capability/scope | deny | descriptor capability match; lease capability recorded; Consume re-check | lease row (if minted) / denial receipt | **no** |
| 8 | Wrong/unauthorized target | deny | `Descriptor.Targets` membership + intent target binding | denial receipt | **no** |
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
| Mint failure (exchange error) | transient | No provider contact yet; dispatch record holds Dispatching; redelivery re-enters gate (journal absent → NotApplied exit → safe re-Mint). Never reuse a half-minted lease. |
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
| Sprite suspend/wake (2a) | n/a to authority | 2a holds no state that matters; proposal redelivery is safe by EffectID/jounal idempotence. |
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
substitution (each dimension independently); missing/expired/
revoked grant denials; Role 2a direct-Mint surface absence
(admission fixture); token never in handler-visible request,
error strings, logs, or Snapshot renderings (sentinel pattern,
cf. R-01/R-06 suite); intentHash determinism + tamper-evidence;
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
reconcile verdict); dispatch+ATTEMPTING/UNKNOWN hold legs already
landed (R-05) reused as regression base; grant expiry race at
Evaluate boundary (DB clock).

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

This design (G2-02 design half) is complete at this document.
Implementation of §B–C is the **next authorized card** ("G2-02
implementation"), not started here. Prerequisites already landed:
**R-01/R-06** (`1596a3e`, typed-secret safety the caller path
inherits), **R-05** (`f5baa7c`, hold leg the sequence relies on;
production reconciler wiring still G4/D-02), **R-02** (`8cd3729`,
legacy loaders forbidden in Miniapps — caller must use strict
config), **R-03** landed same commit (ui-edge authority rejection;
D-01 G4 manifest binding still deferred). R-04/O-02 tracked only.

| Card | Relationship to this design |
|---|---|
| G2-02 impl | Implements §B sequence + §C seams in `runtime/fx`; Mint-failure receipts + principal attribution (§D) scoped here. |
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
layer over EffectID+dimensions (broker signature unchanged);
`Evaluate` mapping object=CapabilityID; Mint-failure receipts +
principal attribution assigned to the implementation card;
`fx.GrantStore` left unmerged pending G2-03/G2-08.

**Owner decisions required before/during implementation:**
(1) authorize G2-02 implementation card (this design alone does
not); (2) G2-03 grant↔capability mapping ratification if it
wants a different object/operation vocabulary; (3) whether
provider refresh-token rotation handling (Exchange contract
extension) joins G2-05 or the G2-02 impl card — affects A.6.7
residual severity.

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
