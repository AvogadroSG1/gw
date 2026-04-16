package main

import (
	"fmt"
	"mime"
	"os"
	"path/filepath"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveUploadCmd = &cobra.Command{
	Use:   "upload <file>",
	Short: "Upload a file to Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		folder, _ := cmd.Flags().GetString("folder")
		mimeType, _ := cmd.Flags().GetString("mime-type")

		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}

		// Auto-detect MIME type from extension if not specified.
		if mimeType == "" {
			mimeType = mime.TypeByExtension(filepath.Ext(filePath))
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("name", filepath.Base(filePath)).
			Set("content", string(data)).
			SetIfNotEmpty("folder_id", folder).
			SetIfNotEmpty("mime_type", mimeType)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "create_drive_file", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_drive_file", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveUploadCmd.Flags().String("folder", "", "destination folder ID")
	driveUploadCmd.Flags().String("mime-type", "", "MIME type (auto-detected from extension)")
	driveCmd.AddCommand(driveUploadCmd)
}
