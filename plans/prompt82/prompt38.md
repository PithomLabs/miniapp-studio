# Scoped Adversarial Re-Review — Hosted-Neon Branch Picker (Prompt38)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the branch-picker remediation (`b9e3323` + this commission): the `studio dev hosted-neon` selector and the reworked `scripts/g6/hosted-neon.sh`. Prior approvals (Prompt21–36 chains) stand unless this change regresses them. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. reviews/prompts/posts; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `b9e3323`; range `9cbeca3..b9e3323` (single fix commit + evidence/tracker + this prompt). Read the owner UX amendment (branch picker built into `task g6:hosted-neon`, no manual hostname/ID entry, reuse `bind.go` mechanisms), `cmd/studio/hostedneon.go`, reworked `scripts/g6/hosted-neon.sh`, changed `cmd/studio/dev.go` dispatch, `policy/provision_guards_test.go` allowlist addition, and `plans/evidence/v0-2-0-impl/g6-hosted-picker-v1.log`.

## 3. Scope (exactly the picker)

1. **Reuse integrity:** listing/parsing/denylist/protected-marker/streaming mechanisms are the bind.go ones (no parallel Neon API implementation, no new auth path). DSN bytes stream file→file and never pass through memory prints/logs; errors scrubbed.
2. **Selector semantics:** single/configured project auto-selects without a screen; multiple projects → numbered selector; branch list ALWAYS displayed with name/id/protection/version-if-present; protected, denylisted (production/prod), and markerless branches visibly ineligible; selecting ineligible refreshes and re-prompts (never silently substitutes); EOF/invalid input aborts before any leg; eligibility computed BEFORE any fetch.
3. **Attestation:** displayed project+branch+host confirmed explicitly (y/yes) before selection is written; decline/EOF aborts with selection absent and DSN temp deleted. `KERNEL_SCRATCH_STAMP` must equal the confirmed DSN host — never auto-derived without the confirmation step. Host mismatch (branch endpoint hint vs DSN host) aborts.
4. **Env assembly:** loader remains strictly allowlisted (exact key set, 0600, no eval of config text, values never printed); temp files cleaned on success/abort/EOF; shell fixture proves no secret reaches transcripts/stdout.
5. **Preservation:** stamp/T2/decision1 leg sequence and transcript+leak-scan discipline unchanged; OBS-A/OBS-B/symlink/G5-02 protections unaffected (spot-run their suites); dbenv allowlist addition justified and minimal (hostedneon.go only).

Out of scope: executing the hosted workflow against a real Neon account (fixture-only by design), repeating Prompt36/37, charter/TB approvals, Fly legs.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./cmd/studio/ -run TestHostedNeon -count=1` and `bash scripts/g6/hosted-neon_test.sh` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run claimed EXIT 0, transcript `localgate-20261212T121654Z-p3146778`; reproduce, do not carry).
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt38.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (picker sound; owner may run the single invocation) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion).
- **Per-check disposition:** §3 items 1–5 CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced (overlay/fixture probes encouraged).
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize executing the hosted workflow, pushing, merging, signing charter/TB-v2, or release.
