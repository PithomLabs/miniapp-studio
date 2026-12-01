package control

import (
	"context"
	"encoding/json"
	"errors"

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
// Intent here is the FULL builder prompt (built by generate.BuildPrompt
// in opDispatch), never raw user text — the agent must be instructed
// to emit exactly miniappspec.json with the pinned schema/vocabulary.
// JobID, when set by the orchestrator, names the spool dir, the
// systemd instance, and the provenance record identically;
// launchers mint one when empty (direct/test use).
type LaunchJob struct {
	JobID  string
	AppID  string
	Intent string
	Model  string
	Owner  string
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
	if p.Owner == "" {
		return failf("control: dispatch requires an owner anchor")
	}
	res, err := runGeneration(ctx, s.deps, p.AppID, p.Owner, p.Model, p.Intent)
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			return failCode(CodeValidation, "control: dispatch failed: %v", err)
		}
		var be *BudgetError
		if errors.As(err, &be) {
			return failCode(CodeBudgetExhausted, "control: dispatch failed: %v", err)
		}
		stage := stageOf(err)
		if stage == "" {
			stage = StageInternal
		}
		return failCode(stage, "control: dispatch failed: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return failf("control: encode dispatch result")
	}
	return Response{OK: true, Data: raw}
}
