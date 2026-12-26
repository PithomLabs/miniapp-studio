package execb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"sync/atomic"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/wireschema"
)

// Agent tool wiring (ADR-0024): binds the sdk agent verbs to the Host's
// bound capabilities. Tool names resolve through agent descriptors and
// operation Uses. Read-only tools use the production read path. Durable
// tools fail closed until model tool plans have record-once replay.

// agentMaxArgsBytes bounds model-supplied tool arguments.
const agentMaxArgsBytes = sdk.MaxAgentToolArgsBytes

// BindAgentToolDescriptors registers the agent-callable tool catalog: one
// validated descriptor per tool name. This catalog is separate from the
// fx credentialed-send descriptors (G2-03). Agent tools are invoked
// within this Role 2b executor and must explicitly permit that role.
func BindAgentToolDescriptors(h *Host, descs map[string]connector.Descriptor) error {
	if h == nil {
		return fmt.Errorf("execb: host required")
	}
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	cp := make(map[string]connector.Descriptor, len(descs))
	schemas := make(map[string]wireschema.SchemaV2, len(descs))
	for id, d := range descs {
		if id == "" || d.ID != id {
			return fmt.Errorf("execb: descriptor key %q does not match descriptor ID %q (fail-fast)", id, d.ID)
		}
		if err := d.Validate(); err != nil {
			return fmt.Errorf("execb: agent descriptor for %q invalid: %w", id, err)
		}
		roleAllowed := false
		for _, role := range d.Roles {
			if role == connector.CapRole2b {
				roleAllowed = true
				break
			}
		}
		if !roleAllowed {
			return fmt.Errorf("execb: agent descriptor %q does not allow the Role 2b caller", id)
		}
		decl, ok := h.declOf[id]
		if !ok {
			return fmt.Errorf("execb: agent descriptor %q has no bound capability (fail-fast)", id)
		}
		var shape wireschema.SchemaV2
		switch decl.Kind {
		case sdk.CapabilityReadOnly:
			rc, ok := h.readCaps[id]
			if !ok || d.Effect == connector.EffectDurableUncertain {
				return fmt.Errorf("execb: agent descriptor %q does not match a callable read capability", id)
			}
			shape = rc.toolShape
		case sdk.CapabilityMutatingEffect:
			bc, ok := h.caps[id]
			if !ok || d.Effect != connector.EffectDurableUncertain {
				return fmt.Errorf("execb: agent descriptor %q does not match a durable effect capability", id)
			}
			shape = bc.toolShape
		default:
			return fmt.Errorf("execb: agent descriptor %q has unsupported capability kind %d", id, decl.Kind)
		}
		if shape.Format != wireschema.SerializationVersionV2 {
			return fmt.Errorf("execb: agent descriptor %q has unsupported tool schema format %q", id, shape.Format)
		}
		if err := validateAgentRequestShape(shape.Root); err != nil {
			return fmt.Errorf("execb: agent descriptor %q request shape: %w", id, err)
		}
		d.Roles = append([]connector.CapRole(nil), d.Roles...)
		d.Targets = append([]string(nil), d.Targets...)
		d.Policy = append([]string(nil), d.Policy...)
		cp[id] = d
		schemas[id] = shape
	}
	h.agentDescs = cp
	h.agentSchemas = schemas
	return nil
}

func validateAgentRequestShape(n wireschema.NodeV2) error {
	if n.Nullable || n.Omittable || n.StringNums || n.Fixed || n.Len != 0 {
		return fmt.Errorf("schema modifiers nullable=%t omittable=%t stringNums=%t fixed=%t fixedLen=%d are not representable in the agent tool schema", n.Nullable, n.Omittable, n.StringNums, n.Fixed, n.Len)
	}
	if n.Kind == wireschema.KindMap || n.Kind == wireschema.KindAny || n.Kind == wireschema.KindOpaque {
		return fmt.Errorf("open JSON shape %q is not agent-callable", n.Kind)
	}
	if n.Kind == wireschema.KindObject {
		for _, f := range n.Fields {
			if err := validateAgentRequestShape(f); err != nil {
				return fmt.Errorf("field %q: %w", f.Name, err)
			}
		}
	}
	if n.Kind == wireschema.KindArray {
		if n.Fixed || n.Len != 0 {
			return fmt.Errorf("array shape is not representable in the agent tool schema")
		}
		if n.Elem == nil {
			return fmt.Errorf("array element shape missing")
		}
		return validateAgentRequestShape(*n.Elem)
	}
	if n.Kind != wireschema.KindObject && n.Kind != wireschema.KindString && n.Kind != wireschema.KindBool && n.Kind != wireschema.KindNumber {
		return fmt.Errorf("unsupported JSON shape %q", n.Kind)
	}
	return nil
}

