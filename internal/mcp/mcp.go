package mcpserver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vviveksharma/layerLint/internal/discover"
	"github.com/vviveksharma/layerLint/internal/dockerfile"
	"github.com/vviveksharma/layerLint/internal/models"
	"github.com/vviveksharma/layerLint/internal/rules"
	"github.com/vviveksharma/layerLint/internal/scanner"
)

type ScanPathInput struct {
	Paths []string `json:"paths" jsonschema:"Files or directories to scan recursively for Dockerfiles"`
}

type LintContentInput struct {
	Content string `json:"content" jsonschema:"Raw Dockerfile content to validate before writing to disk"`
}

type ScanOutput struct {
	ScannedFiles []string         `json:"scanned_files"`
	FindingCount int              `json:"finding_count"`
	Passed       bool             `json:"passed"`
	Findings     []models.Finding `json:"findings"`
}

type ListRulesInput struct{}

type ListRulesOutput struct {
	Rules []rules.Meta `json:"rules"`
}

type ExplainRuleInput struct {
	RuleID string `json:"rule_id" jsonschema:"Rule ID to explain (e.g. broad-copy-before-deps)"`
}

func NewServer(version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "layerlint",
		Version: version,
	}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{
			Tools: &mcp.ToolCapabilities{},
		},
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "scan_path",
		Description: "Recursively discover and lint Dockerfiles at the given file or directory paths for Docker layer caching anti-patterns.",
	}, handleScanPath)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "lint_dockerfile",
		Description: "Lint raw Dockerfile content directly in memory before saving or committing.",
	}, handleLintContent)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_rules",
		Description: "List all built-in LayerLint rules with IDs, severities, titles, and descriptions.",
	}, handleListRules)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "explain_rule",
		Description: "Get detailed explanation, bad example, and good example for a specific LayerLint rule ID.",
	}, handleExplainRule)

	return server
}

func RunStdio(ctx context.Context, version string) error {
	return NewServer(version).Run(ctx, &mcp.StdioTransport{})
}

func handleScanPath(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in ScanPathInput,
) (*mcp.CallToolResult, ScanOutput, error) {
	paths := in.Paths
	if len(paths) == 0 {
		paths = []string{"."}
	}

	targets, err := discover.ResolveTargets(paths)
	if err != nil {
		return nil, ScanOutput{}, fmt.Errorf("failed to resolve targets: %w", err)
	}

	allFindings := make([]models.Finding, 0)
	for _, target := range targets {
		instructions, err := dockerfile.Parse(target)
		if err != nil {
			return nil, ScanOutput{}, fmt.Errorf("failed to parse %s: %w", target, err)
		}
		allFindings = append(allFindings, scanner.ScanDockerfile(target, instructions)...)
	}

	return nil, ScanOutput{
		ScannedFiles: targets,
		FindingCount: len(allFindings),
		Passed:       len(allFindings) == 0,
		Findings:     allFindings,
	}, nil
}

func handleLintContent(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in LintContentInput,
) (*mcp.CallToolResult, ScanOutput, error) {
	if in.Content == "" {
		return nil, ScanOutput{}, fmt.Errorf("content cannot be empty")
	}

	tmpDir, err := os.MkdirTemp("", "layerlint-mcp-*")
	if err != nil {
		return nil, ScanOutput{}, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	tmpFile := filepath.Join(tmpDir, "Dockerfile")
	if err := os.WriteFile(tmpFile, []byte(in.Content), 0600); err != nil {
		return nil, ScanOutput{}, fmt.Errorf("failed to write temp Dockerfile: %w", err)
	}

	instructions, err := dockerfile.Parse(tmpFile)
	if err != nil {
		return nil, ScanOutput{}, fmt.Errorf("failed to parse Dockerfile: %w", err)
	}

	findings := scanner.ScanDockerfile(tmpFile, instructions)
	if findings == nil {
		findings = make([]models.Finding, 0)
	}

	return nil, ScanOutput{
		ScannedFiles: []string{"Dockerfile"},
		FindingCount: len(findings),
		Passed:       len(findings) == 0,
		Findings:     findings,
	}, nil
}

func handleListRules(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in ListRulesInput,
) (*mcp.CallToolResult, ListRulesOutput, error) {
	return nil, ListRulesOutput{
		Rules: rules.AllMeta(),
	}, nil
}

func handleExplainRule(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in ExplainRuleInput,
) (*mcp.CallToolResult, rules.Meta, error) {
	meta, ok := rules.LookupMeta(in.RuleID)
	if !ok {
		return nil, rules.Meta{}, fmt.Errorf("unknown rule %q", in.RuleID)
	}
	return nil, meta, nil
}
