# Miniapp Studio Kernel vs Userland Architecture — Plan v1

Design-only. Status: draft for Director review; plan completion does not
authorize implementation. Source prompt: `plans/prompt58.md`.
Does not reopen accepted W1/W2 work; W2 explicitly excludes Composio
(`plans/prompt57.md:85`, `plans/w2-implementation-plan-v1.md:39`).

## 1. Executive recommendation

Keep a small Studio kernel (identity, authorization decisions, capability
admission, lifecycle, audit, runtime contract) and put everything
provider-shaped in userland. Do not build a connector catalog, secrets
platform, proxy, plugin framework, or second workflow engine: Fly already
owns connector manifests, route enforcement, credential injection, and key
validation, and Studio already owns the grant/audit side (`capability/`,
`broker/`, `attest/`, `receipts/`). The only things Studio should build are
(1) per-Miniapp capability **grant records** in Neon (opaque IDs, never
secrets), (2) a Custom API provisioning flow on the existing
`fly.ConnectorManager` client, (3) **one** generic Composio adapter gated by
explicit per-account grants, and (4) a stable Miniapp-side Go client plus a
dynamic capability endpoint. Normal API-key providers land as Fly Custom
API connections with zero Studio release; specialized protocols get a
userland adapter only when a concrete manifest limitation forces it.

## 2. Repository versions/commits inspected

- `superfly/sprites-connectors` (local): `/home/chaschel/Documents/go/
  sprites-connectors-main/`, extracted from `sprites-connectors-main.zip`
  (459,400 bytes). Provenance: zip archive comment
  `b112d881073c7125102459ef2c2aadb0203b4e39` (40-hex, presumed upstream
  commit). Verified: 219 files + 66 dirs = 285 zip entries; spot SHA-256
  of `v1/schema.json`, `README.md`, `connectors/airtable/connector.json`,
  `CONTRIBUTING.md` match the zip bytes. No `.git` in the tree, so the
  SHA cannot be cross-checked against history — recorded as-is.
- `PithomLabs/miniapp-studio`: HEAD `94f5577`, working tree preserved
  (this file is the only addition made by this task; all other entries are
  pre-existing or concurrent peer-session work, none touched here — a W2
  session was observed active during drafting via growing `plans/w2-neon*.log`
  files and W2-scoped edits, all disjoint from this deliverable).
- Census: 39 community connectors + 11 examples = 50 manifests. No
  Composio connector exists in the repo; prompt58 §7's Composio
  restrictions are therefore owner-stipulated requirements (consistent
  with prior research at `plans/prompt38_plan_review.md:74`), with a
  verification step in §13.

## 3. Actual Fly Connector architecture findings

All references are to the inspected tree. Fly's gateway is Elixir
(`sprites-api`, not in this tree); `scripts/lib/*.mjs` are documented
ports with a parity contract.

**Manifest shape (`v1/schema.json`, `template/connector/connector.json`).**
A connector is one JSON file + two icons, zero code (`README.md:3-6`).
Required: `format_version` (const 1), identity/presentation block,
`base_url` (exactly one origin, not user-choosable —
`CONTRIBUTING.md:72-74`), `auth`, `allowed_paths` (min 1),
`probe`, `examples` (min 1), icons, `presentation`. Optional:
header forwarding lists, `test_request_headers`, `playground`,
`messages`, `discovery{categories,keywords}`, `tier`, `owner`,
`account_id_hash_length` (1–64 hex chars of key SHA-256 kept in account
IDs — schema L140-145), `path_param` (Elixir PCRE, `\A..\z`-anchored),
`hooks`, `receive_timeout`, `gateway_error_messages`, `validation`.

**Auth (schema L199-235, `credential.mjs:1-8`, CONTRIBUTING L76-116).**
Exactly three forms: `"bearer"`, `{"header", "prefix"?}`, `{"query"}`.
The gateway injects the key: for query auth it strips *every* caller
parameter of that name (including percent-encoded spellings —
`credential.mjs:62-68`) and appends its own, so the Sprite can never
choose the value the API sees. Census: 36 bearer, 12 header, 1
header+prefix (deepgram), 1 query (pushover `token`). Limits are
explicit and unwaivable: one key, no OAuth/browser/token-refresh/JWT/
multi-secret/signed requests, no user hostname (`CONTRIBUTING.md:351-365`).

