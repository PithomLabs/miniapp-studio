# Miniapp Studio Sprite-Readiness Report

Date: 2026-12-01. Scope: is Studio ready to run a robust built-in sprite
agent lifecycle on Fly.io Sprites, judged against the hello-sprites bar and
the full sprites-go SDK surface. Evidence base: six researcher passes over
`/home/chaschel/Documents/go/miniapp-studio` (module
`github.com/PithomLabs/miniapp-studio`, go 1.27.3,
`/home/chaschel/Documents/go/miniapp-studio/go.mod:1-10`, sprites-go v0.2.2)
and `/home/chaschel/Documents/go/sprites-go` (module
`github.com/superfly/sprites-go`,
`/home/chaschel/Documents/go/sprites-go/go.mod:1`), plus a hostile critic
pass that line-verified the lifecycle wiring claims. All paths below are
absolute so they open directly.

Subsystem owners (one-line roles, line-verified by the dedicated pass):
server/ = HTTP control plane + runtime wiring + sender
(`/home/chaschel/Documents/go/miniapp-studio/server/doc.go:1-3`,
`/home/chaschel/Documents/go/miniapp-studio/server/server.go:39-67`,
`/home/chaschel/Documents/go/miniapp-studio/server/routes.go:17-24`,
`/home/chaschel/Documents/go/miniapp-studio/server/invoke.go:17-20`,
`/home/chaschel/Documents/go/miniapp-studio/server/sender.go:1-19`); tools/ =
state-mutating studio miniapp (`/home/chaschel/Documents/go/miniapp-studio/tools/doc.go:1-2`,
`/home/chaschel/Documents/go/miniapp-studio/tools/tools.go:20-73`,
`/home/chaschel/Documents/go/miniapp-studio/tools/build.go:17-26`); runner =
read-only spec interpretation, GET-only
(`/home/chaschel/Documents/go/miniapp-studio/runner/doc.go:1-8`,
`/home/chaschel/Documents/go/miniapp-studio/runner/admission.go:27`,
`/home/chaschel/Documents/go/miniapp-studio/spec/types.go:77-81`);
gateway/ = builder-sprite agent protocol + supervision + outbox
(`/home/chaschel/Documents/go/miniapp-studio/gateway/protocol.go:1-8`,
`/home/chaschel/Documents/go/miniapp-studio/gateway/adapter.go:10-15`,
`/home/chaschel/Documents/go/miniapp-studio/gateway/supervisor.go:42-44`,
`/home/chaschel/Documents/go/miniapp-studio/gateway/outbox.go:36-40`,
`/home/chaschel/Documents/go/miniapp-studio/gateway/server.go:22-27`); fly/ =
SpriteManager SDK adapter + lifecycle contract
(`/home/chaschel/Documents/go/miniapp-studio/fly/doc.go:1-4`,
`/home/chaschel/Documents/go/miniapp-studio/fly/interfaces.go:11-25`,
`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:10-16`);
store/ = Postgres access, migrations, sessions, receipts
(`/home/chaschel/Documents/go/miniapp-studio/store/doc.go:1-4`,
`/home/chaschel/Documents/go/miniapp-studio/store/migrate.go:19-20`,
`/home/chaschel/Documents/go/miniapp-studio/store/sessions.go:18-25`,
`/home/chaschel/Documents/go/miniapp-studio/store/lifecycle_receipts.go:42`);
sandbox/ = Docker-only execution of untrusted artifacts
(`/home/chaschel/Documents/go/miniapp-studio/sandbox/doc.go:1-4`);
agentlaunch+agentenv+proxy+control = local confined generation path
(`/home/chaschel/Documents/go/miniapp-studio/agentlaunch/agentlaunch.go:1-10`,
`/home/chaschel/Documents/go/miniapp-studio/agentenv/agentenv.go:1-12`,
`/home/chaschel/Documents/go/miniapp-studio/proxy/proxy.go:1-10`,
`/home/chaschel/Documents/go/miniapp-studio/control/control.go:1-6`);
spec/runner/geninput/genbuild/generate/artifact = spec pipeline
(`/home/chaschel/Documents/go/miniapp-studio/spec/doc.go:1-7`,
`/home/chaschel/Documents/go/miniapp-studio/geninput/geninput.go:1-11`,
`/home/chaschel/Documents/go/miniapp-studio/genbuild/genbuild.go:1-12`,
`/home/chaschel/Documents/go/miniapp-studio/generate/generate.go:1-10`,
`/home/chaschel/Documents/go/miniapp-studio/artifact/contract.go:8`);
deploy+hostexec+approve = authorized release path
(`/home/chaschel/Documents/go/miniapp-studio/deploy/broker.go:13-24`,
`/home/chaschel/Documents/go/miniapp-studio/deploy/releaser.go:17-22`,
`/home/chaschel/Documents/go/miniapp-studio/approve/approve.go:1-11`,
`/home/chaschel/Documents/go/miniapp-studio/hostexec/queue.go:29-40`);
secrets+models = configuration + model resolution
(`/home/chaschel/Documents/go/miniapp-studio/secrets/registry.go:1-6`,
`/home/chaschel/Documents/go/miniapp-studio/models/models.go:1-5`);
cmd/studio|gateway|hostexec = entry points
(`/home/chaschel/Documents/go/miniapp-studio/cmd/studio/main.go:1-3`,
`/home/chaschel/Documents/go/miniapp-studio/cmd/gateway/main.go:1-4`,
`/home/chaschel/Documents/go/miniapp-studio/cmd/hostexec/main.go:1-3`).

## 1) Verdict: SDK-capable, NOT lifecycle-ready

Short answer: Studio can already do everything the hello-sprites test does,
at the adapter-verb level — but it is NOT Sprite-ready as a robust built-in
sprite agent lifecycle. The lifecycle layer exists as a tested contract with
no production wiring.

### 1a) What the hello-sprites bar is

`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:1-20`
defines the bar: connect to one existing sprite and run `echo hello world`
on it — "the smallest possible sprites-go program: no provisioning, no
services, no LLM calls". Concretely it exercises: `sprites.New(token, opts...)`
with optional `WithBaseURL`
(`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:54-59`),
a 30s `context.WithTimeout`
(`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:37-61`),
`client.Sprite(name).CommandContext(ctx, "echo", "hello", "world").Output()`
with typed `*sprites.ExitError` handling and a "sprite not found" hint
(`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:68-84`),
plus an optional `-create` path doing GetSprite-then-CreateSprite with
409-conflict tolerance
(`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:89-110`).

### 1b) Hello-equivalence: PASS (at adapter level)

Every hello verb has a working Studio equivalent today:

- Client construction is identical: sole SDK constructor
  `/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:95`
  `NewSpriteAdapter` calls `sprites.New(token)` or
  `sprites.New(token, WithBaseURL)` — the same two options hello uses.
