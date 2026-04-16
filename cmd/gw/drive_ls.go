package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveLsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List items in a Drive folder",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		folder, _ := cmd.Flags().GetString("folder")

		params := mcp.NewParams(mcpClient.Email()).
			SetIfNotEmpty("folder_id", folder)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "list_drive_items", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_drive_items", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveLsCmd.Flags().String("folder", "", "folder ID to list")
	driveCmd.AddCommand(driveLsCmd)
}
