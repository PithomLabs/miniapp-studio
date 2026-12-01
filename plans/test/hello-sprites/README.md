# hello-sprites: "hello world" on Fly.io Sprites

The smallest complete Miniapp Studio example that talks to Fly.io Sprites.
It runs `echo hello world` on one existing sprite and prints the sprite's
output locally.

## Layout

- `go.mod` — nested module pinned to the local sprites-go checkout via a
  `replace` directive (see below).
- `main.go` — the example. Reads config from env, runs the command with a
  30s timeout, distinguishes remote exit failures from connection/auth errors.
- `README.md` — this file.

## Prerequisites

- Go 1.26+ (`go version`).
- An existing sprite and its name.
- A Fly Sprites API token, exported in your terminal. Values are never
  printed by this program; only variable *names* appear in errors.

## Run (owner terminal — makes live Fly API calls)

```bash
cd plans/test/hello-sprites

export SPRITE_TOKEN="<your-token>"   # redacted; never commit this
export SPRITE_NAME="<your-sprite>"
# Optional: export SPRITE_BASE_URL="https://api.sprites.dev"

go mod tidy
go run ./           # sprite must already exist
go run ./ -create   # create it first (with default config) if missing
```

Expected output:

```text
sprite "<your-sprite>" says: hello world
```

With `-create` on a missing sprite you will see the create step first:

```text
sprite "<your-sprite>" not found, creating...
sprite "<your-sprite>" created
sprite "<your-sprite>" says: hello world
```

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `missing required environment variable SPRITE_TOKEN` | Variable not exported in this shell. |
| `401` / auth error | Token wrong or expired; re-export a fresh token. |
| `404` / sprite not found | `SPRITE_NAME` misspelled, or sprite never created — re-run with `-create`. |
| `context deadline exceeded` | Sprite unreachable or slow; retry, then check Fly status. |

## Notes

- The `replace` directive points at `/home/chaschel/Documents/go/sprites-go`
  on this machine, per the requirement to use the local checkout. It is
  machine-specific: on another machine, update the path (or drop the
  `replace` to use the published `sprites-go` module).
- OpenRouter is intentionally unused here. It is configured in the Fly
  dashboard for later examples; this one proves Sprites connectivity only.
- Live `go run` against Fly is owner-terminal work. In automation, only
  `go vet` / `go build` (no network, no token) are CI-safe.
