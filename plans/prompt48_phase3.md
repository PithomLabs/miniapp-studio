# Prompt48 Phase 3: live dispatch verification protocol

Owner-review gate: NO step below is authorized until the owner has
reviewed this protocol and issued explicit per-step authorization.
The coding agent performs no privileged operation at any point.

Preconditions (already true): Phases 0–2 accepted; privileged doctor
green on the current installation; credentials preserved; P1-4
fail-closed; sudo path still installed (removal is Phase 4, gated on
Phase 3 green); Investigator generation forbidden until dispatch
verification passes; GitHub connector stays unverified (separate
Fly-token rotation, owner-side).

Conventions: every command runs in the owner terminal. `PREFIX=/`
production paths. After any failure: stop, preserve evidence, do not
proceed to the next step. Rollback returns the machine to the
pre-Phase-3 state (sudo dispatch installed but dead under
NoNewPrivileges — i.e. generation still blocked, everything else
as before).

---

## Step 0 — Install dispatch assets + dynamic polkit gate

Deploys the template unit and polkit rule via the reviewed bootstrap
path, then proves the narrow authorization works dynamically. THIS
STEP CONTAINS THE BROKER-FALLBACK TRIGGER.

Command:

```sh
task ops:bootstrap
```

Expected evidence:

- Bootstrap log shows `installed + verified unit, agent template,
  polkit rule, and sudoers`; service restarts; socket present.
- `sudo studio config doctor` fully green INCLUDING the new
  `sudo.agent-unit` (`matches shipped asset`),
  `sudo.polkit-rule` (`matches shipped asset`), and
  `service.spool-dir` (`mode 2730 group studio-agent`) rows.
- `stat -c '%U %G %a' /var/lib/miniapp-studio/spool` →
  `miniapp-studio studio-agent 2730`.

Security invariant: installed unit + rule are byte-identical to the
reviewed repo assets (bootstrap `cmp` + doctor exact-match rows);
spool admits the agent group traverse-only with setgid.

Failure condition: any doctor row red; spool mode/group wrong; rule
file absent. Action: stop, paste log, do not continue.

Rollback (Step 0):

```sh
sudo rm -f /etc/systemd/system/studio-agent-job@.service \
  /etc/polkit-1/rules.d/10-miniapp-studio-agent.rules
sudo systemctl daemon-reload
# Verify removal (both must hold):
test ! -e /etc/systemd/system/studio-agent-job@.service && echo TEMPLATE-GONE
test ! -e /etc/polkit-1/rules.d/10-miniapp-studio-agent.rules && echo RULE-GONE
# Verify the authorization is no longer effective (expect denial):
sudo -u miniapp-studio systemctl start \
  'studio-agent-job@job-0000000000000000.service' || echo DENIED-AS-EXPECTED
```

Expected post-rollback state: `TEMPLATE-GONE`, `RULE-GONE`,
`DENIED-AS-EXPECTED` (denial here proves the narrow authorization
is gone — whether via polkit default-deny or unknown-unit is
immaterial for rollback; record which). Credentials untouched;
`--reset-secrets` never used. The service itself is unaffected
(the template was never part of its boot path); confirm with
`task ops:doctor` showing the pre-Phase-3 row set green except the
two new `sudo.*` rows failing as missing (expected — assets
removed).

Do NOT re-run the updated bootstrap as part of rollback: it would
reinstall the very assets being removed.

Dynamic polkit gate (deferred to Steps 1+4 by design): no
synthetic `busctl StartUnit` probe — any start of the template
executes a real `agent-launch`, and a no-job start only proves the
fail-closed path noisily. The honest dynamic gate is:

- Step 0 gate = install evidence + doctor green (static).
- Dynamic gate = Step 1 dispatch succeeds AND Step 4 negatives fail
  as specified. If Step 1 fails with a polkit denial naming the
  template (`not authorized` / `access denied` on manage-units for
  `studio-agent-job@job-*.service start`), the narrow rule does not
  express on this system.

BROKER-FALLBACK TRIGGER (binding): if the Step 1 dispatch fails with
a polkit authorization denial for the exact template+start shape, OR
Step 4 shows the rule cannot distinguish unit/verb (wrong unit
allowed or right unit denied), then: STOP, do NOT broaden the rule,
remove the rule file (rollback above), and build the contingency
root-owned launcher broker per prompt48_plan.md §7 under a new
authorization. Broadening the rule is never the fix.

---

## Step 1 — First control-plane dispatch (no-op job)

Proves the trusted service can start an unprivileged agent job and
collect a verified result. Uses a minimal synthetic intent (NOT the
Investigator — generation stays forbidden until verification passes).

