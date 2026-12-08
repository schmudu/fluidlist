/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listDeleteCmd represents the list delete command
var listDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete list",
	Long: `Delete a list and all items in it.  The list currently in use cannot be deleted.
Example usage: fl list delete work`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Println("ERROR: Must provide a single list name with list delete command.  Example usage: `fl list delete <name>`.")
			return
		}
		service.ValidateWorkspace()
		service.DeleteList(args[0])
	},
}

// init registers listDeleteCmd with the list command.
func init() {
	listCmd.AddCommand(listDeleteCmd)
}
