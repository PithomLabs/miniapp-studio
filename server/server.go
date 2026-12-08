package server

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp/approvals"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/PithomLabs/miniapp/auth"
	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/effects"
	"github.com/PithomLabs/miniapp/executor/classa"
	executor "github.com/PithomLabs/miniapp/executor/dbos"
	"github.com/PithomLabs/miniapp/registry"
	"github.com/PithomLabs/miniapp/runtime"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/gateway"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/tools"
)

// appPoolMaxConns budgets the shared application pool. Framework
// operations and tools share this pool; the total must stay under the
// platform connection ceiling (MPG Developer: 20 across all processes).
const appPoolMaxConns = 8

// Server is the wired Studio control plane.
type Server struct {
	cfg         Config
	pool        *pgxpool.Pool
	svc         *runtime.Service
	tenants     map[string]Operator
	sprites     fly.SpriteManager
	conns       fly.ConnectorManager
	fetchKey    []byte
	slackSecret []byte
	// lifecycle is the one production Sprite lifecycle controller (G13),
	// constructed at startup when a Sprites token is configured. Nil
	// without one: sprite operations then refuse instead of running
	// uncontrolled.
	lifecycle *fly.Lifecycle
	logger    *slog.Logger
	mux       *http.ServeMux
	gwKeys    gateway.KeyProvider
	// Ceremony state for v2.2 human approvals (O1). challenges
	// is nil on directly-constructed test servers: ceremony
	// routes fail closed (unproven) without it.
	challenges   *approve.Challenges
	ceremonyBase string
	// validateBackend executes untrusted Miniapp code outside
	// the trust zone (local Docker default; Sprites behind
	// the V2P3-07 grant). Nil refuses full-set runs.
	validateBackend RunBackend
	// closeMu guards exactly-once shutdown with a retained error.
	closeMu  sync.Mutex
	closed   bool
	closeErr error
	// sender is the Studio-to-Gateway dispatch loop. Nil unless
	// StartSender ran; Close stops it before the pool it uses.
	sender   *Sender
	executor interface {
		Shutdown(time.Duration) error
	}
}

// Options injects seams for tests. Production passes zero Options and gets
// file-backed configuration with honest unconfigured states.
type Options struct {
	Sprites    fly.SpriteManager
	Connectors fly.ConnectorManager
	Logger     *slog.Logger
	// GatewayKeys authenticates gateway callbacks. Nil means unconfigured:
	// the callback route answers 503. Phase A tests inject the static
	// test provider; production keys arrive with Phase B provisioning.
	GatewayKeys gateway.KeyProvider
	// GatewayBinary feeds build.provision with gateway server bytes.
	// Tests inject fixture bytes; the operator CLI reads a file. Serve
	// leaves this empty until binary-path config lands (runbook item).
	GatewayBinary []byte
	// GatewayOrgSecret feeds build.provision with the org HMAC secret.
	// Serve takes it from configuration; tests inject fixtures.
	GatewayOrgSecret []byte
	// Lifecycle injects a controller for tests. Production leaves this
	// nil and gets exactly one production controller (see New).
	Lifecycle *fly.Lifecycle
	// IntakeFetchKey signs/verifies W2 bundle fetch refs. Nil means
	// unconfigured: the fetch route answers 503. Tests inject the
	// fixture key; production takes it from IntakeFetchSecret.
	IntakeFetchKey []byte
}

