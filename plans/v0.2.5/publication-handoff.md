# v0.2.5 publication handoff (owner-terminal)

- **Status:** local annotated tags only. Nothing was pushed.
- **Publication line:** previous public release v0.2.3; v0.2.4 was an
  unpublished internal candidate and is intentionally not published; v0.2.5
  is the first public release after v0.2.3.
- **Release record:** `plans/v0.2.5/release-report.md`,
  `plans/v0.2.5/final-adversarial-review.md`,
  `plans/v0.2.4/ar-remediation.md`,
  `plans/v0.2.4/adversarial-release-review.md`.
- **Verified source commit:** recorded in the release report as `R`
  (the framework contract's `source_commit`). The tags point at the
  release-record commit `E`, which differs from `R` only by evidence,
  reports and the regenerated manifest. This is the owner-approved
  Option A identity split.

## Local tags

`v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`, `sdk/v0.2.5`, `t1/v0.2.5`
(all annotated, all at the same commit).

Inspect before publishing:

```sh
git rev-parse v0.2.5^{commit} kernel/v0.2.5^{commit} runtime/v0.2.5^{commit} \
  sdk/v0.2.5^{commit} t1/v0.2.5^{commit}
git tag -n9 -l 'v0.2.5' 'kernel/v0.2.5' 'runtime/v0.2.5' 'sdk/v0.2.5' 't1/v0.2.5'
```

## Publish (owner only)

Push explicit refspecs so unrelated local tags are never published:

```sh
git push origin \
  refs/tags/v0.2.5 \
  refs/tags/kernel/v0.2.5 \
  refs/tags/runtime/v0.2.5 \
  refs/tags/sdk/v0.2.5 \
  refs/tags/t1/v0.2.5
```

Verify the remote identity:

```sh
git ls-remote --tags origin | grep 'v0.2.5'
```

Do not move or re-create a published tag. If a defect is found after
publication, issue v0.2.6 (same rule that preserved v0.2.4).

## Remaining owner-terminal legs (NOT RUN)

- Hosted Neon/Fly acceptance V24-H01…H06: **NOT RUN** for v0.2.5. The
  v0.2.4 attempt did not pass (H01/H03/H04/H05 not run; H02/H06 failed or
  aborted). Use `task g6:*` / `task live:*` only on genuine owner bindings; a
  TTY and explicit confirmation are required. Do not claim a hosted capability
  without a completed transcript.
- Broker KEK custody in a deployed environment: owner credential operation.
- Real Sprite fork / full isolation attestation: unavailable (documented
  limitation; restore/fork isolation is bounded to label and network-policy
  checks on the adapter).
- Oz pin bump: separate owner decision in the Oz repository after
  publication. Oz was not touched by this release preparation.
