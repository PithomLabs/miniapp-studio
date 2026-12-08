# W6 follow-up: offline-vendor dependency model (CLOSED)

Decision (owner allowed either horn): miniapps resolve third-party
dependencies from a committed `vendor/` tree. No approved-proxy
fetch exists — the sandbox stays fully network-less, so the
credential-host question answers itself (no egress, no exfil
class, proven by `TestSandboxExfilBlocked` on the same flags).

## The rule

- `go.mod` + `vendor/` (via `go mod vendor`) are snapshot content.
- The sandbox runs `-mod=vendor` when `vendor/modules.txt` exists
  (Go's own rule, decided host-side, recorded in `sandbox.spec`
  evidence), else `-mod=mod` — in which case a passing build
  mechanically proves a dependency-free tree.
- Unvendored external requires fail closed (`GOPROXY=off` cause
  in evidence). There is no third outcome: vendor it or fail.

## Reproducibility chain (each link tested)

1. `vendor/` bytes enter the snapshot digest (`admit.DigestTree`
   over `ListTreeFiles`; 1-byte change ⇒ different snapshot —
   `TestDigestTreeCoversVendor`). Linters still skip vendor/
   (`goFiles` unchanged): excluded from judgment, included in
   identity.
2. `vendor/modules.txt` consistency is enforced by Go: a tree
   whose modules.txt no longer matches `go.mod` fails vet/test
   with a vendor-named cause (`TestSandboxVendorModulesInconsistent`).
3. A real vendored external (`golang.org/x/mod/semver@v0.20.0`,
   `server/testdata/vendored-semver/`) builds + vets + tests
   GREEN inside the network-less sandbox
   (`TestSandboxVendoredBuildsOffline`).
4. Worktree ≡ git-archive digest with vendor content
   (`TestDigestTreeArchiveCorrespondence` in `pr/`) — the W8
   prepare-branch correspondence covers vendored trees.

## Honest negative (claimed nowhere else)

Go does NOT hash `vendor/` file contents: a compiling 1-byte
content change builds green (`TestSandboxVendorContentTamper-
UndetectedByGo`). Tamper-evidence for vendor bytes comes ONLY
from Studio's snapshot digest (link 1). Any claim that the
toolchain verifies vendor content would be manufactured
assurance — this test exists to pin the truth.

## Author runbook

1. `go mod tidy && go mod vendor` before `code_register`.
2. Commit `vendor/` (it is identity, not cache).
3. Keep the vendored set lean: snapshot limits apply
   (4096 files / 1 MiB per file / 32 MiB total — fail closed
   with cause, never silently truncated).

## Rejected alternative

Approved-proxy fetching (sandbox egress to a proxy allowlist
only) was the other permitted horn. Rejected: it reintroduces
a network path (proxy compromise ⇒ supply-chain + exfil), needs
per-request filtering machinery, and proves less than "no
network exists". If a future miniapp genuinely cannot vendor
(e.g. CGO with system libs), that need reopens the question
with its own threat model — not silently.

## Still open (unchanged)

- `policy-survives-restore`: UNPROVEN (no restore mechanism;
  no claim made — owner: never claim without the dedicated proof).
