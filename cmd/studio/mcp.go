package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/server"
)

// runMCP implements `studio mcp serve`: stdio MCP service over
// canonical Studio tools (WU-MCP2: reads plus §4.7 owner-control and
// agent-worker operations). No sender loop starts here: gateway-owned
// dispatch stays on the existing HMAC path.
//
// Configuration comes from files, never manual exports (dev.dsn
// pattern): --dev assembles STUDIO_* from the dev binding files
// (same files `task dev:serve-init` provisions); --mcp-keys-file /
// --mcp-key-file locate the MCP credential (or the equivalent env
// vars when flags are absent).
func runMCP(args []string) error {
	if len(args) == 0 || args[0] != "serve" {
		return fmt.Errorf("usage: studio mcp serve [--dev --metadata-file F --dsn-file F --operators-file F --keys-file F --grants-file F --app-password-file F --marker-file F] [--mcp-keys-file F] [--mcp-key-file F]")
	}
	fs := flag.NewFlagSet("mcp serve", flag.ContinueOnError)
	dev := fs.Bool("dev", false, "assemble STUDIO_* from dev binding files (no manual exports)")
	metadata := fs.String("metadata-file", "", "branch binding JSON from dev bind (dev only)")
	dsn := fs.String("dsn-file", "", "file holding the owner database URL (dev only)")
	operators := fs.String("operators-file", "", "operators JSON file (dev only)")
	keys := fs.String("keys-file", "", "Miniapp keys JSON file (dev only)")
	grants := fs.String("grants-file", "", "Miniapp grants JSON file (dev only)")
	appPassword := fs.String("app-password-file", "", "file holding the studio_app role password (dev only)")
	marker := fs.String("marker-file", "", "init record proving dev:serve-init ran (dev only)")
	mcpKeys := fs.String("mcp-keys-file", "", "MCP keys file (overrides STUDIO_MCP_KEYS_FILE)")
	mcpKey := fs.String("mcp-key-file", "", "file holding the MCP client credential (overrides STUDIO_MCP_KEY_FILE)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if !*dev {
		for _, n := range []string{"metadata-file", "dsn-file", "operators-file", "keys-file", "grants-file", "app-password-file", "marker-file"} {
			if set[n] {
				return fmt.Errorf("studio mcp: --%s requires --dev", n)
			}
		}
	} else if err := devEnv(map[string]string{
		"metadata-file": *metadata, "dsn-file": *dsn, "operators-file": *operators,
		"keys-file": *keys, "grants-file": *grants, "app-password-file": *appPassword,
		"marker-file": *marker,
	}); err != nil {
		return err
	}
	if *mcpKeys != "" {
		if err := os.Setenv(mcp.EnvKeysFile, *mcpKeys); err != nil {
			return fmt.Errorf("studio mcp: %v", err)
		}
	}
	if *mcpKey != "" {
		if err := os.Setenv(mcp.EnvKeyFile, *mcpKey); err != nil {
			return fmt.Errorf("studio mcp: %v", err)
		}
	}
	cfg, err := server.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	pol, err := ownerPolicy()
	if err != nil {
		return fmt.Errorf("studio mcp: %w", err)
	}
	if err := checkServerDSNs(cfg, pol); err != nil {
		return fmt.Errorf("studio mcp: %w", err)
	}
	srv, err := server.New(ctx, cfg, server.Options{})
	if err != nil {
		return err
	}
	defer func() {
		if err := srv.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "studio: shutdown: %v\n", err)
		}
	}()
	ring, err := mcp.LoadKeysFile(os.Getenv(mcp.EnvKeysFile))
	if err != nil {
		return err
	}
	raw, err := mcp.ResolveCredential()
	if err != nil {
		return err
	}
	princ, err := ring.Authenticate(raw)
	if err != nil {
		return err
	}
	adapter, err := mcp.NewAdapter(serverInvoker{srv}, princ, mcp.NewCatalog(skillsDir()))
	if err != nil {
		return err
	}
	adapter.SetProjectReader(srv)
	adapter.SetIntentService(srv)
	adapter.SetPlanService(srv)
	adapter.SetApprovalService(srv)
	adapter.SetBudgetService(srv)
	// PH3-07: agent-worker tool calls charge the execution envelope before
	// dispatch; the server binding is the existing orch_budgets authority.
	adapter.SetBudgetGate(mcpBudgetGate{srv})
	adapter.SetCodeService(srv)
	adapter.SetValidateService(srv)
	adapter.SetAuditService(srv)
	ms, err := adapter.Server()
	if err != nil {
		return err
	}
	return mcp.RunStdio(ctx, ms)
}

