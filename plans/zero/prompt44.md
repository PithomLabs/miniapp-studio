# **Miniapp Studio roadmap: where we are and what comes next**

My recommendation is to stop treating this as an architecture-hardening exercise and start treating it as a product-building exercise.

You have completed a substantial amount of foundational work. The next milestone should demonstrate that Miniapp Studio can solve **one real business problem for one real user**, not merely demonstrate that its CLI, approval and deployment machinery work.

## **1. The original roadmap**

The product vision has always been:

A non-technical business owner describes an outcome in ordinary language. Studio turns that intent into specialized miniapps, determines which capabilities and permissions are required, validates and tests the result, gets appropriate authorization, and runs it in an isolated environment.

The architecture has four central parts:

| Component  | Responsibility                                               |
| ---------- | ------------------------------------------------------------ |
| Studio     | Trusted factory, governance, approvals and lifecycle control |
| Miniapps   | Small, composable business capabilities                      |
| Primitives | Internal technical building blocks                           |
| Agents     | Generate and coordinate work, but never own authorization    |

The intended technology direction remains Go, PostgreSQL/Neon, Fly.io Machines and Sprites, and provider integrations through controlled connectors.

## **2. What we have actually completed**

Foundation completed

| Milestone   | Result                                                                                            |
| ----------- | ------------------------------------------------------------------------------------------------- |
| S1–S2       | CLI contracts, MiniappSpec, validation, admission, independent execution and risk classifications |
| S3–S4       | Generator, conversational wizard, capability/primitive separation                                 |
| S5          | Review cards, digest-bound approvals and owner checks                                             |
| S6          | Fixture testing, dry-run and honest evidence taxonomy                                             |
| S7          | Trusted broker, deterministic packaging, release integrity, stop and rollback                     |
| S8          | Execution entrypoint, operational commands and complete lifecycle E2E                             |
| Config      | Default model, secrets registry, configuration doctor, Fly mapping and Sprite smoke workflow      |
| Prompt42–43 | Four P1 and eight P2 findings remediated, with P1-4 fail-closed                                   |

The complete CLI lifecycle is implemented and tested.&#x20;

prompt41-s8-evidence.md



The adversarial remediation also establishes implementation integrity.&#x20;

prompt42-remediation-evidence.md



## **3. The honest current state**

We must distinguish a complete technical foundation from a working product.

| Capability                      | Current reality                                                 |
| ------------------------------- | --------------------------------------------------------------- |
| Generate MiniappSpec            | Implemented; live model usage still needs supervised validation |
| Validate and review             | Implemented                                                     |
| Approval verification           | Implemented; independent human authorization still missing      |
| Packaging and deployment broker | Implemented and locally tested                                  |
| Fly Sprite deployment           | Live mutations disabled                                         |
| Miniapp execution               | Fixture-backed                                                  |
| Live provider reads             | Not yet demonstrated as a complete miniapp workflow             |
| Generated executable Go         | Not part of the current POC                                     |
| Status, runs, logs              | Implemented; non-mutating live reads conditionally permitted    |

The current POC ships declarations, not arbitrary Go executables, and its execution path remains fixture-backed.&#x20;

prompt41-s8-evidence.md



The critical restriction is P1-4: no trustworthy out-of-band human authorization currently exists. All live Sprite mutations remain disabled.&#x20;

prompt42-remediation-evidence.md



## **4. The actual MVP roadmap**

I recommend four product-oriented milestones, in this order.

**M1 — First useful miniapp**

Next

**GitHub Actions Failure Investigator**

A user provides a failed workflow run. Studio generates a miniapp that inspects the failure, identifies the failed jobs, extracts relevant log evidence and explains what likely happened and what to do next.

One real business outcome, one provider, read-only permissions.

**M2 — Real generation and execution**

Prove one supervised OpenCode/OpenRouter generation and one actual read-only GitHub Connector execution through the existing trusted Studio integration boundary.

Replace fixture-only demonstration with evidence from real provider data.

**M3 — Fly-hosted deployment**

Establish independent human authorization for consequential operations, then deploy the same miniapp into a real Fly Sprite.

Verify remote execution, identity, health, status, stop and rollback.

**M4 — Productization**

Generalize the proven vertical slice into reusable capabilities and connectors. Subsequently introduce more business workflows, multi-app composition, richer owner experience and broader execution classes.

