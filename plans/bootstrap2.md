task ops:bootstrap
task: [ops:bootstrap] ./scripts/bootstrap.sh
prebuilt studio binary staged
re-executing under sudo so secret memory is root-owned...
bootstrap integrity gate:
  script: /home/chaschel/Documents/go/miniapp-studio/scripts/bootstrap.sh
  sha256: c30acab34b505bf23991e8621307577042cd607bb4e1dd8d109c6c2058cabed7
Confirm ALL of: (1) this matches your independently recorded review value,
  (2) the source baseline was reviewed and authorized, (3) no agent is running.
Type yes to proceed: yes
== studio binary ==
  installed: /usr/local/bin/studio
  present: /usr/bin/opencode -> /home/chaschel/.nvm/versions/node/v26.13.1/bin/opencode
== identities ==
  present: user miniapp-studio
  present: user studio-agent
  present: group miniapp-users
  present: chaschel in miniapp-users
== directories ==
  present: /var/lib/miniapp-studio/secrets
  present: /var/lib/miniapp-studio/spool
  present: /var/lib/studio-agent
  present: /var/lib/studio-agent/work
  present: /var/lib/studio-agent/.config
== secrets ==
  present: /var/lib/miniapp-studio/secrets/secrets.env validates (kept; --reset-secrets to re-enter)
== secret files ==
  present: STUDIO_SPRITES_TOKEN_FILE already provisioned
== owner config ==
  present: /home/chaschel/.config/miniapp-studio/config.env (left untouched; reference only)
== operator token ==
  present: operator token file (left untouched)
