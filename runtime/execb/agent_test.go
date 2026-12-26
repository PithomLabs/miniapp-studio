package execb

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/wireschema"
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
			Roles: []connector.CapRole{connector.CapRole2b}, Grants: "test:agent",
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
	bindAgentCatalog(t, w)
	return w
}

// bindAgentCatalog adds the read capability and agent definitions to an
// existing B1 world. It is shared by Job and Batch Item safety tests.
func bindAgentCatalog(t *testing.T, w *b1World) {
	t.Helper()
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
	if err := BindAgentDefinitions(w.host, []sdk.AgentDefinition{{
		Name: "job-agent", SystemPrompt: "Use only the tools declared for this agent.",
		Tools: []string{"test.reader", "test.mailer"}, MaxTurns: 8,
		MaxToolCalls: 8, MaxOutputTokens: 512,
	}}); err != nil {
		t.Fatal(err)
	}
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
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "e1"}); err != nil {
		t.Fatal(err)
	}
	if *runErr == nil || !strings.Contains((*runErr).Error(), "record-once replay") {
		t.Fatalf("agent turn error = %v, want record-once refusal", *runErr)
	}
	if len((*res).ToolCalls) != 0 {
		t.Fatalf("refused turn recorded tool calls: %+v", *res)
	}
	if w.hits.Load() != before {
		t.Fatalf("provider hits %d, want no effect execution", w.hits.Load())
	}
}

func TestRetryableAgentTurnRefusesDurableToolBeforeModelGeneration(t *testing.T) {
	var modelBuilds atomic.Int32
	shape, err := wireschema.OfV2(reflect.TypeOf(agentReadIn{}))
	if err != nil {
		t.Fatal(err)
	}
	h := &Host{
		agentDefs: map[string]sdk.AgentDefinition{
			"job-agent": {Name: "job-agent", SystemPrompt: "system", Tools: []string{"test.reader", "test.mailer"}},
		},
		agentDescs: agentDescriptors(),
		agentSchemas: map[string]wireschema.SchemaV2{
			"test.reader": shape, "test.mailer": shape,
		},
		agentModel: func(context.Context) (agent.Model, error) {
			modelBuilds.Add(1)
			return agent.NewFakeModel(agent.FakeStep{Text: "unexpected generation"}), nil
		},
	}
	turn, _ := h.agentHookFuncs(context.Background(), "op", "tenant", "principal", authz.Permission{}, boundHandler{
		spec: anySpec{uses: []sdk.CapabilityRef{{ID: "test.reader"}, {ID: "test.mailer"}}},
	}, "key", nil)
	_, err = turn("agent-site", sdk.AgentRequest{
		Agent: "job-agent", Input: "send it", Tools: []string{"test.mailer"},
	})
	if err == nil || !strings.Contains(err.Error(), "record-once replay") {
		t.Fatalf("turn error = %v, want record-once durable-tool refusal", err)
	}
	if got := modelBuilds.Load(); got != 0 {
		t.Fatalf("model built %d times, want refusal before generation", got)
	}
}

