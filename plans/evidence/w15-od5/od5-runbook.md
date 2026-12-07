# OD-5 runbook: live Machines contract proof

One owner-terminal action. Everything else is implemented and
hermetic-tested already.

## The action

```sh
FLY_API_TOKEN=<fly-token> FLY_ORG=<org-slug> task od5:prove
```

Optional: `OD5_IMAGE=library/hello-world` (default),
`OD5_OUTDIR=plans/evidence/w15-od5` (default).

## What it does

Against a uniquely-named throwaway app (`studio-od5-<rand>`,
created + destroyed by the probe — no owner prep, no
production mutation):

1. Resolves the probe image to (index, linux/amd64) digests.
2. Creates the throwaway app.
3. Sets a random canary secret → records the secrets version.
4. Lists secrets → asserts names+digests, no values.
5. Creates a machine (reconciler path) with metadata identity,
   digest-form image, `min_secrets_version`, `skip_launch`.
6. Reads it back → asserts `image_ref.digest` equals the index
   OR the platform digest (records which — live semantics,
   not assumed) + metadata echo.
7. Filtered list (`?metadata.deployment-id=`) → exactly it.
8. Duplicate-name create → records accept/reject (either OK;
   the plan relies on neither).
9. Allocates `shared_v4` → records the IP.
10. Deletes machines + canary + app (best-effort chain; every
    failure prints its manual `fly` cleanup command).

## Outcomes

- Exit 0: `live-proof.json` + timestamped transcript written
  under `plans/evidence/w15-od5/`. The W15 live create path
  may now open (consumers pass the proof to `NewLiveClient`).
- Exit 1 with `od5 TYPED FINDING [observation/step]`:
  contract divergence. Transcript written (failed step marked
  `ok:false`), NO proof. Report the finding; the gate stays
  closed; do not substitute tags, weaken verification, or
  adopt ambiguous machines.
- Exit 1 + `cleanup incomplete`: orphans logged with manual
  commands. Re-run after manual cleanup.
- Exit 2: missing `FLY_API_TOKEN`/`FLY_ORG` (fail-closed
  no-op — safe to invoke anywhere by accident).

## Evidence hygiene

The transcript carries the canary's sha256 DIGEST, never the
canary; the token appears nowhere. Commit the transcript +
proof as versioned evidence after a green run.