**Why start with GitHub Actions Failure Investigator?**

We already considered this golden path. It is a particularly sensible first product because it demonstrates the entire intent-to-value proposition without requiring external write permissions.

It is also much more meaningful than another technical smoke test: the result must help someone understand and resolve a real failed workflow.

The first version should produce:

- What failed.
- Which job and step failed.
- Relevant evidence from logs.
- Likely cause, clearly distinguished from observed facts.
- Recommended next actions.

It must not create issues, modify repositories or perform any other external writes.

## **5. What we should deliberately postpone**

Do not spend the next development cycle on:

- The fourteen P3 findings.
- Full A–D execution coverage.
- Multi-app composition.
- Arbitrary generated Go.
- Every possible connector.
- Marketplace, billing and white-label.
- Full web UI.
- Machine deployment driver.
- A generalized workflow canvas.
- Durable multi-day orchestration.

These can follow once one business capability has demonstrated actual value.

**My recommendation: M1 is the next concrete action.** Build one genuinely useful read-only miniapp, validate its real business behavior, and then use it to justify the investment in live Sprite authorization and deployment.

## **Next coding-agent prompt**

I would call this **Prompt44 — First Useful MVP: GitHub Actions Failure Investigator**.

This is an implementation task, not another adversarial review or architecture-planning exercise.

# Prompt44 — First Useful MVP: GitHub Actions Failure Investigator

## Objective

Build the first genuinely useful business miniapp using the existing Miniapp Studio architecture.

The chosen golden path is a **GitHub Actions Failure Investigator**.

A user describes the task in plain English, supplies a GitHub repository and failed workflow run, and Studio generates a miniapp that investigates the failure and produces an evidence-backed explanation with recommended next steps.

The objective is to move Miniapp Studio from a technically complete, fixture-backed POC to its first useful, real-world business capability.

This is an MVP implementation increment. Do not produce another broad architecture review or spend time polishing unrelated technical debt.

## 1. User experience

The owner should be able to describe:

"I want to investigate failed GitHub Actions workflow runs, identify the failed jobs and steps, understand the likely cause, and recommend how to fix them."

The OPS wizard should guide the owner through the minimum necessary information:

- GitHub repository.
- Workflow run or run URL.
- Desired investigation outcome.

Do not expose GitHub API paths, execution classes, primitives, SQL, Go, or connector implementation details.

## 2. Miniapp behavior

The generated miniapp must:

1. Retrieve workflow run metadata.
2. Identify failed jobs and steps.
3. Retrieve relevant failure logs.
4. Extract supporting evidence.
5. Explain the likely cause.
6. Distinguish observed facts from inferred explanations.
7. Recommend concrete corrective actions.
8. Produce a readable investigation report.

Every finding must identify its source, such as workflow run, job, step, or log evidence.

Never invent diagnostic evidence. Missing or inaccessible logs must be reported explicitly.

The investigation is read-only. The miniapp must never create issues, modify repositories, rerun workflows, change settings, or perform other external writes.

## 3. Architectural requirements

Preserve all approved Studio architecture and Prompt41/43 security invariants.

- Reuse the existing MiniappSpec, generator, wizard, primitive registry, validator, admission and CLI contracts.
- Keep business capabilities distinct from internal primitives.
- Use one clearly defined business capability: investigating a failed workflow run.
- Use the minimum necessary registered read-only GitHub primitives.
- Preserve application and tenant isolation.
- Use the existing trusted connector/gateway boundary for provider access.
- Provider credentials must never enter generated specifications, agent prompts, Sprite environments, logs or reports.
- Keep authoritative connector access and credential handling in the trusted Studio boundary.
- Do not introduce arbitrary generated Go code.
- Do not bypass admission or authorization to make the demonstration work.

Inspect the existing connector and server capabilities first. Reuse them. Implement only the missing functionality required for this vertical slice.

Do not create a parallel GitHub integration or expose raw provider credentials as a shortcut.

## 4. Real execution, not another fixture-only demonstration

The current execution implementation is fixture-backed. The MVP must establish the smallest safe production execution path for this read-only capability.

The preferred architecture is to execute provider reads through the existing trusted Studio/server connector path, while preserving the separation between untrusted execution environments and authoritative provider credentials.

If the existing interpreter cannot express or execute this capability safely, identify and implement the smallest necessary extension at the correct architectural boundary.

