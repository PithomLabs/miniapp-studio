# Hearth Deployment to Fly Sprites — Technical Writeup

Goal: adopt a secure deployment strategy for Miniapp Studio to
Fly Sprites, reusing Hearth's proven mechanisms. Source tree:
`/home/chaschel/Documents/go/Hearth-main` (Python app, no
`fly.toml`, no Machines API, no containers).

## 1. Deployment architecture

Hearth treats a Fly Sprite as a persistent Linux host, not an
orchestrated workload. There is no image build, no registry,
and no `flyctl`. The deploy unit is a **git archive tarball**
shipped over the Sprite exec channel and installed by a
versioned release script that already lives on the Sprite.

Trust root: the `sprite` CLI authenticated with a
`SPRITES_TOKEN` org token (CI secret). All remote effects go
through `sprite exec` / `sprite-env services` — no SSH, no
agent on the Sprite beyond the platform tooling.

## 2. Pipeline step by step

**CI gate** (`.github/workflows/deploy.yml`, push to main
only, `hearth-deploy` concurrency group, no cancel):
test → browser-smoke → deploy. Deploy installs the Sprite
CLI from `https://sprites.dev/install.sh`, runs
`sprite auth setup --token`, then `scripts/deploy.sh`.
(A second workflow, `deploy-my-sprite.yml`, allows manual
dispatch to any named Sprite/org for previews.)

**`scripts/deploy.sh`** (runs on the runner):
1. Resolves org/name from `HEARTH_SPRITE_ORG` /
   `HEARTH_SPRITE_NAME` (default `hearth`).
2. Pins the exact commit (`git rev-parse HEAD`) and reads
   the install script **at that commit**
   (`git show $commit:scripts/install-sprite.sh`), so the
   installer always matches the bundle it installs.
3. Discovers the Sprite URL via `sprite info` and validates
   it against `^https://[a-z0-9-]+\.sprites\.app/?$`.
4. Streams `git archive <commit> <allowlisted paths>` through
   `gzip -n` into `sprite exec --http-post --no-port-forward
   --stdin … -- bash -c "$remote_script" … <url> <commit>`.
   Only tracked runtime paths ship (app, web, memory,
   configs, requirements, two scripts).

**`scripts/install-sprite.sh`** (runs on the Sprite):
1. Validates the commit is a 40-char SHA; `umask 077`.
2. Stages into `~/hearth/releases/.incoming.*`, records the
   public URL, hashes the bundle (`sha256sum`), unpacks to
   `~/hearth/releases/<commit>-<bundle-sha>` (skipped if the
   identical release already exists), stamps `.deployed-commit`.
3. Ensures `~/hearth/.venv`, reinstalls pip deps **only when
   requirements.txt changed** (compares against a stamped copy).
4. Atomically swaps the `~/hearth/current` symlink
   (`ln -s` + `mv -T`).
5. Creates or restarts `sprite-env services`: `scheduler`
   (no ports) and `web` (`--http-port 8080`), both execing
   `current/scripts/run-service.sh <name>`.
6. Health-gates the deploy: 30× polls `GET /health` on
   loopback and requires `ok == true`, checkpoints mode,
   **and** `version == <deployed commit>`; otherwise fails.

**Rollback** is implicit: releases are immutable and
content-addressed, and `current` is one atomic symlink —
re-pointing (or redeploying an older commit) restores the
prior release. No migration story exists (file-backed store).

## 3. Runtime layout on the Sprite

```
~/hearth/
  current -> releases/<commit>-<sha256>/   # atomic switch
  releases/                                # immutable history
  .venv/                                   # isolated deps
  data/                                    # HEARTH_DATA_DIR (state)
  config/                                  # public-url, fonts, *.local.json
```

`run-service.sh` sets `HEARTH_DATA_DIR`, `PYTHONDONTWRITEBYTECODE`,
font path, and connector/share config paths, then execs
`python -m hearth.server --host 0.0.0.0 --port 8080`
(`--host 0.0.0.0` overrides the 127.0.0.1 default) or
`python -m hearth.scheduler`.

## 4. Services and exposure

