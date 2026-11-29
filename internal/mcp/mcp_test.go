package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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

	// 4. list_rules exposes compact summaries without the code examples.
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
	if _, ok := explained["id"]; !ok {
		t.Fatal("explain_rule response is missing id")
	}
}

func TestScanPathContinuesAfterParseError(t *testing.T) {
	cs := newTestClient(t)
	ctx := context.Background()

	dir := t.TempDir()
	valid := filepath.Join(dir, "Dockerfile.valid")
	invalid := filepath.Join(dir, "Dockerfile.invalid")
	if err := os.WriteFile(valid, []byte("FROM golang:latest\nCOPY . .\nRUN go mod download\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalid, []byte("# no instructions\n"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_path",
		Arguments: map[string]any{
			"paths": []string{valid, invalid},
		},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected partial results, got tool error: %+v", res.Content)
	}

	var out ScanOutput
	decodeStructured(t, res, &out)
	if len(out.Errors) != 1 {
		t.Fatalf("expected 1 parse error, got %+v", out.Errors)
	}
	if out.Errors[0].File != invalid || out.Errors[0].Error == "" {
		t.Errorf("unexpected parse error: %+v", out.Errors[0])
	}
	if len(out.ScannedFiles) != 1 || out.ScannedFiles[0] != valid {
		t.Errorf("scanned_files = %v, want [%s]", out.ScannedFiles, valid)
	}
	if len(out.Findings) == 0 {
		t.Fatal("expected findings from the valid Dockerfile")
	}
	for _, finding := range out.Findings {
		if finding.File != valid {
			t.Errorf("finding attributed to %q, want %q", finding.File, valid)
		}
	}
	if out.Threshold != "medium" {
		t.Errorf("threshold = %q, want medium", out.Threshold)
	}
}

func TestLintContentFailOnSeverity(t *testing.T) {
	cs := newTestClient(t)
	ctx := context.Background()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "lint_dockerfile",
		Arguments: map[string]any{
			"content":          "FROM node:18\nRUN npm ci\n",
			"fail_on_severity": "high",
		},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected valid scan output, got tool error: %+v", res.Content)
	}

	var out ScanOutput
	decodeStructured(t, res, &out)
	if out.Threshold != "high" {
		t.Errorf("threshold = %q, want high", out.Threshold)
	}
	if out.FindingCount == 0 {
		t.Fatal("expected at least one low-severity finding")
	}
	if !out.Passed {
		t.Errorf("passed = false for low findings at high threshold: %+v", out.Findings)
	}
	for _, finding := range out.Findings {
		if finding.Severity != "low" {
			t.Errorf("expected only low findings, got %q (%s)", finding.Severity, finding.RuleID)
		}
	}
}

func newTestClient(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()

	srv := NewServer("1.0.0")
	ss, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect failed: %v", err)
	}
	t.Cleanup(func() { ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect failed: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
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
