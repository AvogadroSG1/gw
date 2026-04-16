package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search for files in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]

		params := mcp.NewParams(mcpClient.Email()).
			Set("query", query)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "search_drive_files", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "search_drive_files", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveCmd.AddCommand(driveSearchCmd)
}