- `web`: HTTP on 8080, exposed through the Sprite's private
  `*.sprites.app` URL. The app performs **no login/session
  auth of its own**; reachability control is delegated to
  Sprite platform HTTP authentication (callers present
  `Authorization: Bearer $SPRITE_API_TOKEN`, as `wake.sh`
  does). In-app: Origin + Fetch-Metadata checks on browser
  writes, per-route tick token on the scheduler endpoint.
- `scheduler`: no ports; driven by `wake.sh` (HTTPS tick or
  in-Sprite loopback POST with a token file).
- A second Sprite (`hearth-pages`) hosts approved public
  Page snapshots, provisioned by `deploy-pages-share.sh` —
  public content is physically separated from the private
  workspace Sprite.

## 5. Secrets and identity model

- CI holds one secret: `SPRITES_TOKEN` (org token). No app
  credentials in the repo; runtime settings/data are
  git-ignored; connector credentials stay with Fly and are
  injected by the Sprites connectors gateway the app calls.
- Scheduler tick uses a dedicated `X-Hearth-Tick-Token`
  (constant-time compare); token files live under
  `~/hearth/data` with restrictive umask.
- Release identity = git commit SHA, verified end to end
  (bundle → stamp → `/health` → CI success).

## 6. Security properties and known gaps

Strengths: exact-commit reproducibility; installer/bundle
version lock; atomic switch; content-addressed immutable
releases; commit-verified health gate; secrets out of repo
and logs; serial deploys (concurrency group); signed-out
edge-authorization tests.

Gaps (carried from the Web UI assessment): no app-level
authentication — a reachable Sprite URL without platform
auth is total access; `--host 0.0.0.0` inside the Sprite
assumes the edge enforces auth; `curl | sh` toolchain
install in CI; Markdown renderer unaudited for XSS.

## 7. Miniapp Studio today (gap)

Studio has the primitives but no deployment path: Go SDK
wrappers around sprites-go v0.2.2 (`fly/`: connectors,
lifecycle, sprites + fakes/parity tests), Taskfile dev
tasks, and extensive Neon/DB evidence discipline — but no
Sprite deploy automation, release layout, service
supervision, or health-gated promotion.

## 8. Adoption recommendations for Studio

1. **Mirror the release model, adapted to Go**: `git archive`
   at pinned commit (or `go build` artifact + manifest)
   shipped via `sprite exec --stdin`; `~/studio/releases/
   <commit>-<sha256>` + atomic `current` symlink; health
   endpoint asserting served commit + migration version.
2. **Reuse Studio's existing strengths instead of Hearth's
   gaps**: keep Neon migrations (never file-backed state
   for authoritative data); extend the parity/grant-mirror
   tests to the deploy path; record per-deploy evidence
   (commit, bundle hash, migration version, health proof).
3. **Close the auth gap Hearth accepts**: do not rely
   solely on Sprite-edge auth — add Studio session auth
   (already exists server-side) on every UI/API route, and
   fail closed when edge identity is absent. Treat the
   Sprite URL as one layer, not the boundary.
4. **Services via `sprite-env services`** following the
   scheduler/web split (worker + API/UI), with
   `--http-port` only on the UI service and loopback-only
   internal endpoints.
5. **CI shape**: keep Studio's gates (build/vet/unit/race/
   parity), then a serial deploy job keyed off a
   `SPRITES_TOKEN`-style secret, pinned installer commit,
   and commit-verified health check. Keep a manual-dispatch
   preview workflow with strict name validation.
6. **Secrets**: adopt the proven rules — files/env only,
   never flags or logs; 0600 + 0700 dirs; connector
   credentials via the Sprites gateway, never in the repo.
7. **Rollback/runbook**: immutable releases make rollback
   a re-point + restart; document the drill including
   migration downgrade policy (Studio has real migrations;
   Hearth does not — this is the main net-new design item).

## 9. Open owner decisions

- Whether Studio's first Sprite target is staging/preview
  only, or production-capable from day one.
- App-level auth requirement for the Sprite-hosted UI
  (recommended: mandatory, per §8.3).
- Migration downgrade/rollback policy for release re-points.
- Org/token ownership for the deploy secret and Sprite
  inventory (private workspace vs public snapshot split).
