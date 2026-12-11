package fly

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SpritesAPIBase is the default Connectors API origin.
const SpritesAPIBase = "https://api.sprites.dev"

// ConnectorClient is the typed Connectors REST client. The sprites-go SDK
// exposes no connector management, so this client covers the documented
// endpoints directly. It never logs request or response bodies: requests
// carry credentials and responses must be treated as sensitive.
type ConnectorClient struct {
	baseURL string
	// tokenFn supplies the CURRENT management token per call
	// (G2-04 rotation seam): the client never retains a
	// long-lived credential copy beyond the provider's own
	// storage; rotation is a provider-side swap, no rebuild.
	tokenFn func() string
	http    *http.Client
}

// currentToken resolves the per-call management token ("" when
// unconfigured/empty — callers fail closed on empty).
func (c *ConnectorClient) currentToken() string {
	if c == nil || c.tokenFn == nil {
		return ""
	}
	return c.tokenFn()
}

// NewConnectorClient returns a client authenticated with token. An empty
// baseURL selects SpritesAPIBase (overridable for contract tests).
//
// Custody rules (G2-04): the management token is REQUIRED
// (fail-closed — an unauthenticated client never leaves this
// constructor); https is required except loopback http for
// contract tests, so the Bearer token never crosses plaintext
// to a routable host; redirects are refused (a redirect could
// carry the Authorization header off-origin).
func NewConnectorClient(token, baseURL string) (*ConnectorClient, error) {
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("fly: connectors: management token required (fail-closed)")
	}
	if baseURL == "" {
		baseURL = SpritesAPIBase
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("fly: connectors: invalid base URL %q", baseURL)
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return nil, fmt.Errorf("fly: connectors: http base URL only for loopback (token custody): %q", baseURL)
		}
	default:
		return nil, fmt.Errorf("fly: connectors: base URL scheme must be https (got %q)", u.Scheme)
	}
	return NewConnectorClientWithTokenProvider(func() string { return token }, baseURL)
}

// NewConnectorClientWithTokenProvider builds a client whose
// management token is resolved per call (rotation without
// rebuild). fn must be non-nil; an empty resolution fails
// closed at call time.
func NewConnectorClientWithTokenProvider(fn func() string, baseURL string) (*ConnectorClient, error) {
	if fn == nil {
		return nil, fmt.Errorf("fly: connectors: token provider required (fail-closed)")
	}
	if baseURL == "" {
		baseURL = SpritesAPIBase
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("fly: connectors: invalid base URL %q", baseURL)
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return nil, fmt.Errorf("fly: connectors: http base URL only for loopback (token custody): %q", baseURL)
		}
	default:
		return nil, fmt.Errorf("fly: connectors: base URL scheme must be https (got %q)", u.Scheme)
	}
	return &ConnectorClient{baseURL: baseURL, tokenFn: fn,
		http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return fmt.Errorf("fly: connectors: redirects rejected (token custody)")
		}}}, nil
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// APIError reports a non-2xx Connectors API response without echoing bodies.
type APIError struct {
	Status  int
	Op      string
	Message string
}

// Error renders status, operation, and the server message.
func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("fly: connectors %s failed with status %d", e.Op, e.Status)
	}
	return fmt.Sprintf("fly: connectors %s failed with status %d: %s", e.Op, e.Status, e.Message)
}

