# Miniapp Studio v0.2.11 — release documentation

Status: **release candidate preparation** on the v0.2.11 framework-freeze
branch based on authoritative `main`
`0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3` (the v0.2.10 merge).
This is a patch release candidate for the v0.2.10 Agent Runtime line.
It is **not tagged, not merged, and not published**; merge, tag,
publication, and hosted production operations remain owner-authority.

The release-record verification details (R/T SHAs, exact gate
results, and evidence paths) are recorded in
`plans/v0.2.11/release-report.md`.

## What v0.2.11 ships

### Compatibility-preserving `wireschema` v1 and in-memory tool descriptions

The exported v0.2.10 `wireschema.Node` and `wireschema.Schema` field
layout and behavior are preserved. Default `wireschema.Of` /
`OfValue` / `MustOf` output remains `json/v1` and is byte-identical to
v0.2.10; `wireschema.SerializationVersion` remains `"json/v1"`.
`wireschema.Parse` retains the published v0.2.10 reader semantics
(any non-empty `version` with a root kind is accepted; malformed
envelopes fail closed).

`wireschema.Schema` v1 remains the **sole persisted schema** and the
sole compatibility format. The agent's richer tool description is a
separate in-memory API derived from Go request types:

- `SchemaV2` / `NodeV2` and `OfV2` / `ValidateV2` describe agent tool
  parameters in memory only. There is no public `ParseV2`,
  `CompatibleV2`, `SchemaV2.Marshal`, or `SchemaV2.Fingerprint`.
- `NodeV2.Fixed` with `Len` distinguishes `[0]T` from `[]T` and
  other fixed arrays from slices. A fixed length without the fixed
  marker, missing array elements, and other malformed nodes are
  rejected by `ValidateV2` and therefore by `OfV2`.
- The `SchemaV2.Format` marker is `"json/v2"` and the envelope has no
  legacy `version` key. It exists only as an accidental-marshal guard:
  the actual published v0.2.10 reader rejects that envelope at its
  missing-version check instead of silently dropping `fixed` / `len`
  metadata. **SchemaV2 is not a supported persisted or interchange
  format.** Applications must not persist or exchange it.

`NodeV2.Omittable` is runtime-only metadata (`json:"-"`) for agent
tool binding and is excluded from serialized wire identity. It is
reconstructed from Go type derivation in memory, not persisted; both
`omitempty` and `omitzero` are rejected in agent tool request shapes.

### Agent definitions, typed tool shapes, and bounded execution

- **Miniapp-owned agent policy:** `sdk.AgentDefinition` +
  `sdk.ValidateAgentDefinition`; runtime hosts bind definitions with
  `execb.BindAgentDefinitions`. Each definition owns the name,
  system prompt, optional model name within the host-selected
  provider (never a provider or credential selector), maximum tool
  set, and turn/tool-call/timeout/output-token bounds.
- **Request narrowing only:** `sdk.AgentRequest.Agent` must name a
  bound definition. Request `Tools` may narrow the definition's
  declared set (never widen it); duplicate or undeclared requests
  fail closed. Requests may lower, never raise, the bound turns,
  tool-call attempts, timeout, or output-token limits.
- **Runtime bounds:** the SDK defines ceilings and prompt/message/
  tool-argument size limits (`MaxAgentTurns`, `MaxAgentToolCalls`,
  `MaxAgentTimeout`, `MaxAgentOutputTokens`,
  `DefaultAgentOutputTokens`, `MaxAgentMessages`,
  `MaxAgentMessageBytes`, `MaxAgentToolArgsBytes`,
  `MaxAgentPromptBytes`). Invalid definitions and requests fail
  before any model generation. System-role messages in a request
  are rejected; the system prompt comes from the bound definition.
- **Typed tool schemas:** `BindCapability` and `BindReadCapability`
  derive an in-memory tool-description schema for each tool;
  `agent.NewEngineWithToolSchemas` binds those schemas to the engine.
  Model-facing tool parameters and runtime argument validation both
  come from the same schema. Malformed arguments, missing required
  fields, null required fields, and wrong JSON types are refused
  before the tool executes. Persisted request/input shapes remain on
  the v1 `wireschema.Schema` path.
- **Accepted tool request shapes:** object, array (variable length
  only), string, boolean, and number, with nested objects/arrays.
  Tool request schemas that contain maps, interfaces/`any`, opaque
  custom marshalers, nullable fields, `omitempty`/`omitzero`/omittable
  fields, `,string` numbers, or fixed arrays (including `[0]T`) are
  refused at bind time because those modifiers are not representable
  in the agent tool schema. Root modifiers are refused as well as field
  modifiers. Object fields present in the schema are
  required; unknown additional object keys in model arguments are
  currently ignored for additive JSON tolerance (closed object
  means no map/any/opaque open nodes, not strict
  `additionalProperties: false`).
