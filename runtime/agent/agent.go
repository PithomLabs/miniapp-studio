// Package agent is the Studio Agent Runtime engine (ADR-0024): the
// Eino-backed implementation behind the sdk agent verbs. It owns the
// agent execution loop, model interaction, descriptor-mediated tool
// dispatch, bounded execution, and event mapping. Eino is an
// engine-internal detail: no other runtime package imports it
// (eino_boundary_test.go), and Miniapp code never sees it.
package agent

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cloudwego/eino/adk"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"github.com/PithomLabs/miniapp-studio/connector"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// Engine defaults (overridable per request when > 0).
const (
	DefaultMaxTurns     = 20
	DefaultMaxToolCalls = 20
	DefaultTimeout      = 120 * time.Second
)

// ExecContext carries the trusted invocation identity for one tool call.
type ExecContext struct {
	Tenant    string
	Principal string
	Site      string
}

// ToolExecutor runs one mediated tool. It returns the result payload and
// how the call routed ("inline" or "durable"). Authorization, budgets,
// and journaling are the executor's responsibility; the engine gates
// unknown tools, roles, and effect classes before calling it.
type ToolExecutor interface {
	Execute(ctx context.Context, exec ExecContext, tool string, argsJSON string) (resultJSON string, routed string, err error)
}

// Config builds an Engine. Descriptors is the tool catalog: every name a
// turn may call must resolve here or the turn fails closed before the
// first model call.
type Config struct {
	Model       Model
	Tools       ToolExecutor
	Descriptors map[string]connector.Descriptor
	Role        connector.CapRole
	Tenant      string
	Principal   string

	MaxTurns     int
	MaxToolCalls int
	Timeout      time.Duration
}

// Engine executes bounded agent turns for one tenant/principal. It is
// stateless across turns (conversation state travels in the request)
// and safe for concurrent use.
type Engine struct {
	model        Model
	tools        ToolExecutor
	descs        map[string]connector.Descriptor
	role         connector.CapRole
	tenant       string
	principal    string
	maxTurns     int
	maxToolCalls int
	timeout      time.Duration
}

// NewEngine validates the config and catalog. Every descriptor must pass
// connector validation: an unverifiable catalog fails the engine, not
// the turn.
func NewEngine(cfg Config) (*Engine, error) {
	if cfg.Model == nil {
		return nil, fmt.Errorf("agent: model required")
	}
	if cfg.Tools == nil {
		return nil, fmt.Errorf("agent: tool executor required")
	}
	if cfg.Tenant == "" || cfg.Principal == "" {
		return nil, fmt.Errorf("agent: tenant and principal required")
	}
	if cfg.Role == "" {
		return nil, fmt.Errorf("agent: caller role required")
	}
	for name, d := range cfg.Descriptors {
		if err := d.Validate(); err != nil {
			return nil, fmt.Errorf("agent: descriptor %q: %w", name, err)
		}
	}
	e := &Engine{
		model: cfg.Model, tools: cfg.Tools, descs: cfg.Descriptors,
		role: cfg.Role, tenant: cfg.Tenant, principal: cfg.Principal,
		maxTurns: cfg.MaxTurns, maxToolCalls: cfg.MaxToolCalls, timeout: cfg.Timeout,
	}
	if e.maxTurns <= 0 {
		e.maxTurns = DefaultMaxTurns
	}
	if e.maxToolCalls <= 0 {
		e.maxToolCalls = DefaultMaxToolCalls
	}
	if e.timeout <= 0 {
		e.timeout = DefaultTimeout
	}
	return e, nil
}

// turnState collects one turn's outcome across model and tool events.
type turnState struct {
	mu          sync.Mutex
	text        strings.Builder
	calls       []sdk.AgentToolCall
	toolRuns    atomic.Int32
	generations atomic.Int32
	maxCalls    int
	emit        func(sdk.AgentChunk) error
	emitErr     atomic.Value // error, sticky
}

// countingModel wraps a Model and counts generations (Generate +
// Stream calls) into one turn's counter, so Turns reports model
// iterations — the unit MaxTurns budgets — instead of tool calls + 1.
type countingModel struct {
	Model
	n *atomic.Int32
}

func (m *countingModel) Generate(ctx context.Context, msgs []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
	m.n.Add(1)
	return m.Model.Generate(ctx, msgs, opts...)
}

func (m *countingModel) Stream(ctx context.Context, msgs []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
	m.n.Add(1)
	return m.Model.Stream(ctx, msgs, opts...)
}

func (m *countingModel) WithTools(tools []*schema.ToolInfo) (Model, error) {
	inner, err := m.Model.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &countingModel{Model: inner, n: m.n}, nil
}

// allowTool admits one tool execution under the turn budget.
func (s *turnState) allowTool() bool {
	return s.toolRuns.Add(1) <= int32(s.maxCalls)
}

func (s *turnState) addText(t string) {
	s.mu.Lock()
	s.text.WriteString(t)
	s.mu.Unlock()
}

func (s *turnState) addCall(c sdk.AgentToolCall) {
	s.mu.Lock()
	s.calls = append(s.calls, c)
	s.mu.Unlock()
	if s.emit != nil {
		if err := s.emit(sdk.AgentChunk{Kind: sdk.AgentChunkTool, Tool: &sdk.AgentToolCall{
			Name: c.Name, Args: c.Args, Result: c.Result, Routed: c.Routed,
		}}); err != nil {
			s.emitErr.CompareAndSwap(nil, err)
		}
	}
}

