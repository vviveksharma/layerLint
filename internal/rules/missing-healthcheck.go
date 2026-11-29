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
	hasExpose := false
	var lastEntrypointLine int

	for _, ins := range instructions {
		switch ins.Command {
		case "FROM":
			// Reset per stage so only the final stage is evaluated.
			hasEntrypoint = false
			hasHealthcheck = false
			hasExpose = false
			lastEntrypointLine = 0
		case "CMD", "ENTRYPOINT":
			hasEntrypoint = true
			lastEntrypointLine = ins.Line
		case "HEALTHCHECK":
			hasHealthcheck = true
		case "EXPOSE":
			hasExpose = true
		}
	}

	// Only flag networked services (EXPOSE present). CLI images with an
	// ENTRYPOINT but no listening ports do not need a HEALTHCHECK.
	if hasEntrypoint && hasExpose && !hasHealthcheck {
		findings = append(findings, models.Finding{
			RuleID:     r.ID(),
			Severity:   SeverityMedium,
			File:       file,
			Line:       lastEntrypointLine,
			Title:      "Missing HEALTHCHECK instruction",
			Message:    "The container exposes a port and has a CMD/ENTRYPOINT but no HEALTHCHECK. Without it, orchestrators cannot detect if the service is healthy or just running.",
			Suggestion: "Add a HEALTHCHECK instruction appropriate for the service, e.g. 'HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD curl -f http://localhost:8080/health || exit 1'",
		})
	}

	return findings
}