- **Tool binding integrity:** `BindAgentToolDescriptors` requires a
  descriptor whose key equals its ID, a valid descriptor that
  explicitly permits the Role 2b executor, an existing typed
  capability binding for that ID, and a capability kind/effect match
  (read-only to read-only, durable-uncertain to mutating effect).
- **Invocation identity and streaming:** `agent.ExecContext` carries
  the bound agent name and a per-turn/per-call invocation identity
  (`Agent`, `CallPrefix`, `CallID`); tool calls execute sequentially
  and each call record gets a distinct ID. Tool attempts (including
  denied/malformed attempts) count against the call budget. Stream
  emit failures stop the turn; assistant text is preserved even when
  the same message also contains tool calls.
- **Providers:** Anthropic construction honors request timeout;
  Google construction honors `MODEL_BASE_URL` and timeout through the
  configured GenAI HTTP client; `ChatModelFromEnvModel` accepts an
  optional Miniapp-declared model name while provider and credential
  selection remain host/operator-owned.

## Explicit behavior changes (not behavior-identical)

These are intentional fail-closed changes in v0.2.11 and must be read
before treating the release as wire/behavior-identical to v0.2.10:

1. **Legacy `agent.Config.Schemas` is rejected by `NewEngine`.**
   v0.2.10 `agent.Config` had a `Schemas` map of legacy
   `wireschema.Schema` values, but that json/v1 shape cannot express
   required versus omittable fields. `agent.NewEngine` now rejects
   **every non-empty `Config.Schemas`** (not only ambiguous array
   shapes) with:

   `agent: legacy json/v1 tool schemas cannot establish required versus omittable fields; use NewEngineWithToolSchemas and wireschema.OfV2`

   Callers that need tool schemas must use
   `NewEngineWithToolSchemas` with `wireschema.OfV2` schemas. Direct
   `NewEngine` callers also must supply a valid bound `AgentDefinition`
   and `TurnPrefix`; declared agent tools require bound v2 tool
   schemas and therefore require `NewEngineWithToolSchemas`.
2. **Mutating/durable agent tools are disabled in retryable Task/Item
   turns.** Until model tool plans have record-once replay,
   retryable agent turns admit only read-only tools. A request that
   selects a durable/mutating tool fails closed **before model
   construction or any provider/effect call** with a record-once
   replay refusal. Flow agent turns remain unsupported and refuse.
3. **Agent tool schemas reject unrepresentable modifiers at bind
   time** (nullable, omittable, `,string`, fixed arrays including
   `[0]T`, maps/interfaces/opaque). Previously bound tools with such
   request shapes must define a representable request type.
4. **Agent identities and bounds are enforced at runtime.** Requests
   must name a bound agent definition; system-role messages are
   rejected; tool lists can only narrow; bounds can only lower; prompt,
   message, and tool-argument sizes are capped. The applicable
   timeout is the minimum positive engine/agent/request bound.

## Module family and release metadata

Five Go modules release together at v0.2.11: `v0.2.11`,
`kernel/v0.2.11`, `runtime/v0.2.11`, `sdk/v0.2.11`, and
`t1/v0.2.11`. No module path changes and no database migrations are
introduced.

- `modules.lock` is generated for v0.2.11 with
  `task release:modules-lock -- --release v0.2.11` and verified with
  `task release:modules-lock:verify -- --release v0.2.11`. The root
  module is intentionally unchecksummed in the lock; nested module
  checksums follow canonical Go module archive rules including root
  `LICENSE` injection when a nested module lacks its own.
- `framework-contract/v0.2.11.json` is generated from canonical
  sources by `cmd/frameworkgen` (whose release/out defaults now
  resolve to v0.2.11) and checked with
  `go run ./cmd/frameworkgen -root . -check`. The final manifest
  records the R source commit and digest; earlier
  `framework-contract/v0.2.10.json` stays as history.

## Compatibility baseline and evidence provenance

The additive proof is against the **real published** root module
`github.com/PithomLabs/miniapp-studio@v0.2.10` fetched from
`https://proxy.golang.org` with `sum.golang.org` verification:

- module zip sum `h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`
- module `go.mod` sum `h1:GuFbX3aTZcS6FP0mzRp1CAFcpWZzYe4m9RNWr3eHNVk=`
- Go toolchain: Go 1.27.3 (module `go` directives 1.27.3)

