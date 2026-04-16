package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var driveShareCmd = &cobra.Command{
	Use:   "share <file-id>",
	Short: "Get a shareable link or manage access for a Drive file",
	Long: `Get a shareable link or manage access for a Drive file.

Without flags, returns a shareable link. With --email, grants access to
the specified user with the given --role (default: reader).

Examples:
  gw drive share FILE_ID
  gw drive share FILE_ID --email user@example.com --role writer`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		email, _ := cmd.Flags().GetString("email")
		role, _ := cmd.Flags().GetString("role")

		// Choose tool based on whether --email is set.
		if email != "" {
			params := mcp.NewParams(mcpClient.Email()).
				Set("file_id", fileID).
				Set("email", email).
				SetIfNotEmpty("role", role)

			if viper.GetBool("dry_run") {
				printDryRun(cmd, "manage_drive_access", params)
				return nil
			}

			result, err := mcpClient.CallTool(cmd.Context(), "manage_drive_access", params)
			if err != nil {
				return err
			}

			return printResult(cmd, result, outputFormat)
		}

		// No email — get shareable link.
		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "get_drive_shareable_link", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_drive_shareable_link", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	driveShareCmd.Flags().String("email", "", "email address to share with (triggers manage_drive_access)")
	driveShareCmd.Flags().String("role", "reader", "role to grant: reader, writer, commenter")
	driveCmd.AddCommand(driveShareCmd)
}
