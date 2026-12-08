# Final Remediation Clearance Fixes — N1, M4, N2

## Authorization

GO for this narrowly bounded implementation pass in `PithomLabs/miniapp-studio`.

The independent clearance review is documented in:

`plans/adv_review_prompt64_clearance.md`

The current verdict is BLOCKED by N1 and the M4 partial finding. N2 is a low-severity H1 closure-consistency issue that the reviewer recommends fixing alongside them.

Implement exactly the work below. Do not start another planning cycle.

## 1. N1 — Empty-glob coverage bypass [HIGH]

Location: `admit/admit.go`, `checkCoverage`.

- Remove the early return that treats an empty workflow-glob union as successful coverage.
- An empty `Files` list or zero workflows must not allow applicable compiled source files to escape coverage.
- Every applicable compiled file matched by no workflow must produce `coverage/uncovered`.
- Preserve the established H1 closure, exclusions, multiclass union behavior, and per-check class scoping.
- Do not redesign admission or alter manifest semantics unnecessarily.

Regression requirements:

- Add a fixture with `files: []` and an applicable compiled Go file.
- Add a fixture with `workflows: []` and an applicable compiled Go file.
- Both must produce a non-passing `coverage/uncovered` result.
- Include a violation-carrying handler where useful to prove that glob-scoped checks cannot be bypassed.
- Retain and rerun all existing H2 coverage tests.

## 2. M4 — Propagate denial audit failures [MEDIUM]

Locations:

- `kernel/minirun/lifecycle.go`, `DoRetry`.
- `kernel/minirun/lifecycle.go`, `DoReconcile`.
- The `TestNoSilentEvidence` structural sweep and relevant evidence conformance tests.

The two denial paths currently discard the error returned by `denyEffect`, allowing a denial to conceal an audit-sink failure.

Required changes:

- Propagate the error returned by `denyEffect` on both paths rather than discarding it.
- Preserve the denial result while ensuring the audit failure remains observable to the caller.
- Extend the structural sweep to include `lifecycle.go`.
- Add `CheckEvidenceFailure` subtests for denial plus a failing/dead audit sink on both `DoRetry` and `DoReconcile`.
- Verify both Memory and PostgreSQL legs.

Do not modify unrelated lifecycle behavior.

## 3. N2 — Align effective GOFLAGS provenance [LOW]

Location: admission coverage enumeration and H1 digest/configuration plumbing.

The digest uses probed-effective GOFLAGS, including Go environment-file configuration, while coverage currently uses raw `os.Getenv("GOFLAGS")`.

Required changes:

- Make coverage enumeration consume the same effective GOFLAGS configuration used by H1 digest calculation.
- Prefer passing the already-probed canonical configuration rather than independently reconstructing it.
- Do not create a second configuration interpretation or a divergent fallback.
- Preserve fail-closed behavior on configuration-probe errors.

Add a regression where a Go environment file supplies a build-affecting GOFLAGS value such as `-tags`, and verify that digest and coverage enumerate the same applicable compiled source closure.

## Verification requirements

Run the targeted regression tests and the relevant existing gates:

- Admission suite, including all H2 and new N1 tests.
- Kernel T1 race suite.
- Kernel T2 PostgreSQL suites on PG16 and PG18.
- Relevant root package suites.
- `gofmt` and `go vet`.

Report executed commands and results. Distinguish fresh execution from existing evidence. Do not claim unrun gates passed.

## Boundaries

- Preserve all existing uncommitted changes and unrelated work.
- No destructive Git commands.
- No commits or pushes.
- No deployments or live-provider operations.
- No admission redesign or §5 amendment.
- Do not reopen already-closed findings.
- Do not implement WU-RTD or Class-D runtime work.
- Do not introduce a ninth Kernel primitive or another PostgreSQL adapter.
- Do not implement N3 in this pass.

N3 (`HasGoFiles` error propagation) must be recorded as a prerequisite before enabling the Go plane. It is not part of this clearance patch.

## Stop condition

After implementing N1, M4, and N2:

1. Report changed files.
2. Report the regression evidence for each finding.
3. Report the gate transcript, including anything not run.
4. Stop for owner-side independent re-verification.

Do not perform your own clearance declaration. Do not start another implementation wave.