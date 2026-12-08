/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listRenameCmd represents the list rename command
var listRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "Rename list",
	Long: `Rename a list.
Example usage: fl list rename work office`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 2 {
			fmt.Println("ERROR: Must provide old and new list names with list rename command.  Example usage: `fl list rename <old-name> <new-name>`.")
			return
		}
		service.ValidateWorkspace()
		service.RenameList(args[0], args[1])
	},
}

// init registers listRenameCmd with the list command.
func init() {
	listCmd.AddCommand(listRenameCmd)
}
