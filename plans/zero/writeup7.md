# Miniapp Studio: provisioning & dispatch struggle — writeup 7

Audience: developers and operators. Goal: an honest record of what
broke, why, and how each layer was resolved (or is still open) on the
road from "trusted control plane" design to a first live agent
dispatch. Read this before touching bootstrap, the systemd assets, or
the dispatch path.

## 1. What we are building

Miniapp Studio is an agent-driven miniapp factory. The trusted control
plane runs locally as a dedicated system user (`miniapp-studio`),
holds all secrets (database DSNs, gateway secret, OpenRouter key,
Fly token), fronts model access through an audited inference proxy,
and dispatches untrusted builder agents under a separate UID
(`studio-agent`) via `studio app generate --delegate`. A coding agent
(the author of this writeup's code) drives Studio exclusively through
delegated CLI operations and must never observe a single secret value.

Security invariants held throughout (never weakened to go green):

- Three UIDs: owner (human), `miniapp-studio` (secrets + proxy +
  control socket), `studio-agent` (unprivileged builders).
- `NoNewPrivileges=yes` on the control plane.
- Secrets 0600/0700, service-side only; scoped proxy token for agents.
- P1-4: live mutations fail closed without genuine human authorization.
- No commits, no credential exposure, privileged ops in the owner
  terminal only.

## 2. The journey, layer by layer

Each item below was a full bootstrap→dispatch→journal round trip with
the owner. Every fix was correct in isolation; together they show a
pattern (§4).

### 2.1 Socket never appeared (`--config` crash)

Symptom: `control socket never appeared`, service crash-looping.
Cause: `serve-control --config /home/<owner>/...` required reading
an owner-tree path, but the 0700 owner directory blocks the service
identity's traversal. The service died before binding the socket.
Fix: deleted the `--config` dependency entirely. The control plane
now reads zero owner-tree paths; the Fly token path derives from the
service secrets dir; `config.env` became an inert reference template
and its doctor row was removed.
Lesson: the service must never depend on owner-tree readability.

### 2.2 Socket EACCES (group mismatch)

Symptom: socket present, dial `permission denied` even via
`sg(miniapp-users)`.
Cause: the unit ran `Group=miniapp-studio`, so the runtime dir (0750)
and socket (0770) admitted only the service group — but the owner is
a member of `miniapp-users`, which is what doctor's `local.group`
row checks. Nothing bridged the checked membership to the socket.
Fix: unit `Group=miniapp-users` + a `service.socket-dir` auditor row
pinning 0750.
Lesson: every checked membership must actually gate the resource.

### 2.3 ETXTBSY on reinstall

Symptom: `cp: cannot create regular file ... Text file busy`.
Cause: bootstrap overwrote `/usr/local/bin/studio` in place while
the old service still executed it.
Fix: stage + atomic rename (same discipline as secrets/sudoers),
plus a regression test that re-runs bootstrap over a running
executable. Premise proven: `cp` over a running binary fails,
rename succeeds.

### 2.4 `//` agent home (path-construction defect)

Symptom: `service.agent-user FAIL: home //var/lib/studio-agent !=
/var/lib/studio-agent`.
Cause: bootstrap built `AGENT_HOME="$PREFIX/var/lib/studio-agent"`
with `PREFIX=/`, and `useradd -d` persisted the malformed string to
/etc/passwd. The strict auditor correctly refused it.
Fix: a `scripts/lib/paths.sh` normalization boundary (`canon_prefix`
+ `pjoin`, builtins-only since it loads before the toolchain check),
all 12 PREFIX sites routed through it, edge-case tests, owner-side
`usermod -d` repair of both accounts.
Lesson: normalize at the producer; the auditor stays strict and must
never `filepath.Clean` violations away.

### 2.5 Privileged doctor could never go green (identity defect)

Symptom: `sudo studio config doctor` failed its `local.*` rows as
root (token under /root/.config, root not in miniapp-users).
Cause: the two-pass design evaluated local rows as the invoking UID,
so no single invocation could pass everything.
Fix: under sudo, local rows evaluate `SUDO_USER` (token default +
group check); bare root and unprivileged runs unchanged.

### 2.6 sudo dead under NoNewPrivileges (architecture conflict)

Symptom: `launcher failed: sudo: the "no new privileges" flag is
set`.
Cause: the unit hardens with `NoNewPrivileges=yes`, which blocks
setuid sudo entirely — but the launcher shelled out to
`sudo -u studio-agent`. The two designs contradicted each other.
Fix (architect decision, option C): keep the flag; move the UID
transition to systemd — a root-owned fixed template unit
(`studio-agent-job@.service`, agent UID, own NoNewPrivileges) started
via fixed-argv `systemctl`, authorized by a narrow polkit rule
(exact `job-<16hex>` instance pattern, start/stop only, explicit
deny otherwise). Job crosses via a 2730 spool dir; result returns
the same way; digests re-verified control-side.

### 2.7 Job dir 2750 under umask 022 (creation-mask defect)

Symptom: agent cannot create `result.json` (EACCES).
Cause: `os.Mkdir(dir, 02770)` under the default umask 022 yields
2750 — group-write stripped.
First fix attempt: explicit `os.Chmod` after mkdir. This introduced
§2.8 and was then removed (see §2.9).

### 2.8 Chmod silently clears setgid (CAP_FSETID rule)

Symptom: after the chmod fix, the agent cannot even READ `job.json`
— more permission, earlier failure.
Cause (proven by a faithful probe as the service identity): Linux
silently clears setgid on chmod when the caller lacks CAP_FSETID and
the file's group is not among its groups. `miniapp-studio` is not in
`studio-agent`, so the chmod returned success with setgid stripped;
`job.json` then inherited the service group and the 0640 file denied
the agent. The probe showed it exactly: `2750 setgid=True` after
mkdir, `0770 setgid=False` after chmod, file `gid=985`.
Lesson: never chmod setgid-bearing paths as a non-member; success
return values lie here.

### 2.9 UMask=0007 (creation-policy fix, current)

Fix: unit `UMask=0007`, chmod deleted, replaced with a stat assert
demanding exactly 2770 (fail closed, dir removed on deviation).
Audit proved 0007 affects nothing else service-side (socket uses
explicit chmod; CLI/agent writes run under other identities).
Bonus kernel fact established during verification: mkdir IGNORES
explicitly-requested setgid — the bit arrives solely via inheritance
from the 2730 spool root (proven with Python, Go, and coreutils).
The stat assert is what proves it landed on every staging.

### 2.10 Agent workdir/config EROFS (confinement enumeration #1)

Symptom: `mkdir /var/lib/studio-agent/work/...: read-only file
system`.
Cause: `ProtectSystem=strict` with only the spool in
`ReadWritePaths`, but the agent legitimately writes its workdir and
generated config.
Fix at the time: added the two paths. (Superseded by §2.13.)

### 2.11 opencode unresolvable (owner-tree runtime dependency)

Symptom: `resolve opencode: executable file not found in $PATH`.
Cause: `/usr/bin/opencode` symlinked into the owner's nvm toolchain,
unreachable under `ProtectHome=yes` + the 0700 owner tree.
Fix: bootstrap installs a root-owned COPY at
`/usr/local/bin/opencode` (atomic, cmp-idempotent, version logged),
removes the legacy symlink, agent PATH gains `/usr/local/bin`.
Lesson: the agent runtime must be self-contained; nothing it needs
may live under the owner tree.

### 2.12 `~/.local` EROFS (confinement enumeration #2)

Symptom: Bun runtime `mkdir '/var/lib/studio-agent/.local':
read-only file system`.
Cause: same as §2.10, one XDG path deeper. This is where the circle
became undeniable.

### 2.13 Whole agent home writable (boundary correction, current)

Architect decision: stop enumerating Bun/opencode paths. The agent
home is 0700 agent-owned, so the boundary is the directory, not
individual runtime paths: `ReadWritePaths` = spool + whole
`/var/lib/studio-agent`. Secrets/owner/system still denied.
Plus a confinement self-test in `agent-launch`: real
create/write/read/delete cycles in $HOME, XDG config/data/cache,
workdir, tmpdir, and the spool job dir, before opencode starts —
the next missing path fails fast with path + errno instead of
another full round trip.

### 2.14 Double `/v1` proxy prefix (upstream URL defect)

Symptom: opencode runs, proxy returns OpenRouter 404.
Cause: proxy forwards to `Upstream + r.URL.Path` with
`Upstream=https://openrouter.ai/api/v1` → `/api/v1/v1/...`.
The fake-upstream suite accepted any path, hiding it.
Fix: origin `https://openrouter.ai/api` + a forwarded-path
regression test asserting exactly `/api/v1/chat/completions`.

### 2.15 Two open defects (current frontier)

After §2.14, live inference flowed (multiple `allow:200` turns with
real byte counts) and then:

(a) No artifact produced: the delegated path sends the RAW intent
to opencode, bypassing `generate.buildPrompt` (which instructs
"output exactly one file: miniappspec.json" + schema/vocabulary +
redaction). opencode conversed for 48s and wrote nothing;
collection failed. Fix: thread Owner through the dispatch
payload and wrap with the shared prompt builder in `opDispatch`.

(b) 30s socket deadline vs multi-minute dispatch: client and
server both enforce `ioTimeout=30s` across the whole call, so
the CLI reports `i/o timeout` while the run continues orphaned
server-side. Fix: per-op long deadline for `OpGenerateDispatch`
only (~15min covering the 10min launch bound), both sides.

Both are diagnosed with precise fixes, awaiting implementation
authorization. Neither weakens any invariant.

## 3. Standing open items (not part of this struggle)

- GitHub connector 401: the provisioned Fly token is rejected by
  the Connectors API. Owner-side verification/rotation; the
  Investigator stays fixture-backed + explicitly labeled until then.
- Phase 4 sudo removal: gated on Phase 3 green.
- Prompt47 P2/P3 backlog: tracked, not scheduled — except P2-6
  (operators.json multi-tenant clobber) gates any multi-tenant
  token issuance.
- Pre-existing flakes (`cmd/gateway` parallel load, gateway stderr
  tail): unrelated, still tracked.

## 4. Pattern analysis: why it felt like circles

1. First-live-execution discovery. Almost every layer (§2.6–§2.15)
   could only fail once a REAL dispatch ran as the REAL agent UID
   under the REAL unit confinement. Fakes, same-UID tests, and the
   owner-visible shell systematically cannot reproduce: umask
   interplay, CAP_FSETID clearing, ProtectHome symlink shadowing,
   Bun XDG writes, upstream URL joining. The test pyramid is
   honest about this now (several tests document what only live
   dispatch proves).
2. Correct point fixes, missing contracts. Each fix was right, but
   the writable set (§2.10→§2.13), the prompt path (§2.15a), and
   the deadline model (§2.15b) were implicit contracts nobody had
   written down. The whack-a-mole ended when the architect drew
   the boundary at the directory level instead of the path level.
3. Silent kernel behaviors. Setgid stripping on chmod and
   mkdir-ignores-setgid both succeed quietly. Any code asserting
   modes must STAT-VERIFY after creation, never trust the call.
4. Evidence discipline paid off. Every round trip produced journal
   lines, stat output, or probe transcripts that narrowed the
   next step. The one speculative probe (root-owned synthetic
   spool test) was correctly rejected by review for bypassing the
   behavior under test — faithfulness of reproduction matters
   more than speed.

## 5. Current state (moment of writing)

- Provisioning: accepted, doctor 17/17 green, credentials preserved
  (token fingerprint unchanged since issuance).
- Dispatch plumbing: proven — polkit authorizes the exact template,
  instances start as the agent UID, spool handoff works both
  directions, opencode runs, proxy relays live 200s with audit.
- Remaining for Step 1 green: Defects A (prompt wrap) + B
  (dispatch deadline), diagnosed, awaiting implementation GO.
- Then: Steps 2–4 (identity proof, cancellation, negatives),
  Investigator generation, Phase 4 sudo removal.

## 6. Advice to future us

- When adding a unit directive that constrains execution
  (UMask, ReadWritePaths, PATH, Protect*), add the live-verifiable
  assertion in the SAME change — ideally a self-test the confined
  process runs on itself.
- Never trust a mode-setting call: stat-verify setgid-bearing paths.
- Never trust a fake upstream's 200: assert the forwarded path,
  method, and auth actually observed.
- Keep the owner-terminal protocol pattern (exact command →
  expected evidence → invariant → failure → rollback). It is the
  reason none of these rounds lost credentials or left the machine
  in an unknown state.
