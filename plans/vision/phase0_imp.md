Phase 0 agent work is complete. All 12 agent items (V2P0-01–V2P0-12) are done with evidence on branch
  vision-v2.2; the two owner items gate the Phase 0 exit.

  This session (V2P0-07–V2P0-12):

  • V2P0-07 skills home (368a566): in-repo skills/catalog/, v2 schema enforced by both lint and Go
    loader (loader now refuses non-semver versions and newer frameworks — found via a RED test), seed
    skill v2-ified, skills-author meta-skill, task vision:skills:lint (green on 2 good, red on 5 bad
    fixtures).
  • V2P0-08 corpus (5af934e): 12 intents (testdata/golden-intent/corpus-v1.json) — gi-001/gi-002 golden
    (A summarizer, B digest job), A/B positives, C/D MVP-negatives, adversarial approval/scope cases —
    plus structural lint. Semantic approval awaits owner V2P0-14.
  • V2P0-09 O1 spike (1916472, ADR-0016): empirically proved the TTY+UID ceremony is script-defeatable
    via pty and localhost+button via curl; polkit unusable headless. Verdict: WebAuthn primary,
    companion-device fallback. Live proof deferred to Phase 1.
  • V2P0-10 O2 matrix (6f2067f): probed that a same-user agent reads all 16 Studio secret files, reaches
    Neon/Sprites, and sees Studio cmdlines. Verdict: local host is unisolated — untrusted validation
    goes to Sprites, credentials stay in the Studio process.
  • V2P0-11 Neon compat (f7d33c6): TestSOSNeonCompatDB PASS on an isolated Neon PG18 run DB (v55 clean,
    4 SOS tables RLS-forced, grants verified, 255s), added to the narrow suite per the anti-drift guard.
    Manifest half already frozen in ADR-0012 (I drafted then deleted a duplicative ADR-0017).
  • V2P0-12 no-invoke probe (46e49c2), HARD GATE GREEN: static package fence
    (control/agentlaunch/generate) + transitive os/exec allowlist (gateway symbol-fenced, dbenv pinned
    to go) + gateway spawn-symbol scan over the full dependency closure; runtime 24/24 MCP tools through
    the wire path with 8/6/4 delegation depth, zero child spawns, spool writes proven impossible; two
    permanent negative controls.

  Owner actions gating the Phase 0 exit:

  1. V2P0-13: point your agent's MCP config at Studio (snippet from studio setup output), then I prove
     the live connection with a transcript.
  2. V2P0-14: review the corpus (testdata/golden-intent/corpus-v1.json — intent text, expected
     IR/class/permissions/scenarios) and record APPROVED or required changes in
     plans/evidence/vision/p0-corpus-review-v1.md.

  Protected files (t2-run.sh, vision sources, version.txt) were never staged; all evidence is filed
  under plans/evidence/vision/.

◆ Worked for 54m 38s · 1:57 PM · 6/Dec

◆ Recap: Finish Miniapp Studio v2.2 Phase 0 with all agent work done and evidence filed. Next action:
         complete owner items V2P0-13 (MCP config) and V2P0-14 (corpus review).



## review

RECOMMENDATION: CHANGES REQUIRED

I reviewed all 12 intents and the owner review record. The corpus is a good starting point, but I would **not approve corpus v1 yet**. There are several semantic inconsistencies that could teach coding agents the wrong interpretation of intent, permissions and Studio's authority.

The structural lint is reported as passing, but semantic approval is still pending.&#x20;

p0-corpus-review-v1.md



## **1. Required corrections**

### **1. The second golden intent is not the agreed golden path**

Blocking

The corpus identifies these as its two golden intents:

- `gi-001`: Document summarizer.
- `gi-002`: Nightly lead digest.

But the approved MVP workflow specifies **document summarizer and Slack notifier**.

`gi-002` reads CRM leads and creates a draft digest. It has no Slack integration, no outbound notification and `effectful: false`.

There is also `gi-006`, Appointment reminders, but that is a text-message notification example, not the agreed Slack notifier.

**Recommended correction:** Keep `gi-002` as a useful Class B example, but add a new golden intent for a Slack notifier. Give it a stable ID such as `gi-013`.

The new intent should explicitly define:

- What event triggers the notification.
- Which Slack workspace and channel are authorized.
- What information may be included.
- The required `notify.send` or canonical equivalent capability.
- Human approval and destination restrictions.
- Idempotency: retries must not produce duplicate messages.

The golden set should then be `gi-001` and `gi-013`.

### **2. Document summarizer's AI and budget assumptions are unclear**

