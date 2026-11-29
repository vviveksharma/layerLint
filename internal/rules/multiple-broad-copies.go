package rules

import (
	"fmt"

	"github.com/vviveksharma/layerLint/internal/models"
)

type MultipleBroadCopies struct{}

func (r MultipleBroadCopies) ID() string {
	return "dockerfile/multiple-broad-copies"
}

func (r MultipleBroadCopies) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	check := 0

	for _, ins := range instructions {

		if ins.Command == "FROM" {
			check = 0
			continue
		}

		if isBroadCopy(ins.Args) {
			check++
			if check > 1 {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityMedium,
					File:       file,
					Line:       ins.Line,
					Title:      "Multiple broad source copies detected",
					Message:    fmt.Sprintf("This is the %dth broad copy operation (COPY . . or ADD . .) in this stage. Multiple broad copies create redundant layers and invalidate cache unnecessarily.", check),
					Suggestion: "Consolidate into a single COPY/ADD operation, or use specific paths instead of broad copies.",
				})
			}
		}
	}
	return findings
}
