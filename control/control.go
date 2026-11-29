// Package control implements the trusted Studio control socket: a Unix
// domain listener serving typed, scoped operations to authenticated
// local callers. Authorization is layered: SO_PEERCRED UID policy,
// operator-token authentication (constant-time hash compare, same
// pattern as server login), then a per-credential op allowlist.
// Responses never carry secret values, tokens, or secret paths.
package control

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

// Operations served on the control socket. The set is closed: unknown
// ops refuse, and scope enforcement defaults to deny.
const (
	OpVersion          = "version"
	OpConnectorCheck   = "connector.check"
	OpReadiness        = "readiness"
	OpGenerateDispatch = "generate.dispatch"
	OpConfigAudit      = "config.audit"
)

// Bounds: requests and responses stay small and explicit. Generation
// artifacts ride the dispatch response, capped well above any real spec.
const (
	MaxRequestBytes  = 64 << 10
	MaxResponseBytes = 512 << 10
	ioTimeout        = 30 * time.Second
)

// Request is one socket call. Exactly one request per connection.
type Request struct {
	Op      string          `json:"op"`
	Token   string          `json:"token"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Response is one socket answer. Data shapes are op-specific and
// secret-free by construction (audited in tests with sentinels).
type Response struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// Policy gates every connection before any op runs.
type Policy struct {
	// AllowedUIDs admits peer user IDs (SO_PEERCRED). Empty admits none.
	AllowedUIDs []uint32
	// OperatorHashes holds hex sha256 of acceptable operator tokens.
	OperatorHashes []string
	// Scope allowlists callable ops for token callers. Empty denies all.
	Scope []string
}

// ConnectorCheckPayload drives OpConnectorCheck.
type ConnectorCheckPayload struct {
	Provider     string   `json:"provider"`
	ConnectionID string   `json:"connection_id,omitempty"`
	Owner        string   `json:"owner"`
	Endpoints    []string `json:"endpoints,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
}

// GenerateDispatchPayload drives OpGenerateDispatch.
type GenerateDispatchPayload struct {
	AppID  string `json:"app_id"`
	Intent string `json:"intent"`
	Model  string `json:"model,omitempty"`
}

// DispatchResult is the dispatch outcome: the verified artifact plus
// its digest. No transcripts, no prompts, no secrets.
type DispatchResult struct {
	Spec   []byte `json:"spec"`
	Digest string `json:"digest"`
}

// ReadinessEntry reports one secret's provisioning state. Configured
// and Provenance are the only facts; values never leave the service.
type ReadinessEntry struct {
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
	Provenance string `json:"provenance,omitempty"`
	Problem    string `json:"problem,omitempty"`
}

// AuditEntry is one service-side bootstrap check: names, modes, and
// ownership as the service sees them. Values never appear.
type AuditEntry struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func writeResponse(w io.Writer, resp Response) error {
	raw, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	if len(raw) > MaxResponseBytes {
		raw, _ = json.Marshal(Response{OK: false, Error: "control: response exceeds size bound"})
	}
	_, err = w.Write(raw)
	return err
}

func failf(format string, args ...any) Response {
	return Response{OK: false, Error: fmt.Sprintf(format, args...)}
}

// verifyToken compares the presented token against every configured
// hash (always all entries, so timing reveals nothing about which
// credential exists).
func verifyToken(presented string, hashes []string) bool {
	if presented == "" || len(hashes) == 0 {
		return false
	}
	sum := sha256.Sum256([]byte(presented))
	got := hex.EncodeToString(sum[:])
	matched := false
	for _, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(got), []byte(strings.ToLower(h))) == 1 {
			matched = true
		}
	}
	return matched
}

// inScope reports whether op is allowlisted. Unknown ops are denied by
// virtue of never appearing here.
func inScope(scope []string, op string) bool {
	for _, s := range scope {
		if s == op {
			return true
		}
	}
	return false
}

// Server serves the control socket. Construct with Listen; Dir holds
// the socket file and must already be service-owned with traverse-only
// access for authorized groups (installer-owned, audit-verified).
type Server struct {
	listener net.Listener
	policy   Policy
	deps     Deps
}

// Deps wires the server's seams. Connectors and Secrets reach the live
// services with service-held credentials; Launcher spawns builder
// agents under the agent UID; Auditor reports service-side bootstrap
// state (names/modes/ownership only, never values).
type Deps struct {
	Connectors ConnectorLister
	Secrets    SecretStore
	Launcher   Launcher
	Auditor    func(ctx context.Context) []AuditEntry
	Version    string
}

func Listen(socketPath string, pol Policy, d Deps) (*Server, error) {
	if socketPath == "" {
		return nil, fmt.Errorf("control: socket path is required")
	}
	// Remove stale sockets, but refuse to clobber non-sockets.
	if st, err := os.Lstat(socketPath); err == nil {
		if st.Mode().Type() != 0 {
			return nil, fmt.Errorf("control: refusing to replace non-socket %q", socketPath)
		}
		os.Remove(socketPath)
	}
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("control: listen: %w", err)
	}
	// Group-traversable socket; the directory carries the real boundary
	// (installer-owned 0750) and peer credentials carry authorization.
	if err := os.Chmod(socketPath, 0o770); err != nil {
		ln.Close()
		return nil, fmt.Errorf("control: chmod socket: %w", err)
	}
	return &Server{listener: ln, policy: pol, deps: d}, nil
}

// Close stops the listener. In-flight calls run to their deadlines.
func (s *Server) Close() error { return s.listener.Close() }

// Serve accepts connections until Close. Each connection serves exactly
// one bounded request.
func (s *Server) Serve(ctx context.Context) error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
			}
			if ne, ok := err.(net.Error); ok && !ne.Temporary() {
				return nil
			}
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(ioTimeout))
	// The bounded read comes first so denials always arrive cleanly
	// (no RST race with the client's write); every check below still
	// runs before any dispatch.
	raw, err := io.ReadAll(io.LimitReader(conn, MaxRequestBytes+1))
	if err != nil {
		_ = writeResponse(conn, failf("control: read: %v", err))
		return
	}
	if len(raw) > MaxRequestBytes {
		_ = writeResponse(conn, failf("control: request exceeds size bound"))
		return
	}
	uid, err := peerUID(conn)
	if err != nil {
		_ = writeResponse(conn, failf("control: peer identity unavailable"))
		return
	}
	allowed := false
	for _, u := range s.policy.AllowedUIDs {
		if u == uid {
			allowed = true
		}
	}
	if !allowed {
		_ = writeResponse(conn, failf("control: peer not authorized"))
		return
	}
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		_ = writeResponse(conn, failf("control: malformed request"))
		return
	}
	if !verifyToken(req.Token, s.policy.OperatorHashes) {
		_ = writeResponse(conn, failf("control: authentication failed"))
		return
	}
	if !inScope(s.policy.Scope, req.Op) {
		_ = writeResponse(conn, failf("control: op %q not permitted", req.Op))
		return
	}
	_ = writeResponse(conn, s.dispatch(context.Background(), req))
}
