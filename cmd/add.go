/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add item",
	Long: `Add item to current list.
Example usage: fl add -s "Hello World"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		summary, _ := cmd.Flags().GetString("summary")
		date, _ := cmd.Flags().GetString("date")
		kanbanStatus, _ := cmd.Flags().GetString("kanban-status")
		return service.AddItem(summary, date, kanbanStatus)
	},
}

// init registers addCmd and its flags with the root command.
func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	//addCmd.Flags().BoolP("title", "t", false, "Item title")
	addCmd.Flags().StringP("summary", "s", "", "Summary of item")
	addCmd.Flags().StringP("date", "d", "", "Date of item")
	addCmd.Flags().StringP("kanban-status", "k", "", "Kanban status of item (todo, in-progress, done)")
}