- Production builds the client correctly:
  `/home/chaschel/Documents/go/miniapp-studio/server/server.go:190` loads the
  token from a 0600 mode-checked token file and passes baseURL `""` (SDK
  default `https://api.sprites.dev`); the CLI path
  `/home/chaschel/Documents/go/miniapp-studio/cmd/studio/appops.go:46` does
  the same via `--sprites-token-file` plus `loadStrictToken`
  (`/home/chaschel/Documents/go/miniapp-studio/cmd/studio/appdeploy.go:119`).
- Exec: `/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:190`
  `Exec` uses `client.Sprite(name).CommandContext(ctx, ...)` with the
  caller's ctx and maps `ExitError` to an ExitCode+output result — the same
  typed-error discipline as hello's
  `/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:72-77`.
- Create/Get: `/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:103`
  `CreateSprite` and
  `/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:117`
  `GetSprite` cover hello's `-create` path, and
  `/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:14`
  `asNotFound` distinguishes not-found from transient by message match, the
  same technique hello uses by string-matching "sprite not found"
  (`/home/chaschel/Documents/go/miniapp-studio/plans/test/hello-sprites/main.go:80-96`).
- The adapter's provision wire behavior is proven without a live backend:
  `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_parity_test.go:198-201`
  runs the contract suite against the real SDK adapter pointed at a scripted
  HTTPS double and asserts the POST-then-GET provision wire log.

### 1c) Lifecycle-readiness: FAIL (seven load-bearing gaps)

Passing hello only proves the SDK verbs work. A robust built-in sprite agent
lifecycle needs a wired, durable, exactly-once controller — and the critic
pass line-verified that none of that reaches production:

