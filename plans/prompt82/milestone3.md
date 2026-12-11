# Milestone report — prompt13 remediations + G2-06 Forced RLS Steps 0–5

**HEAD:** `25b45be` on `vision/v02-impl` (7 commits this turn, no push). Prompt13 verdict dispositioned exactly per owner decisions; Forced RLS Steps 0–5 implemented under the standing mandate with all five owner requirements carried explicitly.

## Landed

| SHA | Scope |
|---|---|
| `034033d` | Design-note corrections (pilot scope incl. cursors/tick_controls, 53-site invariant, harness foundational, definer/DSN/approvals rules, acceptance invariants) |
| `97e7196` | **Step 0** — catalog pin (25 tables + role flags) + safe app-role DSN derivation/provisioning helpers |
| `b0cd0c9` | **Step 1 kernel pilot** — `000008` RLS on 7 tables, all 53 sites GUC-armed, app-role isolation legs PASS |
| `f925dee` | **Step 2 fx** — `000006`, grantstore/authorize/dispatch/retention wraps, app-role legs PASS |
| `43a8c95` | **Step 3 execa+execb** — `000007`s, marker tenant-threading, intake gates armed, arms at adopt/wait/invokeLocked |
| `d2ffdb2` | **Step 4 t1** — durable `000004` (+ sweep-owner role & SECURITY DEFINER sweeps in own schema), approvals tenant threading (preferred path, no definer lookup), evidence RLS, execb sweep via definer |
| `4ddf0ef` | **Step 5** — catalog hardening asserts (sweep-owner NOLOGIN/flags, non-membership, definer ownership, EXECUTE grants); interim exception closed in design note |
| `25b45be` | `prompt14.md` checkpoint review prompt |

Plus prompt13 remediations landed prior in this sequence: `9d7fd19` (P13-01 fail-closed credentialed-reconcile guard), `3efb76f` (P13-02 revoked-terminal classify, P13-03 bind equality, P13-05 header validation + escaped-echo redaction). P13-04/P13-06 remain tracked in G2-05; P13-07 stands as documented limitation.

## Gates observed

Kernel 203/54/7 clean · runtime 61/254/6 clean · runtime PG18 all PASS (fx/execb legs incl. concurrent/crash/descriptor) · t1 215/22/0 clean · **P7 PASS 246/0/3** (fresh, template grants v2) · catalog PASS on disposable PG18 (25/25 tables true/true + role asserts). **NOT RUN:** t1 live Neon-lane suites + hosted Neon/Fly (owner-terminal by design, labeled in evidence); external mompop suite (separate repo).

## Checkpoint state

- **HEAD:** `25b45be`. Awaiting independent review per `prompt14.md` (actual PG policies/privileges, bypass paths, tx behavior, five-chain coverage; reviewer must freshly run P7 + PG18 gates and probe as app role).
- **On APPROVE:** auto-continue G2-07 → G2-08 → G2-09 → integrated-G2 checkpoint (incl. P13-01 authorized-path routing) — no new go-ahead needed.
- **Bounded findings:** fix autonomously + focused re-review where required. **Structural:** escalate with evidence.
- G2-06 remains technically open only for policy-v2 docs + hosted legs; tracker updated.
