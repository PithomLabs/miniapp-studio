# Studio One-Time Provisioning Runbook

Owner-executed, secret-safe. The default path is the single command:

```sh
task ops:bootstrap
```

Secret *values* never appear in this document, in shell history excerpts,
or in agent chat: entry happens via no-echo prompts inside the bootstrap
run. The agent must never be asked to fill values in.

## A0. Integrity procedure (before the first secret is typed)

A hash proves file identity — never trustworthiness. Follow this order:

1. Agent hands over with the exact expected `git status`, HEAD, and the
   complete source-change file list. Anything else in the tree = stop.
2. Review `scripts/bootstrap.sh` in full (`cat`) plus every listed source
   file touching bootstrap, secret provisioning, token handling, and
   doctor verification.
3. Explicitly authorize the reviewed source baseline (the trust root).
4. Record independently: `sha256sum scripts/bootstrap.sh` (owner-run,
   written down — script-printed hashes are convenience, never verdict).
5. Execute `task ops:bootstrap`; confirm the printed hash matches the
   recorded value at the integrity gate.
6. No agent execution runs concurrently with bootstrap.

## A–G via script (default) or manual equivalent (appendix)

The script implements §A–§G below. The manual commands stay documented
after the script section for transparency and debugging; prefer the
script (atomic entry, verified installs, gated verification).

## A. Local service identities (one sudo step)

```sh
sudo useradd --system --home /var/lib/miniapp-studio --shell /usr/sbin/nologin miniapp-studio
sudo useradd --system --no-create-home --shell /usr/sbin/nologin studio-agent
sudo usermod -L studio-agent
sudo mkdir -p /var/lib/miniapp-studio/secrets /var/lib/miniapp-studio/spool
sudo chown -R miniapp-studio:miniapp-studio /var/lib/miniapp-studio
sudo chmod 0700 /var/lib/miniapp-studio/secrets
sudo chmod 0750 /var/lib/miniapp-studio/spool
sudo mkdir -p /var/lib/studio-agent/work /var/lib/studio-agent/.config
sudo chown -R studio-agent:studio-agent /var/lib/studio-agent
sudo chmod 0700 /var/lib/studio-agent
sudo groupadd -f miniapp-users && sudo usermod -aG miniapp-users "$USER"
```

Log out and back in (or `newgrp miniapp-users`) so the group takes effect.

## B. Service-owned secrets (owner types values once)

As the service identity (never as your login user, never via the agent):

```sh
sudo -u miniapp-studio tee /var/lib/miniapp-studio/secrets/secrets.env > /dev/null <<'EOF'
STUDIO_DATABASE_URL=<app-role-dsn>
STUDIO_OWNER_DATABASE_URL=<migration-role-dsn>
STUDIO_GATEWAY_ORG_SECRET=<random-32-bytes-hex>
OPENROUTER_API_KEY=<openrouter-key>
EOF
sudo chmod 0600 /var/lib/miniapp-studio/secrets/secrets.env
```

Verify permissions only (never print the file):

```sh
sudo stat -c '%U %a %n' /var/lib/miniapp-studio/secrets/secrets.env
# want: miniapp-studio 600 ...
```

## C. Owner-readable reference (inert — nothing loads it)

The control plane reads zero owner-tree paths, so there is no live
owner-side config file. `config.env` is a reference template only:

```sh
mkdir -p ~/.config/miniapp-studio && chmod 0700 ~/.config/miniapp-studio
studio config template --out ~/.config/miniapp-studio/config.env
```

No secret value may ever be added to this file; `config doctor` no
longer audits it (there is no `local.config-env` row) because the
service never reads it. (The deprecated "assemble a live config.env"
procedure was removed with the bootstrap-socket fix: the old
`--config` dependency crashed boot against the 0700 owner directory.)

## D. Delegation credential (CLI scope+audit token)

```sh
studio config token-issue --out ~/.config/miniapp-studio/operator-token.txt
chmod 0600 ~/.config/miniapp-studio/operator-token.txt
```

