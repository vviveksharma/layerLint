package mcpserver

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPTools(t *testing.T) {
	ctx := context.Background()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()

	srv := NewServer("1.0.0")
	ss, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect failed: %v", err)
	}
	defer ss.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect failed: %v", err)
	}
	defer cs.Close()

	// 1. Verify all tools register cleanly
	toolsRes, err := cs.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil || len(toolsRes.Tools) == 0 {
		t.Fatalf("expected registered tools, got err=%v count=%d", err, len(toolsRes.Tools))
	}

	// 2. Call lint_dockerfile with a known anti-pattern
	callRes, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "lint_dockerfile",
		Arguments: map[string]any{
			"content": "FROM golang:latest\nCOPY . .\nRUN go mod download\n",
		},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if callRes.IsError {
		t.Fatalf("expected valid scan output, got tool error: %+v", callRes.Content)
	}
}
