package rules

import (
	"strings"

	"github.com/vviveksharma/layerLint/internal/models"
)

type ManifestWithoutLockfile struct{}

func (r ManifestWithoutLockfile) ID() string {
	return "dockerfile/manifest-without-lockfile"
}

func (r ManifestWithoutLockfile) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	copiedFiles := map[string]bool{}

	for _, ins := range instructions {

		if ins.Command == "FROM" {
			copiedFiles = map[string]bool{}
			continue
		}

		if isCopyOrAdd(ins.Command) {
			for _, copied := range extractSourceFiles(ins.Args) {
				copiedFiles[copied] = true
			}
		}

		if ins.Command != "RUN" {
			continue
		}

		if strings.Contains(ins.Args, "npm ci") {
			if copiedFiles["package.json"] && !copiedFiles["package-lock.json"] {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityHigh,
					File:       file,
					Line:       ins.Line,
					Title:      "npm ci runs without package-lock.json",
					Message:    "npm ci should run after both package.json and package-lock.json are copied for reproducible installs and better cache reuse.",
					Suggestion: "Copy package.json and package-lock.json before running npm ci.",
				})
			}
		}

		if strings.Contains(ins.Args, "go mod download") {
			if copiedFiles["go.mod"] && !copiedFiles["go.sum"] {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityMedium,
					File:       file,
					Line:       ins.Line,
					Title:      "go mod download runs without go.sum",
					Message:    "go mod download should usually run after both go.mod and go.sum are copied to improve cache reuse and dependency correctness.",
					Suggestion: "Copy go.mod and go.sum before running go mod download.",
				})
			}
		}

		if strings.Contains(ins.Args, "yarn install") {
			if copiedFiles["package.json"] && !copiedFiles["yarn.lock"] {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityHigh,
					File:       file,
					Line:       ins.Line,
					Title:      "yarn install runs without yarn.lock",
					Message:    "yarn install should run after both package.json and yarn.lock are copied for reproducible installs.",
					Suggestion: "Copy package.json and yarn.lock before running yarn install.",
				})
			}
		}

		if strings.Contains(ins.Args, "pnpm install") {
			if copiedFiles["package.json"] && !copiedFiles["pnpm-lock.yaml"] {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityHigh,
					File:       file,
					Line:       ins.Line,
					Title:      "pnpm install runs without pnpm-lock.yaml",
					Message:    "pnpm install should run after both package.json and pnpm-lock.yaml are copied for reproducible installs.",
					Suggestion: "Copy package.json and pnpm-lock.yaml before running pnpm install.",
				})
			}
		}
	}

	return findings
}
