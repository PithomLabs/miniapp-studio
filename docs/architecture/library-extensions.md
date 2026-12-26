# Library extensions for external providers (v0.2.11)

**Status:** Architecture specification for Miniapp Studio v0.2.11. This
document defines how external provider integrations are delivered; it
does not introduce a plugin runtime or any new framework lifecycle.

**Governing rule:** External provider integrations are supplied through
independently versioned Go library extensions that consume Miniapp
Studio's existing public contracts. Provider-specific SDKs and adapters
must not be added to Studio core. This rule accompanies the v0.2.11
framework freeze in `docs/architecture/freeze-guidance.md`.

The reference concept (`extension.md`, prompt9 Part IV) uses vector
search as an example, but the rules apply to LLM/model providers,
voice/speech providers, vector stores/retrieval, external APIs and
business services, and storage/communication/connector providers.

## 1. Provider-neutral operations

Define the domain's common operations independently of any vendor SDK.
For vector search, the illustrative provider-neutral operations are:

- `Upsert`
- `Query`
- `Delete`
- `Describe` / `Stats`

These are examples, not a universal operation set. A provider extension must
explicitly declare operations it does not support, operations with restricted
semantics, and provider-specific behavior. Do not force providers into a
false lowest-common-denominator interface.

## 2. Existing Studio contracts to use

Extension libraries use these existing contracts instead of duplicating
framework machinery:

| Responsibility | Existing Studio contract |
|---|---|
| Typed mutating/provider operation | `sdk.Capability[Request, Response]` in `sdk/refs.go` |
| Side-effect-free read | `sdk.ReadCapability[Request, Response]` in `sdk/refs.go` |
| Capability identity and provider declarations | `sdk.CapabilityDeclaration` (`Name`, `Kind`, `RequestType`, `ResponseType`, `Limits`, `Idempotency`) |
| Idempotency | `sdk.ProviderIdempotency` / `sdk.ProviderIdempotency{Mode, Scope, Retention}` and `sdk.RetentionKind` |
| Provider limits | `sdk.Limits` / `sdk.CountLimit` / `sdk.RateLimit` |
| Tenant-bound connection | `sdk.Connection` and `sdk.ProviderRequest`/`sdk.ProviderResponse` |
| Role/effect descriptor | `connector.Descriptor`, `connector.EffectClass`, `connector.CapRole` |
| Runtime binding | `execb.BindCapability`, `execb.BindReadCapability`, `execb.BindAgentToolDescriptors`, `execb.BindAgentDefinitions` |
| Agent authorization gate | `runtime/agent.gateTool` and `runtime/execb` operation `Uses` checks |

The extension is responsible for provider-specific translation only. It must
not duplicate lifecycle, credential ownership, tenant authorization, retries,
effects, or reconciliation logic already owned by Studio.

## 3. Required architecture principles

### A. Separate provider-neutral operations from vendor SDKs

The operation contract is defined in provider-neutral terms. Vendor SDK types
stay behind the extension boundary and must not leak into the capability
declaration or caller-facing API.

### B. Separate contracts, adapters, and credentials

Keep these distinct:

1. provider-neutral capability contract;
2. extension interface;
3. provider-specific adapter;
4. tenant-bound connection and credentials;
5. actual provider availability and restrictions.

Never place credentials, tenant authorization, or lifecycle ownership in an
extension. Use the existing `sdk.Connection` passed by the engine.

### C. Confine provider SDKs

Every provider SDK import and provider-specific implementation must live in
its extension library. Studio core consumes only provider-neutral contracts.

Enforce with:

- compile-time import-boundary tests (pattern: `runtime/agent/eino_boundary_test.go`
  and `runtime/voice/voice_boundary_test.go`);
- dependency policy checks and explicit extension dependency allowlists;
- provider contract/conformance tests.

### D. Model provider behavior honestly

Each extension must document and declare:

- supported operations;
- unsupported or restricted operations;
- authentication and tenant-connection requirements;
- provider-specific transport and API behavior;
- rate and concurrency limits (`sdk.Limits`), including explicit unknown state;
- error classification;
- idempotency mode, scope, and retention;
- reconciliation support where applicable.

Use `EffectReadOnlyExternal` for genuinely read-only operations and the
appropriate durable effect classification for mutations. Declare
`ProviderHonorsEffectID` only when the provider's own semantics implement that
guarantee; otherwise declare `NoProviderIdempotency` and do not blindly retry.
Read-only capabilities must use `IdempotencyNotApplicable` and
`RetentionNotApplicable`, as enforced by `sdk.ValidateCapabilityDeclaration`.

### E. Keep management-plane operations separate

For services such as vector databases, provisioning indexes, collections,
dimensions, metrics, and other administrative configuration remain
out-of-band unless an existing Studio contract explicitly authorizes them.
The extension exposes only the least-privilege data-plane operations
needed by the application.

### F. Extensions are ordinary Go libraries

Prefer independently versioned Go modules or packages imported and composed
explicitly by consuming applications. Do **not** build:

- a dynamic plugin loader;
- a hosted extension control plane;
- a new provider orchestration runtime;
- a global mutable registration mechanism;
- a new framework lifecycle.

Applications choose which extensions to include, and provider-specific
dependencies must not be imposed on applications that do not use them.

## 4. Effect and idempotency declarations

- **Read-only operation:** implement `sdk.ReadCapability`; declare
  `CapabilityReadOnly`; use `IdempotencyNotApplicable` and
  `RetentionNotApplicable`; expose only the side-effect-free `Read` path.
- **Mutating operation:** implement `sdk.Capability` (`Call`, `Reconcile`,
  `Classify`); declare `CapabilityMutatingEffect`; use
  `ProviderHonorsEffectID` with a non-empty scope and valid retention, or
  `NoProviderIdempotency` with not-applicable retention.
- **Limits:** declare known concurrency and rate limits; unknown bounds must
  be explicit rather than silently treated as unlimited.
- **Financial/irreversible effects:** follow the existing Layer 3 effect
  rules; do not introduce a parallel effect engine.

## 5. Provider configuration and conformance

Every extension should provide an independent test suite covering:

- provider-neutral operation contract behavior;
- unsupported operation declarations;
- request/response serialization and error classification;
- idempotency declarations and retention semantics;
- limits and rate/concurrency behavior;
- read-only versus mutating capability separation;
- import confinement and dependency allowlist;
- integration through `execb.BindCapability` / `BindReadCapability` and
  existing authorization descriptors.

A representative extension implementation is a follow-up deliverable. In
the v0.2.11 freeze scope, this document establishes the specification and
migration direction only.