Command (owner terminal; the agent prepares the exact intent text,
the owner pastes it — or the owner authorizes the agent to run this
single delegated command):

```sh
sg miniapp-users -c "go run ./cmd/studio app generate \
  --app-id dispatch-smoke --owner <owner> \
  --intent 'Smoke test: return the smallest valid MiniappSpec.' \
  --dir /tmp/dispatch-smoke --delegate --format json"
```

(run from the repo root; `--dir` parent must exist and be writable)

Expected evidence:

- Exit 0 with a result envelope containing spec bytes + digest.
- Control-plane log/journal shows the start of exactly one
  `studio-agent-job@job-<16hex>.service` instance.
- Spool dir empty afterwards (terminal cleanup verified):
  `ls -la /var/lib/miniapp-studio/spool` shows no `job-*` entries
  (owner-readable? spool root is 2730 service-owned: use
  `sudo ls` — metadata only, job dirs should be gone).
- `systemctl show studio-agent-job@job-<id>.service -p
  ActiveState,SubState,Result` → `inactive/dead/success`
  (instance name from the journal line).

Security invariant: only the validated job id crossed into PID 1
(instance name); no command, path, env, or property crossed; result
digest re-verified control-side.

Failure condition: dispatch error (quote it verbatim); result
missing; digest mismatch; spool leftovers; instance failed. If the
error is a polkit denial on the exact template shape → BROKER
FALLBACK (Step 0 trigger). Any other failure → stop and diagnose;
do not retry blindly.

Rollback: `sudo systemctl stop 'studio-agent-job@*'`
(stops strays; safe — pattern matches only the template), then
`sudo rm -rf` any leftover `job-*` spool dirs the failed run left
(list first with `sudo ls`; delete only `job-*` names).

---

## Step 2 — Identity proof (UID/GID/NoNewPrivs/caps/env)

Proves the agent ran as the unprivileged identity with no privilege
and no service secrets. Must execute WHILE a job runs — so it reuses
a second smoke dispatch and inspects it mid-flight.

Commands (two terminals, or background + inspect):

Terminal A (start, owner):

```sh
sg miniapp-users -c "go run ./cmd/studio app generate \
  --app-id dispatch-smoke --owner <owner> \
  --intent 'Smoke test: return the smallest valid MiniappSpec.' \
  --dir /tmp/dispatch-smoke --delegate --format json"
```

Terminal B (within seconds, owner):

```sh
UNIT=$(systemctl list-units --all --type=service --no-legend --plain \
  'studio-agent-job@*' | awk '$3=="active"||$3=="activating" {print $1}')
echo "UNIT=$UNIT"
# MainPID may be the agent-launch wrapper: enumerate EVERY process
# in the unit cgroup and verify each one, wrapper and agent alike.
# sudo is required: cross-UID /proc inspection needs privilege.
PIDS=$(sudo cat /sys/fs/cgroup/$(systemctl show -p ControlGroup \
  --value "$UNIT")/cgroup.procs)
echo "PIDS=$PIDS"
for PID in $PIDS; do
  # File access INSIDE sudo: redirection (<) would run unprivileged.
  echo "== PID $PID: $(sudo cat /proc/$PID/cmdline | tr '\0' ' ')"
  sudo grep -E '^(Uid|Gid|NoNewPrivs|CapEff)' /proc/$PID/status
done
```

Expected evidence:

- `UNIT=studio-agent-job@job-<16hex>.service` (exact shape).
- For EVERY listed PID: `Uid:` all four fields the agent uid,
  `Gid:` all four fields the agent gid (compare with
  `id -u studio-agent` / `id -g studio-agent`);
  `NoNewPrivs: 1`; `CapEff: 0000000000000000` (record actual —
  fail on any nonzero capability the design did not grant).
- At least two processes expected mid-flight (wrapper +
  opencode child); record the command lines observed.

Redacted environment check (names only — values NEVER printed):

```sh
for PID in $PIDS; do
  echo "== env names for $PID:"
  sudo cat /proc/$PID/environ | tr '\0' '\n' | cut -d= -f1 | sort | \
    grep -v -E '^(PATH|HOME|LANG|LANGUAGE|TMPDIR|USER|LOGNAME|LC_[A-Z_]+|XDG_DATA_DIRS|MEMORY_PRESSURE_[A-Z]+|SYSTEMD_[A-Z_]+|JOURNAL_[A-Z_]+|INVOCATION_ID|MANAGERPID)$' \
    || echo "(allowlisted shape)"
done
```

