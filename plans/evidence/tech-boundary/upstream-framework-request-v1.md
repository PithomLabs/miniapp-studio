# Upstream request: miniapp framework substrate matrix (TB11)

Target: `github.com/PithomLabs/miniapp` issue tracker (same org).
Status: FILED 2026-12-03 as https://github.com/PithomLabs/miniapp/issues/1
(filed by agent under GO-mandate TB11; `gh` pre-authed as ibmendoza, ADMIN on
target repo; no credentials sought or handled).

---BODY---
Title: Substrate matrix: relax Class D to PG-native default; add SubstratePGNative

## Context

Miniapp Studio enforces a Technology Boundary substrate matrix per operation
(Studio policy `docs/architecture/technology-boundary-policy-v1.md` §3):

- A+go, B+river, C+river (DBOS with approved ADR-001 evaluation),
  D+pgnative-default (DBOS with approved ADR-001 evaluation).

The framework's `contract.checkSubstrate` (`contract/manifest.go`, pinned module
`v0.0.0-20261123181255-73351a801fc5`) currently enforces D→dbos-only with no
`pgnative` substrate value, and ships no River or PG-native-D executors
(`executor/` holds `classa/` + `dbos/` only).

## Request

1. Add `SubstratePGNative Substrate = "pgnative"` to the `Substrate` enum.
2. Relax `checkSubstrate` for Class D to accept `{pgnative, dbos}` (keep
   A→go, B→river, C→river|dbos unchanged).
3. Cut a versioned release containing (1)+(2); Studio will pin it.
4. Informational: share the executor roadmap for River and PG-native-D, if any,
   so Studio admission can align its pending diagnostics.

## Acceptance

- `MiniappManifest{Tools: [{Class: D, Substrate: pgnative, ...}]}` passes
  `Validate()`; D+dbos still passes; D+go/river still fails.
- No other matrix behavior changes; existing `classa`/`dbos` executors untouched.

## Interim (no action needed upstream)

Studio admission enforces the §3 matrix independently and fails unsupported
Class D combinations closed until a fixed framework release ships. No fork or
vendor patch — this request is the only channel.
---END BODY---

## Filing record

- Pre-filing verification (TB6 entry gate): `checkSubstrate` call path traced
  (`registry.Register` → `MiniappManifest.Validate` → `ToolManifest.validate` →
  `checkSubstrate`); runs at miniapp boot/registration, while Studio admission
  runs pre-deploy — precedence is structural phase ordering, proven behaviorally
  by `TestSubstrate_FrameworkPassStudioFail` (admit package).
- Interim Studio behavior: D+dbos requires adapted-ADR record (admission);
  D+pgnative fails `substrate/pending` with WU-RTD pointer; B+river fails
  `substrate/pending` with RT-track pointer. All covered by admit suite.
