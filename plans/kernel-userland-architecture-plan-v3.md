# Miniapp Studio Kernel vs Userland Architecture — Plan v3

Targeted revision addressing the Senior Director's v2 review (conditional
acceptance). [v1](kernel-userland-architecture-plan-v1.md) and
[v2](kernel-userland-architecture-plan-v2.md) preserved unchanged.
Design-only; no implementation authorization.

Conventions: "Sprites gateway" = Fly's HTTP gateway; "Studio agent
gateway" = Studio's `gateway/` package (unrelated). All Fly claims below
trace to `https://docs.fly.io/sprites/concepts/connectors` (fetched
2026-12-02), `https://fly.io/connectors/`, the sprites-connectors census
in v1 §3, or are explicitly marked Stage-0 verification items.

## 0. What v3 changes

- Direct Miniapp→Fly-Connector calls become the default integration path,
  authorized by Fly-native Sprite identity + access policy — not by a
  Studio proxy or by Neon records alone (§1).
- The `allowed_operations[]` honesty gap is closed: endpoint policy is
  per-connection, so per-Miniapp operation subsets need distinct
  connections (or an explicitly justified Studio-side check), never an
  unenforced claim (§2).
- The Composio design is reworked around a proven fact: gateway calls
  require in-Sprite origin with Fly identity headers (plain backend
  processes get 401). Three executable options + a disable-by-default
  rule replace v2's backend-adapter assumption (§3).
- Grant/revocation synchronization between Neon (desired) and Fly
  (actual) is specified, including drift handling (§4).
- Negative tests prove bypass-impossibility rather than happy paths (§5).

## 1. Fly-native Sprite-level authorization (ordinary connectors)

Verified Fly enforcement primitives (docs + v1 census):

- **Platform identity:** every Sprite has a platform-issued identity;
  connectors authenticate the request by that identity, never by a key
  in the request (`fly.io/connectors/`). Gateway URL shape:
  `https://api.sprites.dev/v1/gateway/<provider>/<connection_id>/<path>`.
- **Default-deny access:** a connector with no policy refuses every
  Sprite; grants go to specific Sprites by **label**, by **name prefix**,
  or explicitly allow-all (`fly.io/connectors/`; 403
  `connection denies all sprites by default`).
- **Endpoint rules:** per-connection `allowed_endpoints` /
  `blocked_endpoints`, **block checked first** (docs "Block rules win").
  API-only for now (not dashboard-editable) — Studio's API client is
  therefore the natural writer.
- **Credential injection:** keys stored encrypted per-org, never returned
  by any API; gateway attaches on forward. Test URLs verify before save.
- **Observable refusal:** distinct 403s for Sprite-denied vs
  endpoint-denied; 401 for non-Sprite origin. Enforcement is testable
  without trusting it.

Revised standard path: **Miniapp Sprite** (Fly identity + Studio-assigned
labels) → **Fly Connector authorization** (Sprite access policy +
endpoint restrictions) → **External provider** (Fly injects credentials).
Studio's grant records express the *desired* authorization and provide
the audit trail; Fly's access policy *enforces* direct access. Studio
writes the Fly policy (labels/endpoints) from grants (§4); it does not
re-check direct calls at runtime. No general-purpose Studio proxy exists
in this design — direct calls are the default for all ordinary connectors.

## 2. Connection-level vs operation-level enforcement (honesty fix)

v2's grant shape `{connection_id, allowed_operations[], ...}` overclaimed:
endpoint restrictions live **on the Connector**, shared by every Sprite
admitted to it. There is no per-Sprite operation subset in Fly's model.
Therefore:

- **Connection-level** (which Sprites may use a connection) is Fly-
  enforced via labels/name-prefix/allow-all. Studio maps each Miniapp
  to label(s) at provisioning time.
- **Operation-level** (which endpoints a Miniapp may reach) has exactly
  two honest implementations: **(a)** distinct Fly connections per
  operation-set, each with its own endpoint policy and Sprite labels
  (preferred; Fly-native; e.g. `github-issues-ro` vs `github-admin`);
  **(b)** a Studio-side check, allowed only with a recorded justification
  when (a) is impractical (connection sprawl) — and then the check must sit
  on a path the Sprite cannot bypass (cf. §3), never in advisory client code.
- Neon `allowed_operations[]` is retained strictly as **desired-state
  intent + audit evidence**. It MUST NOT be described as enforced unless
  mapped via (a) or (b) above; Stage 1 must record per-grant which one.
- Practical consequence: tenant onboarding mints one label namespace per
  tenant (e.g. `t-<id>-*` name prefixes), and Miniapps needing disjoint
  operation sets get disjoint connections. Connection count grows with
  policy granularity — a Fly-side scaling property, not Studio code.

## 3. Composio: executable isolation and execution path

Proven constraint (docs "Common errors" 401 section): gateway calls must
originate **from inside a running Sprite** with Fly identity headers —
laptop/CI/plain-backend direct calls fail. v2's "Studio backend calls
the Composio Connector" is therefore not assumed executable. Stage 0
must prove one of these, in preference order:

- **Option A — Separate Composio projects/connections per isolation
  boundary (preferred, Fly-native).** One Composio project (own
  connected accounts) + one Fly connection per tenant (or Miniapp),
  with that connection's Sprite policy admitting only that tenant's
  labels. Account isolation = project boundary + Fly Sprite policy;
  no new moving parts; direct Sprite→gateway calls preserved. To prove:
  per-project account scoping semantics, admin-vs-agent key behavior.
- **Option B — Designated broker Sprite.** A Studio-operated Sprite
  running the Composio adapter: Minis call the broker (authenticated
  as today between Studio components); only the broker Sprite's
  identity/labels are admitted to the Composio connection; Miniapp
  Sprites are technically unable to reach Composio directly (egress
  network policy denying Composio endpoints + connection policy
  excluding Mini labels — both must be demonstrated, not asserted).
  Scoped to Composio only; explicitly not a general proxy.
- **Option C — Per-account keys.** If Composio supports account-scoped
  credentials, each account becomes its own BYOK-style connection with
  Sprite-label scoping. Least code, most keys to govern.

Until one option is proven end-to-end (including bypass attempts per
§5), **Composio stays disabled for any Miniapp requiring account-level
isolation**. The v2 per-call backend allowlist survives only as
defense-in-depth *inside* whichever proven path — never as the
isolation argument itself.

## 4. Grant/revocation synchronization (Neon desired, Fly actual)

- **Source of truth split:** Neon grants = desired authorization
  (human-auditable, versioned, ceremony-approved); Fly access policy =
  enforced actualization. Studio is the only writer of the Fly policies
  it manages (via `PUT .../connections/<id>` access_policy).
- **Apply:** grant create/update/delete in Neon synchronously applies
  the corresponding Fly policy change (label add/remove, endpoint set,
  or connection delete). Apply failures fail closed: the grant stays in
  a `pending` state that authorizes nothing, with an operator-visible
  error; Miniapp admission treats `pending` as denied.
- **Revocation immediacy:** label removal / connection delete takes
  effect at Fly on API success (docs: delete immediately revokes all
  Sprite access and destroys the credential). Neon records revocation
  only after Fly confirms; until then the grant reads `revoking`
  (denied).
- **Drift detection:** periodic reconciliation (`ListConnections` vs
  Neon grants) reports out-of-band Fly-side edits (console changes) as
  security findings; policy is reconcile-toward-Neon with an explicit
  break-glass override that itself emits evidence. Never silently
  re-import Fly state as authorization.
- **Failure semantics:** Fly unreachable → no grant changes land (fail
  closed); reads of last-known-good grants continue to authorize only
  already-established direct calls (Fly still enforces at request time).

## 5. Negative tests (bypass-impossibility proof)

Each must fail closed with the cited observable; happy-path tests alone
prove nothing here:

1. Ungranted Sprite calls connector gateway URL → 403 Sprite-denied
   (fresh Sprite outside all labels/prefixes).
2. Granted Sprite calls non-allowed endpoint → 403 endpoint-denied
   (allowed-list set, blocked-list precedence case included).
3. Revoked grant (label removed / connection deleted) → previously
   working call now 403s; credential destroyed on delete (re-add
   requires re-authorization).
4. Non-Sprite origin (backend/CI/laptop direct call with copied URL) →
   401 (proves identity-boundary; underpins §3's constraint).
5. Composio wrong-account attempt → refused at the proven boundary
   (whichever of A/B/C lands), with evidence; plus direct-call
   attempt from a Miniapp Sprite → refused (egress/policy).
6. Drift: out-of-band Fly console grant → reconciler flags within one
   cycle; Neon never auto-trusts it.
7. Stale grant after Fly-side removal → denied (no last-known-good
   authorization for removed state).

## 6. Conforming deltas and carry-forward

- v1 §§1–4 (evidence), §12 (won't-build), §16 (additive migration)
  stand unchanged. v2 §§0–7 stand except: §2 runtime flow (direct
  Composio calls now conditional on §3 proof), §4 check-execution map
  (direct-call checks move to Fly enforcement rows per §1/§2 above),
  §6 stage deltas for S1 (sync writer + drift job) and S3 (option
  A/B/C spike before adapter build).
- Director's recommended layering adopted verbatim: Studio Kernel
  (identity · tenant policy · grants · admission · audit · lifecycle),
  Miniapp Runtime (thin client · dynamic discovery · generic HTTP ·
  one Composio adapter), Fly Connectors, External services.
- Acceptance gate (§17 v1) gains: "(8) §5 negative tests green against
  live Fly surfaces; (9) Neon↔Fly drift job green for one full cycle
  with an injected out-of-band change detected."
- Owner decisions now: (i) Composio option selection after Stage-0
  proof (default: disabled for account-isolated Minis); (ii) label
  namespace convention per tenant; (iii) drift policy (auto-reconcile
  vs alert-only) — all recorded before implementation.
