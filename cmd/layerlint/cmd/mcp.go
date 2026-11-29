package cmd

import (
	"log"
	"os"

	"github.com/spf13/cobra"
	mcpserver "github.com/vviveksharma/layerLint/internal/mcp"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start the LayerLint MCP server over stdio for AI agents",
	Long: `Start a Model Context Protocol (MCP) server over stdio so
MCP-compatible clients (Claude Code, Cursor, Codex, VS Code) can scan and lint
Dockerfiles directly.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		log.SetOutput(os.Stderr)
		return mcpserver.RunStdio(cmd.Context(), version)
	},
}
