## Addendum — CLI Wizard: Business Capabilities vs. Primitives

Refine the Miniapp Studio CLI wizard to enforce a strict distinction between **business capabilities** and **platform primitives**.

- **Business capabilities** are meaningful, outcome-oriented tasks that users understand, such as reviewing invoices, qualifying leads, reconciling orders or onboarding employees. These are what users request and what generated miniapps provide.
- **Primitives** are reusable technical building blocks used internally to implement those capabilities: triggers, connector operations, data access, transformations, conditions, approvals, scheduling, retries and effect handling.

The wizard must start with plain-English business intent, identify the desired outcome, and propose the smallest appropriate set of composable miniapps.

Never present low-level primitives as business capabilities or require non-technical users to select or configure them. Studio and its coding agent must map capabilities to registered, validated primitives internally.

Preserve UNIX-style composition: each miniapp has one clear responsibility, typed inputs and outputs, explicit permissions and an appropriate execution classification.

Keep the OPS experience entirely business-oriented. Expose MiniappSpec, primitive mappings, execution classes and technical contracts only in DEV/agent mode.

Add tests proving that business capabilities and primitives remain distinct throughout intent interpretation, generation, validation, review and execution.