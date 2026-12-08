# Pinned Miniapps checkout (A-29)

Server golden tests resolve the `golden-summarizer` tree from a pinned
`PithomLabs/miniapps` checkout. This document covers the pin format, sync
command, cache layout, offline behavior, and the SHA update procedure.

## Pin format (`.miniapps-pin`, repo root)

`KEY=value` lines; keys exactly `{repo, sha, date, source}`. `#` comments and
blank lines allowed; unknown or duplicate keys rejected; all four keys required.

- `repo`: must byte-equal `https://github.com/PithomLabs/miniapps.git` (any other
  value is rejected — supply-chain fail-closed).
- `sha`: full 40-hex commit. Never a branch, tag float, or abbreviation.
- `date`: `YYYY-MM-DD` shape check only (provenance, not freshness enforcement).
- `source`: free text naming where the SHA came from (e.g. `Miniapps PR #1`).

## Sync command

```sh
task dev:miniapps:sync
```

The only network step in this workflow (fetch-only; never modifies the remote).
Verifies the pin, fetches the exact commit into
`~/.cache/miniapp-studio/miniapps@<sha>` (`XDG_CACHE_HOME` honored when absolute),
checks out detached, verifies HEAD/remote/cleanliness, and installs atomically.
Re-running a valid cache is a no-op success. An existing invalid cache is never
overwritten or deleted — inspect and remove it manually, then re-run. Safe under
concurrent invocation (one winner installs; losers validate the winner).

## Cache integrity

Every use validates: directory is a git checkout, `HEAD` equals the pin, `origin`
equals the canonical repo, working tree clean. Any failure fails closed with a
message naming the defect. `MINIAPPS_DIR`, when explicitly set, takes precedence
(must exist; passed through unmodified — owner-operated by design).

## Offline test behavior

`task dev:test` / `task dev:test:focused` resolve `MINIAPPS_DIR` automatically:
explicit env wins; else the verified cache when present; else unset, preserving
the helper's honest skip/fallback. Test runs never fetch. A corrupt cache aborts
the task before any test work starts (fail closed, exit nonzero).

## Updating the pinned SHA (deliberate procedure)

1. Choose the new canonical commit (ordinarily miniapps `main` HEAD after review).
2. Edit the `sha=` (and `date=`/`source=`) lines in `.miniapps-pin`.
3. Run `task dev:miniapps:sync`, then the affected server legs.
4. Commit the pin change with its verification evidence; never float.
