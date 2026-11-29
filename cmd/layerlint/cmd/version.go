package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is the version reported when the binary is built without GoReleaser
// ldflags. The release workflow (.github/workflows/updated-version.yml) updates
// this line after each release, so `layerlint version` matches the latest tag.
// GoReleaser still overrides it via -X main.version for release binaries.
var version = "v3.0.1"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print LayerLint version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(FormatVersion())
	},
}