1. The Lifecycle controller is unwired: `NewLifecycle` is constructed only
   in tests
   (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_contract_test.go:52`,
   `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_parity_test.go:209`,
   `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_provider_test.go:102`);
   no production caller was found.
2. Durable receipts are disconnected:
   `/home/chaschel/Documents/go/miniapp-studio/store/lifecycle_receipts.go:42`
   `SaveLifecycleReceipt` and `:91` `LatestLifecyclePosition` are called only
   from
   `/home/chaschel/Documents/go/miniapp-studio/store/lifecycle_receipts_test.go:35`;
   the controller offers only the in-memory `MemoryRecorder`
   (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:175-198`)
   and `Reconcile` reads only `provider.Describe`
   (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:379-394`).
3. Exactly-once is in-memory only: the `replayed` map at
   `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:239` plus the
   replay check at `:340`; `:18-21` states restart drops state and durable
   position is out-of-contract B2-01B scope.
4. The proposed agent states (`starting/attached/detached/degraded`) break
   closed vocabularies: states are fixed at
   `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:45-50`
   (`absent/asleep/awake/connected`) and CHECK-constrained in
   `/home/chaschel/Documents/go/miniapp-studio/store/migrations/000025_sprite_lifecycle.up.sql:14-17`.
5. `tools/ingest.go:17-30` + `server/sender.go` never drive Lifecycle: ingest
   handles `agent.*` build events via `requireBuild/transitionBuild`
   (`/home/chaschel/Documents/go/miniapp-studio/tools/build.go:100-139`) with
   zero `Lifecycle/SetPower/Attach` references — the build-scoped (per
   `build_id`) to sprite-scoped (per builder sprite) mapping does not exist.
6. Auth gating is overstated: `DecisionAuthorizer` at
   `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:120-122`
   owns shape only; revocation lives at the server boundary (B2-08).
7. The proposed stable identity `builderSpriteName` is weak and unreachable:
   8-hex-char (32-bit) SHA256 truncation per scope
   (`/home/chaschel/Documents/go/miniapp-studio/tools/build_provision.go:63-66`,
   despite the "collision-resistant" comment at `:32-38`), empty-appID
   collapse to `"default"` (`:60-62`), and unexported inside `tools/` so
   `fly/` cannot reuse it.

Supporting production-hardening gaps (timeouts, retry, ctx, logging, orphan
reaping, checkpoint races) are detailed in section 4. Bottom line: hello
passes, the lifecycle contract is well-tested, but building the robust
built-in sprite agent lifecycle is still greenfield integration work, not a
wiring tweak.

## 2) Sprite lifecycle reference (sprites-go SDK surface)

SDK root: `/home/chaschel/Documents/go/sprites-go`. Types catalogue:
`/home/chaschel/Documents/go/sprites-go/types.go:7` (`SpriteConfig`,
`URLSettings`, `SpriteInfo`, `CreateSpriteRequest`, `UpdateSpriteRequest`,
`ListOptions`, `SpriteList`, `Session`, `ExecOptions`, `Checkpoint`,
`StreamMessage`, `ProxyInit`+`Response`, `PortNotificationMessage`,
`Service`+state/request/log-event, `NetworkPolicy`).

### 2a) Client construction and handles

- `New(token string, opts ...Option) *Client`
  (`/home/chaschel/Documents/go/sprites-go/client.go:64`): defaults baseURL
  `https://api.sprites.dev`, controlInitTimeout 2s, pooled `http.Client` with
  30s timeout; trims baseURL; wraps transport with version capture + dial +
  signals.
- `NewClient(baseURL, token)` compat wrapper
  (`/home/chaschel/Documents/go/sprites-go/client.go:129`); options
  `WithBaseURL:134`, `WithHTTPClient:141` (nil rebuilds default),
  `WithControlInitTimeout:149`, `WithDisableControl:157`,
  `WithNetDialContext:165` — order-independent, clones transport.
- `WithClientSignals`
  (`/home/chaschel/Documents/go/sprites-go/client_signals.go:17`) attaches
  `Fly-Client-*` headers to HTTP + WS dials; nil is a no-op
  (`applyClientSignalHeaders:27`).
- `Sprite(name)` / `SpriteWithOrg`
  (`/home/chaschel/Documents/go/sprites-go/client.go:173-188`) return a
  handle only (no server create); block up to controlInitTimeout in
  `ensureControlSupport`.
- `Close` (`/home/chaschel/Documents/go/sprites-go/client.go:406`) closes all
  per-sprite control pools; `getOrCreatePool:380` is lazy per sprite.
- `CreateToken(ctx, flyMacaroon, orgSlug, inviteCode, apiURL...)`
  (`/home/chaschel/Documents/go/sprites-go/client.go:260`) POSTs
  `/v1/organizations/{o}/tokens` with FlyV1 auth, HTTP/1.1 forced; 4xx/5xx
  become `*APIError`, else `StatusError`.
- `signalSession`
  (`/home/chaschel/Documents/go/sprites-go/client.go:351`) POSTs
  `/v1/sprites/{s}/exec/{id}/kill?signal=&timeout=0s`; 410 Gone maps to nil
  (already exited).
- Deprecated shims: `Create(name)` → `CreateSprite(bg)`, `List` →
  `ListAllSprites(bg)`
  (`/home/chaschel/Documents/go/sprites-go/client.go:203-209`).

### 2b) Sprite management (provision / describe / destroy)

- `CreateSpriteWithOrg` (`/home/chaschel/Documents/go/sprites-go/management.go:20`;
  `CreateSprite:15` delegates): POST `/v1/sprites`, expects 201 else
  `*APIError`; returns `Sprite{name, Status:created}`.
- `GetSpriteWithOrg` (`/home/chaschel/Documents/go/sprites-go/management.go:90`;
  `GetSprite:85` delegates): GET `/v1/sprites/{n}`; 404 yields a plain
  "sprite not found" error (NOT an `APIError`); 200 decodes `SpriteInfo`.
- `ListSprites` (`/home/chaschel/Documents/go/sprites-go/management.go:154`):
  GET `/v1/sprites?max_results&continuation_token&prefix`; nil opts default
  MaxResults 100; non-200 → `*APIError`.
- `ListAllSpritesResult` (`/home/chaschel/Documents/go/sprites-go/management.go:240`)
  paginates 100/page until `!HasMore`; `ListAllSprites:219` /
  `WithOrg:230` return `.Sprites`.
- `DeleteSprite` (`/home/chaschel/Documents/go/sprites-go/management.go:295`)
  DELETE expects 200/204; `DestroySprite:329` alias; `Sprite.Delete:334`;
  `Sprite.Destroy`
  (`/home/chaschel/Documents/go/sprites-go/sprite.go:61`) uses a Background
  ctx.
- `UpgradeSprite` (`/home/chaschel/Documents/go/sprites-go/management.go:339`)
  POST `.../upgrade` expects 200/204; `Sprite.Upgrade:373`.
- `UpdateURLSettings` (`/home/chaschel/Documents/go/sprites-go/management.go:378`,
  `Sprite` wrapper `:422`) PUTs `/v1/sprites/{n}` expecting 200;
  `UpdateSprite:427` PUTs `UpdateSpriteRequest{url_settings,labels,clear_labels}`
  (no `Sprite` wrapper).
- `Sprite` handle (`/home/chaschel/Documents/go/sprites-go/sprite.go:15`):
  `{name,client,org + API fields}`, `useLegacyExecEndpoint:38`,
  `supportsControl:41`; `ensureControlSupport:67` lazily dials control, sets
  the flag, seeds the pool.

### 2c) Exec (the hello path)

- `Cmd` (`/home/chaschel/Documents/go/sprites-go/exec.go:19`) mirrors
  `exec.Cmd` (Path/Args/Env/Dir/Stdin/Stdout/Stderr) plus
  `TextMessageHandler:112` for port notifications; `Command:122`;
  `CommandContext:136` panics on nil ctx.
- `Run:173` = Start+Wait. `Start`
  (`/home/chaschel/Documents/go/sprites-go/exec.go:182`) errors if already
  started; attaches version fetch; `ensureControlSupport`; checks out control
  if supported; 404 attach retry with legacy `/exec?id=` + forced TTY (`:293`).
- `Wait` (`/home/chaschel/Documents/go/sprites-go/exec.go:353`):
  `ErrNotStarted:15` if never started; cached `waitErr`; exit -1 means
  "connection closed"; nonzero → `*ExitError`; sends release + checkins
  control.
- `Output:425` / `CombinedOutput:439` error when streams preset;
  `StdinPipe:458` / `StdoutPipe:476` / `StderrPipe:494` error if preset or
  after start.
- `SetTTY` (`/home/chaschel/Documents/go/sprites-go/exec.go:512`) panics
  after start; `SetOutputOffset:524` panics after start / negative;
  `SetTTYSize:540` sets initial size pre-start, resizes post-start, errors if
  !tty; `Resize:565` deprecated.
- `Signal` (`/home/chaschel/Documents/go/sprites-go/exec.go:590`):
  INT/TERM/HUP/KILL/QUIT/USR1/USR2; WS `signal` capability else HTTP fallback
  via sessionID; errors before start / after finish / without session ID.
- `ExitCode` (`/home/chaschel/Documents/go/sprites-go/exec.go:621`) is -1
  until finished; `ConnectionMode:159` is `control`/`direct`/`""`;
  `buildWebSocketURL:633` builds `ws(s) /v1/sprites/{n}/exec[/{id}]` with
  cmd/path/env/dir/tty/rows/cols/cc/output_offset/stdin.
- `ExitError{Code}` (`/home/chaschel/Documents/go/sprites-go/exec.go:739`),
  `ExitCode():748`; `Sys()` is `WaitStatus<<8` (unix:exec_unix.go:9,
  windows:exec_windows.go:9).
- `SetControlMode`
  (`/home/chaschel/Documents/go/sprites-go/exec_options.go:8`) errors after
  start; enabling requires sessionID (`?cc=true` query).

### 2d) WebSocket transport

- `StreamID` (`/home/chaschel/Documents/go/sprites-go/websocket.go:25`):
  stdin 0 / stdout 1 / stderr 2 / exit 3 / stdinEOF 4; keepalive ping 15s /
  pong 45s / write 10s (`:34`); `ControlMessage{resize,signal}:41`.
- `Start` (`/home/chaschel/Documents/go/sprites-go/websocket.go:148`):
  ctx-aware handshake; control path sends `op.start` exec JSON (`:205`);
  direct path dials WS (`:235`) with netDialContext; failures become
  `commandConnectionError`.
- `waitForSessionInfo` (`/home/chaschel/Documents/go/sprites-go/websocket.go:301`):
  attach-on-control waits 30s for `session_info` to set TTY/sessionID;
  `error` type becomes an error; direct attach skips (legacy: caller Tty).
- `ExitCode:658` (-1 unless exit received), `HasCapability:721` from
  `X-Sprite-Capabilities`, `SessionID:730`, `Resize:701` (no-op if !tty),
  `Signal:711` (errors if adapter nil), `copyNonTTYStdin:846` always sends
  EOF.

### 2e) Filesystem

- `FS` (`/home/chaschel/Documents/go/sprites-go/filesystem.go:19`): `io.FS`
  (`fs.FS`+StatFS+ReadFileFS+ReadDirFS) + Write/Mkdir/MkdirAll/Remove/
  RemoveAll/Rename/Copy/Chmod + Context variants; `Filesystem():44` roots at
  `/`; `FilesystemAt:52`.
- `statContext:154` stats via `/fs/list` (file lists itself; dir via parent
  entry; `/` synthetic); 404 → `fs.ErrNotExist` in `*fs.PathError`.
- `ReadFileContext:239` GET `/fs/read` accepts 200/206; `ReadDir:274` GET
  `/fs/list`; `WriteFileContext:339` PUT `/fs/write?mode&mkdirParents=true`
  expects 200/201; `Mkdir:374` via `.keep` write; `MkdirAll:381` = Mkdir.
- `removeInternal:405` DELETE `/fs/delete?recursive`; `Rename:443` POST
  `/fs/rename` JSON; `CopyContext:493` POST `/fs/copy` recursive=true;
  `ChmodContext:540` POST `/fs/chmod` mode `%04o&0777`; all failures are
  `*fs.PathError`.
- `FsControlOptions`
  (`/home/chaschel/Documents/go/sprites-go/filesystem_control.go:33-89`):
  WorkingDir (default `/home/sprite`), Mode (write default 0644),
  MkdirParents (default true), AsRoot, Recursive, PreserveAttrs, Uid/Gid,
  Range.
- Control-path ops: `FsReadControl:186`, `FsWriteControl:255`,
  `FsListControl:321`, `FsDeleteControl:378`, `FsChmodControl:433`,
  `FsCopyControl:556`, `FsRenameControl:618` (JSON meta + binary frame +
  `op.complete`); `FsChownControl:489` requires uid||gid;
  `FsStatControl:671` via list; `checkout:698` fails if `!supportsControl`;
  `waitControlComplete:730` loops to `op.complete`/`op.error`.

### 2f) Services

- `ServiceStream` (`/home/chaschel/Documents/go/sprites-go/services.go:23`):
  `Next` skips blank lines, NDJSON `ServiceLogEvent`, requestID-wrapped
  errors, `io.EOF`; `Close:52`; `ProcessAll:61`.
- `ListServices:82` GET `.../services` 200 else `StatusError`;
  `GetService:117` 404 → "service not found"; `Sprite` wrappers `:112`, `:152`.
- `CreateServiceWithDuration:162` PUT `.../services/{n}?duration=` expects
  200, 409 → "service conflict", Timeout-0 stream client;
  `CreateService:157`; `Sprite:211`, `:216`.
- `DeleteService:221` DELETE expects 204 (404/409 mapped);
  `StartService:261` POST `.../start?duration`; `StopService:319` POST
  `.../stop?timeout` (409 → "service not running"); `Sprite:256`, `:309`,
  `:314`, `:373`, `:378`.
- `SignalService:383` POST `.../services/signal{name,signal}` expects 204;
  404/409/400-invalid-signal mapped; `Sprite:437`.

### 2g) Checkpoints

- `CreateCheckpointWithComment:31` / `CreateCheckpoint:79`
  (`/home/chaschel/Documents/go/sprites-go/checkpoint.go:31-89`) POST
  `.../checkpoint{comment?}` → `CheckpointStream` NDJSON `StreamMessage`;
  `Sprite:84`, `:89`; streaming Timeout-0 client (`:55` — cancellation via
  ctx only).
- `ListCheckpointsWithOptions:108` GET `.../checkpoints?history=&includeAuto=`;
  `ListCheckpoints:100` excludes auto; `text/plain` history → "text response
  not supported in SDK" error (`:147`); `Sprite:160`, `:165`.
- `GetCheckpoint:170` GET `.../checkpoints/{id}`; `RestoreCheckpoint:209`
  POST `.../restore` → `RestoreStream`; stream Next/Close/ProcessAll
  (`:251-366`) reuse the NDJSON+requestID pattern.

### 2h) Proxy, network policy, sessions

- `ProxySocket:161` (`/home/chaschel/Documents/go/sprites-go/proxy.go:161`):
  tcp only; `dialProxyWebSocket:285` wss `.../proxy`, 1MB buffers,
  Bearer+`Sprite-Client-Features:control`; `initSocketTCP:236` requires
  status "connected"; `Sprite:435`.
- `parseProxyAddr:177` (host defaults localhost, port 1-65535); `proxyConn`
  `net.Conn:50` (Read skips non-binary, close→EOF; Write binary; Close`:96`
  once with 1s close deadline; LocalAddr nil).
- `controlProxyConn:148` Close releases+checkins instead of closing;
  `initControlSocketTCP:252` op proxy keep_alive.
- `ProxyPort:354` single mapping via `ProxyPorts:373` (cleans up created on
  failure); `Sprite:440`, `:445`; `createProxySession:393` listens
  `localhost:{local}`; `handleConnection:481` prefers control, falls back
  direct, bidirectional `io.Copy`.
- `ProxySession:589` idempotent Close, `LocalAddr:603`, `Wait:612`;
  `ProxyManager:617` New/AddSession/CloseAll/WaitAll.
- `GetNetworkPolicy` (`/home/chaschel/Documents/go/sprites-go/policy.go:13`)
  GET `.../policy/network` 200-decode else `StatusError`;
  `UpdateNetworkPolicy:48` POST expects 204, 400 → "invalid policy";
  `Sprite:43`, `:84`; `Rule{domain,action allow|deny,include}`
  (`/home/chaschel/Documents/go/sprites-go/types.go:192`).
- `ListSessions` (`/home/chaschel/Documents/go/sprites-go/session.go:18`)
  GET `.../exec`, tolerant parse (missing sessions → empty); `Sprite:103`;
  `AttachSession:108`/`WithOrg:113` → `*Cmd{sessionID}`;
  `AttachSessionContext:139`; `Sprite:134`, `:146`; `SignalSession:152`.
- Helpers: `IsSessionActive` <5min (`:157`); `GetActivityAge:169`.

### 2i) Control pool, version, errors, debug

- Pool caps (`/home/chaschel/Documents/go/sprites-go/control_pool.go:17`):
  maxPoolSize 100, drain 20→10, dialTimeout 30s; `checkout:70` reuses idle
  (drops closed), pendingDials outside lock; errors: pool closed / at cap /
  closed-during-dial.
- `checkin:143` marks idle + `tryDrainLocked:162` closes oldest idle;
  `dial:212` wss `.../control:267` with netDialContext+signals, failure →
  `commandConnectionError`; `readLoop:300` busy→readCh(1000), idle handles
  dial/keepalive; `sendRelease:374`.
- `supportsPathAttach`
  (`/home/chaschel/Documents/go/sprites-go/version.go:47`): dev→true,
  rc>=0.0.1-rc30, release→true, ""/unparseable→false; `extractChannel:17`;
  `versionCapturingTransport:75` stores `Sprite-Version:86`.
- `SpriteVersion` (`/home/chaschel/Documents/go/sprites-go/client.go:214`)
  cached server version; `supportsPathAttach:223`; `FetchVersion:231` HEAD
  `.../exec` to capture version.
- `APIError` (`/home/chaschel/Documents/go/sprites-go/errors.go:21`):
  `{error,message,errors[],limit,window,retry_after,current_count,upgrade,status,headers,requestID}`;
  `Error():73`; `IsRateLimitError:90` (429); `IsCreationRateLimited:95`;
  `IsConcurrentLimitExceeded:100`; `GetRetryAfterSeconds:106`
  (JSON-then-header).
- `parseAPIError:116` nil if <400; captures `Fly-Request-Id` +
  `Retry-After`/`X-RateLimit-*`; raw-body fallback; `ParseAPIError:190`
  exported; `IsAPIError:169`; `IsRateLimitErr:179`.
- `StatusError:216` preserves "API returned status %d" + fly-request-id;
  `withRequestID:228` wraps preserving Is/As.
- `connectionError:12`
  (`/home/chaschel/Documents/go/sprites-go/connection_error.go:12`):
  multi-Unwrap cause+APIError; `sanitizeConnectionDetail:27` redacts
  creds/URLs/control chars, 512 cap; `commandConnectionError:65` "(HTTP %d);
  fly-request-id...: detail: cause".
- `SetDebug` (`/home/chaschel/Documents/go/sprites-go/debug.go:23`) slog
  debug switch; `SPRITES_SDK_DEBUG` env init (`:11`).

## 3) Current Studio usage mapped to lifecycle steps

Owned boundary: `/home/chaschel/Documents/go/miniapp-studio/fly/doc.go:1-4`
declares `fly/` the Fly control-plane boundary; the owned surface is
`SpriteManager`
(`/home/chaschel/Documents/go/miniapp-studio/fly/interfaces.go:11-25`):
Create/Get/Delete sprites, services, Exec, WriteFile, checkpoints, network
policy. The SDK adapter is `SpriteAdapter`
(`/home/chaschel/Documents/go/miniapp-studio/fly/sprites.go:40`) with a 1MiB
remote-output cap and not-found translation.

### 3a) Step-by-step mapping

| Lifecycle step | Studio call site | SDK verb used | Notes |
|---|---|---|---|
| Client build | `fly/sprites.go:95` `NewSpriteAdapter` | `sprites.New(token[, WithBaseURL])` | Sole constructor; no custom HTTP client, control timeout, or net dial |
| Prod client | `server/server.go:190` | via `NewSpriteAdapter` | Token from 0600-checked file, baseURL `""` = SDK default |
| CLI client | `cmd/studio/appops.go:46` | via `NewSpriteAdapter` | `--sprites-token-file` + `loadStrictToken`, `context.Background` |
| Provision | `fly/sprites.go:103` `CreateSprite` | `CreateSpriteWithOrg(ctx,name,SpriteConfig{Region},nil,labels)` + `GetSprite` verify | Raw error passthrough |
| Describe/existence | `fly/sprites.go:117` `GetSprite` | `client.GetSprite` + `asNotFound` | String-match on "not found" (`fly/sprites.go:14`) |
| Destroy | `fly/sprites.go:139` `DeleteSprite` | `client.DeleteSprite` + `asNotFound` | Same mapping |
| URL settings | `fly/sprites.go:144` `UpdateURLSettings` | `client.UpdateURLSettings` passthrough | No not-found mapping |
| Service create | `fly/sprites.go:152` `CreateService` | `client.CreateService` (Cmd/Args/HTTPPort only, no Needs) | `defer stream.Close`, `ProcessAll` drain, error events → `fmt.Errorf` |
| Service get/delete | `fly/sprites.go:169` / `:184` | `GetService` / `DeleteService` + `asNotFound` | Maps Status/PID/Error |
| Exec (hello path) | `fly/sprites.go:190` `Exec` | `client.Sprite(name).CommandContext(ctx,...)` | Caller ctx (no own timeout); 1MiB capped writers; `ExitError` → ExitCode+output; refuses empty argv pre-call |
| WriteFile | `fly/sprites.go:221` `WriteFile` | `Sprite().Filesystem().MkdirAll+WriteFile(0644)` | IGNORES ctx (`_ = ctx`); absolute-path guard only; non-ctx variants |
| Checkpoint create | `fly/sprites.go:252` `CreateCheckpoint` | `CreateCheckpoint[WithComment]` + drain + `ListCheckpoints` newest-by-CreateTime | Caller must serialize per sprite; misattribution race |
| Checkpoint restore | `fly/sprites.go:292` `RestoreCheckpoint` | `client.RestoreCheckpoint` + drain | Error events → `fmt.Errorf` |
| Network policy | `fly/sprites.go:307` / `:324` | `client` policy passthrough | Owned-type mapping |
| Connectors | `fly/connectors.go:17` `ConnectorClient` | NONE (hand-rolled REST, own 30s `http.Client`) | SDK exposes no connectors |

Lifecycle-contract layer on top of the adapter
(`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_adapter.go`):
`Provision:33` / `Destroy:39` / `Describe:46` delegate to
Create/Delete/GetSprite; `Describe` maps NotFound→`absent` while other errors
propagate (outage ≠ absence). `SetPower:61` always returns
`UnsupportedError`: no SDK power primitive exists — pause/wake is automatic
per vendor docs, so sleep is observed, never commanded, and wake is any
request. `Attach:97` / `Detach:113` emulate session hold via `Exec curl`
over `/.sprite/api.sock` Tasks API (create/delete `studio-mgmt` 30m hold);
nonzero exit yields a bounded (1000-rune, `:127`) error.

### 3b) Lifecycle contract as designed (not as wired)

- Vocabulary: transitions provision/wake/sleep/connect/disconnect/destroy
  over states `absent/asleep/awake/connected`
  (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:31-50`).
- Controller: `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:226`
  `Lifecycle` — gated transitions, idempotent replay, receipts; one mutex
  held across the provider effect gives exactly-once (`:233`;
  `FakeLifecycleProvider` and `MemoryRecorder` separately mutex-guarded;
  human-paced by design).
- Receipts: `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:159`
  `LifecycleReceipt` (Key/From/To/At/Approver/Provider/Latency) per
  transition; recording is in-memory `MemoryRecorder` (`:175-198`).
- Replay: `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:340`
  per-key exactly-once with scope/stale conflict refusal; proven by the
  8-goroutine same-key test asserting identical receipts and exactly 1
  provider call
  (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_contract_test.go:240`
  `ConcurrentSameKey`; `ConcurrentDistinct` covers disjoint sprites).
- Reconcile: `/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle.go:379-394`
  re-derives `absent` vs adopted-`awake` from `provider.Describe` only.
- Durable receipts table exists but is unwired:
  `/home/chaschel/Documents/go/miniapp-studio/store/lifecycle_receipts.go:42`
  `SaveLifecycleReceipt` persists to `studio.sprite_lifecycle_receipts`
  (migration 000025) keyed by idempotency key; `:13-16` says "mapping lives
  at the call site" — but no non-test call site exists.
- Contract parity: the same suite runs against the fake AND the live SDK
  adapter (provision/destroy/describe), plus wire-log and error-mapping
  parity tests
  (`/home/chaschel/Documents/go/miniapp-studio/fly/lifecycle_parity_test.go:198`).

### 3c) Adjacent machinery the lifecycle must plug into

- Build state machine `assigned→running→waiting_user/succeeded/failed/cancelled`
  (`/home/chaschel/Documents/go/miniapp-studio/tools/build.go:19-26`),
  turn machine (`:59`) and question machine (`:74`); gateway event ingest
  appends to `studio.events` + stream row with state-guarded transitions
  (`/home/chaschel/Documents/go/miniapp-studio/tools/ingest.go:137`).
- Builder sprite provisioning today: per-(tenant,app) long-lived builder
  sprite `studio-bld-<t>-<a>` + advisory lock + embedded install bundle
  (`/home/chaschel/Documents/go/miniapp-studio/tools/build_provision.go:39`).
- Studio→gateway dispatch: durable loop over `studio.commands` rows, row id =
  gateway message id, 25 attempts with backoff
  (`/home/chaschel/Documents/go/miniapp-studio/server/sender.go:1-19`);
  HMAC-verified callback → `build.ingest_event` with fresh per-attempt key,
  dedup inside the tool
  (`/home/chaschel/Documents/go/miniapp-studio/server/gateway_callback.go:22`).
- Deploy path: `deployProvision`
  (`/home/chaschel/Documents/go/miniapp-studio/tools/deploy.go:50`) with
  idempotent attach, unconfigured-refusal, StuckThreshold 10m retry,
  sprite-existence check; release protocol on sprite is WriteFile +
  fixed-arg Exec, no shell, charset-validated paths
  (`/home/chaschel/Documents/go/miniapp-studio/deploy/sprite.go:16`).
- Deployment status machine
  (`/home/chaschel/Documents/go/miniapp-studio/apps/lifecycle.go:54`
  `DeploymentStatus`): provisioning/ready(+stopped/failed/deleted) with slug
  DNS-label validation + reserved list.
- Gateway side: §8 signed envelope
  (`/home/chaschel/Documents/go/miniapp-studio/gateway/protocol.go:39`),
  commands assign/continue/cancel/status/fetch_artifact/outbox_inspect/outbox_requeue
  (`/home/chaschel/Documents/go/miniapp-studio/gateway/server.go:22-27`),
  `AgentAdapter`
  (`/home/chaschel/Documents/go/miniapp-studio/gateway/adapter.go:15`),
  different-uid non-restarting supervisor
  (`/home/chaschel/Documents/go/miniapp-studio/gateway/supervisor.go:50`),
  durable JSON-file outbox
  (`/home/chaschel/Documents/go/miniapp-studio/gateway/outbox.go:41`).
- The only failure-cleanup in any sprite path is the smoke test's
  defer-delete leak guard with manual-cleanup warning
  (`/home/chaschel/Documents/go/miniapp-studio/cmd/studio/devsmoke.go:111`
  `smokeRun`).

## 4) Gap analysis toward a robust built-in sprite agent lifecycle

Gaps G1–G7 are the critic's line-verified structural findings (each blocks
the "robust built-in sprite agent lifecycle" proposal as written); G8–G16
are production-hardening gaps from the robustness pass. Strengths worth
preserving are listed after.

