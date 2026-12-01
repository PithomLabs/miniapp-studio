# Prompt48 plan: systemd-based agent dispatch (NoNewPrivileges retained)

## 0. Starting facts (verified read-only, no privileged changes)

- Control plane runs as `miniapp-studio` with `NoNewPrivileges=yes`;
  the sudo hop (`sudo -u studio-agent`) is dead under it (live error
  observed). The architect forbids dropping the flag (option (a) out).
- Dispatch seam already exists: `control.Launcher` interface
  (`Run(ctx, LaunchJob) → DispatchResult`, `control/ops.go:26`); the
  systemd replacement slots in behind it. `SudoLauncher`
  (`control/launch.go`) is the only implementation.
- Job boundary already exists: `agentlaunch.Job` + `Validate`
  (job-id charset `[A-Za-z0-9_-]`, intent size cap, loopback-only
  proxy URL, token required, timeout 1–3600s). Digest re-verified
  control-side over received bytes. Proxy token already travels in
  job JSON, never argv/env.
- Environment: systemd 255, polkit (pkaction) 124. No dbus Go
  dependency; repo precedent is fixed-argv subprocess
  (`sudo -u <agent> <launcher> agent-launch`), so the natural
  shape is fixed-argv `systemctl` (no new dependency).
- Proxy URL is stable (`--proxy-port 8471` pinned in the unit), but
  it still travels in the validated job file — never baked into the
  agent unit, so no config duplication and no env injection surface.

## 1. Design (preferred architecture)

- Root-owned fixed template unit
  `studio-agent-job@.service`: `User=studio-agent`,
  `NoNewPrivileges=yes`, fixed `ExecStart=/usr/local/bin/studio
  agent-launch`, fixed minimal environment, controlled working
  directory, filesystem isolation (no service-secret paths
  readable), `KillMode` + timeouts for tree cleanup.
- Control plane writes the validated job JSON to a spool file
  (service-writable, agent-readable, `O_EXCL` create), then runs
  fixed-argv `systemctl start studio-agent-job@<id>.service`.
  The instance name carries only the charset-validated job ID —
  no command, path, environment, or properties cross.
- `agent-launch` derives the spool path from the instance ID
  (`%i`), runs the existing builder flow, writes the bounded
  result file to an agent-writable result dir.
- Control plane waits with the existing timeout, reads the
  result with a size cap, re-verifies the digest (existing
  code), cleans up spool files. Context cancel →
  fixed-argv `systemctl stop` on the same instance.
- Polkit rule authorizes `miniapp-studio` for start/stop ONLY
  on the exact `studio-agent-job@*.service` template. No
  `systemd-run`, no transient units, no property overrides.
- Bootstrap installs unit + rule owner-side, hash-verified,
  mirroring the sudoers asset flow. Doctor gains a privileged
  row verifying the installed rule/unit exact match.
- Sudoers launcher permission is removed ONLY after end-to-end
  tests pass (final step, with doctor migration from the
  sudoers row to the polkit row).

## 2. Phase 0 — capability gate (read-only, first)

Verify on the installed versions (systemd 255, polkit 124)
BEFORE building anything:

1. `StartUnit`/`StopUnit` polkit checks carry the unit name in
   action details (`action.lookup("unit")` matchable in a
   `.rules` file) and the verb is distinguishable, so the rule
   can restrict to start+stop of exactly the template.
2. `systemctl show -p MainPID` exposes the agent PID for
   independent `/proc` verification.
3. Template-instance semantics: unique IDs never collide;
   start of an active instance fails (no silent reuse).

Evidence: command outputs + doc citations recorded in the
implementation report. If exact unit-and-verb restriction is
impossible: STOP, do not broaden — switch to the §5 fallback.
This gate needs no privilege (doc + `pkaction` reads only).

## 3. Phase 1 — assets + install/verify (repo-only)

1. `deploy/systemd/studio-agent-job@.service` (fixed argv, agent
   UID, NoNewPrivileges, isolation, timeouts, working dir).
