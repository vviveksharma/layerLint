package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vviveksharma/layerLint/internal/rules"
)

var rulesFormat string

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "List and explain LayerLint rules",
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all built-in rules",
	RunE: func(cmd *cobra.Command, args []string) error {
		switch strings.ToLower(rulesFormat) {
		case "json":
			data, err := rules.RenderJSON()
			if err != nil {
				return exitErr(err.Error())
			}
			_, err = cmd.OutOrStdout().Write(data)
			return err
		case "text", "":
			_, err := fmt.Fprint(cmd.OutOrStdout(), rules.RenderText())
			return err
		default:
			return exitErr(fmt.Sprintf("unknown format %q (supported: text, json)", rulesFormat))
		}
	},
}

var rulesDocsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Render the rules reference as markdown",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := fmt.Fprint(cmd.OutOrStdout(), rules.RenderMarkdown())
		return err
	},
}

var rulesExplainCmd = &cobra.Command{
	Use:   "explain <rule-id>",
	Short: "Explain a single rule",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		meta, ok := rules.LookupMeta(args[0])
		if !ok {
			return exitErr(fmt.Sprintf("unknown rule %q (try: layerlint rules list)", args[0]))
		}
		fmt.Fprintf(cmd.OutOrStdout(), "ID:          %s\n", meta.ID)
		fmt.Fprintf(cmd.OutOrStdout(), "Severity:    %s\n", meta.DefaultSeverity)
		fmt.Fprintf(cmd.OutOrStdout(), "Title:       %s\n", meta.Title)
		fmt.Fprintf(cmd.OutOrStdout(), "\n%s\n", meta.Description)
		if meta.BadExample != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "\nBad example:\n%s\n", meta.BadExample)
		}
		if meta.GoodExample != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "\nGood example:\n%s\n", meta.GoodExample)
		}
		return nil
	},
}

func init() {
	rulesListCmd.Flags().StringVarP(&rulesFormat, "format", "f", "text", "Output format (text, json)")
	rulesCmd.AddCommand(rulesListCmd)
	rulesCmd.AddCommand(rulesDocsCmd)
	rulesCmd.AddCommand(rulesExplainCmd)
}
