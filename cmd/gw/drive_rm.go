package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveRmCmd = &cobra.Command{
	Use:   "rm <file-id>",
	Short: "Trash a file in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			Set("trashed", true)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "update_drive_file", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "update_drive_file", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveCmd.AddCommand(driveRmCmd)
}