// devEnv assembles the STUDIO_* environment from dev binding files,
// mirroring `dev serve` (same files, same guards, no login token:
// MCP serve performs no interactive auth). Errors name files and
// flags, never values.
func devEnv(p map[string]string) error {
	var missing []string
	for _, n := range []string{"metadata-file", "dsn-file", "operators-file", "keys-file", "grants-file", "app-password-file", "marker-file"} {
		if p[n] == "" {
			missing = append(missing, "--"+n)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("studio mcp serve --dev: missing required flags: %s (run task dev:serve-init first)", strings.Join(missing, ", "))
	}
	raw, err := os.ReadFile(p["marker-file"])
	if err != nil {
		return fmt.Errorf("studio mcp serve --dev: marker %s unreadable — run task dev:serve-init first", p["marker-file"])
	}
	var marker serveMarker
	if err := json.Unmarshal(raw, &marker); err != nil || marker.DB == "" {
		return fmt.Errorf("studio mcp serve --dev: marker %s is invalid — re-run task dev:serve-init", p["marker-file"])
	}
	pol, err := dbenv.PolicyFromFile(p["metadata-file"])
	if err != nil {
		return fmt.Errorf("studio mcp serve --dev: %v", err)
	}
	base, err := readSecret(p["dsn-file"])
	if err != nil {
		return fmt.Errorf("studio mcp serve --dev: owner DSN: %v", err)
	}
	password, err := readSecret(p["app-password-file"])
	if err != nil {
		return fmt.Errorf("studio mcp serve --dev: app password: %v", err)
	}
	ownerDSN, appDSN, err := serveDSNs(base, marker.DB, password)
	if err != nil {
		return fmt.Errorf("studio mcp serve --dev: %v", err)
	}
	for name, dsn := range map[string]string{"owner": ownerDSN, "app": appDSN} {
		if _, err := dbenv.CheckEndpoint(dsn, pol); err != nil {
			return fmt.Errorf("studio mcp serve --dev: %s endpoint rejected: %v", name, err)
		}
	}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return fmt.Errorf("studio mcp serve --dev: %v", err)
	}
	for k, v := range map[string]string{
		"STUDIO_DATABASE_URL":       appDSN,
		"STUDIO_OWNER_DATABASE_URL": ownerDSN,
		"STUDIO_OPERATORS_FILE":     p["operators-file"],
		"MINIAPP_KEYS_FILE":         p["keys-file"],
		"MINIAPP_GRANTS_FILE":       p["grants-file"],
	} {
		if err := os.Setenv(k, v); err != nil {
			return fmt.Errorf("studio mcp serve --dev: %v", err)
		}
	}
	return nil
}

// serverInvoker binds Server.RunTool to the MCP Invoker contract:
// tenant in, server-side credential resolution, fresh key per call.
type serverInvoker struct {
	srv *server.Server
}

func (s serverInvoker) Invoke(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	return s.srv.RunTool(ctx, tenant, tool, input, key)
}

// skillsDir resolves the skill catalog root. Empty (default) means
// no approved skills are registered: list is empty, every get is
// not-found. WU-SKL populates the catalog; this path only locates it.
func skillsDir() string {
	if dir := os.Getenv("STUDIO_MCP_SKILLS_DIR"); dir != "" {
		return dir
	}
	return "skills/catalog"
}

// mcpBudgetGate adapts the server's envelope consumption to the MCP
// adapter's BudgetGate without putting a generic Consume method on Server.
type mcpBudgetGate struct{ s *server.Server }

func (g mcpBudgetGate) Consume(ctx context.Context, tenant string, dims ...mcp.BudgetDimension) error {
	return g.s.ConsumeAgentBudget(ctx, tenant, dims...)
}
