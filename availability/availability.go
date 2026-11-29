// Package availability resolves per-tenant capability readiness
// (WP-R2): given an exact automation pin, it walks the frozen
// R0 ladder — registered, connected, supported, credentialed,
// attested — and reports the deepest stage actually achieved
// with a typed reason. Registration never implies readiness;
// only the attested state is invocable. Revocation overrides
// everything beneath it. No deprecation source exists yet, so
// the deprecated state is never returned (documented, not
// silently omitted).
package availability

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/automation"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/r0"
)

// ToolRef is one registered capability contract.
type ToolRef struct {
	Name    string
	Version string
}

// Manifest lists registered capability contracts.
type Manifest interface {
	Tools() []ToolRef
}

// Bindings reports handler presence for a capability name.
type Bindings interface {
	Bound(name string) bool
}

// Connections reports org-level provider connections.
type Connections interface {
	HasConnection(ctx context.Context, provider, ref string) (bool, error)
}

// Credentials reports broker enrollment state.
type Credentials interface {
	CredentialState(ctx context.Context, tenant, provider string) (enrolled, revoked bool, err error)
}

// Attestations lists live attestations for a tenant.
type Attestations interface {
	Live(ctx context.Context, tenant string) ([]attest.Attestation, error)
}

// Resolver resolves pin readiness from its five sources. All
// sources must be non-nil: an unconfigured source is a
// fail-closed error, never a silent pass.
type Resolver struct {
	manifest Manifest
	bindings Bindings
	conns    Connections
	creds    Credentials
	attest   Attestations
}

// New refuses nil sources.
func New(manifest Manifest, bindings Bindings, conns Connections, creds Credentials, att Attestations) (*Resolver, error) {
	if manifest == nil || bindings == nil || conns == nil || creds == nil || att == nil {
		return nil, fmt.Errorf("availability: all five sources are required")
	}
	return &Resolver{manifest: manifest, bindings: bindings, conns: conns, creds: creds, attest: att}, nil
}

// Resolve walks the ladder for one exact pin. Tenant scoping is
// enforced by the credential and attestation sources; the
// resolver forwards the tenant verbatim and adds no caching.
func (r *Resolver) Resolve(ctx context.Context, tenant string, pin automation.Pin) (r0.Availability, string, error) {
	if tenant == "" {
		return "", "", fmt.Errorf("availability: tenant is required")
	}
	if pin.Capability == "" || pin.Version == "" || pin.Provider == "" || pin.Ref == "" {
		return "", "", fmt.Errorf("availability: pin needs capability, version, provider, and ref")
	}
	known, atVersion := false, false
	for _, t := range r.manifest.Tools() {
		if t.Name == pin.Capability {
			known = true
			if t.Version == pin.Version {
				atVersion = true
			}
		}
	}
	if !known {
		return r0.AvailabilityUnavailable, "capability unregistered", nil
	}
	if !atVersion {
		return r0.AvailabilityRegistered, fmt.Sprintf("version %s unknown", pin.Version), nil
	}
	ok, err := r.conns.HasConnection(ctx, pin.Provider, pin.Ref)
	if err != nil {
		return "", "", fmt.Errorf("availability: connections: %w", err)
	}
	if !ok {
		return r0.AvailabilityRegistered, fmt.Sprintf("no connection for %s/%s", pin.Provider, pin.Ref), nil
	}
	if !r.bindings.Bound(pin.Capability) {
		return r0.AvailabilityConnected, "handler unbound", nil
	}
	enrolled, revoked, err := r.creds.CredentialState(ctx, tenant, pin.Provider)
	if err != nil {
		return "", "", fmt.Errorf("availability: credentials: %w", err)
	}
	if !enrolled {
		return r0.AvailabilitySupported, "credential not enrolled", nil
	}
	if revoked {
		return r0.AvailabilityRevoked, "credential revoked", nil
	}
	live, err := r.attest.Live(ctx, tenant)
	if err != nil {
		return "", "", fmt.Errorf("availability: attestations: %w", err)
	}
	for _, a := range live {
		if a.Subject == attest.SubjectConnection && a.Provider == pin.Provider && a.Ref == pin.Ref {
			return r0.AvailabilityAttested, "ready", nil
		}
	}
	return r0.AvailabilityCredentialed, "no live attestation", nil
}

// FlyConnections adapts a ConnectorManager to Connections by
// matching provider and connection ID. Connections are
// org-level; tenant scoping happens at the credential and
// attestation stages, never here.
type FlyConnections struct {
	Mgr fly.ConnectorManager
}

// HasConnection reports whether the org holds the connection.
func (f FlyConnections) HasConnection(ctx context.Context, provider, ref string) (bool, error) {
	if f.Mgr == nil {
		return false, fmt.Errorf("availability: connector manager unconfigured")
	}
	conns, err := f.Mgr.ListConnections(ctx, provider)
	if err != nil {
		return false, err
	}
	for _, c := range conns {
		if c.Provider == provider && c.ID == ref {
			return true, nil
		}
	}
	return false, nil
}
