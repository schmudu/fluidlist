/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Manage lists",
	Long: `List all available lists.  The list currently in use is marked with an asterisk.
Example usage: fl list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		return service.PrintLists()
	},
}

// init registers listCmd with the root command.
func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
