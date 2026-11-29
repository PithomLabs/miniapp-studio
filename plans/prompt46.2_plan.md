# Prompt46.2 Plan — One-Time Secret Provisioning and Zero-Secret Agent Workflow

Mandatory addendum to Prompt46.1: eliminate recurring owner-terminal
credential handoffs (the pending Q2/Q3 commands included) by moving to
one-time provisioning plus trusted control-plane consumption. On GO,
execution implements the architecture below, then resumes the 46.1 factory
run on top of it.

## 0.1 Amendment A — owner direction after 46.3 (authoritative)

The 46.3 review is approved with one correction and the following locked
decisions. This section supersedes §5 (Q4–Q6) and reshapes Slice 3.

**Correction (owner):** review §5 contradicted itself — "never export
secrets to child environments" vs "builder-lane children run service-side
with inherited env". An OpenCode agent with shell/tool execution that
receives `OPENROUTER_API_KEY` in its environment can read its own
environment; the service UID does not fix that. **Requirement:** the
OpenRouter credential lives inside a trusted inference client/proxy; the
agent requests model operations through a constrained interface and never
receives the raw key. Explicit security design + regression tests for this
boundary are acceptance criteria for the delegation implementation.

**Locked decisions:**

| Area | Direction |
|---|---|
| Local secrets | Separate system-user-owned secret store |
| Ordinary configuration | `~/.config/miniapp-studio/config.env` |
| GitHub credentials | Fly Connectors only |
| Fly control token | Trusted Studio service only |
| CLI authentication | Scoped, auditable delegation |
| OpenRouter access | Trusted inference boundary, no raw key in agent process |
| Secret rotation | Owner-side, without changing miniapp specifications |
| Human authorization | P1-4 remains unresolved and fail-closed |

**Superseded:** Q4 → local service-identity design (this amendment); Q5 →
accepted with the recorded caveat (delegation token is scope+audit, not
identity); Q6 → 46.2-first confirmed. **The old Q2/Q3 terminal handoffs are
retired** — fallback options, not the pattern. They must not be executed.

**Acceptance test:** a coding agent can invoke Studio generation, preflight,
and connector discovery, but cannot read a single privileged secret from
files, process environments, arguments, logs, or responses.

## 0.2 Amendment B — process isolation (binding, authoritative)

Three OS identities, no exceptions:

1. `miniapp-studio` (system user): trusted service + inference proxy.
   Owns the secret directory (0700) and secret files (0600). Only
   identity that ever holds raw key material.
2. `studio-agent` (unprivileged, locked password, no sudo): all OpenCode
   builder-agent execution. Must never share the service UID.
3. Owner (human): provisioning, rotation, human-only acts via sudo.

Binding requirements:

- The agent reaches the inference proxy **only** through the proxy's
  narrow interface (Unix socket, allowlisted models/endpoints/sizes/
  rates, audited). It cannot inspect proxy memory, environment, secret
  files, or privileged descriptors (different UID → `/proc` denied,
  0700 dirs untraversable).
- The service spawns agent processes via an owner-installed `sudoers`
  rule (`miniapp-studio` may run only the agent launcher as
  `studio-agent`, no arguments passthrough, logged) — no setuid
  binaries, no shell interpolation. The exact sudoers line ships in the
  runbook and is verified by the bootstrap audit.
- The service passes **only** an explicit env allowlist to agent
  processes (proxy endpoint address, `PATH`, agent `HOME`, locale —
  published list, everything else scrubbed). No secret, token, path, or
  debug variable crosses, by construction (fresh `exec.Cmd.Env`, never
  inheritance + deletion).
- Two sockets, two policies: control socket (owner group only, CLI
  delegation) and inference socket (peer-credential checked:
  `studio-agent` or owner, inference-only ops). The agent has no path to
  the control socket or service directories.
- No environment-variable convention or prompt instruction counts as
  enforcement. Every bullet above has a regression test (§Slice 3).

## 0. Relationship to Prompt46.1

46.2 does not replace the 46.1 factory milestone; it replaces its
credential plumbing. Concretely:

- The pending Q2 (`generate` with owner-held key) and Q3 (connector check
  with owner-held token) handoffs become **last resort**, not the pattern.
  If one-time provisioning completes first, they are unnecessary; if
  provisioning stalls, they remain available exactly as prepared.
- Phase A (owner-auth fallback verdict) and Phase C (`preflight` verb) stand
  unchanged. Preflight gains delegated checks (§4) but its contract,
  statuses, and honest-failure behavior are preserved.
- No Investigator logic enters Studio; P1-4 stays fail-closed throughout.

## 1. Researched baseline

