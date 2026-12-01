# W0 Record — Prompt Bundle Semantics (Finding D, frozen)

Date: 2026-12-01. Status: frozen; W2 proves snapshot capture, W3
binds the snapshot to approval, W4 tests mid-run mutation.

## Bundle contents (immutable, content-addressed)

- Tenant workspace + folder identity; per file: Box file ID,
  version/etag (where available), path/name at intake (display
  only, never identity), content digest (SHA-256 hex), size,
  media type, retrieval timestamp.
- Exact prompt bytes or a durable encrypted/object-store
  reference to them; attachment + referenced-file digests.
- Policy/skill references (IDs + versions + digests).
- Target repo/branch/base-SHA, harness/model config, declared
  tool permissions (as intake context, not authorization —
  authorization comes from the approved envelope).
- Bundle manifest + bundle digest; integrity follows Merkle/
  parity discipline (I-D4): manifest hash over sorted
  `path:digest:size` entries; any consumer re-verifies.

## Grouping (how files become one task)

Inputs, in order: explicit references/links between files,
declared user conventions (folders, numbering, naming), folder
relationships, natural-language relationships interpreted by the
agent. A settling window may group files arriving together but
never determines meaning by itself. Studio records the exact
snapshot supplied to the generator. Ambiguous grouping or
dependency routes to the human via Slack + Box record — never
guessed, never defaulted.

## Invalidation (frozen rules)

| Event | Effect |
|---|---|
| File in the approved bundle changes (digest differs) | Authorization stale: pause/cancel signal to the agent, no further authorized steps, partial work recorded, return to planning for a new revision + approval |
| New file arrives outside the frozen bundle | New intake candidate only; never mutates/interrupts the running task unless the human explicitly relates it |
| Move/rename/delete/folder position alone | Not approval, cancellation, or revocation — unless that exact convention was explicitly configured + authenticated; prefer explicit target-bound commands |
| Repo/base-SHA/target drift invalidating the plan | Revalidation; material change → new revision + approval |
| Policy/skill version drift on a referenced item | Revalidation against the envelope; mismatch voids approval |

Deletion of a prompt file is never implicit cancellation (cleanup
races must not kill in-flight work); cancellation is explicit.
