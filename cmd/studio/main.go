// Command studio runs the Miniapp Studio server and its operational
// commands. Secrets always arrive via files or environment, never flags,
// so credentials never appear in process listings.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/PithomLabs/miniapp-studio/server"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		var se *silentExit
		if errors.As(err, &se) {
			// Already rendered (app group); exit with its code.
			os.Exit(se.Code)
		}
		fmt.Fprintf(os.Stderr, "studio: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: studio <serve|serve-control|migrate|provision|gateway|dev|app|agent-launch|config|workload-bind|mcp|setup|status|doctor|contract|flow|validate-local> [flags]")
	}
	switch args[0] {
	case "serve":
		return runServe(args[1:])
	case "serve-control":
		return runServeControl(args[1:])
	case "migrate":
		return runMigrate(args[1:])
	case "provision":
		return runProvision(args[1:])
	case "workload-bind":
		return runWorkloadBind(args[1:])
	case "gateway":
		return runGateway(args[1:])
	case "dev":
		return runDev(args[1:])
	case "app":
		return runApp(args[1:])
	case "agent-launch":
		return runAgentLaunch(args[1:])
	case "config":
		return runConfig(args[1:])
	case "mcp":
		return runMCP(args[1:])
	case "setup":
		return runVisionSetup(args[1:])
	case "status":
		return runVisionStatus(args[1:])
	case "doctor":
		return runVisionDoctor(args[1:])
	case "contract":
		return runContract(args[1:])
	case "flow":
		return runFlow(args[1:])
	case "validate-local":
		return runValidateLocal(args[1:])
	default:
		return fmt.Errorf("unknown command %q (want serve|serve-control|migrate|provision|gateway|dev|app|agent-launch|config|workload-bind|mcp|setup|status|doctor|contract|flow|validate-local)", args[0])
	}
}

// runServe loads the environment config and serves until interrupted.
func runServe(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("serve takes no flags (configure via environment)")
	}
	cfg, err := server.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return serve(ctx, cfg)
}

// serve runs the HTTP server until ctx ends.
func serve(ctx context.Context, cfg server.Config) error {
	pol, err := ownerPolicy()
	if err != nil {
		return err
	}
	if err := checkServerDSNs(cfg, pol); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("studio: listen: %w", err)
	}
	return serveOn(ctx, cfg, ln)
}

// serveOn serves on an explicit listener so tests can launch the real path
// against an ephemeral port and shut it down.
func serveOn(ctx context.Context, cfg server.Config, ln net.Listener) error {
	srv, err := server.New(ctx, cfg, server.Options{})
	if err != nil {
		_ = ln.Close()
		return err
	}
	defer func() {
		if err := srv.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "studio: shutdown: %v\n", err)
		}
	}()
	// Explicit opt-in: without STUDIO_SENDER the server serves but never
	// dispatches, so command rows cannot move unexpectedly. A failing
	// sender start is fatal — silently serving without dispatch would
	// wedge every build.
	if cfg.SenderEnabled {
		if err := srv.StartSender(server.DefaultSenderConfig()); err != nil {
			_ = ln.Close()
			_ = srv.Close()
			return fmt.Errorf("studio: sender: %w", err)
		}
	}
	httpSrv := &http.Server{
		Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdown)
	}()
	if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("studio: serve: %w", err)
	}
	return nil
}
