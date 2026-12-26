# Framework freeze + agent guidance (G5-06)

How the framework contract freezes, how changes are classified after
freeze, and how coding agents work within it. Normative sources:
V3 §§25–27, the current `framework-contract/v0.2.12.json`,
`docs/architecture/api-v3-authoring.md`,
`docs/architecture/growth-gate-template.md`,
`docs/architecture/library-extensions.md`, and
`docs/architecture/provider-integrations.md`.

## v0.2.12 framework freeze (current)

Miniapp Studio v0.2.12 is frozen as the current framework baseline,
superseding the v0.2.11 freeze. v0.2.12 closes G-01 (stale `PENDING`
effect ownership) within the existing K5/K6 contracts; see
`docs/release-v0.2.12.md`. The freeze covers Kernel, Runtime, SDK, T1,
core lifecycle, authorization, effects and execution machinery, existing
provider-neutral APIs, and extension boundaries.

After the v0.2.12 freeze, core changes are accepted only for:

1. reproducible bug fixes;
2. security fixes;
3. necessary reliability and compatibility corrections;
4. documentation corrections that match actual behavior.

Every future core change MUST include a demonstrable defect or regression, a
reproduction test, the focused correction, regression coverage, and the
relevant compatibility and release-gate evidence.

The following are not accepted in core: new framework capabilities; new
general-purpose abstractions; new external provider integrations; convenience
or speculative APIs; alternative implementations of existing lifecycle,
effect, authorization, scheduling, or persistence machinery; and refactoring
that changes architecture without fixing a demonstrated defect.

A new feature MUST be considered as an extension library first. A missing
framework capability is escalated through the Framework Growth Gate and owner
approval; it is not an excuse for incremental core expansion. External
provider integrations are governed by
`docs/architecture/library-extensions.md`; the current provider inventory and
migration sequence are in `docs/architecture/provider-integrations.md`.

## Freeze boundary

At G6, the owner approves freezing the observable framework
contract: release manifest identity + digests, module/API
versions, Kernel K1–K8 contract, API v3 identity, T1 catalogue
identity, role/target matrix, Capability catalog digest, EX
registry version+digest, Skills/template digests, validator and
enforcement identities, config/spec/manifest schema identities,
PG18-only commitment, and compatibility constraints. Internal
implementation may still change compatibly; observable behavior
may not change silently. The G3/G5 manifests are candidates —
no freeze is claimed before the owner's G6 approval.

## Running the freeze gate

`task framework:check` is the composed release gate. It runs, in
order: manifest integrity (`framework:manifest`), `dev:check`,
`policy:check`, `kernel:check`, `kernel:test`, `sdk:offline`,
`sdk:test`, `skills:check`, `dev:test:scripts`,
`dev:test:hermetic`, `runtime:test`, `t1:test`, `dev:test` (P7
local PG18), `runtime:test:db` (PG18 `-race`). It fail-closes if
a required check disappears from the manifest or the taskfile
composition (strict set equality — see
`policy.ValidateFrameworkComposition`). Hosted legs
(`dev:test:neon`, kernel T2, Fly proofs) are owner-terminal and
never implied by a local green.

## Change classes after freeze (V3 §26.5)

| Proposal | Treatment |
|---|---|
| Bug/security fix preserving behavior | Patch release + regression evidence + frozen-contract check |
| Internal refactor/perf | Allowed if observable behavior stable |
| Domain-specific feature | Stays in the Miniapp unless Growth Gate proves framework responsibility |
| Implement existing Capability | Allowed within frozen ID/version/contract + policy |
| New Capability/facility | Growth Gate + explicit owner approval, versioned release |
| New dependency/engine/DB/PaaS/provider/target/credential model | Owner decision + Growth Gate + compat/security evidence |
| New public API / breaking contract | Separately versioned contract + migration plan (not a patch) |
| New Kernel primitive / K9 / second store | Prohibited under freeze; future separately-approved Kernel contract only |
| New numbered role / hosted control plane | Rejected (conflicts governing architecture) |

## Compatibility and deprecation

- Tightening classes apply to policy/contract changes:
  `warn`, `block-new`, `rebuild-required`,
  `bounded-grandfather` (explicit expiry — silent grandfathering
  rejected), `revoke-stop` for critical cases
  (`admit.ClassifyTightening`).
- Deprecated surfaces follow the legacy-shim pattern used for
  `Load`/`LoadEnv` (deprecate → admission rule → removal at a
  version boundary), never silent removal.
- Migration state moves one step per rollout (compatibility
  window enforced in `deploy.Rollout`); paired rollback restores
  artifact+config+policy+migration together. Business effects
  already applied are never auto-compensated.

## Coding-agent workflow (API v3, summary)

1. Verify repo/branch/HEAD/worktree state and read the governing
   plan card, manifest, and relevant Skills before editing.
2. Classify the change (2a / 2b / UI-Edge / Shared Contract /
   Capability consumer / Test Fixture / Infrastructure) and name
   destination package + permitted/forbidden imports up front.
3. Discover existing lifecycle facilities and Capabilities
   (catalog `policy/catalog.json`); reuse, never rebuild.
4. Implement with typed SDK forms; declare Permission,
   LogicalKey, Uses, Version honestly. Declarations are not
   grants — runtime authority checks grants at invocation.
5. Run local static/admission checks; fix diagnostics by fixing
   code, never by disabling checks.
6. Run runtime/conformance checks for what static analysis
   cannot prove (grants, targets, dynamic refs, Effect
   certainty, fencing, budgets). Hosted behavior is NOT RUN
   until owner-authorized and evidenced.
7. Submit with evidence: role classification, API/capability
   use, authority statement, digests, test output, compat
   impact, limitations. (Full text:
   `docs/architecture/api-v3-authoring.md`.)

## Missing-Capability escalation

If a required framework capability does not exist: STOP growing
private workarounds (raw provider clients, private imports,
validator circumvention). File a Framework Growth Gate proposal
(`docs/architecture/growth-gate-template.md`) with evidence from
independent Miniapps or a cross-cutting safety invariant. Agents
prepare proposals; only the owner approves expansion. Work that
must proceed without the capability stays inside the Miniapp
(Role 2b) behind declared Capabilities, honestly recorded as a
catalog gap (deferred/unsupported), never silently promoted to
supported.
