package rules

import (
	"path/filepath"
	"strings"

	"github.com/vviveksharma/layerLint/internal/models"
)

type CopyingSecretsintoImage struct{}

func (r CopyingSecretsintoImage) ID() string {
	return "dockerfile/copying-secrets-into-image"
}

func (r CopyingSecretsintoImage) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	for _, ins := range instructions {
		if ins.Command != "COPY" && ins.Command != "ADD" {
			continue
		}

		if isInterStageCopy(ins.Args) {
			continue
		}

		sources := extractSourceFiles(ins.Args)
		for _, src := range sources {
			if isSecretFile(src) {
				findings = append(findings, models.Finding{
					RuleID:     r.ID(),
					Severity:   SeverityHigh,
					File:       file,
					Line:       ins.Line,
					Title:      "Sensitive file copied into image",
					Message:    "Detected copying of sensitive file '" + src + "' into the Docker image.",
					Suggestion: "Use build secrets (--mount=type=secret), environment variables at runtime, or ensure sensitive files are in .dockerignore.",
				})
			}
		}
	}
	return findings
}

// isSecretFile checks if a filename matches known secret file patterns.
// Uses basename matching to avoid substring false positives.
func isSecretFile(filename string) bool {
	base := filepath.Base(filename)

	exactMatches := []string{
		".env",
		".env.local",
		".env.production",
		".env.staging",
		"id_rsa",
		"id_dsa",
		"id_ecdsa",
		"id_ed25519",
		".npmrc",
		".aws",
		"credentials",
		".git",
		".gitconfig",
	}
	for _, m := range exactMatches {
		if base == m {
			return true
		}
	}

	secretSuffixes := []string{
		".pem",
		".key",
		".p12",
		".pfx",
		".jks",
	}
	for _, suffix := range secretSuffixes {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}

	return false
}
