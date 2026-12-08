# Fly Secrets Seamless Experience — Implementation Plan v3 (planning-only)

**Revision note:** v3 incorporates the v2 review
(`plans/fly-secrets-sync-plan-v2_review.md`): three implementation
blockers plus the full-delivery-contract scope gap. v1
(`plans/fly-secrets-sync-plan.md`) and v2
(`plans/fly-secrets-sync-plan-v2.md`) are preserved unchanged.
Verified in this revision against repo source at `b06bf98` and current
official Fly documentation: `fly machine update --skip-start` exists
(docs + flyctl source); the `files[]` mode-field inconsistency is real
(`mode` in the SDK model, absent from the API reference).

**Goal (unchanged):** configure values once locally, let the registry
govern them, and deliver them through the correct secure runtime
mechanism without repeatedly copying credentials or manually
configuring every environment.

**Authorization:** planning only. No code, Fly, or credential actions
in this turn.

## 1. Current-state inventory (carried from v2, still accurate)

- Registry + `FlySecrets()` + strict dotenv/file loader + validator
  verbs + broker approval/receipt pattern (local half complete).
- `SecretFiles()`/`ExternalFiles()` tables define file-backed secrets;
  `ValidateSecretFiles` coherence proof exists.
- `fly/connectors.go` + `ConnectorManager`: Connectors keep provider
  credentials out of Sprites (verified in source).
- `ServiceRequest` has no environment field; Sprite `Exec` env is
  invocation-scoped only (verified in source + vendored SDK).
- No Machines provisioner, no flyctl writes, no rotation automation.

## 2. Non-goals (v2 list stands, plus)

- No persistent Sprite secrets or secret files written into Sprites.
- No `WriteFile` env-file smuggling without a fresh owner security
  decision (default: refuse).
- No production credentials forwarded into coding-agent Sprites on
  admission-pass alone.
- No tenant-scoped values over Fly env; no second secrets loader;
  no Machines provisioner; no automatic rotation or deletion.

## 3. Design

### 3.1 Complete delivery contract (authoritative table)

Every registered runtime variable lands in exactly one row. Nothing
registered is silently omitted.

| Registry entry | Fly delivery |
|---|---|
| Deployment + secret + scalar | Fly App Secret → environment |
| Deployment + config + scalar | Fly `[env]` / Machine environment |
| File-backed secret | App Secret → Machine file mount |
| Tenant-scoped secret | Credential broker; never ambient environment |

Consequence: `*_FILE` path variables must point at their actual
mounted destinations in the target environment. The dotenv file for a
Fly environment carries the guest paths, and sync validation
cross-checks them against the WU-FS1B activation manifest (§3.3);
a path that names no mapped mount is a hard error, not a warning.

### 3.2 WU-FS1A — stdin-only staged sync (unchanged from v2)

Registry predicate (`Scope == deployment`, `Sensitivity == secret`,
env ∈ `Variable.Environments`), stdin `fly secrets import --stage`,
per-secret consumer warnings against shared-App fan-out, names-only
drift reporting with no silent deletion, separate Owner activation
(`fly secrets deploy`), Owner-terminal confirmation + receipts
(not the deploy broker). Scalar `SensitivityConfig` entries in the
same dotenv additionally emit the `[env]` set for operator review
(scope-gap closure — values are non-sensitive by classification, but
the set must still be explicit, never assumed).

### 3.3 WU-FS1B — file secrets in three separated operations

The v2 draft mixed staging and activation; this revision separates
them so a staged operation can never restart a Machine.

**Op 1 — Stage (no Machine contact).** Read eligible file material via
the audited secure opener → base64 in memory → `fly secrets import
--stage` under derived secret names. Touches the vault only. Must not
stop, restart, update, or otherwise interrupt any running Machine;
tested against a disposable Machine with a liveness probe asserting
uninterrupted operation across the sync.

**Op 2 — Activation manifest (artifact, names only).** Emit a reviewed
manifest mapping Machine IDs → guest paths → secret names, plus the
expected file modes. Contains no values, no base64. Stored in the
evidence bundle and reviewed before any activation.

**Op 3 — Activation (separate Owner-authorized command).** Applies the
manifest via `fly machine update --file-secret /path=SECRET` with
`--skip-start`, verifies the staged config, then explicitly starts
the Machine in the same authorized step. Machine selection is by
explicit ID from the manifest — never "all Machines," never inferred.

### 3.4 File-permission invariant (0600, acceptance-grade)

The Studio loader enforces owner-only permissions (`OpenSecure`); the
mounted-file equivalent is `0600`, enforced as an acceptance invariant
— not "verified where supported." At implementation start, in order:

1. Probe the actual Machines API + installed flyctl for a supported
   file-mode field. If present: set `0600` through it and verify the
   resulting guest permissions post-apply.
