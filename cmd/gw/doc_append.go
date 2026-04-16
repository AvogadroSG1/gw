package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docAppendCmd = &cobra.Command{
	Use:   "append <doc-id> [file | -]",
	Short: "Append content to the end of a Google Doc",
	Long: `Append content to the end of a Google Doc.

Content is read from a file argument, explicit stdin via "-", or implicitly
from piped stdin when the terminal is not a TTY.

Examples:
  gw doc append DOC_ID content.md
  echo "new text" | gw doc append DOC_ID
  gw doc append DOC_ID -`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]

		// Remaining args after doc-id are file args for readContent.
		var fileArgs []string
		if len(args) > 1 {
			fileArgs = args[1:]
		}

		data, err := readContent(fileArgs)
		if err != nil {
			return err
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID).
			Set("text", string(data)).
			Set("end_of_segment", true)

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "modify_doc_text", params)
			return nil
		}

		result, err := mcpClient.CallTool(cmd.Context(), "modify_doc_text", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docCmd.AddCommand(docAppendCmd)
}
