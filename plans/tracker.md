# Tracker — understanding notes (miniapp-studio adoption context)

Source: module `github.com/PithomLabs/tracker`, Go 1.27. Normative docs there:
`AGENTS.md` (mechanism spec), `DEV.md` (build/run), `BASELINE.md`.
Code is final authority where they differ.

## 1. What it is

Local-first engineering-governance and observability service, POC
maturity. It keeps coding agents aligned with an approved roadmap:
agents work through Tracker's CLI, Tracker independently observes
repos and evidence, reconciles both against the roadmap, and shows
a read-only dashboard. Generic core — no Miniapp/Studio/Go/Fly/Neon
assumptions outside the thin `internal/miniapp/` adapter.

Three strictly separated roles:

- **Agents** propose and report. Reports are timestamped claims
  bound to a context snapshot. Agents can never approve, accept,
  resolve, adopt, or migrate — owner commands fail closed without
  an interactive human checkpoint.
- **Tracker** observes (read-only repo inspection), executes the
  project's authorized test commands itself in disposable copies,
  and derives per-task verdicts by reconciling claims against
  independent evidence. It decides nothing; verdicts are pure
  functions of evidence.
- **The human owner** makes every governance decision at an
  interactive terminal by typing `confirm <12-hex>` for the
  displayed operation fingerprint.

Data flow: roadmap markdown → versioned baseline (proposed, then
owner-approved) → agent sessions + pinned contexts → reports →
independent evidence → assessment verdicts → dependency-aware
queue → read-only dashboard. History is a per-project append-only
hash-chained JSONL ledger; corrections are new events, never edits.

## 2. How the mechanism works

**Roadmaps → baselines.** `harvest` parses roadmap markdown
(sections → items) without saving; `import-roadmap` persists
version `vN` as PROPOSED. Item IDs are `TRK-<PROJ>-<NNNN>`.
Authoring contract: `- Role: task` bullets mark actionable work
(unmarked headings import as non-actionable sections);
dependencies come ONLY from `Requires <Alias>` criteria bullets
with unique digit-bearing aliases. A baseline pins items,
criteria, dependency edges, repo states, sources, and the
validation-coverage map. Baselines are immutable files;
approval/rejection lives in ledger projections (latest wins).

**Approved baseline is the operational baseline.** Assessment,
contexts, fingerprints, staleness, queue, and session
registration all resolve the *approved* baseline. With none
approved, `queue` returns empty-with-reason while `assess`,
`get-context`, and registration fail closed.

**Sessions and contexts.** `register-session` binds one agent to
one task (`ses-YYYYMMDD-<hex>`). `get-context` issues an immutable
snapshot pinning task content, transitive dependencies, taxonomy,
policy, coverage digest, and governance decisions (repo states
excluded by design). Every mutating submission takes `--context`
plus an idempotency `--key`. After a governance amendment, reports
under superseded contexts flag stale — visible, never counted
toward verification.

**Independent verification (claims never verify).** Agent
`put-tests` exit codes are claims only. A task becomes `verified`
only when Tracker-executed validation covering the task passed in
a disposable copy (clone at pinned HEAD + worktree overlay),
with matching worktree digest. Coverage maps test commands to
tasks; absent entry = verifies nothing. Verdict ladder per item:
`deviation-review` → `blocked` → `verified` → 
...[truncated 3013 chars]