== assets ==
--- systemd unit (review) ---
# Miniapp Studio trusted control plane (system systemd unit).
# Installed ONCE by the owner (sudo); the agent can never install,
# start, or modify it. Review before installing:
#   sudo cp miniapp-studio.service /etc/systemd/system/
#   sudo systemctl daemon-reload
#   sudo systemctl enable --now miniapp-studio
#
# Runs as the dedicated miniapp-studio system user (see the
# provisioning runbook §A). Owns the secret directory, the inference
# proxy, and the control socket. Builder agents NEVER run as this
# identity — dispatch shells out to studio-agent via the pinned
# sudoers rule only.
[Unit]
Description=Miniapp Studio trusted control plane
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=miniapp-studio
# Group miniapp-users (NOT the service group): the owner reaches the
# control socket through this group — doctor's local.group row checks
# exactly this membership. Runtime dir (0750) and socket (0770) inherit
# the group, so the owner can traverse and dial. Secrets stay 0700
# (group-independent); peer credentials + delegation token remain the
# real authorization. With Group=miniapp-studio the socket was
# dialable only by the service itself (EACCES for the owner).
Group=miniapp-users
# No new privileges, ever: the service cannot regain root or widen
# its own capabilities, even if a bug lets input reach exec.
NoNewPrivileges=yes
# Creation mask for the spool handoff: job dirs are created
# (ModeSetgid|0770) and must land exactly 2770 with setgid retained.
# A post-creation chmod would SILENTLY LOSE setgid (miniapp-studio is
# not a member of studio-agent; CAP_FSETID rule), so no chmod exists
# on this path — the umask carries the contract and a stat assert
# fails closed on any deviation. Audit: the only other service-side
# creation is the control socket (explicit chmod 0770, no setgid),
# so 0007 changes nothing else. CLI/agent processes run under
# different units/processes and are unaffected.
UMask=0007
# Private /tmp and locked-down filesystem; only the state, socket,
# and agent spool paths are writable (see below).
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/var/lib/miniapp-studio /run/miniapp-studio
# Sockets and state are created here at each start.
RuntimeDirectory=miniapp-studio
RuntimeDirectoryMode=0750
# Loopback + outbound HTTPS only: inference upstream and Connectors
# API. No inbound TCP (sockets only), no other egress.
RestrictAddressFamilies=AF_UNIX AF_INET AF_NETLINK
RestrictNamespaces=yes
LockPersonality=yes
MemoryMax=1G
CPUQuota=100%
# ADJUST: installed studio binary location and owner username.
# The service reads ZERO owner-tree paths (the 0700 owner directory
# blocks traversal); secrets/operators/token all live under the
# service-owned state dir, and the proxy token path derives from the
# secrets dir. Owners keep only a reference .env template.
ExecStart=/usr/local/bin/studio serve-control --socket /run/miniapp-studio/control.sock --secrets /var/lib/miniapp-studio/secrets/secrets.env --operators /var/lib/miniapp-studio/operators.json --owner-user OWNER_USERNAME --proxy-port 8471
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
--- agent template unit (review) ---
# Miniapp Studio agent job (systemd template unit, instantiated per job).
# Installed ONCE by the owner (root-owned 0644); the control plane can
# only start/stop instances via the narrow polkit rule — never edit
# this file, never pass properties, never run anything else.
#
# Instance name carries the validated job id:
#   systemctl start studio-agent-job@job-<hex>.service
# %i passes it to the launcher as a controlled argument; agent-launch
# re-validates the charset before deriving any spool path.
[Unit]
Description=Miniapp Studio agent job %i
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
User=studio-agent
Group=studio-agent
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
# Writable set (least privilege): the job spool (job in, result out)
# plus the agent's own work and config trees (opencode run dir and
# generated proxy config). The service-owned secrets dir is NOT listed
# and stays unreachable.
ReadWritePaths=/var/lib/miniapp-studio/spool /var/lib/studio-agent/work /var/lib/studio-agent/.config
WorkingDirectory=/var/lib/miniapp-studio/spool
# Fixed environment: nothing caller-controlled. The proxy address and
# scoped token travel inside the validated job file, not the env.
Environment=PATH=/usr/bin:/bin
Environment=HOME=/var/lib/studio-agent
# Fixed argv: instance id only. No shell, no passthrough.
ExecStart=/usr/local/bin/studio agent-launch --job-id %i
# Bounds: a runaway job is killed with its whole tree. Start timeout
# covers the maximum control-plane job timeout (3600s) plus margin.
TimeoutStartSec=3660
TimeoutStopSec=30
KillMode=mixed
KillSignal=SIGKILL
MemoryMax=2G
CPUQuota=200%
# Loopback (inference proxy) + outbound HTTPS (model upstream) only.
RestrictAddressFamilies=AF_UNIX AF_INET AF_NETLINK
RestrictNamespaces=yes
LockPersonality=yes
--- polkit rule (review) ---
// Miniapp Studio agent-dispatch authorization (polkit rule).
// Installed ONCE by the owner (root-owned 0644 in
// /etc/polkit-1/rules.d/); verified by exact match, like sudoers.
//
// Authorizes the miniapp-studio service identity for start/stop of
// EXACTLY the agent job template instances. Everything else from
// that identity on manage-units is explicitly denied (fail closed).
// No broad systemd management, no other units, no other verbs,
// no property overrides (those arrive as separate actions and hit
// the deny rule).
polkit.addRule(function(action, subject) {
    if (action.id != "org.freedesktop.systemd1.manage-units") {
        return polkit.Result.NOT_HANDLED;
    }
    if (subject.user != "miniapp-studio") {
        return polkit.Result.NOT_HANDLED;
    }
    var unit = action.lookup("unit");
    var verb = action.lookup("verb");
    // Instance names carry validated job ids only: job-<16 hex>.
    // No other unit shape, no other verb, ever.
    var okUnit = (typeof unit === "string") &&
        /^studio-agent-job@job-[0-9a-f]{16}\.service$/.test(unit);
    var okVerb = (verb === "start" || verb === "stop");
    if (okUnit && okVerb) {
        return polkit.Result.YES;
    }
    return polkit.Result.NO;
});
--- sudoers (review) ---
# Miniapp Studio agent-launcher sudoers rule. Installed ONCE by the
# owner; verified by the bootstrap audit (exact match). Permits ONLY
# the service identity to run ONLY the studio binary's agent-launch
# subcommand as the agent identity, with NO argument passthrough: the
# job crosses on stdin. No shell, no env preservation beyond sudo
# defaults (env_reset), every invocation logged by sudo.
miniapp-studio ALL=(studio-agent) NOPASSWD: /usr/local/bin/studio agent-launch
Type install to write these assets: install
  installed + verified unit, agent template, polkit rule, and sudoers
  service active, socket present
