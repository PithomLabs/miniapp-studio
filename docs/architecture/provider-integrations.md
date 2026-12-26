# Provider integration inventory and migration plan (v0.2.11)

**Status:** Inventory and migration plan accompanying the v0.2.11 framework
freeze. The extension-only architecture rule is in
`docs/architecture/library-extensions.md`. Existing provider behavior is
preserved; no provider is removed or migrated as part of this freeze.

## 1. Current inventory

| Integration area | Current implementation | Vendor SDK / transport | Classification |
|---|---|---|---|
| Model providers | `runtime/agent/providers.go`: `Provider` catalog for `openai`, `anthropic`, `google`, `openrouter`, `subq`, `meta`; `ChatModelFromEnv` / `ChatModelFromEnvModel` | Eino and Eino-ext adapters, `github.com/meguminnnnnnnnn/go-openai`, `github.com/anthropics/`, `google.golang.org/genai` | Existing core integration; requires the existing public `agent.Model` / `agent.ModelFactory` seam (`runtime/agent/model.go`, `runtime/execb.SetAgentModelFactory`) to be exposed through ordinary application composition |
| Voice/speech providers | `runtime/voice/deepgram.go`, `runtime/voice/elevenlabs.go`; `voice.Voice` bundles STT/TTS | Deepgram Go SDK, ElevenLabs Go SDK | Existing core integration; requires the existing public `voice.Voice` / `execb.SetVoiceFactory` seam (`runtime/execb/voice.go`) to be exposed through ordinary application composition |
| Connector/external-service SDKs | `policy/boundary.go` SDK prefix list: Slack, GitHub, Stripe, Twilio, SendGrid, Resend, Box, Intercom, HubSpot | Provider SDKs; no adapter imports in core outside the policy list | Compatible with application/extension libraries today; no core integration to preserve |
| Generic outbound HTTP connector | `t1/providerkit` (`Client`, `Sender`, `GetJSON`, `PostJSON`, `VerifyWebhook`) | Provider-neutral HTTP/transport helper | Framework provider-neutral seam; no vendor SDK |
| Vector stores / retrieval | None in production code; `extension.md` documents the Pinecone reference only | None yet | New integrations must be extension libraries from day one |

Additional existing confinement mechanisms:

- `policy.DefaultBoundaryConfig().SDKPrefixes` in `policy/boundary.go` bans
  the listed provider SDK prefixes from framework core directories.
- `runtime/agent/eino_boundary_test.go` confines Eino/Eino-contrib imports to
  `runtime/agent`.
- `runtime/voice/voice_boundary_test.go` confines Deepgram/ElevenLabs imports
  to `runtime/voice`.
- `policy/provider_sdk_boundary_test.go` pins that the provider SDK list is
  enforced in core and remains usable in application/extension directories.

## 2. Classification rules

Each integration is assigned exactly one class:

1. **Already extension-based** — provider SDK and adapter live in an
   independent Go module/package outside Studio core.
2. **Can move into a library without core changes** — provider-neutral seam is
   already public and sufficient.
3. **Requires an existing public framework seam exposed through ordinary
   application composition** — a public seam exists, but production wiring
   currently constructs the provider internally.
4. **Blocked by a missing framework capability** — must be escalated through
   the Framework Growth Gate rather than implemented as an ad-hoc core change.

Current model and voice integrations fall into class 3: `runtime/agent` and
`runtime/voice` currently own the adapters, and the `execb` hosts expose
`SetAgentModelFactory` / `SetVoiceFactory` seams for application composition.
Migrating them into first-party extensions is a controlled follow-up, not a
v0.2.11 freeze prerequisite. Existing providers must keep their behavior until
their replacement extension is verified.

## 3. Migration sequence

1. **Establish one canonical extension-library convention** using
   `docs/architecture/library-extensions.md` and the existing SDK contracts.
2. **Build one representative extension first** (deferred by the owner’s
   current freeze-only scope). The vector-search example in `extension.md`
   would expose `Upsert`, `Query`, `Delete`, and `Describe` through existing
   `sdk.Capability` / `sdk.ReadCapability` contracts.
3. **Add import-boundary and provider-conformance tests** for the extension
   and any extension dependency allowlist.
4. **Migrate existing external integrations incrementally** from
   `runtime/agent` / `runtime/voice` into first-party extensions, preserving
   behavior, credentials, tenancy, configuration, and live-test coverage.
5. **Ensure applications can select and version extensions independently**
   through ordinary Go module dependencies.
6. **Prevent provider SDKs from returning to core** through the boundary tests
   and policy checks above.

No representative extension or provider migration is implemented in this
owner-approved freeze-only scope. Management-plane operations (for example,
creating vector indexes or collections) remain out-of-band unless an existing
Studio contract explicitly authorizes them.
