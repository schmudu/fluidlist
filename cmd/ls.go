/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// itemsCmd represents the items command
var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List items in current context",
	Long: `This command lists items in current context along with their hashes and dates.
Example usage: fl ls --all --output yaml`,
	Run: func(cmd *cobra.Command, args []string) {
		date, err := cmd.Flags().GetBool("date")
		kanbanStatus, err := cmd.Flags().GetBool("kanban-status")
		fullHash, err := cmd.Flags().GetBool("full-hash")
		all, err := cmd.Flags().GetBool("all")
		output, err := cmd.Flags().GetString("output")
		simple, err := cmd.Flags().GetBool("simple")
		if err != nil {
			return
		}
		if simple && all {
			fmt.Println("You cannot use --simple flag in conjunction with --all.")
			return
		} else if simple && date {
			fmt.Println("You cannot use --simple flag in conjunction with --date.")
			return
		} else if simple && kanbanStatus {
			fmt.Println("You cannot use --simple flag in conjunction with --kanban-status.")
			return
		} else if simple && fullHash {
			fmt.Println("You cannot use --simple flag in conjunction with --full-hash.")
			return
		}
		service.ListItems(all, date, kanbanStatus, fullHash, output, simple)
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
