//go:build live

package agent

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// liveModelOrSkip builds the default live model or loudly skips. A skip is
// NOT RUN, never a pass; the hermetic suite proves mechanics without keys.
func liveModelOrSkip(t *testing.T) {
	t.Helper()
	if strings.TrimSpace(os.Getenv(EnvModelAPIKey)) == "" {
		t.Skipf("%s unset: live model leg NOT RUN (not a pass)", EnvModelAPIKey)
	}
}

func TestLiveModelTurn(t *testing.T) {
	liveModelOrSkip(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	m, err := ChatModelFromEnv(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEngine(Config{
		Model: m, Tools: &stubExecutor{}, Descriptors: testCatalog(),
		Role: connector.CapRole2a, Tenant: "live-ten", Principal: "live-user",
		MaxTurns: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.Turn(ctx, "live-site", sdk.AgentRequest{
		Agent: "live-probe", Input: "Reply with exactly: live-ok", Timeout: 60 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, "live-ok") {
		t.Fatalf("unexpected live text %q", res.Text)
	}
	if len(res.ToolCalls) != 0 {
		t.Fatalf("plain turn recorded tool calls: %+v", res.ToolCalls)
	}
	t.Logf("live turn ok: turns=%d text=%q", res.Turns, res.Text)
}

func TestLiveModelToolTurn(t *testing.T) {
	liveModelOrSkip(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	m, err := ChatModelFromEnv(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ex := &stubExecutor{}
	e, err := NewEngine(Config{
		Model: m, Tools: ex, Descriptors: testCatalog(),
		Role: connector.CapRole2a, Tenant: "live-ten", Principal: "live-user",
		MaxTurns: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.Turn(ctx, "live-site", sdk.AgentRequest{
		Agent: "live-probe",
		Input: "You MUST call the demo.lookup tool exactly once with {\"q\":\"live\"}, then summarize its result.",
		Tools: []string{"demo.lookup"}, Timeout: 60 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Name != "demo.lookup" {
		t.Fatalf("live tool turn: %+v", res)
	}
	if res.ToolCalls[0].Routed != "inline" || ex.count() != 1 {
		t.Fatalf("live tool routing: %+v exec=%d", res.ToolCalls[0], ex.count())
	}
	t.Logf("live tool turn ok: %+v", res.ToolCalls[0])
}
