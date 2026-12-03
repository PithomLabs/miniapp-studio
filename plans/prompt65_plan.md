# Prompt65 Execution Plan v1 (prompt64-remediation v2 → v3)

Plan-only deliverable. No code, migration, Neon, credential,
commit, or push authorization is granted by this file.

Target directive: `plans/prompt65.md` — revise
`plans/prompt64-remediation-plan-v2.md` into
`plans/prompt64-remediation-plan-v3.md` (5 corrections + final
consistency audit). Preserve v1 and v2 byte-identical. Deliver
v3 + a concise amendment report, then stop.

## 0. Method (read-only throughout)

Work from a copy (`cp v2 v3`), then apply §1–§5 as targeted
section edits (never a rewrite — the diff must show exactly the
five corrections). Verify each correction against its named
sources with the grounding checks listed; record check outcomes
in the amendment report. Finish with the §6 audit procedure.
No file outside the v3 copy is touched.

## 1. Correction 1 — H1 complete build/test closure (RU-A1)

Grounding (read-only): `go help list` template fields (enumerate
every file category: GoFiles, CgoFiles, CFiles, CXXFiles, MFiles,
HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles,
EmbedFiles, TestGoFiles, XTestGoFiles, plus IgnoredGoFiles as
explicitly excluded); `go env GOOS GOARCH CGO_ENABLED GOAMD64
GOARM GOFLAGS`; `go env CC CXX` + `CC --version` shape.

Encode in RU-A1: digest input = manifest bytes + `go.mod`/`go.sum`
bytes + `go version` string + effective build config (GOOS,
GOARCH, CGO_ENABLED, GOAMD64/GOARM + arch features, build tags,
GOFLAGS, CGo toolchain identity + effective flags iff
CGO_ENABLED, else a `cgo-disabled` marker) + sorted
(path, sha256) over the FULL `go list` closure for the target
platform. Deployment verifies by recompute-and-compare against
the bound digest (refuse on mismatch); it never trusts the
workspace. Crash-test evidence binds a SEPARATE test-source
closure digest (TestGoFiles + XTestGoFiles) + exact test
command/config/toolchain; any test-source change invalidates
it (digest equality IS the staleness rule — no timestamps
needed). Drop any "complete closure" phrasing that omits a
category; add an explicit open-residuals list if a category
cannot be captured (none expected).

## 2. Correction 2 — H5/H6 keyless-provider safety (RU-R1/RU-R2)

Encode the TOCTOU honesty rule first: the Fence.Check→provider-
call race cannot be closed by checking — v3 must state that the
consequence is contained, not the race eliminated: (a) stable
K6-derived keys make the race harmless at key-honoring
providers; (b) for keyless-irreversible ops, lease expiry must
NOT re-authorize: the op enters/remains UNKNOWN and only
reconciliation or explicit owner intervention (authorized
Resolve with owner-attributed evidence) permits another
attempt — specify this as a journal-state rule, not guidance.
Add the provider capability contract: Miniapp-facing
declaration per provider (`IdempotencyKeys: supported /
best-effort / none`); DoEffect consults it; default for
undeclared providers is `none` (fail closed). Clock rule:
Adopt/Renew/lease-expiry evaluate `now()` INSIDE single
conditional SQL statements (no Go timestamp enters the
decision); Memory impl takes an injected clock; pin with a
test asserting the Adopt SQL is a single conditional on
`now()` (query-as-const + contains assertion).
Acceptance (all in RU-R1/RU-R2, memory + pg16 + pg18):
pause-before-Check adopt/resume; pause-after-Check adopt/resume;
key-honoring provider single-effect; keyless provider
no-automatic-duplicate (UNKNOWN + owner path); renewal failure
(DB-closed stand-down) + unavailability behavior; skewed-clock
suites both directions (Memory) + Go-clock-independence proof
(PG). Multi-instance story: any driver may win adoption;
losers observe fence mismatch and stand down without provider
calls (asserted, not assumed).

