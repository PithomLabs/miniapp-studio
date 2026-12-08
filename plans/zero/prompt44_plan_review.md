APPROVED — NO STRUCTURAL BLOCKERS

**I approve&#x20;**`plans/prompt44_plan.md`**&#x20;for implementation.**

This is the right next MVP milestone. The plan addresses the one genuine interpreter gap without redesigning Studio, and the other components reuse existing architecture.&#x20;

prompt44_plan.md



### **Three implementation guardrails**

These are acceptance conditions, not reasons to delay approval.

**1. D1 — Safe run-input interpolation**

Do not perform unrestricted string substitution into API paths.

Validate `repo` as exactly an owner/repository pair and `run_id` as a positive numeric identifier. Encode path segments correctly, then run the resulting path through the existing normalization and allowlist checks. Reject malformed and unresolved placeholders.

**2. D2 — Respect Fly Connector identity**

Fly's documentation describes Connectors as authenticating requests through each Sprite's platform-issued identity, with default-deny access and endpoint restrictions. Do not assume a generic Studio server or Fly management token can impersonate a Sprite.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



Verify the server-side authentication posture first. Use the existing authorized-Sprite execution route as the fallback, without exposing provider credentials.

**3. GitHub log downloads**

GitHub's workflow log endpoint returns a temporary download redirect (HTTP 302), not simply a JSON response.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.github.com\&sz=32)

GitHub Docs+1



Handle redirects safely: validate destination URLs, avoid forwarding GitHub authorization headers to redirected hosts, and bound both download size and archive extraction.

### **Execution discipline**

- One business capability: `investigate-failed-run`.
- Read-only permissions exclusively.
- Facts and hypotheses separately represented.
- Fixture-backed implementation first; no live calls during development.
- Preserve P1-4's live-mutation prohibition.
- Demonstrate the complete CLI lifecycle.
- Produce `docs/prompt44-mvp-evidence.md`.

prompt44_plan.md

### **Final direction**

**GO. Execute Prompt44 as planned.**

Do not reopen the Studio architecture, introduce another connector framework, or expand into multiple business workflows.

The objective is simple: deliver the first useful Miniapp Studio capability—an investigator that can explain an actual GitHub Actions failure using trustworthy evidence.

**Build something a business user can use, not another milestone that merely proves the infrastructure works.**