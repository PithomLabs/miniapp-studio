// Package r0 freezes the R0 thin contracts for the RPA platform
// (S1 milestone): artifact vocabulary, lifecycles, and the policy
// rules later work packages must satisfy. It contains semantics
// and validation only — storage schemas, transports, and UIs stay
// evolvable under the drift tests that consume these contracts.
//
// Frozen here: Automation/Run/Step lifecycles, trigger taxonomy,
// webhook ingress lifecycle, bounded control-flow subset,
// agent-step rules, capability availability states, version
// pinning and locks, tenancy and delegation semantics,
// deployment profiles, and the six identity classes.
// Anything not named here is not frozen.
package r0
