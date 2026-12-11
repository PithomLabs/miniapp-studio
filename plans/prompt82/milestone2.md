# Milestone report — prompt13 remediations + G2-06 slices 1–3

**HEAD:** `148a0c8` on `vision/v02-impl` (6 commits this turn, no push). Prompt13 verdict dispositioned exactly per owner decisions table.

## Landed

| SHA | Finding / scope |
|---|---|
| `9d7fd19` | **P13-01 (MAJOR)** — credentialed reconcile now fails closed before adapter invocation (HeldError, P13-01 evidence); legacy reconcile unchanged. Authorized-path routing remains the integrated-G2 gate. PG18 leg PASS (recon==0 credentialed, resolves legacy). |
| `3efb76f` | **P13-02** revoked/not-enrolled → terminal classify · **P13-03** `BindCapability` Decl.Name==Ref().ID fail-fast · **P13-05** HeaderName/Scheme token validation at bind + fly escaped-echo redaction (`+`/`%20` forms) |
| `b1e41e6` | **G2-06 slice 1** — dbenv Managed-suffix deny (even when pinned) · grants `000002` RLS ENABLE · golden re-pin |
| `31bb4e4` | **G2-06 slice 2** — admit `config/no-managed-postgres` + substrate named ban · `NewPoolChecked` rebuilt on `dbenv.PoolConfig` (pinned TLS) |
| `112d4ed` | **G2-06 slice 3 (R-TB7-1)** — `pgstore.OpenWithPool`, operator switched off ConnString re-open, policy lint flags direct `pgstore.Open` |
| `148a0c8` | Forced-RLS design note (`plans/prompt82/g206-forced-rls-design.md`) |

P13-04/P13-06 remain tracked in G2-05; P13-07 stands as documented limitation — all per owner decisions. G2-03/G2-04/G2-05/G2-06 cards **remain open** (slices ≠ completion).

## Gates observed

- `task runtime:test` **clean 61/250/6** · `task runtime:test:db` **PASS all** PG18 · `task kernel:test` **clean 203/53/7** + `kernel:check` boundary OK · `task dev:test` (P7) **PASS 244/0/3** (freshly run this turn, template grants v2) · admit/policy/dbenv/pgutil/fly suites **PASS** · operator PG18 targeted **PASS**
- **NOT RUN:** mompop external suite (separate repo; P13-03 equality compat there unverified — zero in-repo production binders), hosted Neon/Fly (owner-terminal), `kernel:test:db` live Neon lane (owner-terminal)

## Evidence & tracker

Per-commit logs in `plans/evidence/v0-2-0-impl/` (`p1301-reconcile-guard-v1.log`, `p13-ridealong-v1.log`, `g206-slice1/2/3-v1.log`); main-worktree tracker updated (P13 dispositions, G2-06 slices, forced-RLS design reference). Two honest catches along the way: P7 initially failed on the deliberate grants-version re-pin (fixed in-commit, re-ran green), and the admit→dbenv import was rejected by the confinement guard — resolved with a parity-tested local mirror instead of weakening the guard.

## Next queue (mandate continues)

Forced-RLS impl steps 0–5 (catalog meta-test → kernel pilot → fx/execa/execb/t1 → role hardening) → policy-v2 docs → G2-07 → G2-08 → G2-09 → **integrated-G2 checkpoint** (incl. P13-01 authorized-path reconcile verification) → G3 → post-G3 review → G4/G5/G6 (non-owner work). No structural blockers; no owner-only actions pending.
