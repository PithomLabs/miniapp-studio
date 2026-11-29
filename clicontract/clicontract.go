// Package clicontract freezes the WP-R0.11 CLI contract: the
// output envelope, exit codes, non-interactive confirmation
// rules, and remote authenticated mode that all Studio CLI
// surface must follow. It standardizes conventions already
// present in cmd/studio (stdlib flag, file/env secrets, never
// secrets on flags) and adds the machine-readable output and
// remote-mode rules agent operation requires. Adopting existing
// verbs to this contract is WP-R16's job; this package only
// defines the contract and its tests.
package clicontract

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// Frozen exit codes. Usage errors are distinct from runtime
// failures so agents can tell "fix the invocation" apart from
// "the operation failed".
const (
	ExitOK      = 0
	ExitFailure = 1
	ExitUsage   = 2
)

// ErrBody is the machine-readable error payload. Message must
// never carry secret material; codes are stable identifiers.
type ErrBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Envelope is the unified machine-readable output shape. Human
// progress text, if any, goes to stderr; stdout carries exactly
// one envelope per command invocation in JSON mode.
type Envelope struct {
	OK    bool     `json:"ok"`
	Data  any      `json:"data,omitempty"`
	Error *ErrBody `json:"error,omitempty"`
}

// WriteJSON encodes one success envelope to w.
func WriteJSON(w io.Writer, data any) error {
	return json.NewEncoder(w).Encode(Envelope{OK: true, Data: data})
}

// WriteError encodes one failure envelope to w.
func WriteError(w io.Writer, code, message string) error {
	if code == "" || message == "" {
		return fmt.Errorf("clicontract: error code and message are required")
	}
	return json.NewEncoder(w).Encode(Envelope{OK: false, Error: &ErrBody{Code: code, Message: message}})
}

// Decision is the outcome of confirmation policy evaluation.
type Decision int

const (
	// DecisionRefused: destructive op without --yes (and not a preview).
	DecisionRefused Decision = iota
	// DecisionPreview: --dry-run; show what would happen, change nothing.
	DecisionPreview
	// DecisionProceed: --yes given; execute.
	DecisionProceed
)

// Confirmation carries the non-interactive confirmation flags.
// Destructive operations require explicit opt-in; agents must
// never be blocked on an interactive prompt.
type Confirmation struct {
	Yes    bool
	DryRun bool
}

// Decide evaluates policy. Dry-run always wins over yes: a
// preview must never execute, even if both flags are set.
func (c Confirmation) Decide() Decision {
	if c.DryRun {
		return DecisionPreview
	}
	if c.Yes {
		return DecisionProceed
	}
	return DecisionRefused
}

// RemoteConfig is the remote authenticated CLI mode: the same
// commands against a remote Studio control plane. The endpoint
// must be HTTPS except for loopback; the token arrives via a
// 0600 file (F0 secret handling), never a flag or env value.
type RemoteConfig struct {
	Endpoint  string
	TokenFile string
}

// Resolve validates the config and loads the token.
func (c RemoteConfig) Resolve() (endpoint, token string, err error) {
	u, err := url.Parse(strings.TrimSpace(c.Endpoint))
	if err != nil || u.Host == "" {
		return "", "", fmt.Errorf("clicontract: remote endpoint must be a URL")
	}
	if u.User != nil {
		return "", "", fmt.Errorf("clicontract: credentials in endpoint URL are forbidden (use the token file)")
	}
	host := strings.ToLower(u.Hostname())
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	switch u.Scheme {
	case "https":
	case "http":
		if !loopback {
			return "", "", fmt.Errorf("clicontract: non-loopback remote requires https")
		}
	default:
		return "", "", fmt.Errorf("clicontract: remote scheme must be http(s)")
	}
	if strings.TrimSpace(c.TokenFile) == "" {
		return "", "", fmt.Errorf("clicontract: remote token file is required")
	}
	raw, _, err := secrets.ReadSecureFile(c.TokenFile, secrets.MaxValueBytes)
	if err != nil {
		return "", "", fmt.Errorf("clicontract: remote token: %w", err)
	}
	token = strings.TrimSpace(string(raw))
	if token == "" {
		return "", "", fmt.Errorf("clicontract: remote token file is empty")
	}
	return strings.TrimRight(u.String(), "/"), token, nil
}
