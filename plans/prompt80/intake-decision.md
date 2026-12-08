# Prompt 80 — Intake decision (Phase D spike deliverable)

Date: 2026-12-08. Read-only spike per approved plan §Phase D.
Decision: new Studio machine endpoint reusing SubmitIntent;
UI relays the operator's bearer token (P4). P5 APPROVAL REQUIRED
before touching Studio files — see `intake-endpoint-proposal.patch`.

## Landscape (all verified read-only)

- Intake today is poll-driven: Box via gateway-only folder-scoped
  access (`intake/box.go`, frozen boundary in `intake/doc.go`);
  Slack via signed webhook (`POST /v1/slack/events`). No
  browser-submit path exists (contract-map R4 stands).
- `studio.prompt_bundles` (000046) is TENANT-level, no project:
  candidate→frozen→clarify→superseded. A project-scoped
  instruction cannot target a bundle without losing scope.
- `server/routes.go` is headless by test (`headless_test.go`):
  machine endpoints + localhost ceremony only. A JSON machine
  endpoint with bearer auth violates nothing: no HTML, no
  templates, no cookies/sessions, no console. Plan-risk #2
  resolved — no frozen-plan conflict for a machine-shaped route.
- `Server.SubmitIntent` (`server/intent.go`, plan2 V2P1-02) is the
  Studio-owned project-scoped intake: idempotency-key converge,
  per-project advisory lock, sanitized title/narrative, frozen
  Intent Contract + digest, intent + audit atomically, receipt
  {id, version, digest, state, duplicate}. Fail-closed on unknown
  project and missing budget envelope. Sole caller today: the
  agent-authed MCP `intent.submit` tool (`mcp/framework.go`),
  which derives tenant + attribution from the principal.
- Validation contract reused as-is: `mcp.IntentSubmitRequest`
  (project required, UUID v4 key, title ≤200, narrative ≤32KiB).
- Session validation helper exists: `store.HashToken` +
  `store.Store.Lookup` over `studio.session_lookup`.
- Budget precondition is uniform (not composer-specific):
  `SubmitIntent` refuses tenants with no `orch_budgets` row.
  Operator note: the tenant needs a provisioned envelope
  (`orch.SetCeiling`) or submits refuse with an explicit
  `budget` code the UI surfaces truthfully.

## Why intent, not Box

Prompt §D.5 prefers "the established Box prompt-folder/intake
path where that is the current orchestration contract". For
SOS-lineage project work it is not: Box feeds tenant-level
bundles with no project; the instruction would lose its scope,
and the UI would need Box credentials it must never hold
(frozen gateway-only boundary). The current orchestration
contract for project-scoped instructions is the intent
lifecycle (intent → plan → approval), entered through
`SubmitIntent`. The composer therefore submits an intent.

## The contract (P5 proposal)

New Studio route `POST /v1/intake/submit` (parallel to
`POST /v1/intake/fetch`):

- Auth: `Authorization: Bearer <operator session token>` →
  `store.HashToken` → `session_lookup` → (tenant, binding).
  401 on unknown/expired/revoked. No ambient auth.
- Body: `mcp.IntentSubmitRequest` JSON, strict decode + `Validate`.
- Attribution from the session (MCP rule: never client input):
  Agent = binding, AuthorityKind = "operator", AuthorityID = binding.
- Calls `SubmitIntent`; maps unknown project → 404 (check is
  tenant-scoped: no cross-tenant oracle), no budget → 403
  `{"code":"budget"}`, anything else → 503. Duplicates converge
  200 with `duplicate:true`.
- Response 200: the genuine acceptance reference
  `{intent_id, version, digest, state, duplicate}`.
- Body cap 64KiB (`http.MaxBytesReader`, ceremony precedent).

Studio diff (exact, in the proposal patch): new
`server/intake_submit.go` + `server/intake_submit_test.go`,
one route line in `server/routes.go`, one kept-route line in
`server/headless_test.go`. No migration, no `intent.go` change,
no new marker touching the headless guard.

## UI side (own boundary, after P5 approval)

- Composer becomes a server-rendered form (title auto = first
  instruction line ≤200, narrative = full text) posting to ONE
  new UI route; every other POST stays 405.
- CSRF: double-submit cookie + hidden field (server-rendered,
  zero-JS), SameSite=Lax, compared on POST. No new secrets,
  restart-safe. Studio bearer endpoint is CSRF-N/A (plain forms
  cannot set Authorization; direct posts without a token 401).
- Idempotency: UI mints UUID v4 per form render into a hidden
  field; double-click/back-button resubmits converge server-side.
- Relay: UI validates session (cookie, as today) + CSRF + sizes,
  then POSTs JSON to `{studio}/v1/intake/submit` with the
  operator's cookie token as bearer. Studio revalidates the token
  independently — it trusts its own session table, never UI
  attestation. UI keeps zero write privileges (P4): it never
  writes Studio Postgres (read-only tx untouched) and holds no
  Box/service credentials.
- Status display: acceptance reference rendered only from a 200
  receipt; refusals and Studio-unreachable render explicit
  failure — never success. Composer degrades to a labeled
  unavailable state when Studio is not serving (fail-closed).
- Gate updates: `prohibitions` asserts the live composer shape
  instead of the disabled copy; `readonly` keeps 405-everywhere
  except the composer route (CSRF-unauthenticated POSTs still
  refused; row-count invariance retained).