**Routes (`routes.mjs`, schema `route`).** Exact path, `:param` (one
segment, default `[A-Za-z0-9_-]+`, literal-route-wins over params at the
same position), or trailing-`*` prefix (discouraged on roots, human
reviewed). Methods allowlisted per route (7 verbs); query strings never
part of the match; everything unlisted refused. `safePath` rejects
encoded separators/dots, backslashes, `//`, dot segments
(`routes.mjs:35-42`). A legacy `.*` suffix also prefix-matches
(`routes.mjs:47-51`).

**Probes (`probe.mjs`, `expect.mjs`, schema `probe`).** On key save/test,
the gateway sends ONE request: GET/POST only, no retries, no redirects,
UA `Sprites-API-Gateway`, 10s default timeout covering the body
(`probe.mjs:2-9,24-25,118-136`). 200 passes only for a JSON *object*
satisfying every `expect` assertion (17 check types incl. `[]` fan-out,
which passes vacuously on empty arrays — `expect.mjs:6-15`). Non-200
classifies through ordered `errors` rules, then the 401→
`invalid_api_key` default (`probe.mjs:65-72`). Six reasons, notably
`agent_key_required` and `admin_key_not_supported`: Fly distinguishes
key *types*, not just validity (`CONTRIBUTING.md:218-221`).

**What needs gateway code vs a manifest.** New Expect checks, auth
forms, route semantics, `validate_api_key/1` (manifests are pinned to
`"validation": "probe"` — schema L93-96), and any `hooks` module
(`Sprites.Gateway.ConnectorHooks`, Elixir-side) require `sprites-api`
changes. Parity rule: semantics change in sprites-api first, ports
follow (`routes.mjs:1-5`, `vectors.json`: 53 route + 69 expectation +
18 malformed vectors). **Zero of 50 manifests use `hooks`** — manifest-
only suffices for every shipped provider.

**Release/availability.** Community connectors ship with a tagged repo
release (`README.md:21`) / the next Sprites release (`CONTRIBUTING.md:
349`); the repo holds only `validate.yml` (ajv schema + `check-
connectors.mjs` + parity tests on Node 22/24) — tagging-to-Sprites
import lives in Fly's control plane. Availability is NOT immediate
(`CONTRIBUTING.md:365`); `tier: community` (35 of 39) shares a rollout
flag (schema L127-130).

**Discovery.** In-manifest `discovery{categories,keywords}` is *catalog*
metadata; `examples[]` become curl snippets on the connection page
(`CONTRIBUTING.md:260-265`). There is no runtime tool-schema discovery
in v1 — Sprites invoke plain HTTP routes through the gateway.

**Credential hygiene in-repo.** Keys travel via `--key-env` only, never
printed; query keys redacted case-insensitively in all spellings
(`credential.mjs:87-95`, over-redaction accepted); fixtures drop every
string containing the key plus auth headers (`probe.mjs:83-111,140-145`);
query-auth connectors must warn (URLs log) and set
`gateway_error_messages: false` when error bodies echo URLs
(`CONTRIBUTING.md:101-112`). No committed connector sets that flag.

**Guarantees vs Sprite responsibilities.** Fly guarantees: key never on
the Sprite, route+method enforcement, injection, probe-validated setup
UX. The Sprite owns: staying within routes, handling reason-coded
errors, and all business semantics. Account identity = truncated key
hash — stable per key, meaningless across rotation.

## 4. Current Miniapp Studio architecture findings

Verified from code + callers at HEAD `94f5577` (read-only; paths relative
to repo root).

**Already kernel-shaped.** Tenant context via `server/middleware.go:25`
`TenantOf` (session-derived); authorization ceremonies via
`approve/approve.go` (`LiveBinding`/`Ceremony`/`Verify`); execution
admission via `runner/admission.go:27` `Admit` → `ValidatedSpec`;
durable audit via `receipts/` emitter + journal; credential brokering
via `broker/store.go` (`Enroll`/`Mint`/`Consume`/`Revoke`/
`CredentialState`, KEK-sealed, linearizable revocation); secret
classification via `secrets/registry.go` (`Scope{Deployment,Tenant}` ×
`Sensitivity{Secret,Config}`); connection attestation via `attest/`;
opaque server-side connection resolution via `connector/registry.go:19-24`
(`Registry.Resolve`, contractually never returns credentials).

