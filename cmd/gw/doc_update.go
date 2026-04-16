package main

import (
	"encoding/json"
	"fmt"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var docUpdateCmd = &cobra.Command{
	Use:   "update <doc-id> [file | -]",
	Short: "Replace the entire content of a Google Doc",
	Long: `Replace the entire content of a Google Doc with new content.

First reads the document to determine its length, then replaces the full
content using modify_doc_text. Content is read from a file argument,
explicit stdin via "-", or implicitly from piped stdin.

Examples:
  gw doc update DOC_ID revised.md
  echo "replacement" | gw doc update DOC_ID`,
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
			Set("text", string(data))

		if viper.GetBool("dry_run") {
			printDryRun(cmd, "modify_doc_text", params)
			return nil
		}

		// Step 1: Get current doc content to learn the document length.
		readParams := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID)

		readResult, err := mcpClient.CallTool(cmd.Context(), "get_doc_content", readParams)
		if err != nil {
			return fmt.Errorf("read document for length: %w", err)
		}

		// Try to extract content length from the result.
		contentLen, err := extractContentLength(readResult)
		if err != nil {
			return fmt.Errorf("could not determine document length (try 'gw doc append' instead): %w", err)
		}

		// Step 2: Replace the full content.
		params.Set("start_index", 1).
			Set("end_index", contentLen)

		result, err := mcpClient.CallTool(cmd.Context(), "modify_doc_text", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFormat)
	},
}

func init() {
	docCmd.AddCommand(docUpdateCmd)
}

// extractContentLength attempts to determine the document content length from
// a get_doc_content result. It looks for a "body.content" array and finds
// the maximum endIndex, or falls back to the text content length.
func extractContentLength(result *mcp.ToolResult) (int, error) {
	text := result.TextContent()
	if text == "" {
		return 0, fmt.Errorf("empty document content")
	}

	// Try to parse as JSON to find endIndex.
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &doc); err == nil {
		// Look for an endIndex field at the top level.
		if raw, ok := doc["endIndex"]; ok {
			var idx int
			if err := json.Unmarshal(raw, &idx); err == nil {
				return idx, nil
			}
		}
	}

	// Fallback: use the text length as an approximation.
	// Google Docs uses 1-based indexing, so the end index is len+1.
	return len(text), nil
}
