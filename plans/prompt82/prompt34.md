# Scoped Adversarial Re-Review — Prompt33 Duplicate-Key Hardening (Prompt34)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt33 R-2 final hardening (commit `beffd03`): YAML-aware duplicate `check:` detection in `policy/frameworkmanifest.go`. R-1 (charter completeness) was closed by Prompt32 — preserve it unchanged. OBS-A/OBS-B and all prior E-1/E-2 protections must remain intact. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. reviews/prompts/posts; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `beffd03`; range `f8e9814..beffd03` (single fix commit + evidence/tracker). Read `prompt31.md` R-2, `adv_review_prompt32.md` R-2 residual text, the `beffd03` diff, and `plans/evidence/v0-2-0-impl/g5-r2-yaml-hardening-v1.log`.

## 3. Scope (exactly the R-2 spelling/semantics residual)

1. **Semantic duplicate detection:** quoted (`"check":`, `'check':`), commented (`check: # ...`), and plain spellings of the check task key must count as the same key; duplicates rejected in ALL completeness combinations (first-complete/second-incomplete, first-incomplete/second-complete, duplicate-complete). Probe beyond shipped tests with overlay/temp bytes: mixed spellings in both orders, duplicate with trailing comment on the completing block, duplicate where second block has no cmds, duplicate `tasks:` top-level key, duplicate `cmds:` inside check.
2. **No false counting:** strings/comments containing `check:`, nested `check:` under other tasks, and unrelated keys must not count. Flow-style complete composition must validate (YAML semantics = Task semantics). Confirm shipped `Taskfile.framework.yml` (14 checks) still validates clean through the YAML parser.
3. **Unsupported shapes fail closed:** alias cmds/check values, non-mapping tasks/check, non-scalar cmds items, unparsable YAML — all rejected, never approved by guessing. Try additional ambiguous shapes (merge keys `<<:`, anchors on cmds sequence, block scalars in cmds items).
4. **Preservation:** prior E-1 protections (decoy indents — now subsumed by YAML structure), OBS-A/OBS-B behaviors, and G5-02..G5-07 accepted work unchanged (diff inspection: only parser + tests + go.mod/inventory/runtime-go.mod + evidence/tracker in range; dependency promotion recorded deliberately — judge whether inventory recording is complete and runtime hand-recorded indirect line is sound given the stated tidy blocker).
5. **Manifest/gate integrity:** manifest unchanged and valid at HEAD (digests current); `task framework:check` green.

Out of scope: repeating Prompt30/32, charter/TB approvals (owner), G6, hosted ops.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./policy/ -run TestFramework -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run at `beffd03` tree claimed EXIT 0, transcript `localgate-20261212T002057Z-p2777486`; reproduce, do not carry).
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt34.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (R-2 fully closed incl. spellings; G5 acceptable pending owner charter/publication decisions) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion).
- **Per-check disposition:** §3 items 1–5 CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize push/PR/merge, charter/TB-v2 approval, hosted operations, or release.