- G1 — Controller unwired in prod. `NewLifecycle` is constructed only in
  tests (`fly/lifecycle_contract_test.go:52`,
  `fly/lifecycle_parity_test.go:209`, `fly/lifecycle_provider_test.go:102`);
  no production caller was found. "Plugs in at Controller / drive via
  ingest+sender" is a proposal, not an existing path. The earlier unresolved
  suspicion ("controller may be tested-but-unwired") is now confirmed.
- G2 — Durable receipts disconnected. `SaveLifecycleReceipt`
  (`store/lifecycle_receipts.go:42`) and `LatestLifecyclePosition` (`:91`)
  are called only from `store/lifecycle_receipts_test.go:35`. The controller
  records only via in-memory `MemoryRecorder` (`fly/lifecycle.go:175-198`)
  and `Reconcile` (`:379-394`) reads only `provider.Describe`. The
  "mapping lives at the call site" comment (`:13-16`) has no non-test call
  site.
- G3 — Replay guard is in-memory only. `replayed` map (`fly/lifecycle.go:239`)
  + replay check (`:340`); `:18-21` states restart drops state and durable
  position is out-of-contract B2-01B scope. Cross-restart exactly-once via
  the receipts table is unwired, so a Studio restart can double-apply a
  transition whose receipt was never persisted.
