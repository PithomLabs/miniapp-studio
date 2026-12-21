package execb

// Companion fixture for the F01 consistency harness: a declaration written
// through a DOT import. The loader resolves it by type identity, not by
// import qualifier text.

import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	. "github.com/PithomLabs/miniapp-studio/sdk"
)

func bindDot(t *testing.T, h *Host, conn *fx.Conn) {
	t.Helper()
	if err := BindCapability(h, &httpCap{id: "cap.dot"}, CapabilityDeclaration{
		Name: "cap.dot", Kind: CapabilityMutatingEffect,
		Idempotency: ProviderIdempotency{Mode: NoProviderIdempotency,
			Retention: IdempotencyRetention{Kind: RetentionNotApplicable}},
	}, conn); err != nil {
		t.Fatal(err)
	}
}
