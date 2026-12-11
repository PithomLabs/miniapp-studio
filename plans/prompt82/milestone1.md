# Milestone report — mandate execution (prompt11 turn)

**HEAD:** `7274660` on `vision/v02-impl` (12 commits this turn, no push). Worktree clean except pre-existing evidence dirt + untracked prompt82 inputs (untouched).

## Landed (commits)

| SHA | Scope |
|---|---|
| `deb5528` | Standing mandate adopted (`AGENTS.md` §6/§7 + ZERO_CLI reconciliation) |
| `538b6ce` | G2-02 design amendment (N-01/N-02 + crash windows + identity pinning) |
| `669fdb6` | `prompt12.md` focused review prompt |
| `093cfe7` | **N-06**: strict `LoadSpec` nil-keys fail-closed |
| `aff0632` | **P12-M2**: CapID entry consistency (legacy-preserving) |
| `2fc1d83` | **G2-02 seam**: `CredentialMinter`, broker/grants adapter, binding registry |
| `cd2cb78` | **G2-02 integration**: per-send Mint/Consume in `oneProviderTry`, Conn injection, metered `RecordSpend`, execb wiring |
| `d6f48c9` | G2-02 closeout evidence |
| `947e70f` | **G2-03 slice 1**: descriptor runtime gate at mint + explicit grant object/operation mapping + type-split decision record (`g2-03-design.md`) |
| `349312b` | **G2-04 slice 1**: `ConnectorClient` custody (token required, https-or-loopback, no redirects, error redaction) |
| `7274660` | **G2-05 slice 1**: provider refresh-token rotation persisted at Mint finalize |

Checkpoint passed independently: `adv_review_prompt12.md` **APPROVE** (P12-M1/M2 folded in; P12-M1 concurrent-redelivery leg landed in `cd2cb78`).

## Gates observed this turn

- `task t1:test` **clean 215/22/0** · `task runtime:test` **clean 59/249/6** · `task runtime:test:db` **PASS all** (disposable PG18; credential, concurrent, crash-window, descriptor legs observed PASS individually + in suite)
- `task dev:test:focused PKGS=./broker/...` **PASS 29/0** (rotation lifecycle in transcript)
- `go test ./fly/` + root hermetic suite **PASS** (no FAIL)
- **NOT RUN / carried:** full `task dev:test` P7 this turn (last observed green at prompt9 closeout, carried — root DB lane untouched by fly/fx changes except broker rotation, covered by focused gate); `kernel:test`/`sdk:test` (untouched modules, carried greens); hosted Neon/Fly (owner-terminal only); `policy:check` (no new external deps)

## Modified assumptions — how settled

- **subjectType:** not host-classified — resolved by grants oracle (workload→operator on subject-denial only), fail-closed otherwise.
- **Receipts:** no second K8 receipt; collective evidence preserved (grant receipts + lease rows + attempt/dispatch evidence for every Mint/Consume outcome incl. failures). Broker attribution hardening → G2-05 remainder.
- **RecordSpend:** Metered requires `SpendMinor>0` at bind; zero = explicit unmetered only; recorded once after applied, replay-idempotent; crash-window under-record documented.

## Open (tracker updated in main worktree, untracked there as usual)

G2-03/G2-04/G2-05 cards **remain open** (first slices landed; remainders scoped in evidence logs). Next queue per mandate DAG: **G2-06** Neon enforcement → G2-07 factor gaps → G2-08 capability authorization → G2-09 adapters → **integrated-G2 checkpoint review** → G3 → post-G3 review → G4/G5/G6 (non-owner work). No structural blockers encountered; no owner-only actions pending except eventual push authorization and hosted legs at G6.