- G4 — New agent states break closed vocabularies. States are fixed at
  `fly/lifecycle.go:45-50` and CHECK-constrained in migration
  `store/migrations/000025_sprite_lifecycle.up.sql:14-17`. Adding
  `starting/attached/detached/degraded` needs a new migration plus a
  contract change — not a Controller-only add. Note the `degraded` source is
  also unspecified (see U4).
- G5 — ingest+sender never drive Lifecycle. `tools/ingest.go:17-30` handles
  `agent.*` build events via `requireBuild/transitionBuild`
  (`tools/build.go:100-139`) with zero `Lifecycle/SetPower/Attach`
  references in `tools/ingest.go` or `server/sender.go`. Ingest is
  build-scoped (per `build_id`); Lifecycle is sprite-scoped (per builder
  sprite); the mapping between them does not exist.
- G6 — Auth gating overstated. `DecisionAuthorizer`
  (`fly/lifecycle.go:120-122`) owns the decision shape only; revocation
  lives at the server boundary (B2-08). "Gate every transition through the
  existing auth machinery" overstates readiness: per-transition
  authorization+revocation inside the lifecycle path is not built.
- G7 — `builderSpriteName` is weak and unreachable. 8-hex-char (32-bit)
  SHA256 truncation per scope (`tools/build_provision.go:63-66`, contradicting
  the "collision-resistant" comment at `:32-38`), empty-appID collapse to
  `"default"` (`:60-62`), and unexported inside `tools/` so `fly/` cannot
  reuse it without new plumbing. It cannot serve as the stable identity key
  as proposed.
