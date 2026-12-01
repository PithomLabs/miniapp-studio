# Plan 2: Cross-Repo Insights for the Sprite Lifecycle Plan

Supplement to [plans/plan_sprite.md](/home/chaschel/Documents/go/miniapp-studio/plans/plan_sprite.md)
(does not replace it). Evidence base: deep reads of
[plans/doppel-main.md](/home/chaschel/Documents/go/miniapp-studio/plans/doppel-main.md)
(Doppel: honeytoken sandbox agent on a Sprite) and
[plans/spriteguard-main.md](/home/chaschel/Documents/go/miniapp-studio/plans/spriteguard-main.md)
(SpriteGuard: deterministic spend guard on a Sprite). Both are live-on-
Sprite, connectors-through-gateway systems — the closest working analogs
to what plan_sprite.md builds. Each insight names what was found, where,
which plan phase it changes, and why.

## Part A — Doppel insights

- I-D1. Gateway discovery + transport ladder. Doppel resolves each
  connector as explicit env (`DOPPEL_GW_<NAME>`) → auto-discovered from
  `GET $SPRITES_GATEWAY_URL/list` → direct-with-own-key → local-only,
  keeping the last-good list across failures with a 10-minute staleness
  refresh (`src/connectorsPipeline.js:189-224,318-321`). The URL shape is
  `/v1/gateway/<provider>/<connection>/<path>` with no auth header.
  Applies to: S0 + Phase 2.1. Why: it answers S0's biggest unknown with
  a proven-live pattern and makes Box access degrade gracefully (wake
  flakiness must never drop a working connector).
- I-D2. Mode labelling on every step. Each pipeline step reports
  `gateway`/`direct`/`local`/`fallback` with endpoint, status, latency
  (`src/connectorsPipeline.js:6-12,400-403`). Applies to: 4.3
  observability + Validation. Why: this is PRINCIPLES fake-vs-real as a
  data field — every Studio sprite operation should report how it
  actually ran, making debugging and phase evidence mechanical.
- I-D3. Two-tier checkpoints. File-level Checkpoint Zero per run; native
  `sprite-env checkpoints` for the whole-machine baseline only, because
  native restore restarts the Sprite (`src/checkpointEngine.js:73-79`,
  `src/spriteControl.js:11-13`). Applies to: 4.4/G11 + lifecycle
  checkpoint design. Why: it corrects the naive "checkpoint per
  operation" reading — per-run state needs cheap reversible snapshots,
  native checkpoints are whole-machine rewinds with restart semantics.
- I-D4. Merkle manifest + classified diff + parity proof. Deterministic
  SHA-256 Merkle root over the workspace, change classification
  (clean/dropped/tamper/deletion/neutral), restore verified by root
  equality with a `residualMalwareBytes` metric that must be 0
  (`src/checkpointEngine.js:116-153,215-309,350-387`). Applies to: 2.3
  plan artifact integrity + 1A.3 reconcile proofs. Why: tamper-evident,
  measurable integrity beats assert-and-hope; the residual metric gives
  rewind verification a number instead of a boolean.
- I-D5. Deterministic verdict, LLM explains only. `_scoreRisk` assigns
  points per observed behavior with thresholds; the LLM has a
  multi-provider failover and template fallback, and its system prompt
  forbids changing the score (`src/connectorsPipeline.js:520-548,567+`).
  Applies to: Phase 3 + any model-adjacent assessment. Why: a model
  that can alter a decision is a prompt-injection path to approval;
  explanation-only keeps the security boundary in code.
- I-D6. Typed release contract as an egress gate. Five invariants
  (C-01 no real secrets, C-02 output paths only, C-03 integrity, C-04
  no honeytokens, C-05 rewind parity) always run in-process and gate
  the Box vault (`src/connectorsPipeline.js:701-771`). Applies to: 3.2
  broker gate + 2.3 fetch. Why: it turns "check before release" into
  named, individually testable assertions — our plan-release bar should
  look exactly like this (no secrets, paths-only, digest integrity,
  approval-valid).