The proof covers: v0.2.10 output read by the candidate reader;
candidate default output byte-identical to v0.2.10 output; candidate
default output read by the real v0.2.10 reader; the versionless
in-memory v2 envelope rejected by the real v0.2.10 reader if
accidentally marshaled; an unchanged consumer with an unkeyed
`wireschema.Node` and seven-field `Schema` compiling against both;
and affected export/doc diffs for `wireschema`, `sdk`, and `runtime`
packages. Evidence and fixture hashes are recorded in the release
evidence directory.

**Nested-tag caveat (honest):** published nested v0.2.10 module tags
(`kernel/v0.2.10`, `runtime/v0.2.10`, `sdk/v0.2.10`, `t1/v0.2.10`)
are absent on the remote and Go proxy even though the v0.2.10
`modules.lock` lists them. Therefore only the root v0.2.10 module
archive is a published baseline; `sdk`/`runtime` export comparisons
use the authoritative `main` tree at `0369cb2` (tree-identical to the
v0.2.10 release content) and are labelled that way in the evidence.

A staged, pre-publication file-`GOPROXY` consumer proof
(`task release:staged-consumer`) builds a fresh consumer with empty
module/build caches and no `replace` directives from the staged
v0.2.11 module archives and compares nested archive sums with
`modules.lock`. It is **staged evidence only**; official
`proxy.golang.org`/`sum.golang.org` verification of v0.2.11 is
post-publication and owner-run (`NOT RUN` here).

## Verification lanes and honest status

Release verification keeps lanes distinct and never claims another
lane's acceptance:

- **CI/static + hermetic unit lanes** (`dev:check`, `kernel:check`,
  `kernel:test`, `t1:test`, `runtime:test`, `sdk:test`, `sdk:offline`,
  `policy:check`, `skills:check`, `dev:admit:check`,
  `release:catalogue-lock`, `release:frozen-diff`,
  `release:gates:ci-parity`, `frameworkgen -check`,
  `dev:test:hermetic`, `dev:test:scripts`, and
  `release:gates:hermetic`) are recorded at clean R.
- **Local Docker PG18 database lane** (`task release:gates:db`, root
  DB packages + `runtime:test:db` with exact count pins) is an
  approved local runner lane, separate from hermetic and from CI.
- **Compatibility proof** (`task release:compat:v0210`) fetches the
  real published v0.2.10 baseline from the official proxy/sumdb and
  compares it with the clean-R candidate.
- **Owner-terminal/hosted lanes** (Neon/hosted Fly acceptance,
  official v0.2.11 proxy/sumdb verification, live provider/voice
  gates) are **NOT RUN** in this preparation; v0.2.10 live evidence
  is unchanged and no live credentials or model spend are authorized
  here.

A check that was not executed is reported as `NOT RUN`/`SKIP`/blocked
with its reason, never `PASS`. Exact clean-R/T command logs, exit
codes, target SHAs, tree states, Go version, and gate counts are in
`plans/evidence/v0.2.11/` and summarized in
`plans/v0.2.11/release-report.md`.

## Migration guide (v0.2.10 → v0.2.11)

- **No module path changes; no migrations.**
- **Default wire schemas are unchanged:** persisted/default json/v1
  `wireschema` records remain readable by v0.2.10 and the candidate.
  Existing v1 consumers need no change.
- **There is no persisted json/v2 format:** `SchemaV2` is an in-memory
  tool-description type only. Do not persist or exchange it. Persisted
  request/input shapes remain `wireschema.Schema` v1, and existing v1
  consumers need no change.
- **Migrate agent engine callers:** replace non-empty
  legacy `Config.Schemas` with a `NewEngineWithToolSchemas` call and
  `wireschema.OfV2` request schemas. Supply a bound
  `sdk.AgentDefinition` and `TurnPrefix`.
- **Migrate agent hosts:** bind tool descriptors (Role 2b allowed)
  and typed read/write capabilities first, then
  `BindAgentDefinitions`; ensure capability request types use only
  representable required shapes (no `omitempty`, nullables, `,string`,
  fixed arrays, maps, interfaces, or opaque types). Mutating/durable
  tools stay fail-closed in retryable Task/Item turns until
  record-once replay exists.
- **Narrow requests:** requests may only lower bounds and narrow the
  declared tool set; system-role messages are refused.

## Framework freeze (v0.2.11)

Miniapp Studio v0.2.11 is the frozen framework baseline for Kernel,
Runtime, SDK, T1, core lifecycle/authorization/effects/execution
machinery, existing provider-neutral APIs, and extension boundaries.
Only reproducible bug fixes, security fixes, necessary
reliability/compatibility corrections, and documentation corrections
matching actual behavior are accepted in core.

