# Miniapp Studio v0.2.11 release preparation progress

- **Status:** IN PROGRESS — integrated candidate on a genuine checkout;
  clean-R verification and final release-record metadata remain.
- **Branch:** `fix/v0.2.11-agent-runtime-compat`
- **Authoritative base:** `main` = `0369cb28ad4ae3f795054dfbe95ad85bfa3bedc3`
  (v0.2.10 merge; fetch verified from `origin`)
- **Checkout:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **Toolchain:** Go 1.27.3 (`GOFLAGS=-buildvcs=false`)
- **Date:** 2026-12-26
- **Authority boundary:** topic branch + draft PR only; no merge, tag,
  publication, live credentials, or hosted production operation.
  Owner retains merge/tag/publication/hosted authority.

## Phase status

| Phase | Status | Evidence / notes |
|---|---|---|
| A. Published-baseline compatibility proof | DONE pre-R; clean-R rerun pending | `task release:compat:v0210` against real published root `github.com/PithomLabs/miniapp-studio@v0.2.10` (proxy.golang.org/sum.golang.org; sum `h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`). Pre-R dirty logs `plans/evidence/v0.2.11/compatibility/compat-v0210-v1..v2.*`. Nested v0.2.10 tags absent remotely/proxy; sdk/runtime export baseline uses tree-identical authoritative main. |
| B. Additive compatibility redesign | DONE pre-R; clean-R rerun pending | Stable `Node`/`Schema`/json/v1 default and v0.2.10 `Parse` semantics restored; separate opt-in `SchemaV2`/`NodeV2`/`OfV2`/`ParseV2`/`ValidateV2`/`CompatibleV2`; old reader rejects json/v2; unkeyed Node literal compatibility test. Dirty pre-R focused run `plans/evidence/v0.2.11/verification/focused-v1.log`. |
| C. Agent runtime hardening + docs/metadata | DONE pre-R | Agent definitions/policy bounds, typed v2 tool schemas, reject unrepresentable modifiers, durable tools fail-closed in retryable turns, provider timeout/base URL fixes; `docs/release-v0.2.11.md`; frameworkgen defaults now v0.2.11; `framework-contract/v0.2.11.json` generated; `modules.lock` regenerated for v0.2.11; staged file-proxy consumer script/target added. |
| D. Clean-R gates and evidence | NOT STARTED | R not committed yet. Must rerun static/unit/hermetic, local Docker PG18 DB lane, compat proof, and staged-consumer at clean R; no pre-R dirty log counts as final gate evidence. |
| E. Independent review | NOT STARTED | Focused compatibility review + final review required at exact R. |
| F. T release record + draft PR | NOT STARTED | Refresh manifest source_commit/digest to R, write release report/review record, stage T consumer proof from final tree, push topic branch and open draft PR for owner go/no-go. |

## Pre-R (dirty) evidence retained, not final

- `plans/evidence/v0.2.11/verification/dev-check-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/focused-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/kernel-check-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/kernel-test-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/t1-test-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/sdk-test-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/sdk-offline-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/policy-check-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/skills-check-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/frameworkgen-check-v1.log` — PASS (dirty, checked v0.2.10 before default change)
- `plans/evidence/v0.2.11/verification/ci-parity-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/catalogue-lock-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/frozen-diff-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/admit-check-v1.log` — PASS (dirty)
- `plans/evidence/v0.2.11/verification/runtime-test-v1.log` — FAIL (preserved: stale count pin before curation; not weakened)
- `plans/evidence/v0.2.11/verification/runtime-test-v2.log` — PASS 174/323/5 (dirty)
- `plans/evidence/v0.2.11/verification/dev-test-hermetic-v2.log` — PASS 72 classified skips (dirty)
- `plans/evidence/v0.2.11/compatibility/compat-v0210-v1.*` — PASS (dirty)
- `plans/evidence/v0.2.11/compatibility/compat-v0210-v2.*` — PASS (dirty)
- `plans/evidence/v0.2.11/staged-consumer/staged-consumer-v1.log` — FAIL (preserved: modules.lock still v0.2.10 before regeneration)

All pre-R logs record `target_sha: 0369cb28...` and
`target_tree_state: dirty(worktree-or-untracked)`; they are development
evidence only and do not satisfy final clean-R verification.

## Verified environment facts

- Docker 29.5.2 is available locally; PG18 image digest
  `postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71`
  is present (same canonical digest as `testlifecycle.PostgresImage`).
- `origin` = `https://github.com/PithomLabs/miniapp-studio.git`;
  authoritative `main` resolved at `0369cb2`.
- `gh` is available; no branch push, PR, tag, or release has been
  created yet.

## Accepted behavior changes to document/review (not behavior-identical)

1. `agent.NewEngine` rejects any non-empty legacy `Config.Schemas` with
   `agent: legacy json/v1 tool schemas cannot establish required versus
   omittable fields; use NewEngineWithToolSchemas and wireschema.OfV2`.
   Use `NewEngineWithToolSchemas` + `wireschema.OfV2`.
2. Mutating/durable agent tools are disabled in retryable Task/Item
   turns until record-once replay exists; only read-only tools admitted
   in retryable turns. Refusal happens before model construction.
3. Agent tool request schemas reject nullable, omittable/`omitempty`,
   `,string`, fixed arrays (`[0]T` included), maps, interfaces/`any`,
   opaque types, and unsupported kinds at bind time.
4. Bound agent definitions and request narrowing/bounds are enforced;
   system-role request messages are rejected.

## Known blockers / not run

- No clean-R or final T evidence exists yet.
- Full local Docker PG18 DB gate and live hosted/Neon checks have not
  run for this candidate; hosted Neon/Fly stays `NOT RUN` (owner
  terminal).
- Official `proxy.golang.org`/`sum.golang.org` verification of v0.2.11
  is post-publication and owner-run (`NOT RUN`); staged file-proxy
  proof is labelled staged only.
- Nested v0.2.10 tags are absent on GitHub/proxy; recorded discrepancy
  from v0.2.10 `modules.lock`, no synthetic nested baseline used.
- No push/draft PR yet.

## Next action

Commit R on the topic branch, rerun the full clean-R battery with
versioned evidence (no overwrite), obtain independent review at R,
then generate T metadata/reports/evidence, run the staged-consumer
proof from the final tree, and open the draft PR for owner go/no-go.
