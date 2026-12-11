package t1

// APIVersion is the implemented API contract generation (3 =
// API v3, interface_consolidated_v3.md). Framework modules
// (sdk, t1, runtime) evolve the contract in lockstep; any
// generation bump is an owner-approved breaking change
// recorded with a compat analysis, never a silent edit.
//
// Per-operation versions (bound flows, adoption pins) route
// compatibility WITHIN a generation; see sdk.APIVersion and
// Identity Rule 5.
const APIVersion = 3
