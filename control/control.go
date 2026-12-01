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
	"errors"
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
// Code is the machine-readable failure stage for dispatch errors
// (empty for success and for legacy failures): it attributes the
// failure to exactly one subsystem so callers never have to parse
// message strings. Additive: old readers ignore it.
type Response struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Code  string          `json:"code,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// Dispatch failure stages. Each names the responsible subsystem:
// launch (dispatch never established), runtime (job staging),
// execution (an established run failed or was cut short), collect
// (result missing, malformed, or digest-mismatched). Validation and
// governance failures arise downstream of dispatch and keep their
// own codes — a failed stage never marks the others.
const (
	StageLaunch   = "agent_launch"
	StageRuntime  = "agent_runtime"
	StageExecute  = "agent_execution"
	StageCollect  = "artifact_collect"
	StageInternal = "internal"
)

// Outcome codes that are not subsystem stages (still machine-readable
// on Response.Code for envelope mapping).
const (
	// CodeValidation marks validation exhaustion after all turns:
	// execution succeeded, the artifact never became valid.
	CodeValidation = "validation"
	// CodeBudgetExhausted marks byte-budget exhaustion mid-loop.
	CodeBudgetExhausted = "budget_exhausted"
)

// StageError attributes a launcher failure to its stage. The message
// carries the precise cause; Stage carries the subsystem.
type StageError struct {
	Stage string
	Err   error
}

func (e *StageError) Error() string { return e.Err.Error() }
func (e *StageError) Unwrap() error { return e.Err }

// stageOf extracts the innermost StageError stage, or "".
func stageOf(err error) string {
	var se *StageError
	if errors.As(err, &se) {
		return se.Stage
	}
	return ""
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
	Owner  string `json:"owner"`
}

// DispatchTimeout bounds one generation dispatch end to end. It covers
// the launcher bound (DefaultLaunchTimeout) plus margin, on BOTH the
// client and server socket deadlines — a dispatch outlives ioTimeout
// by design, and every other op keeps the short bound.
const DispatchTimeout = 15 * time.Minute

// deadlineFor returns the socket deadline for an op: dispatches run
// long, everything else stays tightly bounded.
func deadlineFor(op string) time.Duration {
	if op == OpGenerateDispatch {
		return DispatchTimeout
	}
	return ioTimeout
}

// DispatchResult is the dispatch outcome: the verified artifact plus
// its digest. No transcripts, no prompts, no secrets.
type DispatchResult struct {
	Spec   []byte `json:"spec"`
	Digest string `json:"digest"`
	// Attempts counts launcher turns used (1 = first-pass valid);
	// Repaired reports whether a correction turn produced the win.
	// The explicit generation-vs-validation distinction.
	Attempts int  `json:"attempts,omitempty"`
	Repaired bool `json:"repaired,omitempty"`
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

// failCode attributes a dispatch failure to its subsystem stage.
func failCode(stage, format string, args ...any) Response {
	return Response{OK: false, Code: stage, Error: fmt.Sprintf(format, args...)}
}

// frameLenBytes is the length-prefix width for requests.
const frameLenBytes = 4

// readFramed reads one length-prefixed request (big-endian uint32 +
// payload), bounded by MaxRequestBytes. Oversized or truncated
// frames fail closed.
func readFramed(conn net.Conn) ([]byte, error) {
	var hdr [frameLenBytes]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return nil, fmt.Errorf("frame header: %w", err)
	}
	n := uint32(hdr[0])<<24 | uint32(hdr[1])<<16 | uint32(hdr[2])<<8 | uint32(hdr[3])
	if n == 0 || n > MaxRequestBytes {
		return nil, fmt.Errorf("frame length %d out of bound", n)
	}
	raw := make([]byte, n)
	if _, err := io.ReadFull(conn, raw); err != nil {
		return nil, fmt.Errorf("frame payload: %w", err)
	}
	return raw, nil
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
	// Generation orchestration (all three required for dispatch;
	// opDispatch refuses without them — provenance and budgets
	// are mandatory, never silently unenforced).
	ProvenanceDir string
	ByteSampler   ByteSampler
	MaxGenBytes   int64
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
	// Length-prefixed framing (NOT half-close): the client keeps its
	// write side open, so a later monitor read blocks until genuine
	// client death (full close) instead of seeing instant EOF. The
	// bounded read comes first so denials always arrive cleanly
	// (no RST race with the client's write); every check below still
	// runs before any dispatch.
	raw, err := readFramed(conn)
	if err != nil {
		_ = writeResponse(conn, failf("control: read: %v", err))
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
	// Per-op deadline: the initial 30s covered auth + parsing; a
	// dispatch legitimately runs for minutes.
	_ = conn.SetDeadline(time.Now().Add(deadlineFor(req.Op)))
	// Client-death propagation: the dispatch context dies with the
	// connection, so a SIGINTed/killed CLI stops its run instead of
	// orphaning it. The monitor read ends at EOF (client close),
	// error, or the conn deadline — always bounded, never leaked:
	// cancel fires on completion via defer.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		var probe [1]byte
		_, _ = conn.Read(probe[:])
		cancel()
	}()
	_ = writeResponse(conn, s.dispatch(ctx, req))
}
