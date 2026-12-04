# Adversarial Review — M3 Closeout, T2 Legs, T2 Runner Changes

Brief: `plans/prompt74/prompt76.md`. Authorities: `m3-closeout.md`,
`t2-tools-v3.log`, `t2-mcp-v1.log`, M3 tracker. Read-only; one new
artifact (this file). No live Neon executed; no containers touched.

## A. Executive verdict — M3 CONFIRMED

All four T2 fixes re-derived as true fixes (no weakening); leg-2
evidence coherent and live; streaming preserves bytes, hygiene,
and exit fidelity for its purpose; M3 follows from T1+T2+T3 with
reconciled target accounting. Three Low findings (t3-check
SIGPIPE latency, unpinned code-layer bounds, temp litter on
kill) + four observations. None blocks M3.

## B. Reviewed baseline

HEAD `2b5ce5f` ("M5 complete", 2026-12-04 03:51 +0800); branch
`main`; 81 dirty entries at session start, 84 at end (delta = this
report + transient concurrent-session activity: a parallel agent
touched admit/* 09:08–09:10, out of scope). Birth audit proves this
report the sole file created by this review; every in-scope file
predates the session, so all reads and gates are stable. Run window
(all +0800): tools-v3 08:12:48–08:32:33, mcp-v1 08:32:33–08:39:59
Dec 4.
`task mcp:t2` runs legs sequentially (Taskfile deps), matching
back-to-back timestamps. T2 fixes present: `tools/agent.go`
(04:03), `agent_test.go` (07:50). System zone now PST; log/mtime
offsets make conversions unambiguous (redone below).

## C. Findings

### F1 [Low] — Streaming regresses t3-check.sh: SIGPIPE race + log truncation

- `scripts/mcp/lib.sh` (`mcp_redact`) × `t3-check.sh:18`
  (`... | tee -a LOG | grep -qi` under pipefail).
- Whole-read redact held all bytes until producer EOF, so
  `grep -q`'s early exit could not kill `tee` mid-stream.
  Line-streaming lets grep exit while tee still writes →
  SIGPIPE → tee 141 → pipefail reports failure + the LOG
  LOSES tail bytes (proven: 400-line shape fails 143/150 new
  vs 0/150 old, with divergent log bytes).
- Real `opencode mcp list` output (~17 lines): 0/300 both —
  latent today, probability grows with output size/load.
  Collected M3 evidence unaffected (pre-change runs passed).
- Fix: drop `-q` (drain to EOF; exit code still signals match).

### F2 [Low] — Code-layer bound checks unpinned

- `tools/agent.go:361,445` (size/enum checks) are unreachable
  via the framework (schema fires first — proven) and no test
  invokes handlers directly (grep-clean). The "defense in depth
  for non-schema callers" is correct but unproven.
- Fix: direct-handler oversize/enum tests bypassing `svc.Invoke`.

### F3 [Low] — DSN sidecar litters /tmp on abnormal exit

- `t2-run.sh:44-46,86`: `PATTERNS` (0600, raw DSN) shredded only
  on normal completion; no trap. Mid-leg kill leaves it.
- Fix: `trap 'rm -f "$PATTERNS"' EXIT` (note: must not clobber
  the intentional exit-4 `rm` semantics — idempotent).

### Covering the required scope (no finding)

- **Fix 1 (swap):** `createBuild` returns `(buildID, turnID)`;
  all 16 call sites use `buildID, _`; old line 69 the sole
  anomaly. Test-only correction; a second swap would fail loud
  on id mismatch. PASS.
- **Fix 2/4 (schema-first):** bounds equal (8192/4096/64 in
  both layers); framework `Invoke` validates schema before
  Authorize/idempotency/handler (service.go:134); single
  schema source (`register.go` → live registry; `schema.json#`
  is the validator's synthetic resource name, no second file).
  New assertions still catch regressions (schema-bound removal
  yields the wrong error text → red; full removal → success →
  red). No-write proofs sufficient (handlers never run; single
  write sites post-validation). Valid-at-end deterministic
  (fresh key, live lease, unsubmitted build; catches blocking
  partial state; orphans structurally impossible). PASS.
- **Fix 3 (reorder):** only behavior change is invisible-target
  + bad-digest: denied→not-found; full 6-case sibling matrix
  re-derived, others identical. No oracle exists in EITHER
  order (digest is self-referential to caller tenant) — the
  change makes `denied` mean visible-target auth failure per
  the pre-existing specified contract (test comment + sibling).
  Added lock hold ≈1µs (unkeyed SHA-256); no new lock edges
  (leaseOf lock-free; order unchanged); wrong-tenant spam
  locks nothing. Audit impact zero (all handler errors audit
  identically as invoke/failed, message-free). PASS.
- **Leg 2:** 4/4 PASS, 0 fail/skip; 411s tests ≈ 412s package
  (live serial); header↔mtime↔leg spans coherent in both legs
  (timezone independently redone); only v1 exists (first-free
  versioning); no target-mismatch signals; durations match
  live execution, not skips. PASS.
- **Streaming:** byte-identity proven 9/9 edge cases incl. 5MB
  line; terminal/log post-redaction on all paths; canary
  sound (same-process args, xtrace ban tested over all
  scripts) incl. fail-closed whitespace/multi-line DSN;
  empty-DSN skip sound (no live run possible); exit matrix
  exact-or-conservative (tee death → failure, never false
  pass); backstop residual stated (terminal may have seen
  bytes on a trip; log removed); per-caller analysis: t2
  intended ✓, t3-check F1, others timing-only. PASS w/ F1.

## D. Invariant assessment

- no-test-weakening — PASS (all four fixes re-derived; v1→v3
  failure progression matches).
- no-existence-oracle — PASS (uniform 404; proven no oracle
  either order).
- schema-first boundary order — PASS (framework order + single
  source proven).
- secret hygiene (log + terminal) — PASS (post-redaction
  everywhere; F3 litters file, not terminal).
- exit fidelity — PASS (matrix proven; tee death → failure).
- versioned evidence integrity — PASS (never-overwrite;
  header/target/timing coherent).
- T1+T2+T3 joint M3 satisfaction — PASS (T1 51+49 cited logs
  match; T2 25+4 green; T3 v5 7 steps/7 exits/0 errors/0 cost
  + three fixes at cited paths; target `2b5ce5f` + dirty tree
  reconciled: T2 fixes + DSN-guard/comment/additive files
  present, none affecting the tools/mcp test closures;
  post-run additions (streaming, go.mod, policy/, river/)
  outside the run tree; mid-run server.go is comment-only).

## E. Remaining actions

1. [agent] F1: drop `-q` in t3-check.sh (+ document why).
2. [agent] F2: direct-handler bound/enum tests.
3. [agent] F3: EXIT trap for PATTERNS.
4. [owner] None — M3 stands as filed.

Observations (non-actionable): non-DSN secrets never in
patterns (by design); unbounded redact line memory; partial
logs on kill need tail-marker discipline; concurrent same-stem
runs would interleave (operator discipline).
