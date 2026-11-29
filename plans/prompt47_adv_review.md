# Adversarial Review: Bootstrap `//`-Path Remediation (prompt47)

## 1. Verdict block

- **Scope:** `scripts/lib/paths.sh`, `scripts/bootstrap.sh`,
  `scripts/bootstrap_test.go`, `scripts/testdata/pty_driver.py`,
  `Taskfile.ops.yml`, remediation-adjacent Go
  (`cmd/studio/config*.go`, `secrets/*`, `servecontrol`,
  doctor/auditor), live account metadata on this machine.
  Read-only review; no code modified. Probes live in
  `/tmp/p47probe/` (outside the repo).
- **Checks passed:** root-cause chain for the `//` agent
  home; all 8 pjoin sites + no raw `$PREFIX/` concat;
  helper contract (modulo P3 edges); full Go suite green
  independently (15/15 scripts tests, zero skips);
  rerun credential preservation proven byte-identical
  across 4 files; corrupt-secrets refusal; re-derive
  path; reset never implicit; live malformed homes
  confirmed; target dirs verified; unit asset matches
  installed unit byte-for-byte; earlier incident fixes
  intact (config-access, socket-group, ETXTBSY).
- **Checks failed:** none at P1. Open P2s: stale-temp
  unquoted `rm` glob; `--reset-secrets` leaves sidecar
  files; unit install not atomic; no committed
  byte-preservation or reset-flow tests.
- **Checks blocked:** installed sudoers content (unreadable
  unprivileged — owner-side `visudo -c` + doctor row
  covers it); DB-backed suites need Neon (owner terminal).
- **Outcome: CONDITIONAL-GO.** Recommend the owner
  bootstrap rerun (preservation proven) and authorize the
  two `usermod -d` repair commands (preconditions
  verified). P2/P3 follow-ups tracked below; none blocks
  either decision.

## 2. Area verdicts

- **A. Root cause + scope: Confirmed.** `useradd -d` consumed
  the unnormalized `"$PREFIX/var/lib/studio-agent"` with
  `PREFIX=/`, storing `//var/lib/studio-agent` in passwd.
  Four incidents correctly distinguished (see §4); only
  the agent-home one is a normalization defect.
- **B. `canon_prefix`: Confirmed with P3 edges.** Core
  contract holds (absolute-only, `..` refused, idempotent,
  builtins-only, silent-on-failure verified by test).
  Charset admits `%` and `,` (systemd-specifier and
  sudoers-list hazards for nonstandard prefixes);
  `set -f` restoration skipped on early return and the
  partial `_cp_norm` global persist — both latent only
  (every call site uses `$()`).
- **C. `pjoin`: Confirmed with P3 edges.** Root-join and
  idempotence gate correct; double-slash, dot-segment,
  empty-part handling correct. Trailing-slash suffixes
  (`/a/`) are wrongly accepted (claim says rejected);
  output is then non-canonical. All 8 call sites use
  literal clean suffixes, so impact is latent.
- **D. Regression tests: Confirmed with gaps (P2).**
  Suite independently green (15/15, zero skips, PTY
  driver hermetic and fail-closed). `TestNoRawPrefixConcat`
  guards one spelling only (manual audit found no
  bypass instances); `TestTrailingSlashPrefix` covers
  only the unit file; no committed test asserts rerun
  byte-preservation; reset flow entirely untested.
- **E. Credential preservation: Confirmed by independent
  probe.** Rerun leaves all 4 credential files
  byte+mode+owner identical; corrupt secrets file is
  refused with siblings untouched; missing operators
  file re-derives without touching the token; empty
  secrets file re-collects with sidecars intact; reset
  never triggers implicitly. Committed-test gap noted
  in D (P2).
- **F. Persistent-state audit: Confirmed.** Malformed
  homes verified live via `getent`; target dirs verified
  (`studio-agent:700`, root:755); installed unit has
  zero `//` and matches the repo asset byte-for-byte;
  service needs no writable HOME (no HOME reads in the
  serve path); installed sudoers content
  **needs owner action** (unreadable unprivileged).
