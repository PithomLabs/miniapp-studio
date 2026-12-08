# Implementation plan: prompt62 — retire first-party UI, freeze headless/API-first

Source task: [prompt62.md](prompt62.md). Design-only planning artifact; no
code changes made. Execution starts only on explicit instruction.

## Goal

Retire the first-party Studio UI (server-rendered Go templates, Focus
shell, console JS, page/form/console routes, browser session login) from
the active codebase as an ordinary deletion change, preserving backend
APIs, authorization, tenancy, Box/Slack/agent integrations, and Git
history recoverability; deliver `plans/ui-retirement-report.md`.

## Success Criteria

- `server/templates/**`, `server/static/**`, the `go:embed` UI bundle,
  UI-only handlers/routes/tests, and browser-session login are gone
  from the tree; `git log` still contains them (no history rewrite).
- Server builds, starts, and serves health/readiness, gateway callback,
  intake fetch, and Slack events with zero frontend assets.
- No remaining route, handler, test, Taskfile target, CI step, doc, or
  env var requires a browser, cookie session, or dashboard action for
  authoritative behavior.
- Every removed API-adjacent endpoint has recorded evidence of no
  independent consumer; every preserved backend behavior has passing
  tests.
- Completion report `plans/ui-retirement-report.md` exists with §9
  sections A–F.

## Approach

Evidence-driven strangling, not a rewrite. The UI is a thin skin:
handlers in `server/handlers_*.go` render via `renderFocus(Page)` shell
(`server/handlers_console.go`, `server/focus_pages.go`) over
`server/templates/**` + one `static/focus/console.js`, calling backend
logic through `invokeTool` tool dispatch. So: classify each route/
handler by what it *does* (presents HTML vs performs an operation vs
both), retire presentation everywhere, and preserve every operation
with an independent consumer behind its existing backend path. Session/
cookie auth retires with the browser unless implementation evidence
shows a machine/integration consumer (none found in discovery —
`server/` has no bearer/API-token auth; HMAC and secret-file paths
stay). No replacement UI, dashboard, or CLI business workflow.

## Steps

1. **Baseline inventory (read-only, record in report §A).**
   Record branch/HEAD (planning baseline: `main` @ `7136424`, 32 entries;
   re-snapshot at start — tree holds unrelated work),
   `git status`, `go test ./...` baseline outcome. Enumerate the UI
   surface: `server/templates/**/*.html`, `server/static/**`, the
   `go:embed` line (`server/routes.go:14`), all 40+ page/form/console/
   static/login routes, `login.go`, `middleware.go` session helpers,
   `csrf.go`, `sse.go`, `errors.go` HTML branch, `console.js`, UI
   tests (`screens_test`, `focus_pages_test`, `conversation_ui_test`,
   `handlers_console_test`, `authpaths_test`, `console_*_test`), and
   doc hits (`dashboard|web console|studio console` under
   `README.md`, `docs/`, `SKILLS.md`). Classify each A/B/C/D per
   prompt62 §2 (A: templates/static/embed/UI-only handlers+tests;
   B: mixed handlers incl. deploy/app/connector/conversation POST
   actions, login/session, SSE, error pages; C: `invokeTool`,
   machine API routes, `store/`, `tools/`, `broker/`, approvals,
   health/readiness; D: docs + `plans/plan_ui.html`, a historical
   artifact that stays untouched).
2. **Retire leaf assets.** Delete `server/templates/`,
   `server/static/`; remove the `go:embed` directive and
   `handleFocusJS` + `/static` route. Confirm nothing else
   references the embed (`templateFiles`).
3. **Retire page/form/console routes and UI-only handlers.**
   Per route, grep callers/consumers first: remove GET page handlers
   and form POST handlers with no independent consumer; where a POST
   performs a backend operation (deploy provision/retire, app
   create/spec save, connector create/test, message send, question
   answer, console actions), preserve the operation behind its
   existing backend path and retire only the presentation + route.
   Delete `/`, `/apps*`, `/connectors*`, `/activity`, `/previews`,
   `/incidents`, `/release`, `/console*`, conversation HTML views.
   Keep: `/healthz`, `/readyz`, `POST /gw/v1/callback`,
   `POST /v1/intake/fetch`, `POST /v1/slack/events`. `/api/whoami`
   follows the session decision below.
4. **Session, CSRF, login, SSE, errors.** Decide each by consumer
   evidence: retire browser login/logout/session middleware and
   Origin/CSRF checks if no machine consumer exists; retire or
   narrow SSE to integration use; reduce `errors.go` to typed JSON
   errors (drop the HTML branch) once no HTML caller remains. Never
   weaken server-side auth, tenancy, or RLS; never trust
   caller-supplied identity.
5. **Taskfiles, CI, env, docs.** No SPA toolchain, Docker/Compose,
   fly.toml, or frontend CI job exists (verified in discovery), so:
   drop any UI Taskfile targets/commands found, remove UI-only env
   vars/secrets, update `README.md`/`docs/**`/`SKILLS.md` dashboard
   references to Box/Slack/GitHub/API/Taskfile/harness paths without
   implying Box/Slack replace backend authorization. Leave
   `plans/plan_ui.html` and historical records alone.
6. **Tests + evidence.** Update/retire UI tests; add §7 proofs
   (start-without-assets, health/readiness independence, route
   inventory guard, auth/tenancy/RLS enforcement, no-static-serving,
   no-bundle-locate-on-startup, Box/Slack/agent independence, image
   excludes UI assets, Go/DB behavior intact). Record exact commands
   and outcomes (executed/passed|failed, skipped-with-reason,
   not-run); never claim live verification from mocks.
7. **Report + hygiene.** Write `plans/ui-retirement-report.md`
   (§9 A–F); prove history intact via read-only
   `git show <base>:<retired-path>` spot checks; final `git status`
   review confirming only classified files changed and no unrelated
   work (K2/W0/W1/W2/K3 areas) touched.

## Validation Plan

- `gofmt -l .` empty; `go vet ./...`; `go build ./...`; `go test -p 1 ./...`
  (repo serial-test convention); existing Taskfile gates; CI-equivalent
  `go test` run.
- New §7 tests listed in step 6, each mapped to its prompt62 item.
- `git status`/`git diff --stat` reviewed file-by-file against the
  §2 classification; `git log --oneline -3` unchanged (no commits by
  implementer); recovery spot-checks via `git show`.
- Highest-risk validation: the per-endpoint consumer-evidence step —
  a wrongly removed operation breaks headless flows silently, so each
  removal needs a named grep + caller list in the report.

## Risks / Open Questions

- Mixed page handlers may hide backend-only consumers (forms posting
  to deploy/connector/conversation actions). Mitigation: mandatory
  caller evidence per removal; preserve-then-retire ordering.
- Concurrent unrelated work shares the tree; mitigation: re-snapshot
  baseline at execution start, touch only classified paths.
- Session removal must not strand machine authentication; mitigation:
  inventory auth mechanisms first (HMAC + secret-file paths known
  good), retire browser login last.
- Open questions: None. All scoping decisions resolve via the
  prompt's own evidence rules (remove only with proof of no
  independent consumer); defaults above (retire login/session,
  `/` → notFound, no replacement surface) apply unless
  implementation evidence contradicts them.
