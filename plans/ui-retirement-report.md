# UI Retirement Report — prompt62 (headless/API-first freeze)

## A. Baseline and scope

- Branch `main` @ `7136424`; working tree held unrelated in-flight work
  throughout (K2, W0/W1/W2/K3 areas, peer edits); this change touches
  only the files listed in §B plus the report itself.
- Baseline `go test -p 1 ./...`: green except pre-existing
  `TestNoProdDbenvImport` (`cmd/studio/configcred.go` imports dbenv;
  unrelated, unchanged by this work).
- The retired UI was server-rendered Go (`server/templates/**`,
  30 HTML files), one `static/focus/console.js`, a `go:embed` bundle
  (`server/routes.go:14`), ~40 page/form/console routes, browser
  session login, Origin/CSRF checks, an SSE stream, and browser-driven
  Python E2E. No SPA framework, package.json, Docker/Compose, fly.toml,
  or frontend CI job exists, so hygiene scope was Go + docs + task
  descriptions only.

### Classification (prompt62 §2)

- **A — removed outright:** `server/templates/`, `server/static/`,
  the embed directive, page/form/console/static/login/logout/whoami
  routes and handlers, `middleware.go`, `login.go`, `csrf.go`,
  `redirect.go`, `sse.go`, `focus_pages.go`, `helpers.go`,
  `handlers_{activity,apps,connectors,console,conversation,deploy,
  incidents,previews,release}.go`, `artifact_decide.go`,
  `artifact_testrun.go`, `build_attempt.go`, `build_checkpoint.go`,
  `console_stop.go`, `deploy.go`, `gitworktree.go`, 17 UI test files,
  `e2e/boundary_b/{run.py,phases/,lib/,stub/,scripts/,README.md}`,
  `e2e/phase_d/` (rehearse.py + genfixture, used only by it).
- **B — mixed, split by evidence:** `routes.go` (kept 5 routes +
  catch-all), `errors.go` (JSON-only), `invoke.go` (kept
  `RunTool`/`invokeToolTenant`/`newOpKey`, used by operator CLI and
  gateway callback; dropped session `invokeTool`/`opKey`),
  `server.go` (dropped `sessions` field, `Sessions()`, SSE/deploy
  mutex state), `server_test.go` (kept harness + health tests),
  `sender_fetch_test.go` (received shared `buildCoherentBundle`
  fixture from a retired file).
- **C — preserved:** `invokeToolTenant`/`RunTool`, gateway callback,
  intake fetch, Slack events, health/readiness, `store/` (incl.
  `sessions.go`, still used by invite-accept), `tools/`, `broker/`,
  approvals, config validation, `e2e/boundary_b/provision_test.go`
  (backend provisioner, guard-allowlisted path).
- **D — docs:** updated `README.md`, `SKILLS.md` (§11 → headless),
  `docs/dev-serve.md`, `docs/taskfile.md`, `docs/dev-contract.md`,
  `Taskfile.dev.yml` descriptions, `devserve.go` next-steps output,
  `server/doc.go`. Historical records (`plans/plan_ui.html`,
  evidence files, dated plans) and external-dashboard references
  (Neon/provider/OpenCode) intentionally untouched.

## B. Endpoints removed, changed, and kept

Removed (all now JSON 404 via catch-all; each had zero non-UI
callers by repo-wide grep): `GET /`, `/login`, `/api/whoami`,
`/apps*`, `/connectors*`, `/console`, `/conversations*` (incl.
`/events` SSE), `/activity`, `/previews`, `/incidents`, `/release`,
`/static/focus/console.js`; `POST /login`, `/logout`, all
`/apps/*`, `/connectors/custom/*`, `/console/*`,
`/conversations*`, `/questions/*/answer`.
Notable evidence: question-answer form action lived only in
`scene_conversation.html`; console/deploy/opkey symbols had no
callers outside `server/`; SSE referenced only by a historical doc.
Kept: `/healthz`, `/readyz` (unchanged JSON),
`POST /gw/v1/callback` (HMAC envelope → tenant),
`POST /v1/intake/fetch` (single-use ref → tenant),
`POST /v1/slack/events` (HMAC + actor bindings → tenant),
`/` catch-all (now JSON 404). Changed: error rendering is JSON-only.

