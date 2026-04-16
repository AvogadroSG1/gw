package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveCpCmd = &cobra.Command{
	Use:   "cp <file-id>",
	Short: "Copy a file in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		folder, _ := cmd.Flags().GetString("folder")

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			SetIfNotEmpty("folder_id", folder)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "copy_drive_file", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "copy_drive_file", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveCpCmd.Flags().String("folder", "", "destination folder ID")
	driveCmd.AddCommand(driveCpCmd)
}
