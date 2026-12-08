# Prompt 80 — Integration gate (milestone 2 plan)

Date: 2026-12-07. Status: gate runner built and self-tested by
agent; live run is owner-terminal (provisioning + real Studio DB
are human-owned). This doc freezes the gate: checks, criteria,
division of labor, and the two prohibitions.

## Division

Agent-side (done): this plan, the gate runner
(`miniapp-studio-ui`: `cmd/gate`, `internal/gate`,
`task gate:integration`), the mint helper (`cmd/session-mint`,
`task ui:session-mint`), gate self-test evidence.
Owner-side (one consolidated action): provision (if needed), mint
one session, place two files, run one task, report the transcript
path. No owner-assembled SQL, no pasted secrets.

## Why a mint helper exists (not an F1 bypass)

`studio provision` writes the operator row + operators-file entry;
nothing mints `studio.sessions` rows — issuance is the deferred F1
part and no `/login` endpoint exists. The mint helper performs the
issuance step explicitly, owner-driven, owner-terminal only: it
generates one token, calls `session_create` over the app-role DSN,
writes the token to a 0600 file, and prints only the path. It is
never wired into a server, agent, or CI path. The gate runner
cannot mint by design (no code path calls `session_create`; it
errors if the token file is missing).

## Gate checks (all read-only: SELECTs + HTTP GETs only)

| # | Area | Check | Pass | Non-pass |
|---|---|---|---|---|
| G1 | Database | connect, ping, report user/version | ping OK | FAIL |
| G2 | Operator sessions | LookupSession(token) | tenant/binding/expiry returned | FAIL |
| G3 | RLS | forced RLS on the 6 read tables; role is non-bypass | all true | FAIL |
| G4 | Project isolation | listed projects tenant-scoped; bogus project → empty; optional foreign-project probe | no foreign rows | FAIL; probe SKIP if unset |
| G5 | Buckets | AssemblePage over newest project: scoping + predicates hold | all hold | FAIL; WARN if zero rows (vacuous) |
| G6 | Ceremony links | needs-you URLs match {base}/v1/approvals/{tenant}/{id} | shape + tenant match | FAIL; reachability probe informational |
| G7 | Read-only | httptest over the REAL reader: 200/303/401/403/405; row counts equal before/after | all match + counts equal | FAIL |
| G8 | Prohibitions | page contains composer-disabled copy + `baseline 2026-11-27` | both present | FAIL |
| G9 | Leak check | token plaintext + DSN password absent from transcript | absent | FAIL + artifact deleted |

Cookie flags (HttpOnly, Secure, SameSite=Lax) are AUTOMATED: the
server sets its own strict cookie on loopback implicit login (no
manual step, no issuance — the token file must already exist via
`task ui:session-mint`), and the gate's `cookieflags` check fetches
anonymously over loopback and asserts all three attributes. Trust
model: single-user dev machine; loopback-only; present-but-invalid
cookies never fall back (expiry/revocation stay visible); approval
completion still requires the Studio WebAuthn ceremony.

## Inputs (established files only — owner handles zero secrets)

Per AGENTS_ZERO_CLI §2, the gate consumes repository mechanisms in
place; the owner never writes, pastes, or transcribes a secret:

- App DSN: composed from `$HOME/.config/miniapp-studio/dev.dsn` +
  `dev-serve.json` (db name) + `app-role.pw`, exactly like Studio
  `dev serve` (same path rewrite, same userinfo swap). Written by
  `task dev:bind` + `task dev:serve-init`, never overwritten, never
  retyped. Override: `STUDIO_UI_GATE_DSN_FILE` (+ `_BASE_DSN_FILE`,
  `_MARKER_FILE`, `_APP_PASSWORD_FILE` for the parts).
- Session token: `$HOME/.config/miniapp-studio/ui-gate-session.token`
  (0600), written by `task ui:session-mint` itself. Override:
  `STUDIO_UI_GATE_TOKEN_FILE`.
- Identity (tenant/binding): read from the serve marker, else the
  serve constants (dev/dev-operator). Flags override.
- Optional: `STUDIO_UI_GATE_FOREIGN_PROJECT` (a known other-tenant
  project id) to arm the cross-tenant probe; `STUDIO_UI_CEREMONY_BASE`
  (default `http://127.0.0.1:8080`).
- Evidence: versioned `gate-integration-vN.log` under
  `../miniapp-studio/plans/prompt80/evidence/` by default
  (override `STUDIO_UI_GATE_EVIDENCE_DIR`); header carries command,
  exit, fingerprints; runner prints `transcript: <path> (exit N)`
  last. Exit 0 iff zero FAILs.

## Seeding (required before a non-vacuous run)

A fresh serve database holds zero SOS rows, which reduces the gate
to connectivity/auth/RLS proof (observed in gate-integration-v1.log:
buckets WARN, four SKIPs — correctly not accepted as integration).
`task dev:seed-ui` (Studio-side, owner terminal, dev only, refuses
production, idempotent) inserts one minimal labeled row set
(`ui-seed-<date>-*`, no fabricated approval decisions). Ruling R8:
Studio-owned dev tooling lives in Studio — a Studio-DB writer must
not live in the read-only UI module. Owner flow: `task dev:seed-ui`
(from miniapp-studio), then `task gate:integration` (from
miniapp-studio-ui). Re-run mints only if the session expired.

## Out of scope (explicit follow-up, not this gate)

Deferred minors 8, 10–18 from milestone 1; composer intake
contract; apps↔projects mapping; per-milestone live gates; any
Roadmap B surface; any Studio code change.
