// Package secrets exposes ONLY the secrets surface of the
// Fly Machines adapter (W7): SecretsSet, SecretsList,
// SecretsDelete. W7 credential code imports this package
// and NEVER the parent adapter — enforced by the policy
// machines-fence gate (default-deny both directions). The
// parent MachinesAPI value is constructed by deploy wiring
// (W10/OD-5 side) and bound here; W7 code receives the
// already-bound API and cannot reach provision/deploy
// methods because they are not in this package.
package secrets

import (
	"context"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// API is the secrets-only surface (exactly three methods;
// the fence + this interface are the enforcement).
type API interface {
	SecretsSet(ctx context.Context, app string, values map[string]string) (machines.SetSecretsResult, error)
	SecretsList(ctx context.Context, app string) ([]machines.SecretRef, error)
	SecretsDelete(ctx context.Context, app, name string) error
}

type bound struct {
	api machines.MachinesAPI
}

func (b bound) SecretsSet(ctx context.Context, app string, values map[string]string) (machines.SetSecretsResult, error) {
	return b.api.SecretsSet(ctx, app, values)
}

func (b bound) SecretsList(ctx context.Context, app string) ([]machines.SecretRef, error) {
	return b.api.SecretsList(ctx, app)
}

func (b bound) SecretsDelete(ctx context.Context, app, name string) error {
	return b.api.SecretsDelete(ctx, app, name)
}

// Bind narrows a full MachinesAPI to the secrets surface.
// Called by deploy wiring; W7 code receives the result.
func Bind(api machines.MachinesAPI) API {
	return bound{api: api}
}
