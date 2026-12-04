# Adversarial Code Review — M3 Closeout, T2 Legs, and T2 Runner Changes

You are an independent adversarial reviewer. The implementer claims
**M3 — REAL LOCAL AGENT LOOP COMPLETE** on the strength of green T2
legs, three T2 fixes, and a `t2-run.sh` streaming change. Your job is
to try to break that claim with evidence.

Design authorities: `plans/evidence/wu-mcp2/m3-closeout.md`,
`plans/evidence/wu-mcp2/t2-tools-v3.log`,
`plans/evidence/wu-mcp2/t2-mcp-v1.log`,
`plans/prompt74/todo.md` (M3 section).

## 1. Review mandate

Verify or refute, from source and evidence (never from summaries):

1. T2 leg 1 (tools) genuinely passes because the underlying defects
   were fixed — not because tests were weakened, narrowed, or
   taught to accept corrupt behavior.
2. T2 leg 2 (mcp) genuinely executed live (4/4, 0 skips) and its
   evidence is coherent (header, target, timing, content).
3. The `t2-run.sh` streaming change preserves secret hygiene,
   exit-code fidelity, and versioned-evidence guarantees.
4. The M3 COMPLETE verdict follows from T1+T2+T3 evidence jointly,
   with correct target-revision accounting.

## 2. Establish the review baseline

Repo `/home/chaschel/Documents/go/miniapp-studio`, branch `main`.
Record HEAD SHA, worktree dirty count, and confirm which files the
T2 runs executed against (the runs executed at HEAD `2b5ce5f` plus
an uncommitted tree — verify the T2 fixes were present in that
tree and identify every other dirty file that could have affected
the runs). Containers `kernel-pg16/18` are irrelevant here; do not
stop, remove, or clean anything.

## 3. Adversarial review of the T2 leg-1 fixes

Inspect the actual diffs, not just the descriptions below.

### Reported fixes (all must be re-derived)

1. `TestAgentClaimRound`: swapped test locals (`conv, buildID :=`
   vs `(buildID, turnID)` returns) — test-only fix.
2. `TestAgentProgressRound` oversize: expectation changed from
   `invalid arguments` to schema `invalid-input`, plus a no-new-
   events proof.
3. `TestAgentSubmitDenials` cross-tenant: implementation reorder
   in `agentSubmitResult` (tenant-scoped `requireBuild` before
   digest verification) so foreign builds report `not found`.
4. Same-test oversize-summary + artifact-overflow: same schema-
   first disposition as (2); bad-outcome key omission (`delete`
   instead of nil); valid-submit-at-end no-partial-state proof.

### Required adversarial questions

**Fix vs weakening (for each of the four):**

- Does the change make a false assertion true, or a true contract
  executable? Would the new assertion still catch the original
  defect class if reintroduced?
- For (2) and (4): is schema-first rejection the designed boundary
  order (prove from `tools/register.go` + dispatch path), or does
  the code check own inputs the schema cannot see? Is the added
  no-write/state proof sufficient — could a partial write evade
  both the error assertion and the proof query?
- For (1): prove the swap claim from the helper signature and all
  call sites (is line 69 the only swapped site? what would a
  second swapped site do to leg-1 results?).
- For the valid-submit-at-end proof: is success deterministic
  (lease window, idempotency keys, build status preconditions)?
  Could it pass while partial state exists?

**Security of the reorder (3):**

- Does existence-before-authz-detail hold for EVERY submit path
  (wrong digest, wrong generation, cross-agent, cancelled,
  terminal)? Enumerate which error each combination returns
  pre- and post-reorder and confirm no sibling assertion broke
  for the wrong reason.
- Lock analysis: `requireBuild(..., forUpdate=true)` now runs
  before the pure-CPU digest check. Quantify the added lock hold
  (microseconds?) and confirm lock order vs `leaseOf` is unchanged.
  Could an unauthenticated caller now hold build-row locks longer
  in a way that enables contention abuse?
- Denial auditing: does anything audit (or count audits of)
  submit denials such that denied→not-found changes security
  telemetry? Check `app.audit_events` assertions across the file.
- Is `not found` for malformed cross-tenant requests the specified
  contract (cite the test comment + wrong-build sibling), or
  should malformed requests deny while only well-formed foreign
  requests 404? If the latter, the test (not the impl) is wrong —
  say so with the insecure-consequence analysis for both orders.

## 4. Adversarial review of T2 leg-2 evidence

- Recompute from `t2-mcp-v1.log`: pass/fail/skip counts, package
  outcomes, durations. Confirm 412s of `mcp` package time is
  consistent with live execution (not skips, sleeps, or retries).
- Header coherence: `utc`, `target`, `command` vs file mtime, run
  HEAD, and the tools-leg timestamps. The closeout claims the
  header is correct after a timezone check — redo that check
  independently (system zone `+0800`).
