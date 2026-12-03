# Independent Security and Correctness Review — WU-FS1A Remediation (F1–F7)

Brief: `plans/prompt71.md`. Implements: `plans/prompt70.md` + `plans/prompt70_plan.md`
against `plans/fly-secrets-sync-plan-v3.md`. Read-only review; one new artifact
(this file). No live Fly operations.

## 1. Executive verdict — FAIL — WU-FS1A REMAINS OPEN

Six of seven findings verify as FIXED with genuine code and tests.
One new Medium defect blocks closure: output-cap trips during a
Fly mutation record `failed` instead of `outcome_unknown` with an
empty diagnostic (R1), violating the unknown-honesty invariant
F3/F5 require. Four Low residuals also recorded. Smallest bounded
corrections in §11; no new planning cycle needed.

F1–F7: F1 FIXED, F2 FIXED, F3 FIXED, F4 FIXED, F5 FIXED,
F6 PARTIALLY FIXED (R1), F7 FIXED.

## 2. Review scope and environment

- Repo `/home/chaschel/Documents/go/miniapp-studio`, branch `main`,
  HEAD `b06bf98` (= plan target; reconciled, not assumed).
- Go `go1.27.3`, Taskfile `3.48.0`, flyctl `v0.5.21` (read-only
  `--help` checks only; no live reads/writes against real apps).
- Scope: `devsecrets.go` (1105 lines, read fully),
  `devsecrets_sync_test.go` (1114 lines, 34 tests, all bodies read),
  dispatch/Taskfile/secrets/approve helpers on these paths, all
  §1 materials read in full. Excluded: FS1B/FS2/MCP/Kernel
  (verified untouched by this pass).

## 3. Provenance and original-review hash verification

- Computed `sha256sum plans/evidence/fly-secrets/
  fs1a-adversarial-review.md` =
  `241553d02f2c11281fc9555a30e332b0a1acdc29e359cbc1b83202ae435eb0e0`
  — matches the remediation report's recorded hash exactly.
  Original review byte-identical. Never opened for edit here.
- Patch inventory (mtime + content): exactly `devsecrets.go`,
  `devsecrets_sync_test.go`, evidence dir additions. No other
  source file changed in this pass; `dev.go`/Taskfiles untouched
  (correct — no dispatch/flag-shape change needed); no new source
  files; no test weakening (all 10 original tests intact and
  passing; assertions only extended).

## 4. Worktree and diff integrity

Start/end status identical: 11 modified + 30 untracked, all
pre-existing (FS1A + MCP + Kernel + Miniapp work). Test
execution created zero repo files (all temp dirs; binaries and
probes in /tmp, removed). The tracked `studio` ELF delta
predates this session. No scope creep: no FS1B/FS2 verbs, no
MCP/broker/releaser/Kernel/rotation/deletion code, no commits.

## 5. F1–F7 independent findings

### F1 — FIXED. Challenge literal `ACTIVATE <app>` from validated
`--app` (`devsecrets.go:392-415`); TTY gate via `term.IsTerminal`
behind package-var seams (no env/flag bypass — zero `os.Getenv`
in file); exact match with CR/LF trim only; case/whitespace/
partial/unrelated/EOF/empty all refuse (executed
`TestConfirmActivateRefusals`); binding displays app, operation,
consequences, remote-name count + staged digest; post-confirm
`rec.App == *app` re-check present (structurally vacuous —
record built from the same variable — harmless defense in
depth; reuse impossible since no token persists); order
validate → inventory → confirm → intent → deploy verified in
code; refusals leave zero flyctl mutations AND zero files
(executed `TestActivateRefusalMakesNoMutation` + my PTY
end-to-end: real terminal accepts exact input, then pre-seeded
receipt refuses with zero deploy calls). Read behavior is
line-identical to `approve.Ceremony` (incl. EOF-with-content
acceptance — inherited convention). Critical Q: no — single
`*app` threading, regex-validated, no stored/alternate identity;
confirm-X-operate-Y impossible.

### F2 — FIXED. Single `flyValueOK` shared by validator and
encoder (`devsecrets.go:729-760`) — agreement structural, not
conventional. Domain: non-empty + `utf8.ValidString` + all
`unicode.IsPrint` + no `"`/`\`, covering CR/LF/TAB/NUL/C0/DEL/
C1/empty/quotes/backslash/invalid-UTF8; accepts punctuation
(`#`, `=`, space), unicode. Byte-exactness proven: accepted
domain ⇒ `%q` emits zero escapes ⇒ flyctl strips one quote
layer (installed-help confirmed) ⇒ round-trip exact. Refusals
name only the variable (executed). 13-value battery executed
green. Coverage delta (in R4): invalid-UTF8, other-C0, C1, `=`,
boundary lengths unpinned though handled. Critical Q: no —
encoder input is gated by the identical predicate.

