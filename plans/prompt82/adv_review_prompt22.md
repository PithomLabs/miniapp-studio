# Scoped Adversarial Re-Review — Prompt21 OBS-1/OBS-2 Remediation (Prompt22)

## Review identity

| Field | Value |
|---|---|
| Repository | `PithomLabs/miniapp-studio` |
| Worktree | `/home/chaschel/Documents/go/worktrees/studio-v02-impl` |
| Branch | `vision/v02-impl` (local only) |
| Verified HEAD | `70b1541` (`c3208df` fix + `70b1541` docs commission), pinned 2026-12-11T14:22Z, unchanged at gate completion |
| Remediation range | `6525f88..c3208df` (single fix commit); `70b1541` is docs-only |
| Fix contents | `policy/frameworkmanifest.go` (+111), `policy/frameworkmanifest_test.go` (+56), `plans/evidence/v0-2-0-impl/g309-composition-hardening-v1.log`, canonical tracker line |
| Worktree condition | Preserved dirt untouched: `AGENTS_CONTAINER.md` (M); untracked `CONTAINERS.md`, `adv_review_prompt21.md`, `milestone6.md`, `prompt19_post.md`, `prompt20.md`, `roadmap4_progress.md`; gate-generated `localgate-*` evidence excluded. |
| Date | 2026-12-11 |
| Method | Narrow read-only re-review of OBS-1/OBS-2 only: source and diff inspection, executed mutations, independent parser-evasion probe via `go test -overlay` (real tree never modified), and a fresh full `task framework:check`. No fixes, commits or pushes. Managed-container inventory empty afterward. |

---

## Verdict

**APPROVE.**

OBS-1 and OBS-2 are closed. The composition validator now parses the actual `cmds:` list instead of substring-scanning the file; comment masking is rejected by executed test and by my independent probe; the removal mutation is executed rather than inspected; the mandated check set is unchanged and the manifest remains valid. The fresh full composed gate is green.

Prompt21's APPROVE for G3 stands accepted, pending the owner's publication decision. Two new parser-hardening observations (below) are non-blocking and do not reopen OBS-1/OBS-2.

---

## Per-check disposition (Prompt22 §3)

### 1. Parser correctness — **CLOSED** (with two hardening observations)

`ValidateFrameworkComposition` (`policy/frameworkmanifest.go:332`) now:
- parses only real `cmds:` list items via `parseTaskfileCmds` (`:391`), skipping blank and comment lines;
- normalizes `go run ./cmd/frameworkgen…` → `framework:manifest` and `task X` / `task: X` → `X` (`normalizeCompositionEntry`, `:366`);
- enforces strict set equality with `FrameworkManifestChecks`: missing, duplicate and unknown entries all fail closed (`:332-364`);
- fails closed when no `cmds:` list exists;
- is called on the real Taskfile bytes from `ValidateFrameworkManifest` (`:277`).

Independently probed with reviewer-owned test bytes through `go test -overlay` (no repository file created):

| Construct | Result |
|---|---|
| Valid 12-check composition | ACCEPT (correct) |
| `- task: policy:check` mapping form | ACCEPT (supported normalization) |
| CRLF line endings | ACCEPT (parses correctly) |
| Quoted entry `- "task policy:check"` | REJECT |
| Flow style `cmds: [...]` | REJECT (unparsable composition) |
| Block scalar `- |` containing the token | REJECT |
| Anchor `- &x task …` / alias `- *x` | REJECT |
| Removed line + token left in `desc:` comment | REJECT (OBS-2 case) |
| Decoy after dedent | REJECT |

**E-1 (hardening, non-blocking):** list items are captured before the dedent check (`policy/frameworkmanifest.go:391-420`), so a list item at a *lower* indentation than the `cmds:` key is counted. A removed real line can be compensated by such a decoy. This requires YAML that `task` itself cannot parse, so it cannot mask a removal in a working Taskfile.

