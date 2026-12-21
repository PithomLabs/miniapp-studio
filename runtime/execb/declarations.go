package execb

// Declared provider capabilities, read-only (PH1-03).
//
// The runtime already validates every declaration at bind time
// (ValidateDeclaration, v3 §11.1–11.3); until now the validated values
// were private to the Host. This accessor exposes a COPY for contract
// generation and audit, so the agent-facing contract can be checked
// against what the runtime actually bound without creating a second
// registry.
//
// It is descriptive only. It is never consulted on an execution,
// decision or authorization path, and callers must not use it to gate
// work. BindCapability runs during wire-up before workers start; read
// the accessor after binding is complete.

import sdk "github.com/PithomLabs/miniapp-studio/sdk"

// DeclaredCapabilities returns the validated declarations bound to this
// host, keyed by capability ID, for every operation class (A–D) alike:
// the map is keyed by capability, not by the class of the operation that
// uses it, so no class is filtered out. The returned map is a copy.
func (h *Host) DeclaredCapabilities() map[string]sdk.CapabilityDeclaration {
	out := make(map[string]sdk.CapabilityDeclaration, len(h.declOf))
	for id, decl := range h.declOf {
		out[id] = decl
	}
	return out
}
