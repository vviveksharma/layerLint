package main

import (
	"github.com/vviveksharma/layerLint/cmd/layerlint/cmd"
)

// Populated by GoReleaser ldflags (-X main.version=...).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cmd.SetVersionInfo(version, commit, date)
	cmd.Execute()
}
