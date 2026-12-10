/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit item",
	Long: `Edit item date, item summary, or kanban status.
Example usage: fl edit abc123 -d 2025-11-01`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("Must provide hash with edit command.  Example usage: `fl edit <hash> -d 2026-01-07`.")
		}
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		date, _ := cmd.Flags().GetString("date")
		status, _ := cmd.Flags().GetString("kanban-status")
		summary, _ := cmd.Flags().GetString("summary")
		return service.EditItem(args[0], date, status, summary)
	},
}

// init registers editCmd and its flags with the root command.
func init() {
	rootCmd.AddCommand(editCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// editCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	editCmd.Flags().StringP("date", "d", "", "New date")
	editCmd.Flags().StringP("kanban-status", "k", "", "New kanban status (todo, in-progress, done)")
	editCmd.Flags().StringP("summary", "s", "", "New summary")
}