- **G. Repair safety: Confirmed — repair authorized.**
  `usermod -d` without `-m` moves nothing; content path
  identical (`//` ≡ `/` to the kernel); running service
  unaffected; no nscd/sssd caching on this machine;
  auditor's strict compare flips to green after repair;
  no service restart required. Exact commands in §8.
- **H. Earlier invariants: Confirmed intact.** Unit
  structural pin, reference-only config.env handling,
  group contract + sg dance + auditor row, stage+rename
  installer, secret isolation (0700/0600, no agent
  reads), fresh-env policy, fail-closed behaviors, and
  the TTY ceremony all present and tested.

## 3. Findings

**P1: none.** No evidence of credential corruption,
unauthorized access, data loss, or inoperative safety
control was found. The two scariest candidates both
collapsed under inspection: the `rm -rf` cleanup is
owner-input-only (P3), and receipt/token handling is
sound.

**P2-1 — Stale-temp cleanup: unquoted glob-expanding `rm`
  (`bootstrap.sh`, stale-secrets block).** `STALE` from
  `find` is word-split and glob-expanded into `rm -f`.
  Precondition: write access to the secrets dir (root or
  a compromised service account). A crafted filename
  (e.g. `.secrets.*`) could delete owner files in the
  operator's CWD during an incident-response rerun —
  exactly when a compromise is suspected. Fix: `find
  ... -delete`, or a quoted `while IFS= read -r` loop.

**P2-2 — `--reset-secrets` silently keeps sidecar files.**
  Only `secrets.env` is deleted; `fly-token` and friends
  survive while the confirmation promises "delete existing
  secrets and re-enter". After a suspected compromise,
  rotation is incomplete with no notice. Fix: include
  sidecars (listed explicitly) or state their preservation
  in the confirmation and log.

**P2-3 — Unit file installed non-atomically.** Direct
  `>` redirect while the binary and sudoers use
  stage+verify+rename. A crash mid-write leaves a
  truncated unit (systemd then refuses; recovery is a
  rerun). Violates the stated atomic-install invariant.
  Fix: stage to temp + `mv`, mirroring the sudoers path.

**P2-4 — No committed rerun byte-preservation test.**
  The critical gate (E) is proven only by this review's
  throwaway probe. A regression (e.g. an unconditional
  rewrite) would pass the suite. Fix: commit a PTY test
  hashing all credential files across a rerun.

**P2-5 — Reset flow entirely untested.** No test covers
  confirmation wording, scope, abort-after-delete, or
  sidecar behavior. Fix: committed PTY coverage per the
  scenarios in §6.

**P2-6 — Multi-tenant `operators.json` clobbered on
  fresh token issue.** The rewrite emits a single-entry
  array, destroying other tenants' registrations.
  Appears pre-existing (outside the path-normalization
  scope), reported here because the credential audit
  surfaced it: fix by merging on tenant id. Owner
  decision: confirm single-tenant-only, or fix.

**P3-1 — Charset over-broad for downstream formats.**
  `%` (systemd specifiers) and `,` (sudoers list
  separator) pass `canon_prefix`; also `= : + @` serve
  no prefix purpose. Reachable only via nonstandard
  owner-supplied `--prefix`. Narrow to `[a-zA-Z0-9_./-]`
  and add boundary tests.

**P3-2 — `pjoin` accepts trailing-slash suffixes.**
  `pjoin / /a/` yields `/a/` (verified), contradicting
  the "no trailing slash" claim and breaking
  canonical-output composability. All current suffixes
  are clean literals, so latent. Reject + test.

**P3-3 — Shell hygiene in `paths.sh`.** Early `..`
  return skips `set +f` restoration; `set +f` also
  clobbers a caller-enabled noglob; partial `_cp_norm`
  persists after rejection. Latent: every call site
  uses `$()` (verified). Use a subshell or trap-based
  restore.

