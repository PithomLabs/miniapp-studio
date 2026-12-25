package agent

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func testDescriptor(effect connector.EffectClass, roles ...connector.CapRole) connector.Descriptor {
	return connector.Descriptor{
		ID: "demo.area.op", APIVersion: 1, Purpose: "test capability",
		Roles: roles, Grants: "demo:test", Effect: effect,
		Outcomes: "ok or denial", Policy: []string{"EX-13"},
		Verification: "agent_test", Owner: "agent-runtime",
	}
}

func testCatalog() map[string]connector.Descriptor {
	lookup := testDescriptor(connector.EffectBoundedSync, connector.CapRole2a)
	book := testDescriptor(connector.EffectDurableUncertain, connector.CapRole2a)
	admin := testDescriptor(connector.EffectBoundedSync, connector.CapRole2b)
	return map[string]connector.Descriptor{
		"demo.lookup": lookup, "demo.book": book, "demo.admin": admin,
	}
}

type stubExecutor struct {
	mu     sync.Mutex
	calls  []string
	result func(tool, args string) (string, string, error)
}

func (s *stubExecutor) Execute(_ context.Context, exec ExecContext, tool string, args string) (string, string, error) {
	s.mu.Lock()
	s.calls = append(s.calls, exec.Tenant+"/"+exec.Site+"/"+tool)
	fn := s.result
	s.mu.Unlock()
	if fn != nil {
		return fn(tool, args)
	}
	return `{"ok":true}`, "inline", nil
}

func (s *stubExecutor) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func testEngine(t *testing.T, m *FakeModel, ex *stubExecutor) *Engine {
	t.Helper()
	e, err := NewEngine(Config{
		Model: m, Tools: ex, Descriptors: testCatalog(),
		Role: connector.CapRole2a, Tenant: "ten1", Principal: "user-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewEngineValidation(t *testing.T) {
	m := NewFakeModel()
	ex := &stubExecutor{}
	good := Config{Model: m, Tools: ex, Descriptors: testCatalog(),
		Role: connector.CapRole2a, Tenant: "t", Principal: "p"}
	if _, err := NewEngine(good); err != nil {
		t.Fatalf("valid config: %v", err)
	}
	bad := good
	bad.Model = nil
	if _, err := NewEngine(bad); err == nil {
		t.Fatal("nil model accepted")
	}
	bad = good
	bad.Tools = nil
	if _, err := NewEngine(bad); err == nil {
		t.Fatal("nil tools accepted")
	}
	bad = good
	bad.Tenant = ""
	if _, err := NewEngine(bad); err == nil {
		t.Fatal("empty tenant accepted")
	}
	bad = good
	bad.Role = ""
	if _, err := NewEngine(bad); err == nil {
		t.Fatal("empty role accepted")
	}
	bad = good
	bad.Descriptors = map[string]connector.Descriptor{"x": {}}
	if _, err := NewEngine(bad); err == nil {
		t.Fatal("invalid catalog accepted")
	}
	e, _ := NewEngine(good)
	if e.maxTurns != DefaultMaxTurns || e.maxToolCalls != DefaultMaxToolCalls || e.timeout != DefaultTimeout {
		t.Fatalf("defaults not applied: %+v", e)
	}
}

func TestTurnToolMediated(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{ID: "c1", Name: "demo.lookup", Args: `{"q":"s"}`}}},
		FakeStep{Text: "found it"},
	)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	res, err := e.Turn(context.Background(), "site-a", sdk.AgentRequest{
		Agent: "a", Input: "go", Tools: []string{"demo.lookup"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "found it" || res.Turns != 2 || len(res.ToolCalls) != 1 {
		t.Fatalf("unexpected result %+v", res)
	}
	c := res.ToolCalls[0]
	if c.Name != "demo.lookup" || c.Args != `{"q":"s"}` || c.Routed != "inline" || c.Result == "" {
		t.Fatalf("unexpected call record %+v", c)
	}
	if ex.count() != 1 || ex.calls[0] != "ten1/site-a/demo.lookup" {
		t.Fatalf("executor calls: %v", ex.calls)
	}
}

// Turns counts model generations, not tool calls: one generation
// carrying two tool calls plus the final text generation is Turns==2
// with two tool records (the old tool-calls+1 formula said 3).
func TestTurnsCountsGenerations(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{
			{ID: "c1", Name: "demo.lookup", Args: `{"q":"a"}`},
			{ID: "c2", Name: "demo.lookup", Args: `{"q":"b"}`},
		}},
		FakeStep{Text: "done"},
	)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	res, err := e.Turn(context.Background(), "site-a", sdk.AgentRequest{
		Agent: "a", Input: "go", Tools: []string{"demo.lookup"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Turns != 2 || len(res.ToolCalls) != 2 {
		t.Fatalf("turns=%d calls=%d, want 2 and 2", res.Turns, len(res.ToolCalls))
	}
}

func TestTurnUnknownToolDenied(t *testing.T) {
	m := NewFakeModel(FakeStep{Text: "unreached"})
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	_, err := e.Turn(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.nope"},
	})
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("expected unknown-tool denial, got %v", err)
	}
	if ex.count() != 0 || m.at != 0 {
		t.Fatalf("denial leaked execution: exec=%d modelSteps=%d", ex.count(), m.at)
	}
}

func TestTurnRoleDenied(t *testing.T) {
	m := NewFakeModel(FakeStep{Text: "unreached"})
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	_, err := e.Turn(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.admin"},
	})
	if err == nil || !strings.Contains(err.Error(), "may not call") {
		t.Fatalf("expected role denial, got %v", err)
	}
	if ex.count() != 0 {
		t.Fatalf("denial leaked execution: %d", ex.count())
	}
}

