package agent

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/wireschema"
	einoschema "github.com/cloudwego/eino/schema"
)

func testDescriptor(id string, effect connector.EffectClass, roles ...connector.CapRole) connector.Descriptor {
	return connector.Descriptor{
		ID: id, APIVersion: 1, Purpose: "test capability",
		Roles: roles, Grants: "demo:test", Effect: effect,
		Outcomes: "ok or denial", Policy: []string{"EX-13"},
		Verification: "agent_test", Owner: "agent-runtime",
	}
}

func testCatalog() map[string]connector.Descriptor {
	lookup := testDescriptor("demo.lookup", connector.EffectBoundedSync, connector.CapRole2a)
	book := testDescriptor("demo.book", connector.EffectDurableUncertain, connector.CapRole2a)
	admin := testDescriptor("demo.admin", connector.EffectBoundedSync, connector.CapRole2b)
	return map[string]connector.Descriptor{
		"demo.lookup": lookup, "demo.book": book, "demo.admin": admin,
	}
}

type stubExecutor struct {
	mu      sync.Mutex
	calls   []string
	callIDs []string
	result  func(tool, args string) (string, string, error)
}

func (s *stubExecutor) Execute(_ context.Context, exec ExecContext, tool string, args string) (string, string, error) {
	s.mu.Lock()
	s.calls = append(s.calls, exec.Tenant+"/"+exec.Site+"/"+tool)
	s.callIDs = append(s.callIDs, exec.CallID)
	fn := s.result
	s.mu.Unlock()
	if fn != nil {
		return fn(tool, args)
	}
	return `{"ok":true}`, "inline", nil
}

func TestToolCallsGetDistinctInvocationIDs(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{ID: "provider-1", Name: "demo.book", Args: `{"order_id":"1"}`}, {ID: "provider-2", Name: "demo.book", Args: `{"order_id":"2"}`}}},
		FakeStep{Text: "done"},
	)
	ex := &stubExecutor{}
	e := testEngine(t, m, ex)
	if _, err := e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: "go", Tools: []string{"demo.book"}}); err != nil {
		t.Fatal(err)
	}
	if len(ex.callIDs) != 2 || ex.callIDs[0] == ex.callIDs[1] || !strings.HasPrefix(ex.callIDs[0], "test-turn-") {
		t.Fatalf("tool invocation IDs = %v", ex.callIDs)
	}
}

func TestEffectiveAgentTimeoutOnlyLowersBounds(t *testing.T) {
	tests := []struct {
		name   string
		bounds []time.Duration
		want   time.Duration
	}{
		{name: "request cannot widen engine", bounds: []time.Duration{2 * time.Minute, 0, 10 * time.Minute}, want: 2 * time.Minute},
		{name: "agent is tighter", bounds: []time.Duration{2 * time.Minute, time.Minute, 10 * time.Minute}, want: time.Minute},
		{name: "request is tighter", bounds: []time.Duration{2 * time.Minute, 5 * time.Minute, 30 * time.Second}, want: 30 * time.Second},
		{name: "unset bounds ignored", bounds: []time.Duration{0, time.Minute, 0}, want: time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := effectiveAgentTimeout(tt.bounds...); got != tt.want {
				t.Fatalf("effectiveAgentTimeout(%v) = %v, want %v", tt.bounds, got, tt.want)
			}
		})
	}
}

