package main

import (
	"context"

	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

func handle(ctx context.Context, st receipts.Store) {
	_ = st.Append(ctx, receipts.Key{}, receipts.Receipt{})
}