== verify ==
  owner doctor via sg(miniapp-users) (fresh group credentials)
local.token-file             ok
  detail: present, 0600, fingerprint a1c935e643b9
local.group                  ok
  detail: owner is in miniapp-users
service.reachable            ok
  detail: control plane studio-control/1
service.identity             ok
  detail: running as miniapp-studio, want miniapp-studio
service.secrets-dir          ok
  detail: /var/lib/miniapp-studio/secrets mode 0700
service.secrets-file         ok
  detail: /var/lib/miniapp-studio/secrets/secrets.env mode 0600
service.operators-file       ok
  detail: /var/lib/miniapp-studio/operators.json mode 0600
service.agent-user           ok
  detail: studio-agent home /var/lib/studio-agent
service.socket               ok
  detail: /run/miniapp-studio/control.sock
service.spool-dir            ok
  detail: /var/lib/miniapp-studio/spool mode 2730 group studio-agent
service.socket-dir           ok
  detail: /run/miniapp-studio mode 0750
config doctor: ready
local.token-file             ok
  detail: present, 0600, fingerprint a1c935e643b9
local.group                  ok
  detail: owner is in miniapp-users
service.reachable            ok
  detail: control plane studio-control/1
service.identity             ok
  detail: running as miniapp-studio, want miniapp-studio
service.secrets-dir          ok
  detail: /var/lib/miniapp-studio/secrets mode 0700
service.secrets-file         ok
  detail: /var/lib/miniapp-studio/secrets/secrets.env mode 0600
service.operators-file       ok
  detail: /var/lib/miniapp-studio/operators.json mode 0600
service.agent-user           ok
  detail: studio-agent home /var/lib/studio-agent
service.socket               ok
  detail: /run/miniapp-studio/control.sock
service.spool-dir            ok
  detail: /var/lib/miniapp-studio/spool mode 2730 group studio-agent
service.socket-dir           ok
  detail: /run/miniapp-studio mode 0750
sudo.sudoers                 ok
  detail: pinned line present
sudo.agent-home              ok
  detail: /var/lib/studio-agent
sudo.agent-unit              ok
  detail: matches shipped asset
sudo.polkit-rule             ok
  detail: matches shipped asset
config doctor: ready
bootstrap complete: all rows ready
chaschel@linux:~/Documents/go/miniapp-studio$ systemctl show miniapp-studio.service -p UMask --value
0007
chaschel@linux:~/Documents/go/miniapp-studio$ stat -c '%U %G %a %n' /var/lib/miniapp-studio/spool
miniapp-studio studio-agent 2730 /var/lib/miniapp-studio/spool
chaschel@linux:~/Documents/go/miniapp-studio$ sudo studio config doctor
local.token-file             ok
  detail: present, 0600, fingerprint a1c935e643b9
local.group                  ok
  detail: owner is in miniapp-users
service.reachable            ok
  detail: control plane studio-control/1
service.identity             ok
  detail: running as miniapp-studio, want miniapp-studio
service.secrets-dir          ok
  detail: /var/lib/miniapp-studio/secrets mode 0700
service.secrets-file         ok
  detail: /var/lib/miniapp-studio/secrets/secrets.env mode 0600
service.operators-file       ok
  detail: /var/lib/miniapp-studio/operators.json mode 0600
service.agent-user           ok
  detail: studio-agent home /var/lib/studio-agent
service.socket               ok
  detail: /run/miniapp-studio/control.sock
service.spool-dir            ok
  detail: /var/lib/miniapp-studio/spool mode 2730 group studio-agent
service.socket-dir           ok
  detail: /run/miniapp-studio mode 0750
sudo.sudoers                 ok
  detail: pinned line present
sudo.agent-home              ok
  detail: /var/lib/studio-agent
sudo.agent-unit              ok
  detail: matches shipped asset
sudo.polkit-rule             ok
  detail: matches shipped asset
config doctor: ready
