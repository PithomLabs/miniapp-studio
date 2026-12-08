# Prompt 80 — Contract map (Phase 0 deliverable)

Date: 2026-12-07. All facts verified read-only against the Studio repo.
New code lives only in `github.com/PithomLabs/miniapp-studio-ui` (D8);
no Studio route, migration, or handler changes in this slice.

## Host route and serving model

- Studio `server/routes.go` is headless (healthz/readyz, HMAC/signed
  machine endpoints, localhost-only approval ceremony). It gains no
  console routes in this slice.
- The UI module serves the workspace page itself over `html/template`
  (stdlib only), reading Studio Postgres through its own app-role pool.
- System-status label source: pool ping + schema-version parity check
  (same rule as `handleReadyz`/F12), computed by the UI module.

## Authentication and authorization (D6 resolved)

- Browser presents the operator session cookie. UI validates via
  `SELECT ... FROM studio.session_lookup($1)` (000002, executable by
  `studio_app`); tenant/binding come from the DB, never the browser.
- Per-request tenant scoping via `app.tenant_id` + forced RLS, mirroring
  `store.InTenantTx`. Project IDs from the URL are re-checked against
  `studio.projects` under the session tenant.
- No login page in v1: F1 (operator session issuance) stays open
  (AGENTS_GUIDELINES.md:95); no `/login` handler exists in `server/`;
  sessions are minted owner-side (`cmd/studio/provision.go`,
  `store/provision.go`). Unauthenticated requests get an explicit 401
  naming owner provisioning — never a minted session, never a bypass.
- Ruling R3: the UI never completes approvals. "Needs you" approval
  items link to the Studio ceremony URL
  (`GET /v1/approvals/{tenant}/{id}`, localhost-only, WebAuthn or
  documented fallback). Presence proof stays where it lives today.

## Projects (switcher source)

- `studio.projects(tenant_id, id, name, workspace, profile)` (000055),
  tenant-scoped, forced RLS. `profile ∈ local |
  production-connected | hosted-later`.

## B0–B5 canonical definitions and strip authority

- Canonical: `plans/miniapp-studio-ultimate-roadmap-v2.1.md` §7 —
  B0 Task/conversation, B1 Local loop, B2 Builder Sprite, B3 Preview,
  B4 Logs/troubleshooting, B5 Staging/production. Maturity labels:
  Functional / Partial / Planned / Not connected / Blocked.
- Baseline (historical, 2026-11-27): B0 + B1 accepted/functional;
  B2 UI partial, live proof pending; B3 UI partial, backend planned;
  B4 + B5 planned. Must not be promoted without fresh evidence.
- Ruling R2: no single live gate record exists per milestone, and
  inferring completion from nearby activity is banned. The v1 strip
  therefore renders the versioned baseline snapshot labeled with its
  date and doc ref, plus live evidence links per milestone below.
  Promoting any label needs fresh handler/test/live review.
- Evidence sources per milestone: B0 conversations/messages (000011),
  intents/plans (000055), approval_requests (000058), prompt_bundles
  (000046); B1 validation_runs (000061), snapshots (000060),
  checkpoints (000024); B2 sprite_lifecycle (000025), bridge_lifecycle
  (000043), broker (000028); B3 deployments (000002) + Fly preview
  records (exact table TBD in Phase 1 — no preview table found in
  migration names); B4 audit events (`app.audit_events`, audit_chain
  000062); B5 promotions (000063), deployments (000002).

## Bucket read sources and exact status vocabs

Needs you (exact human-action states only):
- `approval_requests` state `pending` + `expires_at` in future;
  decided rows (`approved|denied|expired` + `decided_at`) are Done.
- `prompt_bundles` status `clarify`; build questions
  `open|waiting_user` (000012) — confirm mapping in Phase 1.

Running quietly (mechanical states; health never inferred from text):
- build turns `assigned|running|waiting_user|succeeded|failed|
  cancelled`; questions `open|waiting_user|answered|expired|closed`
  (000012); artifact pipeline `queued|running|passed|failed|blocked`
  (000021); validation_runs `queued|running|passed|failed` (000061);
  bridge `provisioning|ready|suspended|retired` (000043);
  promotions `in-progress|done|failed` (000063); intents
  `submitted|approved|superseded`, plans
  `draft|proposed|approved|superseded` (000055).
- `studio.runs.status` and `deployments.status` are free text (no
  CHECK): pin exact vocab from writers in Phase 1 before displaying.

Done today (UTC calendar day, explicit label; distinct
occurred/updated/completed timestamps preserved):
- Decided approval_requests, completed runs, finished promotions and
  validation runs, audit-chain completions. Deferred/canceled/failed
  keep their real state and never render as successes.

## Instruction intake (composer)

- No browser-submit path exists: intake is Box/Slack poll-driven
  (`intake/` package; Box gateway-only, folder-scoped; Slack via
  signed webhook). No prompt-submission endpoint or API.
- Ruling R4: composer ships disabled with an explicit unavailable
  state in v1, recorded as backend dependency (per D7's second horn).
  P3.2 wiring is NOT APPLICABLE absent a real intake contract.

## Timezone, flags, verification (§12 items 5–6)

- No configured timezone source exists; server code pins UTC
  explicitly (`server/projectstate.go`, `store/promotion.go`).
  "Done today" = UTC calendar day, labeled as such.
- No feature-flag mechanism exists. The new module ships unflagged
  (additive, no Studio behavior change).
- Verification commands: `gofmt -l .`, `go vet ./...`,
  `go build ./...`, `go test -race ./...` inside
  `miniapp-studio-ui`; Studio gates untouched (zero Studio diff).

## Backend dependencies (gaps, not assumptions)

1. Browser-facing instruction intake contract (composer stays
   disabled until one exists).
2. Per-milestone live gate records (strip uses labeled baseline
   snapshot until they exist).
3. B3 preview-table identity (name the Fly preview record in Phase 1
   or mark B3 evidence unavailable).
4. `runs`/`deployments` status vocab (pin from writers in Phase 1).
