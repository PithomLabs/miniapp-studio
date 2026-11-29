// Package preflight answers one question before expensive miniapp work
// begins: are the declared dependencies actually ready? The coding agent
// declares what a business intent needs (model, provider connection with
// required endpoints/scopes, workspace, runtime target); Studio verifies
// each claim deterministically and returns machine-readable rows. Nothing
// here trusts the agent: existence, permissions, and authentication state
// are checked against real interfaces, and anything unprovable reports
// unverified — never ready. Credential values are never loaded into
// output; presence and provenance are the only reported facts.
package preflight

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/models"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

// Dependency statuses. Every non-ready status carries an owner-readable
// detail plus a structured agent remediation on its Check.
const (
	StatusReady                   = "ready"
	StatusMissing                 = "missing"
	StatusMisconfigured           = "misconfigured"
	StatusInsufficientPermissions = "insufficient_permissions"
	StatusUnverified              = "unverified"
	StatusBlocked                 = "blocked"
)

// Check is one verified dependency row.
type Check struct {
	Dependency  string `json:"dependency"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Detail      string `json:"detail"`
	Remediation string `json:"remediation"`
}

// Request declares the dependencies one miniapp build needs. It is the
// agent's claim; Run verifies every field independently.
type Request struct {
	AppID        string
	Dir          string
	Model        string
	Owner        string
	Provider     string
	ConnectionID string
	Endpoints    []string
	Scopes       []string
	Target       string
}

// SecretStore resolves configuration secrets by name. *secrets.Registry
// satisfies it; only presence and provenance ever reach a Check.
type SecretStore interface {
	Load(name string, opts secrets.LoadOpts) (string, error)
	Provenance(name string, opts secrets.LoadOpts) (string, error)
}

// ConnectorLister reaches the Connectors API. *fly.ConnectorClient and
// *fly.FakeConnectorManager both satisfy it.
type ConnectorLister interface {
	ListConnections(ctx context.Context, provider string) ([]fly.Connection, error)
	TestCustomAPI(ctx context.Context, req fly.CustomAPITestRequest) (fly.CustomAPITestResult, error)
}

// Deps wires the engine's seams. A nil Connectors means the Fly token is
// unavailable in this session: connector existence/auth checks report
// unverified rather than failing the run.
type Deps struct {
	Secrets      SecretStore
	ResolveModel func(given string, dotenv map[string]string) (string, error)
	Connectors   ConnectorLister
}

// Run verifies every declared dependency and returns one Check per item.
// Outcomes are rows, never errors: a nil-heavy request simply yields
// missing/unverified rows with remediations.
func Run(ctx context.Context, req Request, dotenv map[string]string, d Deps) []Check {
	var out []Check
	out = append(out, checkModel(req, dotenv, d)...)
	if req.Provider != "" {
		out = append(out, checkConnector(ctx, req, d)...)
	}
	out = append(out, checkWorkspace(req)...)
	out = append(out, checkRuntime(req)...)
	return out
}

// AllReady reports whether every check passed.
func AllReady(checks []Check) bool {
	for _, c := range checks {
		if c.Status != StatusReady {
			return false
		}
	}
	return true
}

func checkModel(req Request, dotenv map[string]string, d Deps) []Check {
	model, err := d.ResolveModel(req.Model, dotenv)
	if err != nil {
		if strings.Contains(err.Error(), "multiple sources") ||
			strings.Contains(err.Error(), "must look like") {
			return []Check{{Dependency: "model.id", Kind: "model",
				Status: StatusMisconfigured,
				Detail: fmt.Sprintf("model selection invalid: %v", err),
				Remediation: "pass --model provider/model with exactly one " +
					"model source, then re-run preflight"}}
		}
		return []Check{{Dependency: "model.id", Kind: "model",
			Status: StatusMissing,
			Detail: fmt.Sprintf("no usable model: %v", err),
			Remediation: "pass --model provider/model or set " + models.EnvVar +
				", then re-run preflight"}}
	}
	src := "explicit --model flag"
	if req.Model == "" {
		if p, err := d.Secrets.Provenance(models.EnvVar, secrets.LoadOpts{DotEnv: dotenv}); err == nil {
			src = p
		} else {
			src = "default"
		}
	}
	out := []Check{{Dependency: "model.id", Kind: "model", Status: StatusReady,
		Detail: fmt.Sprintf("model resolves to %s (via %s)", model, src)}}
	keyVar := ""
	if strings.HasPrefix(model, "openrouter/") {
		keyVar = "OPENROUTER_API_KEY"
	}
	if keyVar == "" {
		provider := model
		if i := strings.Index(provider, "/"); i >= 0 {
			provider = provider[:i]
		}
		out = append(out, Check{Dependency: "model.credentials", Kind: "model",
			Status: StatusUnverified,
			Detail: fmt.Sprintf("no registered credential variable for provider %q", provider),
			Remediation: "verify the " + provider + " credential out of band and " +
				"confirm the consumer can resolve it; Studio cannot prove it"})
		return out
	}
	key, err := d.Secrets.Load(keyVar, secrets.LoadOpts{DotEnv: dotenv})
	switch {
	case err != nil && strings.Contains(err.Error(), "multiple sources"):
		out = append(out, Check{Dependency: "model.credentials", Kind: "model",
			Status: StatusMisconfigured,
			Detail: fmt.Sprintf("credential conflict: %v", err),
			Remediation: "keep exactly one of " + keyVar + ", " + keyVar +
				"_FILE (0600), or --dotenv, then re-run preflight"})
	case err != nil || key == "":
		out = append(out, Check{Dependency: "model.credentials", Kind: "model",
			Status: StatusMissing,
			Detail: "model credential is not resolvable by the CLI consumer",
			Remediation: "set " + keyVar + ", " + keyVar + "_FILE (0600), or " +
				"--dotenv, then re-run preflight"})
	default:
		prov, _ := d.Secrets.Provenance(keyVar, secrets.LoadOpts{DotEnv: dotenv})
		out = append(out, Check{Dependency: "model.credentials", Kind: "model",
			Status: StatusReady,
			Detail: fmt.Sprintf("credential configured via %s (value never shown)", prov)})
	}
	return out
}

// CheckConnector verifies one provider connection for reuse by the
// control plane: same engine the CLI uses, driven with server-side
// credentials. Owner, endpoints, and scopes shape the returned rows.
func CheckConnector(ctx context.Context, provider, connectionID, owner string, endpoints, scopes []string, lister ConnectorLister) []Check {
	return checkConnector(ctx, Request{
		Provider: provider, ConnectionID: connectionID, Owner: owner,
		Endpoints: endpoints, Scopes: scopes,
	}, Deps{Connectors: lister})
}

func checkConnector(ctx context.Context, req Request, d Deps) []Check {
	p := req.Provider
	dep := "connector:" + p
	if strings.TrimSpace(p) != p || p == "" || strings.ContainsAny(p, " \t\n\r\x00") {
		return []Check{{Dependency: dep + ".provider", Kind: "connector",
			Status: StatusMisconfigured,
			Detail: fmt.Sprintf("provider name %q is malformed", p),
			Remediation: "declare a provider name such as github, box, or " +
				"custom_api, then re-run preflight"}}
	}
	if d.Connectors == nil {
		return []Check{{Dependency: dep + ".exists", Kind: "connector",
			Status: StatusUnverified,
			Detail: "Connectors API unreachable: no Fly token in this session",
			Remediation: "owner: authorize a Fly token for the check (owner " +
				"terminal only), or accept connector=unverified and proceed " +
				"fixture-backed with explicit labeling"}}
	}
	conns, err := d.Connectors.ListConnections(ctx, p)
	if err != nil {
		return []Check{{Dependency: dep + ".exists", Kind: "connector",
			Status: StatusUnverified,
			Detail: fmt.Sprintf("connection listing failed: %v", err),
			Remediation: "confirm Fly API reachability and token validity, " +
				"then re-run preflight"}}
	}
	var picked []fly.Connection
	for _, c := range conns {
		if req.ConnectionID == "" || c.ID == req.ConnectionID {
			picked = append(picked, c)
		}
	}
	switch {
	case len(picked) == 0 && req.ConnectionID != "":
		return []Check{{Dependency: dep + ".exists", Kind: "connector",
			Status: StatusMissing,
			Detail: fmt.Sprintf("no %s connection with id %q", p, req.ConnectionID),
			Remediation: "create the connection or correct --connection, " +
				"then re-run preflight"}}
	case len(picked) == 0:
		return []Check{{Dependency: dep + ".exists", Kind: "connector",
			Status: StatusMissing,
			Detail: fmt.Sprintf("no %s connection is configured", p),
			Remediation: "create a " + p + " connection (owner action), then " +
				"re-run preflight"}}
	case len(picked) > 1:
		return []Check{{Dependency: dep + ".exists", Kind: "connector",
			Status: StatusMisconfigured,
			Detail: fmt.Sprintf("%d %s connections match; selection is ambiguous", len(picked), p),
			Remediation: "pass --connection with the intended connection id, " +
				"then re-run preflight"}}
	}
	conn := picked[0]
	out := []Check{{Dependency: dep + ".exists", Kind: "connector",
		Status: StatusReady,
		Detail: fmt.Sprintf("connection %s (type %s, account %s)",
			conn.ID, conn.ConnectionType, conn.ProviderAccountID),
		Remediation: "confirm provider account " + conn.ProviderAccountID +
			" belongs to tenant " + req.Owner + " before relying on it"}}
	if len(req.Endpoints) > 0 {
		out = append(out, checkEndpoints(dep, req.Endpoints, conn.AccessPolicy))
	}
	if len(req.Scopes) > 0 {
		out = append(out, Check{Dependency: dep + ".scopes", Kind: "connector",
			Status: StatusUnverified,
			Detail: "the connector API exposes endpoint policies, not provider scopes",
			Remediation: "verify scopes [" + strings.Join(req.Scopes, ", ") +
				"] in the provider dashboard out of band"})
	}
	out = append(out, checkAuth(ctx, dep, conn, d))
	return out
}

// checkEndpoints matches each required endpoint against the connection's
// access policy. Allowed entries match exactly, by path-boundary prefix,
// or by trailing /* wildcard; blocked entries veto the same way.
func checkEndpoints(dep string, required []string, pol fly.AccessPolicy) Check {
	base := Check{Dependency: dep + ".operations", Kind: "connector"}
	if pol.AllowAll {
		base.Status = StatusReady
		base.Detail = "connection allows all endpoints (broad access; consider scoping)"
		return base
	}
	var uncovered, blocked []string
	for _, need := range required {
		if endpointCovered(pol.BlockedEndpoints, need) {
			blocked = append(blocked, need)
			continue
		}
		if !endpointCovered(pol.AllowedEndpoints, need) {
			uncovered = append(uncovered, need)
		}
	}
	if len(blocked) > 0 {
		base.Status = StatusInsufficientPermissions
		base.Detail = "explicitly blocked endpoints: " + strings.Join(blocked, ", ")
		base.Remediation = "narrow the requirements or revise the connection's " +
			"blocked list (owner action), then re-run preflight"
		return base
	}
	if len(uncovered) > 0 {
		base.Status = StatusInsufficientPermissions
		base.Detail = "endpoints outside the allowed list: " + strings.Join(uncovered, ", ")
		base.Remediation = "extend the connection's allowed endpoints (owner " +
			"action) or narrow the requirements, then re-run preflight"
		return base
	}
	base.Status = StatusReady
	base.Detail = fmt.Sprintf("%d required endpoints covered by the access policy", len(required))
	return base
}

// endpointCovered reports whether any policy entry authorizes need.
func endpointCovered(entries []string, need string) bool {
	for _, e := range entries {
		if e == need {
			return true
		}
		if strings.HasSuffix(e, "/*") && strings.HasPrefix(need, e[:len(e)-1]) {
			return true
		}
		if strings.HasPrefix(need, strings.TrimSuffix(e, "/")+"/") {
			return true
		}
	}
	return false
}

// checkAuth verifies authentication only on positive proof. Stored
// Custom API credentials get a live test; built-in provider connections
// expose no verification probe, so configured there never implies verified.
func checkAuth(ctx context.Context, dep string, conn fly.Connection, d Deps) Check {
	base := Check{Dependency: dep + ".auth", Kind: "connector"}
	if conn.ConnectionType != "api_key" || conn.Provider != "custom_api" {
		base.Status = StatusUnverified
		base.Detail = fmt.Sprintf("no verification probe for built-in %s connections", conn.Provider)
		base.Remediation = "confirm authentication in the provider dashboard " +
			"out of band; Studio cannot prove it"
		return base
	}
	res, err := d.Connectors.TestCustomAPI(ctx, fly.CustomAPITestRequest{ConnectionID: conn.ID})
	if err != nil {
		base.Status = StatusUnverified
		base.Detail = fmt.Sprintf("credential test failed to run: %v", err)
		base.Remediation = "confirm Connectors API reachability, then re-run preflight"
		return base
	}
	if res.Status != "ok" {
		base.Status = StatusMisconfigured
		base.Detail = fmt.Sprintf("stored credential rejected (%s)", res.Message)
		base.Remediation = "rotate or correct the stored credential (owner " +
			"action), then re-run preflight"
		return base
	}
	base.Status = StatusReady
	base.Detail = "stored credential verified by live test"
	return base
}

func checkWorkspace(req Request) []Check {
	var out []Check
	idOK := true
	if err := wizard.CheckAppID(req.AppID); err != nil {
		idOK = false
		out = append(out, Check{Dependency: "workspace.id", Kind: "workspace",
			Status: StatusMisconfigured,
			Detail: err.Error(),
			Remediation: "choose a valid workspace name (strict slug), then " +
				"re-run preflight"})
	} else {
		out = append(out, Check{Dependency: "workspace.id", Kind: "workspace",
			Status: StatusReady, Detail: fmt.Sprintf("identity %q is valid", req.AppID)})
	}
	dir := req.Dir
	if dir == "" {
		dir = "apps"
	}
	switch st, err := os.Stat(dir); {
	case err != nil:
		out = append(out, Check{Dependency: "workspace.dir", Kind: "workspace",
			Status: StatusMissing,
			Detail: fmt.Sprintf("parent directory %q does not exist", dir),
			Remediation: "create " + dir + " or pass --dir with a writable " +
				"parent, then re-run preflight"})
	case !st.IsDir():
		out = append(out, Check{Dependency: "workspace.dir", Kind: "workspace",
			Status:      StatusMisconfigured,
			Detail:      fmt.Sprintf("%q is not a directory", dir),
			Remediation: "pass --dir with a writable directory, then re-run preflight"})
	default:
		// Writability is proven, not inferred from mode bits (which lie
		// under ACLs): one temp directory, immediately removed.
		tmp, err := os.MkdirTemp(dir, ".preflight-*")
		if err != nil {
			out = append(out, Check{Dependency: "workspace.dir", Kind: "workspace",
				Status: StatusMisconfigured,
				Detail: fmt.Sprintf("parent directory %q is not writable", dir),
				Remediation: "fix directory permissions (owner action), then " +
					"re-run preflight"})
		} else {
			os.Remove(tmp)
			out = append(out, Check{Dependency: "workspace.dir", Kind: "workspace",
				Status: StatusReady, Detail: fmt.Sprintf("parent %q is writable", dir)})
		}
	}
	if !idOK {
		out = append(out, Check{Dependency: "workspace.identity", Kind: "workspace",
			Status:      StatusMisconfigured,
			Detail:      "cannot assess occupancy: invalid identity",
			Remediation: "fix workspace.id first, then re-run preflight"})
		return out
	}
	if _, err := os.Stat(filepath.Join(dir, req.AppID)); err == nil {
		out = append(out, Check{Dependency: "workspace.identity", Kind: "workspace",
			Status: StatusMisconfigured,
			Detail: fmt.Sprintf("workspace %q already exists", filepath.Join(dir, req.AppID)),
			Remediation: "choose an unused --app-id, or manage the existing " +
				"workspace deliberately (init would overwrite its intent file)"})
	} else {
		out = append(out, Check{Dependency: "workspace.identity", Kind: "workspace",
			Status: StatusReady, Detail: "identity is unused"})
	}
	return out
}

func checkRuntime(req Request) []Check {
	dep := Check{Dependency: "runtime.target", Kind: "runtime"}
	switch req.Target {
	case "local":
		dep.Status = StatusReady
		dep.Detail = "local backend and SpriteDouble available for rehearsal"
	case "sprite", "machine", "hybrid":
		dep.Status = StatusBlocked
		dep.Detail = "live mutations disabled pending P1-4 independent owner " +
			"authorization; the broker refuses unconditionally"
		dep.Remediation = "rehearse with --target local; live deployment needs " +
			"a genuine P1-4 resolution plus separate owner authorization"
	case "":
		dep.Status = StatusMisconfigured
		dep.Detail = "no target declared"
		dep.Remediation = "pass --target local (rehearsal) or sprite (will " +
			"report blocked under P1-4)"
	default:
		dep.Status = StatusMisconfigured
		dep.Detail = fmt.Sprintf("unknown target %q", req.Target)
		dep.Remediation = "pass --target local, sprite, machine, or hybrid"
	}
	return []Check{dep}
}
