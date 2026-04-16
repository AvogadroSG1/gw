package main

import "github.com/spf13/cobra"

var driveCmd = &cobra.Command{
	Use:   "drive",
	Short: "Google Drive operations",
}

func init() {
	rootCmd.AddCommand(driveCmd)
}
