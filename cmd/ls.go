/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// itemsCmd represents the items command
var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List items in current context",
	Long: `This command lists items in current context along with their hashes and dates.
Example usage: fl ls --all --output yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		// these flags are all registered below, so lookups cannot fail
		date, _ := cmd.Flags().GetBool("date")
		kanbanStatus, _ := cmd.Flags().GetBool("kanban-status")
		fullHash, _ := cmd.Flags().GetBool("full-hash")
		all, _ := cmd.Flags().GetBool("all")
		output, _ := cmd.Flags().GetString("output")
		simple, _ := cmd.Flags().GetBool("simple")
		if simple && all {
			return errors.New("You cannot use --simple flag in conjunction with --all.")
		} else if simple && date {
			return errors.New("You cannot use --simple flag in conjunction with --date.")
		} else if simple && kanbanStatus {
			return errors.New("You cannot use --simple flag in conjunction with --kanban-status.")
		} else if simple && fullHash {
			return errors.New("You cannot use --simple flag in conjunction with --full-hash.")
		}
		return service.ListItems(all, date, kanbanStatus, fullHash, output, simple)
	},
}

// init registers lsCmd and its persistent flags with the root command.
func init() {
	rootCmd.AddCommand(lsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// lsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// lsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	lsCmd.PersistentFlags().BoolP("date", "d", false, "Show date")
	lsCmd.PersistentFlags().BoolP("kanban-status", "k", false, "Show kanban status")
	lsCmd.PersistentFlags().BoolP("full-hash", "f", false, "Show full item hash")
	lsCmd.PersistentFlags().BoolP("all", "a", false, "Show all attributes without truncate.")
	lsCmd.PersistentFlags().StringP("output", "o", "", "Output in different formats. Available options: 'json' or 'yaml'.")
	lsCmd.PersistentFlags().BoolP("simple", "s", false, "Only output item title.")
}
