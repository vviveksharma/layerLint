package severity

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestShouldFail(t *testing.T) {
	finding := func(level string) []models.Finding {
		return []models.Finding{{RuleID: "test", Severity: level}}
	}

	tests := []struct {
		name      string
		findings  []models.Finding
		threshold string
		want      bool
	}{
		{name: "empty findings", findings: nil, threshold: High, want: false},
		{name: "empty findings default", findings: []models.Finding{}, threshold: "", want: false},
		{name: "low meets low", findings: finding(Low), threshold: Low, want: true},
		{name: "low below medium", findings: finding(Low), threshold: Medium, want: false},
		{name: "low below high", findings: finding(Low), threshold: High, want: false},
		{name: "medium meets medium", findings: finding(Medium), threshold: Medium, want: true},
		{name: "medium below high", findings: finding(Medium), threshold: High, want: false},
		{name: "high meets high", findings: finding(High), threshold: High, want: true},
		{name: "high meets low", findings: finding(High), threshold: Low, want: true},
		{name: "unknown threshold acts medium for low", findings: finding(Low), threshold: "critical", want: false},
		{name: "unknown threshold acts medium for medium", findings: finding(Medium), threshold: "critical", want: true},
		{name: "empty threshold acts medium", findings: finding(Medium), threshold: "", want: true},
		{name: "case insensitive", findings: finding(High), threshold: "HIGH", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldFail(tt.findings, tt.threshold); got != tt.want {
				t.Errorf("ShouldFail(%v, %q) = %v, want %v", tt.findings, tt.threshold, got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	for input, want := range map[string]string{
		"low":      Low,
		" MEDIUM ": Medium,
		"High":     High,
		"":         Default,
		"unknown":  Default,
	} {
		if got := Normalize(input); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}
