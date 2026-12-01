# **Architectural decision: stop prompt whack-a-mole**

**I recommend a combination of approaches 1, 2, and 3, implemented in that order. Stop approach 5.**

The underlying problem is that we are treating a large, strict, machine-readable contract as something a language model should reconstruct reliably from prose.

That is the wrong reliability strategy.

The objective should be to make the generation pipeline resilient to imperfect model output, without making the validator permissive.

The governing principle:

**The model may make mistakes. The platform must never silently accept or repair them.**



Recommended architecture

&#x20;Bounded validator-feedback correction, generated schema guidance, and optional provider-supported constrained decoding.



## **1. Recommended design**

**Step 1 — Generate**

Model generates the complete `miniappspec.json`.

Untrusted output

**Step 2 — Strict validation**

Trusted Studio validator performs strict decoding and `spec.Validate`.

Authoritative gate

**Step 3 — Decision**

Valid

Accept candidate and continue to governance.

Invalid

Return exact diagnostic to the model for correction.

**Step 4 — Bounded correction**

Model produces a completely new artifact. Validate again. Maximum two correction turns initially.

**Step 5 — Final outcome**

Valid artifact proceeds to governance. Exhausted attempts return failure with the complete diagnostic trace.

Fail closed

### **2. Decisions on your four questions**

**Q1. Which approaches?**

| Approach                       | Decision                                          |
| ------------------------------ | ------------------------------------------------- |
| 1. Validator-feedback loop     | Implement first                                   |
| 2. Machine-readable schema     | Generate from canonical contract; use as guidance |
| 3. Constrained decoding        | Support as an optional capability                 |
| 4. Narrower generator contract | Defer; reconsider if evidence warrants            |
| 5. Prose pinning               | Stop adding individual shape instructions         |

The important detail about approach 2: do not maintain a separate hand-written JSON Schema that can drift from Go's actual contract. Establish one source of truth and test schema consistency.

**Q2. Where does the loop live?**

In the trusted Studio-side generation orchestrator, adjacent to the authoritative validator.

Not in:

- The user's OpenCode session.
- The CLI as an independent validation authority.
- The generated artifact itself.
- An unconstrained agent self-correction mechanism.

The orchestrator coordinates model turns and validation. The validator remains authoritative.

**Provenance:** Record repair attempts separately from MiniappSpec. Include generation ID, attempt count, model/provider, contract version, diagnostics, original artifact digest, final artifact digest, and validation outcome.

Do not add repair metadata to the canonical artifact schema just to track generation history.

**Trust implications:** A repaired artifact should have the same admission and release eligibility as a first-attempt artifact, provided it passes exactly the same validation and governance checks. Repair history remains visible for audit and analytics. It must never bypass human approval or policy checks.

**Bounds:** Start with:

- One initial generation.
- Maximum two correction turns.
- A cumulative token/spend ceiling.
- Overall execution timeout.
- Maximum artifact size.
- No retries for unrelated infrastructure, authorization, or policy failures.

The owner authorizes this bounded retry policy when authorizing the dispatch. It should not require six separate owner cycles.

**Q3. Constrained decoding and proxy coupling**

Yes, provider coupling is acceptable at the adapter boundary, but not in the core Miniapp Studio contract.

I would assign responsibilities as follows:

- Studio architecture owner: defines the provider-neutral structured-output capability.
- Proxy maintainer: implements upstream response-format/schema transport, capability negotiation, allowlisting, and audit.
- Governance owner: retains authoritative strict decoding and semantic validation.

Constrained decoding improves shape compliance; it does not establish that the generated miniapp is semantically valid.

**Q4. What closes this?**

Do not use N consecutive successful generations as the sole criterion. That can conceal untested sections.

Use a representative, stratified generation evaluation:

1. Cover all ten top-level sections and representative step types.
2. Measure first-attempt validation rate.
3. Measure final validation rate after bounded corrections.
4. Record correction-turn distribution and token expenditure.
5. Verify invalid artifacts are never admitted.
6. Verify exhaustion always fails closed.

I suggest an initial minimum of 30 representative generation trials, followed by a larger evaluation before declaring production reliability. Zero invalid artifacts accepted is non-negotiable.

## **3. The additional architectural change I would make**

I would introduce an explicit distinction between **generation success** and **validation success**.

These are different measurements:

- First-pass generation success: model output passes without correction.
- Recovered generation success: output passes after bounded correction.
- Final failure: output remains invalid after the correction budget.

This gives us something valuable: evidence of whether the model itself is improving, whether the correction mechanism is effective, and whether the schema or generation contract is unnecessarily difficult.

Do not optimize only for the final green status.

## **4. My implementation directive**

I would send the following decision to the coding agent:

# Architectural Decision: Replace Prompt Whack-a-Mole with Bounded Contract-Driven Generation

Proceed with a bounded validator-feedback generation loop.

### Decisions

1. Retain MiniappSpec and strict decoding.
2. Stop individually appending prompt instructions for every newly discovered schema violation.
3. Implement a maximum of two correction turns after the initial generation.
4. Place orchestration in the trusted Studio-side generation boundary, not the user's CLI or OpenCode session.
5. Preserve the exact original validation diagnostic and return it to the model as structured correction feedback.
6. Require the model to produce a complete replacement artifact. Never patch, coerce, clamp, or silently massage generated output.
7. Strictly decode and validate every attempt independently.
8. Persist generation and correction provenance outside MiniappSpec.
9. Preserve existing admission, policy, review, approval, and release gates.
10. Enforce configurable token, spend, timeout, and artifact-size limits.
11. Stop immediately on unrelated infrastructure, authorization, or policy failures.

### Schema strategy

Investigate establishing a machine-readable schema derived from the canonical Go contract.

Use it for:

- Model instructions.
- Optional provider-supported constrained decoding.
- Contract consistency tests.

Do not create a competing schema or weaken Go validation.

### Provider strategy

Design structured-output support behind a provider-neutral capability interface.

The core generation pipeline must continue functioning through bounded validator-feedback correction when the upstream provider does not support constrained decoding.

Do not make a particular provider's proprietary response-format API mandatory.

### Required tests

Demonstrate:

- First-attempt valid generation.
- `business` array versus object correction.
- Other representative nested type violations.
- Multiple simultaneous validation diagnostics.
- Successful correction followed by strict validation.
- Invalid output after all correction turns.
- Non-retryable infrastructure failures.
- Spend and timeout exhaustion.
- Complete provenance preservation.
- No invalid artifact reaching governance.
- No change to existing tenant, security, approval, or release invariants.

### Evaluation

Run representative generations covering all ten top-level contract sections and relevant workflow step types.

Report separately:

- First-attempt pass rate.
- Final pass rate.
- Average and maximum correction turns.
- Model expenditure.
- Persistent failure categories.

Do not declare success merely because one corrected artifact passes.

### Implementation boundaries

Investigate the existing generation and dispatch architecture before designing new interfaces.

Prefer reuse and minimal changes. No MiniappSpec deletion, no competing contract, no public envelope break, no commits without authorization, and no live dispatch without explicit owner authorization.

The current `business`-as-array failure should be retained as a regression fixture, not merely patched with another prompt sentence.

**Objective:** The platform must reliably handle imperfect model output while maintaining strict, auditable artifact governance.

**My bottom line:** Stop teaching the model the entire contract one sentence at a time. Give it machine-readable guidance, let it correct its own mistakes within a strict budget, and let Studio—not the model—decide what is valid.