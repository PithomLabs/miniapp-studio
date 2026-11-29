# RPA S1 WP-R0.11 Evidence — CLI Contract

## Scope

WP-R0.11 (CLI contract freeze). Defines the output envelope,
exit codes, confirmation policy, and remote authenticated
mode every Studio CLI surface must follow. No existing verb
rewired here (WP-R16 conformance, post-MVP); no framework
changes (stdlib flag retained).

## Changes

- `clicontract/clicontract.go` (new): frozen exit codes
  (0/1/2); JSON Envelope + writers (single doc, stdout);
  Confirmation matrix (dry-run wins, refuse-by-default,
  no interactive prompts anywhere); RemoteConfig (https
  except strict loopback, userinfo refused, 0600 token
  file via F0 secure reads, bounded size).
- `clicontract/clicontract_test.go` (new): 4 tests
  (codes, envelope shapes, confirmation matrix incl.
  yes+dry-run, remote resolve incl. userinfo/plain-http/
  loose-token/empty-token refusals).

## Verification (local)

- `gofmt -l`: clean. `go vet`: clean. `go build ./...`: clean.
- `go test ./clicontract/`: 4/4 pass. Race: ok.
  `go test ./r0/`: still 13/13 (freeze intact).
- Adversarial self-review fix applied: endpoint userinfo
  refusal added (secret-in-URL vector) with regression test.

## Not verified / deferred

- No live or DB surface in this package; nothing to run
  owner-side.
- Existing-verb conformance is WP-R16 (post-MVP); current
  verbs keep their behavior until then.
- No TTY helper included (would promote x/term to a direct
  dependency for marginal value; the contract achieves
  non-interactivity structurally by never prompting).
