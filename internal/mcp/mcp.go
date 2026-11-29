package mcpserver

import (
	"context"
	"fmt"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vviveksharma/layerLint/internal/discover"
	"github.com/vviveksharma/layerLint/internal/dockerfile"
	"github.com/vviveksharma/layerLint/internal/models"
	"github.com/vviveksharma/layerLint/internal/rules"
	"github.com/vviveksharma/layerLint/internal/scanner"
	"github.com/vviveksharma/layerLint/internal/severity"
)

type ScanPathInput struct {
	Paths          []string `json:"paths" jsonschema:"Files or directories to scan recursively for Dockerfiles"`
	FailOnSeverity string   `json:"fail_on_severity,omitempty" jsonschema:"Minimum severity that fails the scan: low, medium, or high (default medium)"`
}

type LintContentInput struct {
	Content        string `json:"content" jsonschema:"Raw Dockerfile content to validate before writing to disk"`
	FailOnSeverity string `json:"fail_on_severity,omitempty" jsonschema:"Minimum severity that fails the scan: low, medium, or high (default medium)"`
}

type ScanError struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

type ScanOutput struct {
	ScannedFiles []string         `json:"scanned_files"`
	Errors       []ScanError      `json:"errors"`
	FindingCount int              `json:"finding_count"`
	Passed       bool             `json:"passed"`
	Threshold    string           `json:"threshold"`
	Findings     []models.Finding `json:"findings"`
}

type ListRulesInput struct{}

// RuleSummary is the list_rules payload. It omits the bad/good examples to keep
// list responses compact; use explain_rule to fetch a rule's examples.
type RuleSummary struct {
	ID                     string   `json:"id"`
	Slug                   string   `json:"slug"`
	DefaultSeverity        string   `json:"default_severity"`
	SeveritiesEmitted      []string `json:"severities_emitted"`
	Title                  string   `json:"title"`
	Description            string   `json:"description"`
	Why                    string   `json:"why"`
	Impact                 string   `json:"impact"`
	Fix                    string   `json:"fix"`
	Category               string   `json:"category"`
	NeedsFilesystemContext bool     `json:"needs_filesystem_context"`
}

type ListRulesOutput struct {
	Rules []RuleSummary `json:"rules"`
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
		Name:         "scan_path",
		Description:  "Recursively discover and lint Dockerfiles at the given file or directory paths for Docker layer caching anti-patterns. Unparsable files are reported in errors while the rest are still scanned. passed is true when no finding meets fail_on_severity (default medium).",
		Annotations:  readOnlyAnnotations(),
		InputSchema:  schemaFor[ScanPathInput](),
		OutputSchema: schemaFor[ScanOutput](),
	}, handleScanPath)

	mcp.AddTool(server, &mcp.Tool{
		Name:         "lint_dockerfile",
		Description:  "Lint raw Dockerfile content directly in memory before saving or committing. passed is true when no finding meets fail_on_severity (default medium).",
		Annotations:  readOnlyAnnotations(),
		InputSchema:  schemaFor[LintContentInput](),
		OutputSchema: schemaFor[ScanOutput](),
	}, handleLintContent)

	mcp.AddTool(server, &mcp.Tool{
		Name:         "list_rules",
		Description:  "List all built-in LayerLint rules with compact summaries: ID, slug, severities, title, description, why, impact, fix, and category. Code examples are omitted.",
		Annotations:  readOnlyAnnotations(),
		InputSchema:  schemaFor[ListRulesInput](),
		OutputSchema: schemaFor[ListRulesOutput](),
	}, handleListRules)

	mcp.AddTool(server, &mcp.Tool{
		Name:         "explain_rule",
		Description:  "Get one LayerLint rule by ID or slug, including its full metadata and non-empty bad_example and good_example Dockerfile snippets.",
		Annotations:  readOnlyAnnotations(),
		InputSchema:  schemaFor[ExplainRuleInput](),
		OutputSchema: schemaFor[rules.Meta](),
	}, handleExplainRule)

	return server
}

func RunStdio(ctx context.Context, version string) error {
	return NewServer(version).Run(ctx, &mcp.StdioTransport{})
}

func readOnlyAnnotations() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{ReadOnlyHint: true}
}

