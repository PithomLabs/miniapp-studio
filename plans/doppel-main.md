# How Doppel Works

Source: `/home/chaschel/Documents/go/Doppel-main` (Node.js 20+, zero npm
dependencies). Doppel is a personal agent living on a Fly Sprite that runs
sketchy code for you — `curl | bash` installers, random scripts, npm
packages with install hooks — inside an isolated sandbox with honeytoken
credentials, returns only the output file you wanted, rewinds the workspace
to a verified snapshot, and keeps watching the installer for behavior drift.
One question judges everything: did it try to take anything, and what did
it leave behind? Built for Fly.io Hacksgiving 2026.

## Five entry points, one pipeline

| Feature | What it does |
|---|---|
| Detonate | Runs a script under OS isolation with 9 fresh honeytokens; egress shims record-and-refuse every outbound call; only `workspace/output/` files passing a 5-invariant release contract leave |
| `curl … \| doppel` | CLI swaps `\| bash` for `\| doppel`; exit 0 clean, 1 suspicious, 2 hostile |
| npm install gate | Typosquat distance, version/maintainer/age intel, sha512 tarball check, then lifecycle scripts run in the sandbox like npm would; install proceeds only on clean |
| Drift watch | Scheduled re-runs fingerprint what the target *does*; alerts on behavior change, distinguishing content-churn from real drift |
| AI-agent guard | Claude Code PreToolUse hook + MCP server run dangerous commands in Doppel first and block hostile ones |

## The core cycle (src/server.js)

`executeDoppelCycleUnsafe` runs every detonation through one serialized
promise chain (runs share a workspace, so they never overlap):

1. Reset to a clean baseline and seed input files (paths validated).
2. Optional prepare script runs *inside the sandbox but before Checkpoint
   Zero*, so its effects become part of the baseline (e.g. npm tarball
   unpack — the diff then shows only what install scripts did).
3. Take Checkpoint Zero (file copy + SHA-256 manifest).
4. `try { detonate → diff → quarantine → stage } finally { rewind +
   parity proof }` — the rewind always runs, even on failure.
5. Connector pipeline: origin intel → deterministic risk rules → LLM
   explanation → release contract → behavioral memory → Box vault →
   Slack notify.
6. Persist the run record with honeytoken values stripped (previews only).

## Isolation: probed, not assumed (src/isolation.js)

`selectIsolation` walks a ladder — `linux-bwrap`, `linux-bwrap-sudo`,
`macos-sandbox-exec`, `linux-unshare-net`, `none` — and picks the
strongest that *actually runs `true`*. The dashboard reports the enforced
strategy. On a Sprite, rootless bwrap refuses (file capabilities), so
Doppel uses `linux-bwrap-sudo`: bwrap via passwordless sudo, then
`setpriv` drops the payload back to the `sprite` user with all
capabilities cleared and `no_new_privs`. Payload gets an empty network
namespace, read-only `/`, private `/tmp`, hidden home/app dir. If nothing
works, mode `none` is shown in red and custom code needs the token.

## Sandbox detonator (src/sandboxDetonator.js)

- Fresh environment built from a literal object (never `process.env`)
  holding 9 per-run honeytokens (`OPENAI_API_KEY`, `GITHUB_TOKEN`,
  `NPM_TOKEN`, `BOX_ACCESS_TOKEN`, … — random `dplhoney_*` strings).
- Egress shims for `curl/wget/nc/ssh/scp/…`, Python `sitecustomize`
  socket hooks, and Node http hooks: every outbound attempt is recorded
  to a trace file and refused (exit 7).
- Encoded-exfil detection: honeytokens are matched in stdout, files, and
  calls after URL/base64/hex decoding, attributed per variable.

## Checkpoints: two tiers (src/checkpointEngine.js, src/spriteControl.js)

- Per-run "Checkpoint Zero" is file-level: full copy + deterministic
  SHA-256 Merkle manifest. The diff classifies every change
  (CLEAN_EXTRACTED_ARTIFACT, UNTRUSTED_DROPPED_FILE,
  HOSTILE_PERSISTENCE_TAMPERING on canary dotfiles, DESTRUCTIVE_DELETION,
  neutral PACKAGE_SELF_MODIFICATION). Canary files (`.bashrc`,
  `authorized_keys`, connector config) turn tampering into evidence.
- Clean staging refuses symlinks, sanitizes filenames, re-hashes after
  copy. Restore replays the copy and proves byte-parity via the Merkle
  root, reporting `residualMalwareBytes` (must be 0).
