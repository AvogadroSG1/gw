package main

import "github.com/spf13/cobra"

var docCmd = &cobra.Command{
	Use:   "doc",
	Short: "Google Docs operations",
}

func init() {
	rootCmd.AddCommand(docCmd)
}
