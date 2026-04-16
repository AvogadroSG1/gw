package main

import (
	"fmt"
	"os"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docExportCmd = &cobra.Command{
	Use:   "export <doc-id>",
	Short: "Export a Google Doc to markdown or PDF",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		format, _ := cmd.Flags().GetString("format")
		outFile, _ := cmd.Flags().GetString("file")

		// Choose tool based on format.
		tool := "get_doc_as_markdown"
		if format == "pdf" {
			tool = "export_doc_to_pdf"
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, tool, params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), tool, params)
		if err != nil {
			return err
		}

		// Write to file if -f is set.
		if outFile != "" {
			text := result.TextContent()
			if err := os.WriteFile(outFile, []byte(text), 0644); err != nil {
				return fmt.Errorf("write file: %w", err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Written to %s\n", outFile)
			return nil
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docExportCmd.Flags().StringP("format", "", "md", "export format: md or pdf")
	docExportCmd.Flags().StringP("file", "f", "", "write output to file instead of stdout")
	docCmd.AddCommand(docExportCmd)
}
