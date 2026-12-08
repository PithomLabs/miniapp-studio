# Implementation Plan — Prompt67 Final Clearance Fixes (N1, M4, N2)

Plan-only deliverable for `plans/prompt67.md`. No code changes in this turn.
Authorization to implement comes separately; this plan assumes the prompt67 GO
(`PithomLabs/miniapp-studio`, N1+M4+N2 only, N3 recorded-not-implemented).

Grounding sources: `plans/prompt67.md` (work definition),
`plans/adv_review_prompt64_clearance.md` (reviewer evidence, §3 N1/N2 probes),
`admit/admit.go` (`checkCoverage`, `coverageBuildFiles`, `coverageFindings`),
`admit/closure.go` (`Digest`, `probeConfig`, `listClosure`),
`kernel/minirun/lifecycle.go` (`DoRetry`, `DoReconcile`, `denyEffect`),
`kernel/kerneltest/evidence_test.go` (`TestNoSilentEvidence`),
`kernel/kerneltest/evidence.go` (`CheckEvidenceFailure`).

## 0. Pre-implementation baseline

1. `git status --porcelain` (or worktree inventory): record pre-existing
   uncommitted changes. The clearance patch must not disturb them.
2. Confirm disposable Kernel databases are up (`task kernel:db:up` or
   equivalent) before T2; record PG16/PG18 container versions.
3. Reproduce the reviewer probes READ-ONLY before fixing (confirms the
   plan targets live defects, not stale descriptions):
   - N1: temp workspace, `files: []` + handler importing `net/http` +
     `http.Post` → expect 0 findings pre-fix (reviewer §3).
   - N1b: same with `workflows: []` → expect 0 findings pre-fix.
   - M4: temp Go test (throwaway, `/tmp`) driving `DoRetry` denied with a
     dead audit sink → expect bare denial without the sink error pre-fix.
   - N2: temp workspace + `GOENV` file carrying `GOFLAGS=-tags=...`
     affecting the build → compare `Digest` closure vs coverage set pre-fix.

## 1. WU-N1 — Empty-glob coverage bypass [HIGH]

### Defect (reviewer §3, confirmed in code)

`checkCoverage` (`admit/admit.go`) returns nil when the workflow-glob union
is empty. `files: []` or `workflows: []` therefore passes with applicable
compiled files matched by nothing — and the glob-scoped checks
(`checkDeterminism`, `checkTransport`, `checkKernel`) have the same early
return, so a violation-carrying handler is admitted with 0 findings.
The pure `coverageFindings` is already correct (empty globs match nothing,
so every applicable file flags); only the wrapper's early return is wrong.

### Changes (`admit/admit.go` only)

1. Delete the `len(globs) == 0` early return in `checkCoverage`.
   Empty globs then flow into `coverageFindings`, which flags every
   applicable compiled file as `coverage/uncovered`.
