package execb

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

type agentReadIn struct {
	Q string `json:"q"`
}

type agentReadOut struct {
	A string `json:"a"`
}

type agentReadCap struct {
	id   string
	hits *atomic.Int32
}

func (c *agentReadCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }

func (c *agentReadCap) Read(_ any, _ sdk.Connection, req agentReadIn) (agentReadOut, error) {
	c.hits.Add(1)
	return agentReadOut{A: "echo:" + req.Q}, nil
}

func agentDescriptors() map[string]connector.Descriptor {
	mk := func(id string, effect connector.EffectClass) connector.Descriptor {
		return connector.Descriptor{
			ID: id, APIVersion: 1, Purpose: "agent test tool",
			Roles: []connector.CapRole{connector.CapRole2a}, Grants: "test:agent",
			Effect: effect, Outcomes: "ok or denial", Policy: []string{"EX-13"},
			Verification: "agent_test", Owner: "agent-runtime",
		}
	}
	return map[string]connector.Descriptor{
		"test.reader": mk("test.reader", connector.EffectReadOnlyExternal),
		"test.mailer": mk("test.mailer", connector.EffectDurableUncertain),
	}
}

// agentCapWorld binds a read capability plus the agent tool descriptors
// shared by agent and voice flow tests.
func agentCapWorld(t *testing.T) *b1World {
	t.Helper()
	w := newB1World(t)
	hc := &http.Client{}
	hc.Timeout = 5 * time.Second
	conn, err := fx.NewConn(hc, w.srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	if err := BindReadCapability(w.host, &agentReadCap{id: "test.reader", hits: &hits},
		sdk.CapabilityDeclaration{Name: "test.reader", Kind: sdk.CapabilityReadOnly,
			RequestType: "agentReadIn", ResponseType: "agentReadOut",
			Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
				Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
		}, conn); err != nil {
		t.Fatal(err)
	}
	if err := BindAgentToolDescriptors(w.host, agentDescriptors()); err != nil {
		t.Fatal(err)
	}
	return w
}

// agentJobWorld binds a Job whose handler runs one agent turn and
// captures the outcome.
func agentJobWorld(t *testing.T, script []agent.FakeStep, tools []string) (*b1World, *sdk.AgentResult, *error) {
	t.Helper()
	w := agentCapWorld(t)
	w.host.SetAgentModelFactory(func(context.Context) (agent.Model, error) {
		return agent.NewFakeModel(script...), nil
	})
	var res sdk.AgentResult
	var runErr error
	app := sdk.New("agentjob")
	spec := sdk.Spec[verbIn]{Permission: "t.verb",
		LogicalKey: func(in verbIn) string { return "ag:" + in.ID }, Version: 1,
		Uses: []sdk.CapabilityRef{{ID: "test.reader"}, {ID: "test.mailer"}}}
	ref := sdk.Job[verbIn](app, "t.agentjob", spec, func(ctx sdk.Task, in verbIn) error { return nil })
	if err := BindJob(w.host, app, JobBinding[verbIn]{Ref: ref, Spec: spec,
		Handler: func(ctx sdk.Task, in verbIn) error {
			var err error
			res, err = sdk.AgentTurn(ctx, "agent-site", sdk.AgentRequest{
				Agent: "job-agent", Input: "do it", Tools: tools,
			})
			runErr = err
			return nil
		}}); err != nil {
		t.Fatal(err)
	}
	return w, &res, &runErr
}

func TestAgentTurnReadTool(t *testing.T) {
	w, res, runErr := agentJobWorld(t, []agent.FakeStep{
		{Calls: []agent.FakeCall{{ID: "c1", Name: "test.reader", Args: `{"q":"hi"}`}}},
		{Text: "read done"},
	}, []string{"test.reader"})
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	if *runErr != nil {
		t.Fatalf("agent turn: %v", *runErr)
	}
	if (*res).Text != "read done" || len((*res).ToolCalls) != 1 {
		t.Fatalf("unexpected result %+v", *res)
	}
	c := (*res).ToolCalls[0]
	if c.Name != "test.reader" || c.Routed != "inline" || !strings.Contains(c.Result, "echo:hi") {
		t.Fatalf("unexpected call record %+v", c)
	}
}

func TestAgentTurnEffectTool(t *testing.T) {
	w, res, runErr := agentJobWorld(t, []agent.FakeStep{
		{Calls: []agent.FakeCall{{ID: "c1", Name: "test.mailer", Args: `{"order_id":"o9"}`}}},
		{Text: "sent"},
	}, []string{"test.mailer"})
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(context.Background(), "ten1", "u1", "op:t.agentjob", "t.verb"); err != nil {
		t.Fatal(err)
	}
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "e1"}); err != nil {
		t.Fatal(err)
	}
	if *runErr != nil {
		t.Fatalf("agent turn: %v", *runErr)
	}
	if len((*res).ToolCalls) != 1 || (*res).ToolCalls[0].Routed != "durable" {
		t.Fatalf("effect not durable-routed: %+v", *res)
	}
	if w.hits.Load() != before+1 {
		t.Fatalf("provider hits %d, want %d", w.hits.Load(), before+1)
	}
}

