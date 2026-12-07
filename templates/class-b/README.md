# Class B Miniapp template

Copy this directory into your registered workspace, then point
the `replace` line in `go.mod` at your Studio checkout:

```
replace github.com/PithomLabs/miniapp-studio/sdk => /path/to/miniapp-studio/sdk
```

Then `go build ./...` must pass. The declared contract in
`miniapp.json` matches the derived form — verify with:

```
studio contract check .
```

Any source edit that changes operations, permissions, keys,
uses, versions, or sites requires re-declaring (re-run with
`--emit-derived` and paste the result deliberately).

Class B notes:

- The `digest.send` Job declares its LogicalKey, Uses, and
  Version at bind time; the engine enforces all three.
- `Load`/`LoadAs` record reads at stable sites; `Effect`
  journals provider calls (fenced, reconciled, never double-run).
- Return `*miniapp.BusinessError` for deterministic business
  failures (terminal, no retry). Unwrapped handler errors
  redeliver transiently (bounded attempts, then discarded).
- Schedules and webhooks start Jobs detached: the occurrence
  (fire time / delivery ID) dominates execution identity, so
  replays converge and divergent replays conflict (HTTP 409).