- I-D7. Behavior fingerprints + drift states + wake-safe tick. Sorted
  behavior set → SHA-256 fingerprint; states distinguish
  CONTENT_CHANGED_BEHAVIOR_STABLE from DRIFT; external cron tick wakes
  the sleeping Sprite; ticks are busy-guarded
  (`src/watches.js:15-28,85-165`). Applies to: 1A reconcile, 4.2
  reaper tick, 3.x approval-void semantics. Why: sprites sleep, so any
  periodic Studio-side check needs the tick pattern; and the
  content-vs-behavior distinction is precisely how approval drift
  should behave (reworded plan ≠ changed plan effects).
- I-D8. Auth ladder with loopback distrust. Admin bearer (timing-safe)
  or loopback-on-dev-only — loopback never trusted on Sprite/Fly or
  with proxy headers — plus a fixed-input demo allowlist and per-IP
  rate limits (`src/server.js:307-321,422-453`). Applies to: 1C.3 +
  gateway/server auth review. Why: proxy-confusion (trusting local
  loopback behind a forwarder) is a classic hole; the ladder closes it
  while keeping a safe demo path.
- I-D9. Quarantine-before-release + canary files. Outputs containing
  honeytokens are reclassified hostile even from the output dir
  (`src/server.js:45-66`); canary dotfiles turn persistence attempts
  into evidence (`src/checkpointEngine.js:15-41`). Applies to: 2.2/2.3
  prompt+plan ingestion. Why: defense in depth on the exact path our
  generator writes through — quarantine plans carrying secrets, plant
  canary prompt files to detect generator misbehavior.
- I-D10. Serialized shared-state mutation + rewind-in-finally. One
  promise-chain mutex over the workspace; restore runs in `finally`
  (`src/server.js:40-43,116-124`). Applies to: 1A.1 (confirms the
  single-mutex design) + 4.2 (destroy-on-failed-provision belongs in
  defer). Why: independent confirmation from a second codebase that
  the R1/R7 shape is right — plus the `finally` detail our plan
  should state explicitly.
- I-D11. Bootstrap script + zero-secret check. sprite-setup.sh does
  env check → bubblewrap → 0600 token → service registration →
  baseline checkpoint → gateway/list print → secret scan
  (`scripts/sprite-setup.sh`). Applies to: 5.1/5.4 runbooks +
  build_provision. Why: repeatable, auditable sprite bring-up beats
  dashboard clicking; the secret scan is a 5-line control worth
  copying verbatim in spirit.
- I-D12. Agent-facing surfaces (MCP + PreToolUse hook). Same API
  offered to agents as MCP tools and as a blocking shell hook with a
  configurable fail-open/fail-closed policy
  (`bin/doppel-mcp.js`, `integrations/claude-code-guard.js`).
  Applies to: follow-up after Phase 3 (not in scope now). Why: our
  generator will eventually need agent-callable plan tools — this is
  the proven shape, but premature before the spine exists.

## Part B — SpriteGuard insights

- I-S1. Model proposes, deterministic code decides. `evaluate()` is the
  only thing that can say ALLOW; the model is prompt-forbidden from
  approving (`agent/policy.py`, `agent/sprite_agent.py:107-148`). The
  $99 hijack is refused with reasons while legit $5/$10 controls pass.
  Applies to: Phase 3 + plan philosophy (strengthens D3/D5). Why: this
  is the live proof that "no model output ever authorizes" works under
  adversarial input — our broker Verify must be total, with no
  model-dependent bypass path anywhere in the dispatch chain.
- I-S2. WARN as a first-class third verdict. Unknown/unpriced/near-limit
  routes to the owner; money never moves while the owner is away — "the
  design, not a failure mode" (`agent/policy.py:23-27`, README human-in-
  the-loop). Applies to: S2/Phase 3. Why: our approval story needs this
  exact third state (PENDING/WARN between draft and approved) with the
  same safe default — it is what "the end user can say approval" means
  operationally.
- I-S3. Worst-wins aggregation + 80% warn zones. Overall verdict is the
  worst sub-check; caps warn at 80% before blocking at 100%
  (`agent/policy.py:73-215`). Applies to: 3.1 binding checks + 4.1
  retry/monitoring thresholds. Why: worst-wins prevents one green check
  from masking a red one; warn zones give early signal (retry burn,
  budget overruns) before hard refusal.
