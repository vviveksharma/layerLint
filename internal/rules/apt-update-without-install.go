package rules

import (
	"strings"

	"github.com/vviveksharma/layerLint/internal/models"
)

type AptUpdateWithoutInstall struct{}

func (r AptUpdateWithoutInstall) ID() string {
	return "dockerfile/apt-update-without-install"
}

func (r AptUpdateWithoutInstall) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	for _, ins := range instructions {
		if ins.Command != "RUN" {
			continue
		}
		if strings.Contains(ins.Args, "apt-get update") {
			hasInstall := strings.Contains(ins.Args, "apt-get install")

			if !hasInstall {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityMedium,
					File:       file,
					Line:       ins.Line,
					Title:      "apt-get update without install in same layer",
					Message:    "Running apt-get update in a separate RUN creates a cached layer that may become stale.",
					Suggestion: "Combine apt-get update and apt-get install in the same RUN: RUN apt-get update && apt-get install -y <packages>",
				})
			}

			hasCleanup := strings.Contains(ins.Args, "rm -rf /var/lib/apt/lists")
			if !hasCleanup {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityLow,
					File:       file,
					Line:       ins.Line,
					Title:      "apt-get update without list cleanup",
					Message:    "The apt package lists are not cleaned up after install, adding unnecessary size to the image layer.",
					Suggestion: "Add cleanup at the end of the RUN: && rm -rf /var/lib/apt/lists/*",
				})
			}
		}

		if strings.Contains(ins.Args, "apt-get install") {
			hasNoRecommends := strings.Contains(ins.Args, "--no-install-recommends")
			if !hasNoRecommends {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityMedium,
					File:       file,
					Line:       ins.Line,
					Title:      "apt-get install without --no-install-recommends",
					Message:    "apt-get install is called without '--no-install-recommends', which causes unnecessary recommended packages to be installed, increasing image size and attack surface.",
					Suggestion: "Add --no-install-recommends to the apt-get install command: RUN apt-get update && apt-get install -y --no-install-recommends <packages> && rm -rf /var/lib/apt/lists/*",
				})
			}
		}
	}
	return findings
}
