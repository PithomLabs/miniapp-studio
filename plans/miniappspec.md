# MiniappSpec — Comprehensive Documentation

## 1. What it is

MiniappSpec is the versioned JSON contract defining one
miniapp: identity, data model, UI, workflows, capability
operations, business capabilities, governance policies,
test fixtures, presentation, and metadata. One file per
app at `<workspace>/<app-id>/miniappspec.json`. Schema
version `miniappspec/v1`, matched exactly
(`spec.SchemaVersion`); unknown versions are rejected.
Authoritative implementation: `spec/` (`types.go`,
`validate.go`, `hash.go`, `path.go`, `primitives.go`).

A workflow definition is a section of the spec, not a
separate language.

## 2. Document structure

| Section | Required | Purpose |
|---|---|---|
| `app` | yes | Identity: id, slug, name, version, owner (tenant anchor) |
| `data` | yes | Logical entities + named bounded queries |
| `ui` | yes | Pages of reusable components |
| `workflows` | no | Triggered, ordered step lists |
| `capabilities` | yes | Logical connector operations the app may invoke |
| `business` | no | Outcome-oriented capabilities (user-visible) |
| `policies` | yes | Roles, confirmation policy, run limits |
| `fixtures` | yes | Deterministic dry-run cases (may be empty) |
| `presentation` | no | Theme + layout tokens |
| `metadata` | yes | Schema version, content hash, provenance |

## 3. Section reference

**app.** `id` (DNS-safe slug, ≤63), `slug`, `name`
(≤256), `description?`, `appVersion` (semver `X.Y.Z`),
`owner` (opaque tenant label, ≤256, non-empty). Owner is
the tenant anchor: app IDs are unique per tenant and
persistence/resources scope by (tenant, app). It is
compared against the authenticated tenant — never proof
of authorization by itself.

**data.** `entities[]`: name (identifier), typed fields
(7 types), `source` binding `{capability, entity}` to
the serving connector operation. `queries[]`: named
bounded reads with filters (8 operators), sorts, limit,
aggregates (`count|sum|avg`). No duplicate names.

**ui.** `pages[]` (≤64): id, title, path, components
(≤64 each). Components come from a closed 10-type
vocabulary (dashboard, metric-card, table,
record-detail, form, action-button, chart,
permissions-card, run-result, status-panel) with a
strict per-type field matrix (e.g. table requires
binding + columns resolved against the entity).
Unknown types or off-matrix fields are rejected.

**workflows** (≤32, ≤32 steps each). Each has an id,
a trigger (v1: `manual` only), optional typed inputs,
and ordered steps. Step types are closed: `connector-
read`, `transform`, `branch`, `bounded-loop`, `notify`,
`finish`, `confirm` — deliberately no write step.
Each step type has an enforced field matrix. Branch
uses guard semantics (falsy condition ends the run).
`bounded-loop` requires `maxIterations` (≤1000).
`confirm` records an approval checkpoint; true
mid-flow parking needs durable execution — approval
gates are enforced at tool-invocation level.

**Inputs** (`${input.<name>}`): closed kinds
`segment`, `scoped-name`, `integer-id`, each fixing
the value shape so substitution stays allowlist-safe
after kind validation + segment encoding.

**capabilities.operations[]**: `{id, connection,
method, paths[], effect, timeoutSecs?,
maxResponseBytes?, executionClass?, effectRisk?,
trustMode?, placement?}`. `method` is GET-only;
`effect` is read-only in v1. `connection` references
a server-side connection ID — never a secret, URL,
or credential. Paths are allowlisted per operation.

**Four-axis classification** (independent, not a risk
scale): execution class A–D (sync / one-shot
background / bounded batch / durable workflow),
effect risk (none/read/draft/reversible/irreversible),
trust mode (dry-run/confirm/autonomous), placement
(local/sprite/machine/hybrid). Absent fields take
restrictive defaults: A / read / confirm / local.
Autonomous is allowed only with risk none|read
(`AutonomousAllowed` — unit-tested independently of
which risks v1 admits).

**business** (D9 split, optional in v1): user-visible
outcome tasks `{id, title, description?, uses[]}`
where `uses` holds internal `kind:id` primitive
references (DEV/agent-only). `BusinessViewOf`
projects an OPS-safe view containing no primitive
identifiers; OPS renderers must consume the view,
never the raw spec.

**policies**: roles (name + actions), confirmation
(`externalWrites` must be `disabled` in v1), limits
(`maxRunsPerDay` ≤100000, `maxActionsPerRun` ≤10000;
zero = unset).

**fixtures[]**: `{name, input?, expect?, workflows?,
inputs?}` — deterministic dry-run cases. Empty
`workflows` + non-empty `expect` means legacy
apply-everywhere; listing workflows scopes value
comparison (other pairs still run structurally).

