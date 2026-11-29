# S0 evidence — prompt41 reconciliation + availability + pins

## Connector availability (primary sources, inspected this run)

- **Box: AVAILABLE.** [Fly changelog 2026-11-12](https://fly.io/changelog/more-sprites-connectors-nebius-box-and-nscale/):
  "The Box connector allows your sprite to manage files in a Box
  account including downloading those files to your sprite."
  Corroborated by community use (Hacksgiving agent; Hearth
  reading Box file version history via the connector).
- **GitHub/Slack: AVAILABLE (OAuth).** [Connectors page](https://fly.io/connectors/):
  "OAuth providers like GitHub and Slack go through the normal
  authorize-and-grant flow." Pushover also confirmed via
  community connectors changelog.
- Credentials never enter the Sprite: connector injects per
  request; control plane holds the secret (same page). This
  matches prompt41 §6E and our broker stance.

**Decision: invoice-review golden path via Box proceeds.**
GitHub CI incident remains the fallback per prompt41's rule.
No live connector calls were made; live verification is an
owner-gated S7/S8 item.

## Hearth recheck (`plans/hearth.md`, 178 lines)

Adopt claims verified at lines 48-72 (immutable
`releases/<commit>-<sha>/`, atomic `current` switch), 110-117
(release identity = commit SHA, commit-verified health gate,
serialized deploys, secrets out of repo). Weakness claims
verified at lines 124-125 (edge-auth assumption, `curl | sh`
toolchain install, unaudited Markdown renderer) and line 66
(no migration story — file-backed store). Prompt41 §6 is a
faithful reading; D4 stands as written.

## Pins (recorded, not changed)

- Go toolchain: 1.27.3 (`go.mod`)
- Framework: `miniapp v0.0.0-20261123181255-73351a801fc5`
  (provisional pin 73351a8, unchanged)
- DBOS Go SDK: v1.9.0 (unchanged)
- sprites-go: v0.2.2 (unchanged)
- OpenCode plugin: `f63a85a7da9fa2f42b21877ab58b35d18ccaa682`
  (per live runbook; D6 hold-pins)
- Checkout: `19cdea3` + untracked prompt41 planning files only
  (no code changes in S0)

## Owner-gated live checks (enumerated, none executed)

1. Box connector live read (invoice folder list) — S7/S8.
2. Sprite provisioning + Hearth-layout deploy + health gate —
   S7 (requires D3 ceremony demo first, per approval gate).
3. GitHub fallback live read — only if Box fails live.
4. Full serial DB suite at S8 (untouched packages excluded
   per efficiency rule; new-code packages included).

## S0 verdict

GO for S1. No blockers, no scope changes, no pin changes.