2. `deploy/polkit/10-miniapp-studio-agent.rules` (narrow
   start/stop on the template for the service UID only).
3. Bootstrap: owner-reviewed install + hash verification of
   both assets (same discipline as sudoers); never silent
   overwrite.
4. Doctor privileged rows: exact-match verification of the
   installed rule and unit (content compare, not substring —
   cf. P3-9 lesson).
5. Structural tests: unit asset pins (User, NoNewPrivileges,
   fixed ExecStart, no secret paths, no `../`); rule asset
   pins (exact template match, no wildcards beyond the
   instance ID, no other verbs/units); textual guard that no
   `systemd-run` or `set-property` invocation exists.

## 4. Phase 2 — SystemdLauncher (repo-only, fake-backed)

1. `control/systemdlaunch.go`: `SystemdLauncher` implementing
   `Launcher` — spool write (`O_EXCL`), fixed-argv start,
   bounded wait/read, digest verify, cleanup, cancel→stop.
   Reuse `agentlaunch.Validate`, `newJobID`, bound helpers.
2. `servecontrol.go` wires it (config: template name, spool
   dirs, systemctl path); `SudoLauncher` stays until Phase 4.
3. Tests (no privilege, no live systemd): fake `systemctl`
   script harness asserting exact argv (start/stop, exact
   instance name, nothing else); spool collision/replay/
   traversal cases; timeout; oversized result; digest
   mismatch; cancel propagation; proxy-token redaction in
   errors. Full `gofmt`/`vet`/`build`/suite gates.

## 5. Phase 3 — live verification protocol (owner terminal, separately authorized)

Each step owner-executed, evidence pasted back redacted:

1. End-to-end dispatch of a no-op/echo job through the
   control plane; result returned, digest verified.
2. Identity proof: `MainPID` → `/proc/<pid>/status`
   (`Uid`/`Gid` = studio-agent, `NoNewPrivs: 1`),
   `CapEff`, `/proc/<pid>/environ` (no service secrets,
   no proxy credential — token only in the job file the
   agent legitimately holds... note: job file holds the
   scoped proxy token by design; assert the RAW
   OpenRouter key appears nowhere).
3. Negatives: agent-UID read of `secrets.env` → denied;
   `miniapp-studio` start of any other unit → polkit
   denies; crafted job ID (`../`, oversized) → refused
   before any start; double-start same ID → no reuse.
4. Bounds: oversized result truncated/refused; timeout
   kills the whole tree (`systemd-cgls` empty after);
   cancel stops the instance.
5. Then and only then: the authorized live Investigator
   generation through the repaired path.

## 6. Phase 4 — sudo removal (after Phase 3 green)

1. Remove the launcher line from the sudoers asset +
   installed file; delete `SudoLauncher` (or leave
   unreferenced? — delete; dead privilege paths rot).
2. Doctor migrates the sudoers row to the polkit-rule row.
3. Full suite + both doctor passes green.

## 7. Contingency — broker fallback (design sketch, build only if Phase 0 fails)

Minimal root-owned daemon: Unix socket, `SO_PEERCRED`
(miniapp-studio only), fixed typed protocol (start/stop
+ validated job ID), immediate `setuid(studio-agent)` +
`NoNewPrivileges` in the child before exec of the fixed
launcher path, bounded I/O, no shell. Same test matrix
as Phase 2/3. Never a generic command runner.

## 8. Out of scope / boundaries

- No privileged changes and no live calls during Phases
  0–2 (repo-only). Phase 3 needs separate owner
  authorization per step class.
- GitHub connector 401 is a SEPARATE owner-side credential
  repair (owner verifies/rotates the Fly token via the
  approved rotation procedure; agent never sees it).
  Investigator stays fixture-backed + explicitly labeled
  until the connector reads verified.
- P1-4 stays fail-closed. No `--reset-secrets`. No commits
  without an explicit ask. P2/P3 backlog from Prompt47
  stays tracked, not expanded — except P3-9's lesson is
  applied to the new exact-match rows.
