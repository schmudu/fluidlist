/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"

	"github.com/schmudu/fluidlist/internal/service"
	"github.com/spf13/cobra"
)

// rmCmd represents the rm command
var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Remove item",
	Long: `Remove item from current list.
Example usage: fl rm abc123`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("Must provide at least one hash with rm command.  Example usage: `fl rm <hash> [<hash>...]`.")
		}
		if err := service.ValidateWorkspace(); err != nil {
			return err
		}
		listPath, err := service.GetCurrentListPath()
		if err != nil {
			return fmt.Errorf("Unable to find current list. %s", err.Error())
		}
		return service.RemoveItems(listPath, args)
	},
}

// init registers rmCmd with the root command.
func init() {
	rootCmd.AddCommand(rmCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// rmCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// rmCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
