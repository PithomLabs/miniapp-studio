# Prompt46.2 Evidence — One-Time Provisioning and Zero-Secret Agent Workflow

Slices 1–5 implemented, tested, and green. Slice 6 (factory resume)
awaits the owner sudo provisioning step (handoff package at the end).

## 1. Slice 1 — Secret inventory audit

4-way classification enforced in code (`secrets/audit_test.go`):

- Secrets (4, server consumers only, all with Fly destinations):
  `STUDIO_DATABASE_URL`, `STUDIO_OWNER_DATABASE_URL`,
  `STUDIO_GATEWAY_ORG_SECRET`, `OPENROUTER_API_KEY`.
- Config (10, incl. new `STUDIO_OPERATOR_TOKEN_FILE` delegation path).
- Provider-managed: GitHub credentials live only in the Fly Connectors
  store (registry holds no `GITHUB*` entry — asserted).
- Short-lived delegation: operator token (0600 file, hash-registered),
  proxy token (per-boot randomness).

Structural rules added to `NewRegistry`: secrets may not name `cli`,
every variable declares environments. `OPENROUTER_API_KEY` consumers
corrected server-only. `docs/secrets.md` updated to match.

## 2. Slice 2 — Provisioning runbook

`docs/provisioning-runbook.md`: owner-executed, placeholders only —
identities + dirs (§A), service-owned secrets (§B), owner config (§C),
delegation token (§D), pinned sudoers line (§E), systemd unit (§F),
secret-safe verification (§G), Fly provisioning (§H), rollback/rotation
(§I). Rotation is restart-based by design (no hot reload).

## 3. Slice 3 — Delegation mechanism

- `control/`: Unix-socket server (SO_PEERCRED UID policy → constant-time
  token check → op scope allowlist), ops `version`, `connector.check`
  (reuses the preflight engine), `readiness` (names+provenance, never
  values), `generate.dispatch` (launcher-backed, digest re-verified).
- `proxy/`: inference boundary — loopback-only TCP + peerchecked Unix
  socket, proxy-token gate, model/endpoint/size/rate allowlists,
  upstream auth injection, metadata-only audit, buffered SSE/JSON relay.
- `agentenv/`: the single child-environment policy (fresh construction,
  secret-name refusal, bounded extras), enforced on the gateway
  supervisor (retrofitted — cross-UID children get the resolved agent
  HOME; local spawns get explicit PATH/HOME copies), the new launcher,
  and pinned on the sandbox runner's pre-existing allowlist.
- `agentlaunch/` + `studio agent-launch`: sudoers-pinned entrypoint
  (fixed argv, job on stdin): validates, writes proxy-bound opencode
  config (0600, singular-`provider` shape verified against opencode
  1.19.6), execs with the exact 6-var allowlist, collects + digests
  the artifact. `control.SudoLauncher`: fixed sudo argv, minimal child
  env, bounded I/O, digest re-verification, token-scrubbed errors.
- CLI: `app preflight --delegate` and `app generate --delegate`
  (connector + credential rows via control plane; local materialization
  bypassed, never wrapped), `config token-issue/rotate` (0600 atomic,
  no-clobber, fingerprints only), `serve-control` entrypoint (UID gate,
  secure loaders, config/secret separation enforced, per-boot proxy
  token, owner+root socket policy).
- Assets: `deploy/systemd/miniapp-studio.service` (system unit,
  NoNewPrivileges, locked-down fs, loopback+HTTPS only),
  `deploy/sudoers/miniapp-studio` (one exact pinned line).

**OpenCode proof** (`TestOpenCodeUsesProxyWithoutRealKey`, real binary,
loopback only, ~2s): run completes through the proxy with a dummy key in
agent env; fake upstream asserts real-key injection + model rewrite.
Empirical findings recorded in code: plural `providers` config is dropped
by 1.19.6 (singular `provider` used); the runtime sends bare model names
(table keys wire ids); completions stream as SSE (canned accordingly).

## 4. Slice 4 — Bootstrap audit

`config.audit` control op (service-side names/modes/ownership) plus
`studio config doctor` (gate: local config/token/group rows, delegated
service rows, sudo-gated sudoers/agent-home rows that fail honestly when
unprivileged) and `studio config status` (summary, always exit 0).
Sentinel tests prove no values reach output.

## 5. Slice 5 — Rotation

`token-issue`/`token-rotate` + old-hash-rejected/new-accepted server test
+ per-boot proxy-token freshness test + restart-based rotation docs.
`MaterializeForChildren` remains only on the explicit owner-direct path
(documented residual, never the agent default).

## 6. Verification mapping

| Required proof | Result |
|---|---|
| One-time provisioning suffices | Design + runbook complete; live proof awaits owner install |
| Agent preflight needs no secrets/paths | Delegated CLI tests (token file only; values never leave service) |
| Live generation uses trusted boundary | Dispatch → sudo launcher → proxy; agent env provably key-free |
| GitHub discovery via authorized service | Delegated connector.check; GitHub creds never in Studio |
| Agent/miniapp envs credential-free | Sentinel tests on supervisor, launcher, sudo child, CLI output |
| Missing credentials fail honestly | Honest-failure matrix (missing/invalid/scope/unreachable) |
| Rotation without code changes | Token + secret rotation tested/documented |
| No values in args/output/logs/reports | Sentinel sweeps across CLI, server responses, audit, errors |
| Inference boundary holds | OpenCode proof + proxy allowlist/audit/rotation tests |
| Process isolation holds | UID≠asserted; no shared dirs/proc; exact env allowlist; sudoers pinned + audit-verified |

Gates: `gofmt -l` clean, `go vet ./...`, `go build ./...`, full
`go test ./...` green (incl. P1-4 refusal suites — live mutations still
refuse unconditionally). No live operations, secret modifications,
commits, or pushes during implementation.

## 7. Follow-ups (non-blocking)

1. Proxy true-streaming relay (current: bounded buffered relay; correct
   output, higher latency; fine for spec-sized generations).
2. opencode upgrade discipline: the singular-`provider` config shape is
   version-verified (1.19.6); re-run the proof test on upgrades.
3. Fly app creation + hosted provisioning (runbook §H) when authorized.
4. Gateway supervisor children previously inherited full server env —
   fixed in this slice; no further action.

## 8. Verdicts

- **Implementation integrity:** PASS — every slice built, adversarially
  tested with sentinels, full suite green.
- **Secrets-management acceptance:** CONDITIONAL PASS — the architecture
  provably meets "agent invokes, agent reads no privileged secret" in
  every fake-backed proof; the live installed proof requires the owner
  sudo provisioning below (Slice 6 gate).

## 9. Outstanding owner step (Slice 6 gate)

Runbook §A–§G (identities, secrets, config, token, sudoers, unit,
doctor). Exact handoff with per-command effects, expected
permissions/ownership, verification, and rollback follows as the Slice 6
kickoff message. After `config doctor` passes (incl. the sudo pass), the
factory run resumes: delegated preflight → init → delegated generate →
develop/fix → test → rehearsal → report. Retired Q2/Q3 handoffs stay
retired; P1-4 stays fail-closed.
