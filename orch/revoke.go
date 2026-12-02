package orch

import (
	"context"
	"fmt"
)

// CredentialRevocationSource reports credential enrollment state. It is
// structurally satisfied by the broker store; the interface keeps orch
// decoupled and the check unit-testable without a database.
type CredentialRevocationSource interface {
	CredentialState(ctx context.Context, tenant, provider string) (enrolled, revoked bool, err error)
}

// CheckCredential refuses when the (tenant, provider) credential is revoked
// or was never enrolled. Source errors propagate: an unreadable revocation
// state never authorizes.
func CheckCredential(ctx context.Context, src CredentialRevocationSource, tenant, provider string) error {
	if err := checkTenantID(tenant); err != nil {
		return err
	}
	enrolled, revoked, err := src.CredentialState(ctx, tenant, provider)
	if err != nil {
		return err
	}
	if !enrolled {
		return fmt.Errorf("%w: %s/%s", ErrNoGrant, tenant, provider)
	}
	if revoked {
		return fmt.Errorf("%w: %s/%s", ErrRevoked, tenant, provider)
	}
	return nil
}
