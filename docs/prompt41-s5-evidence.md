# S5 evidence — review card + D3 approval checkpoint

## Built

- `approve/approve.go`: `Binding` (app, spec digest, target,
  operation, canonical permissions) + SHA-256 fingerprint
  (12-hex typed token); `PermissionsOf` (sorted ops/paths,
  effective risk/trust — any permission change alters it);
  `Ceremony` (TTY-required, exact `approve <12hex>`, one
  attempt, fail closed); `WriteFile`/`ReadFile` (0600 records
  under `.studio/approvals/`); `Verify` (recomputes from live
  inputs, names the drift: app/spec/target/operation/
  permissions/tool).
- `approve/owner.go`: workspace owner binding. `RecordOwner`
  at creation (no-clobber, 0600); `CheckOwner` compares
  invoking UID (+ username when known); missing/corrupt/
  mismatch refuses. Per review correction: TTY alone is not
  owner authentication — the ceremony requires both, and the
  residual (malicious same-UID process) is documented, same
  class as Tracker's F-01.
- `approve/review.go`: capability-only card (titles, entity
  names, concrete can/cannot, derived must-ask-before rows,
  tenant line, honest lifecycle status). Never prints op ids,
  connections, paths, step ids, kinds, or workflow ids.
- `cmd/studio/appreview.go`: live `validate` (state `valid`,
  next `request_review`; tenant mismatch → unauthorized),
  `review` (text card / `review_ready` envelope), `approve`
  (owner check → admit → ceremony → record; state
  `approved`, next `run_deploy`). Additive codes only
  (`run_deploy`, `fix_spec`). Terminal probed via x/term.
- `wizard`: `Scaffold` + `new` workspaces record owner;
  new `CheckAppID` helper reused by the CLI.
- `go.mod`: `golang.org/x/term v0.46.0` promoted
  indirect→direct (one-line diff; version pinned by graph).

## Adversarial coverage

Ceremony: non-TTY + correct text refuses; wrong/empty/prefix
text refuses; EOF refuses. Owner: missing/corrupt/tampered/
overwrite refuses. Replay: spec-byte, target, operation,
permission, tool, app-swap mutations all refuse Verify with
named causes. Invalid spec never reaches ceremony (no record
written). Card leak scan over 19 primitive identifiers.

## Gates (this session)

- `gofmt`/`go vet` clean; `go build ./...` green.
- approve (incl. 6 ceremony + 6 verify + 5 owner subtests),
  cmd/studio, wizard, spec, runner, gateway, tools, server,
  generate suites all PASS.

## Hard gate status (unchanged)

No live Sprite mutations: broker (S7) will verify records
before mutating, and live execution stays owner-gated. The
ceremony is demonstrated and tested; live authorization is
still a separate owner act per operation.
