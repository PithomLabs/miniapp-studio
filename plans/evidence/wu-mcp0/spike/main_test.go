package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// In-memory full-stack: client session against the spike server.
func TestSpikePingInMemory(t *testing.T) {
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	srv := newSpikeServer()
	go func() { _ = srv.Run(ctx, st) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "spike-test", Version: "0.0.0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "studio.ping" {
		t.Fatalf("tools = %+v", tools.Tools)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "studio.ping"})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Content[0].(*mcp.TextContent).Text
	if got != `{"pong":true,"server":"studio-spike"}` {
		t.Fatalf("reply = %q", got)
	}
}

// Streamable HTTP through a real loopback socket.
func TestSpikePingStreamableHTTP(t *testing.T) {
	ctx := context.Background()
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return newSpikeServer() }, nil)
	srv := httptest.NewServer(h)
	defer srv.Close()
	ct := &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "spike-test", Version: "0.0.0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "studio.ping"})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Content[0].(*mcp.TextContent).Text
	if got != `{"pong":true,"server":"studio-spike"}` {
		t.Fatalf("reply = %q", got)
	}
}
