# S3 evidence — intent-to-spec generator

## Built

- `generate/generate.go`: `Generate(ctx, Agent, Request)` driving
  the existing gateway builder lane (`Agent` interface satisfied
  by both `*gateway.OpenCodeAdapter` and `*gateway.FakeAdapter`
  — compile-asserted, no second LLM path).
  - Declaration-only: collects exactly one artifact
    (`miniappspec.json`/`miniappspec`), verifies its sha256
    digest, strict-validates bytes, stamps Studio provenance
    (`studio-generate/v1` + pinned model + timestamp),
    re-validates, returns content hash + prompt hash.
  - Non-interactive: agent questions fail fast as `ambiguous`
    carrying the question text (S4 surfaces it); timeouts and
    failures cancel the session.
  - Bounds: 32KB intent, 1MB spec, 10min default timeout.
  - Secret hygiene: intent credential-redacted before prompt
    embedding; output passes the spec secret scan.
- `generate/generate_test.go`: 13 tests (success + provenance +
  assignment + prompt-hash, redaction, invalid-spec, identity
  mismatch ×2, failed, ambiguous+cancel, ended-without-done,
  5 collect refusals, timeout+cancel, 6 request validations,
  prompt determinism).

## CLI note (honest stub maintenance)

`app new`/`generate` stubs now name S4: S3 delivered the engine;
runtime wiring (model/workdir/session config + interactive
clarification loop) belongs to the S4 wizard. No verb pretends
success before its phase lands.

## Gates (this session)

- `gofmt`/`go vet` clean; `go build ./...` green.
- `go test ./generate/`: all PASS; `go test ./gateway/`
  regression green (untouched, verified).
- Live OpenCode execution remains owner-gated (Part 2); S3 ran
  fake-backed only, per boundary.
- CORRECTION (P1-3, prompt43): the live lane was not merely
  owner-gated — it was inoperative (supervisor identity never
  configured; every Start failed closed). Wording fixed here;
  the wiring fix + production-path test landed in prompt43 R4.
