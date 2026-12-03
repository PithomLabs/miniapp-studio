# Local MCP clients (WU-MCP0 record)

Target commit `b06bf98` (`main`), probed 2026-12-03. SDK:
`github.com/modelcontextprotocol/go-sdk` v1.8.0. Spike: one fixed tool
(`studio.ping` → `{"pong":true,...}`), no secrets, no DB, no auth.

## Tested matrix

| Client (version) | stdio | Streamable HTTP | Evidence |
|---|---|---|---|
| opencode 1.19.6 | `✓ studio-spike connected` via project `opencode.json` | not attempted (stdio suffices) | `plans/evidence/wu-mcp0/transport.log` |
| claude 2.1.233 | `✔ Connected` via local-scope add; project `.mcp.json` correctly gates behind interactive approval (`⏸ Pending approval`, never connected silently) | `✔ Connected` via `--transport http` to loopback spike | same log |
| amp (installed binary) | N/A — not a coding-agent client (SQLite HTTP tool); recorded non-supported | — | `amp --help` in log |

Protocol-level (client-independent): `go test` spike suite green
(in-memory session + `httptest` loopback Streamable round trip);
curl initialize → `Mcp-Session-Id` → `notifications/initialized` →
`tools/list` → `tools/call` full cycle against loopback spike.

## Decision

**stdio is the default local transport** (smallest proven intersection,
no listener). Streamable HTTP stays available per §4.5 if a future client
requires it. No OAuth in this phase.

## Reproduce (disposable; no repo changes)

```sh
# 1. Rebuild the spike (source preserved at plans/evidence/wu-mcp0/spike/)
cp -r plans/evidence/wu-mcp0/spike /tmp/mcp-spike && cd /tmp/mcp-spike
go test ./... -count=1 && go build -o spike .

# 2a. opencode (project-local config; delete dir afterwards)
mkdir -p /tmp/mcp-oclient && cd /tmp/mcp-oclient
cat > opencode.json <<'EOF'
{"$schema": "https://opencode.ai/config.json",
 "mcp": {"studio-spike": {"type": "local",
   "command": ["/tmp/mcp-spike/spike"], "enabled": true}}}
EOF
opencode mcp list   # expect: ✓ studio-spike connected

# 2b. claude (local scope; remove afterwards, verify restore)
sha256sum ~/.claude.json > /tmp/claude.json.sha   # backup first
claude mcp add studio-spike-tmp -- /tmp/mcp-spike/spike
claude mcp list         # expect: ✔ Connected
claude mcp remove studio-spike-tmp
sha256sum -c /tmp/claude.json.sha   # must be OK

# 2c. Streamable HTTP protocol cycle (no client needed)
./spike -mode http -addr 127.0.0.1:18789 &   # then curl per transport.log; kill after
```

## Removal

Delete `/tmp/mcp-spike`, `/tmp/mcp-oclient`, `/tmp/mcp-cclient`;
`~/.claude.json` must checksum-match its pre-probe backup (verified
twice during WU-MCP0). No repo files, no user config, no credentials
are left behind. No model spend occurred at any step (status/health
checks only; project-scope approval was never bypassed).
