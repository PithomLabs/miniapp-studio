# WU-MCP1 T3 runbook (owner terminal)

Proves a real local coding-agent client invokes Studio MCP reads.
Taskfile-first: every step below is one `task` command backed by
`scripts/mcp/`. No manual shell procedures.

## Prerequisites (owner shell)

None beyond the standard dev binding: `task mcp:t3:setup` consumes
`./dev-neon.json` + `$HOME/.config/miniapp-studio/{dev.dsn,operators.json,miniapp-keys.json,miniapp-grants.json,app-role.pw}`
+ `./dev-serve.json` (same files as `task dev:serve`, overridable per
run — see `Taskfile.mcp.yml` vars). If any are missing it tells you
whether to run `task dev:bind` or `task dev:serve-init` first. Setup
also verifies the credential tenant exists in your operators file
(fails fast listing provisioned tenants; override with
`MCP_T3_TENANT`). No manual exports: `studio mcp serve --dev`
assembles `STUDIO_*` from those files, exactly like `dev serve`.

## Procedure

```sh
task mcp:t3:setup   # build binary, mint disposable credential, write opencode project
task mcp:t3:check   # real opencode handshake must report connected (no model spend)
task mcp:t3:run     # OWNER TERMINAL ONLY — model-driven read, spends model budget
task mcp:t3:clean   # remove scratch (binary, keys, project); evidence logs stay
```

Or `task mcp:t3` for setup → check → run in one go (clean stays
separate so failures preserve scratch for inspection).

## If check reports not-connected

Run `task mcp:t3:doctor`. It executes the exact server command from
`opencode.json` with closed stdin under a timeout and records the
redacted stderr reason to `t3-doctor-vN.log` — no guessing from the
client's "Connection closed". Paste that log back for diagnosis.

## What success looks like

- `t3:check` prints an evidence path and exits 0 (`studio connected`).
- `t3:run` prints `t3-opencode-run-vN.log`, exits 0: transcript shows
  the `activity_list` tool call with limit 2 and a summary, no
  `isError`.
- Transcripts land versioned under `plans/evidence/wu-mcp1/`
  (`t3-setup-vN`, `t3-check-vN`, `t3-opencode-run-vN`); prior versions
  are never overwritten. All transcripts are secret-scrubbed by the
  scripts themselves; verify no `<redacted>` gaps before filing.

## If the run blocks on permission approval

`opencode run` may ask to approve the MCP tool call. Approve once
interactively in your own opencode session and re-run
`task mcp:t3:run` (takes the next log version). Do not bypass with
global auto-approve flags.

## Overrides (rarely needed)

- `task mcp:t3:setup DSN_FILE=/elsewhere/dev.dsn` (likewise
  `METADATA_FILE`, `DEV_OPERATORS_FILE`, `DEV_KEYS_FILE`,
  `DEV_GRANTS_FILE`, `DEV_APP_PASSWORD_FILE`, `DEV_MARKER_FILE`).
- `MCP_T3_WORK=/tmp/other` — alternate scratch dir (must stay under /tmp).
- `MCP_T3_TENANT=t-x` — tenant embedded in the disposable credential.
- `MCP_T3_TIMEOUT=600` — bound on client steps (seconds).
- `MCP_T3_PROMPT="..."` — alternate read prompt (must stay read-only).
