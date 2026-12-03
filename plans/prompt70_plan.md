# Prompt70 Implementation Plan — WU-FS1A Root-Cause Remediation (F1–F7)

**Parent task:** `plans/prompt70.md` (implementation authorized there).
**Baseline:** `plans/fly-secrets-sync-plan-v3.md` (design authority).
**Review:** `plans/evidence/fly-secrets/fs1a-adversarial-review.md`
(preserved byte-identical; do not edit).
**Status:** planning only. No code changes in this turn.

## 1. Grounding snapshot (verified at plan time, `main` @ `b06bf98`)

- FS1A implementation: `cmd/studio/devsecrets.go`
  (`runDevSecretsSync:139`, `runDevSecretsActivate:237`,
  `selectManaged:290`, `checkFileVars:332`, `buildImportPayload:387`,
  `driftNames:406`, `writeSyncReceipt:442`, `runFly:473`,
  `flyListNames:495`, `flyImport:515`, `flyDeploy:519`).
  Review line anchors match current source.
- Tests: 10 tests in `cmd/studio/devsecrets_sync_test.go`
  (selection, file-vars, drift, payload, dry-run, apply, reject-apply-now,
  activate, activate-refusals, sync-refusals).
- `approve.Ceremony(w, r, isTerminal bool, b Binding)` (`approve/approve.go:131`):
  refuses on `!isTerminal`; challenge is exact `approve <12hex>` where
  the token is `sha256(Binding)[:12]` over AppID/Operation/Target/
  Permissions/digests — i.e. already bound to more than an app name.
  Test seam exists (explicit bool; call sites use `term.IsTerminal`
  via vars in `cmd/studio/appreview.go:36-38`). `golang.org/x/term`
  is already a dependency.
- dotenv loader trims only edge whitespace; embedded controls survive
  into values (`secrets/dotenv.go:27-54`) — review's F2 premise holds.
- No repo-wide atomic receipt writer exists. Closest precedents:
  `O_EXCL` claim markers (`deploy/consume.go:64`, `cmd/studio/bind.go:82`,
  `devbroker.go:41`, `agentlaunch.go:87`, `devinvite.go:58`),
  temp+rename in `deploy/releaser.go:190` (`SymlinkSwap`), 0600 writes
  in `approve.WriteFile` (no O_EXCL, no fsync).
- flyctl (installed): `machine list --json`, `status --json` supported
  (read-only `--help` checks; no live calls made).

## 2. Binding decisions (judgment calls, made here so implementation doesn't drift)

1. **F1 keeps the exact `ACTIVATE <app>` challenge and adapts the
   ceremony mechanism (no verbatim reuse, no second framework).**
   Rationale: prompt70 requires the operator to visibly confirm the
   actual target App name; a fingerprint challenge does not satisfy
   that even though it binds more. Implementation reuses the
   `approve.Ceremony` *mechanism* line-for-line in behavior — TTY gate
   via `term.IsTerminal` behind package `var` seams (same pattern as
   `appreview.go:36-38`, explicit bool, no env/flag bypass), exact-line
   match (`TrimRight \r\n` only; case/whitespace/partial/unrelated all
   refuse), refusal taxonomy — but renders `ACTIVATE <exact-app>` and
   binds AppID + operation + stated consequences + staged-set digest
   in a confirmation record. The challenge string derives from the
   validated `--app` argument at confirmation time, never from stored
   state. One function in `devsecrets.go`, same semantics as the
   existing convention, different challenge string.
2. **Post-confirmation re-check is explicit code, not implied flow.**
   After confirmation returns, `runDevSecretsActivate` re-asserts
   `record.AppID == requested app` before any flyctl call. This is
   what makes "changed after confirmation" and "no reuse" testable
   rather than architectural hand-waving.