// schemaFor builds a portable JSON Schema for T. The SDK's default inference
// renders Go slices as ["null", "array"], which some MCP clients cannot map to
// their single-type schema dialect. We replace every slice type used by the
// tools with a plain, non-nullable array schema.
func schemaFor[T any]() *jsonschema.Schema {
	s, err := jsonschema.ForType(reflect.TypeFor[T](), &jsonschema.ForOptions{
		TypeSchemas: portableSliceSchemas(),
	})
	if err != nil {
		panic(fmt.Sprintf("mcp: build schema for %T: %v", *new(T), err))
	}
	return s
}

func portableSliceSchemas() map[reflect.Type]*jsonschema.Schema {
	stringArray := &jsonschema.Schema{
		Type:  "array",
		Items: &jsonschema.Schema{Type: "string"},
	}
	base := &jsonschema.ForOptions{
		TypeSchemas: map[reflect.Type]*jsonschema.Schema{
			reflect.TypeFor[[]string](): stringArray,
		},
	}

	finding, err := jsonschema.ForType(reflect.TypeFor[models.Finding](), base)
	if err != nil {
		panic(fmt.Sprintf("mcp: build finding schema: %v", err))
	}
	summary, err := jsonschema.ForType(reflect.TypeFor[RuleSummary](), base)
	if err != nil {
		panic(fmt.Sprintf("mcp: build rule summary schema: %v", err))
	}
	scanError, err := jsonschema.ForType(reflect.TypeFor[ScanError](), base)
	if err != nil {
		panic(fmt.Sprintf("mcp: build scan error schema: %v", err))
	}

	return map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[[]string]():         stringArray,
		reflect.TypeFor[[]models.Finding](): {Type: "array", Items: finding},
		reflect.TypeFor[[]RuleSummary]():    {Type: "array", Items: summary},
		reflect.TypeFor[[]ScanError]():      {Type: "array", Items: scanError},
	}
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

	threshold := severity.Normalize(in.FailOnSeverity)
	allFindings := make([]models.Finding, 0)
	scannedFiles := make([]string, 0, len(targets))
	scanErrors := make([]ScanError, 0)
	for _, target := range targets {
		instructions, err := dockerfile.Parse(target)
		if err != nil {
			scanErrors = append(scanErrors, ScanError{File: target, Error: err.Error()})
			continue
		}
		scannedFiles = append(scannedFiles, target)
		allFindings = append(allFindings, scanner.ScanDockerfile(target, instructions)...)
	}

	return nil, ScanOutput{
		ScannedFiles: scannedFiles,
		Errors:       scanErrors,
		FindingCount: len(allFindings),
		Passed:       !severity.ShouldFail(allFindings, threshold),
		Threshold:    threshold,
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

	instructions, err := dockerfile.ParseContent(in.Content)
	if err != nil {
		return nil, ScanOutput{}, fmt.Errorf("failed to parse Dockerfile: %w", err)
	}

	// No temp file exists, so filesystem-dependent rules are skipped and every
	// finding is attributed to the virtual "Dockerfile" path.
	findings := scanner.ScanDockerfileContent(instructions)
	if findings == nil {
		findings = make([]models.Finding, 0)
	}
	threshold := severity.Normalize(in.FailOnSeverity)

	return nil, ScanOutput{
		ScannedFiles: []string{"Dockerfile"},
		Errors:       make([]ScanError, 0),
		FindingCount: len(findings),
		Passed:       !severity.ShouldFail(findings, threshold),
		Threshold:    threshold,
		Findings:     findings,
	}, nil
}

func handleListRules(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in ListRulesInput,
) (*mcp.CallToolResult, ListRulesOutput, error) {
	metas := rules.AllMeta()
	summaries := make([]RuleSummary, 0, len(metas))
	for _, m := range metas {
		summaries = append(summaries, summaryFor(m))
	}
	return nil, ListRulesOutput{Rules: summaries}, nil
}

func summaryFor(m rules.Meta) RuleSummary {
	return RuleSummary{
		ID:                     m.ID,
		Slug:                   m.Slug,
		DefaultSeverity:        m.DefaultSeverity,
		SeveritiesEmitted:      m.SeveritiesEmitted,
		Title:                  m.Title,
		Description:            m.Description,
		Why:                    m.Why,
		Impact:                 m.Impact,
		Fix:                    m.Fix,
		Category:               m.Category,
		NeedsFilesystemContext: m.NeedsFilesystemContext,
	}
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
