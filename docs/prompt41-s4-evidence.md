# S4 evidence — OPS wizard

## Built

- `wizard/wizard.go`: conversation engine (`Run` over io.Reader/
  Writer, no direct stdin coupling). One question at a time;
  multiline intent; bounded clarification loop (1 + 3 rounds)
  over structured `ambiguous` errors; yes/no confirmation with
  bounded revision; 0600/0700 workspace (`intent.md` +
  `miniappspec.json`); overwrite/traversal refusal; EOF and
  empty-answer fail-closed. Display renders `spec.BusinessView`
  only. `Scaffold` for agentless setup. `NewLocalAgent`
  constructs a same-user OpenCode agent (live use owner-gated).
- `cmd/studio/appnew.go`: live `init` (scaffold, state
  `initialized`, next `describe_intent`) and `new` (wizard,
  state `draft_ready`, next `run_validate`). Exactly one
  intent source (`--interactive`|`--intent`|`--intent-file`).
  JSON mode keeps stdout a pure envelope (transcript to
  stderr). Additive codes only: `needs_input`, `canceled`,
  `clarify_intent`, `describe_intent`.
- `app.go` stub table: init/new live; `validate` re-pointed
  S2→S5 (S2 delivered the library; CLI wiring rides with
  review). No verb claims success early.

## Decisions (S4)

- Explicit `--interactive`, no TTY detection: testable, honest
  in pipelines. Bare `studio` keeps printing usage (top-level
  behavior change deferred to S8).
- Cancel ≠ timeout: new `generate.ErrCanceled` (review-driven).
- Headless ambiguity returns the question in the envelope
  (`needs_input`/`clarify_intent`); agents re-run with answers.

## Pain-point matrix (§7 rows → phase)

S4 closed: kind-of-agent, describe-task, one-or-many (within one
app; multi-app composition stays P1), auto-classify A–D, behavior
preview. Partial: Sprite language (wizard never says Sprite; S7
deploy copy must keep plain terms).
S5: safe permissions, approval timing/scope-memory, change-mind
(version/diff/reapproval), more-powerful (revalidation), data
location (tenant line on review card).
S6: no-real-data testing, meaningful-test evidence labels.
S7: connect-account surfacing, one-step deploy, stop, undo/rollback.
S8: running status, failure explanation, repeat-action assurance.
Existing substrate: idempotency/dedup (framework), broker enroll
CLI, connector explorer (console), DBOS recovery (adopted).
Residual (post-POC): spend estimates; CLI integration catalog
(console covers it).

## Gates (this session)

- `gofmt`/`go vet` clean; `go build ./...` green.
- wizard 12/12, generate (incl. new cancel test), cmd/studio,
  spec, runner, gateway suites all PASS.
- Live OpenCode execution still owner-gated (fake-backed only).
- CORRECTION (P1-3, prompt43): same as S3 — the live lane was
  inoperative, not merely gated. Fixed + tested in R4.