2. Do NOT touch the early returns in `checkDeterminism`/`checkTransport`/
   `checkKernel`: coverage is the backstop (reviewer: "coverage becomes
   the backstop either way"). Per-check scan sets stay unchanged.
3. Do NOT add `checkGlobs` empty-`Files` hardening (reviewer-marked
   optional; out of the prompt67 scope).
4. Preserve: H1 closure enumeration, all exclusions (deps, nested modules,
   vendor, Goroot, synthetics, tests, non-Go), multiclass union semantics,
   per-check class scoping, preemption order (coverage runs only on
   otherwise-clean verdicts), `coverage/unverifiable` branch.

### Regression fixtures (`admit/testdata/`)

5. `fail-coverage-empty-files/`: manifest with one Class-D workflow,
   `files: []`, plus `crash_tests: ["crash_test.go"]` and a matching
   `crash_test.go` (required: without crash tests the
   `crash-tests/missing` rule preempts coverage and the fixture would
   pin the wrong rule). `go.mod` stdlib-only. `handler.go` (package main)
   importing `net/http`, calling `http.Post`, and calling `time.Now`
   (one handler proving all three glob-scoped checks are bypassed).
6. `fail-coverage-no-workflows/`: manifest with `workflows: []`
   (verified: `DecodeManifest` permits it; all rule loops range over
   nothing, so rules are clean and coverage is reached). Same `handler.go`
   shape, stdlib-only `go.mod`. No crash tests needed (no Class-D
   workflow exists to require them).
7. Note for implementer: keep both fixtures' non-test `.go` top-level so
   the ONLY reason for findings is empty-glob coverage (no `**` ambiguity).

### Regression tests (`admit/coverage_test.go`)

8. `TestCoverageEmptyFilesProbe`: `checkFixture` on `fail-coverage-empty-files`
   → exactly one finding, rule `coverage/uncovered`, file `handler.go`;
   assert no `determinism/*`, `transport/*`, `seal/*` findings (pins
   silence-becomes-finding, mirroring the existing three probe tests).
9. `TestCoverageNoWorkflowsProbe`: same assertions on
   `fail-coverage-no-workflows`.
10. Rerun all existing H2 coverage tests unmodified
    (`TestCoverageDeterminismProbe`, `TestCoverageTransportProbe`,
    `TestCoverageKernelProbe`, `TestCoverageWideFlip`,
    `TestCoverageMulticlassPass`, `TestCoverageFindingsPure`,
    `TestCoverageUnverifiable`, `TestCoverageBuildFilesNoMod`).

### Acceptance

- Both new fixtures produce non-passing `coverage/uncovered` ( verdict
  refuses; no silent pass).
- Full `admit` suite green (no existing fixture regresses: all
  zero-expectation fixtures carry non-empty globs — verified in planning:
  pass-basic, pass-classa-rand, pass-transport-justified,
  pass-sdk-injected, pass-minirun-use, pass-crashproof, multiclass).
- `gofmt`, `go vet ./admit/` clean.

## 2. WU-M4 — Propagate denial audit failures [MEDIUM]

### Defect (reviewer §M4 row, confirmed in code)

`DoRetry` (`kernel/minirun/lifecycle.go:61`) and `DoReconcile` (`:195`)
discard the error from `denyEffect` (`_ = denyEffect(...); return zero, err`),
so a denial conceals an audit-sink failure. Siblings `DoResolve`, `DoResume`,
`ResumeEffect` already `return denyEffect(...)` — the fix aligns the two
outliers with the established pattern. `denyEffect` itself already Joins
(denial + audit error), so returning its value preserves the denial
(`errors.Is`/`As` still unwrap to it) while making the sink failure
observable. The structural sweep omits `lifecycle.go`.

### Changes (`kernel/minirun/lifecycle.go` only)

1. `DoRetry` denial path → `return zero, denyEffect(ctx, s, spec, err)`.
2. `DoReconcile` denial path → `return zero, denyEffect(ctx, s, spec, err)`.
3. Restructure the `Adopt` switch in `DoReconcile` to eliminate the
   non-error `_ = out` (`:224`): this line is a value discard, but the
   textual sweep flags every `_ =`, so it must go before `lifecycle.go`
   joins the sweep. Suggested shape (implementation may vary if no `_ =`
   remains and behavior is identical):
   `if _, err := Adopt(...); err != nil { switch on err }`
   with the `ErrNoClaim` claim-and-proceed branch preserved verbatim.
4. Verify by grep that no `_ =` or `, _ =` remains in `lifecycle.go`.
5. Do not modify any other lifecycle behavior (transitions, evidence
   types, quiescence, audit actions).

### Structural sweep (`kernel/kerneltest/evidence_test.go`)

6. Add `"lifecycle.go"` to the swept file list. No other sweep changes.

### Conformance tests (`kernel/kerneltest/evidence.go`, `CheckEvidenceFailure`)

7. Add subtest `retry-denied-dead-sink`: `deaden(s, "effect.denied")`,
   revoked policy (reuse the `togglePolicy` helper in the same package),
   FAILED op via public `DoEffect`, then `DoRetry` → error must contain
   BOTH the denial marker and the drill marker (`sink down (drill)`);
   op must remain FAILED (Lookup asserts no transition).
8. Add subtest `reconcile-denied-dead-sink`: same shape on an UNKNOWN op
   with qualifying finality evidence supplied (so denial, not evidence
   refusal, is what fails); error contains both markers; op remains
   UNKNOWN with empty `ResolvedEvidence`.
9. Both subtests run on Memory and PG legs automatically through the
   existing `CheckEvidenceFailure` wrappers (`TestEvidenceFailureMemory`,
   `TestEvidenceFailurePostgres`); no wrapper changes.

### Acceptance

- The two previously-discarding paths now surface sink failures while
  still denying (denial observable via unwrap; exact assertion: error
  text contains denial + drill markers).
- `TestNoSilentEvidence` covers `tick.go`, `batch.go`, `effect.go`,
  `lifecycle.go` and passes.
- New subtests green on both legs; full kernel T1 (race) + T2
  (PG16/PG18) green.

## 3. WU-N2 — Align effective GOFLAGS provenance [LOW]

### Defect (reviewer §3, confirmed in code)

`Digest` lists with probed-effective GOFLAGS (`probeConfig` →
`go env GOFLAGS`, env + go-env-file merged); `coverageBuildFiles`
(`admit/admit.go`) passes raw `os.Getenv("GOFLAGS")`. A go-env file
setting build-affecting GOFLAGS (e.g. `-tags`) makes the bound closure
and the coverage set disagree (bound-but-unscanned files).

### Decision (binding for implementation)

Coverage obtains effective GOFLAGS by calling the existing canonical
`probeConfig(abs, tags)` — the SAME probe `Digest` uses, not a second
interpretation and not new go-env-file parsing. Rationale, recorded so
the re-reviewer need not re-derive it:

- Prompt67 prefers "passing the already-probed canonical configuration".
  At `CheckEx` time nothing is probed yet (CLI validates first, digests
  after; reordering would change validate error precedence — out of
  scope), so coverage probes via the shared function instead of
  threading state through `CheckOptions`/CLI call sites.
- Cost is one extra `go env` invocation (millisecond-scale) on
  otherwise-clean verdicts only.
- Probe errors map to the existing `coverage/unverifiable` finding
  (fail-closed preserved; no new error posture).

### Changes (`admit/admit.go`, `coverageBuildFiles` only)

1. After the `mainModulePath` gate, call `probeConfig(abs, tags)`;
   on error return it (caller renders `coverage/unverifiable`).
2. Pass `cfg.GOFLAGS` to `listPackagesForCoverage` instead of
   `os.Getenv("GOFLAGS")`.
3. Do not alter `probeConfig`, `listClosure`, `Digest`, `CheckOptions`,
   CLI call sites, or the `-modfile`/`-overlay` rejections (the probe
   already enforces them; coverage inherits that).
4. Note: `probeConfig` runs `go version` too — harmless inside coverage
   (same binary probe the digest performs).

### Regression test (`admit/coverage_test.go`)

5. `TestCoverageEffectiveGoflags`: temp workspace (no committed fixture —
   env-file mechanics are runtime state) containing:
   - `go.mod` (stdlib-only), `miniapp.json` (Class A, `files: ["*.go"]`),
   - `main.go` (clean, matched),
   - `feat.go` with `//go:build feat` + a `time.Now` call (or any
     content proving compilation membership; time.Now also proves
     which set it lands in),
   - a temp `GOENV` file setting `GOFLAGS=-tags=feat`, installed via
     `t.Setenv("GOENV", path)` (NEVER `go env -w`; must not touch the
     operator's real env file). Pin `GOPROXY=off`, `GOTOOLCHAIN=local`
     per repo test convention.
   - Subcase A (env-file active): `Digest` closure contains
     `sub/feat.go` (proves the tag affects the bound set) AND `Check`
     yields `coverage/uncovered` on `sub/feat.go` (proves coverage
     consumed the SAME effective config — raw-env coverage would miss
     it). The tag-gated file is nested with globs `["*.go"]` precisely
     so textual matching cannot decide the case either way: only
     closure membership distinguishes the verdicts.
     That contrast is the actual regression (pre-fix: clean in both
     cases — bound-but-unscanned).
   - Subcase B (no GOENV override): same workspace → 0 findings
     (tag-gated file not compiled under either config).
   - Assert `Digest` and coverage agree in both subcases
     (`feat.go` present/absent in `Digest(...).Files` exactly when
     coverage flags/ignores it).

### Acceptance

- Digest and coverage enumerate the same applicable closure with and
  without env-file GOFLAGS.
- Pre-fix behavior would fail subcase A (coverage silent while digest
  binds `sub/feat.go`); optionally demonstrate once via `git stash` of
  the prod hunk (record, do not leave stashed).
- Full `admit` suite green; `gofmt`, `go vet` clean.

## 4. N3 recording (not implemented)

`HasGoFiles` error propagation stays OUT of this pass. Implementation must:

1. Record N3 verbatim (reviewer §3 wording) as a prerequisite before
   enabling the Go plane, in the implementation report AND in durable
   project memory (append; do not overwrite existing memory).
2. Touch no `HasGoFiles` code or tests.

## 5. Sequencing and gates

Order: WU-N1 → WU-M4 → WU-N2 (file-disjoint; any order works, but keep
this one for reviewable evidence). N3 recording with the final report.

Gates (all fresh-executed by the implementer; record commands verbatim):

1. `go test ./admit/ -count=1` (H2 + N1 + N2 tests).
2. `task kernel:test` (T1 race suite).
3. `task kernel:test:db` (T2 PG16 + PG18).
4. Root suites: `go test ./cmd/studio/ ./testrun/ ./deploy/ ./approve/
   ./geninput/ ./spec/ ./scripts/ -count=1`.
5. `gofmt -l` over touched trees + `go vet` on touched packages.
6. Pre-existing uncommitted changes byte-identical before/after
   (worktree inventory diff, excluding the patch's own files).

Report: changed files; per-finding regression evidence (test names +
fresh results, including the N1 pre-fix reproductions from §0);
gate transcript with anything not run explicitly marked NOT RUN;
N3 record location. Then STOP for owner-side independent
re-verification. No clearance declaration, no new wave.

## 6. Boundaries (from prompt67, binding)

Preserve uncommitted work; no destructive Git; no commits/pushes;
no deployments or live-provider ops; no admission redesign or §5
amendment; no reopening closed findings; no WU-RTD/Class-D runtime;
no ninth primitive or second adapter; no N3 implementation.