// New wires the server: pools, policy, registry with miniapps, executors,
// and services. It fails closed on any misconfiguration and leaves no
// half-built resources behind.
//
// Caller-must-validate (TB7/R11): New trusts cfg.DatabaseURL as given.
// Production callers run checkServerDSNs (cmd/studio) before New; direct
// embeds own their endpoint validation. See the policy endpoint lint
// allowlist entry for server/server.go.
func New(ctx context.Context, cfg Config, opts Options) (*Server, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("server: parse database URL: %w", err)
	}
	poolCfg.MaxConns = appPoolMaxConns
	poolCfg.ConnConfig.ConnectTimeout = 30 * time.Second
	poolCfg.HealthCheckPeriod = time.Minute
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.AfterRelease = store.TenantResetHook()
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("server: database pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("server: database unreachable: %w", err)
	}
	// F12: refuse to serve against a database that is behind this binary.
	if err := checkSchemaVersion(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	policy, err := loadFrameworkPolicy(cfg.FrameworkKeys, cfg.FrameworkGrants)
	if err != nil {
		pool.Close()
		return nil, err
	}
	reg := registry.New()
	if err := runner.Register(reg, runner.Deps{
		Connections: unconfiguredBackend{},
		Reader:      unconfiguredBackend{},
	}); err != nil {
		pool.Close()
		return nil, fmt.Errorf("server: register runner: %w", err)
	}
	orgSecret := opts.GatewayOrgSecret
	if orgSecret == nil && cfg.GatewayOrgSecret != "" {
		orgSecret = []byte(cfg.GatewayOrgSecret)
	}
	if err := tools.Register(reg, tools.Deps{
		Sprites: opts.Sprites, Connectors: opts.Connectors,
		GatewayBinary: opts.GatewayBinary, GatewayOrgSecret: orgSecret,
	}); err != nil {
		pool.Close()
		return nil, fmt.Errorf("server: register studio tools: %w", err)
	}
	ex, err := executor.New(executor.Config{Pool: pool, Registry: reg, Logger: logger})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("server: dbos executor: %w", err)
	}
	approver := approvals.New(pool)
	auditor := audit.New(pool, logger)
	eff := effects.New(effects.Config{Pool: pool,
		Channels:  map[string]effects.Channel{},
		Canceller: runtime.EffectCanceller(pool),
		Policy:    effects.StrictPolicy{Pool: pool, Registry: reg, Grants: policy},
		Registry:  reg, Grants: policy, Approver: approver, Auditor: auditor,
	})
	svc, err := runtime.New(runtime.Config{
		Registry: reg, Policy: policy, Pool: pool,
		Sync: classa.New(pool, reg), Async: ex,
		Approver: approver, Auditor: auditor, Effects: eff,
	})
	if err != nil {
		_ = ex.Shutdown(10 * time.Second)
		pool.Close()
		return nil, fmt.Errorf("server: runtime: %w", err)
	}
	gwKeys := opts.GatewayKeys
	if gwKeys == nil && len(orgSecret) > 0 {
		gwKeys = gateway.KDFProvider{Secret: orgSecret}
	}
	if gwKeys == nil {
		logger.Warn("server: gateway callbacks unconfigured (no org secret)")
	}
	fetchKey := opts.IntakeFetchKey
	if fetchKey == nil && cfg.IntakeFetchSecret != "" {
		if raw, err := hex.DecodeString(cfg.IntakeFetchSecret); err == nil {
			fetchKey = raw
		} else {
			logger.Warn("server: intake fetch secret malformed; fetch refused")
		}
	}
	if fetchKey == nil {
		logger.Warn("server: intake fetch unconfigured (no fetch key)")
	}
	var slackSecret []byte
	if cfg.SlackSigningSecret != "" {
		slackSecret = []byte(cfg.SlackSigningSecret)
	}
	if slackSecret == nil {
		logger.Warn("server: slack events unconfigured (no signing secret)")
	}
	s := &Server{
		cfg: cfg, pool: pool, svc: svc, validateBackend: NewDockerSandbox(),
		tenants: map[string]Operator{}, logger: logger,
		sprites: opts.Sprites, conns: opts.Connectors, executor: ex,
		gwKeys: gwKeys, lifecycle: opts.Lifecycle, fetchKey: fetchKey,
		slackSecret: slackSecret,
	}
	if host, port, err := net.SplitHostPort(cfg.ListenAddr); err == nil && host != "" {
		s.ceremonyBase = "http://" + host + ":" + port
		s.challenges = approve.NewChallenges(approve.RPConfig{ID: host, Origins: []string{s.ceremonyBase}})
	} else {
		logger.Warn("server: ceremony unconfigured (bad listen addr); approvals cannot complete")
	}
	for _, op := range cfg.Operators {
		s.tenants[op.Tenant] = op
	}
	if cfg.SpritesTokenFile != "" {
		token, err := loadTokenFile(cfg.SpritesTokenFile)
		if err != nil {
			if cerr := s.Close(); cerr != nil {
				logger.Warn("server: cleanup after failed init", "detail", cerr.Error())
			}
			return nil, fmt.Errorf("server: read sprites token: %w", err)
		}
		adapter := fly.NewSpriteAdapter(token, "")
		if s.sprites == nil {
			s.sprites = adapter
		}
		if s.conns == nil {
			s.conns = fly.NewConnectorClient(token, "")
		}
		// G13: exactly one production lifecycle controller per server.
		if s.lifecycle == nil {
			s.lifecycle = orch.ProductionLifecycle(adapter, fly.DecisionAuthorizer{}, pool)
		}
	}
	s.routes()
	return s, nil
}