### F3 — FIXED. Link-publish verified step-by-step
(`devsecrets.go:829-928`): same-dir temp (0600) → write →
chmod → fsync → close-check → `link()` (EEXIST = lose) →
unlink temp → dir fsync (hard error) → Lstat + inode
`SameFile` + 0600 re-verify. Pre-flight symlink/regular/exists
refusals; TOCTOU-safe (link, not Lstat, is the atomic guard).
Intent/final separate paths; pre-existing final blocks intent;
no auto-resume; pre-mutation failures leave zero files;
timeout/cancel/parse → `outcome_unknown`. Concurrency
exactly-one-winner executed (8-way). Critical Q: no —
interleavings resolve to one winner or loud refusal; crashes
leave intent-only (honest unknown) or complete final, never a
false status. Residuals: sync intent omits prompt70 §5B's
operation-ID + managed names; `MkdirAll` deviates from plan's
parent-must-exist (R5).

### F4 — FIXED. Universe = complete `machine list --json`, no
out-of-scope bucket; id-less rows fail the inventory;
stateless/unknown states → unknown bucket; missing →
incomplete; uncorrelated → unknown; started or stable-stop →
verified; incomplete dominates unknown. 9-case matrix executed
(incl. pinned empty→complete); parse matrix executed (both
casings, missing state, garbage, id-less, non-array); E2E
missing-machine blocks complete with per-machine detail;
dedicated single-unverifiable test genuine. No value readback
anywhere. Critical Q: no — any unverified machine forces
incomplete/unknown. Residual: `rollout_complete` means
healthy-post-deploy-over-inventory, not per-machine delivery
proof; machine-run caveat + empty-pin rationale undocumented
(R3). Empty→complete accepted as pinned, transparent
(zero-detail receipt) defined semantics.

### F5 — FIXED. Core matrix genuine and executed: pre-mutation
cleanliness (sync + activate), import/deploy failure →
`failed` + value-free receipt, timeout → `unknown`, verify
failures → `unknown`, post-inventory loss → `unknown`, each
with call-sequence/stdin/receipt-state/secret-absence
assertions. `failed`-for-fast-exit vs `unknown`-for-ambiguity
split accepted as coherent (process-reported failure is
evidence of non-completion; retry idempotent; intent
preserved). Requirement-to-test mapping in §7; second-order
deltas (cancel/oversized/deploy-timeout E2E, manifest pins,
receipt-destination pins, lowercase fallback) in R4 — all share
tested code paths. Critical Q: yes — every mode records
attempted-or-not and known-or-unknown accurately, except R1's
cap-trip path.

### F6 — PARTIALLY FIXED. 1 MiB combined cap enforced during
production (`cappedBuffer` + `Kill` + reap; no
`CombinedOutput` on the flyctl path — grep-clean); 120 s
timeout retained; typed timeout/cancel errors with
expired-context-wins normalization (verified incl. the
select-race: every branch handles trip/expiry correctly);
goroutine/reap lifecycle sound (buffered `done`, all branches
drain; SIGKILL unblockable); concurrent stdout/stderr writes
mutex-guarded (exercised under `-race`); stale `--apply-now`
references eliminated from live source/tests/Taskfiles/docs
(remaining hits are rejection tests + immutable logs).
Defect R1: cap-trip during import/deploy records `failed`
with an EMPTY diagnostic — must be `outcome_unknown` naming
the bound (demonstrated live, §11). Critical Q: no bypass of
the bound and no indefinite continuation — but see R1.

### F7 — FIXED. Single shared `loadManifest` (strict JSON,
version gate, completeness, absolute paths) used by sync
cross-check and both digest paths; canonical form = sorted
mounts + fixed struct field order + sha256. Equivalence
assessed, not assumed: for the flat v1 schema (scalar version
+ uniform mount records), struct order is a total
canonicalization — identical contract to recursive sorted-key
re-encoding on this schema (no nested maps exist to order
differently). Order/format-insensitivity + guest-path
sensitivity executed; both receipts record path + digest +
version (or explicit `none`). Critical Q: no — same loader,
same function, both callers. Residuals: trailing-data
acceptance (demonstrated), unbounded manifest read,
unpinned secret-mapping sensitivity and activate-side
recording (R2).

## 6. Cross-cutting security analysis

