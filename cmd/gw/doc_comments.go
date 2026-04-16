package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docCommentsCmd = &cobra.Command{
	Use:   "comments <doc-id>",
	Short: "List comments on a Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]

		params := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "list_document_comments", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_document_comments", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docCmd.AddCommand(docCommentsCmd)
}