// loadTokenFile reads one secret file through the audited opener
// (symlink-safe, owner-only, bounded). F8: token files
// conventionally end in a newline, which must not become part of
// the credential.
func loadTokenFile(path string) (string, error) {
	raw, _, err := secrets.ReadSecureFile(path, secrets.MaxValueBytes)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("token file %s is empty", path)
	}
	return token, nil
}

// unconfiguredBackend refuses every connector read with an honest error.
// Production connector reads arrive with the P5 gateway wiring; until then
// the runner admits specs and executes fixture-backed dry-runs, never live
// provider data.
type unconfiguredBackend struct{}

func (unconfiguredBackend) Resolve(_ context.Context, id string) (connector.Connection, error) {
	return connector.Connection{}, fmt.Errorf("server: connector %q unavailable (gateway wiring lands in P5)", id)
}

func (unconfiguredBackend) Read(_ context.Context, _ connector.Connection, _, _ string, _ runner.ReadOpts) ([]byte, error) {
	return nil, fmt.Errorf("server: connector reads unavailable (gateway wiring lands in P5)")
}

// Service exposes the canonical invocation service for handlers.
func (s *Server) Service() *runtime.Service { return s.svc }

// FrameworkCredential returns the server-side Miniapp credential for one
// tenant. Handlers use it for runtime.Service invocations; it never leaves
// the server process.
func (s *Server) FrameworkCredential(tenantID string) (string, bool) {
	op, ok := s.tenants[tenantID]
	if !ok || op.FrameworkCredential == "" {
		return "", false
	}
	return op.FrameworkCredential, true
}

// Handler returns the route tree.
func (s *Server) Handler() http.Handler { return s.mux }

// Close releases server resources.
// Close shuts down the executor and pool exactly once and reports the
// first shutdown error, if any. Both halves are synchronous, so a nil
// return proves shutdown completed. Repeated and concurrent calls return
// the retained result without re-running shutdown.
func (s *Server) Close() error {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	// The sender uses the pool: stop it before anything it touches.
	s.stopSenderLocked()
	if s.executor != nil {
		if err := s.executor.Shutdown(10 * time.Second); err != nil {
			s.closeErr = fmt.Errorf("server: executor shutdown: %w", err)
		}
	}
	if s.pool != nil {
		s.pool.Close()
	}
	return s.closeErr
}

// keyFileEntry mirrors the framework's keys-file record exactly. Studio must
// parse the identical format; inventing a parallel shape would silently
// misbind production credentials.
type keyFileEntry struct {
	Agent  string   `json:"agent"`
	Kind   string   `json:"kind"`
	ID     string   `json:"id"`
	Tenant string   `json:"tenant"`
	Roles  []string `json:"roles"`
}

func loadFrameworkPolicy(keysFile, grantsFile string) (*auth.Policy, error) {
	keysRaw, _, err := secrets.ReadSecureFile(keysFile, maxOperatorsFileBytes)
	if err != nil {
		return nil, fmt.Errorf("server: read keys file: %w", err)
	}
	grantsRaw, _, err := secrets.ReadSecureFile(grantsFile, maxOperatorsFileBytes)
	if err != nil {
		return nil, fmt.Errorf("server: read grants file: %w", err)
	}
	var keys map[string]keyFileEntry
	if err := json.Unmarshal(keysRaw, &keys); err != nil {
		return nil, fmt.Errorf("server: parse keys file: %w", err)
	}
	var grants map[string]map[string]contract.TrustMode
	if err := json.Unmarshal(grantsRaw, &grants); err != nil {
		return nil, fmt.Errorf("server: parse grants file: %w", err)
	}
	bindings := map[string]auth.Binding{}
	for cred, e := range keys {
		if cred == "" || e.Agent == "" || e.Tenant == "" {
			return nil, fmt.Errorf("server: keys file: credential, agent, and tenant are all required")
		}
		bindings[cred] = auth.Binding{AgentID: e.Agent, Authority: contract.Authority{
			Kind: contract.AuthorityKind(e.Kind), ID: e.ID, TenantID: e.Tenant,
		}, Roles: e.Roles}
	}
	policy := auth.NewPolicy(bindings, grants)
	// Fail closed on unusable bindings before serving anything.
	for cred := range keys {
		if _, err := policy.Authenticate(cred); err != nil {
			return nil, fmt.Errorf("server: keys file: %w", err)
		}
	}
	return policy, nil
}
