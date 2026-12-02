// Package intake implements W2 Box and Slack intake on top of the W1
// durable orchestrator spine (plans/w2-implementation-plan-v2.md).
//
// Boundaries (frozen): the Studio-owned scheduler claims due poll
// cursors and dispatches bridge jobs — the Bridge Sprite never
// schedules and never holds credentials; Box access is gateway-only
// and folder-scoped; snapshots are content-addressed with full-
// manifest digests; Slack receiving happens on the control-plane
// endpoint with verify-before-accept and authz-before-action. All
// durable state (cursors, dedup, leases, clarification waits) lives
// in Neon via the orch primitives; Box and Slack are evidence
// surfaces, never workflow authorities.
package intake
