package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// routes registers the headless API surface: health, readiness, and
// machine-authenticated endpoints only, plus the single-purpose
// localhost-only human approval ceremony (plan2 §9 — one static
// page, no console, sessions, or static assets). Unknown paths
// answer JSON 404 via the catch-all.
func (s *Server) routes() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	mux.HandleFunc("/readyz", s.handleReadyz)
	// Gateway callbacks authenticate by HMAC envelope, not operator
	// session.
	mux.HandleFunc("POST /gw/v1/callback", s.handleGatewayCallback)
	// Bundle fetch authenticates by single-use ref, not operator
	// session.
	mux.HandleFunc("POST /v1/intake/fetch", s.handleIntakeFetch)
	// Intent submit authenticates by operator bearer token,
	// resolved through the session table (Roadmap A composer).
	mux.HandleFunc("POST /v1/intake/submit", s.handleIntakeSubmit)
	// Slack events authenticate by HMAC, not operator session.
	mux.HandleFunc("POST /v1/slack/events", s.handleSlackEvents)
	// Human approval ceremony (O1): localhost-only, enforced
	// per request inside the handlers.
	mux.HandleFunc("GET /v1/approvals/{tenant}/{id}", s.handleApprovalPage)
	mux.HandleFunc("POST /v1/approvals/{tenant}/{id}/complete", s.handleApprovalComplete)
	mux.HandleFunc("POST /v1/approvals/{tenant}/{id}/fallback/complete", s.handleApprovalFallbackComplete)
	mux.HandleFunc("/", s.handleNotFound)

	s.mux = mux
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok","service":"miniapp-studio"}`))
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	if err := s.pool.Ping(r.Context()); err != nil {
		writeUnavailable(w)
		return
	}
	// F12: a migrated-back or partially migrated database reports unready.
	if err := checkSchemaVersion(r.Context(), s.pool); err != nil {
		s.logger.Warn("readyz: schema gate", "detail", err.Error())
		writeUnavailable(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func writeUnavailable(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(`{"status":"unavailable"}`))
}

// checkSchemaVersion enforces that the database matches this binary's
// embedded migrations exactly, and is not dirty from a failed run.
func checkSchemaVersion(ctx context.Context, pool *pgxpool.Pool) error {
	latest, err := store.LatestVersion()
	if err != nil {
		return fmt.Errorf("server: latest schema: %w", err)
	}
	version, dirty, err := store.CurrentVersion(ctx, pool)
	if err != nil {
		return fmt.Errorf("server: schema check: %w", err)
	}
	if dirty {
		return fmt.Errorf("server: schema is dirty at v%d (repair before serving)", version)
	}
	if version != latest {
		return fmt.Errorf("server: schema at v%d, binary expects v%d (run migrate)", version, latest)
	}
	return nil
}

// handleNotFound answers unknown routes with a JSON error.
func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	notFound(w, r)
}