func TestRetryableAgentStreamRefusesDurableToolBeforeModelGeneration(t *testing.T) {
	var modelBuilds atomic.Int32
	shape, err := wireschema.OfV2(reflect.TypeOf(agentReadIn{}))
	if err != nil {
		t.Fatal(err)
	}
	h := &Host{
		agentDefs: map[string]sdk.AgentDefinition{
			"job-agent": {Name: "job-agent", SystemPrompt: "system", Tools: []string{"test.reader", "test.mailer"}},
		},
		agentDescs: agentDescriptors(),
		agentSchemas: map[string]wireschema.SchemaV2{
			"test.reader": shape, "test.mailer": shape,
		},
		agentModel: func(context.Context) (agent.Model, error) {
			modelBuilds.Add(1)
			return agent.NewFakeModel(agent.FakeStep{Text: "unexpected generation"}), nil
		},
	}
	_, stream := h.agentHookFuncs(context.Background(), "op", "tenant", "principal", authz.Permission{}, boundHandler{
		spec: anySpec{uses: []sdk.CapabilityRef{{ID: "test.reader"}, {ID: "test.mailer"}}},
	}, "key", nil)
	emitted := 0
	err = stream("agent-site", sdk.AgentRequest{
		Agent: "job-agent", Input: "send it", Tools: []string{"test.mailer"},
	}, func(sdk.AgentChunk) error {
		emitted++
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "record-once replay") {
		t.Fatalf("stream error = %v, want record-once durable-tool refusal", err)
	}
	if got := modelBuilds.Load(); got != 0 {
		t.Fatalf("model built %d times, want refusal before generation", got)
	}
	if emitted != 0 {
		t.Fatalf("stream emitted %d chunks before refusal, want 0", emitted)
	}
}

func TestAgentCallDispatchRefusesMutatingCapability(t *testing.T) {
	h := &Host{
		declOf: map[string]sdk.CapabilityDeclaration{
			"test.mut": {Name: "test.mut", Kind: sdk.CapabilityMutatingEffect},
		},
		agentSchemas: map[string]wireschema.SchemaV2{
			"test.mut": {
				Format: wireschema.SerializationVersionV2,
				Root:   wireschema.NodeV2{Kind: wireschema.KindObject},
			},
		},
	}
	call := &agentCall{host: h}
	_, _, err := call.Execute(context.Background(), agent.ExecContext{}, "test.mut", `{}`)
	if err == nil || !strings.Contains(err.Error(), "record-once replay") {
		t.Fatalf("dispatch error = %v, want record-once refusal", err)
	}
}

func TestRetryableBatchItemRefusesDurableToolBeforeModelGeneration(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-12": {{Name: "a"}},
	}, 10)
	bindAgentCatalog(t, bw.b1World)
	var modelBuilds atomic.Int32
	bw.host.SetAgentModelFactory(func(context.Context) (agent.Model, error) {
		modelBuilds.Add(1)
		return agent.NewFakeModel(agent.FakeStep{Text: "unexpected generation"}), nil
	})
	var turnErr error
	app := sdk.New("agentbatch")
	spec := sdk.Spec[batchIn]{
		Permission: "t.agentbatch",
		LogicalKey: func(in batchIn) string {
			return "ab:" + in.Month
		},
		Uses:    []sdk.CapabilityRef{{ID: "test.reader"}, {ID: "test.mailer"}},
		Version: 1,
	}
	ref := sdk.Batch[batchIn](app, "t.agentbatch", spec, bw.source,
		func(item sdk.Item, rec sdk.Record[batchRec]) error { return nil })
	if err := BindBatch(bw.host, app, BatchBinding[batchIn, batchQ, batchRec]{
		Ref: ref, Spec: spec, Source: bw.source,
		QueryOf: func(in batchIn) batchQ { return batchQ{Month: in.Month} },
		Handler: func(item sdk.Item, rec sdk.Record[batchRec]) error {
			_, err := sdk.AgentTurn(item, "agent-site", sdk.AgentRequest{
				Agent: "job-agent", Input: "send it", Tools: []string{"test.mailer"},
			})
			turnErr = err
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	putBatchIntake(t, bw.pool, "ten1", "t.agentbatch", "ab:2026-12", "fp-agent", "u1", 1)
	before := bw.hits.Load()
	if err := bw.bworker.Work(context.Background(),
		mkBatchJob("ten1", "t.agentbatch", "ab:2026-12", "fp-agent", `{"month":"2026-12"}`)); err != nil {
		t.Fatalf("batch work: %v", err)
	}
	if turnErr == nil || !strings.Contains(turnErr.Error(), "record-once replay") {
		t.Fatalf("batch item error = %v, want record-once durable-tool refusal", turnErr)
	}
	if got := modelBuilds.Load(); got != 0 {
		t.Fatalf("model built %d times, want refusal before generation", got)
	}
	if bw.hits.Load() != before {
		t.Fatalf("provider hits %d, want no effect execution", bw.hits.Load())
	}
}

func TestAgentTurnUnknownToolDenied(t *testing.T) {
	w, _, runErr := agentJobWorld(t, []agent.FakeStep{{Text: "unreached"}}, []string{"test.unknown"})
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "d1"}); err != nil {
		t.Fatal(err)
	}
	if *runErr == nil || !strings.Contains((*runErr).Error(), "not in operation Uses") {
		t.Fatalf("expected unknown-tool refusal before generation, got %v", *runErr)
	}
	if w.hits.Load() != before {
		t.Fatal("denied turn reached the provider")
	}
}

