package machines

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// DefaultBaseURL is the Machines API host. Tests override it
// with httptest via WithBaseURL (hermetic wire proofs).
const DefaultBaseURL = "https://api.machines.dev"

// maxAPIResponseBytes bounds every decoded API response (remote
// bodies are untrusted; machine configs can be large but 1 MiB
// covers the owned subset with headroom).
const maxAPIResponseBytes = 1 << 20

// LiveClient speaks the pinned Fly wire contract over HTTP.
// It constructs ONLY with a valid OD-5 LiveProof: without
// live evidence the create path stays closed. It never logs
// the token, secret values, or response bodies; secrets
// decode into value-less structs (structural redaction).
type LiveClient struct {
	base string
	tok  string
	http *http.Client
}

// ClientOption tunes a LiveClient (tests only, in practice).
type ClientOption func(*LiveClient)

// WithBaseURL points the client at a test server.
func WithBaseURL(u string) ClientOption {
	return func(c *LiveClient) { c.base = strings.TrimSuffix(u, "/") }
}

// WithHTTPClient swaps the transport (timeouts in tests).
func WithHTTPClient(h *http.Client) ClientOption {
	return func(c *LiveClient) { c.http = h }
}

// NewOD5LiveClient constructs a live client WITHOUT a proof,
// for the OD-5 probe ONLY (the probe's job is to PRODUCE the
// proof — requiring one would deadlock the gate). Production
// code MUST use NewLiveClient. Misuse is fenced mechanically:
// the policy source scan flags any reference outside
// cmd/od5prove.
func NewOD5LiveClient(token string, opts ...ClientOption) (*LiveClient, error) {
	if token == "" {
		return nil, &UnprovenError{Detail: "no API token"}
	}
	c := &LiveClient{
		base: DefaultBaseURL,
		tok:  token,
		http: &http.Client{Timeout: 60 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// NewLiveClient fails closed: invalid proof or empty token
// refuses construction (typed UnprovenError).
func NewLiveClient(token string, proof LiveProof, opts ...ClientOption) (*LiveClient, error) {
	if err := proof.Validate(); err != nil {
		return nil, err
	}
	if token == "" {
		return nil, &UnprovenError{Detail: "no API token bound to the proof"}
	}
	c := &LiveClient{
		base: DefaultBaseURL,
		tok:  token,
		http: &http.Client{Timeout: 60 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// wireMachine is the decoded subset of a machine object
// (encoding/json skips the unmodeled config bulk).
type wireMachine struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	State    string            `json:"state"`
	ImageRef wireImageRef      `json:"image_ref"`
	Config   wireMachineConfig `json:"config"`
}

type wireImageRef struct {
	Registry   string `json:"registry"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Digest     string `json:"digest"`
}

type wireMachineConfig struct {
	Metadata map[string]string `json:"metadata"`
}

func (w wireMachine) machine() Machine {
	return Machine{
		ID: w.ID, Name: w.Name, State: w.State,
		Image: ImageRef{
			Registry: w.ImageRef.Registry, Repository: w.ImageRef.Repository,
			Tag: w.ImageRef.Tag, Digest: w.ImageRef.Digest,
		},
		Metadata: w.Config.Metadata,
	}
}

// wireSecret decodes a secret WITHOUT its value: even if a
// server answered show_secrets-style, the value has nowhere
// to land (structural redaction).
type wireSecret struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

func (w wireSecret) ref() SecretRef { return SecretRef{Name: w.Name, Digest: w.Digest} }

// do executes one API call and classifies the outcome. Errors
// name the operation + class only — never bodies, tokens, or
// values. 408/409/429/5xx + transport failures are AMBIGUOUS
// (the effect may have applied); other 4xx are definitive.
func (c *LiveClient) do(ctx context.Context, op, method, path string, query url.Values, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return &DeniedError{Op: op, Detail: "request unencodable"}
		}
		rdr = bytes.NewReader(raw)
	}
	u := c.base + path
	if query != nil {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return &DeniedError{Op: op, Detail: "request unbuildable"}
	}
	req.Header.Set("Authorization", "Bearer "+c.tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return &AmbiguousError{Op: op, Err: err}
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, maxAPIResponseBytes)
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		if out == nil {
			_, _ = io.Copy(io.Discard, limited)
			return nil
		}
		if err := json.NewDecoder(limited).Decode(out); err != nil {
			return &AmbiguousError{Op: op, Err: fmt.Errorf("success body undecodable: %w", err)}
		}
		return nil
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return &AuthError{Op: op}
	case resp.StatusCode == http.StatusNotFound:
		return &NotFoundError{Resource: op}
	case resp.StatusCode == http.StatusRequestTimeout ||
		resp.StatusCode == http.StatusConflict ||
		resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode >= 500:
		return &AmbiguousError{Op: op, Err: fmt.Errorf("status %d", resp.StatusCode)}
	default:
		return &DeniedError{Op: op, Detail: fmt.Sprintf("status %d", resp.StatusCode)}
	}
}

func appPath(app, suffix string) string {
	return "/v1/apps/" + app + suffix
}

// CreateApp creates an empty app (idempotent-ish: duplicate
// names surface from the API; callers use unique names).
func (c *LiveClient) CreateApp(ctx context.Context, name, orgSlug string) error {
	if name == "" || orgSlug == "" {
		return &DeniedError{Op: "create-app", Detail: "name and org required"}
	}
	return c.do(ctx, "create-app", http.MethodPost, "/v1/apps",
		nil, map[string]string{"name": name, "org_slug": orgSlug}, nil)
}

// DeleteApp deletes an empty app (machines must be gone;
// the probe deletes machines first, then the app).
func (c *LiveClient) DeleteApp(ctx context.Context, name string) error {
	return c.do(ctx, "delete-app", http.MethodDelete, "/v1/apps/"+name, nil, nil, nil)
}

// CreateMachine creates one machine from the intent. Bodies
// carry config.image + config.metadata + min_secrets_version
// per the pinned contract (R2a).
func (c *LiveClient) CreateMachine(ctx context.Context, app string, req CreateRequest) (Machine, error) {
	var zero Machine
	if err := req.Validate(); err != nil {
		return zero, err
	}
	cfg := map[string]any{
		"image":    req.ImageURI,
		"metadata": req.Metadata,
	}
	if len(req.Env) > 0 {
		cfg["env"] = req.Env
	}
	if len(req.Services) > 0 {
		svcs := make([]map[string]any, 0, len(req.Services))
		for _, s := range req.Services {
			svcs = append(svcs, map[string]any{
				"protocol": s.Protocol, "port": s.Port, "handlers": s.Handlers,
			})
		}
		cfg["services"] = svcs
	}
	body := map[string]any{"name": req.Name, "config": cfg}
	if req.Region != "" {
		body["region"] = req.Region
	}
	if req.MinSecretsVersion > 0 {
		body["min_secrets_version"] = req.MinSecretsVersion
	}
	if req.SkipLaunch {
		body["skip_launch"] = true
	}
	var w wireMachine
	if err := c.do(ctx, "create-machine", http.MethodPost, appPath(app, "/machines"), nil, body, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// GetMachine reads one machine back (identity + digest verify).
func (c *LiveClient) GetMachine(ctx context.Context, app, id string) (Machine, error) {
	var zero Machine
	var w wireMachine
	if err := c.do(ctx, "get-machine", http.MethodGet, appPath(app, "/machines/"+id), nil, nil, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// DeleteMachine destroys one machine permanently.
func (c *LiveClient) DeleteMachine(ctx context.Context, app, id string) error {
	return c.do(ctx, "delete-machine", http.MethodDelete, appPath(app, "/machines/"+id), nil, nil, nil)
}

// StartMachine starts one machine (docs-derived endpoint shape;
// live proof remains NOT RUN in G4 — fakes prove semantics).
func (c *LiveClient) StartMachine(ctx context.Context, app, id string, timeout time.Duration) (Machine, error) {
	var zero Machine
	var w wireMachine
	if err := c.do(ctx, "start-machine", http.MethodPost, appPath(app, "/machines/"+id+"/start"), nil, map[string]any{}, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// StopMachine stops one machine within timeout (docs-derived;
// the timeout is the sized kill bound from the G4-01 contract).
func (c *LiveClient) StopMachine(ctx context.Context, app, id string, timeout time.Duration) (Machine, error) {
	var zero Machine
	var w wireMachine
	body := map[string]any{"timeout": int(timeout.Seconds())}
	if err := c.do(ctx, "stop-machine", http.MethodPost, appPath(app, "/machines/"+id+"/stop"), nil, body, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// RestartMachine restarts one machine (docs-derived shape).
func (c *LiveClient) RestartMachine(ctx context.Context, app, id string, timeout time.Duration) (Machine, error) {
	var zero Machine
	var w wireMachine
	if err := c.do(ctx, "restart-machine", http.MethodPost, appPath(app, "/machines/"+id+"/restart"), nil, map[string]any{}, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// WaitMachine blocks until the machine reaches the wanted
// state (or the timeout lapses — surfaced ambiguous, since
// the machine may reach it right after).
func (c *LiveClient) WaitMachine(ctx context.Context, app, id, state string, timeout time.Duration) (Machine, error) {
	var zero Machine
	q := url.Values{}
	q.Set("state", state)
	q.Set("timeout", fmt.Sprintf("%d", int(timeout.Seconds())))
	var w wireMachine
	if err := c.do(ctx, "wait-machine", http.MethodGet, appPath(app, "/machines/"+id+"/wait"), q, nil, &w); err != nil {
		return zero, err
	}
	return w.machine(), nil
}

// HealthCheck waits for the started state.
func (c *LiveClient) HealthCheck(ctx context.Context, app, id string, timeout time.Duration) (Machine, error) {
	return c.WaitMachine(ctx, app, id, "started", timeout)
}

// ListMachines renders the selector with the EXACT
// server-side filter syntax (?metadata.k=v, keys sorted for
// determinism) and decodes the machine subset.
func (c *LiveClient) ListMachines(ctx context.Context, app string, sel MetadataSelector) ([]Machine, error) {
	q := url.Values{}
	keys := make([]string, 0, len(sel))
	for k := range sel {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		q.Set("metadata."+k, sel[k])
	}
	var ws []wireMachine
	if err := c.do(ctx, "list-machines", http.MethodGet, appPath(app, "/machines"), q, nil, &ws); err != nil {
		return nil, err
	}
	out := make([]Machine, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.machine())
	}
	return out, nil
}

// SecretsSet replaces/adds secrets in bulk and returns the
// new generation + names/digests (values structurally
// dropped, including the API's value echo).
func (c *LiveClient) SecretsSet(ctx context.Context, app string, values map[string]string) (SetSecretsResult, error) {
	var zero SetSecretsResult
	if len(values) == 0 {
		return zero, &DeniedError{Op: "secrets-set", Detail: "empty set refused (no-op hides bugs)"}
	}
	var resp struct {
		Version int          `json:"version"`
		Secrets []wireSecret `json:"secrets"`
	}
	if err := c.do(ctx, "secrets-set", http.MethodPost, appPath(app, "/secrets"),
		nil, map[string]any{"values": values}, &resp); err != nil {
		return zero, err
	}
	out := SetSecretsResult{Version: resp.Version}
	for _, s := range resp.Secrets {
		out.Secrets = append(out.Secrets, s.ref())
	}
	return out, nil
}

// SecretsList returns names + digests. The request carries
// NO query params at all: show_secrets can never be sent
// (fenced by construction + wire test).
func (c *LiveClient) SecretsList(ctx context.Context, app string) ([]SecretRef, error) {
	var resp struct {
		Secrets []wireSecret `json:"secrets"`
	}
	if err := c.do(ctx, "secrets-list", http.MethodGet, appPath(app, "/secrets"), nil, nil, &resp); err != nil {
		return nil, err
	}
	out := make([]SecretRef, 0, len(resp.Secrets))
	for _, s := range resp.Secrets {
		out = append(out, s.ref())
	}
	return out, nil
}

// SecretsDelete removes one secret by name.
func (c *LiveClient) SecretsDelete(ctx context.Context, app, name string) error {
	return c.do(ctx, "secrets-delete", http.MethodDelete, appPath(app, "/secrets/"+name), nil, nil, nil)
}

// EnsurePublicNetworking is GET-first (safe to retry): if
// the app already holds an IP of the wanted type it returns
// it; else it allocates one. A raced allocate surfaces from
// the API; the caller's retry re-GETs and finds it.
func (c *LiveClient) EnsurePublicNetworking(ctx context.Context, app, ipType string) (IPAssignment, error) {
	var zero IPAssignment
	if ipType == "" {
		return zero, &DeniedError{Op: "ensure-networking", Detail: "ip type required"}
	}
	var list []struct {
		IP   string `json:"ip"`
		Type string `json:"type"`
	}
	if err := c.do(ctx, "list-ips", http.MethodGet, appPath(app, "/ip_assignments"), nil, nil, &list); err != nil {
		return zero, err
	}
	for _, a := range list {
		if a.Type == ipType && a.IP != "" {
			return IPAssignment{IP: a.IP, Type: a.Type}, nil
		}
	}
	var got struct {
		IP string `json:"ip"`
	}
	if err := c.do(ctx, "allocate-ip", http.MethodPost, appPath(app, "/ip_assignments"),
		nil, map[string]string{"type": ipType}, &got); err != nil {
		return zero, err
	}
	if got.IP == "" {
		return zero, &AmbiguousError{Op: "allocate-ip", Err: fmt.Errorf("empty allocation")}
	}
	return IPAssignment{IP: got.IP, Type: ipType}, nil
}
