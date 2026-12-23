package sdk

// Domain authorization seam (GG-25-4): the runtime's own authorization phase,
// after the canonical K3 permission check and any declared strength
// requirement, and before the handler.
//
// The seam is an EXTENSION of authorization evaluation, not a second
// permission system: it can only refuse an invocation the framework already
// authorized. Canonical grants remain the authority; the host binds one
// implementation at composition time and Miniapp code cannot replace it,
// skip it, or turn a refusal into an approval.

import (
	"context"
	"errors"
)

// ErrBusinessDenied marks a domain-authorization refusal. A host authorizer
// wraps it to deny; any other error is an infrastructure failure (fail closed).
var ErrBusinessDenied = errors.New("sdk: business authorization denied")

// BusinessRequest is the domain-authorization input for one invocation. Every
// identity field is runtime-derived (never request text); Input is the
// validated typed operation input, and DB is the executor's own transaction
// handle so the domain check runs on the same connection and snapshot.
type BusinessRequest struct {
	Tenant    string
	Principal string
	Kind      string
	Strength  string
	Operation string
	Input     any
	DB        Queryer
}

// BusinessAuthorizer is implemented by the host (deployment wiring). It runs
// inside the executor, before the approval consume and the handler.
type BusinessAuthorizer interface {
	AuthorizeBusiness(ctx context.Context, req BusinessRequest) error
}
