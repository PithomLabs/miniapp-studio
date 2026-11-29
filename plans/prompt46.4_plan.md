# Prompt46.4 Plan — One-Command Bootstrap (Supersedes Manual Provisioning)

Owner directive: no multi-step sudo handoff saga. One-time entry, then the
agent takes it from there. This plan delivers that UX **without** weakening
the 46.2/46.3 security architecture.

## 0. Non-negotiable (carried from the 46.3 verdict)

A persistent `~/.config/miniapp-studio/.env` holding secret values is
agent-readable by construction (same UID) and therefore **rejected as a
secret store** — no plan can make it otherwise. What this plan changes is
the *procedure*, not the boundary:

- Secrets are **typed once** into a single owner-run bootstrap command and
  written **directly** to service-owned storage. They never rest in an
  owner-readable file, argv, env, log, or chat transcript.
- `~/.config/miniapp-studio/` keeps holding only non-secrets (`config.env`,
  token *file reference*), which the agent may read freely.
- Everything after bootstrap is agent-operable with zero handoffs (the
  already-built delegation: preflight, generate, doctor, status).

## 1. Design: `sudo studio config bootstrap`

One command replacing runbook §A–§G. Runs as root (via owner sudo), so its
process memory and all files it writes are outside agent reach.

**Phases (all idempotent; safe to re-run):**

1. **Preflight self-check.** OS prerequisites (systemd, sudo, useradd);
   refuse on anything unexpected with exact remediation.
2. **Identities + directories.** Create `miniapp-studio` / `studio-agent`
   users (locked agent password), `/var/lib/miniapp-studio/secrets`
   (0700, service-owned), spool (0750), agent home (0700, agent-owned),
   `miniapp-users` group + owner membership note. Skip anything already
   correct; report each action taken vs already-present.
3. **Secret entry.** For each registry secret, prompt on stdin with echo
   disabled (`x/term.ReadPassword`, already a dependency), twice for
   confirmation on first entry; validate non-empty; write directly to
   service-owned `secrets.env` (0600, tmp+rename) — values exist only in
   bootstrap memory and the service file. Registry-driven: adding a future
   secret automatically adds its prompt.
4. **Owner config.** Write `~/.config/miniapp-studio/config.env`
   (non-secrets only; secret names refused structurally) from flags with
   sane defaults, showing every value being written (all non-secret).
5. **Assets, reviewed then installed.** Print the exact systemd unit and
   sudoers content with SHA-256 hashes, require typed `install` to proceed,
   then copy to `/etc/systemd/system` + `/etc/sudoers.d`, `chmod 0440`,
   `visudo -c`, `daemon-reload`, `enable --now`. Any hash drift vs the
   reviewed repo copies aborts before touching the system.
6. **Token + operators.** Mint the operator delegation token into the
   owner path (0600, no-clobber — reuses `token-issue` logic), append its
   hash to the service operators file, restart the service.
7. **Full verification.** Run the complete doctor suite in-process
   (including sudo-gated rows: sudoers line, agent home) and print the
   summary. Non-zero exit unless every row passes. This replaces the
   manual "run doctor twice" step.

**Explicitly out of scope:** Fly app creation + hosted secrets (runbook §H
unchanged — separate live-infra decision); destructive reset (runbook §I
retained as the documented manual procedure).

## 2. Supporting changes

- `studio config rotate <NAME>`: single-value re-entry (same stdin
  discipline) + service restart + verification. Covers registry secrets
  and the operator token (hash swap included). No spec/app/prompt edits.
- Doctor gains no new surface: bootstrap calls the existing
  row-collectors internally (reuse, don't fork).
- Assets gain embedded SHA-256 pins verified pre-install
  (`deploy/systemd/`, `deploy/sudoers/` + a pin file or const block).

## 3. Test strategy (fake-backed; no privilege, no live calls)

- Prompt→writer flow with injected stdin/stdout and a temp service root:
  values land only in the service file (assert by content scan of every
  other artifact: owner config, logs, stdout transcript).
- Idempotency: second run reports all-present, changes nothing.
- Refusals: secret name in config scope, hash drift in assets, missing
  prerequisite, non-terminal stdin (bootstrap requires a TTY — agents and
  pipes cannot drive secret entry; assert refusal).
- Rotation: old hash rejected, new accepted, specs untouched (reuse the
  Slice 5 rotation tests).
- Sentinel sweep: planted secret-shaped values must appear in exactly one
  place (the service file) and nowhere else.

## 4. Verification mapping

| Claim | Proof |
|---|---|
| Owner runs one command, types values once | Bootstrap flow test + documented transcript shape |
| No owner-readable secret file ever exists | Filesystem assertion in tests; doctor row in production |
| Agent operates afterwards with zero handoffs | Delegated preflight/generate/doctor against a bootstrapped fixture service |
| Values never in chat/logs/args/env | Sentinel sweeps (stdin values → file only; stdout fingerprint-only) |
| Boundaries intact | Full suite + P1-4 refusal + Amendment A/B acceptance tests unchanged |

## 5. Acceptance

- [ ] `sudo studio config bootstrap` implements §1 end-to-end with tests green.
- [ ] `studio config rotate` implemented + tested.
- [ ] Runbook §A–§G replaced by the single command (runbook retained for
      Fly §H, rollback §I, and reference).
- [ ] Full gates green; no live ops during implementation.
- [ ] Owner executes the single bootstrap; agent resumes the factory run
      with zero further credential interaction.

## 6. Boundaries

No persistent owner-readable secret store (rejected by design, not
deferred). No weakening of Amendments A/B, P1-4, or the delegation
credential caveats. No live provisioning by the agent; the owner still
types values into their own terminal — exactly once, into exactly one
command. No commits without explicit authorization.