## 3. Correction 3 — B3 opaque Miniapp-facing API (RU-A8)

Specify the EXACT public surface of `minirun.OpenStores`: an
opaque `Bundle` struct (unexported fields) exposing ONLY
Tick/RunBatch/DoEffect/DoRetry/DoResume/DoResolve, outcome
reads (`TickResult`/`BatchReport`/`EffectOutcome` or named
equivalents), and no Store/pool/transaction/mutation access.
Raw `journal.Retry/Resolve`, receipt mutation, and pool handles
must be unnameable from Miniapp code. Regression fixtures
(compile-time + admission): (i) fixture calling raw Retry →
admission denies (import rule); (ii) fixture bypassing the
lifecycle to mutate receipts → denied; (iii) fixture seeking
pool/tx access → denied (no exported accessor exists —
reflect-enumerate `Bundle`'s method set in-test and assert no
Store/pool-returning method); (iv) alternate-path sweep —
`go list`-based test asserting Miniapp-allowed packages expose
no backdoor imports (re-run of RU-A6 completeness over the
Miniapp-facing surface). Keep the `internal/` rejection
rationale; aliases stay for types Miniapps must name.

## 4. Correction 4 — B4 unconditional crypto/rand rule (RU-A3)

Delete the `persisted:` escape clause and its suppress-test;
`crypto/rand` calls in Class D bodies fail admission
unconditionally. Restate the future-exception bar verbatim
from prompt65 §4 (enforceable framework boundary + persisted-
and-reused evidence; comments never suffice) and keep the
Phase 4 carry-forward. Update RU-A3 acceptance (flag test
for D, clean test for Class A, escape-no-longer-applies
test). No other RU-A3 text changes.

## 5. Correction 5 — RU-A5 crash-test provenance

Grounding (read-only): `testrun.Report` fields + producer
(`studio app test` verb in `cmd/studio/apptest.go` or
equivalent) + `loadTestStatus` binding semantics.
Specify: Report gains build-source digest, test-source
digest, toolchain + effective config, exact command +
workflow/class, verdict, execution time. Generation: ONLY
the Studio runner's own report writer (local `studio app
test` run); verification: admission recomputes both digests
+ command/config equality + verdict passed; stale/missing/
forged (digest mismatch)/incomplete/mismatched reports fail.
State explicitly: a workspace-provided JSON file alone never
satisfies the gate; digest equality subsumes freshness
(any change alters a digest). Note signatures as an explicit
future hardening (out of scope, not silently assumed).
Update RU-A5 acceptance + RU-V4's evidence list accordingly.

## 6. Final consistency audit (procedure, not aspiration)

After all five edits, run these checks and record pass/fail
for each in the amendment report: (1) grep-audit every H/M/L
ID — each appears in exactly one owning unit + the §5
clearance list; (2) dependency graph acyclic (list all Dep
edges; no back-edges; shared-file units explicitly sequenced);
(3) no same-file concurrent edits implied (flag shared files
with order notes); (4) migration lineage 000004/000005/000006
intact, single adapter referenced everywhere, no second store
introduced; (5) eight primitives named complete, none changed
(no §3.7.6 trigger); (6) text search for forbidden scope
(new primitive/engine/DBOS/business-app language — must be
absent except as explicit exclusions); (7) WU-RTD still gated
on §5 clearance with no early activation implied.

## 7. Deliverable + boundaries

Deliverable: `plans/prompt64-remediation-plan-v3.md` + a
concise amendment report (per-correction: what changed, where,
and the grounding evidence). Then stop — no implementation
authority is granted by this plan or by prompt65.
Boundaries: v1 and v2 byte-identical (verify with diff before
finishing); no code, migration, test, Neon, credential,
commit, push, or deploy actions; no other file modified.
Standing principles apply (versioned artifacts, evidence
discipline, stop-and-report on anything prompt65 does not
cover rather than inventing scope).