3. **Ceremony precedes intent-file creation.** Order inside activate:
   validate flags → pre-list inventory (read-only) → ceremony →
   write `pending` intent → deploy → finalize. A refused ceremony
   therefore leaves zero receipt files, satisfying "confirmation
   failure cannot write a successful activation receipt" structurally.
4. **F3 receipt = two link-published files, never rename-overwrite.**
   Rationale: O_EXCL on a temp name plus `rename` does not give
   no-replace publication — rename silently replaces an existing
   destination. Instead both records publish atomically via `link()`:
   write temp file in the same directory (0600) → `fsync` file →
   `link(temp, dest)` which fails `EEXIST` when the destination
   exists → remove temp name → `fsync` dir → verify mode. Step 1
   (post-confirmation, pre-mutation) publishes the `pending` intent
   record; step 2 (post-mutation) publishes the final status
   (`succeeded` | `failed` | `outcome_unknown`) under a distinct
   final path. Refuse-if-exists with no overwrite flag — a leftover
   `pending` file from a crashed run forces explicit operator
   reconciliation (inspect or remove by hand), never auto-resume.
   Path-substitution guard: `Lstat` the destination pre-flight
   (refuse symlinks/non-regular files) and re-verify identity
   (`os.SameFile` on the linked inode vs the opened temp fd) before
   treating the publish as ours; the `link()` EEXIST failure itself
   is the atomic no-clobber guarantee, so concurrent writers resolve
   to exactly one winner with the losers refusing. Timeout/cancel/
   parse ambiguity after send finalizes as `outcome_unknown`, never
   success or definite failure. Dir-fsync failure is a hard error
   (no silent downgrade), documented as Linux-tested.
5. **F2 accepted domain (exact):** `utf8.ValidString` AND every rune
   `unicode.IsPrint` AND none of `"`, `\` AND non-empty. Rationale:
   `IsPrint` alone admits `"`/`\` (flyctl quoting unverified) and
   `IsPrint(RuneError)` is true, so both extra checks are load-bearing,
   not belt-and-braces. Encoder stays `NAME="value"`; validator and
   encoder share one predicate function so they cannot disagree.
   No arbitrary size cap (flyctl documents none for import); boundary
   tests prove byte-exact preservation at 0/1/large sizes instead.
6. **F4 coverage universe = complete App machine inventory.**
   Rationale: Fly makes app secrets available on every Machine of the
   App, managed or not, so scoping verification to the status view
   could report success while machines go unverified. The intended
   set is every machine in `fly machine list --json`, full stop —
   no machine is ever classified out of scope for being absent from
   any other view. `rollout_complete` requires every inventoried
   machine present post-deploy AND in a documented healthy/started
   state; any machine whose post-deploy state cannot be verified
   (missing, unhealthy, unknown state string, missing fields)
   forces `rollout_incomplete`/`rollout_unknown` instead of complete.
   Unknown ⇒ never healthy-by-default. No secret values read back, ever.
7. **F6 bound:** 1 MiB combined stdout/stderr cap, kill-on-exceed,
   bounded error; timeout retained. Kill (not truncate-and-continue)
   because a compromised subprocess must not keep running past the
   bound. Stale `--apply-now` references: fix source/tests/Taskfiles/
   docs; evidence `.log` files are immutable history — never rewrite.
8. **F7 digest:** canonical JSON = decode to generic value, re-encode
   with recursively sorted keys; `sha256` hex of canonical bytes.
   Staging receipt records manifest path-as-given + digest + version.
   Activate takes optional `--manifest-file`, validates it identically,
   and records its digest (or explicit `manifest: none`).
9. **File placement (strict §1 compliance):** all new code goes in
   `cmd/studio/devsecrets.go`, all new tests in
   `cmd/studio/devsecrets_sync_test.go`; `cmd/studio/dev.go` and
   `Taskfile.dev.yml` only where dispatch/docs demand. **No new source
   files.** Rationale: prompt70 §1 lists exact files; a smaller diff
   keeps the adversarial re-review tractable. (File will grow to
   roughly 1100–1300 lines; accepted deliberately.)