func retrySafeAgentTools(def sdk.AgentDefinition, requested []string, descs map[string]connector.Descriptor) error {
	tools := def.Tools
	if len(requested) > 0 {
		tools = requested
	}
	allowed := make(map[string]struct{}, len(def.Tools))
	for _, id := range def.Tools {
		allowed[id] = struct{}{}
	}
	seen := make(map[string]struct{}, len(tools))
	for _, id := range tools {
		if _, ok := allowed[id]; !ok {
			return fmt.Errorf("execb: agent %q requested undeclared tool %q", def.Name, id)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("execb: agent %q requested duplicate tool %q", def.Name, id)
		}
		seen[id] = struct{}{}
		d, ok := descs[id]
		if !ok {
			return fmt.Errorf("execb: agent %q tool %q has no bound descriptor", def.Name, id)
		}
		if d.Effect == connector.EffectDurableUncertain {
			return fmt.Errorf("execb: durable agent tool %q is disabled in retryable Task/Item turns until model tool plans have record-once replay", id)
		}
	}
	return nil
}

// BindAgentDefinitions binds the Miniapp-owned agent identity and policy.
// Each listed tool must already have a valid descriptor and typed binding.
func BindAgentDefinitions(h *Host, defs []sdk.AgentDefinition) error {
	if h == nil {
		return fmt.Errorf("execb: host required")
	}
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	cp := make(map[string]sdk.AgentDefinition, len(defs))
	for _, def := range defs {
		if err := sdk.ValidateAgentDefinition(def); err != nil {
			return err
		}
		if _, exists := cp[def.Name]; exists {
			return fmt.Errorf("execb: duplicate agent definition %q", def.Name)
		}
		for _, id := range def.Tools {
			if _, ok := h.agentDescs[id]; !ok {
				return fmt.Errorf("execb: agent %q references unbound tool %q", def.Name, id)
			}
		}
		def.Tools = append([]string(nil), def.Tools...)
		cp[def.Name] = def
	}
	h.agentDefs = cp
	return nil
}

// SetAgentModelFactory overrides the turn's model factory (tests inject
// scripted fakes; production defaults to the env-keyed live model).
func (h *Host) SetAgentModelFactory(f agent.ModelFactory) {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	h.agentModel = f
}

func (h *Host) modelFactory() (agent.ModelFactory, bool) {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	return h.agentModel, h.agentModel != nil
}

func (h *Host) agentCatalog() map[string]connector.Descriptor {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	cp := make(map[string]connector.Descriptor, len(h.agentDescs))
	for id, d := range h.agentDescs {
		d.Roles = append([]connector.CapRole(nil), d.Roles...)
		d.Targets = append([]string(nil), d.Targets...)
		d.Policy = append([]string(nil), d.Policy...)
		cp[id] = d
	}
	return cp
}

func (h *Host) agentDefinition(name string) (sdk.AgentDefinition, bool) {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	d, ok := h.agentDefs[name]
	d.Tools = append([]string(nil), d.Tools...)
	return d, ok
}

func (h *Host) agentSchemaCatalog() map[string]wireschema.SchemaV2 {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	cp := make(map[string]wireschema.SchemaV2, len(h.agentSchemas))
	for id, shape := range h.agentSchemas {
		cp[id] = shape
	}
	return cp
}

// agentCall executes only retry-safe read tools. The Job/Item operation's
// durable identity is deliberately not carried into model-selected calls.
type agentCall struct {
	host      *Host
	binding   boundHandler
	tenant    string
	principal string
	turns     atomic.Uint64
}

// Execute implements agent.ToolExecutor for retry-safe reads. JSON args
// are validated against the bind-time wire schema and decoded through the
// typed capability request.
func (a *agentCall) Execute(ctx context.Context, _ agent.ExecContext, tool string, argsJSON string) (string, string, error) {
	if len(argsJSON) > agentMaxArgsBytes {
		return "", "", fmt.Errorf("execb: tool %q args %d bytes exceed bound %d", tool, len(argsJSON), agentMaxArgsBytes)
	}
	decl, ok := a.host.declOf[tool]
	if !ok {
		return "", "", fmt.Errorf("execb: tool %q not bound (fail-closed)", tool)
	}
	shape, ok := a.host.agentSchemaCatalog()[tool]
	if !ok {
		return "", "", fmt.Errorf("execb: tool %q has no bound request schema (fail-closed)", tool)
	}
	if err := validateAgentToolArgs(shape.Root, argsJSON, "$"); err != nil {
		return "", "", fmt.Errorf("execb: tool %q args: %w", tool, err)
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
		return "", "", fmt.Errorf("execb: durable agent tool %q is disabled in retryable Task/Item turns until model tool plans have record-once replay", tool)
	default:
		return "", "", fmt.Errorf("execb: tool %q kind %d not agent-callable", tool, decl.Kind)
	}
}

