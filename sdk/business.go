package sdk

// Domain authorization seam (GG-25-4): the runtime's own authorization phase,
// after the canonical K3 permission check and any declared strength
// requirement, and before the handler.
//
// The seam is an EXTENSION of authorization evaluation, not a second
// permission system: it can only refuse an invocation the framework already
// authorized. Canonical grants remain the authority. The host binds one
// implementation at composition time (like Auth or Approval): handler code
// cannot reach, replace or skip it, but composition is host-owned.

import (
	"context"
	"errors"
)

// ErrDomainDenied marks a domain-authorization refusal. A host authorizer
// wraps it to deny; any other error is an infrastructure failure (fail closed).
var ErrDomainDenied = errors.New("sdk: business authorization denied")

// DomainRequest is the domain-authorization input for one invocation. Every
// identity field is runtime-derived (never request text); Input is the
// validated typed operation input, and DB is the executor's own transaction
// handle so the domain check runs on the same connection and snapshot.
type DomainRequest struct {
	Tenant    string
	Principal string
	Kind      string
	Strength  string
	Operation string
	Input     any
	DB        Queryer
}

// DomainAuthorizer is implemented by the host (deployment wiring). It runs
// inside the executor, before the approval consume and the handler.
type DomainAuthorizer interface {
	AuthorizeDomain(ctx context.Context, req DomainRequest) error
}

// DomainRefusal is the provenance of a denied domain-authorization decision:
// enough to identify the tenant, principal, assurance, operation, logical
// attempt identity and refusal reason in the canonical receipt.
type DomainRefusal struct {
	Tenant     string
	Principal  string
	Kind       string
	Strength   string
	Operation  string
	LogicalKey string
	Reason     string
}

// RefusalRecorder persists one canonical refusal receipt in its own
// transaction AFTER the denied business transaction has rolled back. The
// executor returns the denial only once this succeeds; a failure is a hold.
type RefusalRecorder interface {
	RecordRefusal(ctx context.Context, refusal DomainRefusal) error
}
