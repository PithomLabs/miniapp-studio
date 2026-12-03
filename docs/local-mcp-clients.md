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

---

# WU-MCP2 record (appended; M3 gate)

Target commit `0a2edcaa` (`main`). Transport unchanged: stdio default
per ADR-0002. Client versions re-verified present at implementation
time (no model spend): opencode 1.19.6, claude 2.1.233.

## Key classes and trust domains

Three disjoint key classes (§4.7 matrix). One MCP server process
carries ONE credential: run one `studio mcp serve` per trust domain.

```json
// owner-control keys file entry (Owner-facing client ONLY)
{"key_sha256": "<hex>", "tenant": "t-live-a",
 "class": "owner-control", "label": "owner"}
// agent-worker keys file entry (worker client ONLY)
{"key_sha256": "<hex>", "tenant": "t-live-a",
 "class": "agent-worker", "label": "worker-1", "agent_id": "w-1"}
```

The owner credential must NEVER be present in the coding-agent
process, its environment, task workspace, or agent-readable files.
`task mcp:t3-agent:setup` mints the two credentials into separate
0600 files and writes a dual-server project (`studio-owner`,
`studio-worker`) so the trust boundary is structural.

## Tool reachability by class

- `tenant-read`: the 8 reads + `skills_list`/`skills_get` only.
- `owner-control`: reads + `conversation_create`, `message_send`,
  `build_create`, `build_cancel`. Cannot act as a worker.
- `agent-worker`: `agent_claim_next`, `agent_heartbeat`,
  `agent_report_progress`, `agent_submit_result`, `agent_ack_cancel`,
  `agent_assignment_status`, approved skills, and reads scoped to the
  worker's own assignments. `conversation_list` and `activity_list`
  are denied for workers (tenant-wide enumeration is unscopable).
- No class reaches approval, `artifact.decide`, `question.answer`,
  merge, deploy, provision, SQL, shell, or filesystem tools: they
  have no MCP surface at all.

## Reproduce the M3 agent cycle (owner terminal, spends budget)

```sh
task mcp:t3-agent:setup          # binary + dual credentials + project
task mcp:t3-agent:check          # both servers connected (no spend)
MCP_T3_MODEL=<cheapest provider/model> task mcp:t3-agent:run
task mcp:t3:clean                # remove ALL client config afterwards
```

The run drives six bounded one-shot opencode runs: worker
claim+progress, owner cancel, worker heartbeat-observe+ack, owner
create, worker claim+submit, owner status-verify. The redacted
transcript lands in `plans/evidence/wu-mcp2/t3-agent-run-vN.log`
with usage lines when the client reports them. If a run blocks on
permission approval, approve once interactively and re-run; the
transcript distinguishes approval-blocks from tool calls.

## Removal (WU-MCP0 protocol, same bar)

`task mcp:t3:clean` removes the scratch binary, both key files, and
the opencode project; evidence logs stay. Verify no repo files, no
user config (`~/.claude.json` untouched by the opencode path), and
no credentials remain. Worker leases survive client removal by
design (server-side expiry + fencing); they hold no client state.