## 3. Phase 0 — Worktree discipline (§2)

1. Record repo path, branch, HEAD SHA, `go version`, `task --version`,
   full `git status --porcelain`.
2. Identify the FS1A delta: `git diff --stat` of FS1A-owned files vs
   target commit (expect: devsecrets.go, devsecrets_sync_test.go,
   dev.go hunks, Taskfile.dev.yml hunks, evidence dir).
3. Preserve all unrelated changes/untracked files (incl. MCP work);
   re-verify with `git status` after every work session.
4. Read list (all bodies, not summaries): `devsecrets.go` (full),
   `approve/approve.go` Ceremony/Record/Verify, `approveTerminal` /
   stdin seams, `secrets/` secure-file + dotenv loader, receipt
   adjacent code (`approve.WriteFile`, `deploy/consume.go` O_EXCL),
   `devsecrets_sync_test.go` (full).
5. flyctl behavior: `--help`-only verification of every depended-upon
   flag/shape (`secrets import|deploy|list`, `machine list --json`,
   `status --json`); record installed flyctl version in evidence.
   No live mutations, no live reads against real apps.
6. Record target commit + file-ownership boundaries in the first
   evidence entry. No destructive Git, ever.

## 4. Phase 1 — Security and state model (design record first)

Write the design decisions (§2 above, finalized by implementer if
source contradicts any assumption) into the remediation report
*skeleton* before coding, so review can check intent vs diff:
F1 ceremony binding contents, F2 predicate, F3 lifecycle diagram
pending→final with all transitions, F4 status taxonomy, F6 bound,
F7 canonicalization rule.

## 5. Phase 2 — Implementation (ordered)

**Order deviation from prompt70 §11, with rationale:** implement the
bounded subprocess runner (F6 core, minus doc sweep) and the F2
validator FIRST, because F5's "output too large" and refusal tests
require them to exist. Everything else keeps §11 order: F1 → F3 →
F4 → F5 matrix → F6 remainder (doc sweep) → F7. Shared helpers
(subprocess runner, receipt lifecycle, validator) implemented once
and shared by sync + activate paths — assert no duplication in review.

- **F1.** Confirmation function in `devsecrets.go` reusing the
  `approve.Ceremony` mechanism (TTY gate, exact-line match, refusal
  taxonomy) with the exact `ACTIVATE <app>` challenge + stdin/TTY var
  seams; confirmation record binds AppID + operation + consequences +
  staged-set digest; post-confirmation AppID re-check; confirmation-
  before-intent ordering. Tests: the 9 required cases against the
  literal challenge (case/whitespace/partial/unrelated refusals,
  non-TTY, redirect, EOF, empty, correct proceeds); each refusal
  asserts zero flyctl invocations via the stub call log (not just the
  error); tampered/reused app identities refuse; no receipt file
  exists after any refusal.
- **F2.** Shared `validFlyValue` predicate + encoder agreement (one
  function); wire into payload builder (keep refusal errors
  value-free). Tests: full required matrix (CR/LF/TAB/NUL/C0/DEL/C1/
  invalid-UTF8/empty/quotes/backslash/punctuation incl. `# =` space/
  unicode/boundaries); every refusal asserts zero Fly calls + scans
  error+stdout+stderr+receipt for the value; every acceptance asserts
  byte-exact payload round-trip.
- **F3.** Receipt lifecycle per §2.4 (link-published intent + final
  files; no rename-overwrite) + path validation (absolute or clean
  repo-relative; `Lstat` symlink refusal; parent must exist, no
  `MkdirAll`; 0600 + mode re-verify; inode identity re-check after
  link). Tests: the 10 required cases; concurrency via N goroutines
  racing one path (exactly one wins, pre-existing file byte-identical);
  pre-seeded symlink/directory at destination refused; crash
  simulation via injected write-failure seams (not real kills);
  pre- vs post-mutation failure distinguished by file presence/state;
  evidence dir byte-identical except the new receipt.
