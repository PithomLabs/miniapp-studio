package execb

// PH3-03: the response type is the projection. Open nodes are rejected at
// bind, before any call can return data.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

type openCap struct{}

func (openCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "open.cap"} }
func (openCap) Call(_ any, _ sdk.Connection, _ followupIn, _ sdk.EffectID) (any, error) {
	return nil, nil
}
func (openCap) Reconcile(_ any, _ sdk.Connection, _ followupIn, _ sdk.EffectID) (any, sdk.Outcome, error) {
	return nil, sdk.OutcomeUnknown, nil
}
func (openCap) Classify(error) sdk.Outcome { return sdk.OutcomeUnknown }

func TestBindRejectsOpenResponseProjection(t *testing.T) {
	w := newB1World(t)
	conn, err := fx.NewConn(http.DefaultClient, w.srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	err = BindCapability(w.host, openCap{}, sdk.CapabilityDeclaration{Name: "open.cap",
		Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}}, conn)
	if err == nil || !strings.Contains(err.Error(), "closed projection") {
		t.Fatalf("open response accepted: %v", err)
	}
}
