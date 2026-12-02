# Miniapp Studio Kernel vs Userland Architecture — Plan v2

Targeted revision of [kernel-userland-architecture-plan-v1.md](kernel-userland-architecture-plan-v1.md)
(v1 preserved unchanged). Design-only; no implementation authorization.
Resolves the Senior Director's three corrections; all else in v1 stands.

## 0. What changed and why

- **Discovery model corrected (§1 below).** v1 §6.1 wrongly proposed the
  org connections API as the catalog. Three distinct Fly surfaces now
  have distinct consumers; Studio builds no catalog.
- **Composio isolation restructured (§2).** v1 claimed a backend account
  allowlist while also describing direct Sprite→Composio execution —
  bypassable. v2 defaults all Composio calls through the Studio backend
  adapter (the only path) and requires Stage 0 to prove either Fly-side
  per-account/per-Sprite restriction or a non-bypassable boundary before
  any direct path is ever allowed.
- **Custom API apply flow descoped (§3).** Fly console owns creation;
  Studio discovers + grants. A Studio-managed apply flow is deferred
  until self-service connector administration becomes a real product
  requirement.
- Retained per Director: grant records, thin runtime client, no plugin
  framework, no independent registry, no Studio proxy.

## 1. Corrected connector discovery model

v1's contradiction: §4 correctly scoped `ConnectorManager.ListConnections`
to *configured organization connections*, then §6.1 used it as *the
catalog*. These are different things and serve different consumers:

| # | Fly surface | Answers | Consumer |
|---|---|---|---|
| S1 | In-Sprite gateway list (`GET /v1/gateway/list`, called from inside; returns `connections` live + `available` not-connected — Fly skill `sprites.md` API-gateway section) | What this Sprite can currently see/access | Miniapp runtime `Discover()` input |
| S2 | Org connections management API (`/v1/oauth/connections`, Studio's existing `fly.ConnectorClient`) | What connections are configured (incl. Custom APIs) | Studio backend provisioning/grant reads |
| S3 | Provider catalog (the `available` half of S1 + dashboard picker backed by manifests) | What providers exist to configure | Operator, via Fly surfaces |

Rules: Miniapp `Discover()` = S1 intersected with Studio grants (never
S2 raw, never a Studio-built catalog). Studio backend reads S2 for
grant administration. Nothing in Studio stores provider metadata beyond
opaque connection IDs already granted. S1's exact per-Sprite scoping
semantics (org-wide vs Sprite-filtered view) is a Stage-0 verification
item; the design does not depend on it because grants, not list output,
authorize.

## 2. Composio account isolation (security correction)

v1's flaw, stated plainly: an account allowlist checked in the Studio
backend provides zero isolation for a Sprite that can invoke the
Composio Connector directly with a project key. Application-side
checks are not boundaries.

Revised design:

- **Default-secure path (only path until Stage 0 proves otherwise):**
  Miniapp → Studio backend Composio adapter → Fly Composio Connector.
  The adapter enforces tenant→grant→`connected_account_id` on a path
  the Sprite cannot route around. Direct Sprite→Composio calls are
  forbidden in this design.
- **Stage 0 must establish one of:** (a) Composio project/key isolation
  restricting each tenant/Miniapp to its authorized connected accounts
  (verify against docs/sandbox: per-key account scoping, admin vs agent
  key semantics); or (b) a genuinely non-bypassable boundary. Two
  candidates to prove (not assume): Sprite egress network policy
  (deny Composio endpoints except via the Studio adapter host —
  `SpriteManager.{Get,Update}NetworkPolicy` exists; enforcement
  semantics unverified) and Fly per-connection Sprite scoping
  (`AccessPolicy.sprite_labels` — Studio never consumes it today).
- **If neither proves out:** Composio stays unavailable to Minis until
  per-account keys or equivalent isolation exists. No direct-call
  fallback on allowlist promises.
- Unchanged: named-tool execution only, pre-existing connected
  accounts, key-check ≠ health (test-execution grants), opaque IDs.

## 3. Custom API administration (descoping)

v1 §6.2's Studio-managed apply flow is **deferred**. Initial (and
possibly permanent) procedure, using only existing surfaces:

