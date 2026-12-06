package gateway

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// ctxProbeAdapter honors ctx: canceled callers fail, live callers
// succeed. It proves dispatch threads the request context into
// blocking adapter calls (H3).
type ctxProbeAdapter struct{}

func (ctxProbeAdapter) Start(context.Context, BuildAssignment) (string, <-chan AgentEvent, error) {
	ch := make(chan AgentEvent)
	close(ch)
	return "ref", ch, nil
}

func (ctxProbeAdapter) Continue(context.Context, string, UserInput) (<-chan AgentEvent, error) {
	ch := make(chan AgentEvent)
	close(ch)
	return ch, nil
}

func (ctxProbeAdapter) Status(ctx context.Context, ref string) (AgentStatus, error) {
	if err := ctx.Err(); err != nil {
		return AgentStatus{}, err
	}
	return AgentStatus{Alive: true, SessionRef: ref}, nil
}

func (ctxProbeAdapter) Cancel(context.Context, string) error { return nil }

func (ctxProbeAdapter) Collect(ctx context.Context, _ string, _ Manifest) ([]Artifact, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []Artifact{{Path: "a.txt", Digest: "d"}}, nil
}

func h3Server(t *testing.T) *Server {
	t.Helper()
	s := f4Server(t, t.TempDir(), ctxProbeAdapter{})
	if err := s.Sessions.Create("b1", SessionRecord{BuildID: "b1", SessionRef: "ref", State: SessionRunning}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestH3StatusHonorsCtx(t *testing.T) {
	s := h3Server(t)
	code, body := s.statusBuild(context.Background(), "b1")
	if code != 200 || !strings.Contains(string(body), `"agent_alive":true`) {
		t.Fatalf("live: code=%d body=%s", code, body)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, body = s.statusBuild(ctx, "b1")
	if code != 200 {
		t.Fatalf("canceled: code=%d", code)
	}
	// Status errors degrade to not-alive (by design); cancellation
	// must reach the adapter, so alive flips to false.
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["agent_alive"] != false {
		t.Fatalf("canceled ctx still alive: %s", body)
	}
}

func TestH3FetchHonorsCtx(t *testing.T) {
	s := h3Server(t)
	payload := map[string]any{"manifest": map[string]any{
		"entries": []any{map[string]any{"path": "a.txt", "kind": "report"}}}}
	code, _ := s.fetchArtifact(context.Background(), "b1", payload)
	if code != 200 {
		t.Fatalf("live: code=%d", code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, body := s.fetchArtifact(ctx, "b1", payload)
	if code != 500 || !strings.Contains(string(body), "collect failed") {
		t.Fatalf("canceled: code=%d body=%s", code, body)
	}
}