func TestAgentTurnEffectWithoutGrantIsRefusedBeforeGeneration(t *testing.T) {
	w, _, runErr := agentJobWorld(t, []agent.FakeStep{
		{Calls: []agent.FakeCall{{ID: "c1", Name: "test.mailer", Args: `{"order_id":"o9"}`}}},
		{Text: "unreached"},
	}, []string{"test.mailer"})
	// Even with no effect grant, the retry-safety gate fails before model
	// construction or any provider/effect execution.
	before := w.hits.Load()
	perm := authz.Permission{Subject: "u1", Object: "op:t.agentjob", Operation: "t.verb"}
	_ = w.host.Invoke(context.Background(), "t.agentjob", "ten1", "u1", perm, verbIn{ID: "g1"})
	if *runErr == nil || !strings.Contains((*runErr).Error(), "record-once replay") {
		t.Fatalf("effect turn error = %v, want retry-safe refusal", *runErr)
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
	w := agentCapWorld(t)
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
	orphan := agentDescriptors()["test.reader"]
	orphan.ID = "test.orphan"
	if err := BindAgentToolDescriptors(w.host, map[string]connector.Descriptor{"test.orphan": orphan}); err == nil {
		t.Fatal("descriptor without a typed capability binding accepted")
	}
	badRead := agentDescriptors()
	rd := badRead["test.reader"]
	rd.Effect = connector.EffectDurableUncertain
	badRead["test.reader"] = rd
	if err := BindAgentToolDescriptors(w.host, badRead); err == nil {
		t.Fatal("read capability with durable descriptor accepted")
	}
	badMutating := agentDescriptors()
	md := badMutating["test.mailer"]
	md.Effect = connector.EffectBoundedSync
	badMutating["test.mailer"] = md
	if err := BindAgentToolDescriptors(w.host, badMutating); err == nil {
		t.Fatal("mutating capability with non-durable descriptor accepted")
	}
	if err := BindAgentDefinitions(w.host, []sdk.AgentDefinition{{
		Name: "unbound-tool", SystemPrompt: "test", Tools: []string{"test.orphan"},
	}}); err == nil {
		t.Fatal("agent definition with unbound tool accepted")
	}
}

func TestRetrySafeAgentToolsPreservesReadOnlyAndRejectsDurable(t *testing.T) {
	def := sdk.AgentDefinition{Name: "a", Tools: []string{"test.reader", "test.mailer"}}
	if err := retrySafeAgentTools(def, []string{"test.reader"}, agentDescriptors()); err != nil {
		t.Fatalf("read-only tool refused: %v", err)
	}
	if err := retrySafeAgentTools(def, []string{"test.mailer"}, agentDescriptors()); err == nil || !strings.Contains(err.Error(), "record-once replay") {
		t.Fatalf("durable tool error = %v, want record-once refusal", err)
	}
	if err := retrySafeAgentTools(def, []string{"test.unknown"}, agentDescriptors()); err == nil {
		t.Fatal("undeclared tool accepted")
	}
}

func TestAgentToolArgsRejectMissingAndNullRequiredFields(t *testing.T) {
	shape, err := wireschema.OfV2(reflect.TypeOf(struct {
		Order struct {
			ID string `json:"id"`
		} `json:"order"`
		Amount int `json:"amount"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{}`, `{"order":{},"amount":2}`, `{"order":{"id":null},"amount":2}`} {
		if err := validateAgentToolArgs(shape.Root, raw, "$"); err == nil {
			t.Errorf("accepted invalid required args %s", raw)
		}
	}
	if err := validateAgentToolArgs(shape.Root, `{"order":{"id":"o1"},"amount":2}`, "$"); err != nil {
		t.Fatalf("valid args rejected: %v", err)
	}
}

func TestAgentToolSchemaRejectsUnrepresentedModifiers(t *testing.T) {
	for _, node := range []wireschema.NodeV2{
		{Kind: wireschema.KindString, Nullable: true},
		{Kind: wireschema.KindNumber, StringNums: true},
		{Kind: wireschema.KindArray, Len: 2, Fixed: true, Elem: &wireschema.NodeV2{Kind: wireschema.KindString}},
		{Kind: wireschema.KindArray, Fixed: true, Elem: &wireschema.NodeV2{Kind: wireschema.KindString}},
	} {
		if err := validateAgentRequestShape(node); err == nil {
			t.Errorf("accepted unrepresented node %#v", node)
		}
	}
	optional, err := wireschema.OfV2(reflect.TypeOf(struct {
		Optional string `json:"optional,omitempty"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateAgentRequestShape(optional.Root); err == nil || !strings.Contains(err.Error(), "omittable") {
		t.Fatalf("omitempty request field error = %v", err)
	}
	omitzero, err := wireschema.OfV2(reflect.TypeOf(struct {
		Optional string `json:"optional,omitzero"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateAgentRequestShape(omitzero.Root); err == nil || !strings.Contains(err.Error(), "omittable") {
		t.Fatalf("omitzero request field error = %v", err)
	}
	nullableRoot, err := wireschema.OfV2(reflect.TypeOf(&struct {
		ID string `json:"id"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateAgentRequestShape(nullableRoot.Root); err == nil {
		t.Fatal("nullable root request schema accepted")
	}
	zeroArray, err := wireschema.OfV2(reflect.TypeOf(struct {
		Zero [0]string `json:"zero"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateAgentRequestShape(zeroArray.Root); err == nil || !strings.Contains(err.Error(), "fixed") {
		t.Fatalf("zero-length fixed array error = %v", err)
	}
}
