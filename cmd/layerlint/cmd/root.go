package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vviveksharma/layerLint/internal/report"
)

var (
	// version is declared in version.go so the release workflow can update it.
	commit = "none"
	date   = "unknown"
)

var rootCmd = &cobra.Command{
	Use:           "layerlint",
	Short:         "Catch Docker layer cache mistakes before they slow down CI.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// SetVersionInfo wires build-time ldflags from package main.
func SetVersionInfo(v, c, d string) {
	if v != "" {
		version = v
	}
	if c != "" {
		commit = c
	}
	if d != "" {
		date = d
	}
	report.ToolVersion = version
	rootCmd.Version = FormatVersion()
}

func FormatVersion() string {
	return fmt.Sprintf("%s (commit=%s date=%s)", version, commit, date)
}

func init() {
	rootCmd.SetVersionTemplate("{{.Version}}\n")
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(rulesCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(mcpCmd)
}

func Execute() {
	report.ToolVersion = version
	if rootCmd.Version == "" {
		rootCmd.Version = FormatVersion()
	}

	if err := rootCmd.Execute(); err != nil {
		var ee *CliError
		if errors.As(err, &ee) {
			if ee.Message != "" {
				fmt.Fprintln(os.Stderr, "Error:", ee.Message)
			}
			os.Exit(ee.Code)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(ExitCodeErr)
	}
}
