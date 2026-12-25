package sdk

import (
	"fmt"
	"time"
)

// Agent turn verbs (ADR-0024): the Miniapp-facing opt-in surface for the
// Studio Agent Runtime. A handler invokes ONE bounded agent turn; the
// runtime-bound hooks execute it through the Eino-backed engine in
// runtime/agent with descriptor-mediated tools. Shapes only — execution
// panics without the runtime, exactly like Load/Tx/Effect.

// Agent roles for conversation messages.
const (
	AgentRoleSystem    = "system"
	AgentRoleUser      = "user"
	AgentRoleAssistant = "assistant"
	AgentRoleTool      = "tool"
)

// Agent chunk kinds for streamed output.
const (
	AgentChunkText = "text"
	AgentChunkTool = "tool"
	AgentChunkDone = "done"
)

// AgentMessage is one conversation turn supplied or returned.
type AgentMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// ToolCallID/ToolName correlate tool-role messages with the
	// assistant call they answer (empty for other roles).
	ToolCallID string `json:"tool_call_id,omitempty"`
	ToolName   string `json:"tool_name,omitempty"`
}

// AgentRequest is one bounded agent turn.
type AgentRequest struct {
	// Agent names the Miniapp-declared agent (required).
	Agent string `json:"agent"`
	// Input is the user text for this turn. Required unless Messages
	// carries the turn content.
	Input string `json:"input,omitempty"`
	// Messages carries prior conversation context (oldest first).
	Messages []AgentMessage `json:"messages,omitempty"`
	// Tools names the Layer 2 capabilities the agent may call. Unknown
	// names fail closed at dispatch.
	Tools []string `json:"tools,omitempty"`
	// MaxTurns bounds model generations (<=0 selects the engine default).
	MaxTurns int `json:"max_turns,omitempty"`
	// MaxToolCalls bounds tool executions (<=0 selects the default).
	MaxToolCalls int `json:"max_tool_calls,omitempty"`
	// Timeout bounds the turn wall-clock (<=0 selects the default).
	Timeout time.Duration `json:"timeout,omitempty"`
}

// AgentToolCall records one mediated tool execution.
type AgentToolCall struct {
	Name   string `json:"name"`
	Args   string `json:"args"`
	Result string `json:"result"`
	// Routed is "inline" for bounded-sync capabilities and "durable"
	// for Layer 3-routed effects.
	Routed string `json:"routed"`
}

// AgentResult is the completed turn outcome.
type AgentResult struct {
	Text      string          `json:"text"`
	ToolCalls []AgentToolCall `json:"tool_calls,omitempty"`
	Turns     int             `json:"turns"`
}

// AgentChunk is one streamed unit of a turn.
type AgentChunk struct {
	Kind string         `json:"kind"`
	Text string         `json:"text,omitempty"`
	Tool *AgentToolCall `json:"tool,omitempty"`
}

func validateAgentRequest(site string, req AgentRequest) {
	if site == "" {
		panic("sdk: agent turn requires a site")
	}
	if req.Agent == "" {
		panic("sdk: agent turn requires an agent name")
	}
	if req.Input == "" && len(req.Messages) == 0 {
		panic("sdk: agent turn requires input or messages")
	}
	if req.MaxTurns < 0 || req.MaxToolCalls < 0 || req.Timeout < 0 {
		panic("sdk: agent turn bounds must be >= 0")
	}
	for _, m := range req.Messages {
		switch m.Role {
		case AgentRoleSystem, AgentRoleUser, AgentRoleAssistant, AgentRoleTool:
		default:
			panic(fmt.Sprintf("sdk: agent message role %q invalid", m.Role))
		}
	}
}

// AgentTurn runs one bounded agent turn to completion.
func AgentTurn(ctx any, site string, req AgentRequest) (AgentResult, error) {
	h := hooksOf(ctx, "AgentTurn")
	if h.Agent == nil {
		panic("sdk: AgentTurn requires an executor-bound Task, Item, or Run (unhosted agent turn refused)")
	}
	validateAgentRequest(site, req)
	return h.Agent(site, req)
}

// AgentTurnStream runs one bounded turn, emitting chunks until done. The
// terminal chunk has Kind AgentChunkDone; hook errors abort the stream.
func AgentTurnStream(ctx any, site string, req AgentRequest, emit func(AgentChunk) error) error {
	h := hooksOf(ctx, "AgentTurnStream")
	if h.AgentStream == nil {
		panic("sdk: AgentTurnStream requires an executor-bound Task, Item, or Run (unhosted agent turn refused)")
	}
	if emit == nil {
		panic("sdk: AgentTurnStream requires an emit function")
	}
	validateAgentRequest(site, req)
	return h.AgentStream(site, req, emit)
}