Q1 (F1→wrong-app receipt): no — single-variable app threading
+ re-check + per-path receipts. Q2 (manifest vs confirmation):
no window — manifest loaded once pre-confirm, digest displayed
and recorded; cross-command skew detectable via digests. Q3
(F2→F5 leaks): no — refusal errors name-only by construction;
notes scrubbed or value-free by stdin-absence. Q4 (F6→F3):
YES for cap-trip — R1. Q5 (F4→false final): no — `Status`
(deploy exit) and `Rollout` (coverage) are honest separate
axes; non-complete verdicts error loudly. Q6 (finalize failure
obscuring mutation): no — joined errors + persisted intent.
Q7 (concurrent ops): no shared local state; same-path races
resolve to one winner + loud losers; re-deploy on manual
recovery is idempotent-valued. Q8 (stale/retry): no auto-
resume; stale pendings block loudly; re-confirmation always
required. Q9 (shared-helper regression): none — all 10
original tests pass unmodified; sync-only paths byte-identical
in behavior. Residual observation (no finding): staged-set
digest is bound at confirm time without post-confirm re-list;
a concurrent vault writer could skew it — requires attacker
vault-write (already fully privileged); single-operator
discipline suffices.

## 7. Failure matrix requirement-to-test mapping

| prompt70 §7 scenario | Test(s) | Mode |
|---|---|---|
| Sync: initial list failure | `TestSyncPreMutationFailureLeavesCleanState` | executed |
| Sync: import failure | `TestSyncImportFailure` | executed |
| Sync: import timeout | `TestSyncImportTimeoutIsUnknown` | executed |
| Sync: import cancellation | `TestRunFlyCancel` (unit; same `isAmbiguous` path) | partial (R4) |
| Sync: output too large | `TestRunFlyOutputCap` (unit) | partial (R4; +R1 defect) |
| Sync: post-list failure / name mismatch | `TestSyncVerifyFailuresAreUnknown` (2 sub) | executed |
| Sync: intent/finalize failure | unit (`TestPublish*`); E2E wiring code-read | partial (R4) |
| Activate: confirmation refusal | `TestActivateRefusalMakesNoMutation` | executed |
| Activate: pre-list failure | `TestActivatePreMutationFailureLeavesCleanState` (inventory leg; secrets-list leg shares path) | executed+partial (R4) |
| Activate: deploy failure | `TestActivateDeployFailure` | executed |
| Activate: deploy timeout/cancel | unit only; no sleep-deploy stub mode | partial (R4) |
| Activate: post-inventory loss / mismatch | `TestActivatePostInventoryUnknown`, `TestActivateRolloutIncomplete` | executed |
| Activate: intent/finalize failure | unit; E2E wiring code-read | partial (R4) |
| Parsing: invalid JSON / malformed / both spellings | executed (machines both casings; secrets lowercase code-read) | executed+partial (R4) |
| Manifest: unknown/incomplete/relative | code-read only | gap (R4) |
| Invalid app / receipt destinations | app executed; destinations code-read | executed+partial (R4) |

## 8. Fourteen preserved invariant-to-code-to-test mapping

1. Sync cannot activate — `flyImport --stage` literal; sole-`flyDeploy`-caller — `TestSecretsSyncApply` (+P5 probe). HOLDS.
2. `--apply-now` rejected pre-subprocess — no such flag; parse-first — `TestSecretsSyncRejectsApplyNow` (+P1 probe). HOLDS.
3. Literal staged import — `flyImport` hardcoded argv — call-log assertion. HOLDS.
4. Activate separate, no dotenv/import — distinct verb, zero stdin — `TestSecretsActivate` (+P6 probe). HOLDS.
5. Selection predicate — `selectManaged` unchanged — `TestSelectManagedClauses`. HOLDS.
6. Tenant never ambient — tenant+secret skip branch unchanged — synthetic-registry test. HOLDS.
7. `*_FILE` cross-check — `checkFileVars` + shared loader — `TestCheckFileVars` + E2E refusal. HOLDS.
8. Stdin-only values — `exec.CommandContext` + bytes.Reader; no shell — byte-exact stdin test. HOLDS.
9. No values in outputs — scrub + names-only + leak scans — scan tests + evidence grep. HOLDS.
10. Drift names-only/non-destructive — `driftNames`, never-delete — `TestDriftNames` + dry-run. HOLDS.
11. Unmanaged reported — same. HOLDS.
12. No plaintext readback — no such code path exists (grep-clean). HOLDS.
13. Taskfile dry default — task defs unchanged — `--dry` print. HOLDS.
14. Distinct receipts/identities — separate verbs/paths/modes + intent/final split — shape tests. HOLDS (strengthened).