**P3-4 — Guard scope gaps (tests).**
  `TestNoRawPrefixConcat` matches one spelling only
  (`${PREFIX}`, intermediates unchecked — manual audit
  found zero instances); `TestTrailingSlashPrefix`
  asserts the unit file only, not sudoers/socket/binary/
  useradd-home sinks. Extend both or document as lint.

**P3-5 — Evidence count mismatch.** "12 PREFIX-derived
  constructions use pjoin": 8 call sites exist; 14
  total derived paths (8 pjoin + 6 from canonical
  parents). Substance verified; correct the number.

**P3-6 — Dead code with latent crash
  (`bootstrap.sh:141-143`).** Unreachable
  `REPO_ROOT` fallback references unset `$SCRIPT_SELF`
  under `set -u`. Delete it.

**P3-7 — Unquoted flag carriers across the sudo
  re-exec.** `$REPO_FLAG $BIN_FLAG ...` word-split;
  fail-closed on spaces, owner-input-only. Prefer
  arrays.

**P3-8 — `rm -rf "$(dirname "$PREBUILT")"`.**
  Owner-supplied `--prebuilt` with `..` could escape
  the intended cleanup dir (the `[ -x ]` gate requires
  the resolved path to exist+execute, bounding this
  to self-inflicted shapes). Restrict to exact mktemp
  output form or resolve-then-contain.

**P3-9 — Doctor sudoers check is substring, not exact.**
  Comment claims byte-for-byte; `strings.Contains`
  would pass appended rogue rules. File is root-owned
  0440 so tampering needs root; still, make the check
  match its contract (exact compare modulo comments).

**P3-10 — Auditor omits the service passwd home.**
  Only the agent home is compared; service-home drift
  relies on the repair procedure's `getent`. Add a
  symmetric row.

**P3-11 — `checkOwnedFile` uses `Stat`, loader uses
  `O_NOFOLLOW`.** A symlinked secrets path passes
  audit, then fails load — confusing but fail-closed.
  Align on `Lstat`.

**P3-12 — `STATE_DIR` 755 is implicit.** It arises
  from `mkdir -p` parent creation, not policy. Safe
  (verified: service needs no writable HOME or
  top-level entries), but make it explicit with a
  comment so a future `ensure_dir` refactor cannot
  silently change it.

**P3-13 — Fast-path socket check is existence-only.**
  A stale socket file yields a false "active" line;
  the subsequent doctor dial is authoritative, so the
  final verdict stays sound. Either dial here or label
  the line a fast path.

## 4. Root-cause chain and incident distinction

`PREFIX=/` → `AGENT_HOME="$PREFIX/var/lib/..."` =
`//var/lib/studio-agent` → `useradd --home` stores the
string verbatim in passwd (getent/pwck confirmed
tolerant). Same mechanism explains the service home
(`//var/lib/miniapp-studio`, verified live). Kernel
path resolution is unaffected (`//` ≡ `/`), which is
why everything worked while string comparisons (the
auditor) correctly failed.

The four historical incidents are correctly
distinguished; only the fourth is a normalization
defect: (1) owner-tree config dependency — access
boundary, fixed by reference-only config.env +
structural unit pin (both verified present);
(2) socket EACCES — group contract, fixed by
`miniapp-users` group + 0750 socket dir + `sg`
dance + auditor row (all verified present);
(3) ETXTBSY on running binary — atomicity, fixed by
stage+atomic-rename (verified present, covered by
`TestRerunWhileBinaryBusy`); (4) `//` agent home —
normalization, fixed by this remediation. No
earlier fix was touched, weakened, or reverted:
unit pin, group wiring, atomic installer, secret
isolation (0700/0600, no agent reads), fresh-env
policy, fail-closed behaviors, and the TTY ceremony
were each re-verified in current code and tests.

## 5. Persistent-state audit (Area F)

