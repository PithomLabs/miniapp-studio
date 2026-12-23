# Framework Growth Gate proposal GG-25-1 — release provenance without a root import

- **Title:** Release-mode admission authenticates the Studio root from the module graph
- **Proposer / date:** Studio implementation agent, 2026-12-23
- **Status:** APPROVED (Owner decision 2026-12-23) — see §A
- **Target release / card:** Miniapp Studio v0.2.6; unblocks Oz R1 release admission

## Criterion 1 — Generic framework responsibility

Miniapp admission in official-release mode must authenticate the exact
Miniapp Studio release a Miniapp was built against. Today that check resolves
the Studio root module only from the compiled **package closure**
(`go list -deps ./...`). A compliant Miniapp imports only the nested `sdk` and
`kernel` modules under the handoff boundary, so the root is required in
`go.mod` but never compiled: release admission fails with
`the Studio root module is absent from the dependency graph`.

What leaves Miniapps: provenance resolution over the module graph. What stays:
the Miniapp's own dependency declarations and the handoff boundary.

ADR-0017 filter: this is framework provenance/admission mechanics, not a
business entity, rule, workflow or approval.

## Criterion 2 — Evidence of repeated need

- Oz's **admitted Miniapp module** (`miniapp/` in the Oz checkout) imports
  `sdk` and `kernel` only. `go list -m all` contains the Studio root
  `v0.2.5`; `go list -deps ./...` does not. Release admission refuses. (The
  surrounding Oz application host imports other Studio packages such as
  `grants`, `pgutil` and `dbenv`; that is outside the admitted Miniapp
  target.) Before admission the consumer must record the root module's **zip**
  checksum: `go mod download github.com/PithomLabs/miniapp-studio@vX` or
  `go mod download all` (a bare `go mod download` records only the `go.mod`
  checksum, and `go list -m` then reports no `Sum`/`Dir`). The requirement must
  also survive `go mod tidy`; a Go `tool` directive is a tidy-stable retention
  mechanism (Oz uses one). Vendored or offline module graphs may be refused.
- `AGENTS_FRAMEWORK` §11.5 states the general rule: "Do not require every
  Miniapp to directly import every Studio module."
- Any Miniapp that follows the handoff boundary has the same shape, so this is
  a framework-wide defect, not an Oz-specific one.

## Criterion 3 — Existing-mechanism search

| Searched | Result |
|---|---|
| `admit.provenanceFor` (`admit/admit.go`) | Resolves the root only from `pkgs` (the `go list -deps` closure) and fails when absent. |
| `admit.loadDepClosure` | Deliberately package-scoped; `checkModules` must not see test-only modules. |
| `admit/moduleslock.go` (`mergeLocks`, `loadReleaseIdentity`, `verifySelfBinding`) | Complete trust chain already: operator root anchor → shipped nested lock → merged identity → self-binding. Only the root-resolution source is missing. |
| `AGENTS_FRAMEWORK` §11.1/§11.5 | Documents that the release lock records the family and the Miniapp lock records its actual graph; a Miniapp need not import every module. |
| `go list -m -json all` | The standard module-graph query; already available wherever `go` is (the same tool the package closure uses). |

The gap is one source of truth for the root identity; the rest of the trust
chain already exists.

## Criterion 4 — Minimal public surface and explicit exclusions

- **No new exported API.** `CheckOptions` is unchanged. The internal function
  `provenanceFor` gains the source directory, and an unexported
  `listModuleGraph` variable (the existing `readBuildInfo` test pattern) wraps
  `go list -m -json all`.
- **Explicit exclusions:** no change to `checkModules`'s package-closure scope,
  no change to the handoff boundary or `allow_modules`, no new identity store,
  no fallback from release mode to development mode, no weakening of the
  operator/shipped lock merge, no change to the admission binary's
  self-binding.

## Criterion 5 — Authority, enforcement and proof

- **Authority:** admission (`admit.CheckEx`); the operator lock remains the
  independent root anchor and the shipped `modules.lock` remains nested
  identity.
- **Affected EX policies:** none change. The role/target matrix and the
  handoff boundary are untouched; this is provenance resolution.
- **Enforcement:** in release mode the root module in the module graph must be
  exactly one identity, downloaded, with a non-empty checksum, no `Replace`,
  matching the operator lock's version and checksum; `modules.lock` is read
  only from that validated directory; every framework module in the package
  closure must still match the merged identity.
- **Negative proof:** `TestReleaseRootFromModuleGraph` (replaced root, missing
  checksum, wrong version, wrong sum, absent root, unreadable graph); existing
  `TestReleaseRootAuthenticatedBeforeShippedLock`,
  `TestReleaseMismatchedNestedModuleDenied`, `TestMergeLocksTrustChain`,
  `TestVerifySelfBinding` keep their guarantees.

## Criterion 6 — Correct placement

Layer 1 framework-managed admission; owner package `admit` in the root module.
Kernel K1–K8 unchanged; no ninth primitive; no second adapter; Role 2a/2b
model unchanged; no business-domain content.

## Criterion 7 — Versioning, compatibility and rollback

- Next framework release (v0.2.6). Behavior change: a previously impossible
  case (root required but not compiled) is now authenticated instead of
  refused. No public type or signature change.
- Tightening class: none (no grandfathering); a stricter lock still fails
  closed.
- Rollback: revert the change; release admission returns to the closure-only
  rule. The operator lock and shipped lock formats are unchanged.

## Criterion 8 — Complete implementation plan

| Item | Location / status |
|---|---|
| Canonical implementation | `admit/admit.go` (`provenanceFor`, `loadModuleGraph`, `listModuleGraph`) — DONE |
| Acceptance tests | `admit/moduleslock_test.go::TestReleaseRootFromModuleGraph` (red captured, then green) — DONE |
| Existing tests | Updated only for the internal signature; no assertion weakened |
| Docs | this proposal; `AGENTS_FRAMEWORK` §11.5 already states the rule |
| Manifest | no digest input changed; regenerate the contract deliberately at the v0.2.6 release commit |
| Conformance registration | not a Capability; no `policy/conformance.json` row |
| Admission wiring | none beyond `admit` itself |
| Evidence | `go test ./admit/`, `task dev:check`, `task policy:check`, hermetic gate |

## §A Approval path

1. Proposal submitted UNDER-REVIEW (this document).
2. ADR: no new ADR required for a provenance-resolution correction inside the
   existing admission contract (ADR-0017 placement unchanged).
3. Owner approval: **APPROVED** 2026-12-23 with the enforcement requirement
   that the root identity come from the exact authenticated downloaded module
   version, with a non-empty verified checksum, no replacement or local
   override, and `modules.lock` read only from that validated directory.
4. Implementation: `admit/admit.go` + tests; affected gates must pass.
5. Post-merge: v0.2.6 manifest regenerated deliberately; Oz may then consume
   v0.2.6 for release admission.
