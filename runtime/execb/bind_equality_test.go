package execb

// P13-03 bind-time Decl.Name == Ref().ID equality pin:
// BindCapability refuses mismatched declaration/capability
// identity fail-fast instead of relying on wiring convention.

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	sdkpolicy "github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type bindEqReq struct{ Msg string }
type bindEqResp struct{ Msg string }

type bindEqCap struct{ id string }

func (c bindEqCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c bindEqCap) Call(_ any, _ sdk.Connection, _ bindEqReq, _ sdk.EffectID) (bindEqResp, error) {
	return bindEqResp{}, nil
}
func (c bindEqCap) Reconcile(_ any, _ sdk.Connection, _ bindEqReq, _ sdk.EffectID) (bindEqResp, sdk.Outcome, error) {
	return bindEqResp{}, sdk.OutcomeUnknown, nil
}
func (c bindEqCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

func TestBindCapabilityDeclIdentityEquality(t *testing.T) {
	h, err := NewHost(&fx.Driver{}, &pgxpool.Pool{}, idempotency.NewMemory(), sdkpolicy.Default())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, "http://127.0.0.1:1", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	decl := sdk.CapabilityDeclaration{
		Name: "test.charge", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID, Scope: "charge",
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}
	// Mismatch refused fail-fast.
	mismatch := bindEqCap{id: "test.other"}
	if err := BindCapability(h, mismatch, decl, conn); err == nil ||
		!strings.Contains(err.Error(), "must equal") {
		t.Fatalf("mismatched Decl.Name accepted: err = %v", err)
	}
	// Equal identity binds.
	match := bindEqCap{id: "test.charge"}
	if err := BindCapability(h, match, decl, conn); err != nil {
		t.Fatalf("matching identity refused: %v", err)
	}
}
