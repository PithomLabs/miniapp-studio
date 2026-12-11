# G3-01 design note — EX policy registry home, schema, honesty rules

Date: 2026-12-11. Base: f418470 (on 6406f4d, ancestry in origin/main
0fef066 verified). Authority: prompt20 §3 G3-01, V3 §15, prompt4 §13.

## Home decision: `policy/` (evidence-backed)

Consumers of the registry: admission (`admit/`), Skill generation
(G3-02), Capability catalog (G3-08), framework manifest (G3-09), and
`task policy:check` validation.

- `policy/boundary.go:88` states the layering doctrine explicitly:
  "policy must not import admit — layering". Homing the registry in
  `admit/` would force `policy/cmd/check` (the natural validator home)
  to import `admit`, violating that doctrine.
- Homing in `policy/` creates exactly one new edge, `admit -> policy`.
  No cycle: `policy` does not import `admit` (verified by grep; the
  boundary carve-out lists exist precisely to keep it that way), and
  the core-package bans in `policy/boundary.go` target provider SDKs/
  DB drivers, not intra-repo policy imports.
- `policy/` is already the technology-boundary gate package
  (deps/boundary/endpoint/exports); a framework-policy registry is the
  same kind of object, and `policy:check` composition needs no new
  import direction.

Rejected: `admit/` home (layering violation above; also drags the full
admission engine into every consumer). Rejected: JSON-only file with no
typed Go API (consumers would re-implement schema/validation — the
duplicate-semantics failure mode the registry exists to prevent).

## Form

- Canonical data: `policy/exregistry.json` — one versioned (schema
  `version: 1`), machine-readable document, EX-01..EX-13 records.
  Committed bytes are the hashed input; digest = SHA-256 hex of the
  file bytes (no self-referential digest field inside the hashed doc;
  digest is computed/published, G3-09 manifest binds it).
- Typed API: `policy/exregistry.go` embeds the JSON (`embed.FS`),
  exposes `Record`, `LoadEXRegistry()`, `EXRegistryVersion/Digest`,
  and `ValidateEXRegistry(reg, repoRoot)` returning findings.
  Validation is fail-closed on: wrong schema version, incomplete or
  duplicate ID set (must be exactly EX-01..EX-13), missing required
  fields, unknown LC stage / role / target / severity / guarantee /
  tightening values, unresolvable enforcement file or symbol,
  unresolvable negative-test reference, unknown Skill reference.
- Consumption: `admit` loads + validates at `CheckEx` entry and emits
  a `policy/ex-registry` finding on any invalidity (admission refuses
  to proceed on a broken registry); `policy/cmd/check` runs the same
  validation inside `task policy:check`. Generation of matrices
  (LC×EX, Twelve-Factor×EX) by `policy/cmd/exregistry` into
  `docs/architecture/ex-traceability.md` with a drift test (G3-04
  generalizes the mutation proofs).

## Honesty rules (Prompt20 G3-01 + V3 §15)

- `enforced: true` requires BOTH a resolvable enforcement binding
  (file exists; named symbol present when given) AND ≥1 resolvable
  executable negative test (`path#TestName` present in that file).
  Anything else claiming enforcement fails validation.
- `enforced: false` requires `guarantee: bounded`, a concrete `gap`
  statement, and a named `follow_up` card. Expected at v1: EX-05
  (no enforceable egress point today; target axis lands G3-03,
  resolution G4-07), EX-08 (role/target matrix lands G3-03),
  EX-11 rolling-update half (G4-05). Their records still bind the
  partial mechanisms that exist today and reference real tests where
  resolvable, but are never *represented* as enforced.
- Guarantee classes: `typed` (type/construction enforced), `detected`
  (static/admission check), `bounded` (partial or compensating
  controls; residual stated in `gap`/`remediation`).
- Provenance of definitions: EX-01..07 invariants + enforcement points
  + negative-proof sketches from `roadmap3_consolidated.md` §5 table
  (lines 219-229); EX-08..13 one-line invariants from `prompt4.md`
  §13 (lines 385-399); schema fields from V3 §15 + prompt4 §13 +
  Prompt20 G3-01. The referenced planning-era `d3-policy-v1.log` was
  not found under `plans/` in this worktree (searched); definitions
  were recovered from the two surviving sources above, which the V3
  plan cites as their provenance. Recorded here so the checkpoint can
  falsify it.

## Per-EX binding inventory (verified by grep this session)

- EX-01 `gateway/supervisor.go` env allowlist; tests
  `TestSupervisorChildEnvIsAllowlisted`,
  `TestSupervisorExtrasRefuseSecrets`. typed.
- EX-02 `runtime/fx/fx.go` entry identity fence + grants/RLS; test
  `TestExecuteForgedIdentityRefused`. typed.
- EX-03 `admit/substrate.go` target/substrate admission; test
  `TestSubstrate_ManagedPostgresNamed` (+ config Managed deny).
  detected.
- EX-04 `gateway/supervisor.go` kill-tree/timeout supervision; tests
  `TestSupervisorWaitTimeoutKillsTree`, `TestFxDeadlineCancelHolds`.
  bounded (host-local supervision; Fly process bounds are G4).
- EX-05 no enforceable egress point; partial: substrate fail-closed
  on unknown values. bounded-gap → G3-03 target axis + G4-07.
- EX-06 `admit/closure.go` dependency/runner guards + fx Effect path;
  test `TestRunnerUsage_DBOSVsManifestRiver_Fails`. detected.
- EX-07 `runtime/execa` dispatch state machine; test
  `TestReconcilePaths`. typed.
- EX-08 `admit/classbind.go` class↔runner/durable binding today;
  gap → G3-03 role/target matrix. bounded-gap.
- EX-09 `broker/store.go` Mint/Consume mediation + connector custody;
  test `TestBrokerRotationCASPins`. typed.
- EX-10 `t1/lifecycle` drain + container lifecycle contract; test
  `TestLifecycle_DrainBounded`. bounded (teardown/decommission G4-06).
- EX-11 `t1/config` compat + versioned migrations today; gap →
  G4-05 rolling update. bounded-gap.
- EX-12 `receipts` emitter + `t1/evidence`; test
  `TestEvidence_TamperDetected`. detected.
- EX-13 `gateway/supervisor.go` Role profiles + admission role rules
  today; gap → G3-03 matrix completion. bounded (flips with G3-03
  tests; record updated in G3-03 commit).

Roles vocabulary: `2a`, `2b`, `ui-edge`, `framework`.
Targets vocabulary: `sprite`, `machine`, `local`.
