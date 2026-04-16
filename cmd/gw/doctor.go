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

// knownToolNames returns the hardcoded list of expected MCP tool names.
// Update this list when the server adds or removes tools.
func knownToolNames() []string {
	return []string{
		// Gmail
		"send_email",
		"search_email",
		"get_email_by_id",
		"reply_to_email",
		"modify_email_labels",
		"get_email_labels",
		"batch_get_emails",
		"batch_modify_emails",
		// Calendar
		"get_calendar_events",
		"create_calendar_event",
		"update_calendar_event",
		"delete_calendar_event",
		"find_free_time",
		// Drive
		"search_drive_files",
		"get_drive_file_content",
		"create_drive_file",
		"update_drive_file",
		"list_drive_items",
		"create_drive_folder",
		"get_drive_file_download_url",
		"get_drive_shareable_link",
		"manage_drive_access",
		"copy_drive_file",
		// Docs
		"create_google_doc",
		"get_doc_content",
		"get_doc_as_markdown",
		"modify_doc_text",
		"search_docs",
		"list_docs_in_folder",
		"export_doc_to_pdf",
		"import_to_google_doc",
		"list_document_comments",
		// Sheets
		"create_spreadsheet",
		"get_spreadsheet_data",
		"update_spreadsheet",
		"batch_update_spreadsheet",
		// Slides
		"create_presentation",
		"get_presentation",
		"add_slide",
		"update_slide",
		// Chat
		"list_chat_spaces",
		"send_chat_message",
		"get_chat_messages",
		// Forms
		"create_form",
		"get_form",
		"update_form",
		"get_form_responses",
		// Tasks
		"list_task_lists",
		"list_tasks",
		"create_task",
		"update_task",
		// Contacts
		"search_contacts",
		// Apps Script
		"run_apps_script",
	}
}
