package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docCreateCmd = &cobra.Command{
	Use:   "create <title>",
	Short: "Create a new Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		content, _ := cmd.Flags().GetString("content")

		params := mcp.NewParams(mcpClient.Email()).
			Set("title", title).
			SetIfNotEmpty("content", content)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "create_google_doc", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_google_doc", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docCreateCmd.Flags().String("content", "", "initial document content")
	docCmd.AddCommand(docCreateCmd)
}
