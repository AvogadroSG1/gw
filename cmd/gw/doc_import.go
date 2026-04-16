package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docImportCmd = &cobra.Command{
	Use:   "import <local-file>",
	Short: "Import a local file into Google Docs",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		folder, _ := cmd.Flags().GetString("folder")
		format, _ := cmd.Flags().GetString("format")

		// Auto-detect format from extension if not specified.
		if format == "" {
			format = detectFormat(filePath)
		}

		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}

		// Warn for large files but proceed.
		const warnSize = 5 * 1024 * 1024
		if len(data) > warnSize {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: file is %d bytes (>5MB)\n", len(data))
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("content", string(data)).
			Set("file_name", filepath.Base(filePath)).
			SetIfNotEmpty("folder_id", folder).
			SetIfNotEmpty("source_format", format)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "import_to_google_doc", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "import_to_google_doc", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docImportCmd.Flags().String("folder", "", "destination folder ID")
	docImportCmd.Flags().String("format", "", "file format: md, html, or docx (auto-detected from extension)")
	docCmd.AddCommand(docImportCmd)
}

// detectFormat maps a file extension to the import format string.
func detectFormat(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".markdown":
		return "md"
	case ".html", ".htm":
		return "html"
	case ".docx":
		return "docx"
	default:
		return ""
	}
}
