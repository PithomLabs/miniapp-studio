// Package agent is the Studio Agent Runtime engine (ADR-0024): the
// Eino-backed implementation behind the sdk agent verbs. It owns the
// agent execution loop, model interaction, descriptor-mediated tool
// dispatch, bounded execution, and event mapping. Eino is an
// engine-internal detail: no other runtime package imports it
// (eino_boundary_test.go), and Miniapp code never sees it.
package agent

import (
	"context"
	"encoding/json"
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
	"github.com/PithomLabs/miniapp-studio/wireschema"
)

// Engine defaults. Definitions and requests may lower these values;
// the SDK ceilings are enforced at construction and turn admission.
const (
	DefaultMaxTurns     = 20
	DefaultMaxToolCalls = 20
	DefaultTimeout      = 120 * time.Second
)

// ExecContext carries the trusted invocation identity for one tool call.
type ExecContext struct {
	Tenant     string
	Principal  string
	Site       string
	Agent      string
	CallID     string
	CallPrefix string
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
	Agent       sdk.AgentDefinition
	Schemas     map[string]wireschema.Schema
	TurnPrefix  string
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
	agent        sdk.AgentDefinition
	schemas      map[string]wireschema.SchemaV2
	turnPrefix   string
}

// NewEngine validates the config and catalog. Every descriptor must pass
// connector validation: an unverifiable catalog fails the engine, not
// the turn.
func NewEngine(cfg Config) (*Engine, error) {
	if len(cfg.Schemas) != 0 {
		return nil, fmt.Errorf("agent: legacy json/v1 tool schemas cannot establish required versus omittable fields; use NewEngineWithToolSchemas and wireschema.OfV2")
	}
	return newEngine(cfg, nil)
}

// NewEngineWithToolSchemas constructs an engine using the separate,
// versioned tool-shape representation. The existing Config and Node APIs
// remain unchanged for source and persisted-wire compatibility.
func NewEngineWithToolSchemas(cfg Config, schemas map[string]wireschema.SchemaV2) (*Engine, error) {
	return newEngine(cfg, schemas)
}