func TestTurnDurableRouted(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{ID: "c1", Name: "demo.book", Args: `{}`}}},
		FakeStep{Text: "booked"},
	)
	ex := &stubExecutor{result: func(tool, args string) (string, string, error) {
		return "effect-id-1", "durable", nil
	}}
	e := testEngine(t, m, ex)
	res, err := e.Turn(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.book"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Routed != "durable" {
		t.Fatalf("durable not routed: %+v", res)
	}
}

func TestTurnToolBudget(t *testing.T) {
	m := NewFakeModel(FakeStep{Calls: []FakeCall{{Name: "demo.lookup", Args: `{}`}}})
	ex := &stubExecutor{}
	e, err := NewEngine(Config{
		Model: m, Tools: ex, Descriptors: testCatalog(),
		Role: connector.CapRole2a, Tenant: "t", Principal: "p", MaxToolCalls: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Turn(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.lookup"},
	})
	if err == nil {
		t.Fatal("expected budget error")
	}
	if ex.count() != 2 {
		t.Fatalf("executor ran %d times, want 2", ex.count())
	}
}

func TestTurnCancelRunsNothing(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{Name: "demo.lookup", Args: `{}`}}},
		FakeStep{Text: "unreached"},
	)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := e.Turn(ctx, "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.lookup"},
	})
	_ = res
	_ = err
	if ex.count() != 0 {
		t.Fatalf("cancelled turn executed %d tools", ex.count())
	}
	if len(res.ToolCalls) != 0 {
		t.Fatalf("cancelled turn recorded calls: %+v", res.ToolCalls)
	}
}

