package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// version is set by ldflags at build time.
var version = "dev"

// Exit codes following CLI conventions.
const (
	exitSuccess = 0
	exitRuntime = 1
	exitUsage   = 2
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		// Cobra already printed usage errors when SilenceUsage is false,
		// but we silence it and handle exit codes ourselves.
		fmt.Fprintln(os.Stderr, err)
		if isUsageError(err) {
			os.Exit(exitUsage)
		}
		os.Exit(exitRuntime)
	}
	os.Exit(exitSuccess)
}

// isUsageError returns true if the error indicates a usage/argument error.
func isUsageError(err error) bool {
	// Cobra flags parsing errors contain these substrings.
	msg := err.Error()
	return strings.Contains(msg, "unknown flag") ||
		strings.Contains(msg, "unknown shorthand flag") ||
		strings.Contains(msg, "required flag") ||
		strings.Contains(msg, "invalid argument")
}
