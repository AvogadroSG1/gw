package main

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Verify connectivity and configuration",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		w := cmd.OutOrStdout()

		fmt.Fprintf(w, "MCP URL:  %s\n", viper.GetString("mcp_url"))
		fmt.Fprintf(w, "Email:    %s\n", mcpClient.Email())
		fmt.Fprintf(w, "Version:  %s\n", resolveVersion())
		fmt.Fprintln(w)

		// Verify connectivity by listing tools.
		tools, err := mcpClient.ListTools(cmd.Context())
		if err != nil {
			fmt.Fprintf(w, "Connection: FAIL (%v)\n", err)
			return err
		}

		fmt.Fprintf(w, "Connection: OK\n")
		fmt.Fprintf(w, "Tools:      %d available\n", len(tools))

		// Drift detection: compare server tools against known list.
		known := knownToolNames()
		serverNames := make(map[string]bool, len(tools))
		for _, t := range tools {
			serverNames[t.Name] = true
		}

		var missing, extra []string
		for _, name := range known {
			if !serverNames[name] {
				missing = append(missing, name)
			}
		}

		knownSet := make(map[string]bool, len(known))
		for _, name := range known {
			knownSet[name] = true
		}
		for _, t := range tools {
			if !knownSet[t.Name] {
				extra = append(extra, t.Name)
			}
		}

		if len(missing) > 0 {
			sort.Strings(missing)
			fmt.Fprintf(w, "\nMissing tools (expected but not found):\n")
			for _, name := range missing {
				fmt.Fprintf(w, "  - %s\n", name)
			}
		}
		if len(extra) > 0 {
			sort.Strings(extra)
			fmt.Fprintf(w, "\nNew tools (found but not in known list):\n")
			for _, name := range extra {
				fmt.Fprintf(w, "  + %s\n", name)
			}
		}

		if len(missing) == 0 && len(extra) == 0 {
			fmt.Fprintf(w, "\nNo tool drift detected.\n")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

// knownToolNames returns the MCP tool names that gw commands depend on.
// Doctor uses this to detect drift between the CLI and the server.
func knownToolNames() []string {
	return []string{
		// Doc commands
		"create_doc",
		"import_to_google_doc",
		"get_doc_as_markdown",
		"export_doc_to_pdf",
		"get_doc_content",
		"modify_doc_text",
		"search_docs",
		"list_docs_in_folder",
		"list_document_comments",
		// Drive commands
		"create_drive_file",
		"list_drive_items",
		"search_drive_files",
		"get_drive_file_content",
		"get_drive_file_download_url",
		"get_drive_shareable_link",
		"manage_drive_access",
		"create_drive_folder",
		"copy_drive_file",
		"update_drive_file",
	}
}