Every future core change requires a demonstrated defect or regression,
a reproduction test, a focused correction, regression coverage, and
relevant compatibility and release-gate evidence. New framework
capabilities, general-purpose abstractions, external provider
integrations in core, convenience/speculative APIs, alternative
implementations of existing lifecycle/effect/authorization/scheduling/
persistence machinery, and architecture-changing refactors without a
demonstrated defect are not accepted.

Normative policy: `docs/architecture/freeze-guidance.md`.
Extension-only provider rule: `docs/architecture/library-extensions.md`.
Provider inventory and migration plan:
`docs/architecture/provider-integrations.md`.

## Public API inventory (v0.2.11)

The frozen public surface is covered by the module export-freeze tests and
goldens:

| Module | Frozen packages / golden |
|---|---|
| root `github.com/PithomLabs/miniapp-studio` | `spec`, `connector` — `policy/export_freeze_test.go`, `policy/testdata/exports.txt`; `wireschema` — standalone `wireschema/export_freeze_test.go`, `wireschema/testdata/exports.txt` (leaves historical manifests and `policy/testdata/exports.txt` untouched); v1 wire compatibility is additionally checked against published v0.2.10 by `scripts/release/compat-v0210.sh` |
| `sdk` | `.`, `./policy` — `sdk/export_freeze_test.go`, `sdk/testdata/exports.txt` |
| `kernel` | `.`, `./audit`, `./authz`, `./dryrun`, `./idempotency`, `./identity`, `./journal`, `./kerneltest`, `./minirun`, `./pgstore`, `./receipts`, `./retry`, `./tenant` — `kernel/export_freeze_test.go`, `kernel/testdata/exports.txt` |
| `t1` | `.`, `./approvals`, `./config`, `./durable`, `./evalkit`, `./evidence`, `./httpbound`, `./identity`, `./lifecycle`, `./observe`, `./policy`, `./providerkit`, `./resilience`, `./river`, `./runlib`, `./webauth` — `t1/export_freeze_test.go`, `t1/testdata/exports.txt` |
| `runtime` | `.`, `./acc`, `./agent`, `./agentchannel`, `./execa`, `./execb`, `./fx`, `./ingress`, `./migrate`, `./operator`, `./voice` — `runtime/export_freeze_test.go`, `runtime/testdata/exports.txt` |

Import-boundary gates: `runtime/agent/eino_boundary_test.go`,
`runtime/voice/voice_boundary_test.go`, and
`policy/provider_sdk_boundary_test.go` (with
`policy.DefaultBoundaryConfig().SDKPrefixes`).

`wireschema.SchemaV2` is an explicitly in-memory agent tool-description type:
`OfV2` and `ValidateV2` are retained; public `ParseV2`, `CompatibleV2`,
`SchemaV2.Marshal`, and `SchemaV2.Fingerprint` are not part of the v0.2.11
public API. Persisted schemas remain v1 `wireschema.Schema`.

## Library extensions (specification and inventory; implementation deferred)

External provider integrations must be supplied through independently
versioned Go library extensions using existing Studio public contracts.
No provider-specific SDK or adapter may be added to Studio core.

- Architecture specification: `docs/architecture/library-extensions.md`
  (provider-neutral operations, contracts/adapters/credentials separation,
  SDK confinement, honest provider declarations, management-plane separation,
  ordinary Go modules, no plugin loader/runtime).
- Provider inventory and migration sequence:
  `docs/architecture/provider-integrations.md` (six model providers in
  `runtime/agent`, two voice providers in `runtime/voice`, connector SDK
  categories in `policy/boundary.go`, no production vector store).
  Existing integrations are preserved and migrated incrementally; no
  representative extension is implemented in this freeze-only scope.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.11.**
- **Official v0.2.11 proxy/sumdb verification is NOT RUN**
  (pre-publication; owner-run post-publication).
- **Nested v0.2.10 module tags are absent** remotely/proxy; the
  nested baseline caveat above applies to `sdk`/`runtime` export
  comparisons.
- **Durable/mutating agent tools remain disabled** in retryable
  Task/Item turns pending record-once replay for model tool plans;
  only read-only tools are admitted there. This is fail-closed, not a
  silent fallback.
- **No new live provider/voice proof was run for v0.2.11.** The
  v0.2.10 live model/voice transcripts remain historical evidence;
  ElevenLabs streaming remains deferred from v0.2.10.
- **Tags/publication: NONE created.** Merge, tag, publication, and
  hosted production authority remain with the owner. The authorized
  delivery boundary is a local topic branch; pushing or opening a draft
  PR requires separate owner authorization.
