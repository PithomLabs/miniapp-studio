# v0.2.6 publication handoff (owner-terminal)

- **Status:** local release preparation only. No v0.2.6 tag has been created
  or pushed yet; tags are created only after the final combined review and the
  entire release gate pass at the verified source commit `R`.
- **Release identity (Option A):** `R` is the commit every mandatory gate
  verified; the tags point at the release-record commit `E`, which differs
  from `R` only by documentation, evidence and the manifest's
  `source_commit`/self-digest. `source_commit` in
  `framework-contract/v0.2.6.json` names `R`, not the tag commit.
- **Release record:** `plans/v0.2.6/release-report.md`,
  `plans/v0.2.6/todo.md`, `plans/v0.2.6/gg-release-admission-module-graph.md`,
  `plans/v0.2.6/gg-class-a-invocation-identity.md` (both with independent
  review records).

## Local tags (after Phase D)

`v0.2.6`, `kernel/v0.2.6`, `runtime/v0.2.6`, `sdk/v0.2.6`, `t1/v0.2.6` (all
annotated, all at `E`).

Inspect before publishing:

```sh
git rev-parse v0.2.6^{commit} kernel/v0.2.6^{commit} \
  runtime/v0.2.6^{commit} sdk/v0.2.6^{commit} t1/v0.2.6^{commit}
git tag -n9 -l 'v0.2.6' 'kernel/v0.2.6' 'runtime/v0.2.6' 'sdk/v0.2.6' 't1/v0.2.6'
```

## Publish (owner only, after the tags exist)

```sh
git push origin \
  refs/tags/v0.2.6 \
  refs/tags/kernel/v0.2.6 \
  refs/tags/runtime/v0.2.6 \
  refs/tags/sdk/v0.2.6 \
  refs/tags/t1/v0.2.6

git ls-remote --tags origin | grep 'v0.2.6'
```

Then create the GitHub Release from the tag (the v0.2.5 release was created with
`gh release create ... --latest`). Do not move or recreate a published tag; a
defect after publication becomes v0.2.7.

## Remaining owner-terminal legs (NOT RUN)

- Hosted Neon/Fly acceptance.
- Deployed broker KEK custody.
- Real Sprite fork / full isolation attestation (unavailable; fork is fake-only).
- Oz pin bump and convergence: Oz stays on v0.2.5 until v0.2.6 is published,
  then upgrades through the verified contract.
