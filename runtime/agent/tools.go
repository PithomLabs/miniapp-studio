package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"github.com/PithomLabs/miniapp-studio/connector"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// gateTool resolves a tool name through Layer 2 descriptors and enforces
// the role and effect-class boundary. Unknown names, disallowed roles,
// and non-routable classes fail closed before any execution.
func gateTool(descs map[string]connector.Descriptor, role connector.CapRole, name string) (connector.Descriptor, error) {
	var zero connector.Descriptor
	d, ok := descs[name]
	if !ok {
		return zero, fmt.Errorf("agent: denied: unknown tool %q", name)
	}
	allowed := false
	for _, r := range d.Roles {
		if r == role {
			allowed = true
			break
		}
	}
	if !allowed {
		return zero, fmt.Errorf("agent: denied: role %q may not call %q", role, name)
	}
	switch d.Effect {
	case connector.EffectPureLocal, connector.EffectBoundedSync,
		connector.EffectReadOnlyExternal, connector.EffectDurableUncertain:
		return d, nil
	default:
		return zero, fmt.Errorf("agent: denied: tool %q effect class %q not routable", name, d.Effect)
	}
}

// einoTool adapts one gated descriptor to Eino's InvokableTool. Every Run
// re-checks cancellation and the turn's tool budget, then delegates to
// the engine's ToolExecutor (authorization and journaling live there).
type einoTool struct {
	engine *Engine
	state  *turnState
	exec   ExecContext
	name   string
	desc   connector.Descriptor
	params map[string]*schema.ParameterInfo
}

func (t *einoTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: t.name, Desc: t.desc.Purpose,
		ParamsOneOf: schema.NewParamsOneOfByParams(t.params),
	}, nil
}

func (t *einoTool) Run(ctx context.Context, argsJSON string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !t.state.allowTool() {
		return "", fmt.Errorf("agent: tool budget exhausted at %d calls", t.state.maxCalls)
	}
	if len(argsJSON) > sdk.MaxAgentToolArgsBytes {
		return "", fmt.Errorf("agent: tool %q arguments exceed byte bound %d", t.name, sdk.MaxAgentToolArgsBytes)
	}
	exec := t.exec
	exec.CallID = fmt.Sprintf("%s-%d", exec.CallPrefix, t.state.callID.Add(1))
	result, routed, err := t.engine.tools.Execute(ctx, exec, t.name, argsJSON)
	if err != nil {
		return "", err
	}
	if err := t.state.addCall(sdk.AgentToolCall{Name: t.name, Args: argsJSON, Result: result, Routed: routed}); err != nil {
		return "", err
	}
	return result, nil
}

// InvokableRun implements tool.InvokableTool.
func (t *einoTool) InvokableRun(ctx context.Context, argsJSON string, _ ...tool.Option) (string, error) {
	return t.Run(ctx, argsJSON)
}