- Confirm no other `t2-mcp-*` log exists that contradicts v1, and
  explain (from `t2-run.sh` + `mcp_next_log`) why this run landed
  in v1.
- Cross-check: does anything in the leg-2 log suggest tests ran
  against a different target than claimed (migration versions,
  schema shapes, error strings)?

## 5. Adversarial review of the `t2-run.sh` streaming change

Files: `scripts/mcp/t2-run.sh` (`run_leg`), `scripts/mcp/lib.sh`
(`mcp_redact`, `mcp_redact_selftest`).

- Secret hygiene: prove terminal bytes are post-redaction in all
  paths (including canary-failure abort and mid-leg kill). Is
  there ANY path where unredacted bytes reach the terminal or the
  log? Examine pipe order, `tee` placement, and stderr/stdout
  separation (is stdout still machine-clean?).
- Canary soundness: `mcp_redact_selftest "$PATTERNS" "$DSN"` passes
  the DSN as a shell function argument — prove it never appears in
  `ps` output, xtrace (forbidden + tested), or error text. What if
  `$DSN` is empty (canary skipped by `[ -n "$DSN" ]`)? Is skipping
  sound — i.e., can the DSN file be empty while secrets flow?
- Streaming correctness: the line-wise rewrite claims byte-
  identity for single-line secrets — prove or refute (empty input,
  input without trailing newline, multi-occurrence lines, secret
  at line edges). Assess the documented multi-line-secret residual
  honestly: which current secrets could contain `\n`, and what
  breaks if one ever does?
- Exit fidelity: prove the producer's exit status propagates
  through redact+tee under `pipefail` in all combinations
  (producer fail/success × redact fail/success × tee fail, e.g.
  closed terminal). What exit does the leg report if `tee` dies
  but tests pass?
- Shared-library blast radius: `mcp_redact` is used by five
  scripts (t2 + four t3 scripts). For EACH caller, state whether
  line-streaming changes observable behavior (especially
  `t3-check.sh`, which greps the stream for "connected" — does
  early-match/short-circuit behavior change?).
- Backstop interaction: the post-leg DSN grep + `rm` + exit 4 —
  still correct with streaming (terminal already saw the bytes)?
  State the residual precisely.

## 6. M3 verdict audit

- Re-derive M3 from its three inputs: T1 logs (do the cited files
  exist and show what the tracker claims?), T2 logs (this review),
  T3 (`t3-agent-run-v5.log` + the three T3 fixes — spot-check each
  fix exists at its cited path and the v5 log shows 7 green steps).
- Target-revision accounting: the closeout claims both legs ran at
  `2b5ce5f` + dirty tree including the T2 fixes. Verify: (a) HEAD
  history around the run window, (b) that the fixes were present
  (file mtimes vs run window, or content checks), (c) enumerate
  the OTHER dirty files at run time and argue for each that it
  could not have affected T2 (or flag it if it could).
- Tracker consistency: every checked box in the M3 section must
  have its evidence pointer on disk with matching content.

## 7. Review method and permitted actions

- Read-only on source, tests, trackers, ADR, and evidence. ONE new
  artifact allowed (this review's report, path below).
- You MAY run: `gofmt -l`, `go vet`, `go build`, `task mcp:test`,
  `go test ./scripts/`, `go test ./tools/` WITHOUT any database
  env (live tests skip), and shell-only probes (no live Neon).
- You MUST NOT: run live Neon legs (`task mcp:t2`, anything needing
  `dev:bind` files), modify any file except the report, commit,
  stash, reset, clean, or stop/remove containers.
- Reproduce analytically (trace + targeted unit-level probes),
  not by re-running live legs. Where live re-execution is the only
  decider, say so explicitly and mark the claim UNVERIFIED rather
  than passing it.

## 8. Required review report

Write exactly one file:

`plans/evidence/wu-mcp2/adversarial-m3-review.md`

### A. Executive verdict

One of: **M3 CONFIRMED** / **M3 BLOCKED** (with numbered findings
+ severities: Blocker/Medium/Low).

### B. Reviewed baseline

HEAD, dirty count, run-window reconstruction, container state.

### C. Findings

Each: ID, severity, file+line location, violated requirement,
deterministic evidence (log excerpt or probe transcript),
impact, and concrete fix or proof request. Cover at minimum: the
four T2 fixes, leg-2 evidence, streaming change (all six §5
bullets), and target accounting.

### D. Invariant assessment

PASS/FAIL/UNVERIFIED with one-line evidence each: no-test-
weakening; no-existence-oracle; schema-first boundary order;
secret hygiene (log + terminal); exit fidelity; versioned
evidence integrity; T1+T2+T3 joint M3 satisfaction.

### E. Remaining actions

Numbered, owner/agent sorted, minimal to close.

No second review cycle is intended: be thorough, be adversarial,
be evidence-backed, and be specific enough that each finding is
actionable without follow-up questions.