- G8 — No retry/backoff anywhere in Studio sprite paths. `asNotFound`
  (`fly/sprites.go:14`) carefully distinguishes not-found from transient —
  but its only consumer is `Describe`
  (`fly/lifecycle_adapter.go:46`). The SDK surfaces everything a retry policy
  needs (`APIError` + `GetRetryAfterSeconds`
  (`/home/chaschel/Documents/go/sprites-go/errors.go:104`), rate-limit
  predicates `:90-100`, request IDs) and Studio never consumes any of it
  (verified by grep).
- G9 — No per-operation time budgets. `Exec` uses the caller's ctx with no
  own timeout (`fly/sprites.go:190`); streaming SDK calls use Timeout:0 with
  cancellation via ctx only
  (`/home/chaschel/Documents/go/sprites-go/checkpoint.go:55`,
  `/home/chaschel/Documents/go/sprites-go/services.go:162`), so a hung
  stream with a live ctx blocks forever. No `WithTimeout/WithDeadline`
  exists in any Studio sprite path; only the SDK default 30s HTTP timeout
  (`/home/chaschel/Documents/go/sprites-go/client.go:57`) and the
  hand-rolled connector client's 30s (`fly/connectors.go:34`) bound anything.
- G10 — `WriteFile` discards cancellation (`_ = ctx`,
  `fly/sprites.go:225`) and calls the non-ctx `MkdirAll+WriteFile` although
  the SDK offers `WriteFileContext`
  (`/home/chaschel/Documents/go/sprites-go/filesystem.go:339`). File
  transfer is uncancellable.
