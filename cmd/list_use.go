/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// listUseCmd represents the list use command
var listUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Switch list",
	Long: `Switch the list currently in use.
Example usage: fl list use work`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errors.New("Must provide a single list name with list use command.  Example usage: `fl list use <name>`.")
		}
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		return service.UseList(args[0])
	},
}

// init registers listUseCmd with the list command.
func init() {
	listCmd.AddCommand(listUseCmd)
}