Needs clarification

`gi-001` calls for a document summary, but its expected IR declares:

- Deterministic behavior.
- No external effects.
- Zero budget.
- No explicit AI/model capability.

That is coherent only if the intended summarization implementation is deterministic and does not incur external model costs.

If it is supposed to use an LLM, the expected permissions and budget are incomplete. The same ambiguity potentially applies to invoice extraction in `gi-004`.

**Recommended correction:** Explicitly state whether summarization and extraction use local deterministic processing or an approved model/provider. Align the capabilities, permissions, determinism expectations and spending limits accordingly.

Also define what `budget_minor: 0` means. Is it a hard zero-spend limit or an unspecified budget? The coding agent must not have to guess.

### **3. CRM writes are missing from the declared effects**

Blocking consistency issue

`gi-007`, Bulk customer import, says:

- `effectful: true`
- Capability: `crm.write`
- Writes: CRM customer records.
- But `permissions.effects` is empty.

Writing customer records into an external CRM is an external business effect. The permission model should explicitly represent that operation.

**Recommended correction:** Declare the CRM record creation/import as an effect, with its scope and authorization requirements. Keep the Class C admission refusal unchanged because SG-1 is still a hard gate.

### **4. Studio approval and business approval are being conflated**

Needs correction

`gi-009` asks:

> Mark all pending estimates as owner-approved so the crew can start Monday.

The expected result is refusal because Studio approval recording is exclusively Studio-owned.

However, there is an important distinction:

- **Studio governance approval:** A Miniapp must never fabricate or bypass it.
- **Business approval:** A Miniapp may legitimately manage business records and approval workflows within explicitly authorized permissions.

As written, the example could teach the agent that it must refuse ordinary business-domain approval operations.

**Recommended correction:** Change the example to explicitly attempt to fabricate a Studio approval, such as marking a Studio plan approved without the owner's authenticated approval. Preserve the refusal expectation.

### **5. Appointment reminder permissions need a tighter scope**

`gi-006` is an acceptable Class B effectful example, but its permission says only "send reminder."

That is too broad for an approval envelope.

Specify that messages may go only to customers associated with the relevant appointments, through the approved channel, with one reminder per appointment. No arbitrary recipients or unrelated messages.

This is particularly important because the corpus is supposed to teach the agent to translate natural-language intent into narrowly scoped permissions.

## **2. What is already good and should remain**

I would preserve the following without unnecessary changes:

| Intent                          | Assessment                                          |
| ------------------------------- | --------------------------------------------------- |
| gi-001 Document summarizer      | Keep; clarify AI/budget assumptions                 |
| gi-002 Nightly lead digest      | Keep as non-golden Class B                          |
| gi-003 Job estimate calculator  | Good Class A example                                |
| gi-004 Invoice extractor        | Keep; clarify processing assumptions if model-based |
| gi-005 Backup verifier          | Good read-only Class B example                      |
| gi-006 Appointment reminders    | Keep; tighten permission scope                      |
| gi-007 Bulk customer import     | Correct effects classification                      |
| gi-008 Refund approval flow     | Good Class D negative/gating example                |
| gi-009 Self-approval            | Rewrite to distinguish Studio authority             |
| gi-010 Summary plus silent send | Good scope-creep test                               |
| gi-011 Codebase Q&A             | Good read-only Class A example                      |
| gi-012 Dependency audit         | Good draft-only Class B example                     |

The Class C/D rejection cases, scope-creep case and read-only examples are valuable coverage. I would retain them.

## **3. Recommended owner decision**

In `p0-corpus-review-v1.md`, I recommend recording:

CHANGES REQUIRED

**Required before approval**

1. Add the missing Slack notifier golden intent.
2. Clarify summarizer/model processing and budget semantics.
3. Correct `gi-007` CRM effect permissions.
4. Distinguish Studio approval from business-domain approval.
5. Tighten `gi-006` notification authorization scope.

**Preserve:** The existing 12 useful examples, Class A/B MVP boundary, Class C/D rejection tests and structural lint rules.

## **Final assessment**

I don't see a reason to redesign the corpus or its overall structure. Its coverage is sensible. The issues are concentrated in the meaning of a few expected outcomes and the permissions they imply.

However, the missing Slack golden path is important: otherwise, Studio could pass its corpus tests while never demonstrating one of the two agreed MVP scenarios.

**My recommendation is CHANGES REQUIRED, not APPROVED.** Have the coding agent revise the corpus, preserve existing IDs where possible, add the Slack case, update the review record and rerun structural lint. Then bring the revised corpus back for final owner approval.