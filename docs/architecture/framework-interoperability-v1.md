# Framework Interoperability v1 (PH5-01)

Status: re-anchored 2026-12-21. The v1 MCP server was retired with the control
plane (`9755163`); interoperability is now the **contract artifact plus API
v3**, not MCP tool generation.

## Surfaces

| Surface | Where | What an external agent gets |
|---|---|---|
| Authoring boundary | `sdk/` | API v3 Query/Command/Job/Batch/Flow types, capability declarations, policy profile |
| Machine-readable contract | `studio contract emit --format json` | Canonical capability document: Miniapp operations, provider capabilities, skills (default `--skills skills/catalog`), validators. The digest prints on stderr and is written as a `.sha256` sidecar with `--out`; it is not a field inside the JSON |
| Contract verification | `studio contract verify <file> [--digest D] [--against DIR]` | Digest and freshness checks; a stale or tampered artifact is refused |
| Contract check | `studio contract check <dir> [--manifest ...]` | Declared vs derived comparison |
| Connection metadata | `connector/` descriptors | What a capability needs, never a credential |
| Execution | `runtime/` (`execa`, `execb`, `ingress`) | The operation runs under the resolved tenant/principal and is authorized |
| Explanation | `runtime/operator` (`report`, `verify-receipts`) | Sanitized operation evidence and receipt integrity |

## Consumer workflow

1. Emit the contract and record its digest:
   `go run ./cmd/studio contract emit --format json --out capabilities.json`
   `--skills skills/catalog` adds the installed skill metadata (name,
   version, API v3 flag, classes, capabilities, validators, placement, trust)
   loaded from the actual catalog by `policy.NewSkillCatalog`.
2. Verify before trusting it:
   `go run ./cmd/studio contract verify capabilities.json`.
3. Read capability metadata (class, effect, approval, idempotency, revision,
   readback, budget) and choose an operation.
4. Invoke the operation through the framework's ingress with a scoped
   credential. **The contract grants nothing**: `grants`/`broker` authorize,
   `fx` executes, and a perfect contract does not bypass a denial.
5. Inspect the outcome with `studio-op report` and `verify-receipts`.

## What the contract is not

- It is not an authorization token, a credential, or a capability grant.
- It carries no tenant or principal identity.
- It is not required by the runtime: a client without it can still be
  authorized, and a client with it can still be denied.

## Verification

- `cmd/studio` contract tests (determinism, digest, tamper, freshness).
- `admit` agent-contract tests (descriptive-only validation).
- `runtime/fx` and `runtime/execb` authorization tests prove denial still
  applies independently of any contract.
