/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listDeleteCmd represents the list delete command
var listDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete list",
	Long: `Delete a list and all items in it.  The list currently in use cannot be deleted.
Example usage: fl list delete work`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errors.New("Must provide a single list name with list delete command.  Example usage: `fl list delete <name>`.")
		}
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		return service.DeleteList(args[0])
	},
}

// init registers listDeleteCmd with the list command.
func init() {
	listCmd.AddCommand(listDeleteCmd)
}