The CLI reads this file for delegated operations. It authorizes scoped,
audited, secret-free operations only (never human-only acts); see the 46.3
review §4 for why it cannot be an identity boundary. Recorded use is
audited server-side; rotate with `studio config token-rotate`.

## E. Agent launcher sudoers rule (RETIRED in Prompt48 Phase 4)

DELETED — do not install. Dispatch goes through the systemd template
unit + polkit rule below; the control plane runs with
`NoNewPrivileges=yes`, under which sudo cannot transition UIDs at
all. Bootstrap removes `/etc/sudoers.d/miniapp-studio` if present
and validates with `visudo -c`; the privileged doctor fails while
the retired drop-in exists (`sudo.no-sudoers` row).

## E2. Agent dispatch: template unit + polkit rule (verified)

The control plane dispatches agents by starting instances of a fixed
template unit; a narrow polkit rule authorizes only start/stop of
that exact template for the service identity. Bootstrap installs
both, hash-verified, byte-identical to the repo assets:

- `deploy/systemd/studio-agent-job@.service` →
  `/etc/systemd/system/studio-agent-job@.service` (0644)
- `deploy/polkit/10-miniapp-studio-agent.rules` →
  `/etc/polkit-1/rules.d/10-miniapp-studio-agent.rules` (0644)

The privileged doctor pass (`sudo.agent-unit`, `sudo.polkit-rule`
rows) re-verifies both byte for byte. The job id travels as the
instance id only; the job file lives in the 2730 spool; the agent
unit runs as `studio-agent` with its own `NoNewPrivileges=yes`.

## F. Systemd unit + sockets

Install the shipped unit (from the repo, reviewed before install).
Replace `OWNER_USERNAME` with your login name in `ExecStart` first:

```sh
sudo cp deploy/systemd/miniapp-studio.service /etc/systemd/system/
sudo cp deploy/systemd/studio-agent-job@.service /etc/systemd/system/
sudo cp deploy/polkit/10-miniapp-studio-agent.rules /etc/polkit-1/rules.d/
sudo systemctl daemon-reload
sudo systemctl enable --now miniapp-studio
```

The unit runs as `miniapp-studio`, creates `/run/miniapp-studio/` with
`control.sock` (group `miniapp-users`) and `inference.sock`
(peer-credential checked), and loads `secrets.env` once at startup.

## G. Verify (secret-safe audit)

```sh
studio config doctor        # store layout, modes, ownership, sudoers line
studio app preflight --app-id smoke --dir "$(pwd)" --target local
```

All rows ready (or honestly non-ready with remediations) and no value
displayed anywhere = done. From here on, no credential is ever re-supplied.

## H. Hosted (Fly) provisioning

```sh
fly apps create <studio-app>   # separate owner decision; live operation
fly secrets set -a <studio-app> STUDIO_DATABASE_URL=<dsn> STUDIO_OWNER_DATABASE_URL=<mdsn> STUDIO_GATEWAY_ORG_SECRET=<hex> OPENROUTER_API_KEY=<key>
# non-secrets via fly.toml [env] (STUDIO_FLY_ORG, STUDIO_LISTEN, STUDIO_DEFAULT_MODEL, ...)
fly deploy -a <studio-app>
fly secrets list -a <studio-app>   # names + digests only; values never shown
```

GitHub provider credentials are NOT set here — they live exclusively in
the Fly Connectors credential store.

## I. Rollback

- Local: `sudo systemctl disable --now miniapp-studio`; remove unit,
  sudoers drop-in, users, and `/var/lib/miniapp-studio` (documented
  commands in order); revoke the operator token server-side first.
- Fly: `fly secrets unset -a <app> <NAME>` per secret; destroy the app to
  remove the vault.
- Rotation (not rollback): re-enter one value (§B or `fly secrets set`),
  restart the service (`sudo systemctl restart miniapp-studio`; there is
  deliberately no hot reload — restart is the rotation mechanism),
  re-run §G. No spec, app, or prompt edits. Operator tokens rotate via
  `studio config token-rotate` + operators-file hash swap + restart.
