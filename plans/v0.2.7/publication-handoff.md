# v0.2.7 publication handoff (owner-terminal)

- **Status:** release candidate verified at `R` = `b23e683`; the record is `E`.
  **No v0.2.7 tag exists.** Tags and publication require your separate
  authorization (OV-27-03).
- **Release record:** `plans/v0.2.7/release-report.md`,
  `plans/v0.2.7/gg-class-a-assurance-context.md`,
  `plans/v0.2.7/gg-25-3-review.md`, `plans/v0.2.7/todo.md`.

## When authorized

Create the five annotated tags at `E` (`v0.2.7`, `kernel/v0.2.7`,
`runtime/v0.2.7`, `sdk/v0.2.7`, `t1/v0.2.7`), verify each peels to `E`, then:

```sh
git push origin \
  refs/tags/v0.2.7 refs/tags/kernel/v0.2.7 refs/tags/runtime/v0.2.7 \
  refs/tags/sdk/v0.2.7 refs/tags/t1/v0.2.7

git ls-remote --tags origin | grep 'v0.2.7'
```

Then create the GitHub Release (`gh release create v0.2.7 ... --latest`).
Do not move or recreate a published tag; a defect after publication becomes
v0.2.8.

## Remaining owner-terminal legs (NOT RUN)

- Hosted Neon/Fly acceptance.
- Deployed broker KEK custody.
- Real Sprite fork / full isolation attestation (fork is fake-only; isolation
  is bounded to labels + network policy).
- Oz upgrade and convergence after publication (Oz stays on v0.2.6).
