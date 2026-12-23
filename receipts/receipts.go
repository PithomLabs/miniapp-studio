// Package receipts records F0 lifecycle facts into the framework
// audit ledger (miniapp/audit): the event half of P11. Studio
// operates the ledger; the framework owns its schema. Receipts
// record what HAPPENED (state changes and revocations); uniform
// refusals and validation failures are deliberately NOT emitted —
// failed probes are indistinguishable by design, and emitting them
// would create an oracle-by-volume plus replay flood.
//
// Every action declares its allowed detail keys; emission fails
// closed on any unexpected key, so a future secret-bearing field
// cannot slip into audit rows. Details carry identities only,
// never token bytes (pinned by canary test).
package receipts

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/secretspan"
	"github.com/PithomLabs/miniapp/audit"
)

// Action vocabulary. Tool is the F0 subsystem; Action names the
// lifecycle fact; Outcome is "ok" or the typed failure.
const (
	ToolBroker      = "broker"
	ToolInvite      = "invite"
	ToolCapability  = "capability"
	ToolOperator    = "operator"
	ToolWorkload    = "workload"
	ToolGrants      = "grants"
	MiniappStudio   = "studio"
	AuthorityOwner  = "owner-terminal"
	AuthoritySystem = "system"
	// AuthorityAsserted marks caller-supplied actor identity that
	// has NOT been authenticated (K2-M2). It remains the honest kind
	// for dev/operator paths and for any host without a trusted
	// verifier.
	AuthorityAsserted = "asserted"
	// AuthorityAuthenticated marks actor identity that a trusted
	// verifier bound at ingress actually attested (grants binds one
	// via SetActorVerifier). It may be claimed ONLY for an actor the
	// verifier accepted for the receipt's tenant; a caller-supplied
	// string is never authenticated by being labelled so.
	AuthorityAuthenticated = "authenticated"
)

// detailKeys allowlists detail fields per action. Anything else is
// a programming error and fails emission (fail closed).
var detailKeys = map[string][]string{
	"credential.enrolled":     {"provider"},
	"credential.revoked":      {"provider"},
	"credential.auto-revoked": {"provider"},
	"credential.rotated":      {"provider", "kek_id"},
	"lease.minted":            {"provider", "capability", "lease", "single_use"},
	"lease.consumed":          {"provider", "capability", "lease"},
	// G2-05b failure receipts (broker emitFailure): class-only
	// details, never credential material.
	"lease.mint":          {"provider", "capability", "error_class"},
	"lease.consume":       {"capability", "lease", "error_class"},
	"invitation.created":  {"binding", "invite", "invited_by"},
	"invitation.accepted": {"binding", "invite"},
	"invitation.revoked":  {"binding", "invite"},
	"invitation.resent":   {"binding", "invite", "replaces"},
	"snapshot.published":  {"tools", "connections"},
	"operator.offboarded": {"binding"},
	"workload.issued":     {"binding", "identity"},
	"workload.revoked":    {"identity"},
	"grant.requested":     {"grant"},
	"grant.activated":     {"grant"},
	"grant.revoked":       {"grant"},
	"grant.settled":       {"grant"},
	"grant.evaluated":     {"grant", "outcome"},
	// Domain-authorization refusal, persisted after the denied business
	// transaction rolled back. Reason is a bounded, redacted class; principal
	// and attempt identify who was refused and under which logical attempt.
	// (Contrast: uniform probe refusals are still deliberately not emitted.)
	"grant.refused": {"operation", "reason", "principal", "attempt"},
}

// Receipt is one attributable F0 lifecycle fact.
type Receipt struct {
	Tenant        string
	Tool          string
	Action        string
	Outcome       string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	Details       map[string]string
	// Object names the audited object (resource identity) recorded in
	// the receipts chain. Empty falls back to Tool/Agent; it never
	// changes the audit ledger row.
	Object string
}

// Emitter writes receipts through the framework audit service and appends
// one link to the receipts hash chain in the same transaction.
type Emitter struct {
	svc  *audit.Service
	pool *pgxpool.Pool
}

// New wires an emitter to a pool. Logging is disabled (durable
// writes always happen); callers own terminal output.
func New(pool *pgxpool.Pool) *Emitter {
	return &Emitter{svc: audit.New(pool, nil), pool: pool}
}

// EmitTx records one receipt inside the caller's transaction, so
// the receipt commits or rolls back with the state it describes
// (P11: no silent loss). The receipts-chain link is appended in the
// SAME transaction; a chain failure fails the enclosing operation.
// The transaction must carry the tenant context (pgutil.InTenantTx):
// chain RLS fails closed without it. Callers must only emit facts
// whose persistence is mandatory.
func (e *Emitter) EmitTx(ctx context.Context, tx pgx.Tx, r Receipt) error {
	raw, err := validatedDetails(r)
	if err != nil {
		return err
	}
	if err := e.svc.InsertTx(ctx, tx, toEvent(r, raw)); err != nil {
		return err
	}
	return appendChainTx(ctx, tx, r, raw)
}

// Emit records one receipt in its own tenant transaction (verb-level
// post-commit ceremonies only, e.g. offboarding — service methods
// must prefer EmitTx). The audit row and the chain link commit
// together. Loud failure: callers surface the error.
func (e *Emitter) Emit(ctx context.Context, r Receipt) error {
	raw, err := validatedDetails(r)
	if err != nil {
		return err
	}
	if e.pool == nil {
		return fmt.Errorf("receipts: emitter has no pool")
	}
	return pgutil.InTenantTx(ctx, e.pool, r.Tenant, func(tx pgx.Tx) error {
		if err := e.svc.InsertTx(ctx, tx, toEvent(r, raw)); err != nil {
			return err
		}
		return appendChainTx(ctx, tx, r, raw)
	})
}

// validatedDetails enforces the action vocabulary and its detail
// allowlist, returning the encoded details.
func validatedDetails(r Receipt) (json.RawMessage, error) {
	allowed, ok := detailKeys[r.Action]
	if !ok {
		return nil, fmt.Errorf("receipts: unknown action %q", r.Action)
	}
	allow := map[string]bool{}
	for _, k := range allowed {
		allow[k] = true
	}
	var unknown []string
	for _, k := range sortedDetailKeys(r.Details) {
		if !allow[k] {
			unknown = append(unknown, k)
			continue
		}
		// Allowlisted KEY is not enough: a credential-shaped VALUE is
		// refused, never silently redacted into the receipt.
		if secretspan.MatchSecretSpan(r.Details[k]) {
			return nil, fmt.Errorf("receipts: action %q detail %q carries a credential-shaped value", r.Action, k)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("receipts: action %q forbids detail keys %v", r.Action, unknown)
	}
	raw, err := json.Marshal(r.Details)
	if err != nil {
		return nil, fmt.Errorf("receipts: encode details: %w", err)
	}
	return raw, nil
}

// sortedDetailKeys keeps validation errors deterministic.
func sortedDetailKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func toEvent(r Receipt, raw json.RawMessage) audit.Event {
	return audit.Event{
		TenantID:      r.Tenant,
		AgentID:       r.Agent,
		AuthorityKind: r.AuthorityKind,
		AuthorityID:   r.AuthorityID,
		MiniappID:     MiniappStudio,
		Tool:          r.Tool,
		Action:        r.Action,
		Outcome:       r.Outcome,
		Details:       raw,
	}
}
