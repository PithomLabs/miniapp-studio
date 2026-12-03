// Command mcp-spike is a disposable WU-MCP0 transport-compatibility probe.
// It is NOT Studio code: one fixed tool, no secrets, no database, no auth.
// Proves a real local client can connect over stdio and Streamable HTTP.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func newSpikeServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "studio-spike", Version: "0.0.0"}, nil)
	s.AddTool(&mcp.Tool{Name: "studio.ping", Description: "Fixed transport-probe reply. No inputs, no secrets, no side effects.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}}},
		func(_ context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: `{"pong":true,"server":"studio-spike"}`}},
			}, nil
		})
	return s
}

func main() {
	mode := flag.String("mode", "stdio", "transport: stdio or http")
	addr := flag.String("addr", "127.0.0.1:18789", "loopback listen address for http mode")
	flag.Parse()
	ctx := context.Background()
	switch *mode {
	case "stdio":
		if err := newSpikeServer().Run(ctx, &mcp.StdioTransport{}); err != nil {
			fmt.Fprintln(os.Stderr, "stdio:", err)
			os.Exit(1)
		}
	case "http":
		h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return newSpikeServer() }, nil)
		srv := &http.Server{Addr: *addr, Handler: h}
		fmt.Fprintln(os.Stderr, "listening on", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, "http:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown mode", *mode)
		os.Exit(2)
	}
}
