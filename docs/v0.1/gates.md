# v0.1.0 release gates + go/no-go pack

> Historical v0.1.0 record. The release umbrella was split in v0.2.0;
> current entries are `task release:gates:hermetic` and
> `task release:gates:db` (see `docs/release-v0.2.3.md`). Commands below
> are preserved as executed at v0.1.0.

Umbrella: `task release:gates` (hermetic; evidence per gate).
Parity: `task release:gates:ci-parity` (CI mirrors Taskfile).

## Gate matrix

| gate | command | verdict |
|---|---|---|
| gofmt | `gofmt -l` all modules | PASS |
| vet | `go vet` all modules | PASS |
| build | `go build` all modules | PASS |
| unit (root) | `go test ./...` | CONDITIONAL (see reds) |
| -race kernel | `task kernel:test` | PASS |
| -race t1 | `task t1:test` (15 pkgs) | PASS |
| -race Miniapp | `task mompop:test` (10 pkgs) | PASS |
| mcp | `task mcp:test` | PASS |
| policy | `task policy:check` | PASS |
| scripts | `go test ./scripts/` | PASS (1 load flake observed, not owned) |
| admission | `go test ./admit/` | PASS (E5: 7 reds fixed) |
| deploy | `go test ./deploy/` | PASS (E5: manifest drift fixed) |
| Golden Path e2e | golden-v1/v2 logs | PASS (A–D, AI-disabled, independence) |
| migration fresh+upgrade | scratch-PG proofs | PASS (Neon legs owner-terminal) |
| tenant isolation + perms | suites + policy test | PASS |
| TLS/endpoint | httpbound TLS tests + probe | PASS (serve path owner-run) |
| crash/restart/workers | kill-restart, recovery, concurrency | PASS |
| redaction/auth/PII | hygiene + H6 sweep | PASS |
| CI≡Taskfile parity | `release:gates:ci-parity` | PASS |

Owner-terminal (NOT RUN by agent): Neon integration (PG18;
PG16 retired 2026-12-04), Miniapp Neon legs, t1 live legs,
mcp live legs, CI dry-run, release-branch migrations.

## Pre-existing reds (NOT owned by v0.1.0 tracks)

Verified identical at clean HEAD `9278e64` (temp-worktree
proof during E6); all predate the v0.1.0 implementation:

- `store` TestNoProdDbenvImport, TestV1ImporterAllowlist —
  BLOCKED on the acceptance-remediation plan §2 disposition
  (explicit gate; do not fix inside v0.1.0).
- `scripts` TestPrefixSimulation — load flake under parallel
  `./...` (passes isolated 2x, package 2x, full 2/3); PTY
  timing, no code path from v0.1.0 changes.

Fixed during E6 (same drift class, in scope): 8×
cmd/studio appreview manifests, `dbTestPackages` nested-module
exclusion (+ new `task t1:test`), testrun crash fixture.

## Go/no-go (ALL required)

- [x] T1 + capability contracts done
- [x] Golden Path A–D green
- [x] AI-disabled proven
- [ ] Independence proven — agent legs green; EXPORT build
  proven offline; loopback serve + Neon probe need the
  owner terminal (no proven claim before artifacts exist)
- [x] Gates green (store guards dispositioned R6; scripts
  PTY race structurally closed R7-m3)
- [ ] Zero unresolved blockers — **owner legs pending**
- [x] Docs accurate (docs/v0.1 set + READMEs)
- [x] Artifacts reproducible (pinned toolchains, versioned evidence)
- [x] Backlog explicit (§13 FW items carry)
- [x] Frozen-boundary audit passes (creep audit clean)
- [x] Release notes + version ready

**Verdict: CONDITIONAL GO** — ship when the owner completes
the owner-terminal legs with transcripts (Neon suites,
independence probe against the export, CI dry-run, release
migrations). No code reds remain agent-side.
