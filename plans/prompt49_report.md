# Prompt49 report: execution / generation / governance decoupling

## 1. Root-cause report (f09ce3a251846694 — CLOSED, systemd exonerated)

The instance started normally under the template unit. opencode ran
two proxy turns (both `allow:200`) and exited 0 WITHOUT writing
`miniappspec.json`; collection failed with "no such file". The
systemd layer worked; the failure was artifact-generation (agent
conversed instead of writing) meeting a blind collector. Evidence:
instance journal + proxy audit lines (Step 1 rounds, 2026-11-30).

Follow-ups already landed from that diagnosis: `agent-launch`
persists a scrubbed `agent.log` transcript and collect errors carry
its tail; the builder prompt explicitly instructs file-writing.

## 2. Current architecture map (verified by repo recon)

```
                    ┌──────────────┐
  CLI intent ──────▶│  opDispatch  │── prompt wrap (BuildPrompt) ──┐
                    │  (control)   │   Owner/AppID binding          │
                    └──────┬───────┘                                │
                           │ LaunchJob{AppID,Intent(prompt),Model,Owner}
                           ▼                                        │
               ┌───────────────────────┐                            │
               │ EXECUTION             │  touches spec ONLY for:    │
               │ launcher + spool +    │  MaxSpecBytes, filename,   │
               │ agent + collect bytes │  digest shape. NEVER       │
               │ (control, agentlaunch)│  spec.Validate.            │
               └───────┬───────────────┘                            │
                       │ DispatchResult{Spec bytes, Digest}          │
                       ▼                                            │
              ┌────────────────┐  spec.Validate  ┌───────────────┐  │
              │ GENERATION     │── (delegate.go) ─▶│ GOVERNANCE    │◀─┘
              │ admit bytes,   │  invalid→AppErr │ runner/admit, │
              │ stamp, persist │  Validation     │ server/decide,│
              └────────────────┘                 │ tools/verify  │
                                                 └───────────────┘
```

§3 answers: (1) NOTHING requires MiniappSpec pre-execution —
execution needs only AppID/intent/owner/model strings. (2) Validate,
admit, decide, verify, review, approve, release use it
post-generation. (3) No: MiniappSpec is artifact schema +
governance record only — never an execution request (LaunchJob is)
or runtime config (the interpreter reads DECLARED placement/trust
from admitted specs, which is legitimate artifact consumption).
(4) Previously YES at the envelope: every dispatch failure collapsed
to `internal`/`inspect_status` — fixed by the staged taxonomy
below. (5) No implicit runtime config found. (6) YES: Validate and
admission take raw bytes (`spec.Validate(raw)`,
`admission(raw)`), so externally generated artifacts are admittable
wherever raw bytes enter. (7) All current responsibilities are
correctly placed; nothing redundant found.

## 3. Proposed architecture (IMPLEMENTED in this pass)

Unchanged boxes; changed EDGES: every dispatch failure now carries
a machine-readable stage code end to end:

```
launcher StageError ──▶ opDispatch Response.Code ──▶ CallError ──▶ CLI envelope code
```

New codes (additive; envelope backward compatible):

| Stage | Control code | CLI code | Next action |
|---|---|---|---|
| launch (never established) | agent_launch | agent_launch | inspect_launch |
| runtime (staging/config) | agent_runtime | agent_runtime | inspect_runtime |
| execution (ran, failed/cut) | agent_execution | agent_execution | inspect_execution |
| collect (missing/bad/digest) | artifact_collect | artifact_collect | inspect_artifact |
| validation (downstream) | — | validation (existing) | inspect_status |
| legacy/codeless | internal | internal (unchanged) | inspect_status |

Rules enforced by test: a failed stage never marks the others;
garbage bytes dispatch OK (execution success) and fail validation
afterward; message strings unchanged (only codes added).

## 4. Verification paths

- Test A (execution without MiniappSpec), repo-side: PASS —
  `TestDispatchSuccessCarriesNoCode` round-trips non-spec bytes
  through the full dispatch path with no validation reachable;
  launcher/spool/agent harnesses cover stage/collect/exit
  mechanics with doubles. Live counterpart: OWNER PROTOCOL
  BELOW (separately authorized).