Do not silently present fixture execution as live execution.

Maintain explicit evidence distinctions:

- Fixture-backed.
- Actual read-only provider observation.

The resulting report must identify the evidence level and its provenance.

During this implementation increment, use fake-backed adapters and controlled fixtures only. Do not perform live GitHub Connector, OpenCode, OpenRouter or Fly calls.

Provide a precise owner-run procedure for subsequently validating one real, read-only workflow investigation.

## 5. Golden-path acceptance

The implementation must demonstrate the complete local lifecycle:

`init → generate → validate → test → review → run → status → logs`

Use the actual Studio CLI and existing machine-readable contracts.

The generated specification must be generic enough to investigate different repositories and workflow runs. Do not hardcode one repository or historical run into the implementation.

Use representative workflow fixtures, including:

- Successful workflow.
- Failed workflow with multiple jobs.
- Failed step with meaningful logs.
- Missing or inaccessible logs.
- Malformed or incomplete provider responses.
- Credential-shaped content in logs.
- Oversized provider responses.
- Ambiguous failure evidence.

The investigator must not claim certainty when the evidence only supports a hypothesis.

## 6. Security and reliability

Test:

- Read-only scopes enforced by admission.
- Attempts to request write permissions rejected.
- Application and tenant isolation.
- Missing repository/run inputs.
- Unauthorized provider access.
- Provider errors and timeouts.
- Bounded response sizes.
- Secret and token redaction.
- Malicious log contents.
- Failure evidence provenance.
- Partial results and incomplete investigations.

Preserve the existing P1/P2 remediations.

P1-4 remains unresolved. Do not re-enable or bypass the hard refusal on live mutations. Deploy, stop, rollback, Sprite provisioning and other consequential operations remain prohibited.

The existing PTY ceremony is not independent human authorization.

## 7. Scope restrictions

Do not implement:

- Multi-app composition.
- Arbitrary generated Go.
- A general workflow canvas.
- A marketplace.
- Billing or white-label features.
- Every GitHub API capability.
- Additional connector providers.
- Class B–D execution expansion.
- A new authentication framework.
- New deployment architecture.
- Full web UI.
- Unrelated P3 cleanup.

Do not redesign the Miniapp Studio architecture.

Do not modify unrelated features merely because an opportunity for improvement is discovered.

## 8. Definition of done

The MVP slice is complete when:

1. A business owner can describe the investigation task through OPS.
2. Studio generates a valid, capability-oriented MiniappSpec.
3. Admission proves the miniapp has only the required read-only authority.
4. The test suite exercises realistic workflow investigations and verifies actual expected values.
5. The execution path produces an evidence-backed investigation report.
6. Failure and uncertainty are communicated honestly.
7. Application and tenant boundaries remain enforced.
8. All tests, build, vet and formatting gates pass.
9. The same implementation is ready for a separately authorized real read-only GitHub validation.
10. Documentation explains exactly what is real, fixture-backed, and still awaiting owner authorization.

Produce:

`docs/prompt44-mvp-evidence.md`

Include:

- Business outcome demonstrated.
- MiniappSpec and capability mapping.
- Execution architecture.
- Connector operations and permission scope.
- Example investigation output.
- Test evidence.
- Security boundaries.
- Known limitations.
- Exact owner-run live-validation procedure.
- Remaining steps before Fly Sprite deployment.

## 9. Execution discipline

Investigate briefly, then implement. Do not spend the increment producing another plan unless an actual architectural blocker prevents execution.

Work against the existing repository. Preserve all existing invariants and passing tests.

No commits, pushes, live external calls, deployments, Sprite mutations, secret changes or database migrations.

If a genuinely necessary capability is unavailable, identify the exact blocker and the smallest durable solution. Do not replace missing functionality with a fake and declare the MVP complete.

**Guiding principle: Make one useful miniapp work exceptionally well. Prove the business outcome. Then generalize only what the evidence justifies.**

**My final recommendation:** Make Prompt44 the next development milestone. Do not spend another cycle reviewing the architecture or fixing cosmetic P3 findings.

The first success worth celebrating is not another green test suite. It is a business owner describing a problem, Studio generating the solution, and the miniapp returning a trustworthy diagnosis based on real business data.

Fly Sprite deployment is the subsequent milestone, gated by genuine independent human authorization.