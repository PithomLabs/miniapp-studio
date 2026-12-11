package admit

// G3-01 EX registry consumption: admission refuses to proceed on a
// structurally invalid canonical policy registry. Schema/completeness
// validation runs here (root=""); filesystem resolution of bindings
// and negative tests is CI's job in task policy:check against the
// repo tree (see policy/exregistry.go ValidateEXRegistry).

import (
	"fmt"
	"sync"

	stpolicy "github.com/PithomLabs/miniapp-studio/policy"
)

var loadEXRegistryOnce = sync.OnceValues(stpolicy.LoadEXRegistry)

// checkEXRegistry validates the embedded canonical EX registry and
// returns one finding per violation (fail-closed: any finding blocks
// admission). A load failure surfaces as a blocking finding too.
func checkEXRegistry() []Finding {
	reg, err := loadEXRegistryOnce()
	if err != nil {
		return []Finding{{File: "<ex-registry>", Rule: "policy/ex-registry",
			Message: fmt.Sprintf("canonical EX registry failed to load: %v", err),
			Fix:     "restore policy/exregistry.json; admission cannot proceed without the policy source of truth"}}
	}
	var out []Finding
	for _, msg := range stpolicy.ValidateEXRegistry(reg, "") {
		out = append(out, Finding{File: "<ex-registry>", Rule: "policy/ex-registry",
			Message: msg,
			Fix:     "fix policy/exregistry.json (see plans/prompt82/g3-01-exregistry-design.md)"})
	}
	return out
}
