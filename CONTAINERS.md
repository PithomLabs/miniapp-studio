# CONTAINERS.md — Reclaiming Disk Space from Local Test Containers

Operational guide for recovering disk space after local development/testing
and for keeping test-container growth disciplined. This document supplements
[`AGENTS_CONTAINER.md`](AGENTS_CONTAINER.md) (the ownership/cleanup contract);
it does not replace it. Where the two disagree, `AGENTS_CONTAINER.md` and the
lifecycle code (`internal/testlifecycle`) govern.

## Incident baseline (measured, 2026-12-11)

- Root filesystem: 232G total, **209G used, 12G free (95%)**.
- `sudo du -sh /var/lib/docker` → **90G** — Docker alone was ~43% of all disk.
- Home directory measured 94G total; `~/.cache/go-build` alone 6.7G;
  evidence transcripts (`plans/evidence/test-overhaul/`) only 110M.
- Recovery by the Tier 1–2 prune sequence below reported
  **98.25GB reclaimed** (Docker's accounting counts shared layers across
  images/build cache, so the figure can exceed the raw `/var/lib/docker`
  delta — verify with `df -h /` before/after, not prune output alone).

Root cause: test lanes correctly remove their *containers*, but nothing
evicts **images and build cache** by default. Months of PG18 lanes
(`dev:test`, `runtime:test:db`, kernel DB lanes, template builds) silently
accumulated dangling images, superseded digest pins, alternate image tags
from ad-hoc probes, and builder-cache layers in `/var/lib/docker/overlay2`
and buildkit storage.

## Tier 0 — Measure before deleting anything

```bash
df -h /                              # free-space baseline
docker system df -v                  # TOTAL/ACTIVE/SIZE/RECLAIMABLE per category
sudo du -sh /var/lib/docker/* | sort -h
docker ps -a                         # what is actually running/stopped
docker volume ls                     # know your volumes BEFORE any volume prune
```

Record the before-numbers. Every reclaim run should end with the same
commands to prove what was recovered.

## Tier 1 — Canonical safe reclaim (containers, owner-verified)

This is the default path. It removes only managed containers whose recorded
owner is positively verified dead (see `AGENTS_CONTAINER.md` §1–§5):

```bash
task dev:test:prune                  # safe prune: dead-owner containers only
df -h /
```

Properties to rely on: prints removed/kept/failed accounting with reasons;
live, unknown, foreign, and `--keep` containers survive; unlabeled/foreign
containers (e.g. a personal `bmark-pg`) are never touched by inference.

Force mode (`task dev:test:prune -- --force`) additionally removes *live*
managed containers and legacy prefix resources. It is an explicit operator
decision only — never in CI, never in ordinary gates, and never against a
container whose owner you have not identified.

## Tier 2 — Docker storage reclaim (images + build cache)

Run after Tier 1, in this order, checking `df -h /` between steps:

```bash
docker builder prune -f                          # build cache — usually the biggest win
docker image prune -f                            # dangling images only
docker container prune -f                        # stopped containers only (running ones safe)
docker volume prune -f                           # ONLY after `docker volume ls` review:
                                                 # confirm no needed volume is orphaned
```

Escalation (only if still short):

```bash
docker image prune -a -f                         # all unused images; next test run re-pulls
                                                 # the pinned PG18 digest (one-time cost)
go clean -cache                                  # ~6.7G typical; next builds recompile
go clean -modcache                               # module cache; re-download on next build
```

Hard rules:

- **Never** `rm -rf` anything under `/var/lib/docker` — let Docker own its
  graph metadata; manual deletion corrupts the image/container store.
- **Never** blind `docker rm -f <name>` (see §7 of `AGENTS_CONTAINER.md`).
  Remove by recorded container ID, through the lane's own cleanup, or via
  safe prune classification.
- **Volumes are data.** Volume prune deletes anonymous volumes of removed
  containers and unused named volumes. Check `docker volume ls` and
  `docker volume inspect <name>` first; a running foreign container's
  volume is in use and safe, a stopped one's may look unused but matter.
  Plain `docker volume prune -f` removes only *anonymous* volumes;
  `--all` also removes unused *named* volumes — including other projects'
  (`goclaw_*`, `onecli_*`, …) if their containers are not running. Use
  `--all` only when reclaiming maximally and the named-volume list has
  been reviewed.
