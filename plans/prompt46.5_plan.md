# Prompt46.5 Plan — Reference .env Template + Per-Environment Resolution

Owner directive (Q8/Q9, both recommended options confirmed): prepopulate
`~/.config/miniapp-studio/.env` for **reference only**, generated from the
secrets registry; runtime code resolves actual values per environment
(Fly boot env when hosted, service-owned store locally). The 46.2 local
service boundary stands; Fly-hosted Studio remains a future milestone,
not this task.

## 0. Binding constraints

- The reference file carries **names, placeholders, real config defaults,
  and comments only** — never secret values. Placeholders are obviously
  inert (`<set-via-bootstrap>`), never value-shaped.
- The registry is the single source of truth: the template is generated,
  never hand-maintained, so it cannot drift.
- No loader may ever auto-discover the reference file as a value source.
  Verified: all dotenv loading today takes explicit `--dotenv` paths;
  serve-control takes explicit `--secrets`/`--config` paths. This task
  pins that property with tests; it changes no discovery behavior.

## 1. Work items

### 1. `studio config template` command

- Renders the full registry (sorted keys, deterministic bytes) to stdout
  or `--out PATH` (default: `~/.config/miniapp-studio/.env`).
- Format per entry: comment line (`# <NAME> — <secret|config>,
  <rotation>; <note>`) + `NAME=<placeholder-or-default>`; secret entries
  get `<set-via-bootstrap>`; config entries get their real defaults;
  header states REFERENCE ONLY + points at the bootstrap/rotation docs.
- The generator reads registry *metadata* only — it never calls `Load`,
  so values cannot leak even if the environment holds them (asserted).
- Safe to invoke agent-side (output is value-free by construction).

### 2. Per-environment resolution confirmation (audit + close gaps)

- Hosted shape: `TestLoadEnvOnlyBoot` (exists) proves every secret boots
  from pure env; extend to assert the full 14-variable registry if it
  doesn't already.
- Local service shape: serve-control loaders (covered by Slice 4 tests);
  add a boot-equivalence test: same required set resolves from
  secrets.env + config.env files.
- Negative: reference `.env` content fed to either loader path yields
  either refusal or placeholder values that fail closed downstream —
  never silently accepted as real configuration. (Placeholders contain
  `<...>` markers; any consumer attempting use gets an visibly bogus
  value, and provisioning-gated flows refuse before that.)
- Close any gap found; none is expected beyond test coverage.

### 3. Docs + install

- Write the reference file to `~/.config/miniapp-studio/.env` via the
  new command (agent-executable: output is value-free).
- Update `docs/secrets.md` (template generation + reference-file role)
  and the runbook (point §C at the template as the inventory view).

## 2. Test strategy

- Determinism: byte-identical output across runs (sorted keys, no
  timestamps; generator version stamp only).
- Value-freedom: with secret-shaped values planted in env, output
  contains none of them (sentinel sweep).
- Completeness: every registry name appears exactly once; secrets get
  placeholders, configs get real defaults.
- Non-discovery: no default/discovery code path references the
  reference file (grep-pinned test over the loader call sites + the
  negative feed test in §1.2).
- Full gates: gofmt, vet, build, affected + full suite.

## 3. Acceptance

- [ ] `studio config template` implemented, tested, deterministic.
- [ ] `~/.config/miniapp-studio/.env` written from it (reference only).
- [ ] Boot-equivalence proven for env-shape and file-shape resolution.
- [ ] Negative feed test proves placeholders can't silently configure.
- [ ] Docs updated; full suite green; no live ops, no secrets touched.

## 4. Boundaries

No registry changes anticipated (additive only if the audit finds a
gap). No discovery-behavior changes. No Fly operations. No commits
without explicit authorization. The local service-user boundary and all
Amendment A/B invariants are untouched.
