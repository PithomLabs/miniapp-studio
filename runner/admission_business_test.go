package runner

import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// TestAdmitCarriesAxes proves the admission pipeline enforces and
// preserves the S2 extensions: the golden spec's explicit axes and
// restrictive defaults survive Admit, and the business section does too.
// Enforcement itself lives in spec.Validate, which Admit invokes.
func TestAdmitCarriesAxes(t *testing.T) {
	got, err := Admit(loadValidSpec(t), "acme-workspace")
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	parsed, err := got.Spec()
	if err != nil {
		t.Fatal(err)
	}
	ax0 := parsed.Capabilities.Operations[0].EffectiveAxes()
	if ax0.TrustMode != spec.TrustAutonomous || ax0.EffectRisk != spec.RiskRead {
		t.Fatalf("op0 axes = %+v", ax0)
	}
	ax1 := parsed.Capabilities.Operations[1].EffectiveAxes()
	want := spec.Axes{ExecutionClass: spec.ClassA, EffectRisk: spec.RiskRead, TrustMode: spec.TrustConfirm, Placement: spec.PlaceLocal}
	if ax1 != want {
		t.Fatalf("op1 default axes = %+v, want %+v", ax1, want)
	}
	if len(parsed.Business.Capabilities) != 2 {
		t.Fatalf("business capabilities = %d, want 2", len(parsed.Business.Capabilities))
	}
	if err := got.Revalidate(); err != nil {
		t.Fatalf("Revalidate: %v", err)
	}
}
