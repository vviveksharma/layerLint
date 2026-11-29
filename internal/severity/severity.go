// Package severity defines the severity ordering shared by the CLI and MCP
// server so both apply the same fail-on-severity behavior.
package severity

import (
	"strings"

	"github.com/vviveksharma/layerLint/internal/models"
)

const (
	Low    = "low"
	Medium = "medium"
	High   = "high"

	// Default is the threshold used when none is provided or the value is unknown.
	Default = Medium
)

var levels = map[string]int{
	Low:    1,
	Medium: 2,
	High:   3,
}

// Normalize returns a known severity name in lowercase. Unknown or empty
// thresholds fall back to Default, matching the CLI's historical behavior.
func Normalize(threshold string) string {
	normalized := strings.ToLower(strings.TrimSpace(threshold))
	if _, ok := levels[normalized]; ok {
		return normalized
	}
	return Default
}

// ShouldFail reports whether any finding is at or above the threshold.
// An unknown threshold is treated as Default.
func ShouldFail(findings []models.Finding, threshold string) bool {
	if len(findings) == 0 {
		return false
	}

	thresholdLevel := levels[Normalize(threshold)]
	for _, finding := range findings {
		findingLevel, ok := levels[strings.ToLower(strings.TrimSpace(finding.Severity))]
		if ok && findingLevel >= thresholdLevel {
			return true
		}
	}
	return false
}