func validateAgentToolArgs(shape wireschema.NodeV2, raw, path string) error {
	dec := json.NewDecoder(bytes.NewBufferString(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return validateAgentJSONValue(shape, value, path)
}

func validateAgentJSONValue(shape wireschema.NodeV2, value any, path string) error {
	if value == nil {
		if shape.Nullable {
			return nil
		}
		return fmt.Errorf("%s must not be null", path)
	}
	switch shape.Kind {
	case wireschema.KindObject:
		object, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%s must be an object", path)
		}
		for _, field := range shape.Fields {
			fieldValue, exists := object[field.Name]
			fieldPath := path + "." + field.Name
			if !exists {
				if !field.Nullable {
					return fmt.Errorf("%s is required", fieldPath)
				}
				continue
			}
			if err := validateAgentJSONValue(field, fieldValue, fieldPath); err != nil {
				return err
			}
		}
	case wireschema.KindArray:
		array, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s must be an array", path)
		}
		if (shape.Fixed || shape.Len > 0) && len(array) != shape.Len {
			return fmt.Errorf("%s must contain exactly %d items", path, shape.Len)
		}
		if shape.Elem == nil {
			return fmt.Errorf("%s has no element schema", path)
		}
		for index, item := range array {
			if err := validateAgentJSONValue(*shape.Elem, item, fmt.Sprintf("%s[%d]", path, index)); err != nil {
				return err
			}
		}
	case wireschema.KindString:
		if _, ok := value.(string); !ok {
			return fmt.Errorf("%s must be a string", path)
		}
	case wireschema.KindBool:
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s must be a boolean", path)
		}
	case wireschema.KindNumber:
		if _, ok := value.(json.Number); !ok {
			return fmt.Errorf("%s must be a number", path)
		}
	default:
		return fmt.Errorf("%s has unsupported schema kind %q", path, shape.Kind)
	}
	return nil
}

// buildAgentEngine constructs a fresh per-turn model and binds the
// definition, descriptor catalog, operation Uses, and trusted identity.
// The Role 2b caller identity is explicit because these hooks are owned
// by execb; descriptors for other roles fail closed.
func (h *Host) buildAgentEngine(ctx context.Context, call *agentCall, def sdk.AgentDefinition, requestedTools []string, turnPrefix string) (*agent.Engine, error) {
	allowedUses := make(map[string]bool, len(call.binding.spec.uses))
	for _, ref := range call.binding.spec.uses {
		allowedUses[ref.ID] = true
	}
	toolIDs := def.Tools
	if len(requestedTools) > 0 {
		toolIDs = requestedTools
	}
	for _, id := range toolIDs {
		if !allowedUses[id] {
			return nil, fmt.Errorf("execb: agent %q tool %q is not in operation Uses", def.Name, id)
		}
	}
	descs := h.agentCatalog()
	if err := retrySafeAgentTools(def, requestedTools, descs); err != nil {
		return nil, err
	}
	var m agent.Model
	var err error
	if factory, custom := h.modelFactory(); custom {
		m, err = factory(ctx)
	} else {
		m, err = agent.ChatModelFromEnvModel(ctx, def.Model)
	}
	if err != nil {
		return nil, err
	}
	return agent.NewEngineWithToolSchemas(agent.Config{
		Model: m, Tools: call, Descriptors: descs, Agent: def,
		TurnPrefix: turnPrefix,
		Role:       connector.CapRole2b, Tenant: call.tenant, Principal: call.principal,
	}, h.agentSchemaCatalog())
}

// agentHookFuncs returns the sdk Agent/AgentStream hook pair bound to one
// invocation. The stream hook emits the terminal done chunk after the
// engine finishes, per the sdk contract.
func (h *Host) agentHookFuncs(ctx context.Context, op, tenant, principal string, perm authz.Permission, b boundHandler, key string, recordID *string) (func(string, sdk.AgentRequest) (sdk.AgentResult, error), func(string, sdk.AgentRequest, func(sdk.AgentChunk) error) error) {
	call := &agentCall{host: h, binding: b, tenant: tenant, principal: principal}
	turn := func(site string, req sdk.AgentRequest) (sdk.AgentResult, error) {
		def, ok := h.agentDefinition(req.Agent)
		if !ok {
			return sdk.AgentResult{}, fmt.Errorf("execb: unknown agent %q", req.Agent)
		}
		seq := call.turns.Add(1)
		eng, err := h.buildAgentEngine(ctx, call, def, req.Tools, strconv.FormatUint(seq, 10))
		if err != nil {
			return sdk.AgentResult{}, err
		}
		return eng.Turn(ctx, site, req)
	}
	stream := func(site string, req sdk.AgentRequest, emit func(sdk.AgentChunk) error) error {
		def, ok := h.agentDefinition(req.Agent)
		if !ok {
			return fmt.Errorf("execb: unknown agent %q", req.Agent)
		}
		seq := call.turns.Add(1)
		eng, err := h.buildAgentEngine(ctx, call, def, req.Tools, strconv.FormatUint(seq, 10))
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
