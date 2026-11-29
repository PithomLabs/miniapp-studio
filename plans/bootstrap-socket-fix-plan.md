# Bootstrap Socket Fix Plan — serve-control must not depend on owner-private paths

## 0. Root cause (verified, not hypothesized)

Journal ground truth: `serve-control: config: open
/home/chaschel/.config/miniapp-studio/config.env: permission denied`,
restart counter ~299. The chain:

1. The systemd unit passes `--config /home/<owner>/.config/.../config.env`.
2. That tree is owner-private by design (`~/.config/miniapp-studio/` is
   0700 precisely so agents cannot read it).
3. The service runs as `miniapp-studio`, a different UID → `EACCES` at
   every boot → crash loop → no socket → doctor dial fails.
4. The socket-poll gate correctly reported this (it replaced the
   misleading `is-active` check for exactly this class of failure).

The deeper defect: serve-control consumed exactly ONE value from that
file (`STUDIO_SPRITES_TOKEN_FILE`), while the file's directory is
inaccessible by the security design. Depending on an owner-private path
from the service was wrong at design time; no permission tweak can fix
it without weakening the boundary (options considered and rejected:
traversable owner dirs, duplicated config copies that drift).

## 1. Fix design: remove the dependency, don't repair it

- serve-control derives the Fly token path as a sibling of its secrets
  file (`filepath.Dir(secrets) + "/fly-token"`), which bootstrap already
  guarantees. The `--config` flag is deleted (no dead surface).
- Bootstrap stops assembling `config.env`: nothing consumes it after
  this change (verified: token path was its only service-side consumer;
  CLI/dev flows use env and explicit flags). No replacement file.
- Doctor drops the `local.config-env` row (nothing to validate); all
  other rows unchanged.
- Unit asset drops the `--config` argument.
- Structural pin: a test asserts the shipped unit contains no `/home/`
  reference, so no owner-tree dependency can silently return.
- Existing stray `config.env` files are left in place, harmless
  (owner-readable non-secrets); documented as inert.

## 2. Files to change

- `cmd/studio/servecontrol.go`: remove `--config` flag + `loadServiceConfig`
  call path (keep the function? No — delete it; doctor does not use it...
  verify: doctor's local.config-env row calls it. Delete row + function
  together), derive token path from secrets dir in `connectorClientFrom`
  (signature change: takes secrets path, not map — or keep map and add
  derived default when the var is absent? Decide: map stays the input
  shape (tests), derivation helper `flyTokenPath(secretsPath)`; the map
  lookup is removed).
- `cmd/studio/configdoctor.go`: remove `local.config-env` row + `--config`
  flag (check other callers: bootstrap passes `--config` — remove there too).
- `scripts/bootstrap.sh`: delete config assembly block (keep reference
  template install? The reference `.env` already exists from 46.5; the
  bootstrap's template-to-config step goes away entirely), drop
  `--config` from doctor invocations, keep `OWNER_CONFIG` var only where
  still needed (token dir derivation — token path needs a home: derive
  from `getent` home directly, not via config path).
- `deploy/systemd/miniapp-studio.service`: remove `--config` argument.
- `docs/provisioning-runbook.md`: §C rewritten (no live config.env;
  reference template informational only); §G/doctor rows updated.
- `docs/secrets.md`: note serve-control's zero owner-tree reads.

## 3. Tests

- serve-control: token path derived from fixture secrets dir; boots with
  zero owner-tree references (assert via temp layout outside any home).
- Unit asset pin: no `/home/` in `ExecStart` (new test).
- Doctor: row set updated; existing doctor tests adjusted (remove
  config-path fixtures where they asserted the row).
- Script sim: assert NO `config.env` is created; re-run idempotency
  preserved; existing sentinel/transcript assertions unchanged.
- Full gates: gofmt, vet, build, entire suite.

## 4. Owner recovery (after implementation, before re-run)

One idempotent re-run repairs the service with zero credential
re-entry. Current live state (valid secrets + token + operators +
assets; service crash-looping on the bad `--config` path) is preserved
at every step:

1. Detect + validate existing service-owned secrets (`validate-secrets`
   over the live file; names only, values never leave the service).
2. Valid + complete inventory → skip collection entirely (log "kept").
3. `fly-token`, operator token file, and operator hashes preserved
   untouched; no value is read into any agent-accessible process at any
   step (re-derivation paths stay dormant when state is healthy).
4. Reinstall the corrected systemd unit (no `--config`), daemon-reload,
   restart the service.
5. Verify: socket poll + owner doctor pass + privileged doctor pass,
   all green.
6. `--reset-secrets` is never invoked and no rotation occurs as part of
   recovery. The stray owner-readable `config.env` stays inert in place
   (documented; may be deleted by hand or left alone).

This behavior is proven by the re-run idempotency simulation test
(extended to assert keep/present/skip messages and zero secret prompts).

## 5. Acceptance

- [ ] serve-control reads zero owner-tree paths (unit pin test).
- [ ] Bootstrap completes end-to-end in simulation with no config.env.
- [ ] Doctor suite green (row set updated, no orphans).
- [ ] Full gates green; P1-4 suites untouched and passing.
- [ ] Docs consistent (runbook §C, secrets.md, evidence note).
- [ ] No live provisioning by the agent; owner re-runs when approved.

## 6. Boundaries

No new flags that reintroduce owner-tree reads. No permission-weakening
anywhere (0700s stay). No Fly operations, secret access, or commits.
Implementation awaits explicit GO.