- **F4.** Pre/post inventory over the complete `machine list --json`
  universe (no status-view scoping); per-machine classification;
  receipt statuses `vault_accepted / rollout_observed /
  rollout_complete / rollout_incomplete / rollout_unknown`. Tests:
  the 7 required stub scenarios rewritten to the full-inventory rule;
  unknown-status strings, missing fields, and missing machines forced
  into `incomplete`/`unknown`; any single unverifiable machine blocks
  `rollout_complete` (pinned by a dedicated test).
- **F5.** Full matrix from prompt70 §7 (sync 9 + activation 9 +
  parsing/validation 9). Every test asserts: exact stub call sequence,
  attempted-vs-not-attempted ops, stdin bytes, secret absence
  everywhere, receipt state-or-absence, no false success, and the
  stated recovery requirement. Extend the stub with sleep/timeout,
  oversized-output, and cancel behaviors (driven by fixture files,
  following the existing `fail-<sub>` convention).
- **F6 remainder.** Doc sweep: `grep -rn apply-now` over source,
  tests, Taskfiles, docs (excluding immutable evidence logs); fix
  every live reference. Race test for the bounded runner.
- **F7.** Canonical-JSON digest + staging receipt fields
  (path-as-given, digest, version) + activate `--manifest-file`
  (optional) with independent digest record. Tests: format-insensitive
  digest equality, guest-path/secret-mapping sensitivity, invalid
  manifest refusal pre-mutation, no-value scans.

## 6. Phase 3 — Adversarial verification

1. Targeted tests with `-race`.
2. Full `cmd/studio` suite.
3. `secrets` package tests (loader/registry untouched but adjacent).
4. `go vet`, `gofmt -l` clean.
5. Full-diff review for scope creep (allowed files only; no Kernel,
   MCP, broker, releaser, FS1B/FS2, rotation/deletion code).
6. Re-run the review's demonstrated scenarios as the new regression
   tests (F3 overwrite demo, F4 missing-name, F2 `\r` payload, F1
   typo-app): each must now refuse/lock correctly.
7. Re-verify the 14 preserved invariants (§10) — each still pinned by
   at least one named test; list invariant→test mapping in the report.

## 7. Evidence and deliverables (all value-free)

Under `plans/evidence/fly-secrets/` (existing dir): target SHA +
worktree record; per-finding transcripts (TTY/challenge probes,
payload rejection probes, receipt concurrency/interruption probes,
output-bound probes, post-activation fixtures); redaction scans;
flyctl version + `--help` excerpts depended upon; outstanding
limitations. Review file untouched. Deliverable: remediation report
mapping F1–F7 → files/functions → regression tests, plus the
per-finding Fixed/not-fixed table and exactly one of the two
verdict lines from prompt70 §14.

Also update (only) the FS1A T3 runbook section to reflect the new
ceremony interaction (interactive TTY required, cannot be piped)
and receipt semantics (pending/intent vs final). No live runs.

## 8. Explicit non-objectives for this task

No WU-FS1B/FS2, no `task mcp:t3`, no live flyctl mutations or live
reads against real apps, no commits/pushes/deploys, no new source
files, no crypto/terminal helpers beyond `x/term` + stdlib, no
weakening of any §10 invariant to make tests pass.

## 9. Risks and open points

- Machine-inventory JSON shapes are grounded in `--help` + docs, not
  live output: unknown fields/states must fall into `unknown` buckets
  (never assumed healthy), and any shape contradiction found during
  implementation narrows the parser rather than widening assumptions.
- Single-file growth (~1200 lines in `devsecrets.go`) is accepted
  deliberately for scope discipline; flag in the report if
  readability degrades reviewability.
- No owner questions block starting: all decisions above derive from
  repo source or the prompt's own requirements.