func (s *stubExecutor) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func testToolShape(t *testing.T) wireschema.SchemaV2 {
	t.Helper()
	shape, err := wireschema.OfV2(reflect.TypeOf(struct {
		Q       string `json:"q"`
		OrderID string `json:"order_id"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	return shape
}

func testEngine(t *testing.T, m Model, ex *stubExecutor) *Engine {
	t.Helper()
	shape := testToolShape(t)
	e, err := NewEngineWithToolSchemas(Config{
		Model: m, Tools: ex, Descriptors: testCatalog(),
		Agent:      sdk.AgentDefinition{Name: "a", SystemPrompt: "test agent", Tools: []string{"demo.lookup", "demo.book", "demo.admin"}},
		TurnPrefix: "test-turn",
		Role:       connector.CapRole2a, Tenant: "ten1", Principal: "user-1",
	}, map[string]wireschema.SchemaV2{"demo.lookup": shape, "demo.book": shape, "demo.admin": shape})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewEngineValidation(t *testing.T) {
	m := NewFakeModel()
	ex := &stubExecutor{}
	shape := testToolShape(t)
	good := Config{Model: m, Tools: ex, Descriptors: testCatalog(),
		Agent:      sdk.AgentDefinition{Name: "a", SystemPrompt: "test", Tools: []string{"demo.lookup"}},
		TurnPrefix: "test",
		Role:       connector.CapRole2a, Tenant: "t", Principal: "p"}
	if _, err := NewEngineWithToolSchemas(good, map[string]wireschema.SchemaV2{"demo.lookup": shape}); err != nil {
		t.Fatalf("valid config: %v", err)
	}
	legacy := good
	legacy.Schemas = map[string]wireschema.Schema{"demo.lookup": {Version: wireschema.SerializationVersion, Root: wireschema.Node{Kind: wireschema.KindObject}}}
	if _, err := NewEngine(legacy); err == nil || !strings.Contains(err.Error(), "cannot establish required versus omittable") {
		t.Fatalf("legacy schema did not fail closed with migration guidance: %v", err)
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
	e, _ := NewEngineWithToolSchemas(good, map[string]wireschema.SchemaV2{"demo.lookup": shape})
	if e.maxTurns != DefaultMaxTurns || e.maxToolCalls != DefaultMaxToolCalls || e.timeout != DefaultTimeout {
		t.Fatalf("defaults not applied: %+v", e)
	}
	catalog := testCatalog()
	copyCfg := good
	copyCfg.Descriptors = catalog
	e, err := NewEngineWithToolSchemas(copyCfg, map[string]wireschema.SchemaV2{"demo.lookup": shape})
	if err != nil {
		t.Fatal(err)
	}
	catalog["demo.lookup"].Roles[0] = connector.CapRole2b
	if _, err := gateTool(e.descs, connector.CapRole2a, "demo.lookup"); err != nil {
		t.Fatalf("caller descriptor mutation reached engine: %v", err)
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

func TestTurnPreservesAssistantTextWithToolCalls(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Text: "checking now ", Calls: []FakeCall{{ID: "c1", Name: "demo.lookup", Args: `{"q":"s"}`}}},
		FakeStep{Text: "finished"},
	)
	e := testEngine(t, m, &stubExecutor{})
	res, err := e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: "go", Tools: []string{"demo.lookup"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "checking now finished" {
		t.Fatalf("intermediate assistant text lost: %q", res.Text)
	}
}

func TestTurnStreamStopsOnToolEmitFailure(t *testing.T) {
	m := NewFakeModel(
		FakeStep{Calls: []FakeCall{{ID: "c1", Name: "demo.lookup", Args: `{}`}}},
		FakeStep{Text: "must not be generated"},
	)
	e := testEngine(t, m, &stubExecutor{})
	want := errors.New("consumer gone")
	err := e.TurnStream(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: "go", Tools: []string{"demo.lookup"}}, func(c sdk.AgentChunk) error {
		if c.Kind == sdk.AgentChunkTool {
			return want
		}
		return nil
	})
	if !errors.Is(err, want) {
		t.Fatalf("stream error = %v, want %v", err, want)
	}
	if m.at != 1 {
		t.Fatalf("model advanced after emit failure: at=%d", m.at)
	}
}

func TestAgentIdentityAndToolPolicyFailBeforeGeneration(t *testing.T) {
	m := NewFakeModel(FakeStep{Text: "unreached"})
	e := testEngine(t, m, &stubExecutor{})
	if _, err := e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "not-bound", Input: "go"}); err == nil {
		t.Fatal("unknown agent accepted")
	}
	if _, err := e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: "go", Tools: []string{"demo.unbound"}}); err == nil {
		t.Fatal("tool outside declared policy accepted")
	}
	if m.at != 0 {
		t.Fatalf("invalid request reached model: at=%d", m.at)
	}
}

func TestRequestBoundsFailBeforeGeneration(t *testing.T) {
	m := NewFakeModel(FakeStep{Text: "unreached"})
	e := testEngine(t, m, &stubExecutor{})
	_, err := e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: strings.Repeat("x", sdk.MaxAgentMessageBytes+1)})
	if err == nil {
		t.Fatal("oversized input accepted")
	}
	_, err = e.Turn(context.Background(), "site", sdk.AgentRequest{Agent: "a", Input: "go", MaxTurns: sdk.MaxAgentTurns + 1})
	if err == nil {
		t.Fatal("over-ceiling turns accepted")
	}
	if m.at != 0 {
		t.Fatalf("invalid request reached model: at=%d", m.at)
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
	if err == nil || !strings.Contains(err.Error(), "outside the declared tool policy") {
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
	e := testEngine(t, m, ex)
	e.maxToolCalls = 2
	_, err := e.Turn(context.Background(), "s", sdk.AgentRequest{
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
	qPresent := false
	if js.Properties != nil {
		_, qPresent = js.Properties.Get("q")
	}
	if !qPresent {
		t.Fatalf("tool parameters omitted typed input fields: %+v", js)
	}
	q, _ := js.Properties.Get("q")
	order, _ := js.Properties.Get("order_id")
	if len(js.Required) != 2 || js.Required[0] != "order_id" || js.Required[1] != "q" {
		t.Fatalf("required properties = %v, want [order_id q]", js.Required)
	}
	if q == nil || order == nil {
		t.Fatalf("schema properties missing: q=%v order_id=%v", q, order)
	}
}

func TestToolInfoMarksNestedFieldsRequired(t *testing.T) {
	shape := wireschema.SchemaV2{Format: wireschema.SerializationVersionV2, Root: wireschema.NodeV2{
		Kind: wireschema.KindObject, Fields: []wireschema.NodeV2{{
			Name: "order", Kind: wireschema.KindObject, Fields: []wireschema.NodeV2{
				{Name: "id", Kind: wireschema.KindString},
			},
		}},
	}}
	params, err := toolParams(shape)
	if err != nil {
		t.Fatal(err)
	}
	order := params["order"]
	if order == nil || !order.Required || order.SubParams["id"] == nil || !order.SubParams["id"].Required {
		t.Fatalf("required nested schema = %#v", order)
	}
	if _, err := toolParams(wireschema.SchemaV2{Format: shape.Format, Root: wireschema.NodeV2{
		Kind: wireschema.KindObject, Fields: []wireschema.NodeV2{{Name: "note", Kind: wireschema.KindString, Omittable: true}},
	}}); err == nil {
		t.Fatal("omitempty property accepted although requiredness is unavailable in provider schema")
	}
	js, err := einoschema.NewParamsOneOfByParams(params).ToJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	orderJSON, ok := js.Properties.Get("order")
	if !ok || len(orderJSON.Required) != 1 || orderJSON.Required[0] != "id" {
		t.Fatalf("provider nested required fields = %#v", orderJSON)
	}
	unsupported := shape
	unsupported.Root.Fields = []wireschema.NodeV2{{Name: "note", Kind: wireschema.KindString, Nullable: true}}
	if _, err := toolParams(unsupported); err == nil {
		t.Fatal("nullable shape accepted even though parameter schema cannot preserve null")
	}
	negative := shape
	negative.Root.Fields = []wireschema.NodeV2{{Name: "items", Kind: wireschema.KindArray, Fixed: true, Len: -1, Elem: &wireschema.NodeV2{Kind: wireschema.KindString}}}
	if _, err := toolParams(negative); err == nil {
		t.Fatal("malformed negative-length schema accepted")
	}
	legacyArray := wireschema.Schema{Version: wireschema.SerializationVersion, Root: wireschema.Node{
		Kind: wireschema.KindObject, Fields: []wireschema.Node{{
			Name: "items", Kind: wireschema.KindArray,
			Elem: &wireschema.Node{Kind: wireschema.KindString},
		}},
	}}
	legacyEngineConfig := Config{Model: NewFakeModel(), Tools: &stubExecutor{}, Descriptors: testCatalog(),
		Agent:   sdk.AgentDefinition{Name: "a", SystemPrompt: "test", Tools: []string{"demo.lookup"}},
		Schemas: map[string]wireschema.Schema{"demo.lookup": legacyArray}, TurnPrefix: "test",
		Role: connector.CapRole2a, Tenant: "t", Principal: "p"}
	if _, err := NewEngine(legacyEngineConfig); err == nil {
		t.Fatal("legacy ambiguous schema accepted without fixed/slice and required/omittable identity")
	}
	sliceSchema, err := wireschema.OfV2(reflect.TypeOf(struct {
		Items []string `json:"items"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toolParams(sliceSchema); err != nil {
		t.Fatalf("explicit json/v2 slice schema rejected: %v", err)
	}
}

func TestToolParamsRejectsRootModifiers(t *testing.T) {
	valid, err := wireschema.OfV2(reflect.TypeOf(struct {
		ID string `json:"id"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toolParams(valid); err != nil {
		t.Fatalf("valid root rejected: %v", err)
	}
	cases := []struct {
		name string
		root wireschema.NodeV2
	}{
		{name: "nullable", root: wireschema.NodeV2{Kind: wireschema.KindObject, Nullable: true}},
		{name: "omittable", root: wireschema.NodeV2{Kind: wireschema.KindObject, Omittable: true}},
		{name: "stringNums", root: wireschema.NodeV2{Kind: wireschema.KindObject, StringNums: true}},
		{name: "fixed", root: wireschema.NodeV2{Kind: wireschema.KindObject, Fixed: true}},
		{name: "positive-len", root: wireschema.NodeV2{Kind: wireschema.KindObject, Len: 1}},
		{name: "negative-len", root: wireschema.NodeV2{Kind: wireschema.KindObject, Len: -1}},
	}
	for _, tc := range cases {
		shape := wireschema.SchemaV2{Format: wireschema.SerializationVersionV2, Root: tc.root}
		if _, err := toolParams(shape); err == nil {
			t.Errorf("%s: toolParams accepted root %+v", tc.name, tc.root)
		}
	}
}

func TestNewEngineWithToolSchemasRejectsPointerRoot(t *testing.T) {
	shape, err := wireschema.OfV2(reflect.TypeOf(&struct {
		ID string `json:"id"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if !shape.Root.Nullable {
		t.Fatalf("pointer request root is not nullable: %+v", shape.Root)
	}
	cfg := Config{
		Model: NewFakeModel(), Tools: &stubExecutor{}, Descriptors: testCatalog(),
		Agent:      sdk.AgentDefinition{Name: "a", SystemPrompt: "test", Tools: []string{"demo.lookup"}},
		TurnPrefix: "test", Role: connector.CapRole2a, Tenant: "t", Principal: "p",
	}
	if _, err := NewEngineWithToolSchemas(cfg, map[string]wireschema.SchemaV2{"demo.lookup": shape}); err == nil {
		t.Fatal("constructor accepted a nullable root tool schema")
	}
}

func TestToolParamsRejectsOmitzero(t *testing.T) {
	shape, err := wireschema.OfV2(reflect.TypeOf(struct {
		Optional string `json:"optional,omitzero"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toolParams(shape); err == nil || !strings.Contains(err.Error(), "omittable") {
		t.Fatalf("omitzero request field error = %v, want omittable rejection", err)
	}
}

func TestGoogleClientConfigUsesModelBaseURL(t *testing.T) {
	cfg := googleClientConfig("test-key", "https://gateway.example/v1beta", 3*time.Second)
	if cfg.HTTPOptions.BaseURL != "https://gateway.example/v1beta" {
		t.Fatalf("Google BaseURL = %q", cfg.HTTPOptions.BaseURL)
	}
	if cfg.HTTPClient == nil || cfg.HTTPClient.Timeout != 3*time.Second {
		t.Fatalf("Google timeout config = %#v", cfg.HTTPClient)
	}
	defaultCfg := googleClientConfig("test-key", "", 0)
	if defaultCfg.HTTPOptions.BaseURL != "" || defaultCfg.HTTPClient != nil {
		t.Fatalf("Google defaults changed: %#v", defaultCfg)
	}
}

func TestToModelMessages(t *testing.T) {
	msgs, err := toModelMessages(sdk.AgentRequest{
		Input:    "hi",
		Messages: []sdk.AgentMessage{{Role: sdk.AgentRoleTool, Content: "r", ToolCallID: "c1", ToolName: "demo.lookup"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].ToolCallID != "c1" || msgs[1].Content != "hi" {
		t.Fatalf("bad mapping: %+v", msgs)
	}
	if msgs[0].ToolCallID != "c1" || msgs[0].ToolName != "demo.lookup" {
		t.Fatalf("tool correlation lost: %+v", msgs[1])
	}
	if _, err := toModelMessages(sdk.AgentRequest{Agent: "a"}); err == nil {
		t.Fatal("empty turn accepted")
	}
	if _, err := toModelMessages(sdk.AgentRequest{Messages: []sdk.AgentMessage{{Role: sdk.AgentRoleSystem, Content: "untrusted"}}}); err == nil {
		t.Fatal("request system message accepted")
	}
	if _, err := toModelMessages(sdk.AgentRequest{
		Messages: []sdk.AgentMessage{{Role: "bogus", Content: "x"}},
	}); err == nil {
		t.Fatal("bad role accepted")
	}
}