func (c *ConnectorClient) do(ctx context.Context, op, method, path string, query url.Values, body any, out any) error {
	tok := c.currentToken()
	if strings.TrimSpace(tok) == "" {
		return fmt.Errorf("fly: connectors %s: management token required (fail-closed)", op)
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("fly: connectors %s: encode: %w", op, err)
		}
		reader = bytes.NewReader(encoded)
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return fmt.Errorf("fly: connectors %s: %w", op, err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("fly: connectors %s: %w", op, err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("fly: connectors %s: read: %w", op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{Status: resp.StatusCode, Op: op, Message: c.redact(shortError(payload), tok)}
	}
	if out != nil {
		if err := json.Unmarshal(payload, out); err != nil {
			return fmt.Errorf("fly: connectors %s: decode: %w", op, err)
		}
	}
	return nil
}

// redact scrubs credential material from any server-echoed
// text (G2-04 custody): error payloads must never carry a
// token back into logs, evidence, or caller error chains.
// Scrubs the current management token plus caller-supplied
// extras (e.g. a test request's AccessToken), each in raw,
// query-escaped (+), and path-escaped (%20) forms (P13-05).
func (c *ConnectorClient) redact(text string, extra ...string) string {
	toks := append([]string{c.currentToken()}, extra...)
	for _, tok := range toks {
		if tok == "" {
			continue
		}
		text = strings.ReplaceAll(text, tok, "<redacted>")
		escQ := url.QueryEscape(tok)
		escP := strings.ReplaceAll(escQ, "+", "%20")
		for _, esc := range []string{escQ, escP} {
			if esc != tok && esc != "" {
				text = strings.ReplaceAll(text, esc, "<redacted>")
			}
		}
	}
	return text
}

func shortError(payload []byte) string {
	text := string(payload)
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

type wireAccessPolicy struct {
	// AllowAll is always serialized, even when false: default-deny must be
	// explicit on the wire, never inferred from an absent field.
	AllowAll         bool     `json:"allow_all"`
	AllowedEndpoints []string `json:"allowed_endpoints,omitempty"`
	BlockedEndpoints []string `json:"blocked_endpoints,omitempty"`
	NamePrefix       string   `json:"name_prefix,omitempty"`
	SpriteLabels     []string `json:"sprite_labels,omitempty"`
}

func toWirePolicy(p *AccessPolicy) *wireAccessPolicy {
	if p == nil {
		return nil
	}
	return &wireAccessPolicy{
		AllowAll: p.AllowAll, AllowedEndpoints: p.AllowedEndpoints,
		BlockedEndpoints: p.BlockedEndpoints, NamePrefix: p.NamePrefix,
		SpriteLabels: p.SpriteLabels,
	}
}

func fromWirePolicy(p wireAccessPolicy) AccessPolicy {
	return AccessPolicy{
		AllowAll: p.AllowAll, AllowedEndpoints: p.AllowedEndpoints,
		BlockedEndpoints: p.BlockedEndpoints, NamePrefix: p.NamePrefix,
		SpriteLabels: p.SpriteLabels,
	}
}

type wireConnection struct {
	ID                string           `json:"id"`
	Provider          string           `json:"provider"`
	ConnectionType    string           `json:"connection_type"`
	AccessPolicy      wireAccessPolicy `json:"access_policy"`
	ProviderAccountID string           `json:"provider_account_id"`
	Transport         string           `json:"transport"`
	UsageSnippet      *string          `json:"usage_snippet"`
}

func fromWireConnection(c wireConnection) Connection {
	out := Connection{
		ID: c.ID, Provider: c.Provider, ConnectionType: c.ConnectionType,
		AccessPolicy:      fromWirePolicy(c.AccessPolicy),
		ProviderAccountID: c.ProviderAccountID, Transport: c.Transport,
	}
	if c.UsageSnippet != nil {
		out.GatewaySnippet = *c.UsageSnippet
	}
	return out
}

// ListConnections implements ConnectorManager.
func (c *ConnectorClient) ListConnections(ctx context.Context, provider string) ([]Connection, error) {
	var query url.Values
	if provider != "" {
		query = url.Values{"provider": {provider}}
	}
	var decoded struct {
		Connections []wireConnection `json:"connections"`
	}
	if err := c.do(ctx, "list", http.MethodGet, "/v1/oauth/connections", query, nil, &decoded); err != nil {
		return nil, err
	}
	out := make([]Connection, 0, len(decoded.Connections))
	for _, wire := range decoded.Connections {
		out = append(out, fromWireConnection(wire))
	}
	return out, nil
}

type wireCustomAPICreate struct {
	Name                string            `json:"name"`
	Description         string            `json:"description,omitempty"`
	BaseAPIURL          string            `json:"base_api_url"`
	TestURL             string            `json:"test_url,omitempty"`
	AuthMethod          string            `json:"auth_method,omitempty"`
	AuthHeaderPrefix    string            `json:"auth_header_prefix,omitempty"`
	AuthCustomHeader    string            `json:"auth_custom_header_name,omitempty"`
	AuthQueryParam      string            `json:"auth_query_param_name,omitempty"`
	AuthURLPathTemplate string            `json:"auth_url_path_template,omitempty"`
	AccessToken         string            `json:"access_token"`
	RefreshToken        string            `json:"refresh_token,omitempty"`
	AccessPolicy        *wireAccessPolicy `json:"access_policy,omitempty"`
}

// CreateCustomAPI implements ConnectorManager.
// G2-04 minimization: a nil AccessPolicy synthesizes an
// explicit default-deny policy on the wire (allow_all is
// always serialized — never inferred from an absent field);
// an explicit AllowAll:true is refused fail-closed.
func (c *ConnectorClient) CreateCustomAPI(ctx context.Context, req CustomAPIRequest) (Connection, error) {
	if req.AccessPolicy != nil && req.AccessPolicy.AllowAll {
		return Connection{}, fmt.Errorf("fly: connectors create-custom-api: allow_all refused (default-deny required)")
	}
	if req.AccessPolicy == nil {
		req.AccessPolicy = &AccessPolicy{}
	}
	var decoded struct {
		Connection wireConnection `json:"connection"`
	}
	err := c.do(ctx, "create-custom-api", http.MethodPost, "/v1/oauth/connections/custom_api", nil,
		wireCustomAPICreate{
			Name: req.Name, Description: req.Description,
			BaseAPIURL: req.BaseAPIURL, TestURL: req.TestURL,
			AuthMethod: req.AuthMethod, AuthHeaderPrefix: req.AuthHeaderPrefix,
			AuthCustomHeader: req.AuthCustomHeader, AuthQueryParam: req.AuthQueryParam,
			AuthURLPathTemplate: req.AuthURLPathTemplate,
			AccessToken:         req.AccessToken, RefreshToken: req.RefreshToken,
			AccessPolicy: toWirePolicy(req.AccessPolicy),
		}, &decoded)
	if err != nil {
		return Connection{}, err
	}
	return fromWireConnection(decoded.Connection), nil
}

type wireCustomAPITest struct {
	ConnectionID        string `json:"connection_id,omitempty"`
	AccessToken         string `json:"access_token,omitempty"`
	BaseAPIURL          string `json:"base_api_url,omitempty"`
	TestURL             string `json:"test_url,omitempty"`
	AuthMethod          string `json:"auth_method,omitempty"`
	AuthHeaderPrefix    string `json:"auth_header_prefix,omitempty"`
	AuthCustomHeader    string `json:"auth_custom_header_name,omitempty"`
	AuthQueryParam      string `json:"auth_query_param_name,omitempty"`
	AuthURLPathTemplate string `json:"auth_url_path_template,omitempty"`
}

// TestCustomAPI implements ConnectorManager. Response parsing is tolerant:
// status is required, the message is read from the first present text field.
func (c *ConnectorClient) TestCustomAPI(ctx context.Context, req CustomAPITestRequest) (CustomAPITestResult, error) {
	var decoded map[string]any
	err := c.do(ctx, "test-custom-api", http.MethodPost, "/v1/oauth/connections/custom_api/test", nil,
		wireCustomAPITest{
			ConnectionID: req.ConnectionID, AccessToken: req.AccessToken,
			BaseAPIURL: req.BaseAPIURL, TestURL: req.TestURL,
			AuthMethod: req.AuthMethod, AuthHeaderPrefix: req.AuthHeaderPrefix,
			AuthCustomHeader: req.AuthCustomHeader, AuthQueryParam: req.AuthQueryParam,
			AuthURLPathTemplate: req.AuthURLPathTemplate,
		}, &decoded)
	if err != nil {
		return CustomAPITestResult{}, err
	}
	out := CustomAPITestResult{}
	if s, _ := decoded["status"].(string); s != "" {
		out.Status = s
	} else {
		return CustomAPITestResult{}, fmt.Errorf("fly: connectors test-custom-api: missing status")
	}
	for _, key := range []string{"message", "error", "detail"} {
		if s, _ := decoded[key].(string); s != "" {
			// G2-04: server text may echo the supplied access
			// token — scrub mgmt + supplied credentials.
			out.Message = c.redact(s, req.AccessToken)
			break
		}
	}
	return out, nil
}

// UpdateCustomAPI implements ConnectorManager against the documented update
// shape. The endpoint contract comes from official docs; live verification
// against a real connection is still pending (spike procedure, not yet run).
func (c *ConnectorClient) UpdateCustomAPI(ctx context.Context, id string, req CustomAPIUpdateRequest) error {
	if id == "" {
		return fmt.Errorf("fly: connectors update-custom-api: id is required")
	}
	body := map[string]any{}
	if req.Description != "" {
		body["description"] = req.Description
	}
	if req.BaseAPIURL != "" {
		body["base_api_url"] = req.BaseAPIURL
	}
	if req.TestURL != "" {
		body["test_url"] = req.TestURL
	}
	if req.ClearAccessToken && req.AccessToken != "" {
		return fmt.Errorf("fly: connectors update-custom-api: ClearAccessToken with AccessToken is contradictory (fail-closed)")
	}
	if req.ClearAccessToken {
		// Wire key unverified against live endpoint (update
		// shape is docs-derived, live verification pending —
		// see UpdateCustomAPI doc). Sent only on explicit flag.
		body["clear_access_token"] = true
	}
	if req.AccessToken != "" {
		body["access_token"] = req.AccessToken
	}
	if req.AccessPolicy != nil {
		if req.AccessPolicy.AllowAll {
			return fmt.Errorf("fly: connectors update-custom-api: allow_all refused (default-deny required)")
		}
		body["access_policy"] = toWirePolicy(req.AccessPolicy)
	}
	return c.do(ctx, "update-custom-api", http.MethodPut,
		"/v1/oauth/connections/custom_api/"+url.PathEscape(id), nil, body, nil)
}
