# Prompt46 Phase A Evidence — Owner-Authorization Investigation

## Verdict

**Fallback (§6): no Studio approval changes.** Tracker's original mechanism
does not provide PTY-independent human authorization — by its own documented
design and by live reproduction against the real binary. There is nothing to
port that would resolve P1-4. All live Sprite mutations stay fail-closed.

## 1. Tracker files and implementation examined

All under `/home/chaschel/Documents/go/tracker` (read-only; see §7):

- `internal/ownerauth/ownerauth.go` (129 lines) — the entire mechanism:
  `OpFingerprint`, `Short`, `ConfirmInteractive`, `ConfirmText`, `Verify`,
  `TestGrant`.
- `internal/ownerauth/ownerauth_test.go` (51 lines) — binding, zero-grant,
  and non-terminal refusal tests.
- Callers: `cmd/tracker/main.go:ownerCheckpoint` (fingerprint + ceremony),
  `cmd/tracker/{assess,resolve,roadmap,probe,maintenance,migrate}.go`
  (8 owner operations), `internal/service/{baseline,resolve,probe,
  maintenance,migrate,assess}.go` (8 service-side `Verify` sites).
- `plans/prompt5.1_plan.md` D1 — the specified-but-deferred production
  authority (human-presence signatures over fingerprints, owner keypair via
  `tracker owner-init`).
- Negative searches (all empty): no `ed25519`/signing/keypair/`owner-init`/
  `tracker_test` code (D1 unimplemented); no webauthn/u2f/fido/ssh-agent or
  other presence mechanism; no HTTP/MCP exposure of grant-accepting service
  methods (one test-only reference).

## 2. Original authorization flow

1. CLI computes `OpFingerprint(absRoot, op, project, target, params)` =
   sha256 over `"tracker-owner-v1" \0 root \0 op \0 project \0 target \0
   params`, hex-encoded. The absolute root binds test roots away from live.
2. `ConfirmInteractive(stderr, spec, fp)` refuses unless stdin is a
   char device; prints the human-readable spec + 12-hex fingerprint;
   requires typing exactly `confirm <fp12>` read from os.Stdin.
3. Success mints an in-process `Grant{fingerprint, confirmed}` (the only
   other constructor is test-only `TestGrant`).
4. Each privileged service method recomputes the fingerprint itself and
   calls `Verify`, which rejects zero/unconfirmed grants and compares with
   `subtle.ConstantTimeCompare`.

Absent by design: persistence of requests, expiry, a replay store (a grant
lives inside one process invocation), owner-identity proof (whoever types at
the terminal), and any agent-request/wait protocol (the ceremony is a
synchronous CLI call; "agent requests, owner confirms" is procedural, not
mechanical — an agent invoking the CLI is simply the requester).

## 3. Differences between Tracker and Studio

Studio's `approve/` package is a faithful structural adaptation, not a
simplification — plus hardening in dimensions other than the PTY core:

| Aspect | Tracker | Studio |
|---|---|---|
| Terminal gate | stdin char-device check | `term.IsTerminal(stdin)` — same property |
| Confirmation | type `confirm <fp12>` | type `approve <fp12>` — same shape |
| Binding | op/project/target/params/root fingerprint | app/spec/bundle/target/permissions/operation (+ tool version) |
| Verify | constant-time fingerprint compare | field-by-field drift check naming the cause |
| Persistence | none (in-process grant) | `0600` record files under workspace |
| Consumption | n/a (single invocation) | atomic verify-and-consume in the broker |
| Owner identity | none | workspace owner file (`CheckOwner`) — same-UID passes |
| PTY resistance | explicitly disclaimed | same-UID residual documented; P1-4 fail-closed |

Nothing was omitted that would have provided PTY independence, because the
original never had it. Studio's additions (records, consumption, receipts)
harden replay/substitution/drift — all valuable — but none makes the
terminal interaction independent of agent control.

## 4. PTY threat analysis

Agent model per the addendum (own PTYs, output reading, programmatic input,
same-UID file access, CLI reinvocation). Tracker's ceremony fails open to
this adversary at every step:

1. The stdin gate passes: a PTY slave **is** a char device, so
   `fi.Mode()&os.ModeCharDevice == 0` is false.
