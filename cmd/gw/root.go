package main

import (
	"fmt"
	"os"
	"time"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// mcpClient is the package-level MCP client, initialized in PersistentPreRunE.
var mcpClient *mcp.Client

// outputFormat holds the --output flag value (text or json).
var outputFormat string

var rootCmd = &cobra.Command{
	Use:           "gw",
	Short:         "Google Workspace CLI — talks MCP to the Python daemon",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		// Bind environment variables.
		bindEnv()

		// Skip client initialization for commands that don't need it.
		switch cmd.Name() {
		case "version", "help", "completion":
			return nil
		}

		// Validate required email.
		email := viper.GetString("email")
		if email == "" {
			return fmt.Errorf("email is required: set --email, GW_EMAIL, or USER_GOOGLE_EMAIL")
		}

		// Parse timeout.
		timeoutStr := viper.GetString("timeout")
		timeout, err := time.ParseDuration(timeoutStr)
		if err != nil {
			return fmt.Errorf("invalid timeout %q: %w", timeoutStr, err)
		}

		// Resolve MCP URL.
		mcpURL := viper.GetString("mcp_url")

		// Create client (stored at package level for subcommands).
		mcpClient = mcp.NewClient(mcpURL, email, mcp.WithTimeout(timeout))

		return nil
	},
}

func init() {
	// Defaults for viper keys (applied before env/flag binding).
	viper.SetDefault("mcp_url", "http://localhost:8042/mcp")
	viper.SetDefault("timeout", "30s")

	// Global persistent flags.
	rootCmd.PersistentFlags().StringVar(&outputFormat, "output", "text", "output format: text or json")
	rootCmd.PersistentFlags().Bool("quiet", false, "suppress non-essential output")
	rootCmd.PersistentFlags().String("timeout", "30s", "request timeout (e.g. 30s, 1m)")
	rootCmd.PersistentFlags().Bool("dry-run", false, "show what would be done without executing")
	rootCmd.PersistentFlags().String("email", "", "Google email address")
	rootCmd.PersistentFlags().String("mcp-url", "", "MCP server URL")

	// Bind flags to viper keys.
	_ = viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
	_ = viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	_ = viper.BindPFlag("timeout", rootCmd.PersistentFlags().Lookup("timeout"))
	_ = viper.BindPFlag("dry_run", rootCmd.PersistentFlags().Lookup("dry-run"))
	_ = viper.BindPFlag("email", rootCmd.PersistentFlags().Lookup("email"))
	_ = viper.BindPFlag("mcp_url", rootCmd.PersistentFlags().Lookup("mcp-url"))
}

// bindEnv sets up viper environment variable bindings with aliases.
func bindEnv() {
	// GW_EMAIL with fallback to USER_GOOGLE_EMAIL.
	_ = viper.BindEnv("email", "GW_EMAIL", "USER_GOOGLE_EMAIL")

	// GW_MCP_URL with fallback to WORKSPACE_MCP_URL.
	_ = viper.BindEnv("mcp_url", "GW_MCP_URL", "WORKSPACE_MCP_URL")

	// GW_TIMEOUT.
	_ = viper.BindEnv("timeout", "GW_TIMEOUT")

	// Output format.
	_ = viper.BindEnv("output", "GW_OUTPUT")

	// Quiet mode.
	_ = viper.BindEnv("quiet", "GW_QUIET")
}

// writer returns the appropriate output writer. Subcommands MUST use this
// instead of os.Stdout directly to respect --quiet.
func writer() *os.File {
	if viper.GetBool("quiet") {
		// Open /dev/null for quiet mode.
		f, err := os.Open(os.DevNull)
		if err != nil {
			return os.Stdout
		}
		return f
	}
	return os.Stdout
}
