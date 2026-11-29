# S1 evidence — machine contract

## Built

- `cmd/studio/appcontract.go`: `AppEnvelope` (byte-stable JSON),
  error taxonomy (`usage|unimplemented|validation|io|unauthorized|
  conflict|internal`), next_action hints (additive-only), exit
  codes (0 ok / 1 error / 2 usage), text renderer.
  `requires_human` is data, never process fate.
- `cmd/studio/app.go`: `studio app` group, 13 lifecycle verbs
  (`init|new|generate|validate|test|review|approve|
  deploy-request|status|runs|logs|stop|rollback`), each with
  `--format text|json` and an honest `unimplemented` stub naming
  its owning phase. `deploy-request` (not `deploy`) — request-
  only by name (D4).
- `cmd/studio/main.go`: `app` dispatch, usage line, silent-exit
  unwrap (rendered errors exit with code, no duplicate print).

## Gates (this session)

- `gofmt -l cmd/` clean; `go vet ./cmd/studio/` clean.
- `go test ./cmd/studio/ -run TestApp`: 8/8 PASS (3 byte-goldens,
  text/usage/format/flag negatives, all-verbs-wired,
  human-gate-exits-zero).
- `go build ./...` + full `go test ./cmd/studio/`: green
  (no regressions from the usage-string change).

## Contract frozen in S1

Envelope keys, exit-code meanings, published error codes and
next_action strings. S2+ may add verbs' behavior and new
next_action values only.