## 9. Independent verification commands and results

- `go build ./...` — ok. `go vet ./cmd/studio/ ./secrets/` —
  clean. `gofmt -l` — clean. `task --list` — parses.
- Targeted `-race` (34-test FS1A selection incl. all new
  tests) — ok. Full `go test ./cmd/studio/` — ok (18.9s).
  `go test ./secrets/` — ok.
- /tmp binary + sentinel-flyctl probes (removed): P1
  no-clobber refusal pre-mutation (sync + PTY-confirmed
  activate); P2 trailing-manifest acceptance (R2); P3
  cap-trip → `failed` + empty note (R1). Real-TTY ceremony
  verified via `script(1)`.
- NOT RUN: live Fly (prohibited); full-root suite (unrelated).
- Category ledger: all PASS/FAIL claims above are category 1
  (executed) except explicitly code-read items (category 2):
  deploy timeout/cancel E2E, manifest pins, lowercase
  fallback, kill-vs-exit timing subtleties. Nothing claimed
  from the implementer's transcripts.

## 10. Confirmed limitations and unverified assumptions

- flyctl machine-list JSON shapes grounded in `--help`/docs,
  never live output; parser fails closed on deviations.
- `rollout_complete` = healthy-post-deploy over full
  inventory, not per-machine byte-delivery proof (unobservable
  without forbidden readback); machine-run caveat applies.
- Staged-set digest bound at confirm time (no post-confirm
  re-list); concurrent vault writers out of scope.
- Empty-inventory → `rollout_complete` is pinned defined
  semantics (transparent zero-detail receipt).
- `studio` ELF delta and MCP/roadmap changes predate this
  pass; untouched and out of scope.

## 11. Findings requiring remediation

### R1 [Medium] — Cap-trip during mutation misclassified as `failed` with empty diagnostic

- File/function: `runFlyCtx` (`devsecrets.go:958-996`) →
  `isAmbiguous` (`devsecrets.go:1021`) → sync `devsecrets.go:
  246-256` / activate `:339-348`.
- Repro: stub `secrets import` emitting >1 MiB then exit 0 →
  receipt `status: failed`, CLI/note empty (`import: `).
- Root cause: bound errors are untyped (`fmt.Errorf`) so
  `isAmbiguous` misses them though stdin reached a live
  child (post-send ambiguity); messages render `out` (nil)
  instead of `err`.
- Impact: possibly-mutated vault recorded as definite
  failure; operator cannot distinguish from clean failure.
- Fix: typed ambiguous cap error recognized by
  `isAmbiguous`; include `err` in Note/message. Tests:
  cap-trip-during-import and during-deploy → `outcome_unknown`
  + bound-naming note.

### R2 [Low] — Manifest loader accepts trailing data, unbounded read

- `loadManifest` (`devsecrets.go:658-681`): single `Decode`
  (P2: trailing garbage accepted); `os.ReadFile` uncapped.
- Fix: trailing-data reject (admit.DecodeManifest precedent)
  + size cap. Tests: garbage refused, oversize refused,
  secret-mapping sensitivity, activate-side recording pin.

### R3 [Low] — Rollout semantics undocumented re machine-run + empty pin

- `classifyRollout` (`devsecrets.go:481-531`) + receipt
  `Rollout` field. Fix: document precise meaning in runbook
  + receipt note key; T3 must characterize the dev app's
  machine set.

### R4 [Low] — Second-order F2/F5 coverage deltas

- Missing pins enumerated in §7 table (cancel/oversized/
  deploy-timeout E2E, manifest cases, lowercase fallback,
  receipt-destination cases, invalid-UTF8/C1/other-C0/`=`/
  boundary values, pre-seeded-receipt E2E). All share tested
  code paths; no live defect indicated. Fix: add pins.

### R5 [Low] — Sync intent omits prompt70 §5B fields; MkdirAll deviates from plan

- `activationIntent` lacks operation ID + managed names for
  sync intents; `publishFileNoReplace` creates parents
  (`devsecrets.go:863`) where the plan required parent-must-
  exist (symlinked parents redirect publication). Fix: record
  op ID + scope in intent; refuse missing parents (or
  document + test the MkdirAll choice).

## 12. Final recommendation

Remediate R1 (required for unknown-honesty), fold R2–R5 as
bounded hardening, re-run this review's §9 battery plus the
new pins. No redesign indicated; the F1–F7 architecture is
sound and the bulk is genuinely proven. WU-FS1A closure also
still requires Owner-terminal T3 live acceptance (unchanged).
