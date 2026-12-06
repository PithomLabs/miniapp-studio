# V2P0-10 O2 isolation-honesty matrix v1

Probe: `task vision:o2:spike` (read-only, values never
printed). Evidence: `plans/evidence/vision/p0-o2-v3.log`
(v1: bogus Neon hostname; v2: wrong metadata key; both kept).

Threat model: the user's coding agent runs as the SAME OS
user as Studio on the supported agent-host config.

## Matrix (every cell probed, none inferred)

| Resource | Probe | Result |
|---|---|---|
| Studio secret files (16: DSNs, tokens, keys, grants, operator creds) | Q1 open+read each | ALL READABLE (0600 self-owned is no barrier same-UID) |
| Studio config dir | Q2 writability | WRITABLE (agent can modify Studio config) |
| Repo working tree | Q2 writability | WRITABLE |
| /tmp | Q2 writability | WRITABLE |
| /etc, /usr/local/bin | Q2 writability | not writable (system dirs hold) |
| Neon bound endpoint (dns+tcp, no creds) | Q3 connect | TCP-OK (agent can reach Neon; +Q1 DSN = full DB access) |
| Sprites API (dns+tcp) | Q3 connect | TCP-OK |
| localhost Postgres | Q3 connect | refused (no local PG; Docker-on-demand only) |
| Studio process cmdlines | Q4 pgrep | VISIBLE incl. `--secrets`/`--operators` PATHS (locator for Q1 reads) |

## Verdict: what local config proves vs what needs Sprites

- PROVEN: a same-user local agent can read every Studio
  credential, reach Neon with the bound DSN, modify Studio
  config and the repo, and observe Studio process
  arguments. Local file modes prove NOTHING against the
  same-user agent. Any claim of local isolation would be
  false.
- CONSEQUENCE (decision rule v2.2 §20): whatever cannot
  be proven isolated does not receive credentials:
  1. Untrusted validation runs in disposable restricted
     sandboxes / Fly Builder Sprites from Phase 2 —
     never in the agent's shell with Studio credentials
     on disk beside it.
  2. Credential-touching provider ops stay in the Studio
     process behind `secrets/`/broker custody in ALL
     cases; agents receive capability-scoped,
     short-lived handles, never raw DSNs/tokens.
  3. Phase 3 deploy code is gated on this verdict (no
     deploy path may assume agent-host isolation).
- NEEDS SPRITES: evidence-producing untrusted execution
  (validators on agent-submitted code), any step whose
  compromise would leak credentials or cross tenants.
- STAYS LOCAL: Studio-owned deterministic checks over
  already-committed artifacts, owner-CLI ceremonies, and
  read-only framework MCP tools (no credentials cross).

No new mechanism is claimed. This spike's deliverable is
the honest matrix above: the local agent host is
convenient and completely unisolated, and phasing is
priced accordingly.