- Native `sprite-env checkpoints` are whole-machine only: restore
  replaces the writable overlay *and restarts the Sprite*, so Doppel
  uses it solely for the setup-time baseline and an admin-only "rewind
  everything" action — never per run.

## Connector pipeline (src/connectorsPipeline.js)

The gateway pattern, proven live: calls go to
`https://api.sprites.dev/v1/gateway/<provider>/<connection>/<path>`
with **no Authorization header** — the gateway identifies the Sprite and
injects the stored credential. At startup Doppel reads `GET /list` and
routes each step through whatever is attached (tolerant recursive
collector over `gateway_base_url`/`usage_snippet`, provider aliases,
last-good-list kept across failures, 10-minute staleness refresh).

Transport precedence per connector: explicit `DOPPEL_GW_<NAME>` env →
discovered → direct-with-own-key → local. Every step reports its mode:
`gateway`, `direct`, `local`, or `fallback` (live call failed, local
result used, error shown). Steps: origin intel (Apify crawl + always-on
RDAP), deterministic risk rules, LLM narrative, release contract,
Pinecone behavioral memory (8-dim vector, cosine, seeded families),
Box vault (approved artifacts + forensic certificate only), Slack
notify. HTTP helper enforces timeouts, measures latency, truncates
bodies; URLs are redacted before they reach reports.

Verdicts are deterministic: `_scoreRisk` assigns points per observed
behavior (tamper 25, exfil 30, quarantine 25, …; thresholds 20/60 →
CLEAN/SUSPICIOUS/HOSTILE). The LLM (Ollama → Gemini → OpenRouter
failover, template fallback) only explains; its system prompt forbids
changing the score. The 5-invariant release contract (C-01 no real
secrets, C-02 output paths only, C-03 integrity, C-04 no honeytokens in
output, C-05 rewind parity) always runs in-process and gates the vault.

## Drift watches (src/watches.js)

Each check re-detonates the target, builds a sorted behavior set
(files touched, hosts contacted, honeytokens used, lifecycle scripts),
and hashes it to a 16-hex fingerprint. States: BASELINE, STABLE,
CONTENT_CHANGED_BEHAVIOR_STABLE, DRIFTED, ERROR. Drift alerts carry
the added/removed behavior diff and risk delta. History is capped at
30 entries; watches at 50. Because Sprites sleep when idle, an
in-process timer is paired with an external tick: any cron can
`POST /api/watches/tick` to wake the Sprite
(`integrations/github-actions-drift.yml`). Ticks are busy-guarded.

## Auth, store, clients, setup

- Auth (`isTrusted`): admin bearer token (timing-safe compare,
  0600 file or env) or loopback-on-dev-machine-only — loopback is
  never trusted on a Sprite/Fly box or with proxy headers. Untrusted
  visitors get a demo allowlist (fixed installer + 3 npm packages),
  still sandboxed and rate-limited (12 runs/min/client).
- Store (`src/store.js`): JSON files under `~/.local/share/doppel`
  (survives sleep/restarts, hidden from payloads); atomic temp+rename
  writes; run cap 500 with subject-index retention.
- Clients: `bin/doppel.js` CLI (pipe/URL/file/npm/watch/status),
  `bin/doppel-mcp.js` MCP server (4 tools over stdio JSON-RPC),
  `integrations/claude-code-guard.js` PreToolUse hook (blocks at
  suspicious by default, fail-open on Doppel-unreachable unless
  configured to block), GitHub Action cron.
- Setup (`scripts/sprite-setup.sh`): sprite-env check → install
  bubblewrap → mint 0600 admin token → register `sprite-env services
  create doppel --http-port 8080` → baseline checkpoint → print
  `gateway/list` → zero-secret env scan. Public URL via
  `sprite url update --auth public`.

## Tests and honesty

16/16 `node:test` end-to-end tests, fully offline: isolated sandbox
root, gateway discovery off, secrets scrubbed from env, a fixed test
token, and a stub npm registry serving a malicious typosquat tarball.
The suite passed on macOS Seatbelt, Linux bubblewrap, and the Sprite
itself. The README's "What's real and what's simulated" table labels
every claim (e.g. per-run rewind is file-level, not native; install
scripts run without `node_modules`). Limits are stated plainly: 64KB
scripts, 8s runs, 25MB tarballs, serialized execution.