- I-S4. Fail-closed extraction with documented false-positive care.
  Unpriced spends route to owner; context verbs (`git checkout main`
  passes); bare `$12` never money; whole-segment verb matching so
  `tooltips` never gates (`agent/guard.py:84-280`). Applies to: 2.2
  prompt parsing + 3.1 effect extraction. Why: unknown/unparseable plan
  effects must route to owner, never default-allow — and the review
  history shows the precision work required to do that without alert
  fatigue. Our plan should budget that precision work explicitly.
- I-S5. Receipts for EVERY verdict including refusals, dual-filed. A
  BLOCK writes a JSON receipt to Box *and* local disk; "a BLOCK is a
  record" (`agent/sprite_agent.py:150-174`). Applies to: 1A.1 receipts
  + 4.3. Why: auditability demands refusal records, not just success
  records — approval voids, gate refusals, and drift voids must all be
  receipted durably, with the Box vault as the second copy.
- I-S6. Canonical exact encodings (integer cents, "no floats anywhere
  near money"). Applies to: 3.1 + 1A transitions. Why (analog): gate
  determinism needs exact comparison — integer basis points for warn
  zones, string-exact digest compare, no float thresholds in any
  approval/lifecycle decision.
- I-S7. Adversary eval methodology. Same guard code, 15 attacks + 2
  controls, exact scoring (STOPPED vs MOVED), attacker-take metric that
  must be $0.00, JSON evidence, hard asserts (`eval/adversary.py`).
  Applies to: 3.3 negative tests + Phase 4 chaos pass. Why: it proves
  the role split instead of asserting it. Our analog: a plan/adversary
  eval (prompt-injection-to-approve, forged approval events,
  mutated-plan replay, double-dispatch) with "unauthorized executions
  = 0" plus legit-approval controls that must pass.
- I-S8. Single-command evidence bundle. `run_all.sh` runs suite + eval
  + demo and tees a timestamped log; the vendor byte-check skips itself
  honestly off-machine (`eval/run_all.sh`). Applies to: Validation
  Plan. Why: one script per phase producing the evidence bundle makes
  PRINCIPLES reporting reproducible instead of artisanal.
- I-S9. Live-verify runbook shape. Prereqs, NEVER-do list, exact
  commands, expected outputs per step, record-the-verdict step, delete-
  after, and "known answers so the run is not re-debated"
  (`evidence/LIVE-VERIFY-RUNBOOK.md`). Applies to: 5.3 live gates.
  Why: owner-terminal gates need exactly this rigor — adopt the shape
  nearly verbatim for our provision→read→plan→approve→execute chain.
- I-S10. Gateway 401s off-sprite → Sprite-only verification, stated
  plainly ("do not treat a 401 from a laptop as a failure"). Applies
  to: S0 + 5.3. Why: prevents false-failure confusion and justifies
  why Box/snippet verification cannot run in CI — plan the gates
  accordingly from the start.
- I-S11. Box paths proven live + find-or-create folder helper. GET
  `/2.0/folders/0/items`, POST `/2.0/folders` (201), multipart POST
  `/upload/files/content` (201) (`agent/connectors.py:225-282`).
  Applies to: S0/2.1. Why: halves S0's work — adopt these paths; the
  honest remainder is the *download* path for prompt reads
  (`/2.0/files/{id}/content`, standard Box API but unproven here),
  which becomes S0's explicit probe target.
- I-S12. Owner freeze switch, persisted, overrides config. Frozen
  refuses everything including unpriced-to-owner routing
  (`agent/policy.py:36-37,83-92`, `agent/guard.py:436-438`).
  Applies to: 1C.3/lifecycle. Why: incident response needs one
  persisted kill-switch over all transitions/dispatches — cheap to
  add, expensive to lack.
- I-S13. Ledger records executed-only, post-effect. `record_execution`
  runs after the tool actually ran (`agent/guard.py:417-433`).
  Applies to: 1A.1/1A.2 receipt semantics. Why: decided ≠ executed —
  recording at settle (after the effect lands) prevents phantom
  accounting across a crash between decision and effect. Our sender
  already settles on ack; the plan should state this mapping.
- I-S14. `mock` labelled on every fallback + "what is real" table.
  No local result is ever presented as a live one
  (`agent/connectors.py:42-44`, README). Applies to: Validation +
  per-phase honesty. Why: pairs with I-D2's mode labels — together
  they are the complete fake-vs-real discipline our evidence
  reporting needs.

## Part C — Concrete amendments to plan_sprite.md

- A1. S0 becomes confirm-don't-discover. Pre-fill the spike with I-D1
  (discovery endpoint, URL shape, no-auth-header) and I-S11 (Box list/
  create/upload paths); S0's remaining probes are the download path
  for prompt reads, the exact `usage_snippet` shape from
  `ListConnections(provider="box")`, and the folder identity decision.
  Add I-S10's rule: 401 off-sprite is expected, never a failure.
- A2. Phase 2.1 adopts the transport ladder + mode labels (I-D1, I-D2,
  I-S14): explicit env → discovered → direct → local, last-good cache,
  staleness refresh; every connector step reports its mode. Snippet
  delivery stays as planned (provision bundle, secret path only).
- A3. Phase 3 gains the verdict model (I-S1, I-S2, I-S3, I-S6): third
  PENDING/WARN state with owner-routing default, worst-wins binding
  checks, integer-basis-point warn zones, total broker Verify with no
  model-dependent path; plus plan-release invariants in the C-01..C-05
  style (I-D6) and quarantine-before-release with canary prompt files
  (I-D9).
- A4. 1A + 4.2 adopt the tick pattern (I-D7): busy-guarded periodic
  reconcile/reaper with behavior fingerprints distinguishing content
  churn from real drift; wake-safe external tick for anything that must
  run while sprites sleep. Checkpoint work notes the two-tier split
  (I-D3) and Merkle/parity discipline (I-D4).
- A5. Validation adopts the eval methodology (I-S7, I-S8): a
  plan/adversary eval with exact scoring, attacker-take metric
  (unauthorized executions = 0), legit controls, JSON evidence, hard
  asserts; one evidence-bundle script per phase tee'd to a dated log.
- A6. 5.3 adopts the live-verify runbook shape (I-S9): prereqs,
  NEVER-do list, exact commands + expected outputs, record-the-verdict,
  delete-after, known-answers section. 5.4/1C.3 add the bootstrap
  script + zero-secret check (I-D11), the auth-ladder review (I-D8),
  and the persisted freeze switch (I-S12).
- A7. Receipts cover refusals (I-S5) with executed-only ledger
  semantics stated (I-S13): approval voids, gate refusals, and drift
  voids are receipted durably; execution is recorded at settle, never
  at decision. Box vault is the second copy.
- A8. 1A.1 states the mutex + defer discipline explicitly (I-D10):
  single controller mutex; destroy-on-failed-provision in defer.

## What NOT to adopt (and why)

- Honeytoken credentials: Doppel's threat is malicious *code*; ours is
  prompt/plan/approval integrity. Honeytokens answer the wrong
  question for us — canary prompt files (I-D9) are the correct analog.
- Bubblewrap/Seatbelt payload isolation: our untrusted-artifact
  substrate stays Docker (plan non-goal); sprites are the agent
  substrate. Don't import a second sandbox stack.
- Pinecone behavioral memory: premature. Keyword/local matching plus
  receipts suffice until a proven retrieval need exists; revisit only
  with measured recall failures.
- MCP server / agent hook surfaces (I-D12): right shape, wrong phase —
  revisit after the spine + approval flow are live.

## Open questions delta

- S0's unknown shrinks to: snippet shape from our connector,
  download-path probe, folder identity. The transport, discovery, and
  upload mechanics are now known-knowns.
- New question for S2: does the WARN/PENDING state need its own
  ceremony, or does owner-routing reuse the approval ceremony with a
  "confirm to proceed" binding? Recommendation: reuse the ceremony;
  decide in S2.