## C. Auth, session, tenancy, and authorization decisions

- Browser session login retired: `login.go`, `middleware.go`
  (`requireSession`/`deny`/`TenantOf`/cookie), `csrf.go`,
  `redirect.go` (safe-redirect helper), `Sessions()` accessor, and
  the server `sessions` field are gone. Session/token flows were
  proven browser-only: `store` session `Lookup`/`Create` production
  callers were middleware+login exclusively.
- `store/sessions.go` deliberately KEPT: `invite/invite.go` issues
  operator session tokens through it (`dev invite-accept`, CLI
  operator onboarding, not browser UI).
- Tenancy without sessions: every kept route derives tenant
  server-side without cookies — gateway via signed envelope
  workspace, Slack via actor bindings, intake via signed fetch ref.
  `TenantOf` is gone with its only consumers; `invokeToolTenant`/
  `RunTool` (explicit server-side tenant) remain for operator paths.
- `config.go` operator-file validation (incl. `login_token_sha256`)
  and `provision.go` token issuance intentionally untouched: the
  operators file still carries `FrameworkCredential` consumed by
  `RunTool`, and provision/devserve/gateway CLIs plus their tests
  depend on the format. The login-token half is vestigial for
  interactive login; recorded here, not repurposed.
- No bearer/API-token auth existed in `server/`; none was added.
  Authorization, tenancy, and RLS paths are byte-identical except
  deletions; no caller-supplied identity was introduced.

## D. Validation evidence

Executed and passing: `gofmt -l` (empty), `go vet ./...`,
`go build ./...`, new `server/headless_test.go`
(`TestRetiredRoutesGone` 19 routes → 404 JSON, DB-free PASS;
`TestNoFrontendAssetsInSource` source guard PASS;
`TestKeptRoutesLive` SKIP offline), full `go test -p 1 ./...`
(green except the pre-existing baseline failure, byte-identical
outcome), release-binary string scan (`go build -o /tmp/...` +
`strings`: zero Studio UI markers — the single `text/html` hit is
Go stdlib net/http), offline boot check (`serve` fails only on
missing env config, never on assets).
Skipped with reason: DB-backed server tests (no `TEST_DATABASE_URL`
in sandbox; same skip as baseline; covered by CI/owner runs).
Not run: live browser verification (nothing to open by design);
container-image exclusion (N/A — no image build in repo).

## E. Recovery

No commits, no history rewrite (`git log` head still `7136424`).
Spot-checked recovery (commands run, outputs verified):
`git show HEAD:server/handlers_console.go` (package header intact),
`git show HEAD:server/templates/focus/scene_apps.html`
(`{{define "scene"}}` intact). Every deleted path recovers
identically via `git show HEAD:<path>`.

## F. Residual risks and follow-ups

1. `store/sessions.go` + `login_token_sha256` config/provisioning
   remain for the invite flow; a future cleanup may narrow them
   once operator onboarding no longer mints session tokens.
2. Historical docs/plans still describe the Focus Console as direction
   (`docs/architecture/*`, demo plans, evidence files) — left as
   records deliberately; do not treat as live direction (SKILLS.md
   §11 is now the standing rule).
3. `e2e/boundary_b/provision_test.go` kept as backend provisioning
   infra; its docstring references retired live passes — accurate in
   substance (provisioning still works), wording ages.
4. Unrelated in-flight work shares the tree (K2 files, W-series
   plans/logs, `store/migrate_diag_test.go` peer edit); this change
   does not touch those areas — verify at merge time as usual.