func TestTurnTimeout(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{Name: "demo.lookup", Args: `{}`}}},
		FakeStep{Text: "unreached"},
	)
	ex := &stubExecutor{result: func(tool, args string) (string, string, error) {
		return "", "", errors.New("must not run")
	}}
	e := testEngine(t, m, ex)
	_, err := e.Turn(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.lookup"}, Timeout: time.Nanosecond,
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestTurnStream(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{ID: "c1", Name: "demo.lookup", Args: `{}`}}},
		FakeStep{Text: "streamed!"},
	)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	var kinds []string
	var text string
	var tools int
	err := e.TurnStream(context.Background(), "s", sdk.AgentRequest{
		Agent: "a", Input: "x", Tools: []string{"demo.lookup"},
	}, func(c sdk.AgentChunk) error {
		kinds = append(kinds, c.Kind)
		text += c.Text
		if c.Kind == sdk.AgentChunkTool {
			tools++
			if c.Tool == nil || c.Tool.Name != "demo.lookup" {
				t.Fatalf("bad tool chunk %+v", c)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if text != "streamed!" || tools != 1 {
		t.Fatalf("kinds=%v text=%q tools=%d", kinds, text, tools)
	}
	for _, k := range kinds {
		if k == sdk.AgentChunkDone {
			t.Fatal("engine must not emit the terminal done chunk")
		}
	}
}

func TestTurnConcurrent(t *testing.T) {
	steps := make([]FakeStep, 0, 16)
	for i := 0; i < 8; i++ {
		steps = append(steps,
			FakeStep{Calls: []FakeCall{{Name: "demo.lookup", Args: `{}`}}},
			FakeStep{Text: "ok"},
		)
	}
	m := NewFakeModel(steps...)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = e.Turn(context.Background(), "s", sdk.AgentRequest{
				Agent: "a", Input: "x", Tools: []string{"demo.lookup"},
			})
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("turn %d: %v", i, err)
		}
	}
}

func TestOpenAIChatModelRefusesWithoutKey(t *testing.T) {
	t.Setenv(EnvModelAPIKey, "")
	if _, err := OpenAIChatModel(context.Background()); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestProviderByName(t *testing.T) {
	for _, name := range []string{"openai", "anthropic", "google", "openrouter", "meta", "subq"} {
		p, err := ProviderByName(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if p.ModelDefault == "" {
			t.Fatalf("%s: empty model default", name)
		}
	}
	if _, err := ProviderByName("bogus"); err == nil {
		t.Fatal("unknown provider accepted")
	} else if !strings.Contains(err.Error(), "openai") {
		t.Fatalf("error lacks valid list: %v", err)
	}
}

func TestChatModelFromEnvRefusals(t *testing.T) {
	t.Setenv(EnvModelAPIKey, "not-a-real-key")
	t.Setenv(EnvModelProvider, "bogus")
	if _, err := ChatModelFromEnv(context.Background()); err == nil {
		t.Fatal("unknown provider accepted")
	}
	t.Setenv(EnvModelProvider, "openai")
	t.Setenv(EnvModelAPIKey, "")
	if _, err := ChatModelFromEnv(context.Background()); err == nil {
		t.Fatal("missing key accepted")
	}
	t.Setenv(EnvModelAPIKey, "not-a-real-key")
	t.Setenv(EnvModelTimeout, "bogus")
	if _, err := ChatModelFromEnv(context.Background()); err == nil {
		t.Fatal("bad timeout accepted")
	}
}

func TestChatModelFromEnvBuilds(t *testing.T) {
	// Offline-safe: constructors must not dial on build.
	for _, name := range []string{"openai", "anthropic", "google", "openrouter", "meta", "subq"} {
		t.Setenv(EnvModelProvider, name)
		t.Setenv(EnvModelAPIKey, "not-a-real-key")
		t.Setenv(EnvModelTimeout, "")
		m, err := ChatModelFromEnv(context.Background())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if m == nil {
			t.Fatalf("%s: nil model", name)
		}
	}
}

func TestToolInfoCarriesObjectSchema(t *testing.T) {
	// Regression: strict providers reject `"parameters":null`.
	m := NewFakeModel(FakeStep{Text: "x"})
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	et, err := e.buildTools([]string{"demo.lookup"},
		&turnState{maxCalls: 1}, ExecContext{Tenant: "t", Principal: "p", Site: "s"})
	if err != nil {
		t.Fatal(err)
	}
	info, err := et[0].Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.ParamsOneOf == nil {
		t.Fatal("nil ParamsOneOf serializes to parameters:null")
	}
	js, err := info.ParamsOneOf.ToJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	if js.Type != "object" {
		t.Fatalf("schema type %q, want object", js.Type)
	}
}

func TestToModelMessages(t *testing.T) {
	msgs, err := toModelMessages(sdk.AgentRequest{
		Input: "hi",
		Messages: []sdk.AgentMessage{
			{Role: sdk.AgentRoleSystem, Content: "sys"},
			{Role: sdk.AgentRoleTool, Content: "r", ToolCallID: "c1", ToolName: "demo.lookup"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 3 || string(msgs[0].Role) != "system" || msgs[2].Content != "hi" {
		t.Fatalf("bad mapping: %+v", msgs)
	}
	if msgs[1].ToolCallID != "c1" || msgs[1].ToolName != "demo.lookup" {
		t.Fatalf("tool correlation lost: %+v", msgs[1])
	}
	if _, err := toModelMessages(sdk.AgentRequest{Agent: "a"}); err == nil {
		t.Fatal("empty turn accepted")
	}
	if _, err := toModelMessages(sdk.AgentRequest{
		Messages: []sdk.AgentMessage{{Role: "bogus", Content: "x"}},
	}); err == nil {
		t.Fatal("bad role accepted")
	}
}
