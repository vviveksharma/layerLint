package rules

import (
	"strings"

	"github.com/vviveksharma/layerLint/internal/models"
)

type UnpinnedBaseImageTag struct{}

func (r UnpinnedBaseImageTag) ID() string {
	return "dockerfile/unpinned-base-image-tag"
}

func (r UnpinnedBaseImageTag) Check(file string, instructions []models.Instruction) []models.Finding {
	var findings []models.Finding
	for _, ins := range instructions {
		if ins.Command != "FROM" {
			continue
		}

		imageName := extractImageName(ins.Args)

		if isScratchImage(imageName) {
			continue
		}

		if isDigestPinned(imageName) {
			continue
		}

		if isVariableImage(imageName) {
			continue
		}

		if isUnpinnedImage(imageName) {
			findings = append(findings, models.Finding{
				RuleID:     r.ID(),
				Severity:   SeverityMedium,
				File:       file,
				Line:       ins.Line,
				Title:      "Unpinned base image tag detected",
				Message:    "Base image '" + imageName + "' uses ':latest' or no tag (implicit :latest), so builds are not reproducible — the exact image contents can change when the upstream image is updated.",
				Suggestion: "Pin to a specific version tag (e.g., 'golang:1.23.0') for fully reproducible builds, or use a rolling tag like 'golang:latest' or 'golang:bookworm' if you prefer automatic security updates. For maximum supply-chain security, use a digest pin (e.g., 'node@sha256:...').",
			})
		}
	}
	return findings
}

// extractImageName pulls the image reference from a FROM instruction's args.
// Handles --platform= flag and AS alias.
func extractImageName(args string) string {
	args = strings.TrimPrefix(args, "FROM ")
	args = strings.TrimPrefix(args, "from ")

	if strings.HasPrefix(args, "--platform") {
		parts := strings.Fields(args)
		if len(parts) > 1 {

			if strings.Contains(parts[0], "=") {
				args = strings.Join(parts[1:], " ")
			} else if len(parts) > 2 {

				args = strings.Join(parts[2:], " ")
			}
		}
	}

	fields := strings.Fields(args)
	if len(fields) > 0 {
		return fields[0]
	}
	return ""
}

func isUnpinnedImage(imageName string) bool {
	if imageName == "" {
		return false
	}
	if strings.HasSuffix(imageName, ":latest") {
		return true
	}

	lastSlash := strings.LastIndex(imageName, "/")
	imageNamePart := imageName
	if lastSlash != -1 {
		imageNamePart = imageName[lastSlash+1:]
	}

	return !strings.Contains(imageNamePart, ":")
}
