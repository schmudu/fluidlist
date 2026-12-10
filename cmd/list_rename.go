/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listRenameCmd represents the list rename command
var listRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "Rename list",
	Long: `Rename a list.
Example usage: fl list rename work office`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			return errors.New("Must provide old and new list names with list rename command.  Example usage: `fl list rename <old-name> <new-name>`.")
		}
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		return service.RenameList(args[0], args[1])
	},
}

// init registers listRenameCmd with the list command.
func init() {
	listCmd.AddCommand(listRenameCmd)
}