Expected: no output lines other than `(allowlisted shape)` —
i.e. every variable name is `PATH`, `HOME`, or a
locale/systemd/journal-set name. In particular NO
`OPENROUTER_API_KEY`, NO `*_TOKEN*`, NO `STUDIO_*` secret names
appear as names at all. (The scoped proxy token lives in the job
file + generated agent config only; since values are never
printed, absence-of-name is the checkable invariant here. A
value-level scan would risk transcribing secrets — forbidden.)

Security invariant: agent process identity = studio-agent,
no-new-privs set, environment allowlisted and credential-free.

Failure condition: UNIT empty (job finished too fast — re-run;
job takes minutes under opencode normally); wrong Uid/Gid;
NoNewPrivs 0; secret material in environ. Any failure → stop.

Rollback: none needed (read-only inspection). If Terminal A still
runs, let it finish or `sudo systemctl stop "$UNIT"`.

---

## Step 3 — Bounds: timeout, cancel, oversized result

Proves runaway jobs die with their whole tree and oversized output
cannot exhaust the service. Three sub-steps, each independent.

3a. Cancel propagation (launcher-issued stop, not manual stop).

A manual `systemctl stop` only proves systemd can stop a unit. This
step proves the LAUNCHER reacts to cancellation by issuing that
stop itself:

- Terminal A (owner): start a smoke dispatch (Step 1 command).
  Confirm the instance is running (Step 2 discovery):
  `systemctl list-units --all --type=service --no-legend --plain
  'studio-agent-job@*' | awk '$3=="active"||$3=="activating"'`
  shows exactly one instance (oneshot units never show SUB=running);
  record its full name as `$UNIT` and its job id.
- Terminal A: send SIGINT to the CLI process (Ctrl-C). This
  closes the control-socket connection mid-dispatch.
- Expected: the launcher observes cancellation and stops `$UNIT`
  itself. Verify within 30s:
  1. `systemctl show "$UNIT" -p ActiveState` → `inactive`
     (stopped WITHOUT any manual `systemctl stop` — running one
     invalidates this step; if you already stopped it manually,
     re-run from a fresh dispatch).
  2. `sudo cat /sys/fs/cgroup/$(systemctl show -p ControlGroup
     --value "$UNIT")/cgroup.procs` → empty (no orphans).
  3. Spool has no `job-*` leftover for the cancelled id
     (`sudo ls /var/lib/miniapp-studio/spool` — metadata only).
- CODE-READING CAVEAT (recorded before the test, not after):
  `control/control.go:handle` currently dispatches with
  `context.Background()`, i.e. the server-side launch is NOT
  tied to the client connection. If `$UNIT` is still running
  30s after SIGINT, that is a STEP FAILURE revealing a real
  gap, not a protocol flaw: the fix is server-side
  cancellation (tie dispatch ctx to connection lifetime, or
  add an explicit cancel op) under a NEW implementation
  authorization. Do not "pass" this step by stopping the
  unit by hand.
- Failure (other): stray processes remain; spool leftover;
  Terminal A reports success after cancellation. Stop and
  diagnose; do not proceed to Step 4 on a failed 3a.

3b. Timeout kill (control-plane deadline).

- Requires a job slower than the control timeout. The control
  plane default is 10 min — too long to wait. Instead verify
  the mechanism at the unit layer (no code change):
  `sudo systemd-run --unit=timeout-probe --property=TimeoutStartSec=5
  --property=Type=oneshot sleep 60` — EXPECTED TO FAIL: this
  tests nothing about our unit. REJECTED — do not run
  unrelated probes.
- Honest alternative: temporarily shorten nothing; assert by
  construction (unit `TimeoutStartSec=3660` + control timeout
  + `KillMode=mixed`) and verify the kill path via 3a (same
  stop mechanism the control plane invokes on its own
  deadline — identical `systemctl stop` argv, proven in 3a).
  Record 3b as mechanism-shared-with-3a, not independently
  timed. A full 10-minute soak is deferred, not faked.

3c. Oversized result.

- Cannot be produced without a malicious agent run; the bound
  (`MaxResultBytes`) is enforced by code covered in the
  repo suite (`TestReadResultFile` oversized case). Live:
  after any successful dispatch, `stat -c %s` the result
  BEFORE cleanup is impossible (cleanup is immediate).
- Honest live check: none available without instrumenting the
  agent — record as code-proven, live-unverifiable in Phase 3
  scope. Do NOT weaken the bound to make it testable.

Security invariant: no unbounded wait, no orphaned tree, no
unbounded read — every job ends terminal with spool cleaned.

Rollback: stop strays (`sudo systemctl stop
'studio-agent-job@*'`), remove `job-*` leftovers as in Step 1.

---

