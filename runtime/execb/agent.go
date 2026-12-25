package execb

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// Agent tool wiring (ADR-0024): binds the sdk agent verbs to the Host's
// bound capabilities. Tool names resolve through agent descriptors (role
// + effect-class gate in the engine); execution reuses the production
// read and effect paths — no parallel authorization, no side doors.

// agentMaxArgsBytes bounds model-supplied tool arguments.
const agentMaxArgsBytes = 64 << 10

// BindAgentToolDescriptors registers the agent-callable tool catalog: one
// validated descriptor per tool name. This catalog is separate from the
// fx credentialed-send descriptors (G2-03): agent tools gate Role 2a
// callers, credentialed sends gate Role 2b dispatch.
func BindAgentToolDescriptors(h *Host, descs map[string]connector.Descriptor) error {
	if h == nil {
		return fmt.Errorf("execb: host required")
	}
	for id, d := range descs {
		if id == "" || d.ID != id {
			return fmt.Errorf("execb: descriptor key %q does not match descriptor ID %q (fail-fast)", id, d.ID)
		}
		if err := d.Validate(); err != nil {
			return fmt.Errorf("execb: agent descriptor for %q invalid: %w", id, err)
		}
	}
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	cp := make(map[string]connector.Descriptor, len(descs))
	for id, d := range descs {
		cp[id] = d
	}
	h.agentDescs = cp
	return nil
}

// SetAgentModelFactory overrides the turn's model factory (tests inject
// scripted fakes; production defaults to the env-keyed live model).
func (h *Host) SetAgentModelFactory(f agent.ModelFactory) {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	h.agentModel = f
}

func (h *Host) modelFactory() agent.ModelFactory {
	if h.agentModel != nil {
		return h.agentModel
	}
	return agent.ChatModelFromEnv
}

func (h *Host) agentCatalog() map[string]connector.Descriptor {
	cp := make(map[string]connector.Descriptor, len(h.agentDescs))
	for id, d := range h.agentDescs {
		cp[id] = d
	}
	return cp
}

// agentCall carries the invoking operation's context for tool execution.
type agentCall struct {
	host      *Host
	op        string
	perm      authz.Permission
	binding   boundHandler
	key       string
	recordID  *string
	tenant    string
	principal string
}

// Execute implements agent.ToolExecutor over the Host's bound
// capabilities: reads via loadReader.Read, mutations via the journaled
// h.effect path. JSON args decode through the bind-time Req type.
func (a *agentCall) Execute(ctx context.Context, exec agent.ExecContext, tool string, argsJSON string) (string, string, error) {
	if len(argsJSON) > agentMaxArgsBytes {
		return "", "", fmt.Errorf("execb: tool %q args %d bytes exceed bound %d", tool, len(argsJSON), agentMaxArgsBytes)
	}
	decl, ok := a.host.declOf[tool]
	if !ok {
		return "", "", fmt.Errorf("execb: tool %q not bound (fail-closed)", tool)
	}
	ref := sdk.CapabilityRef{ID: tool}
	switch decl.Kind {
	case sdk.CapabilityReadOnly:
		rc, ok := a.host.readCaps[tool]
		if !ok || rc.decode == nil {
			return "", "", fmt.Errorf("execb: read tool %q not invocable (fail-closed)", tool)
		}
		typed, err := rc.decode(json.RawMessage(argsJSON))
		if err != nil {
			return "", "", fmt.Errorf("execb: tool %q args: %w", tool, err)
		}
		r := &loadReader{host: a.host, invCtx: ctx}
		out, err := r.Read(ref, typed)
		if err != nil {
			return "", "", err
		}
		raw, err := marshalBounded(out, a.host.pol.MaxResultBytes)
		if err != nil {
			return "", "", err
		}
		return string(raw), "inline", nil
	case sdk.CapabilityMutatingEffect:
		bc, ok := a.host.caps[tool]
		if !ok || bc.decode == nil {
			return "", "", fmt.Errorf("execb: effect tool %q not invocable (fail-closed)", tool)
		}
		typed, err := bc.decode(json.RawMessage(argsJSON))
		if err != nil {
			return "", "", fmt.Errorf("execb: tool %q args: %w", tool, err)
		}
		out, err := a.host.effect(ctx, a.op, exec.Tenant, exec.Principal, a.perm,
			a.binding, a.key, a.recordID, exec.Site, ref, typed)
		if err != nil {
			return "", "", err
		}
		raw, err := marshalBounded(out, a.host.pol.MaxResultBytes)
		if err != nil {
			return "", "", err
		}
		return string(raw), "durable", nil
	default:
		return "", "", fmt.Errorf("execb: tool %q kind %d not agent-callable", tool, decl.Kind)
	}
}

// buildAgentEngine constructs a per-turn engine: fresh model from the
// factory (no stale credentials), the bound descriptor catalog, and the
// invoking operation's executor. Role is fixed to 2a: agent turns are
// 2a behavior wherever the handler runs (role-aware wiring is a
// follow-up if 2b-context turns need distinct tool sets).
func (h *Host) buildAgentEngine(ctx context.Context, call *agentCall) (*agent.Engine, error) {
	m, err := h.modelFactory()(ctx)
	if err != nil {
		return nil, err
	}
	return agent.NewEngine(agent.Config{
		Model: m, Tools: call, Descriptors: h.agentCatalog(),
		Role: connector.CapRole2a, Tenant: call.tenant, Principal: call.principal,
	})
}

// agentHookFuncs returns the sdk Agent/AgentStream hook pair bound to one
// invocation. The stream hook emits the terminal done chunk after the
// engine finishes, per the sdk contract.
func (h *Host) agentHookFuncs(ctx context.Context, op, tenant, principal string, perm authz.Permission, b boundHandler, key string, recordID *string) (func(string, sdk.AgentRequest) (sdk.AgentResult, error), func(string, sdk.AgentRequest, func(sdk.AgentChunk) error) error) {
	call := &agentCall{host: h, op: op, perm: perm, binding: b, key: key, recordID: recordID, tenant: tenant, principal: principal}
	turn := func(site string, req sdk.AgentRequest) (sdk.AgentResult, error) {
		eng, err := h.buildAgentEngine(ctx, call)
		if err != nil {
			return sdk.AgentResult{}, err
		}
		return eng.Turn(ctx, site, req)
	}
	stream := func(site string, req sdk.AgentRequest, emit func(sdk.AgentChunk) error) error {
		eng, err := h.buildAgentEngine(ctx, call)
		if err != nil {
			return err
		}
		if err := eng.TurnStream(ctx, site, req, emit); err != nil {
			return err
		}
		return emit(sdk.AgentChunk{Kind: sdk.AgentChunkDone})
	}
	return turn, stream
}
