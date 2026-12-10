package runtime

import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/t1"
)

// TestContractVersionAgreement pins the G1-10 API versioning
// scheme: the three framework modules (sdk authoring, t1
// mechanics, runtime execution) implement the same API
// contract generation in lockstep. A generation bump is an
// owner-approved breaking change recorded with a compat
// analysis.
//
// Per-operation Version (Spec.Version, bound flows) routes
// compatibility WITHIN a generation and MUST NOT scope
// invocation digests (Identity Rule 5, pinned by the ids
// golden vectors: EffectID bytes are fixed for fixed inputs
// and the derivation takes no version input).
func TestContractVersionAgreement(t *testing.T) {
	if sdk.APIVersion != 3 {
		t.Errorf("sdk.APIVersion = %d, want 3", sdk.APIVersion)
	}
	if t1.APIVersion != 3 {
		t.Errorf("t1.APIVersion = %d, want 3", t1.APIVersion)
	}
	if APIVersion != 3 {
		t.Errorf("runtime.APIVersion = %d, want 3", APIVersion)
	}
	if sdk.APIVersion != t1.APIVersion || t1.APIVersion != APIVersion {
		t.Errorf("generation skew: sdk=%d t1=%d runtime=%d",
			sdk.APIVersion, t1.APIVersion, APIVersion)
	}
}
