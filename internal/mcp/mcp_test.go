package mcpserver

import (
	"context"
	"encoding/json"
	"strings"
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

	// 1. All four tools register and are marked read-only.
	toolsRes, err := cs.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(toolsRes.Tools) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(toolsRes.Tools))
	}
	for _, tool := range toolsRes.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is missing ReadOnlyHint annotation", tool.Name)
		}
		// Nullable types (e.g. ["null","array"]) are legal JSON Schema but some
		// MCP clients reject them, so schemas must use a single type per property.
		for kind, schema := range map[string]any{"input": tool.InputSchema, "output": tool.OutputSchema} {
			raw, err := json.Marshal(schema)
			if err != nil {
				t.Fatalf("marshal %s schema for %q: %v", kind, tool.Name, err)
			}
			if strings.Contains(string(raw), `"null"`) {
				t.Errorf("%s schema for %q contains a nullable type: %s", kind, tool.Name, raw)
			}
		}
	}

	// 2. lint_dockerfile with a known anti-pattern.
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

	raw, err := json.Marshal(callRes.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out ScanOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal scan output: %v (%s)", err, raw)
	}

	// 3. broad-copy-before-deps is found, missing-dockerignore is skipped.
	var foundBroadCopy bool
	for _, finding := range out.Findings {
		if finding.RuleID == "dockerfile/broad-copy-before-deps" {
			foundBroadCopy = true
		}
		if finding.RuleID == "dockerfile/missing-dockerignore" {
			t.Errorf("missing-dockerignore must not fire for in-memory content: %+v", finding)
		}
		if finding.File != "Dockerfile" {
			t.Errorf("finding %q has file %q, want %q", finding.RuleID, finding.File, "Dockerfile")
		}
	}
	if !foundBroadCopy {
		t.Fatalf("expected a dockerfile/broad-copy-before-deps finding, got %+v", out.Findings)
	}

	// 4. Neither list_rules nor explain_rule exposes the code examples.
	listRes, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_rules",
		Arguments: map[string]any{},
	})
	if err != nil || listRes.IsError {
		t.Fatalf("list_rules failed: %v %+v", err, listRes)
	}
	var listOut struct {
		Rules []map[string]json.RawMessage `json:"rules"`
	}
	decodeStructured(t, listRes, &listOut)
	if len(listOut.Rules) == 0 {
		t.Fatal("expected rules from list_rules")
	}
	for _, rule := range listOut.Rules {
		if _, ok := rule["bad_example"]; ok {
			t.Error("list_rules must not include bad_example")
		}
		if _, ok := rule["good_example"]; ok {
			t.Error("list_rules must not include good_example")
		}
	}

	explainRes, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "explain_rule",
		Arguments: map[string]any{"rule_id": "broad-copy-before-deps"},
	})
	if err != nil || explainRes.IsError {
		t.Fatalf("explain_rule failed: %v %+v", err, explainRes)
	}
	var explained map[string]json.RawMessage
	decodeStructured(t, explainRes, &explained)
	for _, key := range []string{"bad_example", "good_example"} {
		if _, ok := explained[key]; ok {
			t.Errorf("explain_rule must not include %s", key)
		}
	}
}

func decodeStructured(t *testing.T, res *mcp.CallToolResult, v any) {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("unmarshal structured content: %v (%s)", err, raw)
	}
}
