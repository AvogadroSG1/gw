package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveURLCmd = &cobra.Command{
	Use:   "url <file-id>",
	Short: "Get a download URL for a Drive file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "get_drive_file_download_url", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_drive_file_download_url", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveCmd.AddCommand(driveURLCmd)
}
