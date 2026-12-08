package main

import (
	"context"

	"github.com/PithomLabs/miniapp-studio/kernel/journal"
)

func handle(ctx context.Context, st journal.Store) {
	_, _ = st.Retry(ctx, journal.Key{}, "no authz, no fence")
}