**E-2 (hardening, non-blocking):** only the first `cmds:` block in the file is parsed. If a second task with `cmds:` is ever placed before `check` in `Taskfile.framework.yml`, validation would inspect the wrong block and could accept an incomplete `check`. Today `check` is the only task with `cmds:` in that file, and any edit also breaks the manifest's Taskfile digest pin until deliberately regenerated.

### 2. Executed mutations (OBS-1) — **CLOSED**

`TestFrameworkCompositionExecutedMutations` (`policy/frameworkmanifest_test.go:98`) executes taskfile-level mutations against rendered fixture text (`validTaskfileText`, `:81`): removed composition line, removed line with the token retained in a comment (OBS-2), duplicate entry, unknown extra entry, and absent `cmds:` list. Each is required to be rejected. This is genuine mutation execution, not only manifest-list removal. Fresh run: PASS.

### 3. No gate weakening — **CLOSED**

`git diff --name-only 6525f88..c3208df` contains only the validator, its test, the evidence log and the canonical tracker. `Taskfile.framework.yml` is unchanged and still composes exactly the 12 mandated entries (`frameworkgen -check`, `dev:check`, `policy:check`, `kernel:check`, `kernel:test`, `sdk:offline`, `sdk:test`, `skills:check`, `runtime:test`, `t1:test`, `dev:test`, `runtime:test:db`). `framework-contract/v0.2.0.json` is unchanged and remains valid (`TestFrameworkManifestShippedValid` PASS, digest intact).

### 4. Evidence honesty — **CLOSED**

`g309-composition-hardening-v1.log` claims match reproduced behavior: the validator-only scope, the executed mutation list, the unchanged Taskfile/manifest, and the post-fix gate. Its cited P7 transcript directory (`localgate-20261211T141203Z-p2295536`) exists with `go-test.jsonl` and `proof.json`. My independent run reproduced the same gate outcome (below), so the claim is corroborated rather than carried.

---

## Gate results (freshly executed at `70b1541`)

| Gate | Exact command | Result | Detail / transcript |
|---|---|---|---|
| Focused policy tests | `go test ./policy/ -run 'TestFramework' -count=1 -v` | **PASS** | `TestFrameworkManifestShippedValid`, `TestFrameworkManifestMutationsFailClosed`, `TestFrameworkCompositionExecutedMutations` all PASS |
| Composed framework gate | `task framework:check` | **PASS (exit 0)** | Every composed step green; no failing step |
| ├ manifest | `go run ./cmd/frameworkgen -root . -check` | **PASS** | candidate matches canonical sources |
| ├ dev:check / policy / kernel static | composed tasks | **PASS** | static clean; policy gates passed; MODULE-BOUNDARY-OK |
| ├ kernel tests | `task kernel:test` | **PASS** | 203/54/7 (exact pin) |
| ├ sdk offline + tests | `task sdk:offline`, `task sdk:test` | **PASS** | 29/0/0 (exact pin) |
| ├ skills | `task skills:check` | **PASS** | no drift |
| ├ runtime hermetic | `task runtime:test` | **PASS** | 63/262/6 (exact pin) |
| ├ t1 | `task t1:test` | **PASS** | 217/22/0 (exact pin) |
| ├ P7 local gate | `task dev:test` | **PASS** | 249/0/3, pkgs=5, 58s; transcript `plans/evidence/test-overhaul/localgate-20261211T143142Z-p2314378/` (proof exit 0) |
| └ runtime PG18 | `task runtime:test:db` | **PASS** | all packages `ok` under `-race`, incl. `runtime/execb` 185.093s, `runtime/fx` 16.767s | shell transcript `sh_26580fbe4001U52jquQMmz3Ict` |
| Container inventory | `docker ps -a --filter label=studio.devtest.managed=true` | **PASS** | zero managed containers remaining |

Nothing required by this review is NOT RUN. Hosted/provider legs remain out of scope (owner-terminal, G6-02/G6-03).
