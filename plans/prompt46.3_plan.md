# Prompt46.3 Plan — Secret Store Review (Prerequisite to 46.2)

Investigation-and-design task producing
`plans/prompt46.3_secret_storage_review.md`. Zero source modifications.
This plan consolidates prompt46.3 with the 46.1/46.2 sequence: the review's
same-UID verdict gates 46.2 Slice 3 (delegation credential shape) and settles
the dependency behind 46.2 Q5. It does not gate the 46.1 factory run, which
proceeds on prepared handoffs if needed.

## 0. Position in sequence

```
46.3 review (this task, read-only)
  └─ same-UID verdict ──► gates 46.2 Slice 3 design (operator-token-file
      acceptability) and answers 46.2 Q5's dependency
46.1 factory run proceeds independently on Q1–Q3 handoffs if required
```

## 1. Researched baseline (verify, don't redo)

Pre-filled facts for execution to confirm during the audit:

- `secrets/` API: `ParseDotEnv` (strict subset), `OpenSecure`/`ReadSecureFile`
  (O_NOFOLLOW, regular-file, 0600-or-stricter, no TOCTOU; parent-dir swap
  explicitly out of scope), `Load`/`Provenance` (flag→env→`_FILE`→dotenv→
  default, multi-source fails closed), `LoadDotEnvFile`,
  `MaterializeForChildren`, `CheckFileMode`.
- `docs/secrets.md` + `docs/broker.md` exist; `docs/provisioning-runbook.md`
  absent (46.2 not executed). Registry holds 13 variables (4 secrets:
  DB URLs, gateway secret, OpenRouter key; rest config/file-paths).
- `hostexec.service` is a **systemd user unit**: same UID as owner/agent.
  Its hardening constrains the broker process; it provides
  capability-narrowing, **not** same-UID secret isolation. The review must
  not cite it as an isolation boundary.
- `~/.config/miniapp-studio/` already exists with live 0600 files
  (`dev.dsn`, `app-role.pw`, login/miniapp/operators JSON). Names listed
  only; contents never read. The migration strategy (§I5) must account
  for these files.
- Server sessions live in `server/` (`server.go` + `login.go`
  token-hash→tenant-session); execution traces the full session lifecycle.
- No Fly deployment exists (no `fly.toml`); Fly-side claims verify against
  official docs only, never against a live app.

## 2. Investigation phases (map to the 12 review sections)

### I1 — Architecture audit (review §1–2)

1. Trace every item in prompt46.3 §1: registry/parser/loader/audit,
   secrets + broker docs, server boot, `models.Resolve`,
   `MaterializeForChildren`, login/session lifecycle, hostexec boundary,
   46.2 plans, Fly assumptions.
2. Emit the complete settings inventory with the required 4-way
   classification (secret / non-secret config / provider-managed /
   short-lived delegation). Prove no duplicate sources; flag any variable
   whose current `Consumers`/`Sensitivity` is wrong (evidence, not edits).

### I2 — Local storage model (review §3)

Evaluate `~/.config/miniapp-studio/.env` against each §2 bullet:

1. Reuse verdicts: strict parser, `OpenSecure`/`CheckFileMode` (yes/no +
   gaps, e.g. parent-dir attestation, atomic-update helper absence).
2. Directory/file ownership + 0700/0600 requirements; symlink/traversal
   protections already present vs missing.
3. Atomic creation/rotation, concurrent CLI access, backup/recovery notes.
4. Auto-discovery design (how bootstrap + every CLI invocation finds the
   store without repeated `_FILE` paths) and one-`.env` vs
   `secrets.env`+`config.env` recommendation with reasoning.

### I3 — Same-UID threat analysis (review §4–5; the core verdict)

1. Formalize the adversary: same-UID agent reads any 0600 file, inspects
   own-process `/proc` entries and environments, drives PTYs, reinvokes
   the CLI. State plainly that 0600 ≠ isolation.
2. Evaluate each candidate boundary on evidence, not preference:
   (a) separate-OS-identity Studio service owning the secret dir + narrow
   authenticated local interface (socket/file ACLs); (b) kernel/session
   keyring; (c) Secret Service / libsecret; (d) scoped short-lived
   delegation tokens with audit + rotation, accepting the documented file
   residual; (e) TPM-backed sealing (likely disproportionate — say so if
   so). Include practical requirements (owner setup steps, systemd system
   vs user units, failure modes) and what each option does/doesn't stop.
3. Apply the same analysis to the one-time operator token file: state
   whether it is protectable in each option.
4. Deliver the binary verdict the milestone depends on: does the proposed
   `.env` model satisfy the threat model, and if not, what is the smallest
   change that does — without inventing an unnecessary auth framework.

### I4 — Fly parity + provider ownership (review §6–7)

1. Deterministic `StudioRegistry → local → Fly` mapping table: secrets→Fly
   Secrets, config→Fly `[env]`, GitHub credentials exclusively in the
   Connectors store, no Studio↔Connectors duplication.
2. Verify each Fly behavior claim against official Fly documentation
   (public docs fetch; no API calls, no secrets — see §4 Q7).
3. State the `.env` non-upload rule and the individual-value injection
   mechanism for the trusted runtime.

### I5 — Workflows, CLI, migration (review §8–10)

1. Bootstrap/rotation workflow design (owner enters values once through a
   secure local mechanism, never chat; rotation touches neither specs nor
   prompts).
2. CLI recommendation on `studio config init/doctor/status` (adopt/adapt/
   reject with reasons; must not fork the existing doctor/contract system).
3. Migration strategy from today's state: env vars, `--dotenv` flags, and
   the existing live `~/.config/miniapp-studio/` files — ordered,
   reversible where possible, with a state check before/after.

### I6 — Residuals + sequence (review §11–12)

Honest limitations/residual risks of the recommended design, and the
recommended implementation sequence feeding 46.2 (what 46.2 Slice 3 may
assume, what stays open).

## 3. Method rules (prompt46.3 §8)

- Read-only: no source modifications; verify at the end (`git status` shows
  no source diffs; only the review file is added). The review file itself
  is the sole permitted write.
- Names only, never contents, for any real secret-bearing file; sentinel
  values if any command needs a placeholder.
- No Fly secret changes/provisioning, no live API calls, no credentials in
  the report, no commits/pushes. Prompt43/45 boundaries and P1-4 intact.
- Do not approve `.env` for convenience; the verdict must follow the threat
  analysis, including a negative verdict with a concrete alternative if
  warranted.

## 4. Questions

1. **Q7 — Docs verification scope.** §4 requires verifying Fly behavior
   against official docs while §8 forbids live API calls. Confirm that
   fetching public Fly documentation pages (read-only, no credentials, no
   API endpoints) is in-bounds [recommended: yes — otherwise §4 is
   unverifiable]. If no, the review will mark Fly claims as
   docs-unverified with exact citations to check.
2. 46.2 Q4–Q6 remain open and are unaffected by this task; 46.3 answers the
   dependency behind Q5 but does not itself need Q4–Q6.

## 5. Acceptance

- [ ] `plans/prompt46.3_secret_storage_review.md` complete (12 sections).
- [ ] Binary same-UID verdict with evidence (does `.env` satisfy the model?).
- [ ] Trusted-boundary recommendation settling 46.2 Slice 3's dependency.
- [ ] Fly mapping + provider ownership + migration + CLI recommendations.
- [ ] Zero source diffs; zero secret values touched, shown, or stored.