2. Else: require a trusted startup step (entrypoint/wrapper owned by
   the deployment, reviewed like any other code) that establishes
   `0600` before the application reads the file, with appropriate
   privilege dropping. The wrapper itself is part of the reviewed
   surface, not an undocumented shim.
3. If neither method can be proven: refuse file-secret deployment
   entirely and record the refusal with evidence.

Never weaken `OpenSecure` or the loader to accommodate Fly defaults.
The loader-compatibility proof from v2 stands: the unchanged loader
must resolve the mounted layout in a fixture test.

### 3.5 WU-FS2 — Sprites (corrected claims)

- **Connectors** remain the primary path for supported API providers
  (verified: credentials never returned, logged, or persisted by the
  manager; document the exact operator wiring as runbook evidence).
- **Per-Exec injection** is retained narrowly: explicitly authorized,
  bounded commands only, allowlisted registry names, values from the
  trusted local source, nothing persisted or logged.
- **Explicitly unsupported:** persistent environment injection into
  long-running Sprite services. Neither `ServiceRequest` (no env
  field) nor invocation-scoped `Exec` env provides it, and this plan
  adds no workaround. A long-running Miniapp service requiring
  arbitrary secret variables on Sprites stays unsupported until a
  separately verified provider capability exists — recorded as a
  named limitation, not a silent gap.

## 4. Work units (revised structure)

| Work unit | Deliverable |
|---|---|
| WU-FS1A | Registry-driven stdin-only sync, staged by default + scalar `[env]` set emission |
| WU-FS1B | Three-op file-secret flow (stage → manifest → Owner activation) with 0600 invariant |
| WU-FS2 | Connectors runbook + negative test; narrow per-Exec injection; documented non-support of persistent Sprite env |
| Deferred | Machines provisioning, automatic rotation, persistent Sprite secrets, unbounded forwarding, tenant-secret delivery |

### WU-FS1A — stdin-only staged sync
- Files: new verb in `cmd/studio/devsecrets.go` (+ tests), Taskfile
  target, runbook evidence.
- Tests (T1, no live Fly): selection predicate per clause (scope /
  sensitivity / environment / unknown / missing / extra); dotenv
  guest-path vs activation-manifest cross-check; drift diff with
  unmanaged-remote reporting and no-delete rule; stdin-payload
  byte-proof with argv cleanliness assertion; staged default +
  explicit-activation separation (assert no deploy/update invocation
  from the sync path); `[env]` set emission exactness.
- Acceptance: dry-run shows managed set + consumer warnings + `[env]`
  set; live proof is owner-terminal T3-equivalent against a dev app
  (names re-listed equal, machines untouched until explicit deploy).

### WU-FS1B — three-operation file flow
- Files: new verbs (stage / manifest / activate) + Taskfile targets +
  tests as above.
- Tests (T1): eligibility from secret-file tables; base64 round-trip;
  manifest schema exactness (IDs, guest paths, secret names, modes —
  no values); `--file-secret` argv shape proof; loader-compatibility
  fixture; 0600 decision-procedure evidence per §3.4 branch taken.
- Acceptance: disposable-Machine test proving staging causes zero
  interruption (liveness probe across sync); manifest reviewed before
  activation; post-apply mode verification; owner-terminal live proof
  with separately authorized activation.

### WU-FS2 — Sprites delivery model
- Files: additive fly-manager method + unit tests with the fake
  manager; runbook doc; negative connector-material test.
- Tests (T1): allowlist enforcement, redaction scan, fake-manager
  round trip, Connectors negative test.
- Acceptance: documented wiring + limits; named non-support recorded;
  no persistent-secret or file-smuggling code added.

## 5. Gates and boundaries

- T1 `-race` for all new Go; static guards for new scripts.
- T2 N/A (no database boundary). T3-equivalent: owner-terminal live
  sync + file-mount proof + disposable-Machine non-interruption proof.
- Evidence per unit under `plans/evidence/fly-secrets/` with versioned
  `.log` transcripts; every transcript redaction-scanned; values never
  in evidence.
- Frozen boundaries untouched: no new primitive/adapter/engine, no
  Kernel changes, no §5 amendment, no reopening closed findings.
- `task mcp:t3` stays paused and resumable; this work does not block
  WU-MCP2 or WU-BC. No implementation authorization is implied.

## 6. Risks

- Fly CLI/API surface drift: re-verify every depended-upon flag and
  field (`import`, `--stage`, `--file-secret`, `--skip-start`,
  `files[].mode` if used) against the installed flyctl at
  implementation start; stop on divergence.
- `files[].mode` unsupported AND startup-wrapper path fails review:
  file-secret deployment is refused outright per §3.4 — a clean stop,
  not a degraded mode.
- Machine targeting mistakes: mitigated by staged-by-default,
  explicit-ID manifests, and separate activation.
