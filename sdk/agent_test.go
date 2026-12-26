package sdk

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestValidateAgentDefinition(t *testing.T) {
	good := AgentDefinition{Name: "helper", SystemPrompt: "Use only declared tools.", Tools: []string{"mail.send"}, MaxTurns: 5}
	if err := ValidateAgentDefinition(good); err != nil {
		t.Fatalf("valid definition: %v", err)
	}
	for _, bad := range []AgentDefinition{
		{},
		{Name: "x", SystemPrompt: " "},
		{Name: "x", SystemPrompt: "p", Tools: []string{"a", "a"}},
		{Name: "x", SystemPrompt: "p", MaxTurns: MaxAgentTurns + 1},
		{Name: "x", SystemPrompt: "p", MaxToolCalls: MaxAgentToolCalls + 1},
		{Name: "x", SystemPrompt: "p", Timeout: MaxAgentTimeout + time.Nanosecond},
		{Name: "x", SystemPrompt: "p", MaxOutputTokens: MaxAgentOutputTokens + 1},
	} {
		if err := ValidateAgentDefinition(bad); err == nil {
			t.Fatalf("invalid definition accepted: %+v", bad)
		}
	}
}

func TestAgentTurnStub(t *testing.T) {
	var gotSite string
	var gotReq AgentRequest
	task := NewTask("ten1", "user-1", TaskHooks{
		Agent: func(site string, req AgentRequest) (AgentResult, error) {
			gotSite, gotReq = site, req
			return AgentResult{Text: "hi", Turns: 1}, nil
		},
	})
	res, err := AgentTurn(task, "site-a", AgentRequest{Agent: "greeter", Input: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hi" || res.Turns != 1 {
		t.Fatalf("unexpected result %+v", res)
	}
	if gotSite != "site-a" || gotReq.Agent != "greeter" || gotReq.Input != "hello" {
		t.Fatalf("hook got site=%q req=%+v", gotSite, gotReq)
	}
}

func TestAgentTurnItemDispatch(t *testing.T) {
	item := NewItem("ten1", "user-1", "rec-1", TaskHooks{
		Agent: func(site string, req AgentRequest) (AgentResult, error) {
			return AgentResult{Text: "item-ok"}, nil
		},
	})
	res, err := AgentTurn(item, "site-b", AgentRequest{Agent: "a", Input: "x"})
	if err != nil || res.Text != "item-ok" {
		t.Fatalf("item dispatch: %+v %v", res, err)
	}
}

func TestAgentTurnHookErrorPropagates(t *testing.T) {
	task := NewTask("ten1", "user-1", TaskHooks{
		Agent: func(string, AgentRequest) (AgentResult, error) {
			return AgentResult{}, errors.New("engine down")
		},
	})
	_, err := AgentTurn(task, "s", AgentRequest{Agent: "a", Input: "x"})
	if err == nil || err.Error() != "engine down" {
		t.Fatalf("expected engine error, got %v", err)
	}
}

func TestAgentTurnPanics(t *testing.T) {
	bound := NewTask("ten1", "user-1", TaskHooks{
		Agent: func(string, AgentRequest) (AgentResult, error) { return AgentResult{}, nil },
	})
	unbound := NewTask("ten1", "user-1", TaskHooks{})
	ok := AgentRequest{Agent: "a", Input: "x"}
	mustPanic(t, "unbound", func() { _, _ = AgentTurn(unbound, "s", ok) })
	mustPanic(t, "foreign-ctx", func() { _, _ = AgentTurn("nope", "s", ok) })
	mustPanic(t, "empty-site", func() { _, _ = AgentTurn(bound, "", ok) })
	mustPanic(t, "empty-agent", func() {
		_, _ = AgentTurn(bound, "s", AgentRequest{Input: "x"})
	})
	mustPanic(t, "empty-input", func() {
		_, _ = AgentTurn(bound, "s", AgentRequest{Agent: "a"})
	})
	mustPanic(t, "negative-bound", func() {
		_, _ = AgentTurn(bound, "s", AgentRequest{Agent: "a", Input: "x", MaxTurns: -1})
	})
	mustPanic(t, "bad-role", func() {
		_, _ = AgentTurn(bound, "s", AgentRequest{Agent: "a",
			Messages: []AgentMessage{{Role: "villain", Content: "x"}}})
	})
}

func TestAgentTurnStreamStub(t *testing.T) {
	task := NewTask("ten1", "user-1", TaskHooks{
		AgentStream: func(site string, req AgentRequest, emit func(AgentChunk) error) error {
			if site != "s" || req.Agent != "a" {
				return errors.New("bad args")
			}
			for _, c := range []AgentChunk{
				{Kind: AgentChunkText, Text: "hel"},
				{Kind: AgentChunkText, Text: "lo"},
				{Kind: AgentChunkTool, Tool: &AgentToolCall{Name: "demo.lookup", Routed: "inline"}},
				{Kind: AgentChunkDone},
			} {
				if err := emit(c); err != nil {
					return err
				}
			}
			return nil
		},
	})
	var kinds []string
	var text string
	var tools int
	err := AgentTurnStream(task, "s", AgentRequest{Agent: "a", Input: "x"}, func(c AgentChunk) error {
		kinds = append(kinds, c.Kind)
		text += c.Text
		if c.Kind == AgentChunkTool {
			tools++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{AgentChunkText, AgentChunkText, AgentChunkTool, AgentChunkDone}
	if !reflect.DeepEqual(kinds, want) || text != "hello" || tools != 1 {
		t.Fatalf("kinds=%v text=%q tools=%d", kinds, text, tools)
	}
}

func TestAgentTurnStreamPanics(t *testing.T) {
	bound := NewTask("ten1", "user-1", TaskHooks{
		AgentStream: func(string, AgentRequest, func(AgentChunk) error) error { return nil },
	})
	unbound := NewTask("ten1", "user-1", TaskHooks{})
	emit := func(AgentChunk) error { return nil }
	ok := AgentRequest{Agent: "a", Input: "x"}
	mustPanic(t, "unbound", func() { _ = AgentTurnStream(unbound, "s", ok, emit) })
	mustPanic(t, "nil-emit", func() { _ = AgentTurnStream(bound, "s", ok, nil) })
	mustPanic(t, "empty-site", func() { _ = AgentTurnStream(bound, "", ok, emit) })
}
