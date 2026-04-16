package main

import (
	"fmt"
	"os"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveMvCmd = &cobra.Command{
	Use:   "mv <file-id>",
	Short: "Move or rename a file in Google Drive",
	Long: `Move or rename a file in Google Drive.

At least one of --name or --folder must be specified.

Examples:
  gw drive mv FILE_ID --name "new-name.txt"
  gw drive mv FILE_ID --folder FOLDER_ID
  gw drive mv FILE_ID --name "new-name.txt" --folder FOLDER_ID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		name, _ := cmd.Flags().GetString("name")
		folder, _ := cmd.Flags().GetString("folder")

		if name == "" && folder == "" {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error: at least one of --name or --folder is required")
			os.Exit(2)
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			SetIfNotEmpty("name", name).
			SetIfNotEmpty("folder_id", folder)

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
	driveMvCmd.Flags().String("name", "", "new file name")
	driveMvCmd.Flags().String("folder", "", "destination folder ID")
	driveCmd.AddCommand(driveMvCmd)
}
