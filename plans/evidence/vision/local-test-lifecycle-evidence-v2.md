# Local test lifecycle — evidence v2 (prompt81/prompt2)

Implementation of the structural corrections from
`plans/evidence/vision/local-test-lifecycle-adversarial-review-v1.md`
(verdict BLOCKED on F1 red-exit leak + F9 no-exact-tree-proof).

## 1. Provenance

- Implementation commit: `5cab22a` (prompt81/prompt2 G1–G7).
- Fixup commit: `bba8d67` (gofmt + allowlist section counts —
  found by the first clean-tree hermetic run; no behavior change).
- Proofs below ran at: `bba8d67171f6626dcce8cd9dab517b8172ad4f23`.
- Evidence commit: separate follow-up (this report + bundles +
  transcripts; no code change — the tree it attests is its parent).
- Proof method: all runs executed in an isolated clean worktree
  (`/tmp/p81clean`) at the exact SHA with zero dirty files before
  the runs — never in the shared dirty worktree. Post-run dirt
  audit: zero modified tracked files except the
  `localgate-latest.txt` pointer; zero untracked non-evidence
  files (T10). Proof bundles record `git_head=bba8d67` exactly
  (F9 closed: no parent-SHA proofs).
- Shared-worktree state: peer-owned dirt preserved untouched
  (plans/* deletions, seed-UI implementation + Taskfile hunk,
  untracked peer files); no `reset`/`clean`/`stash`/rebase.
- Remote: `origin/vision-v2.2` verified at each SHA after push.

## 2. Canonical commands executed (clean tree)

- `task release:gates:hermetic` — hermetic lane (fmt, unit-root +
  skipcheck, race legs, mcp, policy, scripts, admit, deploy).
- `task dev:test:focused -- --pkgs ./cmd/studio/` — lifecycle
  regression suite in-gate (all drills).
- `task dev:test:focused -- --pkgs ./server/` — validate-lane
  suite (with DURING container probe).
- `go test ./migratedb/` — standalone database-backed path
  (own disposable PG provisioner, lane `migratedb`).
- `task kernel:test` — kernel hermetic gate (incl. endpoint-guard
  unit tests; counts 200/53).
- `task policy:check` — deps + boundary + endpoint gates.
- `task dev:test:prune` — safe prune transcript.
- Standalone `dev test --pkgs ./testdb/` — testdb bundle artifact.
- Endpoint-guard live drill — disposable loopback PG18: stamp,
  adapter pass, bogus-host/keyword-DSN refusals, marker roundtrip.

## 3. Lane coverage

| Lane | Treatment | Coverage |
| ---- | --------- | -------- |
| devtest (`dev test`) | Labels + D5 names + verified pre-remove + keep-label + bounded reap + two-stage signals | 9 subprocess drills + 15 units, all PASS in-gate |
| B1 validate | Named + labeled containers | Flag-pin asserts PASS (live sandbox runs in server gate) |
| B2 sandbox-runner | Owner labels | Flag-pin asserts PASS |
| B3 migratedb | Unique names + labels + digest pin, blind pre-rm deleted | Identity unit PASS + standalone battery result below |
| B4 pgprobe | Labels + PG16 digest pin, blind pre-rm deleted | Identity unit PASS + refusal test in-gate |
| B5 runtime-sh | Label emission + digest pin + rand suffix | Shell syntax + field-math verified; live run NOT RUN (see §7) |
| B6 sos-bootstrap | Label emission + digest pin + rand suffix | Shell syntax verified; live run NOT RUN (see §7) |
| B7 miniapp1 | PARKED + activation precondition | No code (parked by design) |
| B8 hostexec | Verified latent (no live executor) + activation precondition | No code (verify-only per prompt) |
| mom estimator:db | MANUAL-ONLY classification | No code (ungated helper) |

## 4. Results

| Gate | Result | Bundle |
| ---- | ------ | ------ |
| hermetic (`release:gates:hermetic`) | ALL GREEN (fmt, unit-root, race×3, mcp, policy, scripts, admit, deploy) | `plans/evidence/v0-impl/gates-20261208T062626Z.log` + dir |
| cmd/studio lifecycle gate | pass=360 fail=0 skip=4 (22/22 lifecycle tests, zero non-pass) | `plans/evidence/test-overhaul/localgate-20261208T063602Z-p2136438/` |
| server gate | pass=139 fail=0 skip=0 | `plans/evidence/test-overhaul/localgate-20261208T063919Z-p2153784/` |
| testdb standalone bundle | pass=21 fail=0 skip=3, head=bba8d67, exit 0 | `plans/evidence/test-overhaul/localgate-20261208T064120Z-p2189482/` |
| migratedb battery (standalone db path) | ok 47.784s | transcript T6 (direct `go test`, no gate wrapper) |
| kernel:test | pass=200 skip=53 pkskip=8, clean | stdout (T7) |
| policy:check | deps+boundary+endpoint PASS | stdout (T7) |
| endpoint-guard live drill | stamp ok, adapter ok, bogus-host refuses | transcript T8 |

Finding closure: F1 (red-exit leak) fixed + regressed (red drill
PASS in-gate; pre-fix leak reproduced on `936354b` with
`studio-devtest-pg18-2006701` stranded); F2 (hang/second-signal)
bounded + two-stage (units + live single/double-signal drills);
F3 (pre-remove) verified + live collision refusal (which also
exposed and fixed the reap-after-refusal wrong-kill); F4
(continue-on-error + accounts); F5 (keep-label, incl. literal
follow-up preflight); F6/F7 (one D2 rule + truthful platform
degrade); F8 (identifiers corrected in v2 docs); F9 (exact-tree
proofs above).

## 5. Container-state transcripts

Full verbatim log:
`plans/evidence/vision/local-test-lifecycle-transcripts-v1.log`.

- DURING (server gate, t+100s): exactly 1 —
  `studio-devtest-pg18-2153784-0ae1e4` on image `0115267ab5a5`
  (D5 name + canonical digest).
- AFTER: 0 `studio-devtest-*` containers.
- Prune (safe): `removed 1, kept 0, failed 0` — the 1 is the
  expected B1 steady-state strand from `TestSandboxKillsHungRun`
  (20s backend timeout kills the docker CLI; hung `select {}`
  container detaches; gate-binary owner dead after the gate).
  Cross-lane (B1 → common sweep) reconciliation proven live.

## 6. Image identity

- PG18: `testlifecycle.PostgresImage` ==
  CI service line == both shell `PGIMAGE` literals ==
  resolved `RepoDigest`, byte-identical
  (`postgres@sha256:0115267a…e71`). Pinned by
  `TestCanonicalImageConsistent` (runs hermetically).
- Go sandbox: `server/validate.go` const == resolved RepoDigest
  (`golang@sha256:1a6d4452…ac`).
- PG16 probe: digest-pinned (`5f667e…614`), valid form, ≠ PG18.

## 7. Untested / externally blocked

- B5/B6 live runs: shell provisioners changed (labels + pins)
  but not executed live (their suites are long/heavy); syntax +
  field math verified, label schema shared with proven Go lanes.
  Residual: first live run should be watched.
- Neon marker path (`kernel:test:db` on k18): guard logic proven
  on loopback (stamp roundtrip + refusals); the k18 stamp +
  Neon run are owner-terminal steps (NOT RUN here).
- OD-2, OD-5, shared-Neon migration status, W9 audit continuity,
  W10: unchanged owner gates (not this workstream).
- Peer-blocked shared-worktree hermetic unit-root: the CLEAN-tree
  hermetic result is reported in §4 (peer dirt absent there by
  construction); the shared worktree stays peer-blocked until the
  peer fixes `devseedui.go` + allowlists their skips.

## 8. Residual cleanup windows (exact)

- SIGKILL/timeout-kill/daemon-hang-escape: orphan persists until
  the NEXT preflight sweep or manual prune (no supervisor;
  proven by kill + repetition drills).
- Second-signal escape: deliberately abandons cleanup (reported
  at escape); same next-reconciliation window.
- Runs that stop recurring: residue persists until a future run
  or prune (documented, no background reaper by design).
- Keep-labeled: retained indefinitely until explicit rm/--force
  (intended debugging semantics).
- Pre-label legacy names: safe mode never touches (unknown
  ownership); `--force` only.
- Non-/proc platforms: sweep keeps everything (fail-safe
  degrade, documented limitation).
