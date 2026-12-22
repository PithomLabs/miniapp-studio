package agentchannel

// K6-backed replay: the canonical idempotency store is the one replay
// authority, so a turn token cannot be presented twice even across processes.

import (
	"context"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
)

// KernelReplay is the production ReplayStore over K6. One claim per turn
// token in the tenant's namespace.
type KernelReplay struct {
	Store idempotency.Store
	TTL   time.Duration
}

// Claim implements ReplayStore. held=false means the token was already used.
func (k KernelReplay) Claim(ctx context.Context, tenant, tokenID string) (bool, error) {
	if k.Store == nil {
		return false, fmt.Errorf("agentchannel: replay store required")
	}
	ttl := k.TTL
	if ttl <= 0 {
		// A claim must outlive ANY valid token, not just the default TTL,
		// or a long-lived token could be replayed after its lease expires.
		ttl = MaxTTL + ClockSkew
	}
	held, _, err := k.Store.Claim(ctx, idempotency.Key{
		Tenant: tenant, Namespace: "agentchannel/turn", Key: tokenID,
	}, ttl)
	if err != nil {
		return false, err
	}
	return held, nil
}