- **Test containers must reap their volumes.** A PG18 test container's
  anonymous PGDATA volume (~75MB) orphans on every run if removal is
  `docker rm -f` without `-v` — 141 orphaned volumes (10.8GB) accumulated
  in one session stretch. All repo lanes now remove with `rm -fv`
  (`sweepRm` in `cmd/studio/devtestreap.go`, `scripts/runtime/test-db.sh`
  trap cleanup): anonymous volumes die with the container, named volumes
  and `--keep` debug containers are unaffected. Verify after a lane run:
  `docker volume ls | wc -l` must not grow.

## Tier 3 — Repo-local growth (small today, unbounded tomorrow)

- **Gate transcripts:** every `dev:test` run writes a `localgate-*` dir under
  `plans/evidence/test-overhaul/`. Raw `go-test.jsonl` streams are **archived
  outside Git** (owner retention decision 2026-12-12,
  `plans/evidence/test-overhaul/evidence-retention-v1.log`): tar each run
  (jsonl + proof copy) into
  `~/Documents/go/miniapp-studio-evidence-archive/test-overhaul/`, append the
  manifest entry, verify SHA-256, then delete the worktree jsonl (now
  gitignored). `proof.json` records and summaries stay in Git append-only.
  Pre-decision local runs older than the archive's coverage may be deleted
  only after the same archive+verify step.
- **`go build` cache:** grows with `-race` test builds. Monthly
  `go clean -cache` (Tier 2) bounds it; `du -sh ~/.cache/go-build` to check.
- **`/tmp` probe leftovers:** clear stale probe files/dirs older than a few
  days (`du -sh /tmp` to check; currently ~2G).

## Keeping it from recurring — testing discipline

The image/container *lifecycle* is already disciplined (`AGENTS_CONTAINER.md`:
canonical labels, unique names, digest-pinned PG18, trap cleanup, safe
reconciliation). The gap was *storage* discipline. Close it with cadence:

1. **After every heavy test session** (full `runtime:test:db` +
   `dev:test` day): `task dev:test:prune` (Tier 1) +
   `docker builder prune --keep-storage 2GB -f` +
   `docker image prune -f`. `--keep-storage` keeps a warm 2G build cache so
   builds stay fast while growth is hard-capped.
2. **One image family:** use only the repo's single digest-pinned PG18
   (`internal/testlifecycle` canonical pin). Do not pull alternate tags
   (`postgres:18-alpine`, `postgres:18`, …) for probes — each strands
   hundreds of MB of layers. After any deliberate pin change, prune dangling
   images the same day.
3. **Probes follow the contract:** ad-hoc reviewer/dev probes use canonical
   labels + unique `lane-pid-random` names + recorded IDs + verified removal
   (§3.6 of `AGENTS_CONTAINER.md`), or preferably the canonical lanes
   themselves. Unlabeled leftovers are invisible to safe prune and become
   permanent residents.
4. **Daemon backstop (optional, one-time):** builder GC in
   `/etc/docker/daemon.json`, then restart Docker:
   ```json
   { "builder": { "gc": { "defaultKeepStorage": "2GB", "enabled": true } } }
   ```
   This enforces the cache ceiling automatically; no cadence to remember.
5. **Verify, don't assert:** after cleanup, `df -h /` and
   `docker system df` must show the recovery, and `docker ps -a` must show no
   newly orphaned managed containers. Report results with the standard
   evidence labels (PASS/FAIL/SKIP/NOT RUN/CARRIED/BLOCKED) — a skipped
   Docker lane is never a green gate.

## Quick reference

| Symptom | First move | Command |
|---|---|---|
| Disk filling during dev | Measure | `docker system df -v` + `df -h /` |
| Dead test containers left behind | Safe prune | `task dev:test:prune` |
| Build cache growth | Bounded prune | `docker builder prune --keep-storage 2GB -f` |
| Dangling/superseded images | Dangling prune | `docker image prune -f` (add `-a` only if still short) |
| Go compile cache | Clean | `go clean -cache` |
| Unknown/foreign container | Leave it, classify first | `docker ps -a`, inspect labels; never name-delete |

**Operating rule (from `AGENTS_CONTAINER.md` §12):** create with a verifiable
owner → clean up on ordinary exit → reconcile safely after abrupt death →
preserve anything live or unknown → account for every candidate. Reclaim
space by pruning *storage* (cache/images) and *verified-dead* resources —
never by trading ownership safety for a superficially clean Docker list.