## Step 4 — Negative authorization tests

Proves the polkit rule is narrow: the service identity can do
exactly start/stop on the exact template, nothing else. Owner
terminal (these run AS the service identity via sudo — allowed:
no secret is involved, and sudo-to-service for PROBING is not
credential handling).

```sh
# 4a precondition: the wrong-unit probe is meaningful only if the
# unit EXISTS (unit-not-found proves nothing about polkit) and is
# INACTIVE (a start attempt must actually reach authorization).
systemctl cat cron.service > /dev/null && echo CRON-EXISTS
systemctl is-active --quiet cron.service && echo CRON-ACTIVE || echo CRON-INACTIVE
# required: CRON-EXISTS + CRON-INACTIVE. If cron is missing or
# active, pick another existing inactive unit and record the
# substitution; do not run 4a against a nonexistent unit.

# 4a. Wrong unit must be DENIED:
sudo -u miniapp-studio systemctl start cron.service
# expected: polkit denial / not authorized; cron untouched
# (verify: systemctl is-active cron → still inactive)

# 4b. Right template, wrong verb must be DENIED:
sudo -u miniapp-studio systemctl restart \
  'studio-agent-job@job-0000000000000000.service'
# expected: denial (restart not in {start, stop}); nothing starts

# 4c. Malformed instance must be REJECTED — record the LAYER:
sudo -u miniapp-studio systemctl start \
  'studio-agent-job@../x.service'
# expected: rejection; record whether it came from polkit (rule
# denial) or from systemd (invalid unit name — note systemd
# escapes/cleans instance names, so ALSO verify no instance
# started: systemctl list-units 'studio-agent-job@*' must show
# nothing new). A systemd-layer rejection does NOT prove the
# polkit rule matched — say which layer decided.

# 4d. Service-identity read of secrets still works FOR THE
#     SERVICE (control plane unaffected by the rule):
sudo -u miniapp-studio test -r \
  /var/lib/miniapp-studio/secrets/secrets.env && echo SERVICE-READ-OK
# expected: SERVICE-READ-OK (no values printed)

# 4e. Agent-identity read of service secrets stays DENIED:
sudo -u studio-agent cat \
  /var/lib/miniapp-studio/secrets/secrets.env
# expected: Permission denied, no content
```

Security invariant: default-deny holds everywhere except the
single authorized shape; the secret boundary is unchanged.

Failure condition: ANY 4a/4b/4c succeeds (rule too broad →
REMOVE the rule immediately per Step 0 rollback, then BROKER
FALLBACK — do not "tighten and retry" more than once; a second
failure means the mechanism cannot express the policy); 4d
fails (service broken — stop); 4e succeeds (boundary breach —
stop immediately, treat as incident, rotate credentials per
runbook AFTER root-causing).

Rollback: Step 0 rollback (removes rule + template). 4a–4c
start nothing on success-path-denied, so normally nothing to
clean. If 4b somehow started an instance: stop it, remove its
spool leftovers (there are none — no job file was staged;
agent-launch fails closed on the missing file).

---

## Step 5 — Investigator generation (gated on Steps 0–4 green)

Only when Steps 0–4 evidence is pasted, reviewed, and explicitly
authorized. The factory resumes here.

Command (agent-run, delegated — authorized only at that point):

```sh
sg miniapp-users -c "go run ./cmd/studio app generate \
  --app-id github-actions-failure-investigator --owner <owner> \
  --intent-file /home/<owner>/Documents/go/github-actions-failure-investigator/intent.md \
  --dir /home/<owner>/Documents/go --delegate --format json"
```

Expected evidence: spec generated into the independent workspace;
`studio app validate` + `studio app test` exercised next per the
factory loop; connector-dependent claims labeled unverified until
the Fly-token rotation lands.

Failure condition: any dispatch error → back to Step 1
diagnostics; do not fall back to sudo dispatch (dead by design).

Rollback: workspace-local (`git status` in the Investigator repo;
nothing committed without an explicit ask). No service state
changes on generation failure beyond normal spool cleanup.

---

## Authorization checklist (owner fills before each step)

- [ ] Step 0 authorized (install + static gate)
- [ ] Step 1 authorized (first dispatch)
- [ ] Step 2 authorized (identity inspection)
- [ ] Step 3 authorized (bounds probes)
- [ ] Step 4 authorized (negative tests)
- [ ] Step 5 authorized (Investigator generation)

Boundaries restated: no step runs before its checkbox; no
Investigator generation before Steps 0–4 pass; no sudo removal
before Phase 3 green (Phase 4, separate authorization); Fly-token
401 stays owner-side and does not gate dispatch verification.
