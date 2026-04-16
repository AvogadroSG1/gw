package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// printDryRun prints the JSON-RPC payload that would be sent without executing.
func printDryRun(cmd *cobra.Command, tool string, params mcp.Params) {
	payload := map[string]any{
		"tool":      tool,
		"arguments": params,
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

// printResult writes a ToolResult to the command's output. In JSON mode it
// marshals the full result; in text mode it prints the concatenated text content.
func printResult(cmd *cobra.Command, result *mcp.ToolResult, format string) error {
	w := cmd.OutOrStdout()
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(result)
	}
	text := result.TextContent()
	if text != "" {
		fmt.Fprintln(w, text)
	}
	return nil
}

// readContent reads content from a file argument, explicit stdin "-", or
// implicit stdin when the terminal is not a TTY. It returns the raw bytes.
//
// Usage patterns:
//
//	readContent([]string{"file.md"})  -> reads file.md
//	readContent([]string{"-"})        -> reads stdin
//	readContent(nil)                  -> reads stdin if not a TTY, else error
func readContent(fileArgs []string) ([]byte, error) {
	if len(fileArgs) > 0 {
		arg := fileArgs[0]
		if arg == "-" {
			return io.ReadAll(os.Stdin)
		}
		return os.ReadFile(arg)
	}

	// No file arg — read stdin only if it's not a terminal.
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("no input provided: pass a file argument, pipe to stdin, or use -")
	}
	return io.ReadAll(os.Stdin)
}
