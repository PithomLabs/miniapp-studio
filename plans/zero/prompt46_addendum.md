Agreed. We should investigate and reuse the **original Tracker owner-authorization implementation**, rather than inventing another approval mechanism or repeating the incomplete Studio adaptation.

The desired experience is that the coding agent prepares an operation, Studio presents the authorization request, and **you personally type the confirmation in your terminal**.

One important security distinction: manual typing is meaningful only if the agent cannot programmatically control the same authorization channel. The original Tracker implementation must establish whether that protection actually exists.

Add this to Prompt46:

# Addendum — P1-4 Resolution: Investigate and Reuse Tracker's Owner Authorization Pattern

## Objective

Investigate the original owner-authorization implementation in the local Tracker codebase and determine how to correctly apply the same human-in-the-loop confirmation workflow to Miniapp Studio.

Tracker repository:

`/home/chaschel/Documents/go/tracker`

Original repository:

`https://github.com/PithomLabs/tracker`

The desired user experience is straightforward:

1. The coding agent prepares an operation requiring owner authorization.
2. Studio displays a clear explanation of what will happen and what is being authorized.
3. The agent stops and waits.
4. The owner personally types the required confirmation in their terminal.
5. Studio verifies the authorization and allows the trusted broker to perform the exact approved operation.

The owner must remain in control of consequential operations. An agent must never authorize its own actions.

## 1. Investigate Tracker first

Inspect the actual local repository at `/home/chaschel/Documents/go/tracker`. Do not rely on previous descriptions, summaries or the GitHub repository alone.

Identify the original implementation, including:

- Owner authorization package and APIs.
- Terminal interaction and confirmation flow.
- How the owner is identified.
- How the confirmation challenge is generated and verified.
- How authorization is bound to an operation.
- How requests are persisted and consumed.
- Expiration, replay and concurrent-use protection.
- How the coding agent requests authorization and waits for the owner's response.
- Relevant tests, documentation and historical design decisions.

Trace the complete implementation from the requesting operation through human confirmation to authorization consumption.

Determine exactly which parts of Tracker's implementation were omitted, simplified or incorrectly reproduced in Miniapp Studio.

## 2. Investigate the PTY vulnerability

The original P1-4 finding demonstrated that an agent controlling a PTY could read Studio's fingerprint, submit the confirmation automatically and create a valid approval without human involvement.

Determine whether Tracker's original implementation genuinely prevents this.

Treat the agent as capable of:

- Running arbitrary permitted shell commands.
- Creating and controlling pseudo-terminals.
- Reading process output.
- Sending programmatic terminal input.
- Accessing files available to its execution identity.
- Reinvoking CLI operations.
- Attempting approval replay and substitution.

Do not assume `term.IsTerminal`, `/dev/tty`, a confirmation phrase or hidden terminal input independently establishes human authorization.

Identify the actual mechanism that makes the owner's terminal interaction independent of the agent's control.

If Tracker has the same vulnerability, explicitly report it. Do not blindly port an ineffective pattern.

## 3. Desired Miniapp Studio behavior

Adapt the verified Tracker pattern to the existing Studio approval and deployment architecture.

The intended ceremony should:

1. Create a pending, operation-specific authorization request.
2. Display a human-readable summary of the consequential operation.
3. Show the application, target, operation, permissions and exact artifact identity.
4. Require the owner to personally enter the requested confirmation in their terminal.
5. Prevent the requesting coding agent from supplying confirmation through its own automated PTY.
6. Bind the resulting authorization to the exact specification digest, bundle digest, target, operation and effective permissions.
7. Consume authorization atomically and only once.
8. Reject expired, modified, replayed, substituted or concurrently consumed requests.
9. Leave the broker as the exclusive authority for actual Sprite mutations.

Preserve Studio's existing approval fingerprints, digest verification, consumption protocol, deployment receipts and broker architecture wherever sound.

Do not introduce a second independent approval framework.

## 4. Implementation boundaries

Reuse Tracker's implementation or design selectively where it is appropriate.

Do not introduce an unnecessary cross-repository runtime dependency.

Implement the smallest durable Studio adaptation using existing packages and security primitives.

Keep human-facing confirmation text understandable. The owner should understand what they are authorizing, not merely type an opaque token.

The mechanism must support the agent-driven workflow in Prompt46:

- Agent creates miniapp.
- Agent validates and tests it.
- Agent requests consequential authorization when necessary.
- Agent pauses.
- Owner personally confirms in the terminal.
- Studio authorizes the exact approved operation.
- Trusted broker executes only what was approved.

Never let the agent approve itself.

## 5. Adversarial verification

Preserve the original Prompt42 P6 test as a permanent security regression test.

Test:

- Ordinary interactive owner confirmation.
- Automated PTY input.
- Agent-controlled PTY.
- Piped and redirected stdin.
- Replayed confirmation.
- Modified specification or bundle after approval.
- Wrong target or operation.
- Permission changes.
- Concurrent approval attempts.
- Expired requests.
- Missing or compromised owner identity.

The critical acceptance criterion is that an agent must not be able to complete the owner ceremony without actual owner participation.

A successful automated PTY test is a vulnerability, not a passing test.

## 6. P1-4 fallback

If Tracker does not provide a genuinely independent human-authorization mechanism, do not misrepresent its pattern as a solution.

Document precisely what Tracker does, what it does not protect against, and what is needed to close the security gap.

Keep all live mutations fail-closed.

Do not introduce a new authentication product, external service or complex enterprise authentication framework without a demonstrated necessity.

## 7. Execution constraints

Perform the Tracker investigation before modifying Studio's approval code.

For this addendum:

- Read-only inspection of Tracker is permitted.
- No modifications to Tracker.
- No Tracker commits or pushes.
- No live Fly operations.
- No live Connector operations.
- No secret changes.
- No production authorization or deployment.
- No weakening of P1-4 restrictions during development.

Implement the adaptation only after establishing the actual original Tracker behavior and its security properties.

## 8. Evidence

Document findings in:

`docs/prompt46-ownerauth-evidence.md`

Include:

1. Tracker files and implementation examined.
2. Original authorization flow.
3. Differences between Tracker and Studio.
4. PTY threat analysis.
5. Security properties genuinely provided by Tracker.
6. Studio implementation changes.
7. Adversarial tests and results.
8. Remaining limitations.
9. Independent implementation-integrity and live-mutation-readiness verdicts.

## Final instruction

The goal is to restore the intended owner-in-the-loop experience without confusing terminal availability with human authorization.

**The owner prepares the authority. The coding agent requests it. The owner personally confirms it. Studio verifies it. The trusted broker executes it.**

Do not close P1-4 merely because the terminal asks for confirmation. Close it only when the original security problem has genuinely been resolved.

**My recommendation:** Make this a prerequisite investigation within Prompt46, before enabling any live deployment path. The intended interaction should remain simple—*you type the confirmation in your terminal*—while the implementation proves that the agent cannot type it on your behalf.