2. The fingerprint is displayed on stderr, which the agent reads.
3. The confirmation is a deterministic function of displayed output
   (`confirm <fp12>`), typed through the agent's own PTY master.
4. The grant is an in-memory struct in the agent-invoked process; no
   out-of-band identity, signature, or second channel is involved.

Reproduction (real binary, throwaway root, probe at `/tmp/p46probe/`):

- Control — piped stdin carrying the *correct* `confirm 8ae1bdbd05a2`:
  `rc=1`, "owner action requires an interactive human checkpoint (stdin is
  not a terminal); refusing". The TTY check works against pipes.
- Attack — agent PTY parses `fingerprint: 8ae1bdbd05a2`, types it:
  ceremony **completed**; execution proceeded into the service layer, which
  then failed on domain grounds (`project demo: no baselines`) — proving
  the grant minted and verified with zero human participation.

Conclusion: no mechanism in Tracker makes the owner's terminal interaction
independent of agent control. Typing the confirmation in *a* terminal is
proven; typing by *the owner* is assumed, never established.

## 5. Security properties genuinely provided by Tracker

- Refuses all non-terminal invocation (pipes, CI, naive scripts, agents
  using the normal CLI without a PTY).
- Binds each grant to one exact operation; cross-op/cross-target/cross-root
  grants fail verification (proven by tests + the fingerprint preimage).
- Separates test authority from live authority via the root element.
- Gives the owner a readable, operation-specific prompt (good UX worth
  keeping wherever a *nuisance-grade* checkpoint suffices).

Not provided: human authentication, PTY resistance, replay persistence,
expiry, owner identity, or any property sufficient to authorize live
infrastructure mutations against an agent adversary.

## 6. Studio implementation changes

**None.** Porting Tracker's ceremony would repeat F-01 cosmetically — the
D1 review already withdrew exactly this design as the authority boundary
for the same reason ("TTY presence does not prove humanity"). Per the
addendum's fallback rule, no Studio approval code was modified, and P1-4's
unconditional live-mutation refusal stands unchanged.

## 7. Adversarial tests and results

| Case | Method | Result |
|---|---|---|
| Piped stdin, correct confirmation | real binary, pipe | REFUSED (terminal check) — pass |
| Agent-controlled PTY, typed confirmation | real binary, PTY driver | CEREMONY COMPLETED — vulnerability reproduced |
| Cross-op/cross-root grant | Tracker unit tests | rejected — pass (existing suite) |
| Zero grant | Tracker unit tests | rejected — pass (existing suite) |

Probe artifacts (outside both repos, reviewable, re-runnable):
`/tmp/p46probe/pty_probe.py`, `/tmp/p46probe/tracker` (built binary),
`/tmp/p46probe/root` (throwaway root). Tracker repository untouched: the
binary was built with `-o /tmp/...`, all runs used `--root /tmp/...`, and
no Tracker file was created, modified, or deleted. No live Fly/Connector
operations, no secret changes, no commits or pushes in either repository.

## 8. Remaining limitations

1. The owner-in-the-loop UX (agent prepares, owner types) remains
   achievable only as a *nuisance-grade* checkpoint, not as authorization
   evidence against an agent adversary.
2. Genuine resolution needs what Tracker's D1 already specified and
   deferred: owner authority as a human-presence signature over the exact
   operation fingerprint, verified against a registered owner public key —
   i.e. an out-of-band identity the agent cannot mint. Designing or
   adopting that is a separate milestone, explicitly out of scope here.
3. Studio's persisted approval records + atomic consumption remain the
   correct *anti-replay/drift* layer and should be kept; they must not be
   mistaken for the *human-authentication* layer.

## 9. Independent verdicts

- **Implementation integrity:** PASS — the investigation is complete and
  reproducible; the mechanism is fully traced; the negative searches are
  documented; the attack is demonstrated against the real binary with a
  passing control. No ineffective pattern was ported.
- **Live-mutation readiness:** NOT READY — P1-4 remains open and correctly
  fail-closed. No live Sprite path may be enabled on the basis of terminal
  confirmation, in either Tracker's or Studio's ceremony.
