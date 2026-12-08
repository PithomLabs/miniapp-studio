# Decision Note: Plane Boundary — Harness Event Loop vs. Studio Orchestrator

**Proposition under review:** leave the overall orchestration plane to the coding-agent harness (it naturally runs an event loop "until it has a concept of done"), with Studio-generated miniapps as deterministic Go programs executing well-defined user tasks (data plane).
**Verdict: right separation of concerns, wrong boundary. Adopt a three-plane split; do not collapse the control plane into the harness.**
**References:** roadmap8.md §1, §2.2, §3, §5.4–5.5, §6.1, §8.3–8.4, §10.1–10.3, §11.3; roadmap8_plan.md class table.

---

## 1. What the proposition gets right

**The inner loop belongs to the harness.** Investigate → plan → implement → test → iterate is naturally an agentic event loop, and OpenCode-class harnesses already implement it well. Studio must not puppeteer keystrokes; roadmap8 §8.3 already grants autonomy inside the envelope ("without asking for permission at every keystroke"), and the MVP plan classifies the bounded build/test steps as Class C inside D-supervision. Re-implementing that loop in Studio would be pure duplication.

**Deterministic Go miniapps are the correct data plane.** A deployed miniapp with no model in its task-execution path gets: no prompt-injection surface in production, deterministic latency and cost, trivial audit, and honest handoff (§3.4, §9.3). This should be promoted from implication to explicit design rule: *a miniapp's runtime behavior is deterministic Go; a model call, if genuinely required, is declared in the plan as a data-plane dependency — never as the miniapp's control flow.* New behavior means a new intent → governed chain (freeze → plan → approval → PR → human merge → redeploy), not a runtime prompt. That closes the loop on §2.2's non-goals.

## 2. Why the harness cannot be the control plane

1. **Wrong timescale and durability.** The harness loop is a process: lives minutes-to-hours, holds state in the model session and local files, dies on crash, redeploy, or sprite sleep. The control plane must hold waits measured in *days* — awaiting plan approval, awaiting human merge (§10.1; Class D with expiry + revocation in the plan). An event loop that terminates at "concept of done" has nothing that can park for a week and resume safely. It also cannot be the always-on intake (§6.1): a loop only runs when dispatched, but Box/Slack intent arrives unconditionally.
2. **Wrong authority.** The harness's concept-of-done is the model's self-assessment. Roadmap8's central invariant is that model output is never authorization (§2.2, §8.4, §11.3). If the harness also controls flow — what runs next, whether approval exists, whether to deploy — the model implicitly self-authorizes every transition. SpriteGuard's lesson is precisely that flow-control decisions must be deterministic code re-checking digest-bound facts in Postgres (§5.5).
3. **No crash or UNKNOWN honesty.** §10.3 requires durable operation intent, idempotency keys, leases/fencing, and reconciliation of ambiguous provider outcomes. A restarted harness loop is a new session: it cannot know which effects already happened, cannot fence a stale worker, cannot quarantine an UNKNOWN. The lifecycle controller and receipts exist because no process-scoped loop can.
4. **No mid-flight revocation.** Freeze switch, per-transition authorization/revocation checks (Phase 1.6), and drift-voids-approval (§5.4) must fire even while the model is confident and mid-loop. Only an outer deterministic layer can check them between steps and refuse to resume the harness.

Rule of thumb: **the control plane is whichever plane must still be correct after a crash — and that must never be running when nobody authorized it.** The harness fails both tests; Studio's orchestrator and the deterministic miniapps pass them.

## 3. The restated architecture: three loops at three timescales

| Plane | Owner | Loop | Timescale | Termination | State |
|---|---|---|---|---|---|
| Generation | Harness on project Sprite | Agentic event loop, episodic | Minutes–hours | **Deterministic done:** Studio validators confirm the plan's acceptance criteria — tests actually executed and passed, evidence classes recorded, envelope respected (W4) — not model self-assessment | Exits via artifacts: plan digest, evidence, PR SHAs; nothing load-bearing stays in-session |
| Control | Studio Orchestrator (always-on machine, Postgres-durable) | Event spine + reconciliation | Hours–weeks | Durable waits resolve on digest-bound human facts; gates verified per §9.2 | Journal/outbox, leases, receipts; survives restarts; drives (and kills) harness loops |
| Data | Deterministic Go miniapps on Fly Machines | Task execution | Microseconds–days | Well-defined task contract | Owned by humans after handoff; no model at runtime |

This is not a departure from roadmap8 — §1/§3 already split brain (agent) from control (Studio). The proposition's framing names the planes correctly but assigns one to the wrong owner: keep the harness as the *generation* plane, keep Studio as the *control* plane, and adopt the miniapp determinism rule as the *data* plane contract.

## 4. Consequence for "concept of done"

Define it once, deterministically: the harness loop ends when the plan's acceptance criteria are verified by Studio's validators (evidence per W4: executed-passed/failed/skipped-with-reason/not-run), and even that "done" means *implementation complete, PR open* — never *released*. Release remains the human merge (§4.3). The model may feel finished earlier or later; only the deterministic check stops the loop.