1. Operator configures the Custom API in Fly's control plane
   (header/query/path-template auth, test URL, endpoint policy).
2. Studio discovers it via `ListConnections` (S2).
3. Authorized operator grants it to a Miniapp (grant record, possibly
   after a `TestCustomAPI` verification call — stateless, stores
   nothing).
4. Miniapp uses the generic runtime client.

Build the declarative-JSON + apply-verb flow only when self-service
connector administration becomes an actual product requirement. This
deletes v1 Stage 2 as specified; its test proof collapses to the
grant-gating `TestCustomAPI` call already covered by grant tests.

## 4. Where each capability check actually executes

| Check | Executes in | Enforced by | Bypassable by Miniapp? |
|---|---|---|---|
| Grant existence/scope/expiry | Studio backend (deploy admission + invoke path) | Neon grant rows, deny-by-default | No (server-side) |
| Composio account allowlist | Studio backend adapter (only path) | Per-call check before dispatch | No, unless direct calls allowed (forbidden until Stage 0) |
| Connector route/method allowlist | Sprites gateway | Manifest / Custom API policy | No (gateway refuses) |
| Credential possession | Sprites gateway | Fly-held keys, probe-validated setup | No (key never on Sprite) |
| Sprite egress scope | Fly Sprite substrate | Network policy (semantics TBD Stage 0) | Depends on Stage-0 proof |
| Discovery output (`Discover()`) | Miniapp runtime | Display-only by contract | N/A — grants nothing |

## 5. Fly-managed configuration vs Studio-managed authorization

- **Fly-managed config (Studio never duplicates):** connector
  manifests, Custom API definitions, credentials + injection, route
  allowlists, probe definitions, provider catalog/`available` data,
  Sprite network policy mechanics, release/rollout of connectors.
- **Studio-managed authorization (Fly cannot express):** tenant
  identity, per-Miniapp grants (connection + operations + account),
  deploy-time admission, Composio account allowlist, revocation,
  audit/evidence, runtime contract versions.
- **Shared seam (explicit, minimal):** opaque Fly connection IDs
  referenced by grant records; `ProviderAccountID` strings treated as
  sensitive metadata. Studio reads Fly state (S1/S2); Studio never
  writes Fly connector configuration in v2 scope.

## 6. Conforming deltas to v1 sections

- §6.2: replaced by §3 above (apply flow deferred).
- §6.4 client: `Discover()` sourced from S1∩grants (not S2); Composio
  endpoint is the Studio backend adapter (not direct).
- §7 steps 1/4/5: step 1 uses Fly-console config + S2 discovery; step 4
  sources S1; step 5 routes Composio exclusively via the backend adapter.
- §8: superseded by §2 above (default-secure path + Stage-0 proof burden).
- §11.A: Miniapp calls the Studio adapter endpoint, never Composio
  directly; §11.B unchanged in outcome (no Studio/Miniapp rebuild) via
  console+discover+grant; §11.C unchanged.
- §13: Stage 2 rescoped to grant-gating verification + runbook (no apply
  verb/network); Stage 0 gains S1-scoping, isolation-proof, and boundary
  verification items; Stage 3 depends on the Stage-0 isolation verdict.
- §15 top risk unchanged in kind, sharpened: the risk is now precisely
  "no proven non-bypassable Composio boundary," with exclusion as the
  explicit fallback.
- §17 gate: add "(7) Composio path demonstrates account confusion
  impossible (wrong-account attempt refused *and* no direct-call path
  exists or is reachable)."
- All other v1 sections (§1–§5 model, §6.1/6.3/6.5, §9–§10, §12, §14
  except S2, §16) stand as written.

## 7. Acceptance and decisions

- This v2 is accepted when the Director confirms the three corrections
  read correctly; no implementation is authorized by acceptance.
- Owner decisions carried forward (unchanged): Composio go/no-go after
  Stage 0 (now explicitly including the isolation verdict); grant
  administration surface (CLI-only vs console); evidence retention
  windows. New sub-decision: whether the Custom API apply flow ever
  gets built (default no; revisit on product requirement).
