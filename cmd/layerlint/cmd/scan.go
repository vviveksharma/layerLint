package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vviveksharma/layerLint/internal/discover"
	"github.com/vviveksharma/layerLint/internal/dockerfile"
	"github.com/vviveksharma/layerLint/internal/models"
	"github.com/vviveksharma/layerLint/internal/report"
	"github.com/vviveksharma/layerLint/internal/scanner"
)

var (
	dockerfilePath string
	dockerfileSet  bool
	outputFormat   string
	outputPath     string
	failOnSeverity string
)

var scanCmd = &cobra.Command{
	Use:   "scan [path ...]",
	Short: "Scan Dockerfiles for build cache issues",
	Long: `Scan Dockerfiles for layer caching anti-patterns.

Paths may be files or directories. Directories are searched recursively for
Dockerfile, Dockerfile.*, and *.dockerfile (skipping .git, node_modules, vendor).

Supports multiple output formats:
  - text (default): Human-readable output
  - json: Machine-readable JSON format (see docs/schema/report.schema.json)
  - sarif: SARIF format for GitHub Security integration
  - html: HTML report for sharing

Exit codes:
  0  no findings at/above --fail-on-severity
  1  findings at/above threshold
  2  usage, parse, or runtime error`,
	Example: `  # Scan the current directory recursively
  layerlint scan .

  # Scan specific files
  layerlint scan Dockerfile Dockerfile.prod

  # Backwards-compatible flag
  layerlint scan --dockerfile Dockerfile

  # JSON report
  layerlint scan . --format json --output report.json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targets, err := collectTargets(args)
		if err != nil {
			return exitErr(err.Error())
		}

		var allFindings []models.Finding
		for _, target := range targets {
			instructions, err := dockerfile.Parse(target)
			if err != nil {
				return exitErr(fmt.Sprintf("failed to parse %s: %v", target, err))
			}
			allFindings = append(allFindings, scanner.ScanDockerfile(target, instructions)...)
		}

		format, err := report.ParseFormat(outputFormat)
		if err != nil {
			return exitErr(err.Error())
		}

		if err := report.Generate(allFindings, format, outputPath); err != nil {
			return exitErr(fmt.Sprintf("failed to generate report: %v", err))
		}

		if shouldFail(allFindings, failOnSeverity) {
			return exitFindings(fmt.Sprintf("found issues at or above %q severity", failOnSeverity))
		}
		return nil
	},
}

func collectTargets(args []string) ([]string, error) {
	var paths []string
	paths = append(paths, args...)
	if dockerfileSet || (len(args) == 0 && dockerfilePath != "") {
		// Keep --dockerfile working; when no args, default path still applies.
		if dockerfilePath != "" {
			paths = append(paths, dockerfilePath)
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("provide a path or --dockerfile")
	}
	return discover.ResolveTargets(paths)
}

func shouldFail(findings []models.Finding, threshold string) bool {
	if len(findings) == 0 {
		return false
	}

	severityLevels := map[string]int{
		"low":    1,
		"medium": 2,
		"high":   3,
	}

	threshold = strings.ToLower(threshold)
	thresholdLevel, ok := severityLevels[threshold]
	if !ok {
		// Unknown threshold: treat as medium.
		thresholdLevel = 2
	}

	for _, f := range findings {
		if severityLevels[strings.ToLower(f.Severity)] >= thresholdLevel {
			return true
		}
	}
	return false
}

func init() {
	scanCmd.Flags().StringVar(&dockerfilePath, "dockerfile", "Dockerfile", "Path to Dockerfile (backwards compatible; prefer positional paths)")
	scanCmd.Flags().StringVarP(&outputFormat, "format", "f", "text", "Output format (text, json, sarif, html)")
	scanCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path (default: stdout)")
	scanCmd.Flags().StringVar(&failOnSeverity, "fail-on-severity", "medium", "Fail if issues at or above this severity are found (low, medium, high)")
	scanCmd.PreRun = func(cmd *cobra.Command, args []string) {
		dockerfileSet = cmd.Flags().Changed("dockerfile")
	}
}
