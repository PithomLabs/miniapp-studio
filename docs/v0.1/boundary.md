# Studio-vs-Miniapp boundary (v0.1.0)

One sentence: **Studio governs and delivers; Minapps execute.
Nothing executes in Studio; nothing governs in a Miniapp.**

## Ownership

| concern | owner |
|---|---|
| Tenant conversations, requirements, clarification | Studio (`intake/`, control plane) |
| Code generation from intent | Studio (`generate/`, `geninput/`, `genbuild/`) |
| Static rails (imports, determinism, transport, crash, coverage) | Studio (`admit/`) |
| Owner approval ceremony | Studio (`approve/`, ceremony-bound digests) |
| Trusted packaging + brokered deployment | Studio (`artifact/`, `deploy/`) |
| Business execution (Classes A–D) | Miniapp (`kernel/minirun`, `t1/durable`, `t1/river` workers) |
| Miniapp-owned state (domain + kernel + durable + river tables) | Miniapp (its own Postgres) |
| Tenant identity, authorization, scope, execution state | Studio records / Miniapp runtime (never MiniappSpec) |

MiniappSpec v4 records what humans discussed and decided (user
intent). It authorizes nothing: approval binds Studio's approved
task and scope; deployment binds the approved artifact.

## Enforcement (programmatic, not advisory)

- **Zero Studio imports**: the reference Miniapp module has no
  `miniapp-studio` requirement; `TestNoStudioImports` (recursive)
  plus `go list -deps` closure proof fail loudly on violation.
- **No second authorities**: T1 packages carry boundary
  conformance suites (no second K1/K3, no second retry
  authority, telemetry never satisfies audit).
- **Admission rails**: `admit/` statically verifies every
  Miniapp (determinism, transport sealing, crash tests,
  coverage, class binding, closure digests).
- **Technology boundary**: `task policy:check` gates Studio's
  own dependencies, pool construction, and endpoint policy.
- **Independence battery**: the reference Miniapp builds,
  migrates, serves, and passes UI/CLI/webhook legs with a
  clean environment (no Studio vars, process, or imports) —
  `task mompop:indep:probe`.

## Handoff proof

E5 acceptance matrix (`plans/evidence/v0-impl/studio-matrix-v1.md`)
plus the E4 independence evidence (`golden2-v1.log`): the
reference Miniapp runs with Studio stopped, on its own
database, through its own adapters.
