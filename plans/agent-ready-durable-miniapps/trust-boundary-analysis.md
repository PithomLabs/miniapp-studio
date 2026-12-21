# Trust-Boundary Analysis (PH3-01)

- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Scope:** every crossing where untrusted input becomes trusted identity or authority, what enforces it, what test proves it, and what residual remains.
- **Result:** no structural hole found. One residual is a deliberate deferral (broker), and one is a documented bounded window.

## 1. Crossings

| # | Crossing | Enforcement | Test evidence | Residual |
|---|---|---|---|---|
| 1 | External HTTP caller → executor identity | Miniapp-supplied `IdentityResolver`; empty tenant/principal or resolver error → 401 before any executor use (`runtime/ingress/ingress.go:43–45,86–90`) | `TestIdentityDenials` (nil executor proves denial happens first) | The resolver's own authentication quality belongs to the Miniapp; Studio proves only that it is the sole identity source and that absence denies |
| 2 | Request body/query → identity | Body decodes into the typed input only; identity comes from the resolver | `TestIdentityDenials` sends `tenant`/`principal` in the body and still gets 401 | A Miniapp handler could misuse a body field as a tenant; admission rules and the tenantctx channel constrain it but cannot prove every handler |
| 3 | Context identity installation | `tenantctx.Install` only at trust boundaries; `VerifyInstall` denies ambient/explicit disagreement; `Resolve` denies absence/invalidity (`tenantctx.go:6–16,29–44,48–57`) | `TestInstallVerifyResolve` | `Install` is exported within the runtime module but the package is `internal`, so Miniapp code cannot import it |
| 4 | Core authorization | default-deny `kernel/authz.Check`; grants lifecycle; RLS (`authz.go:52–89`, `grants/grant.go`, `store/migrations/000052…`) | existing kernel/grants/RLS suites | Decide-boundary revocation is check-then-act (documented bounded window) |
| 5 | MCP/agent caller | Principal key classes; agent-worker requires a registered `AgentID`; hashed keyring (`mcp/server.go:93–118`, `mcp/auth.go:36–45,88–96,148`) | existing MCP contract/auth tests | Keyring file custody is the deployment's responsibility |
| 6 | Effect authorization | Per-attempt authorization tx; payload identity bound by digest; identity advisory lock (`runtime/fx/authorize.go`, ADR-0021/0023) | `runtime/fx` PG18 suite | Legacy approvals are grandfathered (documented) |
| 7 | Deploy admission | Effective runtime profile resolved and required for Class A (`deploy/broker.go`) | `TestLiveDeployBindingRequiresClassAProfile`, `TestLiveDeployBindingValidatesProfile` | Deployment default is not configured in-repo (workspace profile is the practical source) |
| 8 | Credential custody | Broker KEK-encrypted tokens; MCP keyring stores hashes; secret files 0600 (`broker/*`, `secrets/*`) | broker/secrets suites | Broker is **not wired into `studio serve`** (R-6 conditional): recorded deferral, no raw credentials to agents |

## 2. What is proven

- Identity has exactly one source at ingress; absence and resolver failure deny before execution.
- A request cannot supply its own identity through the body.
- Ambient and explicit tenant disagreement is refused (confused-deputy rule).
- Core authorization is default-deny and tenant-scoped; effect authorization binds principal and payload.
- Agent callers are classed, and an agent worker without an agent identity is refused.
- Deploy admission enforces the same Class A profile requirement as validation.

## 3. Residuals (tracked, not hidden)

1. The ingress resolver is Miniapp-owned; its authentication strength is outside Studio.
2. Handler misuse of body fields as tenant is constrained, not statically impossible.
3. Decide-boundary revocation remains check-then-act (bounded, documented).
4. Broker integration is deferred pending R-6; until wired, custody is library-level only.
5. No in-repo host enables Class A approval (Gate 2 residual, unchanged).

## 4. Conclusion

PH3-01 adds tests for the previously untested identity boundary (`tenantctx` had no test file) and does not introduce a new mechanism. PH3-02 (read/write separation) can proceed.