- G11 — Checkpoint ID misattribution race. `CreateCheckpoint`
  (`fly/sprites.go:252`) drains the stream then picks newest-by-CreateTime
  from `ListCheckpoints`; concurrent creators against one sprite can claim
  each other's checkpoint. Documented as caller-serialized, but no
  server-side ID capture exists as a backstop.
- G12 — No orphan reaper / destroy-on-failed-provision. The adapter and
  `Lifecycle` never clean up after a failed provision; the only failure
  cleanup in the repo is the smoke test's defer-delete
  (`cmd/studio/devsmoke.go:111`).
- G13 — Zero observability in sprite paths. The only per-transition record is
  in-memory `LifecycleReceipt` (`fly/lifecycle.go:159`); there is no `slog`
  in `fly/`/`deploy` sprite paths and no request-ID propagation, although
  the SDK carries RequestID on `APIError:66` and the checkpoint streams.
  Dropped on the floor.
- G14 — Power verbs unsupported by construction. `SetPower`
  (`fly/lifecycle_adapter.go:61`) always refuses: the SDK has no power
  primitive (pause/wake automatic). Sleep is observed via `Describe`, never
  commanded; wake is any request. Any lifecycle design must treat
  sleep/wake as observations, not commands — the contract's symmetric
  wake/sleep transitions overstate control.
- G15 — Attach emulated via in-sprite curl. `Attach`
  (`fly/lifecycle_adapter.go:97`) holds a session through the Tasks API over
  `/.sprite/api.sock` with `-f` fail-loud and a 30m expiry backstop; renewal
  is deferred to B2-05. Live SetPower-refusal / Tasks-hold behavior against
  real sprites was never probed (read-only review, no live backend).
- G16 — Test gaps at the adapter boundary. Adapter unit tests cover only pure
  helpers (`fly/sprites_test.go:11`); Exec/capped-error paths beyond
  `capped_test.go`, service/checkpoint/policy happy paths, failure
  injection, and cancellation are untested without a live backend. Backend
  tests (`deploy/sprite_test.go:19`) cover validation/allowlist/refusal but
  no failure-injection or cancellation.

Strengths to preserve (do not regress while closing gaps):

- Typed Exec discipline: `CommandContext` propagates ctx
  (`fly/sprites.go:190`); hello-parity `ExitError` handling.
- Anti-OOM capture: 1MiB `cappedWriter` with sticky failure
  (`fly/sprites.go:64`); lifecycle errors bounded to 1000 runes
  (`fly/lifecycle_adapter.go:127`).
- Stream hygiene: every stream verb drains to terminal outcome and closes
  (`fly/sprites.go:159` `CreateService` shown; same pattern for
  checkpoints); no stream leak.
- Concurrency safety: single controller mutex (`fly/lifecycle.go:233`),
  mutex-guarded fakes/recorders, 8-goroutine exactly-once proof
  (`fly/lifecycle_contract_test.go:240`).
- Secret hygiene: 0600-only token files (`cmd/studio/appdeploy.go:119`
  `loadStrictToken`), secrets via files never flags/logs, token passed to
  the SDK and never written (`fly/sprites.go:95`); errors name
  stream/resource, never content (`fly/sprites.go:56`,
  `OutputTooLargeError`); `NotFoundError`/`APIError` carry no bodies.
- Not-found vs transient discipline (`fly/sprites.go:14`) — extend its
  consumption (G8) rather than replacing it.
- Contract parity suite (fake AND live-adapter, §3b) — extend to each new
  verb rather than forking suites.

## 5) Prioritized recommendations

Ordered by load-bearing first: P0 items unblock a correct lifecycle; P1
items make it production-safe; P2 items harden operations. Each names the
gap it closes and the files it touches.

### P0 — Wire the controller with durable exactly-once (G1, G2, G3, G5)

- R1. Construct `NewLifecycle` in exactly one production site (server
  wiring next to `server/server.go:190`, not per-request) backed by the
  real `AdapterLifecycleProvider`
  (`fly/lifecycle_adapter.go:33-46`) and a receipts-backed recorder
  implementing the `MemoryRecorder` interface
  (`fly/lifecycle.go:175-198`) over `SaveLifecycleReceipt` /
  `LatestLifecyclePosition` (`store/lifecycle_receipts.go:42-91`). Keep
  the single-mutex discipline (`fly/lifecycle.go:233`).
- R2. Define the build→sprite key mapping before driving anything:
  `tools/ingest.go:17-30` events arrive per `build_id` while the
  controller is per builder sprite. Specify (and test) how
  `requireBuild/transitionBuild` (`tools/build.go:100-139`) resolves to a
  sprite identity + idempotency key; only then add the
  `Lifecycle/SetPower/Attach` call sites to `tools/ingest.go` /
  `server/sender.go` (today zero references). `gateway_turn` is the
  acknowledged position to persist via `LatestLifecyclePosition`.
- R3. Make restart safe: on boot, `Reconcile`
  (`fly/lifecycle.go:379-394`) must consult durable receipts in addition
  to `provider.Describe`, so a transition persisted pre-crash is not
  re-applied post-restart. Extend the `ConcurrentSameKey` proof
  (`fly/lifecycle_contract_test.go:240`) with a restart-replay case.

### P0 — Time budgets and cancellation (G9, G10)

- R4. Give every sprite operation an explicit deadline (hello uses 30s:
  `plans/test/hello-sprites/main.go:37-61`): wrap adapter verbs with
  `WithTimeout` at the call site; never rely on the SDK default 30s HTTP
  timeout (`/home/chaschel/Documents/go/sprites-go/client.go:57`) or
  Timeout-0 streams (`checkpoint.go:55`, `services.go:162`).
