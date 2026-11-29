package control

import (
	"context"
	"encoding/json"

	"github.com/PithomLabs/miniapp-studio/preflight"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// ConnectorLister reaches the Connectors API with service-held
// credentials. Reused from preflight: *fly.ConnectorClient and
// *fly.FakeConnectorManager both satisfy it.
type ConnectorLister = preflight.ConnectorLister

// SecretStore resolves registry secrets service-side. Values are used
// for presence checks only and never serialized into responses.
type SecretStore interface {
	Load(name string, opts secrets.LoadOpts) (string, error)
	Provenance(name string, opts secrets.LoadOpts) (string, error)
}

// Launcher spawns one builder agent under the agent UID and returns
// its artifact. Implementations must never pass secrets, tokens, or
// secret paths to the child (see agentlaunch for the allowlist).
type Launcher interface {
	Run(ctx context.Context, job LaunchJob) (DispatchResult, error)
}

// LaunchJob is the inert job description crossing into the launcher.
type LaunchJob struct {
	AppID  string
	Intent string
	Model  string
}

// dispatch routes one authorized request. Every arm is bounded and
// secret-free by construction.
func (s *Server) dispatch(ctx context.Context, req Request) Response {
	switch req.Op {
	case OpVersion:
		raw, _ := json.Marshal(map[string]string{"version": s.deps.Version})
		return Response{OK: true, Data: raw}
	case OpConnectorCheck:
		return s.opConnectorCheck(ctx, req.Payload)
	case OpReadiness:
		return s.opReadiness()
	case OpGenerateDispatch:
		return s.opDispatch(ctx, req.Payload)
	case OpConfigAudit:
		if s.deps.Auditor == nil {
			return failf("control: audit not configured on this service")
		}
		raw, err := json.Marshal(s.deps.Auditor(ctx))
		if err != nil {
			return failf("control: encode audit")
		}
		return Response{OK: true, Data: raw}
	default:
		return failf("control: unknown op %q", req.Op)
	}
}

func (s *Server) opConnectorCheck(ctx context.Context, payload json.RawMessage) Response {
	var p ConnectorCheckPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return failf("control: malformed connector.check payload")
	}
	checks := preflight.CheckConnector(ctx, p.Provider, p.ConnectionID, p.Owner,
		p.Endpoints, p.Scopes, s.deps.Connectors)
	raw, err := json.Marshal(checks)
	if err != nil {
		return failf("control: encode connector checks")
	}
	return Response{OK: true, Data: raw}
}

func (s *Server) opReadiness() Response {
	reg := secrets.StudioRegistry()
	var out []ReadinessEntry
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		if v.Sensitivity != secrets.SensitivitySecret {
			continue
		}
		entry := ReadinessEntry{Name: name}
		value, err := s.deps.Secrets.Load(name, secrets.LoadOpts{})
		if err != nil || value == "" {
			entry.Problem = "not configured"
			if err != nil {
				entry.Problem = err.Error()
			}
			out = append(out, entry)
			continue
		}
		entry.Configured = true
		if prov, err := s.deps.Secrets.Provenance(name, secrets.LoadOpts{}); err == nil {
			entry.Provenance = prov
		}
		out = append(out, entry)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return failf("control: encode readiness")
	}
	return Response{OK: true, Data: raw}
}

func (s *Server) opDispatch(ctx context.Context, payload json.RawMessage) Response {
	var p GenerateDispatchPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return failf("control: malformed generate.dispatch payload")
	}
	if s.deps.Launcher == nil {
		return failf("control: generation not configured on this service")
	}
	if len(p.Intent) == 0 || len(p.Intent) > MaxRequestBytes/2 {
		return failf("control: intent must be 1-%d bytes", MaxRequestBytes/2)
	}
	res, err := s.deps.Launcher.Run(ctx, LaunchJob{AppID: p.AppID, Intent: p.Intent, Model: p.Model})
	if err != nil {
		return failf("control: dispatch failed: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return failf("control: encode dispatch result")
	}
	return Response{OK: true, Data: raw}
}
