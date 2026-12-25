package agent

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Model is the chat-model contract the engine drives. It aliases the
// Eino tool-calling model so executors can name the type without
// importing Eino (eino stays confined to this package).
type Model = einomodel.ToolCallingChatModel

// ModelFactory builds the turn's model. Production factories read
// env-only secrets; tests substitute scripted fakes.
type ModelFactory func(ctx context.Context) (Model, error)

// Live model environment. Keys travel env-only and are never logged,
// persisted, or embedded in errors.
const (
	EnvModelAPIKey  = "MODEL_API_KEY"
	EnvModelName    = "MODEL_MODEL"
	EnvModelBaseURL = "MODEL_BASE_URL"
	EnvModelTimeout = "MODEL_TIMEOUT"
)

// DefaultModelName is the cost-conscious default live model.
const DefaultModelName = "gpt-4o-mini"

// OpenAIChatModel builds the default live model from a memory-only env
// secret. MODEL_API_KEY is required (supplied by the owner's env or the
// live task's secure prompt — never a file, never logged); MODEL_MODEL
// overrides the default name; MODEL_BASE_URL points the adapter at an
// OpenAI-compatible endpoint (e.g. Meta's Llama compat API) instead of
// api.openai.com; MODEL_TIMEOUT (Go duration) bounds calls.
func OpenAIChatModel(ctx context.Context) (Model, error) {
	key := strings.TrimSpace(os.Getenv(EnvModelAPIKey))
	if key == "" {
		return nil, fmt.Errorf("agent: %s not set (live model refused)", EnvModelAPIKey)
	}
	name := strings.TrimSpace(os.Getenv(EnvModelName))
	if name == "" {
		name = DefaultModelName
	}
	cfg := &einoopenai.ChatModelConfig{APIKey: key, Model: name}
	if base := strings.TrimSpace(os.Getenv(EnvModelBaseURL)); base != "" {
		cfg.BaseURL = base
	}
	if raw := strings.TrimSpace(os.Getenv(EnvModelTimeout)); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("agent: %s invalid: %w", EnvModelTimeout, err)
		}
		cfg.Timeout = d
	}
	m, err := einoopenai.NewChatModel(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("agent: openai model: %w", err)
	}
	return m, nil
}

// FakeCall is one scripted tool call.
type FakeCall struct {
	ID   string
	Name string
	Args string
}

// FakeStep is one scripted model generation: tool calls or final text.
type FakeStep struct {
	Text  string
	Calls []FakeCall
}

// FakeModel is a scripted ToolCallingChatModel for hermetic tests. Steps
// play in order; the last step repeats. WithTools records bindings on the
// shared script. Not for production use.
type FakeModel struct {
	mu    sync.Mutex
	steps []FakeStep
	at    int
	Tools []*schema.ToolInfo
}

// NewFakeModel builds a scripted model. Empty steps yield empty text.
func NewFakeModel(steps ...FakeStep) *FakeModel {
	return &FakeModel{steps: steps}
}

func (m *FakeModel) next() FakeStep {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.steps) == 0 {
		return FakeStep{}
	}
	s := m.steps[m.at]
	if m.at < len(m.steps)-1 {
		m.at++
	}
	return s
}

// Generate implements model.BaseChatModel.
func (m *FakeModel) Generate(_ context.Context, _ []*schema.Message, _ ...einomodel.Option) (*schema.Message, error) {
	s := m.next()
	msg := &schema.Message{Role: schema.Assistant, Content: s.Text}
	for i, c := range s.Calls {
		id := c.ID
		if id == "" {
			id = fmt.Sprintf("fake-call-%d", i)
		}
		msg.ToolCalls = append(msg.ToolCalls, schema.ToolCall{
			ID: id, Type: "function",
			Function: schema.FunctionCall{Name: c.Name, Arguments: c.Args},
		})
	}
	return msg, nil
}

// Stream implements model.BaseChatModel by splitting the step text and
// carrying any tool calls on a final chunk.
func (m *FakeModel) Stream(_ context.Context, _ []*schema.Message, _ ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
	s := m.next()
	mid := len(s.Text) / 2
	out := []*schema.Message{
		{Role: schema.Assistant, Content: s.Text[:mid]},
		{Role: schema.Assistant, Content: s.Text[mid:]},
	}
	if len(s.Calls) > 0 {
		last := &schema.Message{Role: schema.Assistant}
		for i, c := range s.Calls {
			id := c.ID
			if id == "" {
				id = fmt.Sprintf("fake-call-%d", i)
			}
			last.ToolCalls = append(last.ToolCalls, schema.ToolCall{
				ID: id, Type: "function",
				Function: schema.FunctionCall{Name: c.Name, Arguments: c.Args},
			})
		}
		out = append(out, last)
	}
	return schema.StreamReaderFromArray(out), nil
}

// WithTools implements model.ToolCallingChatModel.
func (m *FakeModel) WithTools(tools []*schema.ToolInfo) (Model, error) {
	m.mu.Lock()
	m.Tools = tools
	m.mu.Unlock()
	return m, nil
}
