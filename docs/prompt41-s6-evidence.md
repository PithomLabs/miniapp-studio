# S6 evidence — test/dry-run wiring + evidence labels

## Built

- `testrun/testrun.go`: `EvaluateFixtures` (every workflow ×
  fixture + dry-run action listing per pair), `EvaluateSingle`,
  `ProposeActions`; `Check`/`Report`/`CoverageGap` with closed
  `Level` (fixture/read-only/dry-run/live-effect);
  `Verdict()` (passed/failed/passed_with_gaps);
  JSON-normalized `diffExpect`; 0600 report persistence with
  digest-freshness reads.
- `testrun/render.go`: plain-language report with per-level
  legend, labeled checks, and an explicit not-covered section
  (read-only unavailable-in-CLI, live-effect G-01-blocked).
  Success output names no primitives; failure details name the
  failed step (diagnosability rule, tested both ways).
- `spec` fixture scoping: `Fixture.workflows[]` restricts value
  comparison to authored pairs (validated: declared, deduped);
  unscoped pairs run structural-only. Golden fixture enriched
  (realistic invoice row) + second fixture; both Expects pinned
  to hand-verified actuals (filter matched, transform combined,
  loop collected).
- `cmd/studio/apptest.go`: live `test` verb (suite or single;
  always persists the report; fail → `fix_spec`); `review`
  now reports recorded test status (`not_run` / verdict /
  `stale (spec changed)`).

## Honest findings

- The golden `Expect` was decorative (nothing compared it) and
  wrong for the new semantics; fixed by scoping + verified
  goldens, not by weakening comparison.
- `rows:null` for empty filter results observed and understood
  (nil slice marshals null); left untouched as cosmetic —
  follow-up for the interpreter owner, not S6 scope.
- Live reads stay server-owned; the CLI reports the gap rather
  than duplicating the Execute path. No test path can execute
  consequential operations (dry-run engine has no network path
  by construction; live-effect level is unproducible).

## Gates (this session)

- `gofmt`/`go vet` clean; `go build ./...` green.
- All 10 affected suites PASS (cmd, testrun, spec, runner,
  gateway, tools, server, generate, wizard, approve) —
  fixture enrichment caused zero regressions.
