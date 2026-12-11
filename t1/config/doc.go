// Package config is typed, env-driven deploy configuration for
// Miniapps (Factor III): schema-versioned specs, validation,
// fail-fast startup, secret-value separation + redaction (never
// a secret manager), provenance records, machine-readable spec,
// immutable snapshots with explicit reload allowlist.
//
// Factor III contract (V0-G2-01; full closure in
// c1-twelvefactor-v1.log items 1–14):
//
//   - Shape: PREFIX_NAME UPPER_SNAKE (+ __ nesting); process env
//     ONLY (LoadEnv/LoadEnvSpec; the app merges nothing — the
//     launcher projects tooling-read files, and the secrets
//     registry fails file-vs-env collisions).
//   - Secrets: Secret fields carry no defaults; their values
//     stay in the snapshot's refs map (Get/typed getters refuse;
//     Ref returns the RAW loaded value for handoff at the
//     broker/grants use boundary — it is NOT an opaque broker
//     reference and must never be logged, serialized, or given
//     to Role 2a; Redacted masks; String/GoString/MarshalJSON
//     render Redacted only; validation errors for Secret fields
//     never echo the supplied value; the provenance digest binds
//     the non-secret rendering only).
//   - Fail-closed: joined load errors gate startup — the app must
//     not mark lifecycle ready until Load succeeds (per-Miniapp
//     conformance); unknown PREFIX_* keys, newer-schema configs,
//     and invariant violations all refuse.
//   - Reload default NONE: Reload accepts only Reloadable-field
//     changes (new snapshot; the old one is the rollback).
//     Version change always restarts.
//   - Rotation is broker-owned: credential rotation re-resolves
//     through broker/grants with pool drain+refresh; fencing
//     keys are K6 state, never rotated credentials, and never
//     flow through config.
//   - One Spec serves all envs (values + secret refs differ);
//     role 2a Specs must not declare Authority fields
//     (Spec.CheckRole; admission binds the manifest role in G4).
//   - Compat: additive minor; removal/rename = major + migration
//     note; rollout ships artifact + config together; rollback
//     restores the paired prior artifact + config (deploy
//     record, G4/G6).
package config