- R5. Switch `WriteFile` (`fly/sprites.go:221-225`) to the Context
  variants (`WriteFileContext`, `MkdirAll` ctx form;
  `/home/chaschel/Documents/go/sprites-go/filesystem.go:339-381`) and
  delete the `_ = ctx`. Add a cancellation test (G16 covers the gap).

### P1 — Retry, cleanup, identity, vocabulary (G8, G12, G7, G4, G6)

- R6. Consume the not-found/transient distinction: build one retry helper
  over `asNotFound` (`fly/sprites.go:14`) + `APIError` predicates and
  `GetRetryAfterSeconds`
  (`/home/chaschel/Documents/go/sprites-go/errors.go:90-106`), honoring
  `Retry-After` on 429/creation-rate-limit (`:95`) and concurrent-limit
  (`:100`); propagate `RequestID` (`:66`) into errors/logs (feeds R10).
- R7. Add destroy-on-failed-provision in the adapter (generalize the
  smoke-test defer-delete, `cmd/studio/devsmoke.go:111`) plus a periodic
  orphan reaper for sprites with no live owner record.
- R8. Fix the identity key: replace the 8-hex truncation
  (`tools/build_provision.go:63-66`) with a wider (≥128-bit) digest,
  namespace the empty-appID case explicitly instead of collapsing to
  `"default"` (`:60-62`), and export the function (or move it to `fly/`)
  so the controller and provision paths share one implementation. Update
  the "collision-resistant" comment (`:32-38`) to state the actual bits.
- R9. Add agent-process states via a new migration (000026+) widening the
  CHECK in `000025_sprite_lifecycle.up.sql:14-17`, together with the
  contract change in `fly/lifecycle.go:45-50`. Treat power states
  (`asleep/awake`) as observations (G14): keep `SetPower` refusing
  (`fly/lifecycle_adapter.go:61`) and model wake/sleep as
  `Describe`-driven transitions, not commands. Decide the `degraded`
  source (U4) before adding it to the vocabulary.
- R10. Close the auth gap (G6): define per-transition authorization +
  revocation inside the lifecycle path — `DecisionAuthorizer`
  (`fly/lifecycle.go:120-122`) shape plus a revocation check that does
  not depend solely on the B2-08 server boundary — and gate R1's new call
  sites through it.

### P2 — Operability and residual races (G13, G11, G15, G16, G14)

- R11. Add `slog` logging to `fly/` + `deploy` sprite paths with sprite
  name, transition, idempotency key, latency, and SDK `RequestID`;
  persist receipts (R1) as the queryable history.
- R12. Capture checkpoint IDs server-side at creation instead of
  newest-by-CreateTime (`fly/sprites.go:252`), or hold a per-sprite
  creation mutex in the adapter as the backstop.
- R13. Implement Attach-hold renewal before the 30m expiry (B2-05 scope,
  `fly/lifecycle_adapter.go:97`) and probe SetPower-refusal + Tasks-hold
  against real sprites (U3) before relying on emulated sessions.
- R14. Extend the parity suite (`fly/lifecycle_parity_test.go:198`) to
  each newly wired verb; add failure-injection (429/409/500/410,
  truncated streams) and cancellation tests for Exec/service/checkpoint/
  policy paths (G16). Mirror hello's 409-tolerant ensure-create
  (`plans/test/hello-sprites/main.go:89-110`) in the provision path where
  races are possible (`tools/deploy.go:50` already has idempotent
  attach — reuse its pattern).

## 6) Unresolved items

- U1. Dynamic/indirect Lifecycle wiring beyond textual
  `NewLifecycle`/`SaveLifecycleReceipt` search (interface indirection,
  reflection, build-tagged files) was not excluded. The "unwired"
  verdict rests on textual search plus the absence of prod construction
  sites found by two independent passes — strong but not exhaustive.
- U2. Live SetPower-refusal / Tasks-hold Attach behavior against real
  sprites was not probed (read-only review, no live backend). G14/G15
  describe the code path; its live behavior is unverified.
- U3. Whether the gateway degraded flag at `gateway/server.go:641` is the
  intended source for the proposed `degraded` agent state — no mapping is
  specified or wired. Blocks R9's `degraded` state.
- U4. Subsystem-owner one-liners were initially unverified, but the
  dedicated line-verification pass (prior result 6) has since confirmed
  each with file:line evidence — see the owner list at the top of this
  report. Retained here as a carried item; effectively resolved.
- U5. Discovery-method note (workflow artifact, not a repo finding): the
  compact evidence envelope reported `complete:false/evidence:[]` for
  prior results 1, 2, 4 while their detailed handoffs report
  `complete:true` with extensive evidence — the compact form drops
  evidence bodies. This report was built from the full handoff reads, so
  no content was lost; listed only to explain any envelope-vs-body
  mismatch a reader may notice.

## Appendix: key file index

- Bar: `plans/test/hello-sprites/main.go:1-120` (hello test).
- Contract: `fly/lifecycle.go:10-50` (vocab), `:120-122` (authorizer),
  `:159-198` (receipts/recorder), `:226-340` (controller+replay),
  `:379-394` (reconcile); `fly/lifecycle_adapter.go:17-127` (provider).
- Adapter: `fly/sprites.go:14-324` (all verbs); `fly/interfaces.go:11-25`
  (surface); `fly/connectors.go:17-34` (hand-rolled REST).
- Durable: `store/lifecycle_receipts.go:13-91`;
  `store/migrations/000025_sprite_lifecycle.up.sql:14-17` (CHECK).
- Drivers (proposed, unwired): `tools/ingest.go:17-30,137`;
  `server/sender.go:1-19`; `server/gateway_callback.go:22`;
  `tools/build.go:19-139`; `tools/build_provision.go:32-66`.
- Tests: `fly/lifecycle_contract_test.go:52,240`;
  `fly/lifecycle_parity_test.go:198-209`;
  `fly/lifecycle_provider_test.go:102`; `fly/sprites_test.go:11-28`;
  `store/lifecycle_receipts_test.go:35`; `deploy/sprite_test.go:19`;
  `cmd/studio/devsmoke.go:111`.
- Wiring: `server/server.go:40-190`; `cmd/studio/appops.go:46`;
  `cmd/studio/appdeploy.go:119`; `cmd/studio/main.go:31`;
  `cmd/gateway/main.go:44`; `cmd/hostexec/main.go:30`.
- SDK: `/home/chaschel/Documents/go/sprites-go/client.go:64-406`;
  `management.go:15-427`; `exec.go:15-748`; `websocket.go:25-846`;
  `filesystem.go:19-540`; `filesystem_control.go:33-698`;
  `services.go:23-437`; `checkpoint.go:31-366`; `proxy.go:50-617`;
  `policy.go:13-84`; `session.go:18-169`; `control_pool.go:17-374`;
  `version.go:17-86`; `errors.go:21-228`;
  `connection_error.go:12-65`; `types.go:7-192`.
