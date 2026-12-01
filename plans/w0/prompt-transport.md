# W0 Record — Frozen-Prompt Transport Decision (Finding H)

Date: 2026-12-01. Status: decision recorded; command design is
ΔW0 scope (this record), implementation + proof in W2.

## Direction finding (verified by code read)

`fetch_artifact` is Sprite-to-Studio egress: Studio sends command
rows and the sprite gateway responds with artifact bytes
(`gateway/server.go:27,418`, `server/sender_fetch.go:61`,
`server/gateway_callback.go:14`). It cannot be reused unchanged
for Studio-to-Sprite prompt delivery. W0 therefore specifies a
new Studio-to-Sprite delivery command (or, if the gateway proves
a pull primitive, a gateway-side authenticated fetch from Studio
— the command design below covers the push form; the pull form
must meet the same properties).

## The transport (frozen properties)

1. The Bridge captures the Box snapshot; Studio writes it to an
   immutable, content-addressed artifact store it controls.
2. The Orchestrator records the bundle manifest + digest, then
   dispatches only the manifest ID/digest plus an authorized
   fetch reference — never prompt bytes in commands, logs, or
   long-lived session memory as the source of truth.
3. The fetch reference is narrowly scoped (one bundle), sender/
   receiver authenticated over the existing signed gateway
   protocol, and expiring (lifetime from W0 measurements; replay
   outside the window fails closed).
4. The Generator retrieves the bundle through that reference and
   verifies the digest before use (I-D4); mismatch refuses with
   typed evidence and the task pauses for reconciliation.
5. Receipts/logs/store carry IDs, digests, versions, redacted
   metadata only — no Box snippet bytes, credentials, raw prompt
   contents, or secret-bearing paths (I-S5 + I-S14).

## Threat notes for the command design

Expiry enforced on receipt, not just issue; scope binds the exact
bundle digest (substitution fails verification); replay window
bounded by expiry + single-use nonce where the transport allows;
bridge/generator authentication reuses gateway signing (no new
credential species); oversized-bundle caps with explicit refusal.