**Capability reporting already separates discovery from authorization.**
`capability/capability.go:1-8` publishes per-tenant snapshots (Studio
tool manifest × bound handlers + live connection list + attestations)
with the explicit invariant *"The snapshot grants nothing"*; collection
failures block publish rather than publish partial views (`:157-159`);
reads are RLS-confined with uniform absence (`:261-292`). This is the
precedent §7's separation extends.

**Fly surface already exists and is richer than community manifests.**
`fly/interfaces.go:94-140` `ConnectorManager`: `ListConnections`
(org connections, never the marketing catalog), `CreateCustomAPI`,
`TestCustomAPI` (stateless single shot), `UpdateCustomAPI`.
`fly/connectors.go` implements it against `https://api.sprites.dev`
(30s timeout, 1 MiB cap, no body logging — `:14-35,73-90`).
`Connection` carries `ProviderAccountID`, `Transport`, `GatewaySnippet`,
and an `AccessPolicy` whose `allow_all` is always serialized explicit
(`:101-109`) with `sprite_labels` scoping. Custom API auth covers
header/custom-header/query-param/**path-template**, plus **refresh
tokens** (`:171-184`) — strictly more than the community manifest's
three forms. `fly/interfaces.go:11-23` `SpriteManager` covers full
Sprite lifecycle (create/delete/services/exec/files/checkpoints/
network policy).

**Framework/runtime.** MiniappSpec v1 (`spec/types.go:5`) for executable
apps; v4 (`spec/v4.go`) is a conversation snapshot carrying no identity
or authority; external `contract.MiniappManifest` versions the tool
contract (`tools/register.go:89`). **Name-collision hazard:** Studio's
`gateway/` package is the *agent* gateway (opencode adapters etc.), not
the Sprites HTTP gateway — this plan always says "Sprites gateway" vs
"Studio agent gateway" explicitly.

**Conventions.** Root `Taskfile.yml` includes dev/ops/w0/cred/w1/w2
area files; probes ship as thin scripts with redacted JSON evidence +
`scripts/*_test.go` stub-E2E gates; DB-backed proof runs owner-side via
`task dev:test*` and is never faked offline.

**Composio status.** No code references outside plans. Prior research
(`plans/prompt38_plan_review.md:74`) already records project-key
multi-account exposure. W2 scope excludes it; this plan is its first
design home.

## 5. Kernel versus userland component boundary

```text
Miniapp (Sprite, userland)          Fly control plane (theirs)
  │ (1) plain HTTPS via connector route
  ▼
Sprites gateway ── injects key ──> Provider API
  │ allowlist enforcement (manifest/Custom API)
  │ probe-validated setup UX
  ▲
  │ (2) manage/list connections (org API)
Studio backend
  +- KERNEL (stable, privileged) --------------+
  | tenant/identity - policy decisions          |
  | capability GRANTS (Neon, IDs only)          |
  | admission (deploy/provision-time checks)     |
  | audit/evidence (receipts+journal)           |
  | runtime contract versions - lifecycle authz |
  +- USERLAND (replaceable, no release) -------+
  | connector selection (by Fly name)           |
  | Custom API definitions (JSON, applied)      |
  | Composio generic adapter (one)              |
  | provider adapters (only when forced)        |
  | Miniapp workflows - skills - capabilities   |
  +---------------------------------------------+
```

Kernel holds invariants and decisions; userland holds provider
knowledge. The kernel never imports provider SDKs, vendor URL maps, or
tool catalogs. The single crossing point is the grant record (§6.3).

## 6. Minimum required interfaces and contracts

**6.1 Fly Connector selection (no new code).** Use `ConnectorManager.
ListConnections` as the catalog (Q1: yes — Studio keeps no catalog).
A Miniapp's manifest references connectors by Fly `name` only.

**6.2 Custom API provisioning (thin flow on existing client).**
`CreateCustomAPI`/`TestCustomAPI` already exist; add only a
declarative JSON definition format (mirroring `wireCustomAPICreate`)
plus an apply verb that test-then-creates. No Studio release per
provider (Q2: yes for HTTP APIs within header/query/path-template +
refresh-token auth).

**6.3 Capability grant record (new, kernel, Neon).** Per Miniapp:
`{connection_id, allowed_operations[], account_ref?, expires_at?}` —
opaque Fly IDs only, zero secrets, zero provider metadata. Grants are
created exclusively through the existing approval ceremony pattern and
revoked through the broker-revocation pattern. This is the minimal
per-Miniapp metadata (Q5) and the deny-by-default enforcement point.

**6.4 Capability client (new, userland, Miniapp runtime Go).** Small
stable surface Miniapps code against (Q4):
`Discover()`, `Invoke(capability, args, account_ref?)`, typed
`Outcome{ok, retryable, ambiguous, denied}` + evidence hook. It speaks
plain HTTPS to connector routes for direct providers and one generic
endpoint for Composio — no provider SDKs. Justified (per §9 rule):
uniform outcome normalization + evidence capture cannot come from Fly,
whose errors are per-connector `messages[]` text.

**6.5 No other new components.** No catalog service (Fly lists), no
secrets additions (Fly injects; grants hold IDs), no proxy (gateway
forwards), no plugin loader (adapters are explicit constructor choices),
no workflow engine (Miniapps own workflows), no authority DB beyond the
grant table (Neon, alongside existing stores).

## 7. Connector discovery and execution sequence

Provision-time (operator + Studio backend, trusted):
1. Operator picks a connector by Fly name (listed live via
   `ListConnections`) or applies a Custom API JSON definition, which is
   test-then-created through `TestCustomAPI`/`CreateCustomAPI`.
2. Operator approves a grant: `{connection_id, allowed_operations[],
   account_ref?}` stored in Neon via the approval-ceremony pattern.
   A grant may require a successful test call first (mirroring Fly's
   probe-on-save), so key-check ≠ health confusion (§8) cannot mint
   authority.
3. Miniapp manifest references the grant by ID. Deploy-time admission
   (`Admit`-style check) refuses manifests naming ungranted capabilities.

Runtime (Miniapp on Sprite, untrusted for authz):
4. `Discover()` returns granted capabilities (snapshot-grants-nothing
   precedent from `capability/`); newly granted capabilities appear
   without recompilation wherever the runtime polls rather than bakes
   (Q8). Discovery output is display-only.
5. `Invoke()` executes: direct providers via plain HTTPS through the
   connector route (Sprites gateway injects the key, enforces routes);
   Composio via the generic adapter with an explicit `account_ref`.
6. Every invocation emits an evidence record (capability, account_ref,
   outcome class, latency; never arguments containing secrets, never
   credentials) to the receipts/journal path.
7. Ungranted capability → typed `denied` outcome + evidence event, no
   partial execution, no retry (Q9). Provider added/updated/removed/
   unavailable (Q7): connector set changes are observed at next
   `ListConnections` refresh; removal or revocation flips affected
   grants to a revocation flow (broker-`Revoke` pattern) and invocations
   fail closed with typed `unavailable`; updates re-run the test-call
   before the grant re-enables.

## 8. Composio adapter design

Single generic adapter (userland), shaped by the six stipulated
restrictions (prompt58 §7; corroborated for multi-account exposure by
`plans/prompt38_plan_review.md:74`; live behavior to be verified in
Stage 0 against docs/sandbox — no Composio connector exists in the
inspected repo):

- **Discovery:** v3.1 tool discovery only; results filtered to tools
  the tenant's grants name. Named-tool execution only — no open-ended
  tool invocation.
- **Execution:** every call carries an explicit `connected_account_id`.
  The adapter accepts only account IDs present in the Miniapp's grant
  (`account_ref` allowlist check in the Studio backend before dispatch,
  deny-by-default). This contains the project-key multi-account
  exposure: even though the key *could* reach sibling accounts, the
  adapter provably cannot address them.
- **Accounts:** no OAuth/account administration through this path;
  connected accounts must pre-exist (operator-provisioned). No raw
  credentials ever flow (key stays Fly-side; account IDs are opaque).
- **Health:** a successful key check never implies account health or
  execution permission — grants require a successful *test execution*
  against the specific account, and runtime failures re-verify rather
  than assume.
- Tenant/account isolation therefore rests on three independent gates:
  Fly key scoping + Studio grant allowlist + per-call account check.
  No gate assumes per-Sprite isolation from Fly or Composio.

## 9. Authorization, tenant isolation and credential boundaries

- **Discovery ≠ authorization ≠ execution ≠ evidence** (§7 of the
  prompt): snapshots and `Discover()` output are display-only
  (precedent: `capability/capability.go:1-8`); grants authorize;
  `Invoke()` executes only granted + account-allowed calls; every
  outcome lands in receipts/journal.
- **Deny by default** at three points: deploy admission (ungranted
  capability in manifest), invoke (grant/account check), Composio
  dispatch (account allowlist). Unknown = refused, with evidence.
- **Tenant isolation:** grant rows tenant-keyed under existing RLS
  conventions; `TenantOf`-derived identity on every Studio-side check;
  Fly-side `sprite_labels` + per-connection `AccessPolicy`
  (`fly/connectors.go:101-109`) as defense in depth, never the sole
  control (Studio cannot audit Fly's enforcement).
- **Credentials:** raw provider keys exist only in Fly's store and in
  transit during operator provisioning (via `--key-env`-style handling,
  never logged/persisted — mirror `probe.mjs` redaction discipline).
  Neon holds IDs; Sprites hold IDs; repos hold IDs. Query-auth
  providers additionally require the `gateway_error_messages:false`
  posture where error bodies echo URLs (CONTRIBUTING L101-112).
- **Account IDs** (Fly key-hash truncations, Composio
  `connected_account_id`s) are treated as sensitive metadata: logged
  only in access-controlled audit trails, never in Miniapp output.

## 10. Runtime and release compatibility

- Community-manifest providers: availability follows Fly's release
  train (merge → tag → Sprites release; not immediate). Studio must
  tolerate listed-but-not-yet-live connectors (grant stays pending
  until `ListConnections` shows them).
- Custom API providers: available immediately on apply (no Fly
  release involved) — the fast path for Example B.
- Miniapp runtime client is versioned with `contract.MiniappManifest`
  discipline (external contract — coordinate, never fork): additive
  changes only; `Discover()` degrades gracefully on older runtimes
  (static manifest fallback).
- Grant schema migrations are additive (new optional fields only);
  revocation is always expressible (deny-by-default makes unknown
  states safe).

## 11. The three example walkthroughs

**Example A — Gmail via Composio (search + send, no Gmail code).**
Unchanged: kernel (no new logic; grant check is generic), Fly gateway,
Miniapp runtime client. Changed (userland/config only): operator grants
`{connection: composio-fly-connector, operations: [gmail_search,
gmail_send], account_ref: <acct>}` after a successful test execution;
Miniapp calls `Invoke("gmail_search", args, acct)` / `Invoke("gmail_send",
args, acct)`. No Gmail SDK, OAuth code, or provider logic anywhere in
Studio or the Miniapp — the generic adapter + Composio tool discovery
carry it.

**Example B — New custom API (no Studio/Miniapp rebuild).** Unchanged:
kernel, Miniapp code, Miniapp runtime. Changed: operator authors a
declarative Custom API JSON (base URL, auth placement, test URL,
endpoint allowlist) and applies it via the §6.2 flow (test-then-create
through the existing client); grants reference the new connection ID.
Available immediately — no Fly release train, no Studio release.

**Example C — Specialist provider (OAuth/signing/pagination).**
Determine in order: (1) Custom API suffices (header/query/path-template
+ refresh token)? → Example B path, no code. (2) Truly inexpressible
(OAuth browser flow, custom request signing, stateful pagination
semantics)? → smallest extension: a userland adapter implementing the
§6.4 client interface for that provider, server-side (never on-Sprite),
gated by grants like any capability. Provider-specific code is
justified only by a cited protocol limitation, recorded per adapter;
the kernel still sees only `{connection_id, operations[]}`.

## 12. What we explicitly will NOT build

Per §6 prohibitions, each mapped to its existing owner: connector
marketplace → Fly catalog + `ListConnections`; secrets platform →
Fly injection + existing `secrets/`/`broker/`; second proxy → Sprites
gateway routes; plugin framework → explicit constructor choices
(`NewFakeRegistry`-style seams, no loaders); provider code Fly handles
→ manifests/Custom API (census: 50/50 manifest-sufficient); second
workflow engine → Miniapps own workflows; new authority DB → grant
table in existing Neon alongside existing stores.

## 13. Ordered implementation stages and dependencies

- **Stage 0 — Verify.** Confirm Composio connector mechanics (v3.1
  discovery, named execution, account semantics, key scoping) against
  official docs and, if available, a sandbox connection. No code.
  Dependency: none. Blocks: Stage 3.
- **Stage 1 — Grant records + admission.** Neon schema
  (additive migration), grant CRUD behind approval ceremony, deploy-time
  admission check, revocation flow. Dependency: none. Blocks: 2–4.
- **Stage 2 — Custom API flow.** JSON definition format + test-then-
  create apply verb on the existing client; runbook. Dependency: S1
  (grants must exist to reference). Blocks: Example B.
- **Stage 3 — Composio adapter.** Generic discovery/execution adapter
  with per-call account allowlist; grant-gated. Dependencies: S0, S1.
  Blocks: Example A.
- **Stage 4 — Miniapp client + dynamic discovery.** Runtime Go client
  (`Discover`/`Invoke`/typed outcomes), polling discovery endpoint,
  evidence emission. Dependency: S1. Blocks: Q8/Q9 behavior.
- **Stage 5 — Docs, runbooks, acceptance probes.** Operator runbooks,
  Taskfile targets, red-team probes (confused account, revoked grant,
  unavailable provider, ungranted invoke). Dependency: S1–S4.

## 14. Tests and proof required for each stage

- S0: dated verification notes with doc URLs + sandbox transcripts (no
  credentials in evidence).
- S1: contract tests (grant CRUD round-trip, RLS tenant isolation,
  deny-by-default on unknown/revoked/expired), ceremony integration
  test, migration up/down test.
- S2: stub-E2E apply flow (fake Connectors API per `fly/fake.go`
  precedent), test-failure-blocks-create proof, malformed-definition
  refusal table.
- S3: adapter tests with recorded Composio fixtures (redacted);
  cross-account attempt refused; ungranted-tool attempt refused;
  key-check-pass-but-execution-fail distinguished.
- S4: client unit tests (outcome classes incl. `denied`/`unavailable`),
  dynamic-discovery test (grant added → visible without rebuild),
  evidence-emission test (no secrets/IDs-in-output audit).
- S5: red-team probes green; full `task dev:test*` owner-side; the §17
  gate below.

## 15. Risks, limitations and unresolved decisions

- **Top risk: Composio project-key blast radius.** Mitigated by design
  (per-call account allowlist + test-execution grants) but rests on
  Stage-0 verification of actual key scoping; if scoping is weaker
  than stipulated, per-account keys or exclusion may be required.
- Community-manifest latency (release train) vs Custom API immediacy —
  runbook must route urgent providers to Custom API.
- Fly's gateway internals (Elixir) are opaque to Studio; parity ports
  (`routes.mjs`, `expect.mjs`) are Fly-maintained references, and
  Studio must never fork their semantics.
- `sprite_labels`/AccessPolicy are unauditable defense-in-depth only.
- Query-auth URL-logging exposure is inherent to those providers.
- Unresolved (owner decisions, §17): Composio go/no-go after Stage 0;
  whether grant administration is operator-CLI-only or console-surfaced;
  evidence retention windows for invocation records.

## 16. Migration/compatibility strategy preserving existing Miniapps

Purely additive: no existing Miniapp changes behavior. Grant checks
apply only to manifests declaring capabilities; legacy Miniapps without
capability declarations run exactly as today. The runtime client ships
as a new import path with a static-manifest fallback for older
runtimes. `Discover()` on unmigrated deployments returns the empty set
(deny-by-default), never an error. No data migration: grants start
empty; existing connections continue through current paths until
operators migrate them grant-by-grant with per-grant test calls.

## 17. Implementation acceptance gate

All must hold: (1) an API-key provider onboards end-to-end with zero
Studio code changes (definition + grant + test-call recorded);
(2) a Composio Gmail flow runs with zero provider-specific Miniapp
code; (3) a newly granted capability appears via `Discover()` without
Miniapp rebuild; (4) red-team probes (wrong-account, revoked, unknown,
unavailable) all deny with evidence and no partial effects;
(5) secret audit proves no provider credential in code, repos, Sprite
files, logs, or evidence; (6) §10's nine tests each trace to a passing
proof artifact named in this section's record.
