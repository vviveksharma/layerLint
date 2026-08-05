package rules

import (
	"github.com/vviveksharma/layerLint/internal/models"
)

type MissingHealthcheck struct{}

func (r MissingHealthcheck) ID() string {
	return "dockerfile/missing-healthcheck"
}

func (r MissingHealthcheck) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	hasEntrypoint := false
	hasHealthcheck := false
	var lastEntrypointLine int

	for _, ins := range instructions {
		switch ins.Command {
		case "FROM":

			hasEntrypoint = false
			hasHealthcheck = false
			lastEntrypointLine = 0
		case "CMD", "ENTRYPOINT":
			hasEntrypoint = true
			lastEntrypointLine = ins.Line
		case "HEALTHCHECK":
			hasHealthcheck = true
		}
	}

	if hasEntrypoint && !hasHealthcheck {
		findings = append(findings, models.Finding{
			RuleID:		r.ID(),
			Severity:	"medium",
			File:		file,
			Line:		lastEntrypointLine,
			Title:		"Missing HEALTHCHECK instruction",
			Message:	"The container has a CMD/ENTRYPOINT but no HEALTHCHECK. Without it, orchestrators like Kubernetes and Docker cannot detect if the application is actually healthy or just running.",
			Suggestion:	"Add a HEALTHCHECK instruction, e.g., 'HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD curl -f http://localhost:8080/health || exit 1'",
		})
	}

	return findings
}
