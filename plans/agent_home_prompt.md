# Architect prompt: bootstrap path-construction defect chain (agent-home mismatch)

## Live evidence (owner terminal, latest re-run)

All rows pass except one:

```
service.agent-user           FAIL
  detail: home //var/lib/studio-agent != /var/lib/studio-agent
```

Everything else is green: token, group, reachable, identity,
secrets-dir/file, operators-file, socket, socket-dir (0750).

## Failure chain this session (all from owner re-runs)

1. **Socket never appeared**: `serve-control --config /home/<owner>/...`
   crashed against the 0700 owner directory. Fixed by removing the
   `--config` dependency (control plane reads zero owner-tree paths).
2. **Socket EACCES**: unit `Group=miniapp-studio` stranded the 0770
   socket from the owner (member of `miniapp-users` only). Fixed with
   `Group=miniapp-users` + `service.socket-dir` audit row.
3. **ETXTBSY on reinstall**: `cp` over the running service binary.
   Fixed with stage + atomic rename.
4. **Now**: agent user's recorded home is `//var/lib/studio-agent`
   (double slash) vs the `--agent-home` default `/var/lib/studio-agent`.

## Candidate underlying problem (coding-agent read, needs confirmation)

`scripts/bootstrap.sh` builds paths by naive concatenation:

```sh
AGENT_HOME="$PREFIX/var/lib/studio-agent"   # PREFIX=/ -> //var/lib/studio-agent
```

The `//`-prefixed value leaks into **persistent state**: it was passed
to `useradd -d` at provisioning time, so `getent` now permanently
reports `//var/lib/studio-agent`. The auditor then exact-string-compares
it against the normalized `--agent-home` default and fails. (Linux
treats `//` as `/`, so functionally harmless — but the string lives in
/etc/passwd now.)

Each of the four failures is a different consumer tripping over
bootstrap-produced state (crash, permission, busy file, string
compare). The point fixes were correct individually, but there is no
normalization boundary between bootstrap path construction and
persistent/installed state, and no audit of what else already carries
`//` contamination (unit file? sudoers? operators paths? token paths?).

## Questions for the architect

1. **Fix-forward vs harden**: is the right scope (a) normalize-and-compare
   at the auditor (`filepath.Clean` both sides) plus a one-time
   `usermod -d` repair of the existing agent home, or (b) that plus a
   wholesale bootstrap path-construction fix (normalize PREFIX-derived
   paths at definition) with an audit of all persistent state for
   `//` contamination?
2. **Repair authority**: the `//` home is already in /etc/passwd from an
   earlier run. Is an owner-executed `usermod -d /var/lib/studio-agent
   studio-agent` (no data move, dir already correct) the accepted repair,
   or should the auditor tolerate the equivalent path permanently?
3. **Stop condition**: after this row goes green, is provisioning accepted,
   or is a further hardening pass required before the factory run (46.1 D–F)?
   The owner reports "going in circles" — what is the bounded end state?

## Constraints (unchanged)

- No secret values in chat/logs/transcripts; owner terminal for privileged ops.
- P1-4 live-mutation prohibition stays fail-closed.
- No commits without explicit ask.
- Credentials already provisioned must be preserved (no `--reset-secrets`).
