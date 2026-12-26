package kerneltest

import (
	"context"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
)

// forwardGeneration forwards the K6 generation guard through test wrappers
// that replace minirun.Stores.Idempotency. Without this, wrapping Memory for
// latency/failure drills would accidentally hide the guard and make the
// decider fail closed.
func forwardGeneration(store idempotency.Store, ctx context.Context, k idempotency.Key, generation int64, fn func() error) error {
	guard, ok := store.(idempotency.GenerationGuard)
	if !ok {
		return fmt.Errorf("kernel test idempotency wrapper: underlying store lacks GenerationGuard")
	}
	return guard.WithGeneration(ctx, k, generation, fn)
}

// forwardSendPermit forwards the per-key send permit through test wrappers.
func forwardSendPermit(store idempotency.Store, ctx context.Context, k idempotency.Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	guard, ok := store.(idempotency.SendPermitGuard)
	if !ok {
		return fmt.Errorf("kernel test idempotency wrapper: underlying store lacks SendPermitGuard")
	}
	return guard.WithSendPermit(ctx, k, generation, lease, fn)
}
