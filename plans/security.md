**Direct answer: No — not for production, and it violates the architecture. It can work for a Hacksgiving demo with specific precautions, but it is not safe as the permanent home for Miniapp Studio.**

The question conflates two things that the Miniapp Studio architecture deliberately separates: the **control plane** (Studio, which holds the authoritative record of all tenant data, approvals, credentials, and deployment state) and the **execution plane** (Sprites, which run untrusted agent code and agent-generated applications). Putting Studio on a Sprite collapses that boundary, and the security consequences are severe.

---

## Why it is not safe

### 1. Sprite URLs have no authentication by default

Fly's own documentation is explicit: *"Public means no authentication: anyone with the URL reaches whatever the HTTP service serves. Don't make a URL public if it exposes secrets, tokens, or internal endpoints, and put your own auth in front of anything real."* The Sprites service skill reinforces this: *"Never expose secrets, environment dumps, arbitrary files, unfiltered logs, or debug/admin endpoints"* and *"Confirm before creating a new public surface."*

If you make the Studio UI accessible to users outside your Fly organization, you must either:
- Make the Sprite URL public (no auth — anyone with the URL reaches Studio), **or**
- Keep it private (org members only — external users cannot access it without a Fly bearer token, which is impractical for a browser-based multi-tenant SaaS UI).

Neither is acceptable for Studio, which holds every tenant's conversations, approval decisions, artifact digests, and deployment records.

### 2. Studio is the control plane; Sprites are the execution plane

The architecture (from `writeup2.md` and `roadmap4.md`) is unambiguous:

| Component | Runs on | Trust level | Holds |
|---|---|---|---|
| **Miniapp Studio** | Fly Machines | Trusted production | Authoritative tenant data, approvals, credentials, deployment records |
| **Builder Sprite** | Fly Sprites | Untrusted | Agent code, checkouts, temporary artifacts |
| **Runtime Sprite** | Fly Sprites | Untrusted | Deployed applications |

The whole point of the split is that **Sprites are assumed compromised**. A malicious repository, a prompt-injected document, or a buggy agent can compromise a Sprite. If Studio lives on the same Sprite, that compromise becomes a compromise of the entire platform — every tenant, every approval, every deployment record.

### 3. Sprites are not designed for multi-tenant web serving

Sprites provide Firecracker isolation and a public HTTPS URL, but they are not a multi-tenant web server environment. They lack:
- Session management and CSRF protection for browser-based UIs
- Rate limiting and DDoS protection at the application layer
- WAF or request filtering
- Tenant-aware request routing (Sprites are per-organization, not per-tenant)
- The operational controls (logging, monitoring, alerting) that a control plane requires

The Sprites documentation itself frames the URL as suitable for *"demos, webhooks, or non-sensitive work"* — not for hosting the platform's authoritative record.

### 4. The trust boundary is inverted

In a correct architecture, the control plane **pulls** from the execution plane. Studio dispatches tasks to Sprites; Sprites report evidence back to Studio. The control plane never trusts the execution plane to host it.

Putting Studio on a Sprite inverts this: the execution plane now hosts the control plane, and the control plane's credentials (Fly API tokens, Neon connection strings, tenant encryption keys) become reachable from the same environment that runs untrusted agent code. This is the exact failure mode the architecture was designed to prevent.

---

## When it *can* work (and how to mitigate)

For the **Hacksgiving demo**, where the judges need to see Studio running and the data is synthetic or limited to one design partner, a Sprite-hosted Studio is pragmatic. If you do it:

1. **Keep the Sprite URL private** (org members only). Do not make it public.
2. **Put your own authentication in front** — a simple bearer token gate, or a magic-link flow — so that even org members cannot access it without a second check.
3. **Use synthetic or throwaway data** — no real tenant credentials, no real approval records, no production Neon connection strings.
4. **Explicitly label it as a demo surface** — in the UI, in the README, in the pitch: *"This is a demo instance of Studio. Production Studio runs on Fly Machines."*
5. **Rotate all credentials after the demo** — the Sprite will have held Fly API tokens and Neon credentials for the demo; rotate them and destroy the Sprite when the demo is over.

The judges will not penalize you for running Studio on a Sprite for the demo. They will penalize you if you claim it is the production architecture.

---

## The correct production architecture

Studio belongs on a **Fly Machine**, not a Sprite:

```
┌──────────────────────────────────────────────────────┐
│  Fly Machine — Miniapp Studio (Control Plane)       │
│  • Multi-tenant web UI (authenticated, CSRF, WAF)   │
│  • Tenant-scoped conversations, approvals, artifacts │
│  • Credential broker (Fly API, Neon, provider keys)  │
│  • Deployment orchestration                          │
└───────────────────────┬──────────────────────────────┘
                        │  governed dispatch
                        ▼
┌──────────────────────────────────────────────────────┐
│  Fly Sprites — Builder & Runtime (Execution Plane)  │
│  • Agent code, checkouts, temporary artifacts        │
│  • Deployed miniapp applications                     │
│  • NO Studio, NO credentials, NO approval records   │
└──────────────────────────────────────────────────────┘
```

The Fly Machine has:
- A stable, authenticated web surface (Fly's edge TLS + your auth).
- A private network connection to Neon.
- No agent code, no untrusted repositories, no prompt-injected documents.
- The credentials it needs, scoped to the control plane only.

The Sprites have:
- Firecracker isolation.
- No control-plane credentials.
- No approval records.
- No tenant data beyond what the specific task needs.

**This is the architecture the roadmap already specifies.** The question of whether to expose Studio on a Sprite is answered by the architecture: you don't, because the architecture says Studio runs on a Machine.

---

## The bottom line

**Safe for Hacksgiving demo (with private URL, own auth, synthetic data, explicit labeling) — yes. Safe as the production architecture — no.** The control-plane/execution-plane separation is not a design preference; it is the reason the platform can claim tenant isolation, approval durability, and credential safety. Putting Studio on a Sprite would undermine all three.

If the demo requires Studio to be reachable by external judges, use a Fly Machine with a public URL and your own authentication. If the demo budget only allows a Sprite, keep it private and scope the demo to what a private URL can support. Either way, do not present the Sprite-hosted Studio as the production architecture — the judges will see through it, and the architecture you have built deserves better than that.