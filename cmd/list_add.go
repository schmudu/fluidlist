/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listAddCmd represents the list add command
var listAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add list",
	Long: `Add a new empty list.
Example usage: fl list add work`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Println("ERROR: Must provide a single list name with list add command.  Example usage: `fl list add <name>`.")
			return
		}
		service.ValidateWorkspace()
		service.AddList(args[0])
	},
}

// init registers listAddCmd with the list command.
func init() {
	listCmd.AddCommand(listAddCmd)
}
