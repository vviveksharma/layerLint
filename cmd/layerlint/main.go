package main

import (
	"github.com/vviveksharma/layerLint/cmd/layerlint/cmd"
)

// Populated by GoReleaser ldflags (-X main.version=...). Empty defaults keep
// the checked-in version in cmd/layerlint/cmd/version.go for local builds.
var (
	version = ""
	commit  = ""
	date    = ""
)

func main() {
	cmd.SetVersionInfo(version, commit, date)
	cmd.Execute()
}
