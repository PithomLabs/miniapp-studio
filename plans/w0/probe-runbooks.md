# W0 Probes — Taskfile Entry Points

One command runs every W0 read-only probe:

```text
task w0:probe
```

Per-probe targets, environment overview, and gates:

| Target | What it does |
|---|---|
| `task w0:probe` | All four probes in order (github, fly, slack, box) |
| `task w0:probe:box` | Box probe inside `W0_SPRITE` via the sprite CLI |
| `task w0:probe:slack` | Slack auth + list shapes (**read-only, never posts**) |
| `task w0:probe:github` | GitHub auth/scopes/protection/hooks/PR reads |
| `task w0:probe:fly` | Fly app/machine/secrets/release inventory reads |
| `task w0:env` | Show probe inputs and their state (names only) |
| `task w0:check` | Script gates: syntax, no-trace, redaction + stub E2E |

Implementation lives in `scripts/w0/` (`lib.sh` shared library,
`probe-*.sh` drivers, `box-probe-remote.sh` in-sprite payload) and
is tested by `scripts/w0_test.go`. This file documents the human
surface only and never duplicates script behavior.

## Human responsibilities (everything else is automated)

1. **Dashboard allow-listing** (per connector): the Box connector
   must allow the probe Sprite (never allow-all); record the
   connector name + Sprite in the evidence notes.
2. **Token files** (0600, owner env only): Slack bot token file
   for `W0_SLACK_TOKEN_FILE`. CLIs otherwise use their own login
   (`sprite login`, `gh auth login`, `fly auth login`).
3. **Names/IDs**: `W0_SPRITE` (existing sprite), `W0_BOX_FOLDER_ID`
   (default `0`), `W0_BOX_FILE_ID` (small test file, optional —
   download step skipped without), `W0_GITHUB_REPO` (+ optional
   branch/PR), `W0_FLY_APP` (optional).
4. **Two manual dashboard checks** (no CLI equivalent; paste back
   using the format below): Box webhook availability for the
   backing app (events? signature scheme?) and the Slack app
   inventory (Event Subscriptions on/off? Request URL? scopes?
   signing secret present?).

## Evidence

Probes write redacted JSON to `plans/w0/evidence/<probe>-<UTC>.json`
and refresh `latest-<probe>.json`, printing the written path. Every
document carries `{probe, at, mode, result}`; `mode` is always
`live` for real runs. Exit codes: 0 observed (even a negative
finding), 1 could not observe, 2 usage/env, 3 missing dependency,
4 secret-hygiene refusal (nothing written).

## Redaction (enforced by the scripts, summarized here)

Evidence carries statuses, timings, counts, field-name shapes, and
12-hex handles — never tokens, connection IDs, raw user/channel
IDs, or file contents. Box root lists record counts + types only;
names appear solely inside the configured prompt folder. Any
secret-value pattern aborts the write (exit 4).

## Manual-check paste-back format

```text
CHECK: box-webhooks | slack-app-inventory
DATE (UTC):
RESULT: <answers to the checklist above, secrets stripped>
```

## Notes

- Off-sprite Box 401s are expected gateway behavior, never a
  probe failure.
- Slack posting is out of scope here by design; it belongs to a
  separately authorized integration test, not to W0 probing.