func TestAgentTurnUnknownToolDenied(t *testing.T) {
	w, _, runErr := agentJobWorld(t, []agent.FakeStep{{Text: "unreached"}}, []string{"test.unknown"})
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "d1"}); err != nil {
		t.Fatal(err)
	}
	if *runErr == nil || !strings.Contains((*runErr).Error(), "unknown tool") {
		t.Fatalf("expected unknown-tool denial, got %v", *runErr)
	}
	if w.hits.Load() != before {
		t.Fatal("denied turn reached the provider")
	}
}

func TestAgentTurnEffectWithoutGrantFailsClosed(t *testing.T) {
	w, _, runErr := agentJobWorld(t, []agent.FakeStep{
		{Calls: []agent.FakeCall{{ID: "c1", Name: "test.mailer", Args: `{"order_id":"o9"}`}}},
		{Text: "unreached"},
	}, []string{"test.mailer"})
	// No grantFx: authorization must fail before the provider.
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	_ = w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "g1"})
	if *runErr == nil {
		t.Fatal("ungranted effect tool succeeded")
	}
	if w.hits.Load() != before {
		t.Fatal("ungranted turn reached the provider")
	}
}

func TestAgentTurnRefusedInFlow(t *testing.T) {
	w := newB1World(t)
	hooks := w.host.flowHooks(&flowStepCtx{
		ctx: context.Background(), op: "t.flow", tenant: "ten1",
		perm: authz.Permission{Subject: "u1"},
	})
	_, err := hooks.Agent("s", sdk.AgentRequest{Agent: "a", Input: "x"})
	if err == nil || !strings.Contains(err.Error(), "unsupported in Flow") {
		t.Fatalf("flow turn = %v, want refusal", err)
	}
	if err := hooks.AgentStream("s", sdk.AgentRequest{Agent: "a", Input: "x"}, func(sdk.AgentChunk) error {
		return nil
	}); err == nil || !strings.Contains(err.Error(), "unsupported in Flow") {
		t.Fatalf("flow stream = %v, want refusal", err)
	}
}

func TestBindAgentToolDescriptorsValidation(t *testing.T) {
	w := newB1World(t)
	if err := BindAgentToolDescriptors(w.host, agentDescriptors()); err != nil {
		t.Fatal(err)
	}
	bad := agentDescriptors()
	bad["broken"] = connector.Descriptor{ID: "broken"}
	if err := BindAgentToolDescriptors(w.host, bad); err == nil {
		t.Fatal("invalid descriptor accepted")
	}
	mismatch := map[string]connector.Descriptor{"a": agentDescriptors()["test.reader"]}
	if err := BindAgentToolDescriptors(w.host, mismatch); err == nil {
		t.Fatal("key/ID mismatch accepted")
	}
}
