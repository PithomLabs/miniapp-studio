# WU-MCP0 completion report — MCP ADR and transport compatibility spike

Target: `main` @ `b06bf9820393018ae99a39c09ab25970a41919e3`.
Worktree at start: same baseline as WU-0 (no implementation dirt).

## Files changed by this unit

- `docs/adr/0002-mcp-boundary.md` (new): authority/duplication boundary,
  key classes, stdio-first transport decision, local-auth posture.
- `docs/local-mcp-clients.md` (new): tested matrix, decision, exact
  reproduce/removal commands.
- `plans/evidence/wu-mcp0/` (new): this report, `transport.log`,
  `spike-tests.log`, `spike/` (full disposable spike source: main.go,
  main_test.go, go.mod, go.sum).
- No `mcp/` package, no routes, no SDK dependency added to the repo
  (spike lives in evidence only, deliberately disposable).

## Transport evidence (all fresh, zero model spend)

Spike: official Go MCP SDK v1.8.0, one fixed tool `studio.ping`
(constant JSON, no secrets/DB/auth). T1: `TestSpikePingInMemory` +
`TestSpikePingStreamableHTTP` PASS (see `spike-tests.log`).

| Probe | Result (verbatim, ANSI stripped) |
|---|---|
| opencode 1.19.6, project `opencode.json`, stdio | `✓ studio-spike connected` |
| claude 2.1.233, local scope, stdio | `✔ Connected` |
| claude 2.1.233, project `.mcp.json`, stdio | `⏸ Pending approval` — correctly never connected silently (trust gate works as designed) |
| curl Streamable HTTP (loopback) | initialize → `Mcp-Session-Id` → initialized(202) → tools/list → tools/call `{"pong":true}` |
| claude 2.1.233 over HTTP | `✔ Connected` to loopback spike |
| amp | not an agent client (SQLite HTTP tool); recorded non-supported |

## Machine-state hygiene (explicit)

- `~/.claude.json`: sha256-backed-up before any mutation; test server
  added then removed; structural diff showed only a transient
  `/projects/<tmpdir>` bookkeeping entry; file restored from backup and
  `sha256sum -c` verified OK twice (after stdio and after HTTP probes).
- Disposable dirs (`/tmp/mcp-spike`, `/tmp/mcp-oclient`,
  `/tmp/mcp-cclient`) removed after use; spike binary/source preserved
  only under `plans/evidence/wu-mcp0/spike/`.
- Spike HTTP server started detached for the curl/client probes, then
  stopped; port verified closed after.
- No credentials created/read/modified; no model invocations anywhere
  (status/health/list commands only).

## Tiers

- T1: spike contract tests green (`go test`, in-memory + `httptest`).
- T2: N/A (no database boundary in a transport spike).
- T3: REQUIRED and met — two real local coding-agent clients
  (opencode, claude) connected to the disposable server; exact
  commands/configs recorded in `docs/local-mcp-clients.md`.

## Gaps / decisions

- Transport decision: **stdio by default** (smallest proven
  intersection); Streamable HTTP proven and available on demand.
- Key classes, loopback/origin/auth rules, and non-supported list are
  in the ADR; nothing here preempts WU-MCP1 handler design.
- No frozen-boundary contact. Rollback: delete the two docs + evidence dir.