| Location | Expected | Observed (this machine) | Status |
|---|---|---|---|
| `studio-agent` passwd home | `/var/lib/studio-agent` | `//var/lib/studio-agent` (getent) | Malformed, repair authorized |
| `miniapp-studio` passwd home | `/var/lib/miniapp-studio` | `//var/lib/miniapp-studio` (getent) | Malformed, repair authorized |
| `/var/lib/studio-agent` dir | agent-owned 0700, exists | studio-agent:700, exists | Verified compatible |
| `/var/lib/miniapp-studio` dir | root-owned, service traversable | root:755, exists; secrets/ 0700, spool/ 0750, operators.json 0600, all service-owned | Verified compatible |
| Service HOME writability | not required | No HOME reads in serve path; all state paths absolute; /tmp via PrivateTmp | Verified unnecessary |
| Installed unit `//` | none | zero occurrences; byte-identical to repo asset (owner substituted) | Verified clean |
| Installed sudoers content | pinned line, valid | Unreadable unprivileged; install-time `cmp` + `visudo -c` cover it | Needs owner action (`sudo visudo -c`) |
| Socket path | canonical control.sock | constructed via pjoin; live dial covered by doctor | Verified in code |
| Binary/staging dests | canonical, atomic | stage+rename; `//`-free by construction | Verified in code |
| OpenCode link/path | canonical link | pjoin'd; symlink-replace semantics preserved | Verified in code |

Note: only `//`-prefixed values were in scope; the audit
additionally confirms no other malformed path shape in
these locations (no `..`, no whitespace, no `~`).

## 6. Evidence reconciliation (Area E scenarios)

Independent probe (`/tmp/p47probe/cred_probe.py`, repo
PTY driver, dummy sentinels only, temp dirs only):

- **Clean rerun:** all four credential files
  (`secrets.env`, `fly-token`, `operators.json`,
  `operator-token.txt`) byte+mode+owner IDENTICAL
  across rerun. Confirmed.
- **Corrupt secrets file:** rerun refused with the
  documented message; the file and all siblings
  untouched. Confirmed.
- **Missing operators file, token present:** hash
  re-derived from the existing token; token bytes
  untouched. Confirmed.
- **Empty secrets file:** treated as missing; full
  re-collection; sidecars untouched. Confirmed.
- **Reset never implicit:** no code path sets reset
  except the `--reset-secrets` flag; rerun tests would
  catch re-prompting. Confirmed by inspection +
  `TestRerunPromptsForNothingSecret`.
- **Abort safety:** abort leaves no partial secrets
  file (trap + atomic move); post-reset abort loses
  old values by explicit design (confirmation-gated).

The repo suite lacks committed byte-preservation and
reset-flow tests (P2-4, P2-5): this review's probe is
evidence, not a substitute. Full Go suite independently
green, including all 15 scripts tests with zero skips.

## 7. Repair authorization and exact commands

The owner repair from the reviewed plan is authorized
as stated: `usermod -d` without `-m` moves nothing;
old and new homes resolve to the same directory;
the running service (active, PID observed) is
unaffected by a passwd edit; no nscd/sssd caching
is present; post-repair `getent` is authoritative;
the service needs no restart (nothing re-reads
homes except the auditor, which will then agree).

Owner commands, in order:

```text
sudo usermod -d /var/lib/studio-agent studio-agent
sudo usermod -d /var/lib/miniapp-studio miniapp-studio
getent passwd studio-agent miniapp-studio
```

Expected `getent` output: both homes exactly
`/var/lib/...` (single slash). Then re-run the
privileged doctor pass; the `service.agent-user` row
must flip to agree. If `getent` still shows `//`,
stop and re-open (stale NSS cache or failed edit —
not observed here).

## 8. Follow-up commands

```text
# P2/P3 fixes, then:
go test ./scripts/ -count=1
go test ./... -count=1
# Owner-terminal live confirmation (unchanged):
task ops:doctor
sudo visudo -c
```

No further review cycle is required for the repair
itself once the `getent` output above is observed.
Re-review is recommended after the P2 test gaps
(P2-4, P2-5) land, to confirm the committed suite
carries what this review's throwaway probe proved.
