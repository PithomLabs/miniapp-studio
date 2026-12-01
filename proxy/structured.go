package proxy

// Structured-output capability: DESIGN ONLY (PromptShape follow-up).
// This file defines the provider-neutral seam; no implementation
// ships in this increment. The bounded validator-feedback loop is
// the guarantee — constrained decoding is strictly acceleration,
// and the core pipeline must behave identically when the upstream
// lacks the capability.
//
// Responsibilities (per the architectural decision):
//   - Studio architecture owner: this interface (provider-neutral).
//   - Proxy maintainer: upstream response-format/schema transport,
//     per-model capability negotiation, allowlisting, audit.
//   - Governance owner: strict decoding + semantic validation,
//     which run on every attempt regardless of decoding mode.
//
// Constrained decoding improves SHAPE compliance only. It never
// establishes semantic validity (bindings resolve, identifiers
// unique, secret scan, hash binding) — spec.Validate decides that
// on every attempt, constrained or not.

// StructuredCapability is negotiated per model before use. A model
// either supports schema-constrained JSON output end to end or it
// does not; partial support degrades to the plain path, never to a
// weaker validation regime.
type StructuredCapability interface {
	// Supported reports whether the named wire model currently
	// offers schema-constrained decoding through this proxy.
	Supported(wireModel string) bool

	// Constrain attaches a JSON Schema (generated from the
	// canonical Go contract — never hand-written) to one
	// outbound upstream request, returning the modified
	// payload or an error that fails the turn closed
	// (caller falls back to an unconstrained turn only via
	// the normal correction budget, never silently).
	Constrain(payload []byte, schema []byte) ([]byte, error)
}

// StructuredAudit records a constrained-decoding negotiation outcome.
// Audited alongside entries: capability claimed, schema digest
// presented, upstream acceptance. Values never appear.
type StructuredAudit struct {
	Model        string `json:"model"`
	SchemaDigest string `json:"schema_digest"`
	Accepted     bool   `json:"accepted"`
}
