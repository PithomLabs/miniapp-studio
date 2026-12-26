package sdk

import (
	"fmt"
	"strings"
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

// AgentDefinition is the Miniapp-owned policy for one runtime agent. The
// runtime resolves AgentRequest.Agent only against definitions bound by the
// Host. Model is an optional model name within the host-selected provider;
// it never selects a provider or credential. Tools is the maximum capability
// set for the agent. Per-request Tools may narrow this set, never widen it.
type AgentDefinition struct {
	Name            string        `json:"name"`
	SystemPrompt    string        `json:"system_prompt"`
	Model           string        `json:"model,omitempty"`
	Tools           []string      `json:"tools"`
	MaxTurns        int           `json:"max_turns,omitempty"`
	MaxToolCalls    int           `json:"max_tool_calls,omitempty"`
	Timeout         time.Duration `json:"timeout,omitempty"`
	MaxOutputTokens int           `json:"max_output_tokens,omitempty"`
}

// Agent execution ceilings apply even when an agent definition or request
// asks for a larger value. Prompt limits are checked before contacting a
// model provider.
const (
	MaxAgentTurns            = 100
	MaxAgentToolCalls        = 100
	MaxAgentTimeout          = 10 * time.Minute
	MaxAgentOutputTokens     = 8192
	DefaultAgentOutputTokens = 2048
	MaxAgentMessages         = 128
	MaxAgentMessageBytes     = 64 << 10
	MaxAgentToolArgsBytes    = 64 << 10
	MaxAgentPromptBytes      = 256 << 10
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
	// Tools may narrow the bound agent's capability set. They cannot add
	// tools that the Miniapp did not declare for this agent.
	Tools []string `json:"tools,omitempty"`
	// MaxTurns may lower the bound agent's generation limit.
	MaxTurns int `json:"max_turns,omitempty"`
	// MaxToolCalls may lower the bound agent's attempt limit. Denied and
	// malformed attempts count because the model already spent tokens.
	MaxToolCalls int `json:"max_tool_calls,omitempty"`
	// Timeout may lower the bound agent's wall-clock limit.
	Timeout time.Duration `json:"timeout,omitempty"`
}

// ValidateAgentDefinition checks static Miniapp-owned agent policy.
func ValidateAgentDefinition(def AgentDefinition) error {
	if strings.TrimSpace(def.Name) == "" || strings.TrimSpace(def.Name) != def.Name || len(def.Name) > 128 {
		return fmt.Errorf("sdk: agent definition requires a name")
	}
	if strings.TrimSpace(def.SystemPrompt) == "" {
		return fmt.Errorf("sdk: agent %q requires a system prompt", def.Name)
	}
	if len(def.SystemPrompt) > MaxAgentMessageBytes || len(def.Model) > 256 || len(def.Tools) > MaxAgentToolCalls {
		return fmt.Errorf("sdk: agent %q definition exceeds size bounds", def.Name)
	}
	if def.MaxTurns < 0 || def.MaxTurns > MaxAgentTurns ||
		def.MaxToolCalls < 0 || def.MaxToolCalls > MaxAgentToolCalls ||
		def.Timeout < 0 || def.Timeout > MaxAgentTimeout ||
		def.MaxOutputTokens < 0 || def.MaxOutputTokens > MaxAgentOutputTokens {
		return fmt.Errorf("sdk: agent %q bounds exceed runtime ceilings", def.Name)
	}
	seen := make(map[string]bool, len(def.Tools))
	for _, name := range def.Tools {
		if strings.TrimSpace(name) == "" || seen[name] {
			return fmt.Errorf("sdk: agent %q has an empty or duplicate tool name", def.Name)
		}
		seen[name] = true
	}
	return nil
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
	if len(req.Agent) > 128 {
		panic("sdk: agent name exceeds runtime bound")
	}
	if req.Input == "" && len(req.Messages) == 0 {
		panic("sdk: agent turn requires input or messages")
	}
	if req.MaxTurns < 0 || req.MaxToolCalls < 0 || req.Timeout < 0 {
		panic("sdk: agent turn bounds must be >= 0")
	}
	if req.MaxTurns > MaxAgentTurns || req.MaxToolCalls > MaxAgentToolCalls || req.Timeout > MaxAgentTimeout {
		panic("sdk: agent turn bounds exceed runtime ceilings")
	}
	if len(req.Messages) > MaxAgentMessages {
		panic("sdk: agent message count exceeds runtime bound")
	}
	promptBytes := len(req.Input)
	if len(req.Input) > MaxAgentMessageBytes {
		panic("sdk: agent input exceeds runtime message bound")
	}
	for _, m := range req.Messages {
		if len(m.Content) > MaxAgentMessageBytes || len(m.ToolCallID) > 256 || len(m.ToolName) > 256 {
			panic("sdk: agent message field exceeds runtime bound")
		}
		promptBytes += len(m.Content) + len(m.ToolCallID) + len(m.ToolName)
	}
	if promptBytes > MaxAgentPromptBytes {
		panic("sdk: agent prompt exceeds runtime byte bound")
	}
	for _, name := range req.Tools {
		if strings.TrimSpace(name) == "" || len(name) > 256 {
			panic("sdk: agent tool name must not be empty")
		}
	}
	for _, m := range req.Messages {
		switch m.Role {
		case AgentRoleSystem, AgentRoleUser, AgentRoleAssistant, AgentRoleTool:
		default:
			panic(fmt.Sprintf("sdk: agent message role %q invalid", m.Role))
		}
		if m.Role == AgentRoleSystem {
			panic("sdk: system messages come from the bound agent definition")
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
