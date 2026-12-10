// Package runtime is the Miniapp execution runtime: durable
// execution over Postgres (execb), the fx Effect boundary,
// Flow/Task mechanics, and capability components. Miniapp
// framework modules (sdk authoring, t1 mechanics, runtime
// execution) implement the same API contract generation.
//
// Contract generation: APIVersion is the API v3 contract
// generation this module implements. A cross-module test
// asserts sdk, t1, and runtime agree. Per-operation Version
// routes async compatibility WITHIN a generation (execb
// binds per-operation versions; skew parks with
// VersionHoldSnooze) and MUST NOT scope invocation digests
// (Identity Rule 5, pinned by ids golden vectors).
package runtime

// APIVersion is the implemented API contract generation (3 =
// API v3, interface_consolidated_v3.md). Framework modules
// evolve the contract in lockstep; any generation bump is an
// owner-approved breaking change recorded with a compat
// analysis, never a silent edit.
const APIVersion = 3