**presentation**: `theme` (`light|dark`), free-form
string `tokens`.

**metadata**: `schemaVersion` (exact match),
`contentHash` (must equal the computed hash when
present; excluded from hashed content), `provenance`
`{generator, model, createdAt}` — generator metadata
only, never provider credentials.

## 4. Closed vocabularies and bounds

All enums are closed; unknown values fail validation.
Key bounds: 64 pages/app, 64 components/page, 32
workflows, 32 steps, 1000 loop iterations / query
limit, timeouts ≤120s (default 30s), responses ≤1MiB
(default 256KiB), 32 business caps, 64 uses each.

## 5. Validation rules (`spec.Validate`)

- Strict decode: malformed JSON, unknown fields, and
  wrong types rejected with coded errors.
- Presence, enums, identifier charsets, duplicate IDs,
  cross-references (bindings→entities/queries,
  columns→fields, operations→capabilities,
  fixtures→workflows, uses→registered primitives).
- Display hygiene: titles/descriptions/names/owners/
  connections/messages reject control characters and
  bidi overrides (single-line fields reject newline
  too) — terminal output cannot be spoofed.
- Secret tripwire: secret-shaped field names and
  credential prefixes rejected; connection must be an
  ID reference, never a URL or secret.
- Content hash: if `metadata.contentHash` is present
  it must equal the canonical hash.
- Size: `MaxSpecBytes` (1 MiB) enforced **while
  reading** at every entry point (`spec.ReadSpecFile`
  and equivalents) — oversized input is rejected,
  never truncated or buffered.

## 6. Identity, hashing, integrity

- `ContentHash`: SHA-256 over canonical JSON (sorted
  keys; floats canonicalized — documented edge).
- `contentHash` is self-describing, never self-
  certifying: verifiers recompute.
- The hash flows into approval bindings
  (`approve.Binding`), bundle digests
  (`deploy.Build`), run records, and receipts, so
  review → approve → deploy → run all pin the same
  bytes. Any drift fails closed with explicit
  mismatch errors.

## 7. Lifecycle and consumers

```
wizard/generate → validate → review → approve →
test → bundle → deploy → run
```

- `wizard` scaffolds workspaces; `generate` produces
  candidate specs from intent (deterministic prompt,
  redacted intent, validated output, stamped
  provenance).
- `runner.Admit` binds spec + tenant; `Revalidate`
  re-checks before execution; the interpreter
  enforces fixture isolation and read-only v1.
- `approve` binds app/operation/target/permissions/
  digests into a fingerprint owners confirm;
  `testrun` evaluates fixtures to verdicts;
  `deploy` bundles, verifies, transfers, and
  receipts; `run` executes fixture-backed releases.
- Invariants: no stage trusts a previous stage's
  word — each re-reads and re-validates; tenant
  comes from auth context compared against
  `app.owner`, never from the spec alone.

## 8. Security properties

- Closed vocabularies + strict decode: no unknown
  behavior smuggles through.
- Read-only v1: writes rejected at validation AND
  execution; review copy stating read-only is
  enforced, not aspirational.
- Secret hygiene: no credentials in specs (tripwire),
  redacted prompts, secret-free receipts
  (digests only), 0600/0700 workspace files.
- Authorization: tenant anchor compared per
  operation; approvals fingerprint exact bytes;
  consumption is single-use and atomic.
- Robustness: size caps at read time, bounded loops/
  timeouts/responses, deterministic canonical form.

## 9. Minimal example shape

See `spec/testdata/valid_invoice_review.json` for a
complete valid spec. Skeleton:

```json
{
  "app": {"id": "invoice-review", "slug": "invoice-review",
    "name": "Invoice Review Desk", "appVersion": "1.0.0",
    "owner": "acme-workspace"},
  "data": {"entities": [{"name": "invoices", "fields": [
    {"name": "id", "type": "string"}],
    "source": {"capability": "read-invoices",
    "entity": "invoices"}}]},
  "ui": {"pages": [{"id": "home", "title": "Home",
    "path": "/", "components": [
    {"type": "table", "binding": "invoices",
     "columns": ["id"]}]}]},
  "capabilities": {"operations": [{"id": "read-invoices",
    "connection": "prod-docs", "method": "GET",
    "paths": ["/invoices"], "effect": "read"}]},
  "policies": {"confirmation": {"externalWrites":
    "disabled"}},
  "fixtures": [],
  "metadata": {"schemaVersion": "miniappspec/v1"}
}
```

## 10. File index

- `spec/types.go` — all types, vocabularies, bounds,
  `EffectiveAxes`, `BusinessViewOf`
- `spec/validate.go` — full validation rules
- `spec/hash.go` — canonical JSON + `ContentHash`
- `spec/path.go` — `NormalizePath`, `PathAllowed`
- `spec/primitives.go` — D9 primitive registry