func newEngine(cfg Config, toolSchemas map[string]wireschema.SchemaV2) (*Engine, error) {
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
	if err := sdk.ValidateAgentDefinition(cfg.Agent); err != nil {
		return nil, fmt.Errorf("agent: %w", err)
	}
	if cfg.TurnPrefix == "" {
		return nil, fmt.Errorf("agent: turn identity required")
	}
	if cfg.MaxTurns > sdk.MaxAgentTurns || cfg.MaxToolCalls > sdk.MaxAgentToolCalls || cfg.Timeout > sdk.MaxAgentTimeout {
		return nil, fmt.Errorf("agent: engine bounds exceed runtime ceilings")
	}
	for name, d := range cfg.Descriptors {
		if d.ID != name {
			return nil, fmt.Errorf("agent: descriptor key %q does not match ID %q", name, d.ID)
		}
		if err := d.Validate(); err != nil {
			return nil, fmt.Errorf("agent: descriptor %q: %w", name, err)
		}
	}
	for _, name := range cfg.Agent.Tools {
		if _, ok := cfg.Descriptors[name]; !ok {
			return nil, fmt.Errorf("agent: declared tool %q has no descriptor", name)
		}
		shape, ok := toolSchemas[name]
		if !ok {
			return nil, fmt.Errorf("agent: declared tool %q has no bound request schema", name)
		}
		if _, err := toolParams(shape); err != nil {
			return nil, fmt.Errorf("agent: declared tool %q schema: %w", name, err)
		}
	}
	descs := make(map[string]connector.Descriptor, len(cfg.Descriptors))
	for name, d := range cfg.Descriptors {
		d.Roles = append([]connector.CapRole(nil), d.Roles...)
		d.Targets = append([]string(nil), d.Targets...)
		d.Policy = append([]string(nil), d.Policy...)
		descs[name] = d
	}
	schemas := make(map[string]wireschema.SchemaV2, len(toolSchemas))
	for name, s := range toolSchemas {
		schemas[name] = cloneSchema(s)
	}
	definition := cfg.Agent
	definition.Tools = append([]string(nil), cfg.Agent.Tools...)
	e := &Engine{
		model: cfg.Model, tools: cfg.Tools, descs: descs,
		role: cfg.Role, tenant: cfg.Tenant, principal: cfg.Principal,
		maxTurns: cfg.MaxTurns, maxToolCalls: cfg.MaxToolCalls, timeout: cfg.Timeout,
		agent: definition, schemas: schemas, turnPrefix: cfg.TurnPrefix,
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

func cloneSchema(s wireschema.SchemaV2) wireschema.SchemaV2 {
	var cloneNode func(wireschema.NodeV2) wireschema.NodeV2
	cloneNode = func(n wireschema.NodeV2) wireschema.NodeV2 {
		out := n
		out.Fields = make([]wireschema.NodeV2, len(n.Fields))
		for i, field := range n.Fields {
			out.Fields[i] = cloneNode(field)
		}
		if n.Elem != nil {
			elem := cloneNode(*n.Elem)
			out.Elem = &elem
		}
		return out
	}
	s.Root = cloneNode(s.Root)
	return s
}

// turnState collects one turn's outcome across model and tool events.
type turnState struct {
	mu          sync.Mutex
	emitMu      sync.Mutex
	text        strings.Builder
	calls       []sdk.AgentToolCall
	toolRuns    atomic.Int32
	callID      atomic.Int32
	generations atomic.Int32
	maxCalls    int
	emit        func(sdk.AgentChunk) error
	emitErr     error // sticky; protected by emitMu
}

// countingModel wraps a Model and counts generations (Generate +
// Stream calls) into one turn's counter, so Turns reports model
// iterations — the unit MaxTurns budgets — instead of tool calls + 1.
type countingModel struct {
	Model
	n         *atomic.Int32
	maxTokens int
}

func (m *countingModel) Generate(ctx context.Context, msgs []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
	if size := modelInputBytes(msgs); size > sdk.MaxAgentPromptBytes {
		return nil, fmt.Errorf("agent: model input %d bytes exceeds bound %d", size, sdk.MaxAgentPromptBytes)
	}
	m.n.Add(1)
	return m.Model.Generate(ctx, msgs, append(opts, einomodel.WithMaxTokens(m.maxTokens))...)
}

func (m *countingModel) Stream(ctx context.Context, msgs []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
	if size := modelInputBytes(msgs); size > sdk.MaxAgentPromptBytes {
		return nil, fmt.Errorf("agent: model input %d bytes exceeds bound %d", size, sdk.MaxAgentPromptBytes)
	}
	m.n.Add(1)
	return m.Model.Stream(ctx, msgs, append(opts, einomodel.WithMaxTokens(m.maxTokens))...)
}

func modelInputBytes(msgs []*schema.Message) int {
	n := 0
	for _, msg := range msgs {
		if msg == nil {
			continue
		}
		n += len(msg.Content) + len(msg.ToolCallID) + len(msg.ToolName)
		for _, call := range msg.ToolCalls {
			n += len(call.ID) + len(call.Function.Name) + len(call.Function.Arguments)
		}
	}
	return n
}

func (m *countingModel) WithTools(tools []*schema.ToolInfo) (Model, error) {
	inner, err := m.Model.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &countingModel{Model: inner, n: m.n, maxTokens: m.maxTokens}, nil
}

// allowTool budgets attempts, including denied and malformed attempts:
// the model generation and argument-validation work already consumed cost.
func (s *turnState) allowTool() bool {
	return s.toolRuns.Add(1) <= int32(s.maxCalls)
}

func (s *turnState) addText(t string) {
	s.mu.Lock()
	s.text.WriteString(t)
	s.mu.Unlock()
}

func (s *turnState) addCall(c sdk.AgentToolCall) error {
	s.mu.Lock()
	s.calls = append(s.calls, c)
	s.mu.Unlock()
	if s.emit != nil {
		if err := s.emitChunk(sdk.AgentChunk{Kind: sdk.AgentChunkTool, Tool: &sdk.AgentToolCall{
			Name: c.Name, Args: c.Args, Result: c.Result, Routed: c.Routed,
		}}); err != nil {
			return err
		}
	}
	return nil
}

func (s *turnState) emitChunk(c sdk.AgentChunk) error {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()
	if s.emitErr != nil {
		return s.emitErr
	}
	if s.emit == nil {
		return nil
	}
	if err := s.emit(c); err != nil {
		s.emitErr = err
		return err
	}
	return nil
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
			return nil, fmt.Errorf("agent: system messages come from the bound agent definition")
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
	schemaBytes := 0
	for _, name := range names {
		d, err := gateTool(e.descs, e.role, name)
		if err != nil {
			return nil, err
		}
		shape, ok := e.schemas[name]
		if !ok {
			return nil, fmt.Errorf("agent: tool %q has no bound request schema", name)
		}
		rawShape, err := json.Marshal(shape)
		if err != nil {
			return nil, fmt.Errorf("agent: tool %q schema encode: %w", name, err)
		}
		schemaBytes += len(rawShape)
		if schemaBytes > sdk.MaxAgentPromptBytes {
			return nil, fmt.Errorf("agent: declared tool schemas exceed byte bound")
		}
		params, err := toolParams(shape)
		if err != nil {
			return nil, fmt.Errorf("agent: tool %q schema: %w", name, err)
		}
		out = append(out, &einoTool{engine: e, state: st, exec: exec, name: name, desc: d, params: params})
	}
	return out, nil
}

func (e *Engine) runAgent(ctx context.Context, site string, req sdk.AgentRequest, streaming bool, emit func(sdk.AgentChunk) error) (sdk.AgentResult, error) {
	var zero sdk.AgentResult
	if req.Agent != e.agent.Name {
		return zero, fmt.Errorf("agent: unknown or mismatched agent %q", req.Agent)
	}
	if err := validateRequest(req, e.agent); err != nil {
		return zero, err
	}
	names, err := selectedTools(e.agent.Tools, req.Tools)
	if err != nil {
		return zero, err
	}
	timeout := effectiveAgentTimeout(e.timeout, e.agent.Timeout, req.Timeout)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	maxTurns := e.maxTurns
	if e.agent.MaxTurns > 0 {
		maxTurns = min(maxTurns, e.agent.MaxTurns)
	}
	if req.MaxTurns > 0 {
		maxTurns = min(maxTurns, req.MaxTurns)
	}
	maxCalls := e.maxToolCalls
	if e.agent.MaxToolCalls > 0 {
		maxCalls = min(maxCalls, e.agent.MaxToolCalls)
	}
	if req.MaxToolCalls > 0 {
		maxCalls = min(maxCalls, req.MaxToolCalls)
	}
	maxTokens := e.agent.MaxOutputTokens
	if maxTokens <= 0 {
		maxTokens = sdk.DefaultAgentOutputTokens
	}

	st := &turnState{emit: emit, maxCalls: maxCalls}
	exec := ExecContext{Tenant: e.tenant, Principal: e.principal, Site: site, Agent: e.agent.Name, CallPrefix: e.turnPrefix}
	etools, err := e.buildTools(names, st, exec)
	if err != nil {
		return zero, err
	}

	msgs, err := toModelMessages(req)
	if err != nil {
		return zero, err
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Instruction: e.agent.SystemPrompt,
		Model:       &countingModel{Model: e.model, n: &st.generations, maxTokens: maxTokens},
		ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{
			Tools: etools, ExecuteSequentially: true,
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
		if msg.Role == schema.Assistant && msg.Content != "" {
			st.addText(msg.Content)
			if emit != nil {
				if err := st.emitChunk(sdk.AgentChunk{Kind: sdk.AgentChunkText, Text: msg.Content}); err != nil {
					return zero, err
				}
			}
		}
	}
	if err := st.emitError(); err != nil {
		return zero, err
	}
	return st.result(), nil
}

func effectiveAgentTimeout(bounds ...time.Duration) time.Duration {
	var effective time.Duration
	for _, bound := range bounds {
		if bound <= 0 {
			continue
		}
		if effective == 0 || bound < effective {
			effective = bound
		}
	}
	return effective
}

func (s *turnState) emitError() error {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()
	return s.emitErr
}

func validateRequest(req sdk.AgentRequest, def sdk.AgentDefinition) error {
	if req.Input == "" && len(req.Messages) == 0 {
		return fmt.Errorf("agent: turn requires input or messages")
	}
	if req.MaxTurns < 0 || req.MaxToolCalls < 0 || req.Timeout < 0 || req.MaxTurns > sdk.MaxAgentTurns || req.MaxToolCalls > sdk.MaxAgentToolCalls || req.Timeout > sdk.MaxAgentTimeout {
		return fmt.Errorf("agent: request bounds exceed runtime ceilings")
	}
	if len(req.Messages) > sdk.MaxAgentMessages {
		return fmt.Errorf("agent: message count exceeds bound %d", sdk.MaxAgentMessages)
	}
	bytes := len(req.Input) + len(def.SystemPrompt)
	if len(req.Input) > sdk.MaxAgentMessageBytes {
		return fmt.Errorf("agent: input exceeds message bound %d", sdk.MaxAgentMessageBytes)
	}
	for i, m := range req.Messages {
		if len(m.Content) > sdk.MaxAgentMessageBytes || len(m.ToolCallID) > 256 || len(m.ToolName) > 256 {
			return fmt.Errorf("agent: message %d field exceeds bound", i)
		}
		if m.Role == sdk.AgentRoleSystem {
			return fmt.Errorf("agent: system messages come from the bound agent definition")
		}
		bytes += len(m.Content) + len(m.ToolCallID) + len(m.ToolName)
	}
	if bytes > sdk.MaxAgentPromptBytes {
		return fmt.Errorf("agent: prompt exceeds byte bound %d", sdk.MaxAgentPromptBytes)
	}
	if len(req.Tools) > sdk.MaxAgentToolCalls {
		return fmt.Errorf("agent: requested tool count exceeds bound")
	}
	return nil
}

func selectedTools(allowed, requested []string) ([]string, error) {
	if len(requested) == 0 {
		return append([]string(nil), allowed...), nil
	}
	permitted := make(map[string]bool, len(allowed))
	for _, name := range allowed {
		permitted[name] = true
	}
	seen := make(map[string]bool, len(requested))
	for _, name := range requested {
		if !permitted[name] {
			return nil, fmt.Errorf("agent: tool %q is outside the declared tool policy", name)
		}
		if seen[name] {
			return nil, fmt.Errorf("agent: duplicate requested tool %q", name)
		}
		seen[name] = true
	}
	return append([]string(nil), requested...), nil
}

func toolParams(s wireschema.SchemaV2) (map[string]*schema.ParameterInfo, error) {
	if s.Format != wireschema.SerializationVersionV2 || s.Root.Kind != wireschema.KindObject {
		return nil, fmt.Errorf("request must have an object schema")
	}
	if err := wireschema.ValidateV2(s); err != nil {
		return nil, fmt.Errorf("request schema invalid: %w", err)
	}
	if err := checkToolModifiers(s.Root); err != nil {
		return nil, fmt.Errorf("request schema: %w", err)
	}
	params := make(map[string]*schema.ParameterInfo, len(s.Root.Fields))
	for _, f := range s.Root.Fields {
		p, err := parameterInfo(f)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", f.Name, err)
		}
		params[f.Name] = p
	}
	return params, nil
}

func checkToolModifiers(n wireschema.NodeV2) error {
	if n.Nullable || n.Omittable || n.StringNums || n.Fixed || n.Len != 0 {
		return fmt.Errorf("schema modifiers nullable=%t omittable=%t stringNums=%t fixed=%t fixedLen=%d are not representable in the agent tool schema", n.Nullable, n.Omittable, n.StringNums, n.Fixed, n.Len)
	}
	return nil
}

func parameterInfo(n wireschema.NodeV2) (*schema.ParameterInfo, error) {
	if err := checkToolModifiers(n); err != nil {
		return nil, err
	}
	p := &schema.ParameterInfo{Required: !n.Nullable && !n.Omittable}
	switch n.Kind {
	case wireschema.KindString:
		p.Type = schema.String
	case wireschema.KindBool:
		p.Type = schema.Boolean
	case wireschema.KindNumber:
		p.Type = schema.Number
	case wireschema.KindObject:
		p.Type = schema.Object
		p.SubParams = make(map[string]*schema.ParameterInfo, len(n.Fields))
		for _, f := range n.Fields {
			v, err := parameterInfo(f)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", f.Name, err)
			}
			p.SubParams[f.Name] = v
		}
	case wireschema.KindArray:
		if n.Elem == nil {
			return nil, fmt.Errorf("array element shape missing")
		}
		p.Type = schema.Array
		v, err := parameterInfo(*n.Elem)
		if err != nil {
			return nil, err
		}
		p.ElemInfo = v
	default:
		return nil, fmt.Errorf("unsupported request shape %q", n.Kind)
	}
	return p, nil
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
