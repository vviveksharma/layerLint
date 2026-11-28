package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestBuildJSONReportSchemaShape(t *testing.T) {
	findings := []models.Finding{
		{
			RuleID:     "dockerfile/run-as-root",
			Severity:   "high",
			File:       "Dockerfile",
			Line:       10,
			Title:      "Container runs as root",
			Message:    "no USER",
			Suggestion: "Add USER",
		},
		{
			RuleID:   "dockerfile/build-without-cache-mount",
			Severity: "low",
			File:     "Dockerfile",
			Line:     4,
		},
	}

	report := BuildJSONReport(findings, "1.2.3")
	if report.SchemaVersion != SchemaVersion {
		t.Fatalf("schema_version=%q", report.SchemaVersion)
	}
	if report.Summary.Total != 2 {
		t.Fatalf("total=%d", report.Summary.Total)
	}
	if report.Summary.BySeverity["high"] != 1 || report.Summary.BySeverity["low"] != 1 {
		t.Fatalf("by_severity=%v", report.Summary.BySeverity)
	}
	if report.Findings[0].RuleID != "dockerfile/run-as-root" {
		t.Fatalf("rule_id=%q", report.Findings[0].RuleID)
	}

	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schema_version", "tool", "findings", "summary"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("missing key %q", key)
		}
	}
	finding0 := decoded["findings"].([]any)[0].(map[string]any)
	for _, key := range []string{"rule_id", "severity", "file", "line", "title", "message", "suggestion"} {
		if _, ok := finding0[key]; !ok {
			t.Fatalf("finding missing %q", key)
		}
	}
	summary := decoded["summary"].(map[string]any)
	if _, ok := summary["by_severity"]; !ok {
		t.Fatal("summary missing by_severity")
	}
}

func TestGenerateJSONWritesFile(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "report.json")
	ToolVersion = "test"
	err := GenerateJSON([]models.Finding{{
		RuleID:   "dockerfile/add-instead-of-copy",
		Severity: "low",
		File:     "Dockerfile",
		Line:     1,
		Title:    "ADD",
	}}, out)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var report JSONReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.SchemaVersion != "1.0.0" {
		t.Fatalf("got %q", report.SchemaVersion)
	}
}