func (s *turnState) result() sdk.AgentResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := sdk.AgentResult{Text: s.text.String(), Turns: int(s.generations.Load())}
	out.ToolCalls = append([]sdk.AgentToolCall(nil), s.calls...)
	return out
}

// toModelMessages converts history + input to model messages.
func toModelMessages(req sdk.AgentRequest) ([]*schema.Message, error) {
	var out []*schema.Message
	for i, m := range req.Messages {
		var role schema.RoleType
		switch m.Role {
		case sdk.AgentRoleSystem:
			role = schema.System
		case sdk.AgentRoleUser:
			role = schema.User
		case sdk.AgentRoleAssistant:
			role = schema.Assistant
		case sdk.AgentRoleTool:
			role = schema.Tool
		default:
			return nil, fmt.Errorf("agent: message %d role %q invalid", i, m.Role)
		}
		out = append(out, &schema.Message{
			Role: role, Content: m.Content,
			ToolCallID: m.ToolCallID, ToolName: m.ToolName,
		})
	}
	if req.Input != "" {
		out = append(out, &schema.Message{Role: schema.User, Content: req.Input})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("agent: turn requires input or messages")
	}
	return out, nil
}

// buildTools resolves names through the descriptor gate and wraps each in
// an Eino tool. Unknown names fail the turn before any model call.
func (e *Engine) buildTools(names []string, st *turnState, exec ExecContext) ([]tool.BaseTool, error) {
	var out []tool.BaseTool
	for _, name := range names {
		d, err := gateTool(e.descs, e.role, name)
		if err != nil {
			return nil, err
		}
		out = append(out, &einoTool{engine: e, state: st, exec: exec, name: name, desc: d})
	}
	return out, nil
}

func (e *Engine) runAgent(ctx context.Context, site string, req sdk.AgentRequest, streaming bool, emit func(sdk.AgentChunk) error) (sdk.AgentResult, error) {
	var zero sdk.AgentResult
	timeout := e.timeout
	if req.Timeout > 0 {
		timeout = req.Timeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	maxTurns := e.maxTurns
	if req.MaxTurns > 0 {
		maxTurns = req.MaxTurns
	}
	maxCalls := e.maxToolCalls
	if req.MaxToolCalls > 0 {
		maxCalls = req.MaxToolCalls
	}

	st := &turnState{emit: emit, maxCalls: maxCalls}
	exec := ExecContext{Tenant: e.tenant, Principal: e.principal, Site: site}
	etools, err := e.buildTools(req.Tools, st, exec)
	if err != nil {
		return zero, err
	}

	msgs, err := toModelMessages(req)
	if err != nil {
		return zero, err
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Model: &countingModel{Model: e.model, n: &st.generations},
		ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{
			Tools: etools,
			UnknownToolsHandler: func(_ context.Context, name, _ string) (string, error) {
				return "", fmt.Errorf("agent: denied: unknown tool %q", name)
			},
		}},
		MaxIterations: maxTurns,
	})
	if err != nil {
		return zero, fmt.Errorf("agent: build: %w", err)
	}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent, EnableStreaming: streaming})
	iter := runner.Run(ctx, msgs)
	for {
		ev, ok := iter.Next()
		if !ok {
			break
		}
		if ev.Err != nil {
			return zero, fmt.Errorf("agent: run: %w", ev.Err)
		}
		msg, _, merr := adk.TypedGetMessage(ev)
		if merr != nil || msg == nil {
			continue
		}
		if msg.Role == schema.Assistant && msg.Content != "" && len(msg.ToolCalls) == 0 {
			st.addText(msg.Content)
			if emit != nil {
				if err := emit(sdk.AgentChunk{Kind: sdk.AgentChunkText, Text: msg.Content}); err != nil {
					return zero, err
				}
			}
		}
	}
	if v := st.emitErr.Load(); v != nil {
		return zero, v.(error)
	}
	return st.result(), nil
}

// Turn runs one bounded turn to completion.
func (e *Engine) Turn(ctx context.Context, site string, req sdk.AgentRequest) (sdk.AgentResult, error) {
	if site == "" {
		return sdk.AgentResult{}, fmt.Errorf("agent: turn requires a site")
	}
	if req.Agent == "" {
		return sdk.AgentResult{}, fmt.Errorf("agent: turn requires an agent name")
	}
	return e.runAgent(ctx, site, req, false, nil)
}

// TurnStream runs one bounded turn, emitting text and tool chunks. The
// caller emits the terminal done chunk after a nil return.
func (e *Engine) TurnStream(ctx context.Context, site string, req sdk.AgentRequest, emit func(sdk.AgentChunk) error) error {
	if site == "" {
		return fmt.Errorf("agent: turn requires a site")
	}
	if req.Agent == "" {
		return fmt.Errorf("agent: turn requires an agent name")
	}
	if emit == nil {
		return fmt.Errorf("agent: stream requires an emit function")
	}
	_, err := e.runAgent(ctx, site, req, true, emit)
	return err
}