- Test B (generation without governance), repo-side: PASS —
  `TestGenerateDelegated` (valid spec → stamped + persisted) and
  `TestGenerateDelegatedInvalidArtifact` (execution success +
  `validation` envelope, nothing written). No approval/release
  invoked.
- Test C (governance without execution), repo-side: PASS by
  audit — ~35 tests (spec validate, admission, artifact verify,
  decide, review, approve ceremony + refusals, run-release
  guards, lifecycle) with zero imports of execution packages
  and invalid/tamper/policy fixtures throughout. No gaps found.

## 5. Live Test A protocol (NOT YET AUTHORIZED — present for review)

Proves the real agent runtime executes independently of artifact
validity, using the classification from §3 as the observable:

Owner terminal (after authorization):

```sh
sg miniapp-users -c "go run ./cmd/studio app generate \
  --app-id pong-smoke --owner <owner> \
  --intent 'Reply with exactly: PONG' \
  --dir /tmp/pong-smoke --delegate --format json"
```

(`app init` the workspace first if needed, exactly as before.)

Expected evidence (execution success + collection failure, PRECISELY
distinguished):

1. Envelope `"code":"artifact_collect"`,
   `"next_action":"inspect_artifact"` — NOT `agent_execution`.
   (The agent runs and exits 0; nothing writes the spec, so
   collection fails while execution succeeded.)
2. Journal shows the instance started and the agent process ran;
   proxy audit shows `allow:200` turn(s).
3. `agent.log` in the agent workdir contains the reply
   (readable via sudo; test output, not secrets).
4. Spool empty afterward; instance `inactive/dead/success`…
   NOTE: with no artifact the unit exits nonzero (collect
   failure), so expect `inactive/dead/failed` WITH the
   `artifact_collect` envelope — the code, not the unit state,
   is the verdict. A green unit here would require a no-op job
   kind, deliberately NOT added (new surface for zero lasting
   value; the classification carries the distinction).

Failure conditions: any code OTHER than `artifact_collect`
(e.g. `agent_launch`/`agent_execution`/`internal`) fails the
test; no instance in the journal fails the test; stop and report.
Rollback: none needed (disposable workspace, spool self-cleans).

## 6. §11 verdict: RETAIN MiniappSpec

MiniappSpec demonstrably owns: the artifact schema (strict
decoding), content hashing/digests, validation diagnostics, and
the admission/governance input contract. It demonstrably does NOT
own: execution requests (LaunchJob), runtime supervision
(launcher/spool/units), or process status. No overcoupling was
found — the original confusion was an ERROR-REPORTING collapse
(now fixed), never an architectural one. It must never own:
execution parameters, agent process state, or transport concerns.
No removal, no competing schemas.

## 7. Acceptance table

| Requirement | Evidence | Status |
|---|---|---|
| Execution independent | TestDispatchSuccessCarriesNoCode + launcher/spool/agent suites; live protocol §5 pending auth | REPO PASS; LIVE PENDING |
| Generation independent | TestGenerateDelegated + InvalidArtifact split; no approval/release invoked | PASS |
| Governance independent | ~35 tests, zero execution imports | PASS |
| Execution failure classified | Stage codes + mapping tests; f09ce3a2-class failures now yield artifact_collect | PASS |
| Invalid artifact classified | InvalidArtifact test: validation envelope, nothing written | PASS |
| Rejection classified | Decide/admission/policy tests unchanged + mapped | PASS |
| Responsibilities clear | This report §2–§3, §6 | PASS |
| Existing suites intact | Full `go test ./...` green (below) | PASS |

## 8. Operational instructions

- Repo paths: `go test ./control/ ./agentlaunch/ -run
  'TestDispatch|TestSystemdLaunch|TestSpool|TestWriteJobFile'`,
  `go test ./cmd/studio/ -run TestGenerateDelegated`,
  governance: `go test ./spec/ ./runner/ ./server/ ./tools/`.
- Live Test A: §5 after owner authorization.
- Full gates run for this pass: gofmt clean, vet clean, build
  clean, `go test ./...` green — 44 packages ok, 0 failures.