**Already structural (reuse, don't invent):**

- `secrets` registry classifies every variable (secret vs config) with a
  structural `FlySecrets()` rule: every `SensitivitySecret` travels via
  `fly secrets set`, nothing else does. Config plan D2 established the
  Fly-secrets-vs-local-0600 split.
- Server boots exclusively through the registry (`server/config.go`) and
  holds all three runtime credentials server-side (DB URLs, gateway secret,
  sprites token file, OpenRouter key).
- Operator sessions exist: token-hash login (`server/login.go`) mints a
  tenant-bound session gating every console/connector/conversation route.
- The hostexec broker (`hostexec/`, `docs/host-exec-broker.md`) is the
  proven local pattern for "agent requests via inert files, privileged
  owner-side service executes typed ops" — the design reference for
  delegation, not a dependency.
- `MaterializeForChildren` (used by `app new`/`app generate`) is the exact
  mechanism to retire for agent-invoked flows: it places raw key material
  in the agent process tree.

**Gaps the addendum must close:**

1. No CLI→server path exists: the CLI never calls the Studio server, and no
   machine API serves preflight-check or generation-dispatch to CLI callers.
2. No CLI credential exists: operator sessions are browser-cookie based;
   nothing authenticates a local CLI to the control plane.
3. No Fly deployment exists (no `fly.toml`; D3 outstanding), so Fly-secrets
   provisioning cannot execute against a real target today.

## 2. Load-bearing architectural findings

- **F1 — Co-residency.** The agent and the local CLI share a process tree:
  any credential the CLI can read, the agent can read. Therefore privileged
  execution must move to the trusted service, and the agent-held artifact
  can only ever be a **scoped delegation credential** — never a raw key.
  Residual risk (token abuse within scope) must be documented honestly, with
  scope minimization, audit logging, and rotation as mitigations.
- **F2 — Local-first delegation works now.** The delegation mechanism is
  identical whether the control plane runs on localhost (`studio serve` +
  owner-provisioned local secrets) or on Fly (Fly secrets at boot). Nothing
  requires waiting for Fly deployment; the runbook covers both, and local
  behavior is the rehearsal for hosted behavior.
- **F3 — No duplication.** GitHub provider credentials stay in the Fly
  Connectors credential store. OpenRouter + Fly control-plane credentials
  belong in the Studio runtime secret configuration (Fly secrets hosted,
  0600 files locally). The inventory audit (§3.1) must prove no variable is
  stored in both places without a demonstrated requirement.
- **F4 — No new auth primitive.** CLI authentication reuses operator-token
  verification; delegation endpoints reuse `requireSession`-style gating
  with a CLI-appropriate session/token transport. No parallel login system,
  no new token format invented for its own sake.

## 3. Execution slices

### Slice 1 — Centralized secret inventory audit

1. Enumerate every Studio prerequisite: OpenRouter, Fly/Sprites token + org,
   DB URLs, gateway secret, operator store, provider integrations (GitHub
   via Connectors), model defaults, workspace config.
2. Classify each as secret / ordinary configuration / provider-managed
   credential; verify registry coverage and correct `Sensitivity`,
   `Consumers`, and `Environments` for each; fix drift (registry-only
   changes, no behavior change).
3. Prove F3: map each secret to exactly one store; flag any duplication.
4. Regression tests: classification rules asserted in code (every secret
   has a Fly destination; no secret requires a local-only path to boot on
   Fly; no secret carries a default).

### Slice 2 — One-time provisioning runbook (author now; live steps gated)

Write `docs/provisioning-runbook.md` (owner-executed, secret-safe):

- Local: 0600 secret files + operator token creation + `studio serve`
  behind loopback; hosted: Fly app + `fly secrets set` + `[env]` config.
- Preconditions, exact commands (values never shown — placeholders only),
  verification via Slice 4 audit, rollback (secret removal/re-issue),
  and what "done" looks like from the agent side (preflight rows ready).
- Creating the Fly app and setting its secrets are live operations:
  documented here, executed only under separate owner authorization.

### Slice 3 — Delegation mechanism (the core build, reshaped by Amendment A)

Service identity + transport (new per 46.3):

0. Dedicated system user + service-owned secret dir (0700) + owner-readable
   `config.env`; control plane runs as the service user via a system unit;
   Unix-socket local interface (0750 group-traverse dir, `SO_PEERCRED`
   logging) serving typed delegated ops only. No secret values, tokens, or
   secret paths in any response.

Server side (trusted boundary, holds raw keys):

1. Machine API endpoints reusing existing session/token verification:
   delegated connector check (list + policy evaluation, no secrets in
   responses) and generation dispatch (intent in, spec artifact out —
   via the existing builder lane, key never leaves the server).
2. CLI session policy: scoped allowlist of callable routes; response audit
   proving no secret values, tokens, or secret paths are ever returned;
   every delegated call logged with tenant + operation + outcome.

Inference boundary (required by Amendments A+B):

3. Trusted inference proxy (`miniapp-studio` UID): holds
   `OPENROUTER_API_KEY` in process memory loaded from service-owned
   storage; injects auth on requests to OpenRouter; enforces an allowlist
   (model IDs, endpoints, request sizes, rates); logs calls without
   values. Builder-lane agents run **only** as `studio-agent`, reach
   OpenRouter **only** through the proxy with no key of their own, and
   must never receive, print, or persist the raw key.
4. Implementation-time verification: prove the builder agent's OpenCode
   configuration supports a proxy base-URL override with an empty/dummy
   key; if not, stop and re-plan this slice rather than weakening the
   boundary (no env-injection fallback — that is the exact hole being
   closed). Prove the spawning path (`sudoers`-confined launcher),
   peer-credential socket policy, and env allowlist by test, not review.

CLI side (untrusted, holds only the delegation credential):

5. One-time owner-provisioned operator token file (0600, `*_FILE`
   convention, never printed); CLI exchanges it per documented transport
   (prefer existing login → short-lived session; decide at implementation
   from the session code, no new primitive per F4). Recorded caveat: this
   token is agent-readable by construction (same UID) — it bounds scope
   and enables audit/rotation; it proves nothing about humanness and must
   never gate a human-only act.
6. `app generate` and `app preflight` gain delegated mode: privileged
   sub-operations execute control-plane-side; `MaterializeForChildren`
   is bypassed (not merely wrapped) whenever delegation is available,
   and local-direct mode requires explicit owner intent, never default.

Tests (fake-backed, no live calls): delegation contract tests, scope
enforcement (CLI credential cannot reach non-allowlisted routes),
secret-safety across CLI output/server responses/logs (sentinel values),
honest-failure cases (missing/invalid/expired/insufficient-scope
credentials → actionable diagnostics, values never shown), proof that
agent-visible environments contain no privileged credentials, and the
inference-boundary suite: agent-process env dump contains no key material;
proxy injects auth (fake upstream asserts the header); proxy allowlist
denials (model/endpoint/size violations); per-call audit entries; key
rotation with no spec/prompt changes.

### Slice 4 — One-time readiness verification

A secret-safe bootstrap audit (extend `preflight` with delegated checks +
a doctor-style summary) proving post-provisioning state: each credential
provisioned and usable, values never displayed. After it passes, routine
preflight reports readiness instead of requesting credentials.

### Slice 5 — Rotation + regression close-out

Document rotation per secret (Fly rotation / file re-issue / operator
re-provision) proving no spec, app, or prompt changes are needed; add
rotation-safe tests where behavior is involved (e.g. token-file reload,
session invalidation). Full gates: gofmt, vet, build, affected + full
suite, P1-4 refusal re-verified.

### Slice 6 — Resume the 46.1 factory run on the new plumbing

Preflight → init → delegated generate → develop/fix → test → rehearsal →
report, with zero credential handoffs. If owner provisioning has not
completed by then, the prepared Q2/Q3 commands remain the explicit,
honestly-labeled fallback — used once, not per operation.

## 4. Verification mapping

| Addendum proof | Where proven |
|---|---|
| One-time provisioning suffices | Slice 4 audit green → Slice 6 runs with no handoffs |
| Agent preflight needs no secrets/paths | Slice 3 CLI tests (no secret flags/files accepted for delegated ops) |
| Live generation uses trusted boundary | Slice 3 dispatch tests (key server-side only) |
| GitHub discovery via authorized service | Delegated connector check + Q3-equivalent verdict |
| Agent/miniapp envs credential-free | Sentinel secret-safety tests across CLI + server |
| Missing credentials fail honestly | Honest-failure matrix (missing/invalid/expired/scope) |
| Rotation without code changes | Slice 5 docs + reload/invalidation tests |
| No values in args/output/logs/reports | Sentinel sweep tests + transcript discipline |
| Inference boundary holds | Agent env dump key-free; proxy injects auth; allowlist denials; audit entries (Amendment A) |
| Process isolation holds | Agent UID ≠ service UID asserted; agent cannot read service dirs/proc; env allowlist exact-match; sudoers line verified by audit; socket peer policy enforced (Amendment B) |

Deliverables: inventory table (§3.1, in evidence doc), runbook, delegation
implementation + tests, bootstrap audit, rotation docs, and
`docs/prompt46.2-evidence.md` recording all of the above plus the final
acceptance verdict.

## 5. Questions for the owner (all resolved by Amendment A)

1. **Q4 — Topology order.** RESOLVED: local service-identity design
   (dedicated system user + Unix socket), Fly parity via the same
   registry when deployment exists.
2. **Q5 — CLI credential model.** RESOLVED: accepted with the recorded
   caveat (scope+audit boundary, not identity; never gates human-only
   acts).
3. **Q6 — Sequencing vs pending handoffs.** RESOLVED: 46.2-first
   confirmed; Q2/Q3 handoffs retired and must not be executed.

## 6. Boundaries

No live operations or secret modifications during implementation
(fake-backed; owner executes the runbook separately). No commits or pushes.
No new authentication primitive (F4) and no parallel connector framework.
No credential duplication without demonstrated requirement (F3). P1-4
intact: delegation never touches live Sprite mutation paths. Frozen docs
untouched; secrets never requested, printed, persisted, or transmitted in
conversation at any stage.
