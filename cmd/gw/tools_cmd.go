package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var toolsCmd = &cobra.Command{
	Use:   "tools",
	Short: "List available MCP tools",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		tools, err := mcpClient.ListTools(cmd.Context())
		if err != nil {
			return err
		}

		w := cmd.OutOrStdout()

		if outputFormat == "json" {
			enc := json.NewEncoder(w)
			enc.SetIndent("", "  ")
			return enc.Encode(tools)
		}

		for _, t := range tools {
			fmt.Fprintf(w, "%-40s %s\n", t.Name, t.Description)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(toolsCmd)
}
