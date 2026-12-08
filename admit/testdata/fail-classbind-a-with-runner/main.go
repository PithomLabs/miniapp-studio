package main

import (
	"context"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

// runTick misuses the Class B runner inside a class-A workflow.
func runTick(ctx context.Context, b *minirun.Bundle) {
	_, _, _ = b.Tick(ctx, "t", "ns", "fire-1", "op",
		minirun.TickPolicy{Lease: time.Minute, MaxDuration: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) { return []byte("ok"), nil })
}
