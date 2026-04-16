package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Google Docs in a folder",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		folder, _ := cmd.Flags().GetString("folder")

		params := mcp.NewParams(mcpClient.Email()).
			SetIfNotEmpty("folder_id", folder)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "list_docs_in_folder", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_docs_in_folder", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docListCmd.Flags().String("folder", "", "folder ID to list docs from")
	docCmd.AddCommand(docListCmd)
}
