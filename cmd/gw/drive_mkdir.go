package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveMkdirCmd = &cobra.Command{
	Use:   "mkdir <name>",
	Short: "Create a folder in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		parent, _ := cmd.Flags().GetString("parent")

		params := mcp.NewParams(mcpClient.Email()).
			Set("name", name).
			SetIfNotEmpty("parent_folder_id", parent)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "create_drive_folder", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_drive_folder", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveMkdirCmd.Flags().String("parent", "", "parent folder ID")
	driveCmd.AddCommand(driveMkdirCmd)
}
