package report

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/vviveksharma/layerLint/internal/models"
)

const SchemaVersion = "1.0.0"

type JSONReport struct {
	SchemaVersion string        `json:"schema_version"`
	Tool          string        `json:"tool"`
	Version       string        `json:"version,omitempty"`
	Findings      []JSONFinding `json:"findings"`
	Summary       Summary       `json:"summary"`
}

type JSONFinding struct {
	RuleID     string `json:"rule_id"`
	Severity   string `json:"severity"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

type Summary struct {
	Total      int            `json:"total"`
	BySeverity map[string]int `json:"by_severity"`
}

func BuildJSONReport(findings []models.Finding, toolVersion string) JSONReport {
	summary := Summary{
		Total:      len(findings),
		BySeverity: map[string]int{"low": 0, "medium": 0, "high": 0},
	}

	jsonFindings := make([]JSONFinding, 0, len(findings))
	for _, f := range findings {
		jsonFindings = append(jsonFindings, JSONFinding{
			RuleID:     f.RuleID,
			Severity:   f.Severity,
			File:       f.File,
			Line:       f.Line,
			Title:      f.Title,
			Message:    f.Message,
			Suggestion: f.Suggestion,
		})
		summary.BySeverity[f.Severity]++
	}

	return JSONReport{
		SchemaVersion: SchemaVersion,
		Tool:          "LayerLint",
		Version:       toolVersion,
		Findings:      jsonFindings,
		Summary:       summary,
	}
}

func GenerateJSON(findings []models.Finding, outputPath string) error {
	report := BuildJSONReport(findings, ToolVersion)

	jsonData, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	jsonData = append(jsonData, '\n')

	if outputPath == "" || outputPath == "-" {
		fmt.Print(string(jsonData))
		return nil
	}

	return os.WriteFile(outputPath, jsonData, 0644)
}

// ToolVersion is set by the CLI at startup (optional).
var ToolVersion string
