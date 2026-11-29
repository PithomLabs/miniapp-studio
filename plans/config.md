# Config + default LLM + Sprite smoke plan

## Goal

Wire `plans/llm.md` into Studio CLI operations in three bounded pieces:
(1) `openrouter/free` as the default model everywhere a model is
needed but none is given; (2) a friction-free configuration setup
where required env is validated before the CLI runs, with secrets
on Fly secrets and plain config in env; (3) a minimal live Fly
Sprites smoke test (`hello world`) proving provision → exec →
destroy through our own adapter.

Non-goal: the full Hearth gateway-client Go port, brain pool,
tenant-bound connection resolution, and paid-call wiring (llm.md
§8–9) stay a separate follow-up.

## Success Criteria

- A build/agent run with no explicit model uses `openrouter/free`,
  visibly (logged/stored as the resolved model, not silent magic).
- `studio dev doctor` (or one config command) fails fast with an
  actionable message when any required variable/secret is missing,
  and passes clean on a correct setup — local and Fly-shaped.
- Every registry secret has a documented Fly destination
  (`fly secrets set` name); no secret requires a local-only
  `_FILE` path to boot on Fly.
- Owner-terminal smoke run provisions one Sprite, execs echo,
  asserts output, destroys the Sprite even on failure, and
  leaves a receipt. Fake-backed test covers the sequence.

## Approach

Reuse, don't invent: the `secrets` registry owns naming,
precedence, dotenv, and audits; `server/config.go` owns boot
validation; `fly.SpriteAdapter` owns live Sprite calls;
`tools/build.go validModelID` owns model-shape checks.

Key decisions:

- **D1 — Default `openrouter/free`, resolved at one choke
  point.** Verified live via the OpenRouter catalog API: the
  slug exists, price is 0/0, 200k context, tool calls
  supported. New `STUDIO_DEFAULT_MODEL` (config, static,
  default `openrouter/free`) in `StudioRegistry()`. One
  function (`models.ResolveOrDefault`, new tiny package or
  `tools`) applies it when build/agent input carries no
  model; CLI `--model` still overrides. Rejected: scattering
  `"openrouter/free"` literals at call sites (drift) and
  defaulting inside OpenCode config (outside Studio control).
- **D2 — Secrets/config split.** Secrets (`*_URL`, gateway
  secret, tokens, `OPENROUTER_API_KEY`) travel via Fly
  secrets on Fly (vault-encrypted, injected as env at boot
  on every Machine — verified in Fly docs) and via 0600
  files/env locally through `secrets.Load` precedence.
  Non-secret config stays plain env (Fly `[env]`/process
  env). New registry entries: `STUDIO_DEFAULT_MODEL`
  (config) and `OPENROUTER_API_KEY` (secret, no default —
  registration structurally forbids secret defaults).
- **D3 — Fail-fast setup UX.** Extend `dev doctor` (not a new
  command system) with a config gate: every required variable
  resolved-or-explained, secret files audited, model default
  shown, actionable per-item remediation. One command answers
  "can the CLI run here?".
- **D4 — Smoke through our adapter, owner-terminal live.**
  New `dev sprite-smoke` verb: unique sprite name, deferred
  destroy, exec `echo hello-world-<nonce>`, exact-output
  assert, secret-free receipt. Live run needs prior `sprite
  login` + token file (existing boundary); unit test scripts
  the sequence against `FakeSpriteManager`.

## Steps

1. **Registry + resolver.** Add the two registry entries;
   implement the default-resolution function; wire it into
   build.create/agent assignment and CLI `--model` fallback.
   Tests: default applied, override wins, shape validation
   rejects garbage, secret-with-default registration panics.
2. **Doctor gate.** Enumerate required vars per surface
   (serve/dev/smoke), audit secret files, print resolved
   model + remediation lines. Tests: missing-var matrix,
   loose-permission failure, green fixture.
3. **Fly mapping audit.** Table every registry entry →
   Fly secret name or `[env]`; prove boot works with pure
   env (no `_FILE`) via a test booting `server.Load` from
   env-only; document `fly secrets set` runbook lines.
4. **Smoke verb.** Implement `dev sprite-smoke` per D4 with
   fake-backed sequence test (provision/exec/output/destroy
   order, destroy-on-failure). Live execution: owner
   terminal only, separate GO.
5. **Docs.** Update `docs/secrets.md` inventory + add the
   runbook (local dotenv path, Fly path, smoke procedure).

## Validation Plan

- `go build ./...`, `go vet ./...`, focused suites
  (`secrets`, `tools`, `fly`, `cmd/studio`), then the
  serial DB gate where touched.
- Contract tests: default-model resolution matrix;
  doctor red/green fixtures; registry Fly-mapping
  completeness test (every secret entry mapped).
- Live (owner terminal, separate GO each): doctor green
  on the real checkout; smoke run with receipt; negative:
  smoke with bad token fails without orphaning a Sprite
  (list shows none afterwards).

## Risks / Open Questions

- Free-model rate limits / key requirements for `:free`
  slugs: not asserted — first live probe records them.
- `sprite login` session vs token-file auth for the smoke
  run: use whichever the owner terminal already has; the
  verb takes the token-file path (server convention).
- F35-08 (full `Registry.Load` routing) stays deferred;
  this plan only adds entries, no routing changes.

## Sources

- https://openrouter.ai/api/v1/models
- https://docs.fly.io/apps/secrets/
